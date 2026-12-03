//go:build windows

package windowsprinter

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/terracode/pos-device-bridge/internal/adapters"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
)

var (
	winspool     = syscall.NewLazyDLL("winspool.drv")
	enumPrinters = winspool.NewProc("EnumPrintersW")
	openPrinter  = winspool.NewProc("OpenPrinterW")
	closePrinter = winspool.NewProc("ClosePrinter")
	startDoc     = winspool.NewProc("StartDocPrinterW")
	endDoc       = winspool.NewProc("EndDocPrinter")
	abortPrinter = winspool.NewProc("AbortPrinter")
	startPage    = winspool.NewProc("StartPagePrinter")
	endPage      = winspool.NewProc("EndPagePrinter")
	writePrinter = winspool.NewProc("WritePrinter")
)

const (
	printerEnumLocal        = 2
	printerEnumConnections  = 4
	errorInsufficientBuffer = syscall.Errno(122)
	maxPrintPayload         = 1 << 20
)

type printerInfo4 struct {
	PrinterName, ServerName *uint16
	Attributes              uint32
}
type docInfo1 struct{ DocName, OutputFile, DataType *uint16 }
type payload struct {
	Text         string       `json:"text"`
	DataBase64   string       `json:"dataBase64"`
	DocumentName string       `json:"documentName"`
	Format       string       `json:"format"`
	Options      printOptions `json:"options"`
}
type printOptions struct {
	PageWidthInches  float64 `json:"pageWidthInches"`
	PageHeightInches float64 `json:"pageHeightInches"`
	MarginTop        float64 `json:"marginTopInches"`
	MarginRight      float64 `json:"marginRightInches"`
	MarginBottom     float64 `json:"marginBottomInches"`
	MarginLeft       float64 `json:"marginLeftInches"`
	ScaleFactor      float64 `json:"scaleFactor"`
	Orientation      string  `json:"orientation"`
	Duplex           string  `json:"duplex"`
	ColorMode        string  `json:"colorMode"`
	PageRanges       string  `json:"pageRanges"`
	Copies           int     `json:"copies"`
	PagesPerSide     int     `json:"pagesPerSide"`
	PrintBackgrounds bool    `json:"printBackgrounds"`
	HeaderAndFooter  bool    `json:"headerAndFooter"`
}
type job struct {
	ctx     context.Context
	command command.DeviceCommand
	data    []byte
	name    string
	format  string
	options printOptions
	result  chan jobResult
}
type jobResult struct {
	result command.Result
	err    error
}

type Adapter struct {
	d      device.Device
	bus    *events.Bus
	queue  chan job
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func Discover(bus *events.Bus, queueSize int) ([]adapters.Adapter, error) {
	var needed, returned uint32
	flags := uintptr(printerEnumLocal | printerEnumConnections)
	_, _, firstErr := enumPrinters.Call(flags, 0, 4, 0, 0, uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&returned)))
	if needed == 0 {
		if firstErr != nil && !errors.Is(firstErr, errorInsufficientBuffer) {
			return nil, firstErr
		}
		return nil, nil
	}
	buf := make([]byte, needed)
	ok, _, err := enumPrinters.Call(flags, 0, 4, uintptr(unsafe.Pointer(&buf[0])), uintptr(needed), uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&returned)))
	if ok == 0 {
		return nil, err
	}
	out := make([]adapters.Adapter, 0, returned)
	size := unsafe.Sizeof(printerInfo4{})
	bufferEnd := uintptr(unsafe.Pointer(&buf[0])) + uintptr(len(buf))
	for i := uint32(0); i < returned; i++ {
		info := (*printerInfo4)(unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + uintptr(i)*size))
		name := utf16String(info.PrinterName, bufferEnd)
		if name == "" {
			continue
		}
		sum := sha256.Sum256([]byte(strings.ToLower(name)))
		id := "windows-printer-" + hex.EncodeToString(sum[:8])
		d := device.Device{ID: id, Name: name, Type: device.TypePrinter, Transport: device.TransportWindowsSpooler, Capabilities: []device.Capability{device.CapPrint, device.CapPrintDocument, device.CapPrintPDF, device.CapPrintImage, device.CapPrintHTML, device.CapDeviceStatus}, Identity: device.Identity{PrinterQueue: name, DeviceClass: "Printer"}, Connected: true, ExposeToWebsite: false, Status: "ready"}
		out = append(out, New(d, bus, queueSize))
	}
	return out, nil
}

