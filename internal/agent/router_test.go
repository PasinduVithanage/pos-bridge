package agent

import (
	"context"
	"testing"

	"github.com/terracode/pos-device-bridge/internal/adapters/virtual"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
)

func TestRouterUsesLiveVisibility(t *testing.T) {
	registry := device.NewRegistry()
	router := NewRouter(registry)
	bus := events.NewBus()
	var printer *virtual.Adapter
	for _, current := range virtual.Devices(bus) {
		if current.Device().ID == "virtual-receipt-printer" {
			printer = current
			break
		}
	}
	if printer == nil {
		t.Fatal("virtual printer missing")
	}
	router.Register(printer)
	if err := registry.SetVisibility(printer.Device().ID, false); err != nil {
		t.Fatal(err)
	}
	_, err := router.Execute(context.Background(), command.DeviceCommand{ID: "print", DeviceID: printer.Device().ID, Capability: device.CapPrint}, true)
	if err == nil {
		t.Fatal("browser command bypassed live visibility")
	}
}
