//go:build windows

package desktop

import (
	"image"
	"image/color"
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/lxn/win"
	"github.com/stretchr/testify/require"
	"snaptrans/internal/capture"
)

// Opt-in because this briefly creates a real topmost window on the desktop.
func TestNativePinSmoke(t *testing.T) {
	if os.Getenv("SNAPTRANS_TEST_NATIVE_PINS") != "1" {
		t.Skip("set SNAPTRANS_TEST_NATIVE_PINS=1 to test a real native pin")
	}
	defer lockPhysicalDesktop()()
	frame := image.NewRGBA(image.Rect(0, 0, 320, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 320; x++ {
			frame.SetRGBA(x, y, color.RGBA{R: 220, G: 40, B: 60, A: 255})
		}
	}
	displays, err := capture.DesktopDisplays()
	require.NoError(t, err)
	work := settingsDisplay(displays, image.Point{}).Work
	require.NoError(t, showNativePin(frame, work.Min.X+80, work.Min.Y+80))
	t.Cleanup(closeAllPins)
	var hwnd win.HWND
	pinWindows.Range(func(key, value any) bool { hwnd = key.(win.HWND); return false })
	require.NotZero(t, hwnd)
	require.True(t, win.IsWindowVisible(hwnd))
	win.UpdateWindow(hwnd)
	dc := win.GetDC(hwnd)
	defer win.ReleaseDC(hwnd, dc)
	require.Eventually(t, func() bool { return uint32(win.GetPixel(dc, 20, 20)) == uint32(220|40<<8|60<<16) }, time.Second, 10*time.Millisecond)
	var before, client win.RECT
	require.True(t, win.GetWindowRect(hwnd, &before))
	require.True(t, win.GetClientRect(hwnd, &client))
	require.Equal(t, int32(frame.Bounds().Dx()), client.Right, "original size must not shrink inside a window border")
	require.Equal(t, int32(frame.Bounds().Dy()), client.Bottom)
	anchor := uintptr(uint16(before.Left+80)) | uintptr(uint16(before.Top+40))<<16
	win.SendMessage(hwnd, win.WM_MOUSEWHEEL, uintptr(120<<16), anchor)
	var after win.RECT
	require.True(t, win.GetWindowRect(hwnd, &after))
	require.Equal(t, int32(352), after.Right-after.Left)
	require.Equal(t, int32(176), after.Bottom-after.Top)
	require.Equal(t, before.Left-8, after.Left)
	require.Equal(t, before.Top-4, after.Top)

	// Simulate a suggested DPI rectangle on every attached monitor. This
	// moves only the pin owned by this test and never changes display settings.
	for _, display := range displays {
		target := settingsWindowBounds(display.Work, display.Scale)
		width := min(480, target.Dx(), target.Dy()*2)
		r := win.RECT{Left: int32(target.Min.X), Top: int32(target.Min.Y), Right: int32(target.Min.X + width), Bottom: int32(target.Min.Y + width/2)}
		win.SendMessage(hwnd, win.WM_DPICHANGED, 144|144<<16, uintptr(unsafe.Pointer(&r)))
		runtime.KeepAlive(&r)
		actual := windowBounds(hwnd)
		require.True(t, actual.In(display.Work))
		require.Equal(t, target.Min, actual.Min)
		require.InDelta(t, width, actual.Dx(), 1)
		require.InDelta(t, width/2, actual.Dy(), 1)
		t.Logf("pin moved to %v in work area %v", actual, display.Work)
	}
	win.SetWindowLong(hwnd, win.GWL_EXSTYLE, win.GetWindowLong(hwnd, win.GWL_EXSTYLE)|win.WS_EX_TRANSPARENT)
	app := NewApp(nil)
	t.Cleanup(app.lifetimeStop)
	require.Equal(t, 1, app.ActivePinCount())
	app.RestorePins()
	require.Eventually(t, func() bool { return win.GetWindowLong(hwnd, win.GWL_EXSTYLE)&win.WS_EX_TRANSPARENT == 0 }, time.Second, 10*time.Millisecond)
	app.ClosePins()
	require.Eventually(t, func() bool { return app.ActivePinCount() == 0 }, time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool { result, _, _ := user32.NewProc("IsWindow").Call(uintptr(hwnd)); return result == 0 }, time.Second, 10*time.Millisecond)
}
