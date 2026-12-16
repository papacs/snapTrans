//go:build windows

package desktop

import (
	"image"
	"math"
	"os"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"snaptrans/internal/capture"
)

func settingsDisplay(displays []capture.DesktopDisplay, cursor image.Point) capture.DesktopDisplay {
	var primary capture.DesktopDisplay
	for _, display := range displays {
		if cursor.In(display.Bounds) {
			return display
		}
		if (image.Point{}).In(display.Bounds) {
			primary = display
		}
	}
	return primary
}

// Preferred dimensions are logical pixels. Convert once, then position and
// clamp in physical pixels. A small desktop must still expose the footer.
func settingsWindowBounds(work image.Rectangle, scale float64) image.Rectangle {
	if work.Empty() {
		return image.Rectangle{}
	}
	if scale <= 0 {
		scale = 1
	}
	fit := func(preferred, available int) int {
		margin := min(available/20, int(math.Round(16*scale)))
		return min(available-2*margin, max(1, int(math.Round(float64(preferred)*scale))))
	}
	w, h := fit(680, work.Dx()), fit(780, work.Dy())
	x, y := work.Min.X+(work.Dx()-w)/2, work.Min.Y+(work.Dy()-h)/2
	return image.Rect(x, y, x+w, y+h)
}

func placeSettingsWindow() bool {
	displays, err := capture.DesktopDisplays()
	if err != nil {
		return false
	}
	var cursor win.POINT
	win.GetCursorPos(&cursor)
	target := settingsDisplay(displays, image.Pt(int(cursor.X), int(cursor.Y)))
	return placeMainWindow(settingsWindowBounds(target.Work, target.Scale))
}

func mainWindowHandle() win.HWND {
	class, err := windows.UTF16PtrFromString(mainWindowClass)
	if err != nil {
		return 0
	}
	hwnd := win.FindWindow(class, nil)
	var pid uint32
	if hwnd == 0 || win.GetWindowThreadProcessId(hwnd, &pid) == 0 || pid != uint32(os.Getpid()) {
		return 0
	}
	return hwnd
}

func placeMainWindow(rect image.Rectangle) bool {
	if rect.Empty() {
		return false
	}
	hwnd := mainWindowHandle()
	if hwnd == 0 {
		return false
	}
	// Crossing a DPI boundary can cause the framework to accept a suggested
	// size during the first move. Recheck before exposing the window.
	for attempt := 0; attempt < 2; attempt++ {
		if !win.SetWindowPos(hwnd, 0, int32(rect.Min.X), int32(rect.Min.Y), int32(rect.Dx()), int32(rect.Dy()), win.SWP_NOACTIVATE|win.SWP_NOZORDER) {
			return false
		}
		if windowBounds(hwnd) == rect {
			return true
		}
	}
	return false
}

func windowBounds(hwnd win.HWND) image.Rectangle {
	var r win.RECT
	if !win.GetWindowRect(hwnd, &r) {
		return image.Rectangle{}
	}
	return image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
}