func utf16String(value *uint16, bufferEnd uintptr) string {
	if value == nil || uintptr(unsafe.Pointer(value)) >= bufferEnd {
		return ""
	}
	units := unsafe.Slice(value, (bufferEnd-uintptr(unsafe.Pointer(value)))/2)
	for i, unit := range units {
		if unit == 0 {
			return syscall.UTF16ToString(units[:i])
		}
	}
	return ""
}

func New(d device.Device, bus *events.Bus, queueSize int) *Adapter {
	if queueSize < 1 {
		queueSize = 1
	}
	ctx, cancel := context.WithCancel(context.Background())
	a := &Adapter{d: d, bus: bus, queue: make(chan job, queueSize), ctx: ctx, cancel: cancel}
	a.wg.Add(1)
	go a.worker()
	return a
}
func (a *Adapter) Device() device.Device { return a.d }
func (a *Adapter) Close() error          { a.cancel(); a.wg.Wait(); return nil }
func (a *Adapter) Execute(ctx context.Context, c command.DeviceCommand) (command.Result, error) {
	if c.Capability != device.CapPrint && c.Capability != device.CapPrintDocument && c.Capability != device.CapPrintPDF && c.Capability != device.CapPrintImage && c.Capability != device.CapPrintHTML {
		return command.Result{}, errors.New("capability not supported")
	}
	var p payload
	if err := json.Unmarshal(c.Payload, &p); err != nil {
		return command.Result{}, errors.New("print payload must be an object")
	}
	data := []byte(p.Text)
	if p.DataBase64 != "" {
		decoded, err := base64.StdEncoding.DecodeString(p.DataBase64)
		if err != nil {
			return command.Result{}, errors.New("dataBase64 is invalid")
		}
		data = decoded
	}
	if len(data) == 0 {
		return command.Result{}, errors.New("print payload is empty")
	}
	limit := maxPrintPayload
	if c.Capability != device.CapPrint {
		limit = 16 << 20
	}
	if len(data) > limit {
		return command.Result{}, fmt.Errorf("print payload exceeds %d MiB", limit>>20)
	}
	if p.DocumentName == "" {
		p.DocumentName = "POS Device Bridge Job"
	}
	format, err := pixelFormat(c.Capability, p.Format)
	if err != nil {
		return command.Result{}, err
	}
	if err = validatePrintOptions(p.Options); err != nil {
		return command.Result{}, err
	}
	j := job{ctx: ctx, command: c, data: data, name: p.DocumentName, format: format, options: p.Options, result: make(chan jobResult, 1)}
	select {
	case a.queue <- j:
	case <-ctx.Done():
		return command.Result{}, ctx.Err()
	default:
		return command.Result{}, errors.New("printer queue is full")
	}
	select {
	case r := <-j.result:
		return r.result, r.err
	case <-ctx.Done():
		return command.Result{}, ctx.Err()
	}
}
func (a *Adapter) worker() {
	defer a.wg.Done()
	for {
		select {
		case <-a.ctx.Done():
			return
		case j := <-a.queue:
			raw := j.command.ID == "raw-write"
			if !raw {
				a.emit("print.started", j.command.CorrelationID, nil)
			}
			var result string
			var err error
			if j.command.Capability == device.CapPrint || raw {
				result, err = a.print(j.ctx, j.name, j.data)
			} else {
				result, err = a.printPixel(j.ctx, j.name, j.format, j.data, j.options)
			}
			if err != nil {
				if !raw {
					a.emit("print.failed", j.command.CorrelationID, map[string]string{"error": err.Error()})
				}
			} else if !raw {
				a.emit("print.completed", j.command.CorrelationID, nil)
			}
			j.result <- jobResult{command.Result{CommandID: j.command.ID, Status: result}, err}
		}
	}
}

