package desktop

import (
	"context"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/capture"
)

func TestBeginCaptureCoalescesConcurrentRequests(t *testing.T) {
	app := NewApp(nil)

	wasVisible, epoch, started := app.beginCapture()
	require.True(t, started)
	require.False(t, wasVisible)

	_, _, started = app.beginCapture()
	require.False(t, started)

	app.finishCapture(epoch)
	_, _, started = app.beginCapture()
	require.True(t, started)
}

func TestCanceledCaptureAllowsNewCaptureBeforeOldCleanup(t *testing.T) {
	for _, dismiss := range []struct {
		name string
		run  func(*App) error
	}{{"hide", (*App).HideWindow}, {"settings", (*App).ShowSettings}} {
		t.Run(dismiss.name, func(t *testing.T) {
			app := NewApp(nil)
			_, oldEpoch, started := app.beginCapture()
			require.True(t, started)
			require.NoError(t, dismiss.run(app))
			_, newEpoch, started := app.beginCapture()
			require.True(t, started, "canceled native capture/probe must not hold the next capture slot")
			app.finishCapture(oldEpoch)
			require.True(t, app.captureInFlight, "old completion must not release the new capture slot")
			app.windowVisible = true
			require.False(t, app.hideCaptureWindow(oldEpoch, false))
			require.True(t, app.windowVisible, "old cleanup must not hide the new window")
			app.finishCapture(newEpoch)
			require.False(t, app.captureInFlight)
		})
	}
}

func TestBeginCaptureOnlyRequestsHideDelayForVisibleWindow(t *testing.T) {
	app := NewApp(nil)
	app.windowVisible = true

	wasVisible, _, started := app.beginCapture()

	require.True(t, started)
	require.True(t, wasVisible)
	require.False(t, app.windowVisible)
}

func TestNewCaptureCannotReusePreviousFrameBeforeItsImageIsReady(t *testing.T) {
	app := NewApp(nil)
	app.frame = solidTestFrame(32, 32)
	_, _, started := app.beginCapture()
	require.True(t, started)
	require.Nil(t, app.frame)
	require.ErrorContains(t, app.TranslateRegion(TranslateRegionRequest{Width: 16, Height: 16}, "to-zh", 1), "no captured frame")
}

func TestNewCaptureReleasesPreviousEncodedImages(t *testing.T) {
	app := NewApp(nil)
	previousURL := app.captureAssets.Store(make([]byte, 4<<20))
	_, epoch, started := app.beginCapture()
	require.True(t, started)
	require.Empty(t, app.captureAssets.images, "old captures must not accumulate between shortcuts")
	require.Zero(t, app.captureAssets.bytes)
	require.NotEqual(t, previousURL, app.captureAssets.Store([]byte("current")))
	app.finishCapture(epoch)
}

func TestCaptureWindowRejectsDecodedImageFromCanceledOrOlderCapture(t *testing.T) {
	app := NewApp(nil)
	_, oldEpoch, _ := app.beginCapture()
	app.frame = solidTestFrame(32, 32)
	require.True(t, app.captureWindowCurrentLocked(oldEpoch))
	app.finishCapture(oldEpoch)
	_, currentEpoch, _ := app.beginCapture()
	require.False(t, app.captureWindowCurrentLocked(oldEpoch))
	require.False(t, app.captureWindowCurrentLocked(currentEpoch), "capture is not decoded yet")
	app.frame = solidTestFrame(32, 32)
	require.True(t, app.captureWindowCurrentLocked(currentEpoch))
	require.NoError(t, app.HideWindow())
	require.False(t, app.captureWindowCurrentLocked(currentEpoch))
}

func TestLateSettingsRenderCannotShowOverNewCapture(t *testing.T) {
	app := NewApp(nil)
	require.True(t, app.settingsWindowCurrentLocked())
	_, epoch, _ := app.beginCapture()
	require.False(t, app.settingsWindowCurrentLocked())
	app.frame = solidTestFrame(32, 32)
	app.finishCapture(epoch)
	require.False(t, app.settingsWindowCurrentLocked())
	require.NoError(t, app.ShowSettings())
	require.True(t, app.settingsWindowCurrentLocked())
	app.shuttingDown = true
	require.False(t, app.settingsWindowCurrentLocked())
}

