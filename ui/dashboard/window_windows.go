//go:build windows

package dashboard

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/ui/theme"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")
	kernel = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClass    = user32.NewProc("RegisterClassExW")
	pCreateWindow     = user32.NewProc("CreateWindowExW")
	pDefWindowProc    = user32.NewProc("DefWindowProcW")
	pShowWindow       = user32.NewProc("ShowWindow")
	pUpdateWindow     = user32.NewProc("UpdateWindow")
	pGetMessage       = user32.NewProc("GetMessageW")
	pTranslateMessage = user32.NewProc("TranslateMessage")
	pDispatchMessage  = user32.NewProc("DispatchMessageW")
	pPostQuit         = user32.NewProc("PostQuitMessage")
	pPostMessage      = user32.NewProc("PostMessageW")
	pSendMessage      = user32.NewProc("SendMessageW")
	pSetWindowText    = user32.NewProc("SetWindowTextW")
	pGetWindowText    = user32.NewProc("GetWindowTextW")
	pGetWindowTextLen = user32.NewProc("GetWindowTextLengthW")
	pMoveWindow       = user32.NewProc("MoveWindow")
	pGetClientRect    = user32.NewProc("GetClientRect")
	pInvalidateRect   = user32.NewProc("InvalidateRect")
	pGetSysColor      = user32.NewProc("GetSysColor")
	pEnableWindow     = user32.NewProc("EnableWindow")
	pBeginPaint       = user32.NewProc("BeginPaint")
	pEndPaint         = user32.NewProc("EndPaint")
	pFillRect         = user32.NewProc("FillRect")
	pFrameRect        = user32.NewProc("FrameRect")
	pDrawText         = user32.NewProc("DrawTextW")
	pDrawFocusRect    = user32.NewProc("DrawFocusRect")
	pSetTextColor     = gdi32.NewProc("SetTextColor")
	pSetBkColor       = gdi32.NewProc("SetBkColor")
	pSetBkMode        = gdi32.NewProc("SetBkMode")
	pCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	pDeleteObject     = gdi32.NewProc("DeleteObject")
	pCreateFont       = gdi32.NewProc("CreateFontW")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pGetModule        = kernel.NewProc("GetModuleHandleW")
)

const (
	WM_CREATE          = 0x0001
	WM_DESTROY         = 0x0002
	WM_SIZE            = 0x0005
	WM_PAINT           = 0x000F
	WM_COMMAND         = 0x0111
	WM_DRAWITEM        = 0x002B
	WM_CTLCOLORSTATIC  = 0x0138
	WM_CTLCOLOREDIT    = 0x0133
	WM_CTLCOLORLISTBOX = 0x0134
	WM_APP_LOADED      = 0x8014

	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_VISIBLE          = 0x10000000
	WS_CHILD            = 0x40000000
	WS_TABSTOP          = 0x00010000
	WS_VSCROLL          = 0x00200000
	ES_MULTILINE        = 0x0004
	ES_AUTOVSCROLL      = 0x0040
	ES_READONLY         = 0x0800
	BS_OWNERDRAW        = 0x000B
	LBS_NOTIFY          = 0x0001
	LBS_OWNERDRAWFIXED  = 0x0010
	LBS_HASSTRINGS      = 0x0040
	CBS_DROPDOWNLIST    = 0x0003

	LB_ADDSTRING     = 0x0180
	LB_GETTEXT       = 0x0189
	LB_GETTEXTLEN    = 0x018A
	LB_SETCURSEL     = 0x0186
	LB_GETCURSEL     = 0x0188
	LB_RESETCONTENT  = 0x0184
	LB_SETITEMHEIGHT = 0x01A0
	CB_ADDSTRING     = 0x0143
	CB_SETCURSEL     = 0x014E
	CB_GETCURSEL     = 0x0147
	WM_SETFONT       = 0x0030

	ODS_SELECTED    = 0x0001
	ODS_DISABLED    = 0x0004
	ODS_FOCUS       = 0x0010
	DT_LEFT         = 0x0000
	DT_CENTER       = 0x0001
	DT_VCENTER      = 0x0004
	DT_SINGLELINE   = 0x0020
	DT_END_ELLIPSIS = 0x8000
	TRANSPARENT     = 1
	SW_SHOW         = 5
	SW_HIDE         = 0

	IDNavStart  = 1100
	IDTitle     = 1002
	IDSubtitle  = 1003
	IDBody      = 1004
	IDTheme     = 1005
	IDDevices   = 1006
	IDPrimary   = 1007
	IDApprove   = 1008
	IDMode      = 1009
	IDTest      = 1010
	IDRefresh   = 1011
	IDThemeText = 1012
	IDStatus    = 1013
)

