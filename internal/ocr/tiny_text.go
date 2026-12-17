package ocr

import (
	"image"
	"image/draw"
	"slices"
	"strings"
	"unicode"
)

func tallestLine(blocks []Block) int {
	tallest := 0
	for i, b := range blocks {
		if b.Height > blocks[tallest].Height {
			tallest = i
		}
	}
	return tallest
}

// A slanted detection on a short horizontal line can leave much more
// vertical padding than its neighbours. Require two shorter rows and
// skip tables, headings and already confident text.
func hasTallLine(blocks []Block, height int) bool {
	if len(blocks) < 3 || len(blocks) > 16 {
		return false
	}
	line := blocks[tallestLine(blocks)]
	if line.Confidence >= .95 || line.Height*float64(height) > 24 {
		return false
	}
	short := 0
	for i, b := range blocks {
		if i > 0 && b.Y < blocks[i-1].Y+blocks[i-1].Height {
			return false
		}
		if b.Height <= .8*line.Height {
			short++
		}
	}
	return short >= 2
}

// Move the text relative to the detector's sampling grid without
// interpolating the tiny glyphs or altering the original screenshot.
const detectionMargin = 2

func padForDetection(src image.Image) *image.RGBA {
	inset := image.Pt(detectionMargin, detectionMargin)
	dst := image.NewRGBA(image.Rectangle{Max: src.Bounds().Size().Add(inset).Add(inset)})
	draw.Draw(dst, dst.Bounds(), image.NewUniform(src.At(0, 0)), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds().Inset(detectionMargin), src, src.Bounds().Min, draw.Src)
	return dst
}

// Keep every original box. Accept only a single word correction in the
// tallest row if the detector now sees a tighter box at the same location.
func correctTallLine(first, second Result, padded image.Rectangle) Result {
	if len(first.Blocks) != len(second.Blocks) || len(first.Blocks) == 0 {
		return first
	}
	tallest := tallestLine(first.Blocks)
	old, candidate := first.Blocks[tallest], second.Blocks[tallest]
	w, h := float64(padded.Dx()), float64(padded.Dy())
	candidate.X = (candidate.X*w - detectionMargin) / (w - 2*detectionMargin)
	candidate.Y = (candidate.Y*h - detectionMargin) / (h - 2*detectionMargin)
	candidate.Width *= w / (w - 2*detectionMargin)
	candidate.Height *= h / (h - 2*detectionMargin)
	if candidate.Confidence < max(.9, old.Confidence+.03) || candidate.Confidence > 1 ||
		candidate.Height > .85*old.Height || candidate.Height < .55*old.Height ||
		candidate.Width < .85*old.Width || candidate.Width > 1.15*old.Width ||
		blockOverlapRatio(old, candidate) < .85 || !oneLetterChange(old.Text, candidate.Text) {
		return first
	}
	blocks := append([]Block(nil), first.Blocks...)
	blocks[tallest].Text, blocks[tallest].Confidence = candidate.Text, candidate.Confidence
	return resultFromBlocks(blocks)
}

func resultFromBlocks(blocks []Block) Result {
	lines := make([]string, 0, len(blocks))
	for _, b := range blocks {
		appendPart(&lines, b.Text)
	}
	return Result{Text: strings.Join(lines, "\n"), Blocks: blocks}
}

// Do not edit numbers, punctuation, mixed identifiers or word boundaries.
func oneLetterChange(before, after string) bool {
	a, b := strings.Fields(before), strings.Fields(after)
	if len(a) != len(b) {
		return false
	}
	changed := false
	for i, word := range a {
		if word == b[i] {
			continue
		}
		x, y := []rune(word), []rune(b[i])
		if changed || len(x) < 4 || !oneLetterEdit(x, y) ||
			strings.IndexFunc(word, func(r rune) bool { return !unicode.IsLetter(r) }) >= 0 {
			return false
		}
		changed = true
	}
	return changed
}

func oneLetterEdit(x, y []rune) bool {
	if len(y) < len(x) || len(y) > len(x)+1 {
		return false
	}
	j := 0
	for j < len(x) && x[j] == y[j] {
		j++
	}
	if j == len(y) || !unicode.IsLetter(y[j]) {
		return false
	}
	// Skip one substituted letter or just the extra letter in y.
	tail := j
	if len(x) == len(y) {
		tail++
	}
	return slices.Equal(x[tail:], y[j+1:])
}
