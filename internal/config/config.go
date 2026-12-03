package config

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
)

const DefaultAddress = "127.0.0.1:17321"

type Theme string

const (
	ThemeSystem Theme = "system"
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"
)

type PermissionMode string

const (
	AllowAllTime PermissionMode = "ALLOW_ALL_TIME"
	AskEveryTime PermissionMode = "ASK_EVERY_TIME"
	Denied       PermissionMode = "DENIED"
)

type Config struct {
	Address               string            `json:"address"`
	Theme                 Theme             `json:"theme"`
	PermissionMode        PermissionMode    `json:"permissionMode"`
	ApprovedOrigins       []string          `json:"approvedOrigins"`
	LogMaxBytes           int64             `json:"logMaxBytes"`
	LogRetained           int               `json:"logRetained"`
	EventQueueSize        int               `json:"eventQueueSize"`
	PrintQueueSize        int               `json:"printQueueSize"`
	AdminToken            string            `json:"adminToken"`
	NetworkPrinters       []NetworkPrinter  `json:"networkPrinters,omitempty"`
	CashDrawers           []CashDrawer      `json:"cashDrawers,omitempty"`
	SerialDevices         []SerialDevice    `json:"serialDevices,omitempty"`
	HIDDevices            []HIDDevice       `json:"hidDevices,omitempty"`
	USBDevices            []USBDevice       `json:"usbDevices,omitempty"`
	DeviceVisibility      map[string]bool   `json:"deviceVisibility,omitempty"`
	RequireSignedCommands bool              `json:"requireSignedCommands,omitempty"`
	OriginPublicKeys      map[string]string `json:"originPublicKeys,omitempty"`
}

type NetworkPrinter struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Address         string `json:"address"`
	ExposeToWebsite bool   `json:"exposeToWebsite"`
}

// CashDrawer describes a drawer wired through a printer's RJ11/DK port.
// PrinterID must match an existing NetworkPrinter ID, or a discovered
// Windows printer queue ID (visible via GET /v1/devices once that printer
// has been seen at least once).
type CashDrawer struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	PrinterID       string `json:"printerId"`
	Pin             int    `json:"pin"`
	ExposeToWebsite bool   `json:"exposeToWebsite"`
}

// SerialDevice configures a standard COM-port device. DeviceType is printer,
// scanner, cash_drawer, or payment_terminal. Profile may be raw or escpos.
type SerialDevice struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	DeviceType      string `json:"deviceType"`
	Port            string `json:"port"`
	BaudRate        int    `json:"baudRate"`
	DataBits        int    `json:"dataBits"`
	StopBits        int    `json:"stopBits"`
	Parity          string `json:"parity"`
	Profile         string `json:"profile"`
	ExposeToWebsite bool   `json:"exposeToWebsite"`
}

// HIDDevice configures a raw HID interface. Path is the Windows HID device
// interface path (for example \\?\hid#...) or a POSIX hidraw device path.
// ReportSize includes the report ID byte when the device uses report IDs.
type HIDDevice struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	DeviceType      string `json:"deviceType"`
	Path            string `json:"path"`
	ReportSize      int    `json:"reportSize"`
	StreamOnStart   bool   `json:"streamOnStart"`
	ExposeToWebsite bool   `json:"exposeToWebsite"`
}

// USBDevice configures a WinUSB interface. Path is a Windows device interface
// path for hardware bound to WinUSB. Endpoint values are USB pipe IDs such as
// 0x81 (IN) and 0x01 (OUT).
type USBDevice struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	DeviceType      string `json:"deviceType"`
	Path            string `json:"path"`
	InEndpoint      int    `json:"inEndpoint"`
	OutEndpoint     int    `json:"outEndpoint"`
	TransferSize    int    `json:"transferSize"`
	ExposeToWebsite bool   `json:"exposeToWebsite"`
}