type point struct{ X, Y int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
}
type rect struct{ Left, Top, Right, Bottom int32 }
type paintStruct struct {
	HDC       uintptr
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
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
type drawItem struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	HwndItem, HDC                                 uintptr
	RCItem                                        rect
	ItemData                                      uintptr
}

var appPath string
var appCfg config.Config
var tokens theme.Tokens
var mainWin, title, subtitle, body, themeCombo, themeText, deviceList uintptr
var primaryButton, approveButton, modeButton, testButton, refreshButton, statusText uintptr
var navButtons []uintptr
var backgroundBrush, surfaceBrush, elevatedBrush, sidebarBrush, borderBrush uintptr
var font, mediumFont, headingFont, brandFont uintptr
var admin *adminClient
var activePage int
var loadMu sync.Mutex
var loadedPage int
var loadedText string
var loadedDevices []adminDevice
var displayedDevices []adminDevice
var loadedApprovalID, displayedApprovalID string
var loadedPermissions, displayedPermissions permissionSnapshot
var loadedActionText string

var pages = []string{"Overview", "Devices", "Printers", "Scanners", "Cash Drawers", "Payment Terminals", "Drivers", "Website Access", "Activity", "Diagnostics", "Settings"}
var subtitles = []string{
	"Monitor the local bridge and manage connected POS hardware.",
	"Control which registered devices can be used by approved websites.",
	"Review receipt, invoice, label, Windows, and network printers.",
	"Test event-driven barcode and QR scanner input.",
	"Verify printer-attached and direct cash drawer commands.",
	"Run safe TEST-provider payment checks without exposing card data.",
	"Review the supported driver model and installation safeguards.",
	"Manage browser permission mode, trusted origins, and pending access.",
	"Inspect a bounded history of operational device events.",
	"Sample service health and resource use on demand.",
	"Choose how this application follows Windows appearance settings.",
}
var descriptions = []string{
	"Loading bridge status...",
	"Loading registered devices...",
	"Loading printers...",
	"Loading scanners...",
	"Loading cash drawers...",
	"Loading payment terminals...",
	"Drivers are matched by verified hardware identity. Installation is always a separate, explicit action and Windows may request administrator approval.\r\n\r\nBuilt-in support currently includes Windows printer queues and configured ESC/POS network printers. Model-specific USB, serial, Bluetooth, and payment drivers must be added for the exact hardware model.",
	"Loading website access settings...",
	"Loading recent activity...",
	"Loading diagnostics...",
	"Appearance is saved immediately. System follows the current Windows color preference. Light uses a white workspace with dark-green navigation; Dark uses black surfaces with green accents and white text.",
}

