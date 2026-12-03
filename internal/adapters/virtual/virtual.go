package virtual

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
	"sync"
	"time"
)

type Adapter struct {
	d    device.Device
	bus  *events.Bus
	mu   sync.Mutex
	jobs int
}

func New(d device.Device, bus *events.Bus) *Adapter {
	d.Virtual = true
	d.Connected = true
	d.ExposeToWebsite = true
	d.Status = "ready (test/virtual)"
	return &Adapter{d: d, bus: bus}
}
func (a *Adapter) Device() device.Device { return a.d }
func (a *Adapter) Close() error          { return nil }
func (a *Adapter) emit(kind, corr string, data any) {
	a.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: a.d.ID, DeviceType: a.d.Type, EventType: kind, CorrelationID: corr, Data: data, Timestamp: time.Now().UTC()})
}
func (a *Adapter) Execute(ctx context.Context, c command.DeviceCommand) (command.Result, error) {
	if !a.d.HasCapability(c.Capability) {
		return command.Result{}, errors.New("capability not supported")
	}
	select {
	case <-ctx.Done():
		return command.Result{}, ctx.Err()
	default:
	}
	switch c.Capability {
	case device.CapPrint:
		a.mu.Lock()
		a.jobs++
		a.mu.Unlock()
		a.emit("print.started", c.CorrelationID, map[string]any{"virtual": true})
		a.emit("print.completed", c.CorrelationID, map[string]any{"virtual": true})
	case device.CapScan:
		var p struct {
			Value  string `json:"value"`
			Format string `json:"format"`
		}
		_ = json.Unmarshal(c.Payload, &p)
		if p.Value == "" {
			p.Value = "8901234567890"
		}
		if p.Format == "" {
			p.Format = "CODE128"
		}
		a.emit("scanner.scan", c.CorrelationID, map[string]any{"value": p.Value, "format": p.Format, "virtual": true})
	case device.CapOpenDrawer:
		a.emit("drawer.opened", c.CorrelationID, map[string]any{"virtual": true})
	case device.CapPayment:
		a.emit("payment.started", c.CorrelationID, map[string]any{"virtual": true})
		a.emit("payment.approved", c.CorrelationID, map[string]any{"reference": "VIRTUAL-APPROVED", "virtual": true})
	case device.CapPaymentCancel:
		a.emit("payment.cancelled", c.CorrelationID, map[string]any{"virtual": true})
	case device.CapPaymentStatus:
		a.emit("payment.status", c.CorrelationID, map[string]any{"status": "ready", "virtual": true})
	case device.CapRefund:
		a.emit("payment.refunded", c.CorrelationID, map[string]any{"reference": "VIRTUAL-REFUND", "virtual": true})
	}
	return command.Result{CommandID: c.ID, Status: "accepted", Message: "handled by test/virtual device"}, nil
}

func Devices(bus *events.Bus) []*Adapter {
	return []*Adapter{
		New(device.Device{ID: "virtual-receipt-printer", Name: "Virtual Receipt Printer (TEST)", Type: device.TypePrinter, Transport: device.TransportVirtual, Capabilities: []device.Capability{device.CapPrint, device.CapCutPaper, device.CapDeviceStatus}}, bus),
		New(device.Device{ID: "virtual-invoice-printer", Name: "Virtual Invoice Printer (TEST)", Type: device.TypePrinter, Transport: device.TransportVirtual, Capabilities: []device.Capability{device.CapPrint, device.CapPrintDocument, device.CapPrintPDF, device.CapDeviceStatus}}, bus),
		New(device.Device{ID: "virtual-barcode-scanner", Name: "Virtual Barcode Scanner (TEST)", Type: device.TypeScanner, Transport: device.TransportVirtual, Capabilities: []device.Capability{device.CapScan, device.CapDeviceStatus}}, bus),
		New(device.Device{ID: "virtual-qr-scanner", Name: "Virtual QR Scanner (TEST)", Type: device.TypeScanner, Transport: device.TransportVirtual, Capabilities: []device.Capability{device.CapScan, device.CapDeviceStatus}}, bus),
		New(device.Device{ID: "virtual-cash-drawer", Name: "Virtual Cash Drawer (TEST)", Type: device.TypeCashDrawer, Transport: device.TransportVirtual, Capabilities: []device.Capability{device.CapOpenDrawer, device.CapDeviceStatus}}, bus),
		New(device.Device{ID: "virtual-payment-terminal", Name: "Virtual Payment Terminal (TEST)", Type: device.TypePaymentTerminal, Transport: device.TransportVirtual, Capabilities: []device.Capability{device.CapPayment, device.CapPaymentCancel, device.CapPaymentStatus, device.CapRefund, device.CapDeviceStatus}}, bus),
	}
}
