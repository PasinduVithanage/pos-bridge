package benchmarks

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/terracode/pos-device-bridge/internal/adapters/virtual"
	"github.com/terracode/pos-device-bridge/internal/auth"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
)

func findAdapter(t *testing.T, id string, bus *events.Bus) *virtual.Adapter {
	t.Helper()
	for _, adapter := range virtual.Devices(bus) {
		if adapter.Device().ID == id {
			return adapter
		}
	}
	t.Fatalf("adapter %s missing", id)
	return nil
}

func TestThousandVirtualScansRemainBounded(t *testing.T) {
	bus := events.NewBus()
	subscription := bus.Subscribe(128)
	defer bus.Unsubscribe(subscription.ID)
	scanner := findAdapter(t, "virtual-barcode-scanner", bus)
	payload, _ := json.Marshal(map[string]string{"value": "123456789"})
	for i := 0; i < 1000; i++ {
		if _, err := scanner.Execute(context.Background(), command.DeviceCommand{ID: "scan", Capability: device.CapScan, Payload: payload}); err != nil {
			t.Fatal(err)
		}
	}
	if subscription.Queue.Len() != subscription.Queue.Cap() {
		t.Fatalf("queue len=%d cap=%d", subscription.Queue.Len(), subscription.Queue.Cap())
	}
	if subscription.Queue.Dropped() != 872 {
		t.Fatalf("dropped=%d", subscription.Queue.Dropped())
	}
}

func TestFiveHundredVirtualPrints(t *testing.T) {
	bus := events.NewBus()
	printer := findAdapter(t, "virtual-receipt-printer", bus)
	for i := 0; i < 500; i++ {
		if _, err := printer.Execute(context.Background(), command.DeviceCommand{ID: "print", Capability: device.CapPrint}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestThousandSessionsCapAtSixtyFour(t *testing.T) {
	store := auth.NewStore(time.Hour, 64)
	for i := 0; i < 1000; i++ {
		if _, err := store.Create("http://localhost"); err != nil {
			t.Fatal(err)
		}
	}
	if store.Count() != 64 {
		t.Fatalf("sessions=%d", store.Count())
	}
}

func BenchmarkVirtualScan(b *testing.B) {
	bus := events.NewBus()
	var scanner *virtual.Adapter
	for _, adapter := range virtual.Devices(bus) {
		if adapter.Device().ID == "virtual-barcode-scanner" {
			scanner = adapter
			break
		}
	}
	if scanner == nil {
		b.Fatal("virtual scanner missing")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = scanner.Execute(context.Background(), command.DeviceCommand{ID: "scan", Capability: device.CapScan})
	}
}
