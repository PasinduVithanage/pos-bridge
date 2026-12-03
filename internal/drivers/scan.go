package drivers

import "context"

// DeviceDriver describes the Windows driver state for a present hardware device.
type DeviceDriver struct {
	Name         string `json:"name"`
	Manufacturer string `json:"manufacturer"`
	Class        string `json:"class"`
	DeviceID     string `json:"deviceId"`
	Status       string `json:"status"`
	ProblemCode  int    `json:"problemCode"`
	Issue        string `json:"issue"`
}

func Scan(ctx context.Context) ([]DeviceDriver, error) {
	return scanPlatform(ctx)
}
