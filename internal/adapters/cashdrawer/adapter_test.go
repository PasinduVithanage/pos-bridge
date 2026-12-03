package cashdrawer

import (
	"context"
	"errors"
	"testing"

	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
)

type fakeWriter struct {
	last []byte
	err  error
}

func (f *fakeWriter) WriteRaw(_ context.Context, data []byte) error {
	f.last = data
	return f.err
}

func TestPulseBytes(t *testing.T) {
	if got := PulseBytes(0); got[2] != 0x00 {
		t.Fatalf("pin 2 selector byte = %#x, want 0x00", got[2])
	}
	if got := PulseBytes(1); got[2] != 0x01 {
		t.Fatalf("pin 5 selector byte = %#x, want 0x01", got[2])
	}
}

func TestExecuteOpenDrawer(t *testing.T) {
	writer := &fakeWriter{}
	bus := events.NewBus()
	sub := bus.Subscribe(8)
	a := New("drawer-1", "Drawer 1", writer, 0, true, bus)

	result, err := a.Execute(context.Background(), command.DeviceCommand{ID: "cmd-1", Capability: device.CapOpenDrawer})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if result.Status != "completed" {
		t.Fatalf("status = %q, want completed", result.Status)
	}
	if string(writer.last) != string(PulseBytes(0)) {
		t.Fatalf("unexpected pulse bytes written: %v", writer.last)
	}
	select {
	case evt := <-sub.Queue.C():
		if evt.EventType != "drawer.opened" {
			t.Fatalf("event type = %q, want drawer.opened", evt.EventType)
		}
	default:
		t.Fatal("expected a drawer.opened event")
	}
}

func TestExecuteRejectsUnsupportedCapability(t *testing.T) {
	a := New("drawer-1", "Drawer 1", &fakeWriter{}, 0, true, events.NewBus())
	if _, err := a.Execute(context.Background(), command.DeviceCommand{Capability: device.CapPrint}); err == nil {
		t.Fatal("expected error for unsupported capability")
	}
}

func TestExecutePropagatesWriterFailure(t *testing.T) {
	writer := &fakeWriter{err: errors.New("printer offline")}
	a := New("drawer-1", "Drawer 1", writer, 0, true, events.NewBus())
	result, err := a.Execute(context.Background(), command.DeviceCommand{ID: "cmd-1", Capability: device.CapOpenDrawer})
	if err == nil {
		t.Fatal("expected error to propagate")
	}
	if result.Status != "failed" {
		t.Fatalf("status = %q, want failed", result.Status)
	}
}