func ptr(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func rgb(c uint32) uintptr { return uintptr(c) }
func systemDark() bool     { v, _, _ := pGetSysColor.Call(5); return uint32(v)&0xffffff < 0x808080 }

func Run(path string, cfg config.Config) error {
	appPath, appCfg = path, cfg
	admin = newAdminClient(cfg)
	tokens = theme.For(cfg.Theme, systemDark())
	inst, _, _ := pGetModule.Call(0)
	class := ptr("POSDeviceBridgeWindow")
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), WndProc: syscall.NewCallback(wndProc), Instance: inst, ClassName: class}
	if v, _, e := pRegisterClass.Call(uintptr(unsafe.Pointer(&wc))); v == 0 {
		return fmt.Errorf("register window: %v", e)
	}
	hwnd, _, e := pCreateWindow.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr("POS Device Bridge"))), WS_OVERLAPPEDWINDOW, 90, 60, 1180, 780, 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("create window: %v", e)
	}
	mainWin = hwnd
	pShowWindow.Call(hwnd, SW_SHOW)
	pUpdateWindow.Call(hwnd)
	var m msg
	for {
		v, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(v) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func control(class, text string, style uintptr, x, y, w, h int, id uintptr) uintptr {
	v, _, _ := pCreateWindow.Call(0, uintptr(unsafe.Pointer(ptr(class))), uintptr(unsafe.Pointer(ptr(text))), style|WS_CHILD|WS_VISIBLE, uintptr(x), uintptr(y), uintptr(w), uintptr(h), mainWin, id, 0, 0)
	pSendMessage.Call(v, WM_SETFONT, font, 1)
	return v
}

func recreateBrushes() {
	for _, brush := range []uintptr{backgroundBrush, surfaceBrush, elevatedBrush, sidebarBrush, borderBrush} {
		if brush != 0 {
			pDeleteObject.Call(brush)
		}
	}
	backgroundBrush, _, _ = pCreateSolidBrush.Call(rgb(tokens.Background))
	surfaceBrush, _, _ = pCreateSolidBrush.Call(rgb(tokens.Surface))
	elevatedBrush, _, _ = pCreateSolidBrush.Call(rgb(tokens.Elevated))
	sidebarBrush, _, _ = pCreateSolidBrush.Call(rgb(tokens.Sidebar))
	borderBrush, _, _ = pCreateSolidBrush.Call(rgb(tokens.Border))
}

func wndProc(hwnd uintptr, message uint32, wparam, lparam uintptr) uintptr {
	switch message {
	case WM_CREATE:
		mainWin = hwnd
		font, _, _ = pCreateFont.Call(^uintptr(17), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(ptr("Segoe UI"))))
		mediumFont, _, _ = pCreateFont.Call(^uintptr(16), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(ptr("Segoe UI Semibold"))))
		headingFont, _, _ = pCreateFont.Call(^uintptr(31), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(ptr("Segoe UI Semibold"))))
		brandFont, _, _ = pCreateFont.Call(^uintptr(22), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(ptr("Segoe UI Semibold"))))
		recreateBrushes()

		for i, label := range pages {
			button := control("BUTTON", label, WS_TABSTOP|BS_OWNERDRAW, 16, 104+i*48, 216, 40, IDNavStart+uintptr(i))
			pSendMessage.Call(button, WM_SETFONT, mediumFont, 1)
			navButtons = append(navButtons, button)
		}
		title = control("STATIC", pages[0], 0, 288, 30, 620, 42, IDTitle)
		pSendMessage.Call(title, WM_SETFONT, headingFont, 1)
		subtitle = control("STATIC", subtitles[0], 0, 288, 76, 700, 28, IDSubtitle)
		body = control("EDIT", descriptions[0], WS_TABSTOP|WS_VSCROLL|ES_MULTILINE|ES_AUTOVSCROLL|ES_READONLY, 304, 150, 760, 430, IDBody)
		deviceList = control("LISTBOX", "", WS_TABSTOP|WS_VSCROLL|LBS_NOTIFY|LBS_OWNERDRAWFIXED|LBS_HASSTRINGS, 304, 150, 760, 430, IDDevices)
		pSendMessage.Call(deviceList, LB_SETITEMHEIGHT, 0, 48)

		refreshButton = control("BUTTON", "Refresh", WS_TABSTOP|BS_OWNERDRAW, 990, 34, 128, 40, IDRefresh)
		primaryButton = control("BUTTON", "Toggle Website Access", WS_TABSTOP|BS_OWNERDRAW, 304, 608, 220, 42, IDPrimary)
		approveButton = control("BUTTON", "Approve Next Request", WS_TABSTOP|BS_OWNERDRAW, 304, 608, 220, 42, IDApprove)
		modeButton = control("BUTTON", "Change Permission Mode", WS_TABSTOP|BS_OWNERDRAW, 540, 608, 230, 42, IDMode)
		testButton = control("BUTTON", "Run Device Test", WS_TABSTOP|BS_OWNERDRAW, 304, 608, 220, 42, IDTest)
		themeText = control("STATIC", "Application theme", 0, 304, 176, 220, 28, IDThemeText)
		pSendMessage.Call(themeText, WM_SETFONT, mediumFont, 1)
		themeCombo = control("COMBOBOX", "", WS_TABSTOP|CBS_DROPDOWNLIST, 304, 212, 240, 180, IDTheme)
		for _, value := range []string{"System", "Light", "Dark"} {
			pSendMessage.Call(themeCombo, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(value))))
		}
		index := 0
		if appCfg.Theme == config.ThemeLight {
			index = 1
		} else if appCfg.Theme == config.ThemeDark {
			index = 2
		}
		pSendMessage.Call(themeCombo, CB_SETCURSEL, uintptr(index), 0)
		statusText = control("STATIC", "Local service connected  |  API 127.0.0.1:17321", 0, 288, 690, 700, 24, IDStatus)

		showPageControls()
		loadPageAsync(0)
		return 0

	case WM_SIZE:
		layout(hwnd)
		return 0
	case WM_PAINT:
		paintWindow(hwnd)
		return 0
	case WM_DRAWITEM:
		item := drawItemAt(lparam)
		drawControl(item)
		return 1
	case WM_COMMAND:
		id := wparam & 0xffff
		notify := (wparam >> 16) & 0xffff
		if id >= IDNavStart && id < IDNavStart+uintptr(len(pages)) {
			setPage(int(id - IDNavStart))
			return 0
		}
		switch id {
		case IDRefresh:
			if activePage == 6 || activePage == 10 {
				pSetWindowText.Call(body, uintptr(unsafe.Pointer(ptr(descriptions[activePage]))))
				setStatus("Already up to date")
			} else {
				setStatus("Refreshing current page...")
				loadPageAsync(activePage)
			}
		case IDPrimary:
			toggleSelectedVisibility()
		case IDApprove:
			approvePendingAccess()
		case IDMode:
			cyclePermissionMode()
		case IDTest:
			runSelectedTest()
		case IDTheme:
			if notify == 1 {
				changeTheme()
			}
		}
		return 0
	case WM_APP_LOADED:
		if wparam == 1 {
			loadPageAsync(1)
		} else if wparam == 2 {
			loadMu.Lock()
			text := loadedActionText
			loadMu.Unlock()
			pEnableWindow.Call(testButton, 1)
			pEnableWindow.Call(primaryButton, 1)
			pEnableWindow.Call(approveButton, 1)
			pEnableWindow.Call(modeButton, 1)
			setStatus(text)
		} else {
			applyLoaded()
		}
		return 0
	case WM_CTLCOLORSTATIC:
		pSetTextColor.Call(wparam, rgb(tokens.Text))
		pSetBkMode.Call(wparam, TRANSPARENT)
		return backgroundBrush
	case WM_CTLCOLOREDIT, WM_CTLCOLORLISTBOX:
		pSetTextColor.Call(wparam, rgb(tokens.Text))
		pSetBkColor.Call(wparam, rgb(tokens.Surface))
		return surfaceBrush
	case WM_DESTROY:
		for _, object := range []uintptr{backgroundBrush, surfaceBrush, elevatedBrush, sidebarBrush, borderBrush, font, mediumFont, headingFont, brandFont} {
			if object != 0 {
				pDeleteObject.Call(object)
			}
		}
		pPostQuit.Call(0)
		return 0
	}
	v, _, _ := pDefWindowProc.Call(hwnd, uintptr(message), wparam, lparam)
	return v
}