func TestSettingsHidesCaptureBeforePreparingCompactWindow(t *testing.T) {
	app := NewApp(nil)
	app.windowVisible = true
	require.NoError(t, app.ShowSettings())
	require.False(t, app.windowVisible, "frontend must finish drawing settings before the native window reappears")
}

func TestCaptureWindowPreparationIsReusedOnSameDisplay(t *testing.T) {
	app := NewApp(nil)

	for _, target := range []captureDisplay{
		{0, 0, 1920, 1080, 1},
		{0, 0, 1920, 1080, 1.25},
		{0, 0, 2560, 1440, 1.25},
		{-2560, -360, 2560, 1440, 1.5},
		{0, -1920, 1080, 1920, 1.75},
		{0, 0, 1920, 1080, 1},
	} {
		require.True(t, app.shouldPrepareCaptureWindow(target), "change to %+v", target)
		require.False(t, app.shouldPrepareCaptureWindow(target), "reuse %+v", target)
	}
}

func TestPublishScreenshotBindsSelectionToFullDisplayGeometry(t *testing.T) {
	app := NewApp(nil)
	_, epoch, started := app.beginCapture()
	require.True(t, started)
	app.publishCapture(capture.Result{
		OriginX: -2256, OriginY: -424, Width: 2256, Height: 1504,
		Displays: []capture.Display{{Width: 1289, Height: 859, Scale: 1.75}},
		Frame:    solidTestFrame(32, 32),
	}, "screenshot", epoch, "", app.captureStartedAt)
	app.finishCapture(epoch)
	require.Equal(t, captureDisplay{-2256, -424, 2256, 1504, 1.75}, app.captureDisplay)
	require.True(t, app.scrollRegionCurrentLocked(ScrollCaptureRequest{
		CaptureID: epoch, X: -2256, Y: -424, Width: 2256, Height: 1504,
	}))
	require.NoError(t, app.HideWindow())
	require.False(t, app.captureWindowCurrentLocked(epoch))
}

func TestCaptureWindowPreparationIsInvalidatedForSettings(t *testing.T) {
	app := NewApp(nil)

	require.True(t, app.shouldPrepareCaptureWindow(captureDisplay{0, 0, 1920, 1080, 1}))
	app.invalidateCaptureWindowPreparation()
	require.True(t, app.shouldPrepareCaptureWindow(captureDisplay{0, 0, 1920, 1080, 1}))
}

func TestSettingsRequestWaitsForFrontendReady(t *testing.T) {
	app := NewApp(nil)

	require.False(t, app.requestSettingsOpen())
	require.True(t, app.settingsPending)
	require.True(t, app.markFrontendReady())
	require.False(t, app.settingsPending)
	require.True(t, app.requestSettingsOpen())
	require.False(t, app.markFrontendReady())
}

func TestSettingsClosesScrollingCaptureBeforeLateEditorCancellation(t *testing.T) {
	app := NewApp(nil)
	app.captureInFlight = true
	app.scrollCapture = &capture.ManualScrollCapture{}
	app.windowVisible = true
	processing, cancelProcessing := context.WithCancel(context.Background())
	defer cancelProcessing()
	app.processing = cancelProcessing
	reply, cancelReply := context.WithCancel(context.Background())
	defer cancelReply()
	app.extensionProcessing = cancelReply
	app.extensionRequestID = "reply"

	require.NoError(t, app.ShowSettings())
	require.Nil(t, app.scrollCapture)
	require.Zero(t, app.scrollOverlay)
	require.False(t, app.captureInFlight)
	require.ErrorIs(t, processing.Err(), context.Canceled)
	require.ErrorIs(t, reply.Err(), context.Canceled)

	// Simulate the settings shell being shown before the old editor's
	// asynchronous unmount cleanup reaches the backend.
	app.windowVisible = true
	require.NoError(t, app.CancelScrollingScreenshot())
	require.True(t, app.windowVisible)
	wasVisible, _, started := app.beginCapture()
	require.True(t, started)
	require.True(t, wasVisible)
}

