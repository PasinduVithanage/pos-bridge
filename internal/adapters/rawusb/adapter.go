package rawusb

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
	d   device.Device
	cfg config.USBDevice
	bus *events.Bus
}

func New(cfg config.USBDevice, bus *events.Bus) (adapters.Adapter, error) {
	if err := platformAvailable(); err != nil {
		return nil, err
	}
	t := device.Type(strings.ToLower(cfg.DeviceType))
	if t != device.TypePrinter && t != device.TypeScanner && t != device.TypeCashDrawer && t != device.TypePaymentTerminal {
		return nil, errors.New("unsupported USB device type")
	}
	caps := []device.Capability{device.CapDeviceStatus}
	if cfg.InEndpoint != 0 {
		caps = append(caps, device.CapReadData)
		if t == device.TypeScanner {
			caps = append(caps, device.CapScan)
		}
	}
	if cfg.OutEndpoint != 0 {
		caps = append(caps, device.CapWriteData)
	}
	return &Adapter{cfg: cfg, bus: bus, d: device.Device{
		ID: cfg.ID, Name: cfg.Name, Type: t, Transport: device.TransportUSB,
		Capabilities: caps, Identity: device.Identity{DeviceClass: "WinUSB"},
		ExposeToWebsite: cfg.ExposeToWebsite, Status: "configured; opened on command",
	}}, nil
}

func (a *Adapter) Device() device.Device { return a.d }
func (a *Adapter) Close() error          { return nil }

func (a *Adapter) Execute(ctx context.Context, c command.DeviceCommand) (command.Result, error) {
	var p payload
	if len(c.Payload) > 0 && string(c.Payload) != "null" {
		if err := json.Unmarshal(c.Payload, &p); err != nil {
			return command.Result{}, errors.New("USB payload must be an object")
		}
	}
	switch c.Capability {
	case device.CapWriteData:
		if a.cfg.OutEndpoint == 0 {
			return command.Result{}, errors.New("USB OUT endpoint is not configured")
		}
		data, err := base64.StdEncoding.DecodeString(p.DataBase64)
		if err != nil {
			return command.Result{}, errors.New("dataBase64 is invalid")
		}
		if len(data) == 0 {
			return command.Result{}, errors.New("USB write payload is empty")
		}
		if len(data) > a.cfg.TransferSize {
			return command.Result{}, fmt.Errorf("USB payload is %d bytes; configured transferSize is %d", len(data), a.cfg.TransferSize)
		}
		if err = writePipe(ctx, a.cfg.Path, byte(a.cfg.OutEndpoint), data); err != nil {
			a.emit("usb.failed", c.CorrelationID, map[string]string{"error": err.Error()})
			return command.Result{CommandID: c.ID, Status: "failed"}, err
		}
		a.emit("usb.sent", c.CorrelationID, map[string]int{"bytes": len(data), "endpoint": a.cfg.OutEndpoint})
		return command.Result{CommandID: c.ID, Status: "completed"}, nil
	case device.CapReadData, device.CapScan:
		if a.cfg.InEndpoint == 0 {
			return command.Result{}, errors.New("USB IN endpoint is not configured")
		}
		size := p.ResponseSize
		if size == 0 {
			size = a.cfg.TransferSize
		}
		if size < 1 || size > a.cfg.TransferSize {
			return command.Result{}, fmt.Errorf("responseSize must be between 1 and %d", a.cfg.TransferSize)
		}
		data, err := readPipe(ctx, a.cfg.Path, byte(a.cfg.InEndpoint), size)
		if err != nil {
			a.emit("usb.failed", c.CorrelationID, map[string]string{"error": err.Error()})
			return command.Result{CommandID: c.ID, Status: "failed"}, err
		}
		encoded := base64.StdEncoding.EncodeToString(data)
		a.emit("usb.data", c.CorrelationID, map[string]any{"dataBase64": encoded, "bytes": len(data), "endpoint": a.cfg.InEndpoint})
		return command.Result{CommandID: c.ID, Status: "response_received", Message: encoded}, nil
	default:
		return command.Result{}, errors.New("capability not supported")
	}
}

func (a *Adapter) emit(kind, correlation string, data any) {
	a.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: a.d.ID, DeviceType: a.d.Type, EventType: kind, CorrelationID: correlation, Data: data, Timestamp: time.Now().UTC()})
}
