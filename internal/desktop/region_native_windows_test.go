//go:build windows && production

package desktop

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"snaptrans/internal/capture"
	"snaptrans/internal/config"
	"snaptrans/internal/ocr"
	"snaptrans/internal/translator"
)

// Use the isolated Wails session and an in-memory OCR result. The first
// loopback response waits for cancellation while a second capture takes over.
func checkNativeRegionReplacement(ctx context.Context, app *App, logf func(string, ...any)) error {
	first, stopped := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	testCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "text/event-stream")
		if calls.Add(1) == 1 {
			close(first)
			select {
			case <-r.Context().Done():
				close(stopped)
			case <-testCtx.Done():
			}
			return
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"[1] replacement\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	defer cancel()
	defer app.cancelProcessing()
	app.ctx, app.cfg = ctx, config.Default()
	app.cfg.RecordHistory = false
	app.cfg.APIKey, app.cfg.BaseURL, app.cfg.Model = "local-test", server.URL, "test"
	app.cfg.RapidOCRPath = "missing-test-ocr.exe"

	events := make(chan any, 16)
	onEvent := func(args ...any) {
		if len(args) > 0 {
			events <- args[0]
		}
	}
	for _, name := range []string{"translation-token", "translation-done", "workflow-error"} {
		off := wailsruntime.EventsOn(ctx, name, onEvent)
		defer off()
	}
	for generation := 1; generation <= 2; generation++ {
		_, id, started := app.beginCapture()
		if !started {
			return fmt.Errorf("capture %d did not start", generation)
		}
		frame := solidTestFrame(172, 110)
		app.publishCapture(capture.Result{Frame: frame, Width: 172, Height: 110}, "translate", id, "", time.Now())
		app.finishCapture(id)
		key, err := regionCacheKey(ctx, app.cfg, frame)
		if err != nil {
			return err
		}
		_, err = app.ocrCache.Run(ctx, key, func() (ocr.Result, error) {
			return ocr.Result{Text: "A synthetic sentence for the streaming test."}, nil
		})
		if err != nil {
			return err
		}
		region := TranslateRegionRequest{CaptureID: id, Width: 172, Height: 110, Refresh: true}
		if err := app.TranslateRegion(region, "to-zh", generation); err != nil {
			return err
		}
		if generation == 1 {
			select {
			case <-first:
			case e := <-events:
				return fmt.Errorf("unexpected event before replacement: %T", e)
			case <-testCtx.Done():
				return fmt.Errorf("initial translation never reached loopback server")
			}
		}
	}
	var sawToken, sawDone, sawCancel bool
	for !sawToken || !sawDone || !sawCancel {
		select {
		case <-stopped:
			sawCancel = true
			stopped = nil
		case event := <-events:
			switch v := event.(type) {
			case translationTokenPayload:
				if v.Generation != 2 {
					return fmt.Errorf("stale translation token")
				}
				sawToken = sawToken || strings.Contains(v.Token, "replacement")
			case sentinelPayload:
				if v.Generation != 2 {
					return fmt.Errorf("stale terminal event")
				}
				sawDone = true
			default:
				return fmt.Errorf("unexpected workflow event %T", event)
			}
		case <-testCtx.Done():
			return fmt.Errorf("replacement timeout (cancel=%t token=%t done=%t)", sawCancel, sawToken, sawDone)
		}
	}
	if calls.Load() != 2 {
		return fmt.Errorf("unexpected translation request count %d", calls.Load())
	}
	logf("replaced pending translation over loopback: old request canceled, new token and completion received")
	// Known labels take the local path even on the first request.
	app.processText(testCtx, app.cfg, "Save changes\nCancel", nil, translator.DirectionToChinese, 3, time.Now(), "ocr")
	sawToken, sawDone = false, false
	for !sawToken || !sawDone {
		select {
		case e := <-events:
			switch v := e.(type) {
			case translationTokenPayload:
				if v.Generation != 3 || v.Token != "保存更改\n取消" {
					return fmt.Errorf("wrong local label translation")
				}
				sawToken = true
			case sentinelPayload:
				if v.Generation != 3 {
					return fmt.Errorf("stale label completion")
				}
				sawDone = true
			default:
				return fmt.Errorf("unexpected label event %T", e)
			}
		case <-testCtx.Done():
			return fmt.Errorf("local label translation timed out")
		}
	}
	if calls.Load() != 2 {
		return fmt.Errorf("local labels generated a model request")
	}
	logf("two exact UI labels translated without a model request")
	return nil
}
