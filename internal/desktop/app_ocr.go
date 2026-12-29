package desktop

import (
	"context"
	"errors"
	"strings"
	"time"

	"snaptrans/internal/config"
	"snaptrans/internal/ocr"
)

type ocrWorkerSettings struct {
	path     string
	timeout  int
	language string
}

func workerSettings(cfg config.Config) ocrWorkerSettings {
	return ocrWorkerSettings{cfg.RapidOCRPath, cfg.RapidOCRTimeoutSeconds, cfg.OCRLanguage}
}

// Only a user-initiated settings save may fetch models. Never hold the
// configuration lock or change OS settings during a download.
func (a *App) prepareOCR(cfg config.Config) error {
	if cfg.OCRLanguage != "th" && cfg.OCRLanguage != "auto" {
		return nil
	}
	ctx, cancel := context.WithTimeout(a.lifetimeContext(), 60*time.Second)
	defer cancel()
	return ocr.PrepareThaiOCR(ctx, cfg.WithDefaults().RapidOCRPath, cfg.OCRLanguage)
}

func (a *App) closeOCRWorker() {
	a.mu.Lock()
	worker := a.ocrWorker
	a.ocrWorker = nil
	a.mu.Unlock()
	if worker != nil {
		worker.Close()
	}
}

func (a *App) syncOCRWorker(cfg config.Config) {
	a.ocrCache.setHistoryRecording(cfg.RecordHistory)
	a.mu.Lock()
	previous := a.ocrWorker
	settings := workerSettings(cfg)
	if cfg.PersistentOCR && previous != nil && a.ocrWorkerConfig == settings {
		a.mu.Unlock()
		previous.SetIdleTimeout(time.Duration(cfg.OCRIdleMinutes) * time.Minute)
		return
	}
	var next *ocr.Worker
	if cfg.PersistentOCR {
		next = ocr.NewWorkerForLanguage(cfg.RapidOCRPath, time.Duration(cfg.RapidOCRTimeoutSeconds)*time.Second, cfg.OCRLanguage)
		next.SetIdleTimeout(time.Duration(cfg.OCRIdleMinutes) * time.Minute)
	}
	a.ocrWorker, a.ocrWorkerConfig = next, settings
	a.mu.Unlock()
	a.ocrCache.Clear()
	if previous != nil {
		previous.Close()
	}
	if next != nil && (!cfg.DirectImageInput || a.canPreview(cfg, warmTranslationDirection(cfg))) {
		go a.warmOCRWorker(next)
	}
}

// Start while the user is drawing. Direct vision only needs OCR for a draft.
func (a *App) warmCaptureOCR(mode string, epoch uint64) {
	if mode != "translate" && mode != "reply" {
		return
	}
	a.mu.Lock()
	worker := a.ocrWorker
	preview := mode == "translate" && a.canPreview(a.cfg, warmTranslationDirection(a.cfg))
	needed := !a.shuttingDown && a.captureEpoch == epoch && a.cfg.PersistentOCR && (!a.cfg.DirectImageInput || preview)
	a.mu.Unlock()
	if worker != nil && needed {
		go a.warmOCRWorker(worker)
	}
}

func (a *App) warmOCRWorker(worker *ocr.Worker) {
	ctx, cancel := context.WithTimeout(a.lifetimeContext(), 30*time.Second)
	defer cancel()
	startedAt := time.Now()
	err := worker.Start(ctx)
	// A background failure must not replace the active translation UI. Log
	// stages only: engine errors may contain OCR output or local file paths.
	a.mu.Lock()
	current := a.ocrWorker == worker
	a.mu.Unlock()
	if current && a.log != nil {
		a.log.Infof("OCR warm-up completed startup_ms=%d ready=%t error_class=%s", time.Since(startedAt).Milliseconds(), err == nil, ocrErrorClass(err))
	}
}

func ocrErrorClass(err error) string {
	if err == nil {
		return "none"
	}
	if errors.Is(err, context.Canceled) {
		return "canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "deadline"
	}
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "timed out") || strings.Contains(message, "timeout") {
		return "deadline"
	}
	if strings.Contains(message, "pipe") || strings.Contains(message, "eof") || strings.Contains(message, "process exited") || strings.Contains(message, "write command") {
		return "transport"
	}
	if strings.Contains(message, "init") || strings.Contains(message, "start") || strings.Contains(message, "not found") || strings.Contains(message, "executable") || strings.Contains(message, "closed") {
		return "init"
	}
	return "error"
}

func (a *App) runOCR(ctx context.Context, cfg config.Config, data string) (ocr.Result, error) {
	if err := ctx.Err(); err != nil {
		return ocr.Result{}, err
	}
	return a.recognize(ctx, cfg, dataURLCacheKey(cfg, data), func(context.Context) (ocr.ImageInput, error) {
		return ocr.ImageFromDataURL(data), nil
	})
}

func (a *App) recognize(ctx context.Context, cfg config.Config, key ocrCacheKey, prepare func(context.Context) (ocr.ImageInput, error)) (ocr.Result, error) {
	// One timeout covers image encoding, startup, recognition, and any fallback.
	ctx, cancel := context.WithTimeout(ctx, time.Duration(cfg.RapidOCRTimeoutSeconds)*time.Second)
	defer cancel()
	startedAt := time.Now()
	mode, fallbackReason := "cache", "none"
	var persistentElapsed, oneShotElapsed time.Duration
	result, err := a.ocrCache.Run(ctx, key, func() (ocr.Result, error) {
		input, err := prepare(ctx)
		if err != nil {
			return ocr.Result{}, err
		}
		a.mu.Lock()
		worker := a.ocrWorker
		if !cfg.PersistentOCR || a.ocrWorkerConfig != workerSettings(cfg) {
			worker = nil
		}
		a.mu.Unlock()
		if worker != nil {
			mode = "persistent"
			persistentStarted := time.Now()
			result, retried, err := worker.RunWithRecovery(ctx, input)
			persistentElapsed = time.Since(persistentStarted)
			if retried {
				mode, fallbackReason = "persistent-retry", "transport"
				return result, err
			}
			if err == nil {
				return result, nil
			}
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return ocr.Result{}, err
			}
			fallbackReason = ocrErrorClass(err)
		}
		mode = "oneshot"
		oneShotStarted := time.Now()
		fallback := ocr.NewRapidOCR(cfg.RapidOCRPath, time.Duration(cfg.RapidOCRTimeoutSeconds)*time.Second)
		fallback.Language = cfg.OCRLanguage
		result, err := fallback.ExtractImage(ctx, input)
		oneShotElapsed = time.Since(oneShotStarted)
		return result, err
	})
	if mode == "cache" && err != nil {
		mode = "none"
	}
	if a.log != nil {
		a.log.Infof("OCR request mode=%s cache_hit=%t persistent_configured=%t fallback=%t persistent_ms=%d oneshot_ms=%d total_ms=%d error_class=%s fallback_reason=%s",
			mode, mode == "cache", cfg.PersistentOCR, fallbackReason != "none", persistentElapsed.Milliseconds(), oneShotElapsed.Milliseconds(), time.Since(startedAt).Milliseconds(), ocrErrorClass(err), fallbackReason)
	}
	return result, err
}
