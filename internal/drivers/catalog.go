package drivers

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/terracode/pos-device-bridge/internal/device"
	"io"
	"os"
	"strings"
)

type MatchClass string

const (
	Exact            MatchClass = "EXACT_MATCH"
	Compatible       MatchClass = "COMPATIBLE_MATCH"
	ManufacturerOnly MatchClass = "MANUFACTURER_ONLY"
	Unknown          MatchClass = "UNKNOWN"
)

type Package struct {
	ID           string   `json:"id"`
	Manufacturer string   `json:"manufacturer"`
	Model        string   `json:"model"`
	HardwareIDs  []string `json:"hardwareIds"`
	URL          string   `json:"url"`
	SHA256       string   `json:"sha256"`
	Publisher    string   `json:"publisher"`
	Architecture string   `json:"architecture"`
}

func Match(id device.Identity, p Package) MatchClass {
	for _, a := range id.HardwareIDs {
		for _, b := range p.HardwareIDs {
			if strings.EqualFold(a, b) {
				return Exact
			}
		}
	}
	if id.Manufacturer != "" && strings.EqualFold(id.Manufacturer, p.Manufacturer) {
		if id.Model != "" && strings.EqualFold(id.Model, p.Model) {
			return Compatible
		}
		return ManufacturerOnly
	}
	return Unknown
}
func VerifySHA256(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, want) {
		return errors.New("SHA-256 mismatch")
	}
	return nil
}
