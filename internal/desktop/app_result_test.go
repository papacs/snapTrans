package desktop

import (
	"testing"

	"snaptrans/internal/config"

	"github.com/stretchr/testify/require"
)

func TestOneShotInputOverrides(t *testing.T) {
	cfg := config.Default()
	cfg.DirectImageInput = true
	request := TranslateRegionRequest{InputMode: "ocr", OCRLanguage: "th"}
	require.NoError(t, request.validateInput())
	local := request.inputConfig(cfg)
	require.False(t, local.DirectImageInput)
	require.Equal(t, "th", local.OCRLanguage)
	require.True(t, cfg.DirectImageInput)
	require.Equal(t, "default", cfg.OCRLanguage)
	require.True(t, (TranslateRegionRequest{InputMode: "image"}).inputConfig(local).DirectImageInput)
	auto := TranslateRegionRequest{InputMode: "ocr", OCRLanguage: "auto"}
	require.NoError(t, auto.validateInput())
	require.False(t, auto.inputConfig(cfg).DirectImageInput)
	require.Equal(t, "auto", auto.inputConfig(cfg).OCRLanguage)
	for _, invalid := range []TranslateRegionRequest{
		{OCRLanguage: "th"}, {InputMode: "image", OCRLanguage: "default"},
		{InputMode: "image", OCRLanguage: "auto"}, {InputMode: "ocr", OCRLanguage: "other"},
	} {
		require.Error(t, invalid.validateInput())
	}
}

func TestLateSelectionCannotReadNewerCapture(t *testing.T) {
	app := NewApp(nil)
	app.captureEpoch = 42
	app.frame = solidTestFrame(160, 90)
	for _, input := range []string{"ocr", "image"} {
		for _, id := range []uint64{0, 41} {
			region := TranslateRegionRequest{CaptureID: id, Width: 100, Height: 50, InputMode: input}
			require.ErrorContains(t, app.TranslateRegion(region, "to-zh", 1), "expired")
			request := TextActionRequest{ID: "stale", Action: "reply", Region: &region, InputMode: input}
			require.ErrorContains(t, app.StartTextAction(request), "expired")
		}
	}
}

func TestOnlyActiveEditorCanRestoreAndRetryScroll(t *testing.T) {
	app := NewApp(nil)
	app.captureDisplay = captureDisplay{-2256, -424, 2256, 1504, 1.75}
	app.editorCaptureID = 7
	app.captureEpoch = 8 // A failed scroll released its frame and advanced the epoch.
	region := ScrollCaptureRequest{CaptureID: 7, X: -1904, Y: -214, Width: 1904, Height: 1294}
	require.True(t, app.scrollRegionCurrentLocked(region))
	require.True(t, app.captureWindowCurrentLocked(7))
	require.False(t, app.captureWindowCurrentLocked(6))
	app.captureInFlight = true
	require.False(t, app.captureWindowCurrentLocked(7))
	app.captureInFlight = false
	outside := region
	outside.Width++
	require.False(t, app.scrollRegionCurrentLocked(outside))
	stale := region
	stale.CaptureID = 6
	require.False(t, app.scrollRegionCurrentLocked(stale))
	_, next, started := app.beginCapture()
	require.True(t, started)
	require.False(t, app.scrollRegionCurrentLocked(region))
	require.False(t, app.captureWindowCurrentLocked(7))
	app.finishCapture(next)
	app.editorCaptureID = next
	app.invalidateCaptureRequest()
	require.False(t, app.captureWindowCurrentLocked(next))
}

func TestEnvironmentReportsMissingShortcutsAndOCR(t *testing.T) {
	a := NewApp(nil)
	a.cfg = config.Default()
	a.cfg.RapidOCRPath = t.TempDir()
	got := a.GetEnvironmentStatus()
	require.Equal(t, "missing", got.OCRStatus)
	require.False(t, got.OCRReady)
	require.Equal(t, []string{a.cfg.ShortcutKey, a.cfg.ScreenshotShortcutKey, a.cfg.ReplyShortcutKey}, got.UnavailableShortcuts)
}
