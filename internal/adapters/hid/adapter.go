package hid

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/terracode/pos-device-bridge/internal/adapters"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
)

type payload struct {
	DataBase64   string `json:"dataBase64"`
	ResponseSize int    `json:"responseSize"`
}

type Adapter struct {
	d            device.Device
	cfg          config.HIDDevice
	bus          *events.Bus
	streamMu     sync.Mutex
	streamCancel context.CancelFunc
	streamWG     sync.WaitGroup
}

func New(cfg config.HIDDevice, bus *events.Bus) (adapters.Adapter, error) {
	t := device.Type(strings.ToLower(cfg.DeviceType))
	if t != device.TypePrinter && t != device.TypeScanner && t != device.TypeCashDrawer && t != device.TypePaymentTerminal {
		return nil, errors.New("unsupported HID device type")
	}
	caps := []device.Capability{device.CapReadData, device.CapWriteData, device.CapStartStream, device.CapStopStream, device.CapDeviceStatus}
	if t == device.TypeScanner {
		caps = append(caps, device.CapScan)
	}
	a := &Adapter{cfg: cfg, bus: bus, d: device.Device{
		ID: cfg.ID, Name: cfg.Name, Type: t, Transport: device.TransportUSBHID,
		Capabilities: caps, Identity: device.Identity{DeviceClass: "Raw HID"},
		ExposeToWebsite: cfg.ExposeToWebsite, Status: "configured; opened on command",
	}}
	if cfg.StreamOnStart {
		a.startStream("")
	}
	return a, nil
}

func (a *Adapter) Device() device.Device { return a.d }
func (a *Adapter) Close() error {
	a.stopStream()
	return nil
}

func (a *Adapter) Execute(ctx context.Context, c command.DeviceCommand) (command.Result, error) {
	var p payload
	if len(c.Payload) > 0 && string(c.Payload) != "null" {
		if err := json.Unmarshal(c.Payload, &p); err != nil {
			return command.Result{}, errors.New("HID payload must be an object")
		}
	}
	switch c.Capability {
	case device.CapStartStream:
		if a.startStream(c.CorrelationID) {
			return command.Result{CommandID: c.ID, Status: "stream_started"}, nil
		}
		return command.Result{CommandID: c.ID, Status: "already_streaming"}, nil
	case device.CapStopStream:
		if a.stopStream() {
			a.emit("hid.stream_stopped", c.CorrelationID, nil)
			return command.Result{CommandID: c.ID, Status: "stream_stopped"}, nil
		}
		return command.Result{CommandID: c.ID, Status: "not_streaming"}, nil
	case device.CapWriteData:
		data, err := base64.StdEncoding.DecodeString(p.DataBase64)
		if err != nil {
			return command.Result{}, errors.New("dataBase64 is invalid")
		}
		if len(data) == 0 {
			return command.Result{}, errors.New("HID write payload is empty")
		}
		if len(data) > a.cfg.ReportSize {
			return command.Result{}, fmt.Errorf("HID report is %d bytes; configured reportSize is %d", len(data), a.cfg.ReportSize)
		}
		report := make([]byte, a.cfg.ReportSize)
		copy(report, data)
		if err = writeReport(ctx, a.cfg.Path, report); err != nil {
			a.emit("hid.failed", c.CorrelationID, map[string]string{"error": err.Error()})
			return command.Result{CommandID: c.ID, Status: "failed"}, err
		}
		a.emit("hid.sent", c.CorrelationID, map[string]int{"bytes": len(report)})
		return command.Result{CommandID: c.ID, Status: "completed"}, nil
	case device.CapReadData, device.CapScan:
		size := p.ResponseSize
		if size == 0 {
			size = a.cfg.ReportSize
		}
		if size < 1 || size > a.cfg.ReportSize {
			return command.Result{}, fmt.Errorf("responseSize must be between 1 and %d", a.cfg.ReportSize)
		}
		data, err := readReport(ctx, a.cfg.Path, size)
		if err != nil {
			a.emit("hid.failed", c.CorrelationID, map[string]string{"error": err.Error()})
			return command.Result{CommandID: c.ID, Status: "failed"}, err
		}
		encoded := base64.StdEncoding.EncodeToString(data)
		a.emit("hid.data", c.CorrelationID, map[string]any{"dataBase64": encoded, "bytes": len(data)})
		return command.Result{CommandID: c.ID, Status: "response_received", Message: encoded}, nil
	default:
		return command.Result{}, errors.New("capability not supported")
	}
}

func (a *Adapter) startStream(correlation string) bool {
	a.streamMu.Lock()
	defer a.streamMu.Unlock()
	if a.streamCancel != nil {
		return false
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.streamCancel = cancel
	a.streamWG.Add(1)
	go a.stream(ctx, correlation)
	return true
}

func (a *Adapter) stopStream() bool {
	a.streamMu.Lock()
	cancel := a.streamCancel
	if cancel == nil {
		a.streamMu.Unlock()
		return false
	}
	cancel()
	a.streamMu.Unlock()
	a.streamWG.Wait()
	a.streamMu.Lock()
	a.streamCancel = nil
	a.streamMu.Unlock()
	return true
}

func (a *Adapter) stream(ctx context.Context, correlation string) {
	defer a.streamWG.Done()
	started := false
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		reader, err := openReader(a.cfg.Path)
		if err != nil {
			a.emit("hid.stream_waiting", correlation, map[string]string{"error": err.Error()})
			if !waitForReconnect(ctx) {
				return
			}
			continue
		}
		if !started {
			a.emit("hid.stream_started", correlation, map[string]int{"reportSize": a.cfg.ReportSize})
			started = true
		} else {
			a.emit("hid.stream_reconnected", correlation, nil)
		}
		closeOnCancel := make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
				_ = reader.Close()
			case <-closeOnCancel:
			}
		}()
		for {
			buf := make([]byte, a.cfg.ReportSize)
			n, readErr := reader.Read(buf)
			if n > 0 {
				encoded := base64.StdEncoding.EncodeToString(buf[:n])
				a.emit("hid.data", correlation, map[string]any{"dataBase64": encoded, "bytes": n, "stream": true})
			}
			if readErr != nil {
				close(closeOnCancel)
				_ = reader.Close()
				if ctx.Err() != nil {
					return
				}
				a.emit("hid.stream_disconnected", correlation, map[string]string{"error": readErr.Error()})
				break
			}
		}
		if !waitForReconnect(ctx) {
			return
		}
	}
}

func waitForReconnect(ctx context.Context) bool {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (a *Adapter) emit(kind, correlation string, data any) {
	a.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: a.d.ID, DeviceType: a.d.Type, EventType: kind, CorrelationID: correlation, Data: data, Timestamp: time.Now().UTC()})
}
