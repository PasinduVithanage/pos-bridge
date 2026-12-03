package escpos

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestQRContainsPayload(t *testing.T) {
	value := "https://example.test/order/1"
	got, err := QR(value)
	if err != nil || !strings.Contains(string(got), value) {
		t.Fatalf("QR() = %x, %v", got, err)
	}
}

func TestRasterBase64(t *testing.T) {
	// 1x1 opaque black PNG.
	png := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
	if _, err := base64.StdEncoding.DecodeString(png); err != nil {
		t.Fatal(err)
	}
	got, err := RasterBase64(png, 384)
	if err != nil || len(got) < 9 || got[0] != 0x1d || got[1] != 0x76 {
		t.Fatalf("invalid raster: %x, %v", got, err)
	}
}
