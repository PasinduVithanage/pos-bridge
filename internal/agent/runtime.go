package agent

import (
	"context"
	"errors"
	"fmt"
	"github.com/terracode/pos-device-bridge/internal/adapters"
	"github.com/terracode/pos-device-bridge/internal/adapters/cashdrawer"
	"github.com/terracode/pos-device-bridge/internal/adapters/escpostcp"
	"github.com/terracode/pos-device-bridge/internal/adapters/hid"
	"github.com/terracode/pos-device-bridge/internal/adapters/rawusb"
	serialadapter "github.com/terracode/pos-device-bridge/internal/adapters/serial"
	"github.com/terracode/pos-device-bridge/internal/adapters/virtual"
	"github.com/terracode/pos-device-bridge/internal/adapters/windowsprinter"
	"github.com/terracode/pos-device-bridge/internal/api"
	"github.com/terracode/pos-device-bridge/internal/auth"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
	"github.com/terracode/pos-device-bridge/internal/logging"
	"github.com/terracode/pos-device-bridge/internal/permissions"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Runtime struct {
	Config     config.Config
	ConfigPath string
	Registry   *device.Registry
	Bus        *events.Bus
	Router     *Router
	API        *api.Server
	logWriter  *logging.RotatingWriter
	logger     *log.Logger
	discoverMu sync.Mutex
}

func NewRuntime(cfg config.Config, configPath string) (*Runtime, error) {
	dir, err := config.Dir()
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	lw, err := logging.New(filepath.Join(dir, "agent.log"), cfg.LogMaxBytes, cfg.LogRetained)
	if err != nil {
		return nil, err
	}
	logger := log.New(lw, "", log.Ldate|log.Ltime|log.LUTC)
	reg := device.NewRegistry()
	bus := events.NewBus()
	router := NewRouter(reg)
	for _, a := range virtual.Devices(bus) {
		router.Register(a)
	}
	for _, printer := range cfg.NetworkPrinters {
		router.Register(escpostcp.New(printer, bus, cfg.PrintQueueSize))
	}
	for _, serialConfig := range cfg.SerialDevices {
		adapter, serialErr := serialadapter.New(serialConfig, bus)
		if serialErr != nil {
			logger.Printf("serial device %s skipped: %v", serialConfig.ID, serialErr)
			continue
		}
		router.Register(adapter)
	}
	for _, hidConfig := range cfg.HIDDevices {
		adapter, hidErr := hid.New(hidConfig, bus)
		if hidErr != nil {
			logger.Printf("HID device %s skipped: %v", hidConfig.ID, hidErr)
			continue
		}
		router.Register(adapter)
	}
	for _, usbConfig := range cfg.USBDevices {
		adapter, usbErr := rawusb.New(usbConfig, bus)
		if usbErr != nil {
			logger.Printf("USB device %s skipped: %v", usbConfig.ID, usbErr)
			continue
		}
		router.Register(adapter)
	}
	for id, visible := range cfg.DeviceVisibility {
		_ = reg.SetVisibility(id, visible)
	}
	sessions := auth.NewStore(30*time.Minute, 64)
	p := permissions.New(cfg.PermissionMode, cfg.ApprovedOrigins)
	var configMu sync.Mutex
	persistPermissions := func(mode config.PermissionMode, origins []string) error {
		configMu.Lock()
		defer configMu.Unlock()
		latest, err := config.Load(configPath)
		if err != nil {
			return err
		}
		latest.PermissionMode = mode
		latest.ApprovedOrigins = append([]string(nil), origins...)
		return config.Save(configPath, latest)
	}
	persistVisibility := func(id string, visible bool) error {
		configMu.Lock()
		defer configMu.Unlock()
		latest, err := config.Load(configPath)
		if err != nil {
			return err
		}
		if latest.DeviceVisibility == nil {
			latest.DeviceVisibility = make(map[string]bool)
		}
		latest.DeviceVisibility[id] = visible
		return config.Save(configPath, latest)
	}
	server := api.New(cfg.Address, reg, router, bus, sessions, p, logger, cfg.AdminToken, persistPermissions, persistVisibility)
	runtime := &Runtime{Config: cfg, ConfigPath: configPath, Registry: reg, Bus: bus, Router: router, API: server, logWriter: lw, logger: logger}
	server.SetDeviceDiscovery(runtime.DiscoverWindowsPrinters)
	server.SetSerialConfiguration(runtime.SerialDevices, runtime.UpdateSerialDevices)
	server.SetHIDConfiguration(runtime.HIDDevices, runtime.UpdateHIDDevices)
	server.SetUSBConfiguration(runtime.USBDevices, runtime.UpdateUSBDevices)
	server.SetCommandSigning(cfg.RequireSignedCommands, cfg.OriginPublicKeys)
	runtime.DiscoverWindowsPrinters()
	return runtime, nil
}

func (r *Runtime) HIDDevices() []config.HIDDevice {
	r.discoverMu.Lock()
	defer r.discoverMu.Unlock()
	return append([]config.HIDDevice(nil), r.Config.HIDDevices...)
}

func (r *Runtime) UpdateHIDDevices(values []config.HIDDevice) error {
	r.discoverMu.Lock()
	defer r.discoverMu.Unlock()
	latest, err := config.Load(r.ConfigPath)
	if err != nil {
		return err
	}
	latest.HIDDevices = append([]config.HIDDevice(nil), values...)
	if err = latest.Validate(); err != nil {
		return err
	}
	created := make([]adapters.Adapter, 0, len(values))
	for _, value := range values {
		a, createErr := hid.New(value, r.Bus)
		if createErr != nil {
			return fmt.Errorf("HID device %s: %w", value.ID, createErr)
		}
		created = append(created, a)
	}
	if err = config.Save(r.ConfigPath, latest); err != nil {
		return err
	}
	for _, old := range r.Config.HIDDevices {
		r.Router.Remove(old.ID)
	}
	for _, a := range created {
		r.Router.Register(a)
	}
	r.Config = latest
	r.logger.Printf("updated %d HID device configurations", len(values))
	return nil
}

func (r *Runtime) USBDevices() []config.USBDevice {
	r.discoverMu.Lock()
	defer r.discoverMu.Unlock()
	return append([]config.USBDevice(nil), r.Config.USBDevices...)
}

func (r *Runtime) UpdateUSBDevices(values []config.USBDevice) error {
	r.discoverMu.Lock()
	defer r.discoverMu.Unlock()
	latest, err := config.Load(r.ConfigPath)
	if err != nil {
		return err
	}
	latest.USBDevices = append([]config.USBDevice(nil), values...)
	if err = latest.Validate(); err != nil {
		return err
	}
	created := make([]adapters.Adapter, 0, len(values))
	for _, value := range values {
		a, createErr := rawusb.New(value, r.Bus)
		if createErr != nil {
			return fmt.Errorf("USB device %s: %w", value.ID, createErr)
		}
		created = append(created, a)
	}
	if err = config.Save(r.ConfigPath, latest); err != nil {
		return err
	}
	for _, old := range r.Config.USBDevices {
		r.Router.Remove(old.ID)
	}
	for _, a := range created {
		r.Router.Register(a)
	}
	r.Config = latest
	r.logger.Printf("updated %d USB device configurations", len(values))
	return nil
}

func (r *Runtime) SerialDevices() []config.SerialDevice {
	r.discoverMu.Lock()
	defer r.discoverMu.Unlock()
	return append([]config.SerialDevice(nil), r.Config.SerialDevices...)
}

func (r *Runtime) UpdateSerialDevices(values []config.SerialDevice) error {
	r.discoverMu.Lock()
	defer r.discoverMu.Unlock()
	latest, err := config.Load(r.ConfigPath)
	if err != nil {
		return err
	}
	latest.SerialDevices = append([]config.SerialDevice(nil), values...)
	if err = latest.Validate(); err != nil {
		return err
	}
	created := make([]adapters.Adapter, 0, len(values))
	for _, value := range values {
		a, createErr := serialadapter.New(value, r.Bus)
		if createErr != nil {
			return fmt.Errorf("serial device %s: %w", value.ID, createErr)
		}
		created = append(created, a)
	}
	if err = config.Save(r.ConfigPath, latest); err != nil {
		return err
	}
	for _, old := range r.Config.SerialDevices {
		r.Router.Remove(old.ID)
	}
	for _, a := range created {
		r.Router.Register(a)
	}
	r.Config = latest
	r.logger.Printf("updated %d serial device configurations", len(values))
	return nil
}

// registerCashDrawers wires each configured cash drawer to the printer
// adapter it is physically attached to. A drawer is skipped (and logged)
// if its printer has not been registered yet, e.g. a Windows printer queue
// that has not been discovered.
func (r *Runtime) registerCashDrawers() {
	for _, cfg := range r.Config.CashDrawers {
		a, ok := r.Router.Get(cfg.PrinterID)
		if !ok {
			r.logger.Printf("cash drawer %s: printer %s not registered yet", cfg.ID, cfg.PrinterID)
			continue
		}
		writer, ok := a.(cashdrawer.RawWriter)
		if !ok {
			r.logger.Printf("cash drawer %s: printer %s cannot send raw pulses", cfg.ID, cfg.PrinterID)
			continue
		}
		r.Router.Register(cashdrawer.New(cfg.ID, cfg.Name, writer, cfg.Pin, cfg.ExposeToWebsite, r.Bus))
		if visible, ok := r.Config.DeviceVisibility[cfg.ID]; ok {
			_ = r.Registry.SetVisibility(cfg.ID, visible)
		}
	}
}

func (r *Runtime) SetPermissionMode(mode config.PermissionMode) error {
	return r.API.SetPermissionMode(mode)
}

func (r *Runtime) DiscoverWindowsPrinters() {
	r.discoverMu.Lock()
	defer r.discoverMu.Unlock()
	printers, err := windowsprinter.Discover(r.Bus, r.Config.PrintQueueSize)
	if err != nil {
		r.logger.Printf("windows printer discovery failed: %v", err)
		return
	}
	found := make(map[string]struct{}, len(printers))
	latest, _ := config.Load(r.ConfigPath)
	for _, printer := range printers {
		d := printer.Device()
		found[d.ID] = struct{}{}
		previous, existed := r.Registry.Get(d.ID)
		r.Router.Register(printer)
		if visible, ok := latest.DeviceVisibility[d.ID]; ok {
			_ = r.Registry.SetVisibility(d.ID, visible)
		}
		if !existed || !previous.Connected {
			r.Bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: d.ID, DeviceType: d.Type, EventType: "device.connected", Timestamp: time.Now().UTC()})
		}
	}
	for _, current := range r.Registry.List(false) {
		if current.Transport != device.TransportWindowsSpooler && current.Transport != device.TransportCUPS {
			continue
		}
		if _, ok := found[current.ID]; ok {
			continue
		}
		r.Router.Unregister(current.ID)
		_ = r.Registry.SetConnected(current.ID, false, "disconnected")
		r.Bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), DeviceID: current.ID, DeviceType: current.Type, EventType: "device.disconnected", Timestamp: time.Now().UTC()})
	}
	r.logger.Printf("reconciled %d Windows printer queues", len(printers))
	r.registerCashDrawers()
}
func (r *Runtime) Run(ctx context.Context) error {
	errC := make(chan error, 1)
	go func() { r.logger.Printf("agent listening on %s", r.Config.Address); errC <- r.API.ListenAndServe() }()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := r.API.Shutdown(shutdownCtx)
		r.Router.Close()
		_ = r.logWriter.Close()
		return err
	case err := <-errC:
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	}
}
