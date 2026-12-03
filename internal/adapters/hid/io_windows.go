//go:build windows

package hid

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
)

const fileShareReadWrite = 0x00000001 | 0x00000002

func openDevice(path string, access uint32) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, errors.New("HID device path is invalid")
	}
	h, err := syscall.CreateFile(name, access, fileShareReadWrite, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("open HID interface: %w", err)
	}
	f := os.NewFile(uintptr(h), path)
	if f == nil {
		syscall.CloseHandle(h)
		return nil, errors.New("open HID interface")
	}
	return f, nil
}

func openReader(path string) (*os.File, error) { return openDevice(path, syscall.GENERIC_READ) }

func writeReport(ctx context.Context, path string, report []byte) error {
	f, err := openDevice(path, syscall.GENERIC_WRITE)
	if err != nil {
		return err
	}
	defer f.Close()
	done := make(chan error, 1)
	go func() {
		n, writeErr := f.Write(report)
		if writeErr == nil && n != len(report) {
			writeErr = fmt.Errorf("short HID write: %d of %d bytes", n, len(report))
		}
		done <- writeErr
	}()
	select {
	case err = <-done:
		return err
	case <-ctx.Done():
		_ = f.Close()
		return ctx.Err()
	}
}

func readReport(ctx context.Context, path string, size int) ([]byte, error) {
	f, err := openDevice(path, syscall.GENERIC_READ)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		buf := make([]byte, size)
		n, readErr := f.Read(buf)
		done <- result{data: buf[:n], err: readErr}
	}()
	select {
	case value := <-done:
		if value.err != nil {
			return nil, value.err
		}
		if len(value.data) == 0 {
			return nil, errors.New("HID device returned no data")
		}
		return value.data, nil
	case <-ctx.Done():
		_ = f.Close()
		return nil, ctx.Err()
	}
}