func layout(hwnd uintptr) {
	var r rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w, h := int(r.Right), int(r.Bottom)
	contentX := 288
	contentW := max(420, w-contentX-48)
	pMoveWindow.Call(title, uintptr(contentX), 28, uintptr(max(280, contentW-160)), 44, 1)
	pMoveWindow.Call(subtitle, uintptr(contentX), 75, uintptr(max(320, contentW-10)), 28, 1)
	pMoveWindow.Call(refreshButton, uintptr(max(contentX+300, w-160)), 32, 120, 40, 1)
	pMoveWindow.Call(body, uintptr(contentX+16), 150, uintptr(max(360, contentW-32)), uintptr(max(220, h-300)), 1)
	pMoveWindow.Call(deviceList, uintptr(contentX+16), 150, uintptr(max(360, contentW-32)), uintptr(max(200, h-300)), 1)
	actionY := max(420, h-132)
	pMoveWindow.Call(primaryButton, uintptr(contentX+16), uintptr(actionY), 220, 42, 1)
	pMoveWindow.Call(approveButton, uintptr(contentX+16), uintptr(actionY), 220, 42, 1)
	pMoveWindow.Call(modeButton, uintptr(contentX+252), uintptr(actionY), 230, 42, 1)
	pMoveWindow.Call(testButton, uintptr(contentX+16), uintptr(actionY), 220, 42, 1)
	pMoveWindow.Call(statusText, uintptr(contentX), uintptr(max(480, h-42)), uintptr(contentW), 24, 1)
	pInvalidateRect.Call(hwnd, 0, 1)
}

