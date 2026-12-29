package desktop

import (
	"context"
	"errors"
	"strings"
	"time"

	"snaptrans/internal/codex"
	"snaptrans/internal/config"
	"snaptrans/internal/logfile"
	"snaptrans/internal/translator"
)

const (
	translationWarmFreshFor = 60 * time.Second
	translationWarmTimeout  = 3 * time.Second
)

type translationWarmState struct {
	target   string
	active   bool
	warmedAt time.Time
}

func (state *translationWarmState) begin(target string, now time.Time) bool {
	if target == "" {
		return false
	}
	if state.target == target {
		if state.active || (!state.warmedAt.IsZero() && now.Sub(state.warmedAt) < translationWarmFreshFor) {
			return false
		}
	}
	state.target = target
	state.active = true
	return true
}

func (state *translationWarmState) finish(target string, now time.Time, success bool) {
	if state.target != target {
		return
	}
	state.active = false
	if success {
		state.warmedAt = now
	} else {
		state.warmedAt = time.Time{}
	}
}

// Snapshot the configuration and its cancellation parent before scheduling a
// goroutine. Shutdown or settings changes can then cancel even unstarted work.
func (a *App) translationWarmSnapshot() (config.Config, context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.shuttingDown {
		return config.Config{}, nil
	}
	if a.translationWarmCtx == nil {
		a.translationWarmCtx, a.translationWarmStop = context.WithCancel(a.lifetimeContextLocked())
	}
	return a.cfg.WithDefaults(), a.translationWarmCtx
}

func (a *App) cancelTranslationWarmups() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancelTranslationWarmupsLocked()
}

func (a *App) cancelTranslationWarmupsLocked() {
	if a.replyWarmStop != nil {
		a.replyWarmStop()
		a.replyWarmStop = nil
	}
	if a.translationWarmStop != nil {
		a.translationWarmStop()
		a.translationWarmCtx, a.translationWarmStop = nil, nil
	}
	a.translationWarmMu.Lock()
	a.translationWarm = translationWarmState{}
	a.translationWarmMu.Unlock()
}

func (a *App) prewarmTranslationConnection() {
	a.prewarmCaptureConnection("translate")
}

func warmTranslationDirection(cfg config.Config) translator.Direction {
	if !cfg.AutoDirection {
		return translator.NormalizeDirection(cfg.TargetLanguage)
	}
	if cfg.DirectImageInput {
		return translator.DirectionAuto
	}
	// The OCR request will resolve the direction locally once it has text.
	return translator.DirectionToChinese
}

func (a *App) prewarmCaptureConnection(mode string) {
	if mode != "translate" && mode != "reply" {
		return
	}
	cfg, parent := a.translationWarmSnapshot()
	if parent == nil {
		return
	}
	if mode == "translate" && a.canPreview(cfg, warmTranslationDirection(cfg)) {
		go a.warmPreview(parent)
	}
	if cfg.Provider == "codex" {
		ctx, cancel := context.WithTimeout(parent, 20*time.Second)
		go func() {
			defer cancel()
			var err error
			if cfg.DirectImageInput || mode == "reply" {
				// Prepare the exact session once the shortcut resolves to a
				// manual capture, or the frontend supplies the reply scene.
				err = codex.Warm(ctx, cfg.CodexPath, cfg.CodexModel)
			} else {
				client := translator.NewOpenAICompatible(translationTaskOptions(cfg))
				err = client.WarmTranslation(ctx, warmTranslationDirection(cfg))
			}
			if err != nil && parent.Err() == nil && !errors.Is(err, context.Canceled) && a.log != nil {
				a.log.Errorf("Codex warm-up failed error_class=%s", logfile.ErrorClass(err))
			}
		}()
		return
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		return
	}

	target := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	a.translationWarmMu.Lock()
	started := parent.Err() == nil && a.translationWarm.begin(target, time.Now())
	a.translationWarmMu.Unlock()
	if !started {
		return
	}

	go a.runTranslationWarmup(parent, cfg, target)
}

// Only a manual translation capture reaches this point. Starting the app,
// saving settings and translating native selected text need no vision session.
func (a *App) warmVisionCapture(epoch uint64) {
	cfg, parent := a.translationWarmSnapshot()
	if parent == nil || cfg.Provider != "codex" || !cfg.DirectImageInput {
		return
	}
	capture := a.captureContext(epoch)
	if capture.Err() != nil {
		return
	}
	ctx, cancel := context.WithTimeout(capture, 20*time.Second)
	stop := context.AfterFunc(parent, cancel)
	go func() {
		defer cancel()
		defer stop()
		client := translator.NewOpenAICompatible(translationTaskOptions(cfg))
		err := client.WarmImageTranslation(ctx, warmTranslationDirection(cfg))
		if err != nil && ctx.Err() == nil && !errors.Is(err, context.Canceled) && a.log != nil {
			a.log.Errorf("Codex vision warm-up failed error_class=%s", logfile.ErrorClass(err))
		}
	}()
}

// WarmReply receives only the upcoming reply shape, never captured content.
// Capture/configuration lifetimes and a later scene request cancel old work.
func (a *App) WarmReply(scene, inputMode string) error {
	if scene != "general" && scene != "work" && scene != "social" {
		return errors.New("unknown reply scene")
	}
	if inputMode != "ocr" && inputMode != "image" {
		return errors.New("unknown reply input mode")
	}
	a.mu.Lock()
	if a.shuttingDown || a.captureMode != "reply" || a.frame == nil {
		a.mu.Unlock()
		return context.Canceled
	}
	parent := a.captureContextLocked(a.captureEpoch)
	if err := parent.Err(); err != nil {
		a.mu.Unlock()
		return err
	}
	cfg := a.cfg.WithDefaults()
	if cfg.Provider != "codex" {
		a.mu.Unlock()
		return nil
	}
	if a.translationWarmCtx == nil {
		a.translationWarmCtx, a.translationWarmStop = context.WithCancel(a.lifetimeContextLocked())
	}
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	stop := context.AfterFunc(a.translationWarmCtx, cancel)
	if a.replyWarmStop != nil {
		a.replyWarmStop()
	}
	a.replyWarmStop = cancel
	a.mu.Unlock()
	go func() {
		defer cancel()
		defer stop()
		client := translator.NewOpenAICompatible(translationOptions(cfg))
		err := client.WarmReply(ctx, scene, cfg.UILanguage, inputMode == "image")
		if err != nil && ctx.Err() == nil && !errors.Is(err, context.Canceled) && a.log != nil {
			a.log.Errorf("Codex reply warm-up failed error_class=%s", logfile.ErrorClass(err))
		}
	}()
	return nil
}

func (a *App) runTranslationWarmup(parent context.Context, cfg config.Config, target string) {
	startedAt := time.Now()
	ctx, cancel := context.WithTimeout(parent, translationWarmTimeout)
	defer cancel()
	client := translator.NewOpenAICompatible(translator.Options{APIKey: cfg.APIKey, BaseURL: cfg.BaseURL, Model: cfg.Model})
	err := client.Warm(ctx)

	a.translationWarmMu.Lock()
	if parent.Err() == nil {
		a.translationWarm.finish(target, time.Now(), err == nil)
	}
	a.translationWarmMu.Unlock()
	if err == nil && parent.Err() == nil && a.log != nil {
		a.log.Infof("translation connection warmed warm_ms=%d", time.Since(startedAt).Milliseconds())
	}
}
