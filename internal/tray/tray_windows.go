//go:build windows

package tray

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/terracode/pos-device-bridge/internal/config"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	shell32          = syscall.NewLazyDLL("shell32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	registerClass    = user32.NewProc("RegisterClassExW")
	createWindow     = user32.NewProc("CreateWindowExW")
	defWindowProc    = user32.NewProc("DefWindowProcW")
	getMessage       = user32.NewProc("GetMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
	postQuit         = user32.NewProc("PostQuitMessage")
	postMessage      = user32.NewProc("PostMessageW")
	destroyWindow    = user32.NewProc("DestroyWindow")
	loadIcon         = user32.NewProc("LoadIconW")
	loadImage        = user32.NewProc("LoadImageW")
	destroyIcon      = user32.NewProc("DestroyIcon")
	createMenu       = user32.NewProc("CreatePopupMenu")
	appendMenu       = user32.NewProc("AppendMenuW")
	trackMenu        = user32.NewProc("TrackPopupMenu")
	destroyMenu      = user32.NewProc("DestroyMenu")
	getCursorPos     = user32.NewProc("GetCursorPos")
	setForeground    = user32.NewProc("SetForegroundWindow")
	getModule        = kernel32.NewProc("GetModuleHandleW")
	notifyIcon       = shell32.NewProc("Shell_NotifyIconW")
)

const (
	wmNull                  = 0
	wmDestroy               = 2
	wmClose                 = 0x10
	wmCommand               = 0x111
	wmDeviceChange          = 0x219
	wmApp                   = 0x8000
	wmTray                  = wmApp + 1
	wmLButtonDblClk         = 0x203
	wmRButtonUp             = 0x205
	wmContextMenu           = 0x7b
	nimAdd                  = 0
	nimDelete               = 2
	nifMessage              = 1
	nifIcon                 = 2
	nifTip                  = 4
	imageIcon               = 1
	lrLoadFromFile          = 0x10
	lrDefaultSize           = 0x40
	mfString                = 0
	mfSeparator             = 0x800
	mfChecked               = 8
	tpmRightButton          = 2
	idAdvanced              = 1001
	idAllow                 = 1002
	idAsk                   = 1003
	idExit                  = 1004
	dbtDeviceArrival        = 0x8000
	dbtDeviceRemoveComplete = 0x8004
)

type point struct{ X, Y int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
}
type wndClass struct {
	Size                               uint32
	Style                              uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSmall                          uintptr
}
type guid struct {
	Data1        uint32
	Data2, Data3 uint16
	Data4        [8]byte
}
type notifyData struct {
	Size                uint32
	Hwnd                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                guid
	BalloonIcon         uintptr
}

var configPath string
var trayConfig config.Config
var deviceChange func()
var permissionChange func(config.PermissionMode) error

func ptr(s string) *uint16            { v, _ := syscall.UTF16PtrFromString(s); return v }
func copyText(dst []uint16, s string) { v, _ := syscall.UTF16FromString(s); copy(dst, v) }

func Run(ctx context.Context, path string, cfg config.Config, onDeviceChange func(), onPermissionChange func(config.PermissionMode) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	configPath, trayConfig = path, cfg
	deviceChange = onDeviceChange
	permissionChange = onPermissionChange
	inst, _, _ := getModule.Call(0)
	class := ptr("POSDeviceBridgeTray")
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), WndProc: syscall.NewCallback(windowProc), Instance: inst, ClassName: class}
	if v, _, err := registerClass.Call(uintptr(unsafe.Pointer(&wc))); v == 0 {
		return fmt.Errorf("register tray window: %w", err)
	}
	hwnd, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr("POS Device Bridge Agent"))), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("create tray window: %w", err)
	}
	icon, owned := brandIcon()
	if owned {
		defer destroyIcon.Call(icon)
	}
	data := notifyData{Size: uint32(unsafe.Sizeof(notifyData{})), Hwnd: hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, Callback: wmTray, Icon: icon}
	copyText(data.Tip[:], "POS Device Bridge - Ready")
	iconAdded, _, _ := notifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&data)))
	if iconAdded != 0 {
		defer notifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&data)))
	}
	go func() { <-ctx.Done(); postMessage.Call(hwnd, wmClose, 0, 0) }()
	var m msg
	for {
		v, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(v) <= 0 {
			break
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func brandIcon() (uintptr, bool) {
	executable, err := os.Executable()
	if err == nil {
		path := filepath.Join(filepath.Dir(executable), "posbridge-icon.ico")
		if icon, _, _ := loadImage.Call(0, uintptr(unsafe.Pointer(ptr(path))), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize); icon != 0 {
			return icon, true
		}
	}
	icon, _, _ := loadIcon.Call(0, 32512)
	return icon, false
}

func windowProc(hwnd uintptr, message uint32, wparam, lparam uintptr) uintptr {
	switch message {
	case wmTray:
		if lparam == wmLButtonDblClk {
			launchUI()
		} else if lparam == wmRButtonUp || lparam == wmContextMenu {
			showMenu(hwnd)
		}
		return 0
	case wmCommand:
		switch wparam & 0xffff {
		case idAdvanced:
			launchUI()
		case idAllow:
			trayConfig.PermissionMode = config.AllowAllTime
			if permissionChange != nil {
				_ = permissionChange(config.AllowAllTime)
			} else {
				_ = config.Save(configPath, trayConfig)
			}
		case idAsk:
			trayConfig.PermissionMode = config.AskEveryTime
			if permissionChange != nil {
				_ = permissionChange(config.AskEveryTime)
			} else {
				_ = config.Save(configPath, trayConfig)
			}
		case idExit:
			postMessage.Call(hwnd, wmClose, 0, 0)
		}
		return 0
	case wmDeviceChange:
		if (wparam == dbtDeviceArrival || wparam == dbtDeviceRemoveComplete) && deviceChange != nil {
			go deviceChange()
		}
		return 1
	case wmClose:
		destroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		postQuit.Call(0)
		return 0
	}
	v, _, _ := defWindowProc.Call(hwnd, uintptr(message), wparam, lparam)
	return v
}

func showMenu(hwnd uintptr) {
	menu, _, _ := createMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	appendMenu.Call(menu, mfString, idAdvanced, uintptr(unsafe.Pointer(ptr("Open Dashboard"))))
	appendMenu.Call(menu, mfSeparator, 0, 0)
	allowFlags, askFlags := uintptr(mfString), uintptr(mfString)
	if trayConfig.PermissionMode == config.AllowAllTime {
		allowFlags |= mfChecked
	} else {
		askFlags |= mfChecked
	}
	appendMenu.Call(menu, allowFlags, idAllow, uintptr(unsafe.Pointer(ptr("Allow All the Time"))))
	appendMenu.Call(menu, askFlags, idAsk, uintptr(unsafe.Pointer(ptr("Ask Every Time"))))
	appendMenu.Call(menu, mfSeparator, 0, 0)
	appendMenu.Call(menu, mfString, idExit, uintptr(unsafe.Pointer(ptr("Exit"))))
	var p point
	getCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	setForeground.Call(hwnd)
	trackMenu.Call(menu, tpmRightButton, uintptr(p.X), uintptr(p.Y), 0, hwnd, 0)
	// Required by the Windows tray contract so the popup menu fully dismisses
	// and future clicks do not appear frozen.
	postMessage.Call(hwnd, wmNull, 0, 0)
}

func launchUI() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(filepath.Join(filepath.Dir(exe), "posbridge-ui.exe"))
	cmd.Env = os.Environ()
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}
