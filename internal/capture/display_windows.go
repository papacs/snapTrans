//go:build windows

package capture

import (
	"image"
	"syscall"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	shcore = windows.NewLazySystemDLL("Shcore.dll")

	procEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procGetDpiForMonitor    = shcore.NewProc("GetDpiForMonitor")
	monitorCallback         = syscall.NewCallback(collectMonitor)
)

const mdtEffectiveDpi = 0

type winRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type monitorEntry struct {
	handle syscall.Handle
	rect   winRect
}

type winPoint struct {
	X int32
	Y int32
}

func cursorPosition() (image.Point, error) {
	var point winPoint
	ret, _, callErr := procGetCursorPos.Call(uintptr(unsafe.Pointer(&point)))
	if ret == 0 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return image.Point{}, callErr
		}
		return image.Point{}, syscall.Errno(windows.ERROR_INVALID_FUNCTION)
	}
	return image.Pt(int(point.X), int(point.Y)), nil
}

// physicalMonitors enumerates active displays with their physical pixel
// bounds (per the virtual desktop coordinate space) and their effective DPI
// scale factors. The enumeration order matches the order used to compose
// the union canvas, so per-display scales line up with the captured images.
func physicalMonitors() ([]physicalMonitor, error) {
	monitors, err := enumerateMonitors()
	if err != nil {
		return nil, err
	}

	result := make([]physicalMonitor, 0, len(monitors))
	for _, entry := range monitors {
		result = append(result, physicalMonitor{
			Rect: image.Rect(
				int(entry.rect.Left), int(entry.rect.Top),
				int(entry.rect.Right), int(entry.rect.Bottom),
			),
			Scale: dpiScaleForMonitor(entry.handle),
		})
	}
	return result, nil
}

// DesktopDisplay describes physical pixels, including negative virtual desktop
// origins. Work excludes reserved space such as taskbars.
type DesktopDisplay struct {
	Bounds, Work image.Rectangle
	Scale        float64
}

// DesktopDisplays reads geometry only. No screen capture or encoding is needed.
func DesktopDisplays() ([]DesktopDisplay, error) {
	entries, err := enumerateMonitors()
	if err != nil {
		return nil, err
	}
	displays := make([]DesktopDisplay, 0, len(entries))
	for _, entry := range entries {
		info := win.MONITORINFO{CbSize: uint32(unsafe.Sizeof(win.MONITORINFO{}))}
		if !win.GetMonitorInfo(win.HMONITOR(entry.handle), &info) {
			continue // A display can disappear between enumeration and this call.
		}
		r, w := info.RcMonitor, info.RcWork
		bounds := image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
		work := image.Rect(int(w.Left), int(w.Top), int(w.Right), int(w.Bottom)).Intersect(bounds)
		if !work.Empty() {
			displays = append(displays, DesktopDisplay{Bounds: bounds, Work: work, Scale: dpiScaleForMonitor(entry.handle)})
		}
	}
	if len(displays) == 0 {
		return nil, syscall.Errno(windows.ERROR_DEVICE_NOT_AVAILABLE)
	}
	return displays, nil
}

// Windows callbacks registered with NewCallback live for the entire process.
// EnumDisplayMonitors is synchronous. Pass each caller's destination through
// LPARAM so concurrent captures can share one callback without sharing results.
func collectMonitor(monitor syscall.Handle, _ syscall.Handle, rect *winRect, entries *[]monitorEntry) uintptr {
	*entries = append(*entries, monitorEntry{handle: monitor, rect: *rect})
	return 1
}

func enumerateMonitors() ([]monitorEntry, error) {
	var monitors []monitorEntry
	ret, _, _ := procEnumDisplayMonitors.Call(0, 0, monitorCallback, uintptr(unsafe.Pointer(&monitors)))
	if ret == 0 {
		return nil, syscall.Errno(windows.ERROR_ACCESS_DENIED)
	}
	if len(monitors) == 0 {
		return nil, syscall.Errno(windows.ERROR_DEVICE_NOT_AVAILABLE)
	}
	return monitors, nil
}

// dpiScaleForMonitor returns the effective DPI scale (physical pixels per
// logical 96-DPI pixel) of the given monitor, falling back to 1.0.
func dpiScaleForMonitor(hmonitor syscall.Handle) float64 {
	if procGetDpiForMonitor.Find() != nil {
		return 1
	}
	var dpiX uint32
	var dpiY uint32
	ret, _, _ := procGetDpiForMonitor.Call(uintptr(hmonitor), mdtEffectiveDpi, uintptr(unsafe.Pointer(&dpiX)), uintptr(unsafe.Pointer(&dpiY)))
	if ret != 0 || dpiX == 0 {
		return 1
	}
	return float64(dpiX) / 96.0
}