func paintWindow(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var client rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&client)), backgroundBrush)
	sidebar := rect{0, 0, 248, client.Bottom}
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&sidebar)), sidebarBrush)

	old, _, _ := pSelectObject.Call(hdc, brandFont)
	pSetBkMode.Call(hdc, TRANSPARENT)
	pSetTextColor.Call(hdc, rgb(tokens.SidebarText))
	brand := ptr("POS DEVICE BRIDGE")
	brandRect := rect{24, 26, 226, 56}
	pDrawText.Call(hdc, uintptr(unsafe.Pointer(brand)), ^uintptr(0), uintptr(unsafe.Pointer(&brandRect)), DT_LEFT|DT_SINGLELINE|DT_VCENTER)
	pSelectObject.Call(hdc, mediumFont)
	pSetTextColor.Call(hdc, rgb(0xBFE4C3))
	caption := ptr("LOCAL HARDWARE SERVICE")
	captionRect := rect{24, 57, 226, 82}
	pDrawText.Call(hdc, uintptr(unsafe.Pointer(caption)), ^uintptr(0), uintptr(unsafe.Pointer(&captionRect)), DT_LEFT|DT_SINGLELINE|DT_VCENTER)

	card := rect{280, 124, client.Right - 40, client.Bottom - 72}
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&card)), surfaceBrush)
	pFrameRect.Call(hdc, uintptr(unsafe.Pointer(&card)), borderBrush)
	pSelectObject.Call(hdc, old)
	pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

