package ocr

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"snaptrans/internal/capture"
)

// A second read is optional. Keep the first read on failure and share the
// original deadline.
func optionalReadContext(ctx context.Context) (context.Context, context.CancelFunc) {
	budget := 1500 * time.Millisecond
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining < time.Second {
			return nil, nil
		}
		budget = min(budget, remaining-250*time.Millisecond)
	}
	return context.WithTimeout(ctx, budget)
}

func refineRecognition(ctx context.Context, input ImageInput, first Result, read func(context.Context, ImageInput) (Result, error)) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	optional, cancel := optionalReadContext(ctx)
	if optional == nil {
		return first, nil
	}
	defer cancel()
	next := refinementImage(optional, input, first)
	if next == nil {
		return first, ctx.Err()
	}
	if next.verified != nil {
		return *next.verified, ctx.Err()
	}
	data, err := capture.EncodeOCRPNG(optional, next.frame)
	if err != nil {
		return first, ctx.Err()
	}
	second, err := read(optional, ImageFromBytes(data))
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	if err != nil || optional.Err() != nil {
		return first, nil
	}
	if next.padded {
		return correctTallLine(first, second, next.frame.Bounds()), nil
	}
	if next.checkFraction {
		return verifyFractions(first, second), nil
	}
	if next.photo {
		return recoverPhotoLines(first, second), nil
	}
	if len(first.Blocks) == 1 && singleDigit(first.Blocks[0].Text) {
		if len(second.Blocks) == 0 && second.Text == "" && diagonalArtifact(next.frame, first.Blocks[0]) {
			return Result{}, nil
		}
		// Isolated digits have no context. The angle classifier can flip
		// 6 and 9 at a different scale, even with a higher confidence.
		if len(second.Blocks) == 1 && singleDigit(second.Blocks[0].Text) && first.Text != second.Text {
			return first, nil
		}
	}
	if preferRefinement(first, second) {
		return keepDisputedFields(first, second), nil
	}
	return recoverMissingRows(first, second, next.frame), nil
}

var structuredNumber = regexp.MustCompile(`[0-9]{4,}|[0-9]+[.,:][0-9]{2}|[0-9]{1,2}[-/][0-9]{1,2}[-/][0-9]{2,4}`)
var numericPart = regexp.MustCompile(`[-+]?[0-9]+([.,:/-][0-9]+)*`)

// On weak pages one poor line can trigger replacement of every other line.
// Retain a complete field when the same label in the same box gets different
// digits. Leave clipped fragments and genuinely wider readings to the retry.
func keepDisputedFields(first, second Result) Result {
	if meanScore(first) >= .8 {
		return second
	}
	var blocks []Block
	for _, old := range first.Blocks {
		if old.Confidence < .75 || old.Confidence >= .85 {
			continue // preferRefinement already requires exact matches at .85
		}
		text := compactText(old.Text)
		if !structuredNumber.MatchString(text) {
			continue
		}
		label := numericPart.ReplaceAllString(text, "#")
		for i, b := range second.Blocks {
			if blockOverlapRatio(old, b) < .8 || b.Width > 1.25*old.Width || b.Width < .75*old.Width {
				continue
			}
			revised := compactText(b.Text)
			if !strings.EqualFold(text, revised) && strings.EqualFold(label, numericPart.ReplaceAllString(revised, "#")) {
				if blocks == nil {
					blocks = slices.Clone(second.Blocks)
				}
				blocks[i] = old
				break
			}
		}
	}
	if blocks == nil {
		return second
	}
	return resultFromBlocks(blocks)
}

// A clipped identifier can veto a whole-page replacement. Keep the original
// reading in that case, but recover independent, high-confidence lines when
// the two passes agree on where the existing text is.
func recoverMissingRows(first, second Result, mask *image.RGBA) Result {
	if len(first.Blocks) == 0 || len(second.Blocks) <= len(first.Blocks) ||
		meanScore(first) < .8 || meanScore(second) < .9 {
		return first
	}
	blocks := slices.Clone(first.Blocks)
	for i, old := range first.Blocks {
		found := false
		for _, b := range second.Blocks {
			if blockOverlapRatio(old, b) >= .8 && strings.Contains(compactText(b.Text), compactText(old.Text)) {
				if clippedIdentifier(mask, old, b) {
					blocks[i] = b
				}
				found = true
				break
			}
		}
		if !found {
			return first
		}
	}
	for _, b := range second.Blocks {
		if b.Confidence < .85 {
			continue
		}
		overlaps := false
		for _, old := range blocks[:len(first.Blocks)] {
			if old.Y < b.Y+b.Height && b.Y < old.Y+old.Height {
				overlaps = true
				break
			}
		}
		if !overlaps {
			blocks = append(blocks, b)
		}
	}
	if len(blocks) == len(first.Blocks) {
		return first
	}
	sortBlocks(blocks)
	return resultFromBlocks(blocks)
}

