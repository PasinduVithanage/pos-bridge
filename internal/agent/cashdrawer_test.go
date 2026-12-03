package agent

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/device"
)

func TestRuntimeOpensDrawerThroughConfiguredPrinter(t *testing.T) {
	t.Setenv("POSBRIDGE_CONFIG_DIR", t.TempDir())

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	received := make(chan []byte, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, 64)
		n, _ := conn.Read(buf)
		received <- buf[:n]
	}()

	cfg := config.Default()
	cfg.NetworkPrinters = []config.NetworkPrinter{{ID: "printer-1", Name: "Kitchen", Address: listener.Addr().String()}}
	cfg.CashDrawers = []config.CashDrawer{{ID: "drawer-1", Name: "Drawer 1", PrinterID: "printer-1", Pin: 0, ExposeToWebsite: true}}
	if err := config.EnsureAdminToken(&cfg); err != nil {
		t.Fatalf("admin token: %v", err)
	}

	rt, err := NewRuntime(cfg, "")
	if err != nil {
		t.Fatalf("NewRuntime: %v", err)
	}
	defer rt.logWriter.Close()

	d, ok := rt.Registry.Get("drawer-1")
	if !ok {
		t.Fatal("cash drawer was not registered")
	}
	if d.Type != device.TypeCashDrawer || !d.HasCapability(device.CapOpenDrawer) {
		t.Fatalf("unexpected drawer device: %+v", d)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result, err := rt.Router.Execute(ctx, command.DeviceCommand{ID: "cmd-1", DeviceID: "drawer-1", Capability: device.CapOpenDrawer}, false)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Status != "completed" {
		t.Fatalf("status = %q, want completed", result.Status)
	}

	select {
	case got := <-received:
		want := []byte{0x1B, 0x70, 0x00, 0x19, 0xFA}
		if string(got) != string(want) {
			t.Fatalf("printer received %v, want %v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("printer never received the drawer pulse")
	}
}