func drawControl(item *drawItem) {
	if item.CtlID == IDDevices {
		drawDeviceRow(item)
		return
	}
	isNav := item.CtlID >= IDNavStart && item.CtlID < IDNavStart+uint32(len(pages))
	selected := isNav && int(item.CtlID-IDNavStart) == activePage
	color := tokens.Elevated
	textColor := tokens.Text
	if isNav {
		color, textColor = tokens.Sidebar, tokens.SidebarText
		if selected {
			color = tokens.Primary
		}
	} else if item.CtlID != IDRefresh {
		color, textColor = tokens.Primary, 0xFFFFFF
	}
	if item.ItemState&ODS_DISABLED != 0 {
		color, textColor = tokens.Border, tokens.Muted
	} else if item.ItemState&ODS_SELECTED != 0 && !isNav {
		color = tokens.Focus
	}
	brush, _, _ := pCreateSolidBrush.Call(rgb(color))
	pFillRect.Call(item.HDC, uintptr(unsafe.Pointer(&item.RCItem)), brush)
	pDeleteObject.Call(brush)
	pSetBkMode.Call(item.HDC, TRANSPARENT)
	pSetTextColor.Call(item.HDC, rgb(textColor))
	pSelectObject.Call(item.HDC, mediumFont)
	length, _, _ := pGetWindowTextLen.Call(item.HwndItem)
	buffer := make([]uint16, length+1)
	pGetWindowText.Call(item.HwndItem, uintptr(unsafe.Pointer(&buffer[0])), length+1)
	r := item.RCItem
	if isNav {
		r.Left += 16
		pDrawText.Call(item.HDC, uintptr(unsafe.Pointer(&buffer[0])), length, uintptr(unsafe.Pointer(&r)), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	} else {
		pDrawText.Call(item.HDC, uintptr(unsafe.Pointer(&buffer[0])), length, uintptr(unsafe.Pointer(&r)), DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	if item.ItemState&ODS_FOCUS != 0 {
		focus := r
		focus.Left += 3
		focus.Top += 3
		focus.Right -= 3
		focus.Bottom -= 3
		pDrawFocusRect.Call(item.HDC, uintptr(unsafe.Pointer(&focus)))
	}
}

func drawDeviceRow(item *drawItem) {
	if item.ItemID == ^uint32(0) {
		return
	}
	background, foreground := tokens.Surface, tokens.Text
	if item.ItemState&ODS_SELECTED != 0 {
		background, foreground = tokens.Primary, uint32(0xFFFFFF)
	}
	brush, _, _ := pCreateSolidBrush.Call(rgb(background))
	pFillRect.Call(item.HDC, uintptr(unsafe.Pointer(&item.RCItem)), brush)
	pDeleteObject.Call(brush)
	length, _, _ := pSendMessage.Call(deviceList, LB_GETTEXTLEN, uintptr(item.ItemID), 0)
	buffer := make([]uint16, length+1)
	pSendMessage.Call(deviceList, LB_GETTEXT, uintptr(item.ItemID), uintptr(unsafe.Pointer(&buffer[0])))
	pSetBkMode.Call(item.HDC, TRANSPARENT)
	pSetTextColor.Call(item.HDC, rgb(foreground))
	pSelectObject.Call(item.HDC, font)
	r := item.RCItem
	r.Left += 16
	r.Right -= 12
	pDrawText.Call(item.HDC, uintptr(unsafe.Pointer(&buffer[0])), length, uintptr(unsafe.Pointer(&r)), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	if item.ItemState&ODS_FOCUS != 0 {
		pDrawFocusRect.Call(item.HDC, uintptr(unsafe.Pointer(&item.RCItem)))
	}
}

func setPage(index int) {
	if index < 0 || index >= len(pages) {
		return
	}
	activePage = index
	pSetWindowText.Call(title, uintptr(unsafe.Pointer(ptr(pages[index]))))
	pSetWindowText.Call(subtitle, uintptr(unsafe.Pointer(ptr(subtitles[index]))))
	pSetWindowText.Call(body, uintptr(unsafe.Pointer(ptr(descriptions[index]))))
	showPageControls()
	for _, button := range navButtons {
		pInvalidateRect.Call(button, 0, 1)
	}
	if index == 6 || index == 10 {
		setStatus("Ready")
		return
	}
	setStatus("Loading " + pages[index] + "...")
	loadPageAsync(index)
}

func showPageControls() {
	for _, handle := range []uintptr{deviceList, primaryButton, approveButton, modeButton, testButton, themeText, themeCombo} {
		pShowWindow.Call(handle, SW_HIDE)
	}
	pShowWindow.Call(body, SW_SHOW)
	switch activePage {
	case 1, 2, 3, 4, 5:
		pShowWindow.Call(body, SW_HIDE)
		pShowWindow.Call(deviceList, SW_SHOW)
		if activePage == 1 {
			pShowWindow.Call(primaryButton, SW_SHOW)
		} else {
			pShowWindow.Call(testButton, SW_SHOW)
			labels := map[int]string{2: "Send Test Print", 3: "Simulate Scan", 4: "Open Test Drawer", 5: "Run Test Payment"}
			pSetWindowText.Call(testButton, uintptr(unsafe.Pointer(ptr(labels[activePage]))))
		}
	case 7:
		pShowWindow.Call(modeButton, SW_SHOW)
	case 10:
		pShowWindow.Call(themeText, SW_SHOW)
		pShowWindow.Call(themeCombo, SW_SHOW)
	}
}

func loadPageAsync(page int) {
	go func() {
		var text string
		var devices []adminDevice
		var approvalID string
		var permissions permissionSnapshot
		switch page {
		case 0:
			values, deviceErr := admin.devices()
			diag, diagErr := admin.diagnostics()
			if deviceErr != nil || diagErr != nil {
				text = "The local service could not be reached.\r\n\r\nChoose Refresh to try again. If the issue continues, close and reopen the application."
			} else {
				connected, exposed, virtual := 0, 0, 0
				for _, d := range values {
					if d.Connected {
						connected++
					}
					if d.ExposeToWebsite {
						exposed++
					}
					if d.Virtual {
						virtual++
					}
				}
				text = fmt.Sprintf("BRIDGE STATUS: READY\r\n\r\nConnected devices     %d of %d\r\nWebsite-enabled       %d\r\nTEST / virtual        %d\r\nBrowser sessions      %d\r\nService uptime        %s\r\n\r\nUse Devices to control website visibility, or open a hardware category to run a safe test.", connected, len(values), exposed, virtual, diag.BrowserSessions, formatDuration(diag.UptimeSeconds))
			}
		case 1, 2, 3, 4, 5:
			var err error
			devices, err = admin.devices()
			if err != nil {
				text = "Could not load devices: " + err.Error() + "\r\n\r\nChoose Refresh to try again."
			}
		case 7:
			value, err := admin.permissions()
			if err != nil {
				text = "Could not load website access: " + err.Error()
			} else {
				permissions, text = value, formatPermissions(value)
				if len(value.PendingRequests) > 0 {
					approvalID = value.PendingRequests[0].ID
				}
			}
		case 8:
			events, err := admin.activity()
			if err != nil {
				text = "Could not load activity: " + err.Error()
			} else {
				text = formatActivity(events)
			}
		case 9:
			value, err := admin.diagnostics()
			if err != nil {
				text = "Could not load diagnostics: " + err.Error()
			} else {
				text = formatDiagnostics(value)
			}
		}
		loadMu.Lock()
		loadedPage, loadedText, loadedDevices, loadedApprovalID, loadedPermissions = page, text, devices, approvalID, permissions
		loadMu.Unlock()
		pPostMessage.Call(mainWin, WM_APP_LOADED, 0, 0)
	}()
}

func applyLoaded() {
	loadMu.Lock()
	page, text, approvalID := loadedPage, loadedText, loadedApprovalID
	devices := append([]adminDevice(nil), loadedDevices...)
	permissionValue := loadedPermissions
	loadMu.Unlock()
	if page != activePage {
		return
	}
	if page < 1 || page > 5 {
		pSetWindowText.Call(body, uintptr(unsafe.Pointer(ptr(text))))
		displayedApprovalID, displayedPermissions = approvalID, permissionValue
		pShowWindow.Call(approveButton, SW_HIDE)
		if page == 7 && approvalID != "" {
			pShowWindow.Call(approveButton, SW_SHOW)
		}
		if page == 7 && permissionValue.Mode != "" {
			pSetWindowText.Call(modeButton, uintptr(unsafe.Pointer(ptr("Mode: "+friendlyMode(permissionValue.Mode)))))
			pEnableWindow.Call(modeButton, 1)
		}
		setStatus("Updated")
		return
	}
	if text != "" {
		pShowWindow.Call(deviceList, SW_HIDE)
		pShowWindow.Call(primaryButton, SW_HIDE)
		pShowWindow.Call(testButton, SW_HIDE)
		pShowWindow.Call(body, SW_SHOW)
		pSetWindowText.Call(body, uintptr(unsafe.Pointer(ptr(text))))
		setStatus("Device list unavailable")
		return
	}
	filtered := make([]adminDevice, 0, len(devices))
	for _, current := range devices {
		matches := page == 1 || (page == 2 && current.Type == "printer") || (page == 3 && current.Type == "scanner") || (page == 4 && current.Type == "cash_drawer") || (page == 5 && current.Type == "payment_terminal")
		if matches {
			filtered = append(filtered, current)
		}
	}
	displayedDevices = filtered
	pSendMessage.Call(deviceList, LB_RESETCONTENT, 0, 0)
	for _, current := range filtered {
		visibility := "WEB OFF"
		if current.ExposeToWebsite {
			visibility = "WEB ON"
		}
		kind := current.Type
		if current.Virtual {
			kind += " / TEST"
		}
		label := fmt.Sprintf("%s    %s    %s    %s", visibility, current.Name, kind, current.Status)
		pSendMessage.Call(deviceList, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(label))))
	}
	if len(filtered) > 0 {
		pSendMessage.Call(deviceList, LB_SETCURSEL, 0, 0)
		pEnableWindow.Call(primaryButton, 1)
		pEnableWindow.Call(testButton, 1)
		setStatus(fmt.Sprintf("%d device(s) shown", len(filtered)))
	} else {
		pSendMessage.Call(deviceList, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr("No devices are registered in this category."))))
		pEnableWindow.Call(primaryButton, 0)
		pEnableWindow.Call(testButton, 0)
		setStatus("No matching devices")
	}
}

