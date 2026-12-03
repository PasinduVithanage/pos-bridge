//go:build !windows

package rawusb

import (
	"context"
	"errors"
)

func platformAvailable() error {
	return errors.New("raw USB requires WinUSB and is available only in the Windows build")
}

func writePipe(context.Context, string, byte, []byte) error       { return platformAvailable() }
func readPipe(context.Context, string, byte, int) ([]byte, error) { return nil, platformAvailable() }
