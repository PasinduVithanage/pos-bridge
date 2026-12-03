package adapters

import (
	"context"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
)

type Adapter interface {
	Device() device.Device
	Execute(context.Context, command.DeviceCommand) (command.Result, error)
	Close() error
}
