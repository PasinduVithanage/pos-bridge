// Package escpos builds manufacturer-independent ESC/POS command streams.
package escpos

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

func Cut() []byte { return []byte{0x1d, 0x56, 0x00} }

func Feed(lines int) []byte {
	if lines < 1 {
		lines = 1
	}
	if lines > 255 {
		lines = 255
	}
	return []byte{0x1b, 0x64, byte(lines)}
}

func Code128(value string) ([]byte, error) {
	if value == "" || len(value) > 253 {
		return nil, errors.New("barcode value must contain 1 to 253 bytes")
	}
	data := append([]byte{0x7b, 0x42}, []byte(value)...)
	out := []byte{0x1d, 0x48, 0x02, 0x1d, 0x68, 80, 0x1d, 0x77, 0x03, 0x1d, 0x6b, 73, byte(len(data))}
	return append(out, data...), nil
}

func QR(value string) ([]byte, error) {
	if value == "" || len(value) > 7089 {
		return nil, errors.New("QR value must contain 1 to 7089 bytes")
	}
	storeLen := len(value) + 3
	out := []byte{
		0x1d, 0x28, 0x6b, 0x04, 0x00, 0x31, 0x41, 0x32, 0x00,
		0x1d, 0x28, 0x6b, 0x03, 0x00, 0x31, 0x43, 0x06,
		0x1d, 0x28, 0x6b, 0x03, 0x00, 0x31, 0x45, 0x31,
		0x1d, 0x28, 0x6b, byte(storeLen), byte(storeLen >> 8), 0x31, 0x50, 0x30,
	}
	out = append(out, []byte(value)...)
	return append(out, 0x1d, 0x28, 0x6b, 0x03, 0x00, 0x31, 0x51, 0x30), nil
}

// RasterBase64 converts a PNG, JPEG, or GIF to the ESC/POS GS v 0 raster
// command. Images wider than maxWidth are scaled down with nearest-neighbour
// sampling to keep the implementation small and deterministic.
func RasterBase64(encoded string, maxWidth int) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errors.New("imageBase64 is invalid")
	}
	if len(data) == 0 || len(data) > 4<<20 {
		return nil, errors.New("image must contain 1 byte to 4 MiB")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("image must be PNG, JPEG, or GIF")
	}
	b := img.Bounds()
	width, height := b.Dx(), b.Dy()
	if width < 1 || height < 1 || height > 4096 {
		return nil, errors.New("image dimensions are unsupported")
	}
	if maxWidth < 8 {
		maxWidth = 576
	}
	targetWidth, targetHeight := width, height
	if targetWidth > maxWidth {
		targetWidth = maxWidth
		targetHeight = height * maxWidth / width
	}
	rowBytes := (targetWidth + 7) / 8
	raster := make([]byte, rowBytes*targetHeight)
	for y := 0; y < targetHeight; y++ {
		sy := b.Min.Y + y*height/targetHeight
		for x := 0; x < targetWidth; x++ {
			sx := b.Min.X + x*width/targetWidth
			r, g, bl, a := img.At(sx, sy).RGBA()
			// Composite transparency onto white, then use a fixed luminance
			// threshold suitable for monochrome thermal heads.
			if a != 0xffff {
				r = (r*a + 0xffff*(0xffff-a)) / 0xffff
				g = (g*a + 0xffff*(0xffff-a)) / 0xffff
				bl = (bl*a + 0xffff*(0xffff-a)) / 0xffff
			}
			lum := (299*r + 587*g + 114*bl) / 1000
			if lum < 0x8000 {
				raster[y*rowBytes+x/8] |= 0x80 >> uint(x%8)
			}
		}
	}
	header := []byte{0x1d, 0x76, 0x30, 0x00, byte(rowBytes), byte(rowBytes >> 8), byte(targetHeight), byte(targetHeight >> 8)}
	return append(header, raster...), nil
}