func pixelFormat(capability device.Capability, requested string) (string, error) {
	switch capability {
	case device.CapPrintPDF:
		return "pdf", nil
	case device.CapPrintImage:
		format := strings.ToLower(strings.TrimSpace(requested))
		if format == "" {
			format = "png"
		}
		if format != "png" && format != "jpg" && format != "jpeg" && format != "gif" && format != "bmp" && format != "webp" {
			return "", errors.New("image format must be png, jpg, jpeg, gif, bmp, or webp")
		}
		return format, nil
	case device.CapPrintHTML:
		return "html", nil
	case device.CapPrintDocument:
		format := strings.ToLower(strings.TrimSpace(requested))
		if format == "pdf" || format == "html" || format == "png" || format == "jpg" || format == "jpeg" || format == "gif" || format == "bmp" || format == "webp" {
			return format, nil
		}
		return "", errors.New("document format must be pdf, html, or a supported image format")
	default:
		return "raw", nil
	}
}

func validatePrintOptions(value printOptions) error {
	if (value.PageWidthInches == 0) != (value.PageHeightInches == 0) || value.PageWidthInches < 0 || value.PageHeightInches < 0 {
		return errors.New("pageWidthInches and pageHeightInches must both be positive or omitted")
	}
	if value.MarginTop < 0 || value.MarginRight < 0 || value.MarginBottom < 0 || value.MarginLeft < 0 {
		return errors.New("print margins cannot be negative")
	}
	if value.ScaleFactor < 0 || value.ScaleFactor > 2 || (value.ScaleFactor > 0 && value.ScaleFactor < 0.1) {
		return errors.New("scaleFactor must be between 0.1 and 2.0")
	}
	if value.Copies < 0 || value.Copies > 999 {
		return errors.New("copies must be between 1 and 999")
	}
	if value.PagesPerSide != 0 && value.PagesPerSide != 1 && value.PagesPerSide != 2 && value.PagesPerSide != 4 && value.PagesPerSide != 6 && value.PagesPerSide != 9 && value.PagesPerSide != 16 {
		return errors.New("pagesPerSide must be 1, 2, 4, 6, 9, or 16")
	}
	if value.Orientation != "" && value.Orientation != "portrait" && value.Orientation != "landscape" {
		return errors.New("orientation must be portrait or landscape")
	}
	if value.Duplex != "" && value.Duplex != "default" && value.Duplex != "one_sided" && value.Duplex != "long_edge" && value.Duplex != "short_edge" {
		return errors.New("duplex must be default, one_sided, long_edge, or short_edge")
	}
	if value.ColorMode != "" && value.ColorMode != "default" && value.ColorMode != "color" && value.ColorMode != "grayscale" {
		return errors.New("colorMode must be default, color, or grayscale")
	}
	return nil
}

