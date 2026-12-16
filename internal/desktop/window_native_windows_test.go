//go:build windows && production

package desktop

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/lxn/win"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v2"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"snaptrans/internal/capture"
)

// Exercise the actual Wails window without registering shortcuts, reading user
// settings, launching the tray, capturing pixels or calling a model.
func TestNativeWindowPlacement(t *testing.T) {
	if os.Getenv("SNAPTRANS_TEST_NATIVE_WINDOWS") != "1" {
		t.Skip("opt in to the Wails/WebView2 window test")
	}
	defer lockPhysicalDesktop()()
	app := NewApp(nil)
	defer app.lifetimeStop()
	assets := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!doctype html><title>Window geometry test</title>")}}
	app.cfg.LowMemoryMode = os.Getenv("SNAPTRANS_TEST_LOW_MEMORY") == "1"
	options := NewOptions(app, assets, nil)
	t.Logf("low_memory_mode=%t", options.Windows.WebviewGpuIsDisabled)
	options.OnStartup, options.OnShutdown, options.Bind = nil, nil, nil
	options.AlwaysOnTop = false
	options.Windows.WebviewUserDataPath = testWebViewProfile(t)
	done := make(chan error, 1)
	options.OnDomReady = func(ctx context.Context) {
		defer wailsruntime.Quit(ctx)
		if err := checkNativePlacement(ctx, t.Logf); err != nil {
			done <- err
			return
		}
		done <- checkNativeRegionReplacement(ctx, app, t.Logf)
	}
	require.NoError(t, wails.Run(options))
	select {
	case err := <-done:
		require.NoError(t, err)
	default:
		t.Fatal("hidden WebView did not initialize")
	}
}

func testWebViewProfile(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	profile := filepath.Join(root, "WebViewProfile")
	require.True(t, filepath.IsAbs(profile) && filepath.Dir(profile) == root)
	// WebView2 may briefly hold BrowserMetrics open after Wails returns.
	// Retry only the profile created inside this test's temporary directory.
	t.Cleanup(func() {
		require.Eventually(t, func() bool { return os.RemoveAll(profile) == nil }, 6*time.Second, 100*time.Millisecond, "WebView2 did not release its test profile")
	})
	return profile
}

func checkNativePlacement(ctx context.Context, logf func(string, ...any)) error {
	defer lockPhysicalDesktop()()
	hwnd := mainWindowHandle()
	if hwnd == 0 {
		return fmt.Errorf("could not resolve this process's Wails window")
	}
	if win.IsWindowVisible(hwnd) {
		return fmt.Errorf("test window must start hidden")
	}
	displays, err := capture.DesktopDisplays()
	if err != nil {
		return err
	}
	for _, display := range displays {
		b := display.Bounds
		moveWindowToDisplay(ctx, captureDisplay{b.Min.X, b.Min.Y, b.Dx(), b.Dy(), display.Scale})
		if r := windowBounds(hwnd); r.Empty() || !r.In(b) {
			return fmt.Errorf("initial window %v outside display %v", r, b)
		}
		wailsruntime.WindowFullscreen(ctx)
		actual := windowBounds(hwnd)
		wailsruntime.WindowUnfullscreen(ctx)
		wailsruntime.WindowHide(ctx)
		if actual != b {
			return fmt.Errorf("fullscreen on %v, expected %v", actual, b)
		}
		target := settingsWindowBounds(display.Work, display.Scale)
		if !placeMainWindow(target) || windowBounds(hwnd) != target || !target.In(display.Work) {
			return fmt.Errorf("settings on %v, expected %v in %v", windowBounds(hwnd), target, display.Work)
		}
		logf("scale=%.2f fullscreen=%v work=%v settings=%v", display.Scale, actual, display.Work, target)
	}
	if !placeSettingsWindow() {
		return fmt.Errorf("cursor display placement failed")
	}
	return nil
}
