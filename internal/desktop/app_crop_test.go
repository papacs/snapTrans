package desktop

import (
	"context"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/config"
	"snaptrans/internal/ocr"
)

func TestOCRRegionFingerprintRespectsStrideAndDimensions(t *testing.T) {
	frame := image.NewRGBA(image.Rect(-20, -10, 420, 250))
	r := TranslateRegionRequest{X: 14, Y: 23, Width: 192, Height: 96}
	ctx := context.Background()
	cfg := config.Default()
	keyFor := func(region TranslateRegionRequest) ocrCacheKey {
		view, _, err := cropTranslationRegion(ctx, frame, region)
		require.NoError(t, err)
		require.Equal(t, image.Rect(0, 0, region.Width, region.Height), view.Bounds())
		require.Equal(t, frame.Stride, view.Stride)
		key, err := regionCacheKey(ctx, cfg, view)
		require.NoError(t, err)
		return key
	}
	key := keyFor(r)
	frame.SetRGBA(r.X+r.Width, r.Y, color.RGBA{A: 255})
	require.Equal(t, key, keyFor(r), "outside pixels must not enter the digest")
	vertical := r
	vertical.Width, vertical.Height = r.Height, r.Width
	require.NotEqual(t, key, keyFor(vertical), "the same pixel sequence in a different shape needs a different key")
	frame.SetRGBA(r.X+r.Width-1, r.Y+r.Height-1, color.RGBA{A: 255})
	require.NotEqual(t, key, keyFor(r), "the last pixel must be included")
}

func TestRegionReuseNeedsSameFrozenPixelsAndOCRSettings(t *testing.T) {
	ctx := context.Background()
	app := NewApp(nil)
	defer app.lifetimeStop()
	cfg := config.Default()
	frame := solidTestFrame(240, 160)
	region := TranslateRegionRequest{CaptureID: 4, X: 20, Y: 30, Width: 120, Height: 100}
	crop, rect, err := cropTranslationRegion(ctx, frame, region)
	require.NoError(t, err)
	key, err := regionCacheKey(ctx, cfg, crop)
	require.NoError(t, err)
	key.region = ocrRegion{region.CaptureID, rect}
	want := ocr.Result{Text: "read", Blocks: []ocr.Block{{Text: "read"}}}
	_, err = app.ocrCache.Run(ctx, key, func() (ocr.Result, error) { return want, nil })
	require.NoError(t, err)
	got, ok := app.ocrCache.lookupRegion(key.region, workerSettings(cfg))
	require.True(t, ok)
	got.Blocks[0].Text = "modified"
	for _, ref := range []ocrRegion{{0, rect}, {5, rect}, {4, rect.Add(image.Pt(1, 0))}} {
		_, ok = app.ocrCache.lookupRegion(ref, workerSettings(cfg))
		require.False(t, ok)
	}
	changed := cfg
	changed.OCRLanguage = "auto"
	_, ok = app.ocrCache.lookupRegion(key.region, workerSettings(changed))
	require.False(t, ok)
	region.CaptureID++
	got, err = app.runRegionOCR(ctx, cfg, frame, region, 1)
	require.NoError(t, err)
	require.Equal(t, want, got)
	_, ok = app.ocrCache.lookupRegion(ocrRegion{region.CaptureID, rect}, workerSettings(cfg))
	require.True(t, ok)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = app.runRegionOCR(cancelled, cfg, frame, region, 2)
	require.ErrorIs(t, err, context.Canceled)
}

func TestLateOCRResultCannotEvictNewerSelection(t *testing.T) {
	var cache ocrResultCache
	cfg := config.Default()
	ctx := context.Background()
	first, second := dataURLCacheKey(cfg, "old"), dataURLCacheKey(cfg, "new")
	_, err := cache.Run(ctx, first, func() (ocr.Result, error) {
		_, err := cache.Run(ctx, second, func() (ocr.Result, error) { return ocr.Result{Text: "new"}, nil })
		return ocr.Result{Text: "late"}, err
	})
	require.NoError(t, err)
	require.Len(t, cache.entries, 1)
	require.Equal(t, second, cache.entries[0].key)
	require.Equal(t, "new", cache.entries[0].result.Text)
	for _, long := range []ocr.Result{{Text: strings.Repeat("a", 65537)}, {Text: "data", Blocks: make([]ocr.Block, 2049)}} {
		got, err := cache.Run(ctx, first, func() (ocr.Result, error) { return long, nil })
		require.NoError(t, err)
		require.Equal(t, long, got)
		require.Len(t, cache.entries, 1)
		require.Equal(t, second, cache.entries[0].key, "return large results without retaining them")
	}
}

func TestInvalidRegionDoesNotCancelCurrentTranslation(t *testing.T) {
	app := NewApp(nil)
	defer app.lifetimeStop()
	_, epoch, _ := app.beginCapture()
	app.frame = solidTestFrame(120, 120)
	ctx, cancel := app.newProcessingContext(epoch)
	defer cancel()
	err := app.TranslateRegion(TranslateRegionRequest{CaptureID: epoch, X: 130, Width: 10, Height: 10}, "to-zh", 5)
	require.ErrorContains(t, err, "outside")
	require.NoError(t, ctx.Err())
}