func (a *Adapter) printPixel(ctx context.Context, name, format string, data []byte, options printOptions) (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "failed", err
	}
	helper := filepath.Join(filepath.Dir(executable), "posbridge-pixel-print.exe")
	if _, err = os.Stat(helper); err != nil {
		return "failed", errors.New("pixel print helper is missing; reinstall POS Device Bridge")
	}
	tempDir, err := os.MkdirTemp("", "posbridge-print-")
	if err != nil {
		return "failed", err
	}
	defer os.RemoveAll(tempDir)
	contentPath := filepath.Join(tempDir, "document."+format)
	if err = os.WriteFile(contentPath, data, 0600); err != nil {
		return "failed", err
	}
	cacheDir, _ := os.UserCacheDir()
	jobValue := struct {
		ContentPath, PrinterName, UserDataFolder, Orientation, Duplex, ColorMode, PageRanges string
		PageWidth, PageHeight, MarginTop, MarginRight, MarginBottom, MarginLeft, ScaleFactor float64
		Copies, PagesPerSide                                                                 int
		PrintBackgrounds, HeaderAndFooter                                                    bool
	}{
		ContentPath: contentPath, PrinterName: a.d.Identity.PrinterQueue,
		UserDataFolder: filepath.Join(cacheDir, "POS Device Bridge", "WebView2Print"),
		Orientation:    options.Orientation, Duplex: options.Duplex, ColorMode: options.ColorMode, PageRanges: options.PageRanges,
		PageWidth: options.PageWidthInches, PageHeight: options.PageHeightInches,
		MarginTop: options.MarginTop, MarginRight: options.MarginRight, MarginBottom: options.MarginBottom, MarginLeft: options.MarginLeft,
		ScaleFactor: options.ScaleFactor, Copies: options.Copies, PagesPerSide: options.PagesPerSide,
		PrintBackgrounds: options.PrintBackgrounds, HeaderAndFooter: options.HeaderAndFooter,
	}
	jobData, err := json.Marshal(jobValue)
	if err != nil {
		return "failed", err
	}
	jobPath := filepath.Join(tempDir, "job.json")
	if err = os.WriteFile(jobPath, jobData, 0600); err != nil {
		return "failed", err
	}
	cmd := exec.CommandContext(ctx, helper, jobPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = err.Error()
		}
		return "failed", fmt.Errorf("pixel print %s: %s", name, message)
	}
	return "completed", nil
}

// WriteRaw sends raw bytes (e.g. an ESC/POS cash-drawer pulse) through the
// same bounded queue as a print job, using the printer's RAW spooler datatype.
func (a *Adapter) WriteRaw(ctx context.Context, data []byte) error {
	j := job{ctx: ctx, command: command.DeviceCommand{ID: "raw-write"}, data: data, name: "Cash Drawer Pulse", result: make(chan jobResult, 1)}
	select {
	case a.queue <- j:
	case <-ctx.Done():
		return ctx.Err()
	default:
		return errors.New("printer queue is full")
	}
	select {
	case r := <-j.result:
		return r.err
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (a *Adapter) print(ctx context.Context, name string, data []byte) (string, error) {
	select {
	case <-ctx.Done():
		return "failed", ctx.Err()
	default:
	}
	queue, _ := syscall.UTF16PtrFromString(a.d.Identity.PrinterQueue)
	var handle uintptr
	if ok, _, err := openPrinter.Call(uintptr(unsafe.Pointer(queue)), uintptr(unsafe.Pointer(&handle)), 0); ok == 0 {
		return "failed", fmt.Errorf("open printer: %w", err)
	}
	defer closePrinter.Call(handle)
	docName, _ := syscall.UTF16PtrFromString(name)
	raw, _ := syscall.UTF16PtrFromString("RAW")
	doc := docInfo1{DocName: docName, DataType: raw}
	if jobID, _, err := startDoc.Call(handle, 1, uintptr(unsafe.Pointer(&doc))); jobID == 0 {
		return "failed", fmt.Errorf("start print job: %w", err)
	}
	success := false
	defer func() {
		if !success {
			abortPrinter.Call(handle)
		}
	}()
	if ok, _, err := startPage.Call(handle); ok == 0 {
		return "failed", fmt.Errorf("start page: %w", err)
	}
	var written uint32
	ok, _, err := writePrinter.Call(handle, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&written)))
	if ok == 0 || written != uint32(len(data)) {
		return "failed", fmt.Errorf("write printer: %w", err)
	}
	if ok, _, err = endPage.Call(handle); ok == 0 {
		return "failed", fmt.Errorf("end page: %w", err)
	}
	if ok, _, err = endDoc.Call(handle); ok == 0 {
		return "failed", fmt.Errorf("end document: %w", err)
	}
	success = true
	return "completed", nil
}
func (a *Adapter) emit(kind, corr string, data any) {
	a.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: a.d.ID, DeviceType: a.d.Type, EventType: kind, CorrelationID: corr, Data: data, Timestamp: time.Now().UTC()})
}