func selectedDevice() (adminDevice, bool) {
	index, _, _ := pSendMessage.Call(deviceList, LB_GETCURSEL, 0, 0)
	if int(index) < 0 || int(index) >= len(displayedDevices) {
		return adminDevice{}, false
	}
	return displayedDevices[index], true
}

func toggleSelectedVisibility() {
	selected, ok := selectedDevice()
	if !ok {
		setStatus("Select a device first")
		return
	}
	pEnableWindow.Call(primaryButton, 0)
	setStatus("Updating website access...")
	go func() {
		err := admin.setVisibility(selected.ID, !selected.ExposeToWebsite)
		if err != nil {
			setLoadedAction("Update failed: " + err.Error())
			pPostMessage.Call(mainWin, WM_APP_LOADED, 2, 0)
			return
		}
		pPostMessage.Call(mainWin, WM_APP_LOADED, 1, 0)
	}()
}

func approvePendingAccess() {
	if displayedApprovalID == "" {
		setStatus("There is no pending request")
		return
	}
	id := displayedApprovalID
	pEnableWindow.Call(approveButton, 0)
	setStatus("Approving one-time access...")
	go func() {
		if err := admin.approveAccess(id); err != nil {
			setLoadedAction("Approval failed: " + err.Error())
			pPostMessage.Call(mainWin, WM_APP_LOADED, 2, 0)
			return
		}
		loadPageAsync(7)
	}()
}

