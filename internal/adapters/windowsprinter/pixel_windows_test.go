//go:build windows

package windowsprinter

import (
	"testing"

	"github.com/terracode/pos-device-bridge/internal/device"
)

func TestPixelFormat(t *testing.T) {
	values := []struct {
		capability device.Capability
		requested  string
		want       string
	}{
		{device.CapPrintPDF, "", "pdf"},
		{device.CapPrintHTML, "", "html"},
		{device.CapPrintImage, "jpeg", "jpeg"},
		{device.CapPrintDocument, "webp", "webp"},
	}
	for _, value := range values {
		got, err := pixelFormat(value.capability, value.requested)
		if err != nil || got != value.want {
			t.Fatalf("pixelFormat(%s,%q)=%q,%v", value.capability, value.requested, got, err)
		}
	}
	if _, err := pixelFormat(device.CapPrintDocument, "docx"); err == nil {
		t.Fatal("unsupported document format accepted")
	}
}

func TestValidatePrintOptions(t *testing.T) {
	valid := printOptions{PageWidthInches: 8.27, PageHeightInches: 11.69, ScaleFactor: 1, Copies: 2, PagesPerSide: 2, Orientation: "portrait", Duplex: "long_edge", ColorMode: "color"}
	if err := validatePrintOptions(valid); err != nil {
		t.Fatalf("valid options rejected: %v", err)
	}
	valid.PagesPerSide = 3
	if err := validatePrintOptions(valid); err == nil {
		t.Fatal("invalid pagesPerSide accepted")
	}
}
