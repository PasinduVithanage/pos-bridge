//go:build !windows

package serial

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/terracode/pos-device-bridge/internal/adapters"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/escpos"
	"github.com/terracode/pos-device-bridge/internal/events"
)

type payload struct {
	Text, DataBase64, Value string
	Lines                   int
}
type Adapter struct {
	d   device.Device
	cfg config.SerialDevice
	bus *events.Bus
}

func New(cfg config.SerialDevice, bus *events.Bus) (adapters.Adapter, error) {
	t := device.Type(strings.ToLower(cfg.DeviceType))
	caps := []device.Capability{device.CapDeviceStatus}
	switch t {
	case device.TypePrinter:
		caps = append(caps, device.CapPrint)
		if strings.EqualFold(cfg.Profile, "escpos") {
			caps = append(caps, device.CapPrintBarcode, device.CapPrintQR, device.CapCutPaper, device.CapFeedPaper)
		}
	case device.TypeScanner:
		caps = append(caps, device.CapScan)
	case device.TypeCashDrawer:
		caps = append(caps, device.CapOpenDrawer)
	case device.TypePaymentTerminal:
		caps = append(caps, device.CapPayment, device.CapPaymentCancel, device.CapPaymentStatus)
	default:
		return nil, errors.New("unsupported serial device type")
	}
	return &Adapter{cfg: cfg, bus: bus, d: device.Device{ID: cfg.ID, Name: cfg.Name, Type: t, Transport: device.TransportSerial, Capabilities: caps, Identity: device.Identity{COMPort: cfg.Port, DeviceClass: "Serial " + cfg.DeviceType}, ExposeToWebsite: cfg.ExposeToWebsite, Status: "configured; opened on command"}}, nil
}
func (a *Adapter) Device() device.Device { return a.d }
func (a *Adapter) Close() error          { return nil }
func (a *Adapter) Execute(ctx context.Context, c command.DeviceCommand) (command.Result, error) {
	var p payload
	if len(c.Payload) > 0 && string(c.Payload) != "null" {
		if err := json.Unmarshal(c.Payload, &p); err != nil {
			return command.Result{}, errors.New("serial payload must be an object")
		}
	}
	var data []byte
	read := false
	switch c.Capability {
	case device.CapPrint:
		data = []byte(p.Text)
		if p.DataBase64 != "" {
			var err error
			data, err = base64.StdEncoding.DecodeString(p.DataBase64)
			if err != nil {
				return command.Result{}, errors.New("dataBase64 is invalid")
			}
		}
	case device.CapPrintBarcode:
		var err error
		data, err = escpos.Code128(p.Value)
		if err != nil {
			return command.Result{}, err
		}
	case device.CapPrintQR:
		var err error
		data, err = escpos.QR(p.Value)
		if err != nil {
			return command.Result{}, err
		}
	case device.CapCutPaper:
		data = escpos.Cut()
	case device.CapFeedPaper:
		data = escpos.Feed(p.Lines)
	case device.CapOpenDrawer:
		data = []byte{0x1b, 0x70, 0, 0x19, 0xfa}
	case device.CapScan:
		read = true
	case device.CapPayment, device.CapPaymentCancel, device.CapPaymentStatus:
		data = []byte(p.Text)
		if p.DataBase64 != "" {
			var err error
			data, err = base64.StdEncoding.DecodeString(p.DataBase64)
			if err != nil {
				return command.Result{}, errors.New("dataBase64 is invalid")
			}
		}
		read = true
	default:
		return command.Result{}, errors.New("capability not supported")
	}
	response, err := a.exchange(ctx, data, read)
	if err != nil {
		return command.Result{CommandID: c.ID, Status: "failed"}, err
	}
	if read {
		a.emit("serial.data", c.CorrelationID, map[string]string{"dataBase64": base64.StdEncoding.EncodeToString(response), "text": string(response)})
		return command.Result{CommandID: c.ID, Status: "response_received", Message: base64.StdEncoding.EncodeToString(response)}, nil
	}
	a.emit("serial.sent", c.CorrelationID, map[string]int{"bytes": len(data)})
	return command.Result{CommandID: c.ID, Status: "completed"}, nil
}
func (a *Adapter) exchange(ctx context.Context, data []byte, read bool) ([]byte, error) {
	flag := "-F"
	if runtime.GOOS == "darwin" {
		flag = "-f"
	}
	args := []string{flag, a.cfg.Port, strconv.Itoa(a.cfg.BaudRate)}
	if a.cfg.DataBits == 7 {
		args = append(args, "cs7")
	} else {
		args = append(args, "cs8")
	}
	if a.cfg.StopBits == 2 {
		args = append(args, "cstopb")
	} else {
		args = append(args, "-cstopb")
	}
	switch strings.ToUpper(a.cfg.Parity) {
	case "EVEN":
		args = append(args, "parenb", "-parodd")
	case "ODD":
		args = append(args, "parenb", "parodd")
	default:
		args = append(args, "-parenb")
	}
	args = append(args, "-ixon", "-ixoff", "-crtscts", "raw")
	if output, err := exec.CommandContext(ctx, "stty", args...).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("configure %s: %s", a.cfg.Port, strings.TrimSpace(string(output)))
	}
	f, err := os.OpenFile(a.cfg.Port, os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", a.cfg.Port, err)
	}
	defer f.Close()
	if len(data) > 0 {
		if _, err = f.Write(data); err != nil {
			return nil, err
		}
	}
	if !read {
		return nil, nil
	}
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	go func() { buf := make([]byte, 4096); n, e := f.Read(buf); done <- result{buf[:n], e} }()
	select {
	case value := <-done:
		if value.err != nil {
			return nil, value.err
		}
		if len(value.data) == 0 {
			return nil, errors.New("serial device returned no data")
		}
		return value.data, nil
	case <-ctx.Done():
		_ = f.Close()
		return nil, ctx.Err()
	}
}
func (a *Adapter) emit(kind, correlation string, data any) {
	a.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: a.d.ID, DeviceType: a.d.Type, EventType: kind, CorrelationID: correlation, Data: data, Timestamp: time.Now().UTC()})
}
