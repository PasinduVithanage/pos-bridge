package device

import (
	"errors"
	"sort"
	"sync"
	"time"
)

type Type string

const (
	TypePrinter         Type = "printer"
	TypeScanner         Type = "scanner"
	TypeCashDrawer      Type = "cash_drawer"
	TypePaymentTerminal Type = "payment_terminal"
)

type Transport string

const (
	TransportWindowsSpooler  Transport = "windows_spooler"
	TransportCUPS            Transport = "cups"
	TransportUSB             Transport = "usb"
	TransportUSBHID          Transport = "usb_hid"
	TransportUSBCDC          Transport = "usb_cdc"
	TransportSerial          Transport = "serial"
	TransportTCP             Transport = "tcp"
	TransportHTTP            Transport = "http"
	TransportHTTPS           Transport = "https"
	TransportWebSocket       Transport = "websocket"
	TransportBluetooth       Transport = "bluetooth_classic"
	TransportBluetoothLE     Transport = "bluetooth_le"
	TransportVendorSDK       Transport = "vendor_sdk"
	TransportPrinterAttached Transport = "printer_attached"
	TransportVirtual         Transport = "virtual"
)

type Capability string

const (
	CapPrint         Capability = "PRINT"
	CapPrintDocument Capability = "PRINT_DOCUMENT"
	CapPrintPDF      Capability = "PRINT_PDF"
	CapPrintImage    Capability = "PRINT_IMAGE"
	CapPrintHTML     Capability = "PRINT_HTML"
	CapCutPaper      Capability = "CUT_PAPER"
	CapFeedPaper     Capability = "FEED_PAPER"
	CapPrintBarcode  Capability = "PRINT_BARCODE"
	CapPrintQR       Capability = "PRINT_QR"
	CapScan          Capability = "SCAN"
	CapOpenDrawer    Capability = "OPEN_DRAWER"
	CapPayment       Capability = "PAYMENT"
	CapPaymentCancel Capability = "PAYMENT_CANCEL"
	CapPaymentStatus Capability = "PAYMENT_STATUS"
	CapRefund        Capability = "REFUND"
	CapDeviceStatus  Capability = "DEVICE_STATUS"
	CapDisplayText   Capability = "DISPLAY_TEXT"
	CapReadWeight    Capability = "READ_WEIGHT"
	CapReadNFC       Capability = "READ_NFC"
	CapReadRFID      Capability = "READ_RFID"
	CapReadData      Capability = "READ_DATA"
	CapWriteData     Capability = "WRITE_DATA"
	CapStartStream   Capability = "START_STREAM"
	CapStopStream    Capability = "STOP_STREAM"
)

type Identity struct {
	InstanceID       string   `json:"instanceId,omitempty"`
	HardwareIDs      []string `json:"hardwareIds,omitempty"`
	CompatibleIDs    []string `json:"compatibleIds,omitempty"`
	VID              string   `json:"vid,omitempty"`
	PID              string   `json:"pid,omitempty"`
	Manufacturer     string   `json:"manufacturer,omitempty"`
	Model            string   `json:"model,omitempty"`
	SerialNumber     string   `json:"serialNumber,omitempty"`
	DeviceClass      string   `json:"deviceClass,omitempty"`
	COMPort          string   `json:"comPort,omitempty"`
	PrinterQueue     string   `json:"printerQueue,omitempty"`
	BluetoothAddress string   `json:"bluetoothAddress,omitempty"`
	IPAddress        string   `json:"ipAddress,omitempty"`
	Hostname         string   `json:"hostname,omitempty"`
}

type Device struct {
	ID              string       `json:"id"`
	Name            string       `json:"name"`
	Type            Type         `json:"type"`
	Transport       Transport    `json:"transport"`
	Capabilities    []Capability `json:"capabilities"`
	Identity        Identity     `json:"identity"`
	Connected       bool         `json:"connected"`
	ExposeToWebsite bool         `json:"exposeToWebsite"`
	Virtual         bool         `json:"virtual"`
	Status          string       `json:"status"`
	UpdatedAt       time.Time    `json:"updatedAt"`
}

func (d Device) HasCapability(c Capability) bool {
	for _, v := range d.Capabilities {
		if v == c {
			return true
		}
	}
	return false
}

type Registry struct {
	mu      sync.RWMutex
	devices map[string]Device
}

func NewRegistry() *Registry { return &Registry{devices: make(map[string]Device)} }

func (r *Registry) Upsert(d Device) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d.UpdatedAt = time.Now().UTC()
	d.Capabilities = append([]Capability(nil), d.Capabilities...)
	r.devices[d.ID] = d
}

func (r *Registry) SetVisibility(id string, visible bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.devices[id]
	if !ok {
		return errors.New("device not found")
	}
	d.ExposeToWebsite = visible
	d.UpdatedAt = time.Now().UTC()
	r.devices[id] = d
	return nil
}

func (r *Registry) SetConnected(id string, connected bool, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.devices[id]
	if !ok {
		return errors.New("device not found")
	}
	d.Connected, d.Status, d.UpdatedAt = connected, status, time.Now().UTC()
	r.devices[id] = d
	return nil
}

func (r *Registry) Get(id string) (Device, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.devices[id]
	d.Capabilities = append([]Capability(nil), d.Capabilities...)
	return d, ok
}

func (r *Registry) Remove(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.devices, id)
}

func (r *Registry) List(browserVisibleOnly bool) []Device {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Device, 0, len(r.devices))
	for _, d := range r.devices {
		if browserVisibleOnly && !d.ExposeToWebsite {
			continue
		}
		d.Capabilities = append([]Capability(nil), d.Capabilities...)
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
