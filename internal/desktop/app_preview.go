package desktop

import (
	"context"
	"image"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"snaptrans/internal/config"
	"snaptrans/internal/ocr"
	"snaptrans/internal/translator"
)

type previewTranslator interface {
	Translate(context.Context, string, []string) []string
}

func (a *App) canPreview(cfg config.Config, direction translator.Direction) bool {
	return a.preview != nil && cfg.Provider == "codex" && cfg.FastTranslation &&
		strings.TrimSpace(cfg.SystemPrompt) == "" && strings.TrimSpace(cfg.Glossary) == "" &&
		(direction == translator.DirectionAuto || direction == translator.DirectionToChinese || direction == translator.DirectionToEnglish)
}

func (a *App) warmPreview(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, 7*time.Second)
	defer cancel()
	started := time.Now()
	ready := a.preview.Translate(ctx, "", nil) != nil
	if a.log != nil && parent.Err() == nil {
		a.log.Infof("local preview warm-up completed startup_ms=%d ready=%t", time.Since(started).Milliseconds(), ready)
	}
}

// Keep the vision request independent. OCR receives only the physical selection,
// and no OCR metadata from this path changes the final result or its history.
func (a *App) startVisionLayout(parent context.Context, cfg config.Config, frame image.Image, region TranslateRegionRequest, direction translator.Direction, generation int, started time.Time, plan visionPlan) {
	rect := plan.content
	if rect.Empty() || rect.Dx()*rect.Dy() > 1500000 {
		return
	}
	// A memoized final result can arrive before the OCR goroutine starts.
	// Reuse geometry only for the exact same pixels and OCR settings.
	if rgba, ok := frame.(*image.RGBA); ok {
		crop := rgba.SubImage(rect).(*image.RGBA)
		cached, found := a.ocrCache.cachedLayout(parent, cfg, crop, region.CaptureID)
		if found {
			cached = plan.project(cached, rect)
		} else if cfg.PersistentOCR && !region.Refresh {
			plan.split(crop)
			if plan.cut != 0 {
				top, bottom := plan.bands(region)
				lookup := func(part TranslateRegionRequest) (ocr.Result, bool) {
					return a.ocrCache.cachedLayout(parent, cfg, rgba.SubImage(part.bounds(frame)).(*image.RGBA), region.CaptureID)
				}
				if upper, ok := lookup(top); ok {
					if lower, ok := lookup(bottom); ok {
						cached, found = joinVisionBands(plan.project(upper, top.bounds(frame)), plan.project(lower, bottom.bounds(frame))), true
					}
				}
			}
		}
		if found {
			a.emitVisionLayout(parent, cached, generation)
			if !region.Refresh {
				go a.previewVision(parent, cached, plan.selection.Size(), direction, generation, started, 0)
			}
			return
		}
	}
	go a.previewRegion(parent, cfg, frame, region, direction, generation, started, plan)
}

func (a *App) emitVisionLayout(ctx context.Context, result ocr.Result, generation int) {
	if ctx.Err() == nil && len(result.Blocks) > 0 && len(result.Blocks) <= 96 {
		runtime.EventsEmit(a.ctx, "text-regions", textRegionsPayload{Generation: generation, Source: "image", Blocks: result.Blocks})
	}
}

// Keep the normal enlargement for tiny text and single-line controls. A
// wider strip can contain several complete lines, even below 96 px high.
func nativeVisionStrip(rect image.Rectangle) bool {
	return rect.Dx() >= 500 && rect.Dy() >= 40 && rect.Dy() < 96
}

func (a *App) runVisionOCR(ctx context.Context, cfg config.Config, frame image.Image, region TranslateRegionRequest, generation int) (ocr.Result, error) {
	rect := region.bounds(frame)
	rgba, ok := frame.(*image.RGBA)
	if !ok || !nativeVisionStrip(rect) {
		return a.runRegionOCR(ctx, cfg, frame, region, generation)
	}
	crop := rgba.SubImage(rect).(*image.RGBA)
	crop.Rect = rect.Sub(rect.Min)
	key, err := regionCacheKey(ctx, cfg, crop)
	if err != nil {
		return ocr.Result{}, err
	}
	key.nativePreview = true
	key.region = ocrRegion{region.CaptureID, rect}
	if a.log != nil {
		a.log.Infof("generation=%d backend_crop region=%dx%d scale=1.0 native_preview=true", generation, rect.Dx(), rect.Dy())
	}
	result, err := a.recognize(ctx, cfg, key, func(ctx context.Context) (ocr.ImageInput, error) {
		return ocr.ImageFromSelection(ctx, crop, crop), nil
	})
	if err == nil && len(result.Blocks) == 0 {
		return a.runRegionOCR(ctx, cfg, frame, region, generation)
	}
	return result, err
}

