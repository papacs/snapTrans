package desktop

import (
	"context"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/config"
	"snaptrans/internal/ocr"
)

func TestCachedVisionLayoutRequiresIdenticalFrozenPixels(t *testing.T) {
	ctx := context.Background()
	cfg := config.Default()
	frame := image.NewRGBA(image.Rect(-20, -10, 100, 80))
	rect := image.Rect(-10, 2, 80, 60)
	crop := frame.SubImage(rect).(*image.RGBA)
	key, err := regionCacheKey(ctx, cfg, crop)
	require.NoError(t, err)
	key.region = ocrRegion{captureID: 1, rect: rect}
	var cache ocrResultCache
	defer cache.Clear()
	_, err = cache.Run(ctx, key, func() (ocr.Result, error) {
		return ocr.Result{Text: "sample", Blocks: []ocr.Block{{Text: "sample", X: .15}}}, nil
	})
	require.NoError(t, err)
	got, ok := cache.cachedLayout(ctx, cfg, crop, 2)
	require.True(t, ok)
	require.Equal(t, .15, got.Blocks[0].X)
	crop.Pix[0]++
	_, ok = cache.cachedLayout(ctx, cfg, crop, 3)
	require.False(t, ok)
	crop.Pix[0]--
	cfg.OCRLanguage = "th"
	_, ok = cache.cachedLayout(ctx, cfg, crop, 4)
	require.False(t, ok)
}

func TestVisionNativeStripDoesNotReplaceStandardOCR(t *testing.T) {
	ctx, cfg := context.Background(), config.Default()
	crop := image.NewRGBA(image.Rect(0, 0, 706, 83))
	key, err := regionCacheKey(ctx, cfg, crop)
	require.NoError(t, err)
	key.region = ocrRegion{1, crop.Rect}
	key.nativePreview = true
	var cache ocrResultCache
	defer cache.Clear()
	_, err = cache.Run(ctx, key, func() (ocr.Result, error) { return ocr.Result{Text: "draft"}, nil })
	require.NoError(t, err)
	_, ok := cache.lookupRegion(key.region, key.settings)
	require.False(t, ok)
	_, ok = cache.cachedLayout(ctx, cfg, crop, 2)
	require.True(t, ok)
	key.nativePreview = false
	actual, err := cache.Run(ctx, key, func() (ocr.Result, error) { return ocr.Result{Text: "standard"}, nil })
	require.NoError(t, err)
	require.Equal(t, "standard", actual.Text)
}

func TestOCRCacheAlternatingRegionsAndPrivacy(t *testing.T) {
	app := NewApp(nil)
	defer app.lifetimeStop()
	cfg := config.Default()
	cfg.PersistentOCR = false
	app.syncOCRWorker(cfg)
	calls := 0
	recognize := func(source string) ocr.Result {
		t.Helper()
		result, err := app.ocrCache.Run(context.Background(), dataURLCacheKey(cfg, source), func() (ocr.Result, error) {
			calls++
			return ocr.Result{Text: source, Blocks: []ocr.Block{{Text: source}}}, nil
		})
		require.NoError(t, err)
		return result
	}
	recognize("A").Blocks[0].Text = "modified"
	recognize("B")
	require.Equal(t, "A", recognize("A").Blocks[0].Text)
	require.Equal(t, 2, calls)
	require.NoError(t, app.ClearHistory())
	recognize("A")
	require.Equal(t, 3, calls)
	cfg.RecordHistory = false
	app.syncOCRWorker(cfg)
	recognize("A")
	recognize("A")
	recognize("B")
	recognize("A")
	require.Equal(t, 6, calls)
}

