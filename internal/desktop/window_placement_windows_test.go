//go:build windows

package desktop

import (
	"image"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/capture"
)

// go test executables lack the per-monitor-v2 manifest of the packaged app.
func lockPhysicalDesktop() func() {
	runtime.LockOSThread()
	dpi := user32.NewProc("SetThreadDpiAwarenessContext")
	var previous uintptr
	if dpi.Find() == nil {
		previous, _, _ = dpi.Call(^uintptr(3))
	}
	return func() {
		if previous != 0 {
			dpi.Call(previous)
		}
		runtime.UnlockOSThread()
	}
}

func TestSettingsUseWorkAreaOfPointerMonitor(t *testing.T) {
	primary := capture.DesktopDisplay{Bounds: image.Rect(0, 0, 1920, 1080), Work: image.Rect(0, 0, 1920, 1040), Scale: 1}
	left := capture.DesktopDisplay{Bounds: image.Rect(-1080, -420, 0, 1500), Work: image.Rect(-1000, -420, 0, 1500), Scale: 1.75}
	above := capture.DesktopDisplay{Bounds: image.Rect(0, -1080, 1920, 0), Work: image.Rect(0, -1020, 1920, 0), Scale: 2}
	screens := []capture.DesktopDisplay{above, left, primary}
	for _, tc := range []struct {
		cursor image.Point
		want   capture.DesktopDisplay
	}{
		{image.Pt(-1, 0), left}, {image.Pt(-1070, 1300), left}, // vertical taskbar
		{image.Pt(0, -1), above}, {image.Pt(65, -1060), above},
		{image.Pt(0, 0), primary}, {image.Pt(-2000, -1000), primary},
	} {
		require.Equal(t, tc.want, settingsDisplay(screens, tc.cursor))
	}
	require.Equal(t, image.Rect(620, 130, 1300, 910), settingsWindowBounds(primary.Work, primary.Scale))
	require.Equal(t, image.Rect(-972, -143, -28, 1222), settingsWindowBounds(left.Work, left.Scale))
	require.Equal(t, image.Rect(280, -988, 1640, -32), settingsWindowBounds(above.Work, above.Scale))
}

func TestSettingsRemainCenteredOnSmallAndHighDPIScreens(t *testing.T) {
	for _, work := range []image.Rectangle{
		image.Rect(-2256, -400, 0, 1044), image.Rect(1920, 0, 3286, 728),
		image.Rect(-1024, -728, 0, 0), image.Rect(0, 0, 3840, 2080), image.Rect(0, 40, 801, 520),
	} {
		for _, scale := range []float64{1, 1.25, 1.5, 1.75, 2, 2.25, 3} {
			r := settingsWindowBounds(work, scale)
			require.False(t, r.Empty())
			require.True(t, r.In(work))
			require.InDelta(t, r.Min.X-work.Min.X, work.Max.X-r.Max.X, 1)
			require.InDelta(t, r.Min.Y-work.Min.Y, work.Max.Y-r.Max.Y, 1)
		}
	}
	require.Empty(t, settingsWindowBounds(image.Rectangle{}, 1))
}
