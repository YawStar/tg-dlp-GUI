//go:build windows

package platform

import (
	"syscall"
	"unsafe"

	"fyne.io/fyne/v2"
)

const (
	swShow    = 5
	swRestore = 9

	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpShowWindow = 0x0040

	flashwAll       = 0x00000003
	flashwTimerNoFG = 0x0000000C
)

// hwndTopmost / hwndNoTopmost are the special HWND_TOPMOST (-1) and
// HWND_NOTOPMOST (-2) values accepted by SetWindowPos.
var (
	hwndTopmost   = ^uintptr(0)     // -1
	hwndNoTopmost = ^uintptr(0) - 1 // -2
)

var (
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
	procGetCurrentThreadId       = kernel32.NewProc("GetCurrentThreadId")
	procIsIconic                 = user32.NewProc("IsIconic")
	procShowWindow               = user32.NewProc("ShowWindow")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = user32.NewProc("BringWindowToTop")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput        = user32.NewProc("AttachThreadInput")
	procFlashWindowEx            = user32.NewProc("FlashWindowEx")
)

type flashWInfo struct {
	cbSize    uint32
	hwnd      uintptr
	dwFlags   uint32
	uCount    uint32
	dwTimeout uint32
}

// BringToFront restores the window when it is minimized and shows it above
// all other windows so the user notices it (used for the Shutdown / Reboot /
// Sleep countdown). Windows normally refuses to let a background program
// take focus, so the window is first raised with a temporary "topmost" flag,
// then activation is attempted by attaching to the foreground thread's input
// queue, and the taskbar button is flashed as a last resort.
// Call it on the UI thread.
func BringToFront(w fyne.Window) {
	hwnd := findMainHWND(w)
	if hwnd == 0 {
		return
	}

	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		_, _, _ = procShowWindow.Call(hwnd, swRestore)
	} else {
		_, _, _ = procShowWindow.Call(hwnd, swShow)
	}

	// Topmost first, then back to normal: the window ends up on top of
	// everything without staying pinned there.
	const flags = swpNoMove | swpNoSize | swpShowWindow
	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, flags)
	_, _, _ = procSetWindowPos.Call(hwnd, hwndNoTopmost, 0, 0, 0, 0, flags)

	// Try to become the active window as well.
	fg, _, _ := procGetForegroundWindow.Call()
	var attachedFrom, attachedTo uintptr
	if fg != 0 && fg != hwnd {
		fgThread, _, _ := procGetWindowThreadProcessID.Call(fg, 0)
		curThread, _, _ := procGetCurrentThreadId.Call()
		if fgThread != 0 && curThread != 0 && fgThread != curThread {
			if ok, _, _ := procAttachThreadInput.Call(curThread, fgThread, 1); ok != 0 {
				attachedFrom, attachedTo = curThread, fgThread
			}
		}
	}
	_, _, _ = procBringWindowToTop.Call(hwnd)
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	if attachedFrom != 0 {
		_, _, _ = procAttachThreadInput.Call(attachedFrom, attachedTo, 0)
	}

	// If Windows still refused to activate us, flash the taskbar button
	// until the user clicks the window.
	if now, _, _ := procGetForegroundWindow.Call(); now != hwnd {
		fi := flashWInfo{hwnd: hwnd, dwFlags: flashwAll | flashwTimerNoFG}
		fi.cbSize = uint32(unsafe.Sizeof(fi))
		_, _, _ = procFlashWindowEx.Call(uintptr(unsafe.Pointer(&fi)))
	}
}
