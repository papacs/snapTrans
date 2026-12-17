package desktop

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/capture"
	"snaptrans/internal/config"
	"snaptrans/internal/logfile"
	"snaptrans/internal/ocr"
)

// An offset view of a larger desktop exercises stride and edge handling.
// Include both repeated rows and a different scanline at every y.
func resolutionFrame(width, height int, gradient bool) *image.RGBA {
	parent := image.NewRGBA(image.Rect(-40, -60, width+55, height+31))
	frame := parent.SubImage(image.Rect(-17, -13, width-17, height-13)).(*image.RGBA)
	for y := 0; y < height; y++ {
		row := frame.Pix[y*frame.Stride:]
		for x := 0; x < width; x++ {
			v := byte(246)
			if gradient {
				v = byte(x/13 + y)
			} else if x >= width/8 && x < width/2 && y%36 >= 10 && y%36 <= 21 && x%11 > 2 {
				v = 32
			}
			p := row[4*x:]
			p[0], p[1], p[2], p[3] = v, v-9, v-15, 255
		}
	}
	return frame
}

func BenchmarkLargeSelection(b *testing.B) {
	ctx := context.Background()
	cfg := config.Default()
	for _, size := range []image.Point{{1920, 1080}, {3840, 2160}} {
		for _, gradient := range []bool{false, true} {
			frame := resolutionFrame(size.X, size.Y, gradient)
			name := fmt.Sprintf("%d/gradient=%t", size.X, gradient)
			b.Run(name+"/PNG", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					_, err := capture.EncodeOCRPNG(ctx, frame)
					require.NoError(b, err)
				}
			})
			b.Run(name+"/fingerprint", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					_, err := regionCacheKey(ctx, cfg, frame)
					require.NoError(b, err)
				}
			})
		}
	}
}

func TestLargeSelectionRunBoundaries(t *testing.T) {
	cfg := config.Default()
	ctx := context.Background()
	width, height := 1921, 1081
	view := resolutionFrame(width, height, false)
	clone := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(clone, clone.Rect, view, view.Rect.Min, draw.Src)
	key := func(crop *image.RGBA) ocrCacheKey {
		got, err := regionCacheKey(ctx, cfg, crop)
		require.NoError(t, err)
		return got
	}
	want := key(view)
	require.Equal(t, want, key(clone))
	view.Pix[width*4] ^= 1
	require.Equal(t, want, key(view), "ignore the next pixel outside each row")
	for i := 0; i < 4; i++ {
		for _, y := range []int{i * height / 4, (i+1)*height/4 - 1} {
			for _, x := range []int{0, width*4 - 1} {
				offset := y*view.Stride + x
				view.Pix[offset] ^= 1
				require.NotEqual(t, want, key(view), "band %d at %d,%d", i, x, y)
				view.Pix[offset] ^= 1
			}
		}
	}
	// The same two colors in the same order but with a different run length.
	copy(clone.Pix[9*clone.Stride:], clone.Pix[10*clone.Stride:11*clone.Stride])
	require.NotEqual(t, want, key(clone))
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	empty, err := regionCacheKey(cancelled, cfg, view)
	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, empty)
}

// Cancel only after hashing has started, including under GOMAXPROCS=1.
type cancelDuringHash struct {
	context.Context
	checks atomic.Int32
	cancel context.CancelFunc
}

func (ctx *cancelDuringHash) Err() error {
	if ctx.checks.Add(1) == 6 {
		ctx.cancel()
	}
	return ctx.Context.Err()
}

func TestLargeSelectionCancelDuringHash(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	check := &cancelDuringHash{Context: ctx, cancel: cancel}
	frame := resolutionFrame(1921, 1081, true)
	key, err := regionCacheKey(check, config.Default(), frame)
	// No worker should still be reading the caller's frame after cancellation.
	clear(frame.Pix)
	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, key)
}