func cyclePermissionMode() {
	next := config.AskEveryTime
	switch displayedPermissions.Mode {
	case config.AskEveryTime:
		next = config.AllowAllTime
	case config.AllowAllTime:
		next = config.Denied
	}
	updated := displayedPermissions
	updated.Mode = next
	pEnableWindow.Call(modeButton, 0)
	setStatus("Updating permission mode...")
	go func() {
		if err := admin.updatePermissions(updated); err != nil {
			setLoadedAction("Update failed: " + err.Error())
			pPostMessage.Call(mainWin, WM_APP_LOADED, 2, 0)
			return
		}
		loadPageAsync(7)
	}()
}

func runSelectedTest() {
	selected, ok := selectedDevice()
	if !ok {
		setStatus("Select a device first")
		return
	}
	page := activePage
	pEnableWindow.Call(testButton, 0)
	setStatus("Running device test...")
	go func() {
		capability, action, payload := "", "", any(nil)
		switch page {
		case 2:
			capability, action, payload = "PRINT", "test_print", map[string]string{"text": "POS Device Bridge test print\n\n"}
		case 3:
			capability, action, payload = "SCAN", "simulate_scan", map[string]string{"value": "8901234567890", "format": "CODE128"}
		case 4:
			capability, action = "OPEN_DRAWER", "test_open"
		case 5:
			capability, action, payload = "PAYMENT", "test_payment", map[string]any{"amount": 1, "currency": "TEST"}
		}
		err := admin.execute(selected.ID, capability, action, payload)
		if err != nil {
			setLoadedAction("Test failed: " + err.Error())
		} else {
			setLoadedAction("Test completed successfully")
		}
		pPostMessage.Call(mainWin, WM_APP_LOADED, 2, 0)
	}()
}

func changeTheme() {
	index, _, _ := pSendMessage.Call(themeCombo, CB_GETCURSEL, 0, 0)
	if int(index) < 0 || int(index) > 2 {
		return
	}
	appCfg.Theme = []config.Theme{config.ThemeSystem, config.ThemeLight, config.ThemeDark}[index]
	if err := config.Save(appPath, appCfg); err != nil {
		setStatus("Theme could not be saved: " + err.Error())
		return
	}
	tokens = theme.For(appCfg.Theme, systemDark())
	recreateBrushes()
	pInvalidateRect.Call(mainWin, 0, 1)
	handles := append([]uintptr{}, navButtons...)
	handles = append(handles, title, subtitle, body, deviceList, primaryButton, approveButton, modeButton, testButton, refreshButton, statusText, themeText, themeCombo)
	for _, handle := range handles {
		pInvalidateRect.Call(handle, 0, 1)
	}
	setStatus("Appearance updated")
}

func setLoadedAction(text string) { loadMu.Lock(); loadedActionText = text; loadMu.Unlock() }
func setStatus(text string)       { pSetWindowText.Call(statusText, uintptr(unsafe.Pointer(ptr(text)))) }

// drawItemAt converts the address supplied by WM_DRAWITEM. unsafe.Add keeps the
// uintptr-to-pointer conversion local to the Windows message boundary.
func drawItemAt(value uintptr) *drawItem { return (*drawItem)(unsafe.Add(nil, value)) }

func formatDuration(seconds int64) string {
	if seconds < 60 {
		return fmt.Sprintf("%d sec", seconds)
	}
	if seconds < 3600 {
		return fmt.Sprintf("%d min", seconds/60)
	}
	return fmt.Sprintf("%d hr %d min", seconds/3600, (seconds%3600)/60)
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
