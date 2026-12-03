//go:build windows

package rawusb

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

const (
	fileShareReadWrite  = 0x00000001 | 0x00000002
	fileFlagOverlapped  = 0x40000000
	fileAttributeNormal = 0x00000080
	pipeTransferTimeout = 3
)

var (
	winusbDLL        = syscall.NewLazyDLL("winusb.dll")
	winUSBInitialize = winusbDLL.NewProc("WinUsb_Initialize")
	winUSBFree       = winusbDLL.NewProc("WinUsb_Free")
	winUSBReadPipe   = winusbDLL.NewProc("WinUsb_ReadPipe")
	winUSBWritePipe  = winusbDLL.NewProc("WinUsb_WritePipe")
	winUSBSetPolicy  = winusbDLL.NewProc("WinUsb_SetPipePolicy")
)

func platformAvailable() error { return nil }

type connection struct {
	device          syscall.Handle
	interfaceHandle uintptr
}

func openWinUSB(path string, endpoint byte) (*connection, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, errors.New("USB device path is invalid")
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, fileShareReadWrite, nil, syscall.OPEN_EXISTING, fileFlagOverlapped|fileAttributeNormal, 0)
	if err != nil {
		return nil, fmt.Errorf("open WinUSB interface: %w", err)
	}
	var iface uintptr
	ok, _, callErr := winUSBInitialize.Call(uintptr(h), uintptr(unsafe.Pointer(&iface)))
	if ok == 0 {
		syscall.CloseHandle(h)
		return nil, fmt.Errorf("initialize WinUSB interface: %w", callErr)
	}
	timeout := uint32(5000)
	ok, _, callErr = winUSBSetPolicy.Call(iface, uintptr(endpoint), pipeTransferTimeout, unsafe.Sizeof(timeout), uintptr(unsafe.Pointer(&timeout)))
	if ok == 0 {
		winUSBFree.Call(iface)
		syscall.CloseHandle(h)
		return nil, fmt.Errorf("set WinUSB pipe timeout: %w", callErr)
	}
	return &connection{device: h, interfaceHandle: iface}, nil
}

func (c *connection) close() {
	if c.interfaceHandle != 0 {
		winUSBFree.Call(c.interfaceHandle)
	}
	if c.device != 0 && c.device != syscall.InvalidHandle {
		syscall.CloseHandle(c.device)
	}
}

func writePipe(ctx context.Context, path string, endpoint byte, data []byte) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	c, err := openWinUSB(path, endpoint)
	if err != nil {
		return err
	}
	defer c.close()
	var transferred uint32
	ok, _, callErr := winUSBWritePipe.Call(c.interfaceHandle, uintptr(endpoint), uintptr(unsafe.Pointer(&data[0])), uintptr(uint32(len(data))), uintptr(unsafe.Pointer(&transferred)), 0)
	if ok == 0 {
		return fmt.Errorf("WinUSB write endpoint 0x%02X: %w", endpoint, callErr)
	}
	if transferred != uint32(len(data)) {
		return fmt.Errorf("short WinUSB write: %d of %d bytes", transferred, len(data))
	}
	return nil
}

func readPipe(ctx context.Context, path string, endpoint byte, size int) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	c, err := openWinUSB(path, endpoint)
	if err != nil {
		return nil, err
	}
	defer c.close()
	buf := make([]byte, size)
	var transferred uint32
	ok, _, callErr := winUSBReadPipe.Call(c.interfaceHandle, uintptr(endpoint), uintptr(unsafe.Pointer(&buf[0])), uintptr(uint32(len(buf))), uintptr(unsafe.Pointer(&transferred)), 0)
	if ok == 0 {
		return nil, fmt.Errorf("WinUSB read endpoint 0x%02X: %w", endpoint, callErr)
	}
	if transferred == 0 {
		return nil, errors.New("USB device returned no data")
	}
	return buf[:transferred], nil
}
