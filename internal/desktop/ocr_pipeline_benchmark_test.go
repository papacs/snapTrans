package desktop

import (
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/capture"
	"snaptrans/internal/config"
	"snaptrans/internal/ocr"
	"snaptrans/internal/translator"
)

// Use a synthetic PNG with readable text and the bundled RapidOCR executable.
func regionFixture(b testing.TB) (*App, config.Config, *image.RGBA) {
	b.Helper()
	path, exe := os.Getenv("SNAPTRANS_BENCH_IMAGE"), os.Getenv("SNAPTRANS_OCR_EXE")
	if path == "" || exe == "" {
		b.Skip("set SNAPTRANS_BENCH_IMAGE and SNAPTRANS_OCR_EXE")
	}
	file, err := os.Open(path)
	require.NoError(b, err)
	defer file.Close()
	sample, err := png.Decode(file)
	require.NoError(b, err)
	frame := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	draw.Draw(frame, frame.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(frame, frame.Bounds(), sample, sample.Bounds().Min, draw.Src)
	app := NewApp(nil)
	b.Cleanup(app.lifetimeStop)
	cfg := config.Default()
	cfg.PersistentOCR, cfg.RapidOCRPath = true, exe
	app.ocrWorker = ocr.NewRapidOCRWorker(exe, 15*time.Second)
	app.ocrWorkerConfig = workerSettings(cfg)
	b.Cleanup(func() { app.ocrWorker.Close() })
	return app, cfg, frame
}

// Measure a new child process separately from a new selection. Bypass the
// result cache in both cases. Only the synthetic fixture is sent to local OCR.
func TestLocalRegionLatency(t *testing.T) {
	count := os.Getenv("SNAPTRANS_REGION_LATENCY")
	if count == "" {
		t.Skip("opt in with a sample count per region")
	}
	n, err := strconv.Atoi(count)
	require.NoError(t, err)
	require.Positive(t, n)
	app, cfg, frame := regionFixture(t)
	ctx := context.Background()
	for _, size := range []image.Point{{450, 150}, {790, 480}, {1919, 1079}} {
		t.Run(fmt.Sprintf("%dx%d", size.X, size.Y), func(t *testing.T) {
			req := TranslateRegionRequest{Width: size.X, Height: size.Y}
			ref, err := capture.EncodePNGBytes(frame.SubImage(image.Rectangle{Max: size}))
			require.NoError(t, err)
			expected, err := app.ocrWorker.RunImage(ctx, ocr.ImageFromBytes(ref))
			require.NoError(t, err)
			require.NotEmpty(t, expected.Blocks)
			var cold, warm []time.Duration
			for i := 0; i < n; i++ {
				app.ocrWorker.Close()
				app.ocrWorker = ocr.NewRapidOCRWorker(cfg.RapidOCRPath, 15*time.Second)
				for _, times := range []*[]time.Duration{&cold, &warm} {
					app.ocrCache.Clear()
					started := time.Now()
					result, err := app.runRegionOCR(ctx, cfg, frame, req, i)
					*times = append(*times, time.Since(started))
					require.NoError(t, err)
					require.Equal(t, expected, result, "including all text and normalized boxes")
				}
			}
			reportLatency(t.Logf, "cold", cold)
			reportLatency(t.Logf, "warm", warm)
		})
	}
}

// Keep the first sample visible even when a single cold start falls outside
// the nearest-rank P95. Callers pass a completed, nonempty set of samples.
func reportLatency(logf func(string, ...any), label string, values []time.Duration) {
	first, n := values[0], len(values)
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	over := sort.Search(n, func(i int) bool { return values[i] >= time.Second })
	logf("%s: median=%v p95=%v first=%v max=%v at_least_1s=%d/%d", label,
		values[(n-1)/2], values[(95*n-1)/100], first, values[n-1], n-over, n)
}

func TestLatencyReportIncludesColdStartOutsideP95(t *testing.T) {
	samples := make([]time.Duration, 20)
	samples[0] = time.Second
	for i := 1; i < len(samples); i++ {
		samples[i] = time.Duration(i) * time.Millisecond
	}
	var log string
	reportLatency(func(format string, args ...any) { log = fmt.Sprintf(format, args...) }, "OCR", samples)
	require.Equal(t, "OCR: median=10ms p95=19ms first=1s max=1s at_least_1s=1/20", log)
}

// Time the native crop and local OCR path through the first streamed token.
// The loopback response is fixed so network and model latency stay out of it.
func BenchmarkRegionFirstToken(b *testing.B) {
	app, cfg, frame := regionFixture(b)
	req := TextActionRequest{Region: &TranslateRegionRequest{CaptureID: 1, Width: 1920, Height: 1080}}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"[1] sample\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	client := translator.NewOpenAICompatible(translator.Options{APIKey: "test", Model: "test", BaseURL: server.URL})
	ctx := translator.WithFreshTranslation(context.Background())
	run := func(b *testing.B) time.Duration {
		start := time.Now()
		text, err := app.replySource(ctx, cfg, req, frame)
		require.NoError(b, err)
		var first time.Duration
		seen := false
		// Use one paragraph so the fixed reply covers every input region.
		err = client.Translate(ctx, strings.Join(strings.Fields(text), " "), translator.DirectionToChinese, func(s string) {
			if !seen && s != "" {
				seen = true
				first = time.Since(start)
			}
		})
		require.NoError(b, err)
		require.True(b, seen, "no streamed token")
		return first
	}
	run(b) // Exclude worker startup and connection setup.
	for _, name := range []string{"Recognize", "Reuse", "Recapture"} {
		b.Run(name, func(b *testing.B) {
			var total time.Duration
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if name == "Recognize" {
					app.ocrCache.Clear()
				} else if name == "Recapture" {
					req.Region.CaptureID++
				}
				total += run(b)
			}
			b.ReportMetric(float64(total.Microseconds())/1000/float64(b.N), "ms/first-token")
		})
	}
}

