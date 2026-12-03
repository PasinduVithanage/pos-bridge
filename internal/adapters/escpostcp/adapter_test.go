package escpostcp

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"testing"
	"time"

	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
)

func TestPrintWritesToTCPPrinter(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	received := make(chan string, 1)
	go func() {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		defer connection.Close()
		data, _ := io.ReadAll(connection)
		received <- string(data)
	}()
	a := New(config.NetworkPrinter{ID: "tcp-test", Name: "TCP Test", Address: listener.Addr().String()}, events.NewBus(), 2)
	defer a.Close()
	payload, _ := json.Marshal(map[string]string{"text": "receipt"})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	result, err := a.Execute(ctx, command.DeviceCommand{ID: "job", Capability: device.CapPrint, Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "completed" {
		t.Fatalf("status=%s", result.Status)
	}
	select {
	case value := <-received:
		if value != "receipt" {
			t.Fatalf("received=%q", value)
		}
	case <-ctx.Done():
		t.Fatal("printer did not receive data")
	}
}

func TestFailureStartsBackoff(t *testing.T) {
	a := New(config.NetworkPrinter{ID: "offline", Name: "Offline", Address: "127.0.0.1:1"}, events.NewBus(), 1)
	defer a.Close()
	payload, _ := json.Marshal(map[string]string{"text": "receipt"})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _ = a.Execute(ctx, command.DeviceCommand{ID: "one", Capability: device.CapPrint, Payload: payload})
	_, err := a.Execute(ctx, command.DeviceCommand{ID: "two", Capability: device.CapPrint, Payload: payload})
	if err == nil {
		t.Fatal("backoff was not enforced")
	}
}
