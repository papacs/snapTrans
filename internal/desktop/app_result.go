package desktop

import (
	"errors"

	"snaptrans/internal/config"
)

// Scroll coordinates are absolute desktop pixels. Only a live screenshot
// editor may start a scroll, including retries after a failed attempt.
func (a *App) scrollRegionCurrentLocked(r ScrollCaptureRequest) bool {
	d := a.captureDisplay
	return r.CaptureID != 0 && r.CaptureID == a.editorCaptureID &&
		r.X >= d.x && r.Y >= d.y && r.X+r.Width <= d.x+d.width && r.Y+r.Height <= d.y+d.height
}

func (r TranslateRegionRequest) validateInput() error {
	if r.InputMode != "" && r.InputMode != "image" && r.InputMode != "ocr" {
		return errors.New("invalid translation input mode")
	}
	// A language override must never fall through to a configured image upload.
	if r.OCRLanguage != "" && (r.InputMode != "ocr" || (r.OCRLanguage != "default" && r.OCRLanguage != "th" && r.OCRLanguage != "auto")) {
		return errors.New("invalid OCR language override")
	}
	return nil
}

func (r TranslateRegionRequest) inputConfig(cfg config.Config) config.Config {
	if r.InputMode != "" {
		cfg.DirectImageInput = r.InputMode == "image"
	}
	if r.OCRLanguage != "" {
		cfg.OCRLanguage = r.OCRLanguage
	}
	return cfg
}

// ReportTranslationTiming accepts only local UI timing counters. Durations are
// measured on the same monotonic clock in the renderer, including backend work.
func (a *App) ReportTranslationTiming(generation int, mode, origin, milestone string, elapsedMS int) {
	if a.log == nil || generation < 0 || elapsedMS < 0 || elapsedMS > 3600000 {
		return
	}
	if mode != "ocr" && mode != "image" && mode != "selection" {
		return
	}
	if origin != "release" && origin != "selection" && origin != "retry" {
		return
	}
	switch milestone {
	case "first_visible", "done", "partial", "error", "cancel",
		"layout_original", "layout_partial", "layout_card", "layout_compact", "anchors_stable", "anchors_changed":
		a.log.Infof("generation=%d input_mode=%s ui_origin=%s ui_event=%s elapsed_ms=%d", generation, mode, origin, milestone, elapsedMS)
	}
}