// Exercise actual Windows OCR and the capture lifecycle without opening the
// UI, reading desktop pixels or contacting a translation service.
func TestLocalRegionSoak(t *testing.T) {
	if os.Getenv("SNAPTRANS_REGION_SOAK") != "1" {
		t.Skip("opt in to repeated synthetic capture and cancellation")
	}
	iterations := 120
	if s := os.Getenv("SNAPTRANS_SOAK_CAPTURES"); s != "" {
		n, err := strconv.Atoi(s)
		require.NoError(t, err)
		require.True(t, n >= 120 && n%30 == 0, "SNAPTRANS_SOAK_CAPTURES must be a multiple of 30, at least 120")
		iterations = n
	}
	app, cfg, sample := regionFixture(t)
	reference, err := capture.EncodePNGBytes(sample)
	require.NoError(t, err)
	expected, err := app.ocrWorker.RunImage(context.Background(), ocr.ImageFromBytes(reference))
	require.NoError(t, err)
	require.NotEmpty(t, expected.Text)
	require.NotEmpty(t, expected.Blocks)
	var firstHeap uint64
	var firstGoroutines int
	canceled := 0
	for i := 1; i <= iterations; i++ {
		_, id, ok := app.beginCapture()
		require.True(t, ok)
		frame := image.NewRGBA(sample.Bounds())
		copy(frame.Pix, sample.Pix)
		raw, err := capture.EncodeOCRPNG(context.Background(), frame)
		require.NoError(t, err)
		app.publishCapture(capture.Result{Frame: frame, ImageBytes: raw, Width: 1920, Height: 1080}, "translate", id, "", time.Now())
		app.finishCapture(id)
		ctx, stop := app.newProcessingContext(id)
		region := TranslateRegionRequest{CaptureID: id, Width: 1920, Height: 1080}
		if i%10 == 1 {
			app.ocrCache.Clear()
			done := make(chan error, 1)
			go func() {
				_, err := app.runRegionOCR(ctx, cfg, frame, region, i)
				done <- err
			}()
			time.Sleep(80 * time.Millisecond)
			require.NoError(t, app.HideWindow())
			select {
			case err := <-done:
				require.ErrorIs(t, err, context.Canceled)
			case <-time.After(3 * time.Second):
				t.Fatal("interrupted OCR failed to stop")
			}
			canceled++
		} else {
			got, err := app.runRegionOCR(ctx, cfg, frame, region, i)
			require.NoError(t, err)
			require.Equal(t, expected, got, "recognized text and normalized boxes must match the uncompressed PNG")
			repeat, err := app.runRegionOCR(ctx, cfg, frame, region, i)
			require.NoError(t, err)
			require.Equal(t, expected, repeat)
			require.NoError(t, app.HideWindow())
		}
		stop()
		require.Nil(t, app.frame)
		require.Zero(t, app.captureAssets.bytes)
		require.Empty(t, app.captureAssets.images)
		require.Nil(t, app.processing)
		if i%30 == 0 {
			runtime.GC()
			runtime.GC()
			var stats runtime.MemStats
			runtime.ReadMemStats(&stats)
			goroutines := runtime.NumGoroutine()
			t.Logf("captures=%d canceled=%d live_go_bytes=%d goroutines=%d", i, canceled, stats.HeapAlloc, goroutines)
			if i == 30 {
				firstHeap, firstGoroutines = stats.HeapAlloc, goroutines
			} else {
				require.Less(t, stats.HeapAlloc, firstHeap+(6<<20), "a full HD frame may have been retained")
				require.LessOrEqual(t, goroutines, firstGoroutines+4)
			}
		}
	}
	runtime.KeepAlive(sample)
	runtime.KeepAlive(app)
}