func Default() Config {
	return Config{Address: DefaultAddress, Theme: ThemeSystem, PermissionMode: AskEveryTime, ApprovedOrigins: []string{"http://127.0.0.1", "http://localhost", "http://127.0.0.1:3000", "http://localhost:3000"}, LogMaxBytes: 5 << 20, LogRetained: 4, EventQueueSize: 128, PrintQueueSize: 64}
}
func EnsureAdminToken(c *Config) error {
	if len(c.AdminToken) >= 32 {
		return nil
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	c.AdminToken = base64.RawURLEncoding.EncodeToString(b)
	return nil
}
func (c Config) Validate() error {
	if !strings.HasPrefix(c.Address, "127.0.0.1:") {
		return errors.New("address must bind to 127.0.0.1")
	}
	if c.EventQueueSize < 8 || c.EventQueueSize > 4096 {
		return errors.New("event queue size out of range")
	}
	if c.PrintQueueSize < 1 || c.PrintQueueSize > 1024 {
		return errors.New("print queue size out of range")
	}
	if c.LogMaxBytes < 1024 || c.LogRetained < 1 || c.LogRetained > 10 {
		return errors.New("log limits out of range")
	}
	seenPrinters := make(map[string]struct{}, len(c.NetworkPrinters))
	for _, printer := range c.NetworkPrinters {
		if strings.TrimSpace(printer.ID) == "" || strings.TrimSpace(printer.Name) == "" {
			return errors.New("network printer id and name are required")
		}
		if _, ok := seenPrinters[printer.ID]; ok {
			return errors.New("network printer ids must be unique")
		}
		seenPrinters[printer.ID] = struct{}{}
		if _, _, err := net.SplitHostPort(printer.Address); err != nil {
			return errors.New("network printer address must be host:port")
		}
	}
	seenDrawers := make(map[string]struct{}, len(c.CashDrawers))
	for _, drawer := range c.CashDrawers {
		if strings.TrimSpace(drawer.ID) == "" || strings.TrimSpace(drawer.Name) == "" {
			return errors.New("cash drawer id and name are required")
		}
		if _, ok := seenDrawers[drawer.ID]; ok {
			return errors.New("cash drawer ids must be unique")
		}
		seenDrawers[drawer.ID] = struct{}{}
		if strings.TrimSpace(drawer.PrinterID) == "" {
			return errors.New("cash drawer printerId is required")
		}
		if drawer.Pin != 0 && drawer.Pin != 1 {
			return errors.New("cash drawer pin must be 0 (pin 2) or 1 (pin 5)")
		}
	}
	seenSerial := make(map[string]struct{}, len(c.SerialDevices))
	for _, serial := range c.SerialDevices {
		if strings.TrimSpace(serial.ID) == "" || strings.TrimSpace(serial.Name) == "" {
			return errors.New("serial device id and name are required")
		}
		if _, ok := seenSerial[serial.ID]; ok {
			return errors.New("serial device ids must be unique")
		}
		seenSerial[serial.ID] = struct{}{}
		typeName := strings.ToLower(serial.DeviceType)
		if typeName != "printer" && typeName != "scanner" && typeName != "cash_drawer" && typeName != "payment_terminal" {
			return errors.New("serial deviceType is invalid")
		}
		port := strings.ToUpper(strings.TrimSpace(serial.Port))
		if (!strings.HasPrefix(port, "COM") || len(port) < 4) && !strings.HasPrefix(strings.TrimSpace(serial.Port), "/dev/") {
			return errors.New("serial port must be COM3 or an absolute /dev path")
		}
		if serial.BaudRate < 110 || serial.BaudRate > 4000000 {
			return errors.New("serial baudRate is out of range")
		}
		if serial.DataBits != 7 && serial.DataBits != 8 {
			return errors.New("serial dataBits must be 7 or 8")
		}
		if serial.StopBits != 1 && serial.StopBits != 2 {
			return errors.New("serial stopBits must be 1 or 2")
		}
		parity := strings.ToUpper(serial.Parity)
		if parity != "NONE" && parity != "ODD" && parity != "EVEN" {
			return errors.New("serial parity must be NONE, ODD, or EVEN")
		}
		profile := strings.ToLower(serial.Profile)
		if profile != "raw" && profile != "escpos" {
			return errors.New("serial profile must be raw or escpos")
		}
	}
	seenHardware := make(map[string]struct{}, len(c.HIDDevices)+len(c.USBDevices))
	for _, hid := range c.HIDDevices {
		if err := validateRawDevice(hid.ID, hid.Name, hid.DeviceType, hid.Path, "HID"); err != nil {
			return err
		}
		if _, ok := seenHardware[hid.ID]; ok {
			return errors.New("HID and USB device ids must be unique")
		}
		seenHardware[hid.ID] = struct{}{}
		if hid.ReportSize < 1 || hid.ReportSize > 65536 {
			return errors.New("HID reportSize must be between 1 and 65536")
		}
	}
	for _, usb := range c.USBDevices {
		if err := validateRawDevice(usb.ID, usb.Name, usb.DeviceType, usb.Path, "USB"); err != nil {
			return err
		}
		if _, ok := seenHardware[usb.ID]; ok {
			return errors.New("HID and USB device ids must be unique")
		}
		seenHardware[usb.ID] = struct{}{}
		if usb.InEndpoint < 0 || usb.InEndpoint > 255 || usb.OutEndpoint < 0 || usb.OutEndpoint > 255 {
			return errors.New("USB endpoints must be between 0 and 255")
		}
		if usb.InEndpoint != 0 && usb.InEndpoint&0x80 == 0 {
			return errors.New("USB inEndpoint must have the IN direction bit, for example 0x81")
		}
		if usb.OutEndpoint&0x80 != 0 {
			return errors.New("USB outEndpoint must not have the IN direction bit, for example 0x01")
		}
		if usb.InEndpoint == 0 && usb.OutEndpoint == 0 {
			return errors.New("USB device requires an IN or OUT endpoint")
		}
		if usb.TransferSize < 1 || usb.TransferSize > 1048576 {
			return errors.New("USB transferSize must be between 1 and 1048576")
		}
	}
	allDeviceIDs := make(map[string]struct{}, len(c.NetworkPrinters)+len(c.CashDrawers)+len(c.SerialDevices)+len(c.HIDDevices)+len(c.USBDevices))
	for _, id := range configuredDeviceIDs(c) {
		if _, exists := allDeviceIDs[id]; exists {
			return errors.New("configured device ids must be unique across all transports")
		}
		allDeviceIDs[id] = struct{}{}
	}
	if c.RequireSignedCommands && len(c.OriginPublicKeys) == 0 {
		return errors.New("originPublicKeys are required when signed commands are enabled")
	}
	for origin, key := range c.OriginPublicKeys {
		if strings.TrimSpace(origin) == "" || strings.TrimSpace(key) == "" {
			return errors.New("command signing origin and public key are required")
		}
		decoded, err := base64.StdEncoding.DecodeString(key)
		if err != nil || len(decoded) != 32 {
			return errors.New("command signing public keys must be base64 Ed25519 keys")
		}
	}
	return nil
}

func configuredDeviceIDs(c Config) []string {
	ids := make([]string, 0, len(c.NetworkPrinters)+len(c.CashDrawers)+len(c.SerialDevices)+len(c.HIDDevices)+len(c.USBDevices))
	for _, value := range c.NetworkPrinters {
		ids = append(ids, value.ID)
	}
	for _, value := range c.CashDrawers {
		ids = append(ids, value.ID)
	}
	for _, value := range c.SerialDevices {
		ids = append(ids, value.ID)
	}
	for _, value := range c.HIDDevices {
		ids = append(ids, value.ID)
	}
	for _, value := range c.USBDevices {
		ids = append(ids, value.ID)
	}
	return ids
}

func validateRawDevice(id, name, typeName, path, label string) error {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" {
		return errors.New(label + " device id and name are required")
	}
	typeName = strings.ToLower(strings.TrimSpace(typeName))
	if typeName != "printer" && typeName != "scanner" && typeName != "cash_drawer" && typeName != "payment_terminal" {
		return errors.New(label + " deviceType is invalid")
	}
	if strings.TrimSpace(path) == "" {
		return errors.New(label + " device path is required")
	}
	return nil
}
func Dir() (string, error) {
	if override := os.Getenv("POSBRIDGE_CONFIG_DIR"); override != "" {
		return filepath.Abs(override)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "POS Device Bridge"), nil
}
func Path() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}
func Load(path string) (Config, error) {
	c := Default()
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	return c, c.Validate()
}
func Save(path string, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