func TestOCRCachePromotesRecentlyUsedAndExpiresBothLookupPaths(t *testing.T) {
	var c ocrResultCache
	cfg := config.Default()
	calls := 0
	keyFor := func(s string) ocrCacheKey {
		key := dataURLCacheKey(cfg, s)
		key.region = ocrRegion{1, image.Rect(int(s[0]), 0, 200, 100)}
		return key
	}
	run := func(source string) {
		t.Helper()
		_, err := c.Run(context.Background(), keyFor(source), func() (ocr.Result, error) {
			calls++
			return ocr.Result{Text: source}, nil
		})
		require.NoError(t, err)
	}
	for _, s := range []string{"A", "B", "C", "D", "A", "E", "A", "B"} {
		run(s)
	}
	require.Equal(t, 6, calls)
	require.Len(t, c.entries, 4)
	c.entries[0].expires = time.Now().Add(-time.Second)
	key := keyFor("B")
	_, ok := c.lookupRegion(key.region, key.settings)
	require.False(t, ok)
	run("B")
	require.Equal(t, 7, calls)
	c.entries[0].expires = time.Now().Add(-time.Second)
	run("B")
	require.Equal(t, 8, calls)
}

func TestOCRCacheExpiryWhileIdleAndAfterClear(t *testing.T) {
	var c ocrResultCache
	defer c.Clear()
	run := func(s string) {
		_, err := c.Run(context.Background(), dataURLCacheKey(config.Default(), s), func() (ocr.Result, error) { return ocr.Result{Text: s}, nil })
		require.NoError(t, err)
	}
	run("earlier")
	run("current")
	c.entries[1].expires = time.Now().Add(-time.Second)
	c.expire()
	require.Len(t, c.entries, 1)
	require.Equal(t, "current", c.entries[0].result.Text)
	c.Clear()
	run("different")
	c.expire()
	require.Len(t, c.entries, 1)
	require.Equal(t, "different", c.entries[0].result.Text)
}

func TestOCRCacheTimerFreesIdleEntries(t *testing.T) {
	var c ocrResultCache
	defer c.Clear()
	_, err := c.Run(context.Background(), dataURLCacheKey(config.Default(), "data"), func() (ocr.Result, error) {
		return ocr.Result{Text: "expires"}, nil
	})
	require.NoError(t, err)
	c.mu.Lock()
	c.entries[0].expires = time.Now()
	c.entries[0].timer.Reset(time.Millisecond)
	c.mu.Unlock()
	require.Eventually(t, func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return len(c.entries) == 0
	}, time.Second, 5*time.Millisecond)
}

func TestOCRCacheHitPreventsLateInsert(t *testing.T) {
	var c ocrResultCache
	defer c.Clear()
	cfg := config.Default()
	a, b := dataURLCacheKey(cfg, "A"), dataURLCacheKey(cfg, "B")
	ctx := context.Background()
	_, err := c.Run(ctx, a, func() (ocr.Result, error) { return ocr.Result{Text: "A"}, nil })
	require.NoError(t, err)
	_, err = c.Run(ctx, b, func() (ocr.Result, error) {
		got, err := c.Run(ctx, a, func() (ocr.Result, error) { t.Fatal("expected a hit"); return ocr.Result{}, nil })
		require.Equal(t, "A", got.Text)
		return ocr.Result{Text: "late"}, err
	})
	require.NoError(t, err)
	require.Len(t, c.entries, 1)
	require.Equal(t, a, c.entries[0].key)
}

func TestOCRCacheLimitsApplyToTheEntireWorkingSet(t *testing.T) {
	cfg := config.Default()
	for _, large := range []ocr.Result{{Text: strings.Repeat("x", 64<<10)}, {Text: "x", Blocks: make([]ocr.Block, 2048)}} {
		var c ocrResultCache
		for i, res := range []ocr.Result{{Text: "small", Blocks: []ocr.Block{{Text: "small"}}}, large} {
			_, err := c.Run(context.Background(), dataURLCacheKey(cfg, string(rune('a'+i))), func() (ocr.Result, error) { return res, nil })
			require.NoError(t, err)
		}
		require.Len(t, c.entries, 1)
		require.Equal(t, large.Text, c.entries[0].result.Text)
	}
}
