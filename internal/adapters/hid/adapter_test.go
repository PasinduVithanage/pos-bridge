package hid

import (
	"context"
	"testing"
	"time"

	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
)

func TestStreamStartStopIsCancellableWhenDeviceIsAbsent(t *testing.T) {
	value, err := New(config.HIDDevice{ID: "hid-1", Name: "Scanner", DeviceType: "scanner", Path: "missing-hid-device", ReportSize: 64}, events.NewBus())
	if err != nil {
		t.Fatal(err)
	}
	a := value.(*Adapter)
	result, err := a.Execute(context.Background(), command.DeviceCommand{ID: "start", Capability: device.CapStartStream})
	if err != nil || result.Status != "stream_started" {
		t.Fatalf("start result=%+v err=%v", result, err)
	}
	time.Sleep(20 * time.Millisecond)
	result, err = a.Execute(context.Background(), command.DeviceCommand{ID: "stop", Capability: device.CapStopStream})
	if err != nil || result.Status != "stream_stopped" {
		t.Fatalf("stop result=%+v err=%v", result, err)
	}
	if err = a.Close(); err != nil {
		t.Fatal(err)
	}
}
