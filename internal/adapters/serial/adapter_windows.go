//go:build windows

package serial

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/terracode/pos-device-bridge/internal/adapters"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/escpos"
	"github.com/terracode/pos-device-bridge/internal/events"
)

var (
	kernel32        = syscall.NewLazyDLL("kernel32.dll")
	getCommState    = kernel32.NewProc("GetCommState")
	setCommState    = kernel32.NewProc("SetCommState")
	setCommTimeouts = kernel32.NewProc("SetCommTimeouts")
)

type dcb struct {
	Length, BaudRate, Flags                        uint32
	Reserved, XonLim, XoffLim                      uint16
	ByteSize, Parity, StopBits                     byte
	XonChar, XoffChar, ErrorChar, EOFChar, EvtChar byte
	Reserved1                                      uint16
}
type timeouts struct{ ReadInterval, ReadMultiplier, ReadConstant, WriteMultiplier, WriteConstant uint32 }
type payload struct {
	Text, DataBase64, Value string
	Lines                   int
}

type Adapter struct {
	d   device.Device
	cfg config.SerialDevice
	bus *events.Bus
}

func New(cfg config.SerialDevice, bus *events.Bus) (adapters.Adapter, error) {
	t := device.Type(strings.ToLower(cfg.DeviceType))
	caps := []device.Capability{device.CapDeviceStatus}
	switch t {
	case device.TypePrinter:
		caps = append(caps, device.CapPrint)
		if strings.EqualFold(cfg.Profile, "escpos") {
			caps = append(caps, device.CapPrintBarcode, device.CapPrintQR, device.CapCutPaper, device.CapFeedPaper)
		}
	case device.TypeScanner:
		caps = append(caps, device.CapScan)
	case device.TypeCashDrawer:
		caps = append(caps, device.CapOpenDrawer)
	case device.TypePaymentTerminal:
		caps = append(caps, device.CapPayment, device.CapPaymentCancel, device.CapPaymentStatus)
	default:
		return nil, errors.New("unsupported serial device type")
	}
	a := &Adapter{cfg: cfg, bus: bus, d: device.Device{ID: cfg.ID, Name: cfg.Name, Type: t, Transport: device.TransportSerial, Capabilities: caps, Identity: device.Identity{COMPort: strings.ToUpper(cfg.Port), DeviceClass: "Serial " + cfg.DeviceType}, Connected: false, ExposeToWebsite: cfg.ExposeToWebsite, Status: "configured; opened on command"}}
	return a, nil
}
func (a *Adapter) Device() device.Device { return a.d }
func (a *Adapter) Close() error          { return nil }

