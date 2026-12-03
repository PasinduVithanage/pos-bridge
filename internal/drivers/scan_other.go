//go:build !windows

package drivers

import "context"

func scanPlatform(context.Context) ([]DeviceDriver, error) {
	return []DeviceDriver{}, nil
}