func singleDigit(text string) bool {
	return len(text) == 1 && text[0] >= '0' && text[0] <= '9'
}

func compactText(text string) string { return strings.Join(strings.Fields(text), "") }

func meanScore(result Result) float64 {
	var total float64
	for _, b := range result.Blocks {
		if b.Confidence <= 0 || b.Confidence > 1 {
			return 0
		}
		total += b.Confidence
	}
	return total / float64(max(1, len(result.Blocks)))
}

func preferRefinement(first, second Result) bool {
	base, score := meanScore(first), meanScore(second)
	if score < 0.82 || len(second.Blocks) < len(first.Blocks) {
		return false
	}
	weak := base < 0.8
	if weak && score < base+0.08 {
		return false
	}
	// A textured backdrop can hide the ends of otherwise confident lines.
	// Require an actual extension with the original text still at that location.
	extended := len(second.Blocks) > len(first.Blocks)
	matched := make([]bool, len(second.Blocks))
	for _, old := range first.Blocks {
		hasDigits := strings.ContainsFunc(old.Text, unicode.IsDigit)
		if weak && (old.Confidence < 0.85 || !hasDigits) {
			continue
		}
		original := compactText(old.Text)
		// Extending a clipped sentence is useful, but treating "12.50" as a
		// partial match inside "112.50" would silently change the amount.
		found := false
		for i, b := range second.Blocks {
			if matched[i] || blockOverlapRatio(old, b) < 0.6 {
				continue
			}
			revised := compactText(b.Text)
			extension := !weak && strings.Contains(revised, original)
			if extension && hasDigits && revised != original {
				// Only restore a missing tail of a sentence. A changed number
				// in the same space is not evidence of missing text.
				tail, suffix := strings.CutPrefix(revised, original)
				extension = suffix && strings.ContainsFunc(original, unicode.IsLetter) &&
					(!strings.ContainsFunc(tail, unicode.IsDigit) || b.Width > 1.25*old.Width)
				// A clipped initial letter can also be recovered without
				// changing a single digit in the rest of the line.
				if head, ok := strings.CutSuffix(revised, original); ok && b.X < old.X &&
					b.Width > old.Width && b.Confidence > old.Confidence && b.Confidence >= .93 {
					extension = len([]rune(head)) == 1 && oneLetterChange(old.Text, b.Text)
				}
			}
			if revised == original || extension {
				extended = extended || len(revised) > len(original)
				matched[i] = true
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return weak || extended
}

type refinement struct {
	verified      *Result
	frame         *image.RGBA
	padded        bool
	checkFraction bool
	photo         bool
}

func refinementImage(ctx context.Context, input ImageInput, first Result) *refinement {
	// Bound both the optional decode and the 2x pass. Large screenshots
	// already approach the detector's input size. Do not shrink them.
	if len(input.encoded) > 1<<20 || len(input.dataURL) > 2<<20 || len(first.Blocks) > 128 {
		return nil
	}
	score := meanScore(first)
	if score == 0 && (len(first.Blocks) > 0 || first.Text != "") {
		return nil
	}
	var img image.Image
	if input.crop != nil && capture.OCRScaleForRect(input.crop.Rect) == 1 {
		img = input.crop
	} else {
		raw, err := input.bytes()
		if err != nil {
			return nil
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil || cfg.Width > 640 || cfg.Height > 640 || cfg.Width*cfg.Height > 192*1024 {
			return nil
		}
		img, err = png.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil
		}
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w > 640 || h > 640 || w*h > 192*1024 || ctx.Err() != nil {
		return nil
	}
	if src, ok := img.(*image.RGBA); ok {
		if verified := verifyGlyphField(ctx, src, first); verified != nil {
			return &refinement{verified: verified}
		}
	}
	if score >= 0.8 {
		small := 0
		for _, b := range first.Blocks {
			if b.Height*float64(h) <= 20 {
				small++
			}
		}
		if small == 0 {
			return nil
		}
	}
	checkFraction := slices.ContainsFunc(first.Blocks, suspectFraction)
	if (score >= 0.8 && !checkFraction) || len(first.Blocks) == 0 {
		if dst := recoverFaintText(ctx, img, first.Blocks); dst != nil {
			return &refinement{frame: dst}
		}
		if src, ok := img.(*image.RGBA); ok {
			if dst := photoText(ctx, src, first.Blocks); dst != nil {
				return &refinement{frame: dst, photo: true}
			}
		}
		if ctx.Err() != nil || !hasTallLine(first.Blocks, h) {
			return nil
		}
		return &refinement{frame: padForDetection(img), padded: true}
	}
	// Keep table rules and the full aspect ratio. RapidOCR normalizes the
	// new boxes against the enlarged image, so no coordinate remap is needed.
	dst, err := capture.EnlargeForOCR(ctx, img)
	if err != nil {
		return nil
	}
	return &refinement{frame: dst, checkFraction: checkFraction && score >= .8}
}

// Estimate the background separately in each column. For smooth gradients
// a local estimate can recover strokes even when no colour dominates.
func recoverFaintText(ctx context.Context, src image.Image, known []Block) *image.RGBA {
	r := src.Bounds()
	w, h := r.Dx(), r.Dy()
	if w < 16 || h < 8 {
		return nil
	}
	gray := image.NewGray(image.Rect(0, 0, w, h))
	bg := make([]int, w)
	stable, dark, light := 0, 0, 0
	for x := 0; x < w; x++ {
		if ctx.Err() != nil {
			return nil
		}
		var counts [256]int
		for y := 0; y < h; y++ {
			v := color.GrayModel.Convert(src.At(r.Min.X+x, r.Min.Y+y)).(color.Gray).Y
			gray.SetGray(x, y, color.Gray{Y: v})
			counts[v]++
			if counts[v] > counts[bg[x]] {
				bg[x] = int(v)
			}
		}
		if counts[bg[x]]*2 >= h {
			stable++
		}
		for y := 0; y < h; y++ {
			d := bg[x] - int(gray.GrayAt(x, y).Y)
			if d > 96 || d < -96 {
				return nil
			}
			if d >= 6 {
				dark++
			}
			if d <= -6 {
				light++
			}
		}
	}
	if max(dark, light) < 16 {
		return nil
	}
	gain := 4
	if stable*10 < 9*w {
		if gradientStrokes(ctx, gray) {
			gain = 8
		} else if !texturedStrokes(ctx, gray) {
			return nil
		}
		// The local filter returns dark ink on white.
		for x := range bg {
			bg[x] = 255
		}
		light = 0
	}
	sign := 1
	if light > dark {
		sign = -1
	}
	// Avoid another OCR request unless there are several rows of strokes
	// outside the first pass's text boxes. Ignore antialiasing at box edges.
	covered := coveredText(w, h, known)
	dst := image.NewRGBA(gray.Rect)
	missingRows := 0
	for y := 0; y < h; y++ {
		if ctx.Err() != nil {
			return nil
		}
		ink := 0
		for x := 0; x < w; x++ {
			delta := sign * (bg[x] - int(gray.GrayAt(x, y).Y))
			if delta >= 6 && covered.AlphaAt(x, y).A == 0 {
				ink++
			}
			v := uint8(255 - min(255, max(0, delta)*gain))
			dst.SetRGBA(x, y, color.RGBA{R: v, G: v, B: v, A: 255})
		}
		if ink >= 4 {
			missingRows++
		}
	}
	if missingRows < 3 {
		return nil
	}
	return dst
}

func coveredText(w, h int, known []Block) *image.Alpha {
	covered := image.NewAlpha(image.Rect(0, 0, w, h))
	for _, b := range known {
		rect := image.Rect(int(b.X*float64(w)), int(b.Y*float64(h)),
			int((b.X+b.Width)*float64(w)), int((b.Y+b.Height)*float64(h)))
		draw.Draw(covered, rect.Inset(-2), image.Opaque, image.Point{}, draw.Src)
	}
	return covered
}

// A stroke is darker (or lighter) than the background on both sides.
// Use the weaker of the two differences to ignore gradual changes in
// brightness. Compute both polarities before committing to one.
func gradientStrokes(ctx context.Context, gray *image.Gray) bool {
	w, h := gray.Rect.Dx(), gray.Rect.Dy()
	deltas := make([]int16, len(gray.Pix))
	var dark, light, ink int
	for y := 1; y < h-1; y++ {
		if ctx.Err() != nil {
			return false
		}
		for x := 0; x < w; x++ {
			i := y*gray.Stride + x
			v := int(gray.Pix[i])
			above, below, lowA, lowB := v, v, v, v
			for k := 1; k <= min(8, y, h-1-y); k++ {
				a, b := int(gray.Pix[i-k*gray.Stride]), int(gray.Pix[i+k*gray.Stride])
				above, below = max(above, a), max(below, b)
				lowA, lowB = min(lowA, a), min(lowB, b)
			}
			d, l := min(above, below)-v, v-max(lowA, lowB)
			if max(d, l) < 4 {
				continue
			}
			ink++
			if d > l {
				deltas[i] = int16(d)
				dark += d * d
			} else {
				deltas[i] = -int16(l)
				light += l * l
			}
		}
	}
	if ink < 16 || ink > w*h/8 || max(dark, light) < 6*min(dark, light)/5 {
		return false
	}
	sign := 1
	if light > dark {
		sign = -1
	}
	for i, d := range deltas {
		gray.Pix[i] = uint8(255 - min(255, max(0, int(d)*sign-1)))
	}
	return true
}
