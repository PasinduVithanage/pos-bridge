//go:build !windows

package windowsprinter

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/terracode/pos-device-bridge/internal/adapters"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
)

const maxCUPSPayload = 16 << 20

type payload struct{ Text, DataBase64, DocumentName, Format string }
type Adapter struct {
	d   device.Device
	bus *events.Bus
}

func Discover(bus *events.Bus, _ int) ([]adapters.Adapter, error) {
	output, err := exec.Command("lpstat", "-p").Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("CUPS lpstat command is not installed")
		}
		if len(bytes.TrimSpace(output)) == 0 {
			return nil, nil
		}
		return nil, fmt.Errorf("discover CUPS printers: %w", err)
	}
	var out []adapters.Adapter
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "printer" {
			continue
		}
		name := fields[1]
		sum := sha256.Sum256([]byte(strings.ToLower(name)))
		d := device.Device{ID: "cups-printer-" + hex.EncodeToString(sum[:8]), Name: name, Type: device.TypePrinter, Transport: device.TransportCUPS, Capabilities: []device.Capability{device.CapPrint, device.CapPrintDocument, device.CapPrintPDF, device.CapPrintImage, device.CapDeviceStatus}, Identity: device.Identity{PrinterQueue: name, DeviceClass: "CUPS Printer"}, Connected: true, Status: "ready"}
		out = append(out, &Adapter{d: d, bus: bus})
	}
	return out, nil
}
func (a *Adapter) Device() device.Device { return a.d }
func (a *Adapter) Close() error          { return nil }
func (a *Adapter) Execute(ctx context.Context, c command.DeviceCommand) (command.Result, error) {
	if c.Capability != device.CapPrint && c.Capability != device.CapPrintDocument && c.Capability != device.CapPrintPDF && c.Capability != device.CapPrintImage {
		return command.Result{}, errors.New("capability not supported")
	}
	var p payload
	if err := json.Unmarshal(c.Payload, &p); err != nil {
		return command.Result{}, errors.New("print payload must be an object")
	}
	data := []byte(p.Text)
	if p.DataBase64 != "" {
		decoded, err := base64.StdEncoding.DecodeString(p.DataBase64)
		if err != nil {
			return command.Result{}, errors.New("dataBase64 is invalid")
		}
		data = decoded
	}
	if len(data) == 0 || len(data) > maxCUPSPayload {
		return command.Result{}, errors.New("print payload must contain 1 byte to 16 MiB")
	}
	args := []string{"-d", a.d.Identity.PrinterQueue}
	if c.Capability == device.CapPrint {
		args = append(args, "-o", "raw")
	}
	if p.DocumentName != "" {
		args = append(args, "-t", p.DocumentName)
	}
	cmd := exec.CommandContext(ctx, "lp", args...)
	cmd.Stdin = bytes.NewReader(data)
	result, err := cmd.CombinedOutput()
	if err != nil {
		a.emit("print.failed", c.CorrelationID, map[string]string{"error": strings.TrimSpace(string(result))})
		return command.Result{CommandID: c.ID, Status: "failed"}, fmt.Errorf("CUPS print: %w", err)
	}
	a.emit("print.completed", c.CorrelationID, nil)
	return command.Result{CommandID: c.ID, Status: "completed", Message: strings.TrimSpace(string(result))}, nil
}
func (a *Adapter) emit(kind, correlation string, data any) {
	a.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: a.d.ID, DeviceType: a.d.Type, EventType: kind, CorrelationID: correlation, Data: data, Timestamp: time.Now().UTC()})
}
