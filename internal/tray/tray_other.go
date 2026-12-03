//go:build !windows

package tray

import (
	"context"
	"github.com/terracode/pos-device-bridge/internal/config"
)

func Run(ctx context.Context, path string, cfg config.Config, onDeviceChange func(), onPermissionChange func(config.PermissionMode) error) error {
	<-ctx.Done()
	return nil
}
