package desktop

import (
	"bytes"
	"context"
	"image"
	"strings"
	"time"

	"snaptrans/internal/config"
	"snaptrans/internal/ocr"
	"snaptrans/internal/translator"
)

// A wide page can take seconds to recognize as one image. Prefer a real
// paragraph gap, then a smaller line gap.
func visionBreak(crop *image.RGBA) int {
	w, h := crop.Rect.Dx(), crop.Rect.Dy()
	if !canSplitVision(crop.Rect) {
		return 0
	}
	start, end := 96, min(149, h-96)
	if h < 210 {
		start, end = 42, min(84, h-40)
	} else if w >= 500 && w < 900 && (h < 450 || w >= 700) {
		start, end = 48, 116
	} else if w < 850 && h >= 500 {
		end = min(220, h*2/5)
	}
	best, cut, run := 0, 0, 1
	for y := start + 1; y < end; y++ {
		offset := y * crop.Stride
		prior := offset - crop.Stride
		if !bytes.Equal(crop.Pix[prior:prior+w*4], crop.Pix[offset:offset+w*4]) {
			run = 1
			continue
		}
		run++
		if run >= 5 && run > best {
			best, cut = run, y+1-run/2
		}
	}
	return cut
}

func canSplitVision(rect image.Rectangle) bool {
	if rect.Dy() < 210 {
		return rect.Dx() >= 500 && rect.Dy() >= 110
	}
	return rect.Dx() >= 340 && rect.Dx()*rect.Dy() >= 105000
}

// content is the same losslessly trimmed crop as the vision request. Cache
// that rectangle, then project onto this capture's actual selection, including
// any changed margins and negative monitor origins.
type visionPlan struct {
	selection, content image.Rectangle
	cut, overlap       int
}

func (p *visionPlan) split(crop *image.RGBA) {
	p.cut = visionBreak(crop)
	if p.cut == 0 && canSplitVision(crop.Rect) {
		// Pictures and staggered columns can have no blank scanlines.
		// Read both sides of the seam and assign each word by its center.
		p.cut, p.overlap = 96, 24
		if crop.Rect.Dy() < 210 {
			p.cut, p.overlap = 52, 20
		} else if crop.Rect.Dx() >= 500 && crop.Rect.Dx() < 900 {
			p.cut, p.overlap = 64, 22
		}
	}
}

func (p visionPlan) bands(region TranslateRegionRequest) (TranslateRegionRequest, TranslateRegionRequest) {
	top, bottom := region, region
	top.Height = p.cut + p.overlap
	bottom.Y += p.cut - p.overlap
	bottom.Height -= p.cut - p.overlap
	return top, bottom
}

func (p visionPlan) project(part ocr.Result, rect image.Rectangle) ocr.Result {
	if rect == p.selection {
		return part
	}
	result := ocr.Result{}
	size, origin := p.selection.Size(), rect.Min.Sub(p.selection.Min)
	var lines []string
	for _, b := range part.Blocks {
		y := b.Y * float64(rect.Dy())
		if p.overlap > 0 && rect != p.content {
			mid := float64(rect.Min.Y-p.content.Min.Y) + y + b.Height*float64(rect.Dy())/2
			if (mid < float64(p.cut)) != (rect.Min.Y == p.content.Min.Y) {
				continue
			}
		}
		b.X = (float64(origin.X) + b.X*float64(rect.Dx())) / float64(size.X)
		b.Y = (float64(origin.Y) + y) / float64(size.Y)
		b.Width *= float64(rect.Dx()) / float64(size.X)
		b.Height *= float64(rect.Dy()) / float64(size.Y)
		result.Blocks = append(result.Blocks, b)
		lines = append(lines, b.Text)
	}
	result.Text = strings.Join(lines, "\n")
	return result
}

func joinVisionBands(top, bottom ocr.Result) ocr.Result {
	return ocr.Result{Blocks: append(top.Blocks[:len(top.Blocks):len(top.Blocks)], bottom.Blocks...),
		Text: strings.TrimSpace(top.Text + "\n" + bottom.Text)}
}

func (a *App) previewBands(ctx context.Context, cfg config.Config, frame image.Image, region TranslateRegionRequest, direction translator.Direction, generation int, started time.Time, plan visionPlan) bool {
	upper, lower := plan.bands(region)
	top, err := a.runVisionOCR(ctx, cfg, frame, upper, generation)
	top = plan.project(top, upper.bounds(frame))
	if err != nil || len(top.Blocks) == 0 || len(top.Blocks) > 48 {
		return false
	}
	a.emitVisionLayout(ctx, top, generation)
	// The CPU translator reads only recognized strings while the same warm
	// OCR process handles the remainder. Neither waits for the cloud stream.
	ready := make(chan []string, 1)
	go func() {
		ready <- a.draftBand(ctx, top, plan.selection.Size(), direction, generation, started, time.Since(started), nil)
	}()
	bottom, err := a.runVisionOCR(ctx, cfg, frame, lower, generation)
	elapsed := time.Since(started)
	prefix := <-ready
	if ctx.Err() != nil {
		return true
	}
	bottom = plan.project(bottom, lower.bounds(frame))
	if err != nil || len(bottom.Blocks) == 0 {
		// Never replace the already published upper rows with a second OCR pass.
		return true
	}
	combined := joinVisionBands(top, bottom)
	if len(combined.Blocks) > 96 {
		return true
	}
	a.emitVisionLayout(ctx, combined, generation)
	a.draftBand(ctx, bottom, plan.selection.Size(), direction, generation, started, elapsed, prefix)
	return true
}