func (a *Adapter) Execute(ctx context.Context, c command.DeviceCommand) (command.Result, error) {
	var p payload
	if len(c.Payload) > 0 && string(c.Payload) != "null" {
		if err := json.Unmarshal(c.Payload, &p); err != nil {
			return command.Result{}, errors.New("serial payload must be an object")
		}
	}
	var data []byte
	readResponse := false
	switch c.Capability {
	case device.CapPrint:
		data = []byte(p.Text)
		if p.DataBase64 != "" {
			var err error
			data, err = base64.StdEncoding.DecodeString(p.DataBase64)
			if err != nil {
				return command.Result{}, errors.New("dataBase64 is invalid")
			}
		}
	case device.CapPrintBarcode:
		var err error
		data, err = escpos.Code128(p.Value)
		if err != nil {
			return command.Result{}, err
		}
	case device.CapPrintQR:
		var err error
		data, err = escpos.QR(p.Value)
		if err != nil {
			return command.Result{}, err
		}
	case device.CapCutPaper:
		data = escpos.Cut()
	case device.CapFeedPaper:
		data = escpos.Feed(p.Lines)
	case device.CapOpenDrawer:
		data = []byte{0x1b, 0x70, 0, 0x19, 0xfa}
	case device.CapScan:
		readResponse = true
	case device.CapPayment, device.CapPaymentCancel, device.CapPaymentStatus:
		// The bridge transports provider-framed bytes but does not interpret a
		// successful write as an approved financial transaction.
		data = []byte(p.Text)
		if p.DataBase64 != "" {
			var err error
			data, err = base64.StdEncoding.DecodeString(p.DataBase64)
			if err != nil {
				return command.Result{}, errors.New("dataBase64 is invalid")
			}
		}
		readResponse = true
	default:
		return command.Result{}, errors.New("capability not supported")
	}
	if !readResponse && len(data) == 0 {
		return command.Result{}, errors.New("serial payload is empty")
	}
	response, err := a.exchange(ctx, data, readResponse)
	if err != nil {
		a.emit("serial.failed", c.CorrelationID, map[string]string{"error": err.Error()})
		return command.Result{CommandID: c.ID, Status: "failed"}, err
	}
	if readResponse {
		a.emit("serial.data", c.CorrelationID, map[string]string{"dataBase64": base64.StdEncoding.EncodeToString(response), "text": string(response)})
		return command.Result{CommandID: c.ID, Status: "response_received", Message: base64.StdEncoding.EncodeToString(response)}, nil
	}
	a.emit("serial.sent", c.CorrelationID, map[string]int{"bytes": len(data)})
	return command.Result{CommandID: c.ID, Status: "completed"}, nil
}

func (a *Adapter) exchange(ctx context.Context, data []byte, read bool) ([]byte, error) {
	path, _ := syscall.UTF16PtrFromString(`\\.\` + strings.ToUpper(a.cfg.Port))
	h, err := syscall.CreateFile(path, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", a.cfg.Port, err)
	}
	f := os.NewFile(uintptr(h), a.cfg.Port)
	if f == nil {
		syscall.CloseHandle(h)
		return nil, errors.New("open serial file")
	}
	defer f.Close()
	state := dcb{Length: uint32(unsafe.Sizeof(dcb{}))}
	if ok, _, callErr := getCommState.Call(uintptr(h), uintptr(unsafe.Pointer(&state))); ok == 0 {
		return nil, fmt.Errorf("read serial settings: %w", callErr)
	}
	state.BaudRate, state.ByteSize = uint32(a.cfg.BaudRate), byte(a.cfg.DataBits)
	state.Parity = map[string]byte{"NONE": 0, "ODD": 1, "EVEN": 2}[strings.ToUpper(a.cfg.Parity)]
	if a.cfg.StopBits == 2 {
		state.StopBits = 2
	} else {
		state.StopBits = 0
	}
	state.Flags = 1 // fBinary; no software/hardware flow control.
	if state.Parity != 0 {
		state.Flags |= 2
	}
	if ok, _, callErr := setCommState.Call(uintptr(h), uintptr(unsafe.Pointer(&state))); ok == 0 {
		return nil, fmt.Errorf("set serial settings: %w", callErr)
	}
	t := timeouts{ReadInterval: 50, ReadConstant: 1500, WriteConstant: 3000}
	if ok, _, callErr := setCommTimeouts.Call(uintptr(h), uintptr(unsafe.Pointer(&t))); ok == 0 {
		return nil, fmt.Errorf("set serial timeouts: %w", callErr)
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	if len(data) > 0 {
		if _, err = f.Write(data); err != nil {
			return nil, fmt.Errorf("write %s: %w", a.cfg.Port, err)
		}
	}
	if !read {
		return nil, nil
	}
	buf := make([]byte, 4096)
	n, err := f.Read(buf)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", a.cfg.Port, err)
	}
	if n == 0 {
		return nil, errors.New("serial device returned no data")
	}
	return buf[:n], nil
}

func (a *Adapter) emit(kind, correlation string, data any) {
	a.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: a.d.ID, DeviceType: a.d.Type, EventType: kind, CorrelationID: correlation, Data: data, Timestamp: time.Now().UTC()})
}
