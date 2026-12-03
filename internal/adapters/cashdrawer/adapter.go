// Package cashdrawer implements real cash-drawer kicks for drawers wired
// through a printer's RJ11/DK port, the standard wiring for POS cash
// drawers. Opening the drawer means sending an ESC/POS pulse command to the
// printer the drawer is plugged into.
package cashdrawer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
)

// RawWriter is implemented by printer adapters that can send unframed bytes.
type RawWriter interface {
	WriteRaw(ctx context.Context, data []byte) error
}

// PulseBytes returns the ESC/POS "generate pulse" command (ESC p m t1 t2)
// for the given drawer pin: 0 selects pin 2 (drawer 1), 1 selects pin 5
// (drawer 2). t1/t2 use the common 50ms-on/500ms-off timing most drawers
// expect.
func PulseBytes(pin int) []byte {
	m := byte(0)
	if pin == 1 {
		m = 1
	}
	return []byte{0x1B, 0x70, m, 0x19, 0xFA}
}

type Adapter struct {
	d      device.Device
	bus    *events.Bus
	writer RawWriter
	pin    int
}

// New wires a cash-drawer device to the printer adapter it is physically
// attached to. pin is 0 (printer pin 2) or 1 (printer pin 5).
func New(id, name string, writer RawWriter, pin int, exposeToWebsite bool, bus *events.Bus) *Adapter {
	d := device.Device{
		ID:              id,
		Name:            name,
		Type:            device.TypeCashDrawer,
		Transport:       device.TransportPrinterAttached,
		Capabilities:    []device.Capability{device.CapOpenDrawer, device.CapDeviceStatus},
		Identity:        device.Identity{DeviceClass: "CashDrawer"},
		Connected:       true,
		ExposeToWebsite: exposeToWebsite,
		Status:          "ready",
	}
	return &Adapter{d: d, bus: bus, writer: writer, pin: pin}
}

func (a *Adapter) Device() device.Device { return a.d }
func (a *Adapter) Close() error          { return nil }

func (a *Adapter) Execute(ctx context.Context, c command.DeviceCommand) (command.Result, error) {
	if c.Capability != device.CapOpenDrawer {
		return command.Result{}, errors.New("capability not supported")
	}
	if err := a.writer.WriteRaw(ctx, PulseBytes(a.pin)); err != nil {
		a.emit("drawer.failed", c.CorrelationID, map[string]string{"error": err.Error()})
		return command.Result{CommandID: c.ID, Status: "failed", Message: err.Error()}, err
	}
	a.emit("drawer.opened", c.CorrelationID, nil)
	return command.Result{CommandID: c.ID, Status: "completed"}, nil
}

func (a *Adapter) emit(kind, correlation string, data any) {
	a.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: a.d.ID, DeviceType: a.d.Type, EventType: kind, CorrelationID: correlation, Data: data, Timestamp: time.Now().UTC()})
}
