package ocr

import (
	"image"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"
)

var labelledID = regexp.MustCompile(`(?i)^\p{L}*(ID|编号|单号|序号)[0-9]{3,}$`)

// Only complete an identifier on a faint page when the normalized mask
// shows a separate glyph cut by the original right edge. A higher score or
// a larger box alone cannot justify altering a number.
func clippedIdentifier(mask *image.RGBA, old, next Block) bool {
	if mask == nil || next.Confidence < .93 || next.Confidence <= old.Confidence ||
		blockOverlapRatio(old, next) < .85 || next.Width > old.Width*1.3 {
		return false
	}
	text, revised := compactText(old.Text), compactText(next.Text)
	if !labelledID.MatchString(text) || !labelledID.MatchString(revised) {
		return false
	}
	// The first letter may also have been clipped on the left.
	if !strings.HasPrefix(revised, text) {
		_, size := utf8.DecodeRuneInString(revised)
		if next.X >= old.X {
			return false
		}
		revised = revised[size:]
	}
	if len(revised) != len(text)+1 || !strings.HasPrefix(revised, text) {
		return false
	}
	w, h := float64(mask.Rect.Dx()), float64(mask.Rect.Dy())
	right := int(math.Round((old.X + old.Width) * w))
	end := int(math.Round((next.X + next.Width) * w))
	top, bottom := int(math.Round(old.Y*h)), int(math.Round((old.Y+old.Height)*h))
	height := bottom - top
	if height < 7 || end-right < 3 || end-right > height*3/4 || end > int(w) || top < 0 || bottom > int(h) {
		return false
	}
	// Require an inter-character gap just before the cutoff, and strokes
	// across several rows and columns beyond it. Ignore rules and speckles.
	gap, columns, pixels := false, 0, 0
	for x := max(0, right-height/3); x < end; x++ {
		count := 0
		for y := top; y < bottom; y++ {
			if mask.RGBAAt(mask.Rect.Min.X+x, mask.Rect.Min.Y+y).R <= 207 {
				count++
			}
		}
		if x < right {
			gap = gap || count == 0
			continue
		}
		if count >= height-1 {
			return false
		}
		if count >= 2 {
			columns++
			pixels += count
		}
	}
	return gap && columns >= 3 && pixels >= height
}
