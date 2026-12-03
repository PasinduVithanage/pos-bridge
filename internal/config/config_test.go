package config

import "testing"

func validConfigWithDrawer(d CashDrawer) Config {
	c := Default()
	c.NetworkPrinters = []NetworkPrinter{{ID: "printer-1", Name: "Kitchen", Address: "127.0.0.1:9100"}}
	c.CashDrawers = []CashDrawer{d}
	return c
}

func TestValidateCashDrawerRequiresID(t *testing.T) {
	c := validConfigWithDrawer(CashDrawer{Name: "Drawer 1", PrinterID: "printer-1"})
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for missing cash drawer id")
	}
}

func TestValidateCashDrawerRequiresPrinterID(t *testing.T) {
	c := validConfigWithDrawer(CashDrawer{ID: "drawer-1", Name: "Drawer 1"})
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for missing printerId")
	}
}

func TestValidateCashDrawerRejectsInvalidPin(t *testing.T) {
	c := validConfigWithDrawer(CashDrawer{ID: "drawer-1", Name: "Drawer 1", PrinterID: "printer-1", Pin: 2})
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for invalid pin")
	}
}

func TestValidateCashDrawerRejectsDuplicateIDs(t *testing.T) {
	c := Default()
	c.NetworkPrinters = []NetworkPrinter{{ID: "printer-1", Name: "Kitchen", Address: "127.0.0.1:9100"}}
	c.CashDrawers = []CashDrawer{
		{ID: "drawer-1", Name: "Drawer 1", PrinterID: "printer-1"},
		{ID: "drawer-1", Name: "Drawer 2", PrinterID: "printer-1"},
	}
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for duplicate cash drawer ids")
	}
}

func TestValidateCashDrawerAcceptsValidConfig(t *testing.T) {
	c := validConfigWithDrawer(CashDrawer{ID: "drawer-1", Name: "Drawer 1", PrinterID: "printer-1", Pin: 1, ExposeToWebsite: true})
	if err := c.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateSerialDevice(t *testing.T) {
	c := Default()
	c.SerialDevices = []SerialDevice{{ID: "scanner-1", Name: "Scanner", DeviceType: "scanner", Port: "COM3", BaudRate: 9600, DataBits: 8, StopBits: 1, Parity: "NONE", Profile: "raw"}}
	if err := c.Validate(); err != nil {
		t.Fatalf("valid serial device rejected: %v", err)
	}
	c.SerialDevices[0].Port = "USB1"
	if err := c.Validate(); err == nil {
		t.Fatal("invalid serial port accepted")
	}
}

func TestValidateRawHIDAndUSBDevices(t *testing.T) {
	c := Default()
	c.HIDDevices = []HIDDevice{{ID: "hid-1", Name: "Scanner", DeviceType: "scanner", Path: `\\?\hid#vid_1234&pid_5678`, ReportSize: 64}}
	c.USBDevices = []USBDevice{{ID: "usb-1", Name: "Controller", DeviceType: "printer", Path: `\\?\usb#vid_1234&pid_5678`, InEndpoint: 0x81, OutEndpoint: 0x01, TransferSize: 4096}}
	if err := c.Validate(); err != nil {
		t.Fatalf("valid raw devices rejected: %v", err)
	}

	c.USBDevices[0].InEndpoint = 0x01
	if err := c.Validate(); err == nil {
		t.Fatal("expected invalid IN endpoint direction")
	}
	c.USBDevices[0].InEndpoint = 0x81
	c.HIDDevices[0].ReportSize = 0
	if err := c.Validate(); err == nil {
		t.Fatal("expected invalid HID report size")
	}
}
