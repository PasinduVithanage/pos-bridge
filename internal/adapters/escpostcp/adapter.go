package escpostcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/escpos"
	"github.com/terracode/pos-device-bridge/internal/events"
)

const maxPayload = 1 << 20

var retrySchedule = [...]time.Duration{time.Second, 2 * time.Second, 5 * time.Second, 10 * time.Second, 30 * time.Second, time.Minute}

type printPayload struct {
	Text        string `json:"text"`
	DataBase64  string `json:"dataBase64"`
	ImageBase64 string `json:"imageBase64"`
	Value       string `json:"value"`
	Lines       int    `json:"lines"`
	MaxWidth    int    `json:"maxWidth"`
}
type job struct {
	ctx     context.Context
	command command.DeviceCommand
	data    []byte
	result  chan jobResult
}
type jobResult struct {
	result command.Result
	err    error
}

type Adapter struct {
	d           device.Device
	address     string
	bus         *events.Bus
	queue       chan job
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	stateMu     sync.Mutex
	failures    int
	nextAttempt time.Time
}

func New(cfg config.NetworkPrinter, bus *events.Bus, queueSize int) *Adapter {
	if queueSize < 1 {
		queueSize = 1
	}
	ctx, cancel := context.WithCancel(context.Background())
	a := &Adapter{d: device.Device{ID: cfg.ID, Name: cfg.Name, Type: device.TypePrinter, Transport: device.TransportTCP, Capabilities: []device.Capability{device.CapPrint, device.CapPrintImage, device.CapPrintBarcode, device.CapPrintQR, device.CapCutPaper, device.CapFeedPaper, device.CapDeviceStatus}, Identity: device.Identity{IPAddress: cfg.Address, DeviceClass: "ESC/POS Printer"}, Connected: false, ExposeToWebsite: cfg.ExposeToWebsite, Status: "configured; checked on command"}, address: cfg.Address, bus: bus, queue: make(chan job, queueSize), ctx: ctx, cancel: cancel}
	a.wg.Add(1)
	go a.worker()
	return a
}

func (a *Adapter) Device() device.Device { return a.d }
func (a *Adapter) Close() error          { a.cancel(); a.wg.Wait(); return nil }

func (a *Adapter) Execute(ctx context.Context, c command.DeviceCommand) (command.Result, error) {
	var payload printPayload
	if err := json.Unmarshal(c.Payload, &payload); err != nil {
		return command.Result{}, errors.New("print payload must be an object")
	}
	var data []byte
	switch c.Capability {
	case device.CapPrint:
		data = []byte(payload.Text)
		if payload.DataBase64 != "" {
			decoded, err := base64.StdEncoding.DecodeString(payload.DataBase64)
			if err != nil {
				return command.Result{}, errors.New("dataBase64 is invalid")
			}
			data = decoded
		}
	case device.CapPrintImage:
		var err error
		data, err = escpos.RasterBase64(payload.ImageBase64, payload.MaxWidth)
		if err != nil {
			return command.Result{}, err
		}
	case device.CapPrintBarcode:
		var err error
		data, err = escpos.Code128(payload.Value)
		if err != nil {
			return command.Result{}, err
		}
	case device.CapPrintQR:
		var err error
		data, err = escpos.QR(payload.Value)
		if err != nil {
			return command.Result{}, err
		}
	case device.CapCutPaper:
		data = escpos.Cut()
	case device.CapFeedPaper:
		data = escpos.Feed(payload.Lines)
	default:
		return command.Result{}, errors.New("capability not supported")
	}
	if len(data) == 0 {
		return command.Result{}, errors.New("print payload is empty")
	}
	if len(data) > maxPayload {
		return command.Result{}, errors.New("print payload exceeds 1 MiB")
	}
	request := job{ctx: ctx, command: c, data: data, result: make(chan jobResult, 1)}
	select {
	case a.queue <- request:
	case <-ctx.Done():
		return command.Result{}, ctx.Err()
	default:
		return command.Result{}, errors.New("printer queue is full")
	}
	select {
	case result := <-request.result:
		return result.result, result.err
	case <-ctx.Done():
		return command.Result{}, ctx.Err()
	}
}

// WriteRaw sends raw bytes (e.g. an ESC/POS cash-drawer pulse) through the
// same bounded queue and retry backoff as a print job.
func (a *Adapter) WriteRaw(ctx context.Context, data []byte) error {
	request := job{ctx: ctx, command: command.DeviceCommand{ID: "raw-write"}, data: data, result: make(chan jobResult, 1)}
	select {
	case a.queue <- request:
	case <-ctx.Done():
		return ctx.Err()
	default:
		return errors.New("printer queue is full")
	}
	select {
	case result := <-request.result:
		return result.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (a *Adapter) worker() {
	defer a.wg.Done()
	for {
		select {
		case <-a.ctx.Done():
			return
		case request := <-a.queue:
			raw := request.command.ID == "raw-write"
			if !raw {
				a.emit("print.started", request.command.CorrelationID, nil)
			}
			err := a.write(request.ctx, request.data)
			status := "completed"
			if err != nil {
				status = "failed"
				if !raw {
					a.emit("print.failed", request.command.CorrelationID, map[string]string{"error": err.Error()})
				}
			} else if !raw {
				a.emit("print.completed", request.command.CorrelationID, nil)
			}
			request.result <- jobResult{command.Result{CommandID: request.command.ID, Status: status}, err}
		}
	}
}

func (a *Adapter) write(ctx context.Context, data []byte) error {
	a.stateMu.Lock()
	next := a.nextAttempt
	a.stateMu.Unlock()
	if wait := time.Until(next); wait > 0 {
		return fmt.Errorf("printer reconnect backoff active for %s", wait.Round(time.Second))
	}
	dialer := net.Dialer{Timeout: 3 * time.Second}
	connection, err := dialer.DialContext(ctx, "tcp", a.address)
	if err != nil {
		a.recordFailure()
		return fmt.Errorf("connect printer: %w", err)
	}
	defer connection.Close()
	_ = connection.SetWriteDeadline(time.Now().Add(5 * time.Second))
	for len(data) > 0 {
		written, writeErr := connection.Write(data)
		if writeErr != nil {
			a.recordFailure()
			return fmt.Errorf("write printer: %w", writeErr)
		}
		data = data[written:]
	}
	a.stateMu.Lock()
	a.failures = 0
	a.nextAttempt = time.Time{}
	a.stateMu.Unlock()
	return nil
}

func (a *Adapter) recordFailure() {
	a.stateMu.Lock()
	index := a.failures
	if index >= len(retrySchedule) {
		index = len(retrySchedule) - 1
	}
	a.nextAttempt = time.Now().Add(retrySchedule[index])
	if a.failures < len(retrySchedule) {
		a.failures++
	}
	a.stateMu.Unlock()
}

func (a *Adapter) emit(kind, correlation string, data any) {
	a.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: a.d.ID, DeviceType: a.d.Type, EventType: kind, CorrelationID: correlation, Data: data, Timestamp: time.Now().UTC()})
}