func (a *App) previewRegion(parent context.Context, cfg config.Config, frame image.Image, region TranslateRegionRequest, direction translator.Direction, generation int, started time.Time, plan visionPlan) {
	// Don't discard lower-page coordinates if a cold start used most of
	// the first-paint budget. Cancel immediately with the parent workflow.
	ctx, cancel := context.WithDeadline(parent, started.Add(8*time.Second))
	defer cancel()
	// Let an immediate vision memo hit finish without interrupting a warm OCR worker.
	select {
	case <-ctx.Done():
		return
	case <-time.After(15 * time.Millisecond):
	}
	if plan.cut > 0 && a.previewBands(ctx, cfg, frame, region, direction, generation, started, plan) {
		return
	}
	ocrStart := time.Now()
	result, err := a.runVisionOCR(ctx, cfg, frame, region, generation)
	if err != nil || ctx.Err() != nil {
		return
	}
	// Layout remains useful for long documents and manual refreshes even
	// when no local translation is requested or available.
	result = plan.project(result, plan.content)
	a.emitVisionLayout(ctx, result, generation)
	if !region.Refresh {
		a.previewVision(ctx, result, plan.selection.Size(), direction, generation, started, time.Since(ocrStart))
	}
}

func (a *App) previewText(parent context.Context, text string, direction translator.Direction, generation int, started time.Time, ocrTime time.Duration) {
	ctx, cancel := context.WithDeadline(parent, started.Add(2900*time.Millisecond))
	defer cancel()
	mtStart := time.Now()
	draft, reason := localDraft(ctx, a.preview, text, direction)
	if draft == "" || ctx.Err() != nil {
		if a.log != nil && parent.Err() == nil {
			a.log.Infof("generation=%d local_preview_skip=%s preview_ocr_ms=%d preview_mt_ms=%d", generation, reason, ocrTime.Milliseconds(), time.Since(mtStart).Milliseconds())
		}
		return
	}
	if a.log != nil {
		a.log.Infof("generation=%d local_preview_ms=%d preview_ocr_ms=%d preview_mt_ms=%d", generation, time.Since(started).Milliseconds(), ocrTime.Milliseconds(), time.Since(mtStart).Milliseconds())
	}
	runtime.EventsEmit(a.ctx, "translation-preview", translationTokenPayload{Generation: generation, Token: draft})
}

var previewNumbers = regexp.MustCompile(`[0-9]+`)

// A draft is all-or-nothing. Do not show truncated selections, other scripts,
// or a draft that changes dates, prices or quantities.
func localDraft(ctx context.Context, worker previewTranslator, text string, direction translator.Direction) (string, string) {
	text = strings.TrimSpace(text)
	if ctx.Err() != nil || text == "" || utf8.RuneCountInString(text) > 600 {
		return "", "empty_or_too_long"
	}
	source := translator.DetectDirection(text)
	if direction != translator.DirectionAuto && direction != source {
		return "", "direction"
	}
	var hasLetter bool
	for _, r := range text {
		if unicode.IsLetter(r) {
			if !unicode.In(r, unicode.Latin, unicode.Han) {
				return "", "unsupported_script"
			}
			hasLetter = true
		}
	}
	if !hasLetter {
		return "", "no_letters"
	}
	if label, ok := translator.TryFastTranslation(text, source); ok {
		return label, ""
	}
	lines := strings.Split(text, "\n")
	if len(lines) > 10 {
		return "", "line_count"
	}
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
		if lines[i] == "" || utf8.RuneCountInString(lines[i]) > 240 {
			return "", "line_length"
		}
	}
	output := worker.Translate(ctx, string(source), lines)
	if len(output) != len(lines) || ctx.Err() != nil {
		return "", "worker"
	}
	for i, line := range output {
		if strings.TrimSpace(line) == "" || !slices.Equal(previewNumbers.FindAllString(lines[i], -1), previewNumbers.FindAllString(line, -1)) {
			return "", "numeric_or_empty"
		}
	}
	draft := strings.Join(output, "\n")
	targetScript := unicode.Han
	if source == translator.DirectionToEnglish {
		targetScript = unicode.Latin
	}
	if draft == text || strings.IndexFunc(draft, func(r rune) bool { return unicode.Is(targetScript, r) }) < 0 {
		return "", "unchanged_or_script"
	}
	return draft, ""
}
