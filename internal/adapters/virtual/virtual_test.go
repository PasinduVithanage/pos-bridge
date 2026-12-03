package virtual

import (
	"context"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
	"testing"
	"time"
)

func TestScanEmitsEvent(t *testing.T) {
	b := events.NewBus()
	sub := b.Subscribe(4)
	defer b.Unsubscribe(sub.ID)
	var scanner *Adapter
	for _, a := range Devices(b) {
		if a.Device().ID == "virtual-barcode-scanner" {
			scanner = a
		}
	}
	if scanner == nil {
		t.Fatal("scanner missing")
	}
	_, err := scanner.Execute(context.Background(), command.DeviceCommand{ID: "c", Capability: device.CapScan})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-sub.Queue.C():
		if e.EventType != "scanner.scan" {
			t.Fatalf("event=%s", e.EventType)
		}
	case <-time.After(time.Second):
		t.Fatal("event timeout")
	}
}
