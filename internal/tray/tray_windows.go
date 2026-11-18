//go:build windows

package tray

import (
	"fmt"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmDestroy      = 0x0002
	wmCommand      = 0x0111
	wmLButtonUp    = 0x0202
	wmRButtonUp    = 0x0205
	wmTray         = 0x8001
	nimAdd         = 0x00000000
	nimDelete      = 0x00000002
	nifMessage     = 0x00000001
	nifIcon        = 0x00000002
	nifTip         = 0x00000004
	mfString       = 0x00000000
	mfSeparator    = 0x00000800
	tpmReturnCmd   = 0x0100
	menuOpen       = 1001
	menuExit       = 1002
	idiApplication = 32512
)

type wndClass struct {
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
}

type point struct{ X, Y int32 }
type message struct {
	HWnd           windows.Handle
	Msg            uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
}

type notifyIconData struct {
	Size             uint32
	HWnd             windows.Handle
	ID               uint32
	Flags            uint32
	CallbackMessage  uint32
	Icon             windows.Handle
	Tip              [128]uint16
	State, StateMask uint32
	Info             [256]uint16
	Version          uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	GUID             windows.GUID
	BalloonIcon      windows.Handle
}

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	shell32             = windows.NewLazySystemDLL("shell32.dll")
	kernel32            = windows.NewLazySystemDLL("kernel32.dll")
	registerClass       = user32.NewProc("RegisterClassW")
	createWindow        = user32.NewProc("CreateWindowExW")
	defWindowProc       = user32.NewProc("DefWindowProcW")
	getMessage          = user32.NewProc("GetMessageW")
	translateMessage    = user32.NewProc("TranslateMessage")
	dispatchMessage     = user32.NewProc("DispatchMessageW")
	postQuitMessage     = user32.NewProc("PostQuitMessage")
	createPopupMenu     = user32.NewProc("CreatePopupMenu")
	appendMenu          = user32.NewProc("AppendMenuW")
	trackPopupMenu      = user32.NewProc("TrackPopupMenu")
	getCursorPos        = user32.NewProc("GetCursorPos")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
	destroyMenu         = user32.NewProc("DestroyMenu")
	loadIcon            = user32.NewProc("LoadIconW")
	shellNotifyIcon     = shell32.NewProc("Shell_NotifyIconW")
	getModuleHandle     = kernel32.NewProc("GetModuleHandleW")
	trayURL             string
	trayData            notifyIconData
)

func openWindowsBrowser(url string) error {
	return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}

func windowProc(hwnd windows.Handle, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmTray:
		switch uint32(lparam) {
		case wmLButtonUp:
			_ = openWindowsBrowser(trayURL)
		case wmRButtonUp:
			showMenu(hwnd)
		}
		return 0
	case wmCommand:
		switch uint32(wparam & 0xffff) {
		case menuOpen:
			_ = openWindowsBrowser(trayURL)
		case menuExit:
			shellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&trayData)))
			postQuitMessage.Call(0)
		}
		return 0
	case wmDestroy:
		shellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&trayData)))
		postQuitMessage.Call(0)
		return 0
	}
	result, _, _ := defWindowProc.Call(uintptr(hwnd), uintptr(msg), wparam, lparam)
	return result
}

func showMenu(hwnd windows.Handle) {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	openText, _ := windows.UTF16PtrFromString("Открыть PIPS")
	exitText, _ := windows.UTF16PtrFromString("Выйти из tray")
	appendMenu.Call(menu, mfString, menuOpen, uintptr(unsafe.Pointer(openText)))
	appendMenu.Call(menu, mfSeparator, 0, 0)
	appendMenu.Call(menu, mfString, menuExit, uintptr(unsafe.Pointer(exitText)))
	var cursor point
	getCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	setForegroundWindow.Call(uintptr(hwnd))
	command, _, _ := trackPopupMenu.Call(menu, tpmReturnCmd, uintptr(cursor.X), uintptr(cursor.Y), 0, uintptr(hwnd), 0)
	if command != 0 {
		windowProc(hwnd, wmCommand, command, 0)
	}
}

func Run(url string) error {
	trayURL = url
	instance, _, _ := getModuleHandle.Call(0)
	className, _ := windows.UTF16PtrFromString("PIPSTrayWindow")
	class := wndClass{WndProc: syscall.NewCallback(windowProc), Instance: windows.Handle(instance), ClassName: className}
	if result, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class))); result == 0 {
		return fmt.Errorf("register tray window: %w", err)
	}
	hwnd, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		return fmt.Errorf("create tray window: %w", err)
	}
	icon, _, _ := loadIcon.Call(instance, 1)
	if icon == 0 {
		icon, _, _ = loadIcon.Call(0, idiApplication)
	}
	trayData = notifyIconData{Size: uint32(unsafe.Sizeof(notifyIconData{})), HWnd: windows.Handle(hwnd), ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: wmTray, Icon: windows.Handle(icon)}
	copy(trayData.Tip[:], windows.StringToUTF16("PowerIPScanner"))
	if result, _, err := shellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&trayData))); result == 0 {
		return fmt.Errorf("add tray icon: %w", err)
	}
	defer shellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&trayData)))
	var msg message
	for {
		result, _, err := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) == -1 {
			return fmt.Errorf("tray message loop: %w", err)
		}
		if result == 0 {
			return nil
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
