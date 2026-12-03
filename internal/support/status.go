// Package support is the single source of truth for product capability claims.
// UI and API clients consume this list so planned work is never presented as
// implemented merely because Windows detected a device.
package support

type Level string

const (
	Implemented Level = "implemented"
	Partial     Level = "partial"
	TestOnly    Level = "test_only"
	Plugin      Level = "plugin_required"
	Missing     Level = "missing"
)

type Capability struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Name     string `json:"name"`
	Bridge   Level  `json:"bridge"`
	QZ       Level  `json:"qz"`
	Detail   string `json:"detail"`
}

func Matrix() []Capability {
	return []Capability{
		{"windows-printers", "Printing", "Windows printer discovery", Implemented, Implemented, "Installed queues are discovered on demand and through Windows notifications."},
		{"raw-spooler", "Printing", "Windows spooler RAW printing", Implemented, Implemented, "Sends bounded raw byte jobs through Winspool."},
		{"escpos-tcp", "Printing", "ESC/POS over TCP/IP", Implemented, Implemented, "Configured host:port printers use bounded queues and reconnect backoff."},
		{"escpos-tools", "Printing", "ESC/POS image, barcode, QR, feed and cut", Implemented, Implemented, "Configured ESC/POS TCP printers encode PNG/JPEG/GIF raster, Code 128 and QR commands."},
		{"pixel", "Printing", "Driver-rendered PDF, HTML, image and documents", Implemented, Implemented, "Windows uses the packaged WebView2 print renderer; CUPS handles supported documents on macOS/Linux."},
		{"cash-drawer", "Devices", "Printer-attached cash drawer", Implemented, Implemented, "Configured drawers send an ESC/POS pulse through a compatible printer."},
		{"pnp", "Discovery", "USB, HID, COM and Bluetooth driver discovery", Implemented, Implemented, "Driver Finder reports present devices and Windows problem codes without claiming protocol support."},
		{"serial", "Communication", "Serial/COM read and write", Implemented, Implemented, "Configured Windows COM devices support bounded raw write and request/response reads."},
		{"hid", "Communication", "HID read and write", Implemented, Implemented, "Configured HID interface paths support bounded report reads and writes on Windows and POSIX hidraw systems."},
		{"usb", "Communication", "Windows raw USB read and write", Implemented, Implemented, "Configured WinUSB interface paths support bounded IN-pipe reads and OUT-pipe writes."},
		{"scanner", "Devices", "Scanner events", Implemented, Implemented, "Configured HID devices support continuous bounded event streams with cancellation and reconnect after hot-plug."},
		{"payment", "Devices", "Payment terminal transactions", Plugin, Plugin, "Payment protocols are provider-controlled; an authorized provider plugin is required."},
		{"origin-auth", "Security", "Origin authorization and per-device visibility", Implemented, Implemented, "Sessions require an approved exact origin; devices are hidden by default."},
		{"request-signing", "Security", "Per-command digital signatures", Implemented, Implemented, "Optional Ed25519 signatures bind timestamp, method, path, and body hash to an approved origin."},
		{"tls", "Security", "Browser HTTPS/WSS endpoint", Missing, Implemented, "The bridge currently binds HTTP/WS to 127.0.0.1 only."},
		{"platforms", "Deployment", "macOS and Linux", Partial, Implemented, "AMD64/ARM64 agents and dashboard launchers cross-build with CUPS and POSIX serial; native tray and on-platform hardware certification remain."},
		{"qz-api", "Compatibility", "qz-tray.js API compatibility", Partial, Implemented, "Migration shim supports connection, printer lookup/configuration, and raw print; advanced QZ APIs remain explicit errors."},
	}
}

func Summary() map[Level]int {
	out := map[Level]int{}
	for _, item := range Matrix() {
		out[item.Bridge]++
	}
	return out
}