func TestTranslateRegionRejectsInvalidRegion(t *testing.T) {
	app := NewApp(nil)

	require.Error(t, app.TranslateRegion(TranslateRegionRequest{Width: 4, Height: 10}, "to-zh", 1))
	require.Error(t, app.TranslateRegion(TranslateRegionRequest{X: 0, Y: 0, Width: 20000, Height: 100}, "to-zh", 1))
	require.Error(t, app.TranslateRegion(TranslateRegionRequest{X: 2_000_000, Y: 0, Width: 100, Height: 100}, "to-zh", 1))
}

func TestTranslateRegionRequiresCapturedFrame(t *testing.T) {
	app := NewApp(nil)
	app.ctx = context.Background()

	err := app.TranslateRegion(TranslateRegionRequest{X: 0, Y: 0, Width: 100, Height: 100}, "to-zh", 1)
	require.Error(t, err)
	require.Contains(t, err.Error(), "no captured frame")
}

func TestTranslateRegionClipsToFrameBounds(t *testing.T) {
	frame := solidTestFrame(400, 300)
	cropped, rect, err := cropTranslationRegion(context.Background(), frame, TranslateRegionRequest{X: 350, Y: 0, Width: 200, Height: 300})
	require.NoError(t, err)
	require.Equal(t, image.Rect(350, 0, 400, 300), rect)
	require.Equal(t, image.Rect(0, 0, 100, 600), cropped.Bounds())
	_, _, err = cropTranslationRegion(context.Background(), frame, TranslateRegionRequest{X: 500, Y: 500, Width: 100, Height: 100})
	require.ErrorContains(t, err, "outside the captured frame")
}

func solidTestFrame(width int, height int) *image.RGBA {
	frame := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			frame.SetRGBA(x, y, color.RGBA{R: 20, G: 30, B: 40, A: 255})
		}
	}
	return frame
}

func TestEarlyCaptureDeliveredOnceAndOnlyWhileCurrent(t *testing.T) {
	app := NewApp(nil)
	t.Cleanup(app.lifetimeStop)
	publish := func() uint64 {
		_, id, ok := app.beginCapture()
		require.True(t, ok)
		app.publishCapture(capture.Result{Frame: solidTestFrame(80, 50), ImageBytes: []byte("test"), Width: 80, Height: 50, OriginX: -1920}, "translate", id, "", app.captureStartedAt)
		app.finishCapture(id)
		return id
	}
	require.False(t, app.requestSettingsOpen())
	first := publish()
	require.NotNil(t, app.pendingCapture)
	require.Nil(t, app.pendingCapture.Frame)
	require.Nil(t, app.pendingCapture.ImageBytes)
	require.NotEmpty(t, app.pendingCapture.Image)
	require.Zero(t, app.captureEmittedAt)
	second := publish()
	require.Greater(t, second, first)
	require.Equal(t, second, app.pendingCapture.CaptureID)
	require.Equal(t, -1920, app.pendingCapture.OriginX)
	require.False(t, app.markFrontendReady())
	require.Nil(t, app.pendingCapture)
	sent := app.captureEmittedAt
	require.NotZero(t, sent)
	require.False(t, app.markFrontendReady())
	require.Equal(t, sent, app.captureEmittedAt)
	publish()
	require.Nil(t, app.pendingCapture)
	require.NotZero(t, app.captureEmittedAt)
}

func TestDismissPendingCaptureBeforeFrontendReady(t *testing.T) {
	for _, mode := range []string{"dismiss", "settings", "shutdown"} {
		t.Run(mode, func(t *testing.T) {
			app := NewApp(nil)
			t.Cleanup(app.lifetimeStop)
			_, id, _ := app.beginCapture()
			app.publishCapture(capture.Result{Frame: solidTestFrame(80, 50), ImageBytes: []byte("test")}, "screenshot", id, "", app.captureStartedAt)
			app.finishCapture(id)
			require.NotNil(t, app.pendingCapture)
			switch mode {
			case "dismiss":
				require.NoError(t, app.HideWindow())
			case "settings":
				require.NoError(t, app.ShowSettings())
			case "shutdown":
				app.stopBackgroundWork()
			}
			require.Nil(t, app.pendingCapture)
			require.Nil(t, app.frame)
			require.Zero(t, app.captureAssets.bytes)
			app.markFrontendReady()
			require.Zero(t, app.captureEmittedAt)
		})
	}
}