func TestLargeSelectionTiming(t *testing.T) {
	app := NewApp(nil)
	defer app.lifetimeStop()
	path := filepath.Join(t.TempDir(), "test.log")
	app.log = logfile.NewLogger(path, 0)
	app.windowStarted = time.Now().Add(-time.Second)
	require.NoError(t, app.FrontendReady())
	ctx := context.Background()
	cfg := config.Default()
	crop := resolutionFrame(1921, 1081, false)
	key, err := regionCacheKey(ctx, cfg, crop)
	require.NoError(t, err)
	_, err = app.ocrCache.Run(ctx, key, func() (ocr.Result, error) {
		return ocr.Result{Text: "PRIVATE_TEXT"}, nil
	})
	require.NoError(t, err)
	req := TranslateRegionRequest{CaptureID: 2, X: crop.Rect.Min.X, Y: crop.Rect.Min.Y, Width: crop.Rect.Dx(), Height: crop.Rect.Dy()}
	result, err := app.runRegionOCR(ctx, cfg, crop, req, 11)
	require.NoError(t, err)
	require.Equal(t, "PRIVATE_TEXT", result.Text)
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Regexp(t, "frontend_ready_ms=[1-9][0-9]{3,}", string(raw))
	require.Regexp(t, "generation=11 backend_crop .*crop_ms=[0-9]+ fingerprint_ms=[0-9]+", string(raw))
	require.NotContains(t, string(raw), "PRIVATE_")
}

func TestLargeSelectionLossless(t *testing.T) {
	if testing.Short() {
		t.Skip("full size image round trip")
	}
	ctx := context.Background()
	for _, gradient := range []bool{false, true} {
		frame := resolutionFrame(3840, 2160, gradient)
		raw, err := capture.EncodeOCRPNG(ctx, frame)
		require.NoError(t, err)
		img, err := png.Decode(bytes.NewReader(raw))
		require.NoError(t, err)
		got := img.(*image.RGBA)
		require.Equal(t, frame.Rect.Size(), got.Rect.Size())
		for y := 0; y < frame.Rect.Dy(); y++ {
			row := frame.Pix[y*frame.Stride:][:frame.Rect.Dx()*4]
			require.True(t, bytes.Equal(row, got.Pix[y*got.Stride:][:len(row)]), "row %d", y)
		}
	}
}

// Each fresh 4K frame has the same synthetic content. Compare every OCR
// block with the standard PNG path, then exercise reuse across capture IDs.
func TestLocal4KSelection(t *testing.T) {
	count := os.Getenv("SNAPTRANS_4K_SAMPLES")
	if count == "" {
		t.Skip("set SNAPTRANS_4K_SAMPLES and the region fixture paths")
	}
	n, err := strconv.Atoi(count)
	require.NoError(t, err)
	require.Positive(t, n)
	a, cfg, sample := regionFixture(t)
	ctx := context.Background()
	r := image.Rect(37, 21, 37+3840, 21+2160)
	frame := image.NewRGBA(image.Rect(0, 0, 4096, 2304))
	draw.Draw(frame, r, image.White, image.Point{}, draw.Src)
	draw.Draw(frame, sample.Bounds().Add(image.Pt(1531, 967)), sample, image.Point{}, draw.Src)
	raw, err := capture.EncodePNGBytes(frame.SubImage(r))
	require.NoError(t, err)
	expected, err := a.ocrWorker.RunImage(ctx, ocr.ImageFromBytes(raw))
	require.NoError(t, err)
	require.NotEmpty(t, expected.Blocks)
	var fresh, reused []time.Duration
	req := TranslateRegionRequest{X: r.Min.X, Y: r.Min.Y, Width: r.Dx(), Height: r.Dy()}
	for i := 0; i < n; i++ {
		a.ocrCache.Clear()
		for _, series := range []*[]time.Duration{&fresh, &reused} {
			req.CaptureID++
			at := time.Now()
			got, err := a.runRegionOCR(ctx, cfg, frame, req, i)
			*series = append(*series, time.Since(at))
			require.NoError(t, err)
			require.Equal(t, expected, got)
		}
	}
	t.Logf("verified %d blocks per image, including normalized coordinates", len(expected.Blocks))
	reportLatency(t.Logf, "4K fresh", fresh)
	reportLatency(t.Logf, "4K recaptured", reused)
}
