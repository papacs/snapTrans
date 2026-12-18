package ocr

import (
	"context"
	"image"
	"slices"
	"strings"
	"unicode"
)

// In RGB ClearType the blue sample of a pixel is next to the red sample
// of the next pixel. Reverse order, grayscale antialiasing and most icons
// do not show this strong directional correlation over several strokes.
func subpixelContrast(ctx context.Context, src *image.RGBA) (bg, contrast, tallest, scaleY int) {
	bg = int(src.Pix[0])
	if src.Pix[1] != src.Pix[0] || src.Pix[2] != src.Pix[0] {
		return 0, 0, 0, 0
	}
	var run, lines, inkRows, dark, light, forward, reverse, edges int
	var previousShort, shortPair bool
	for y := 0; y < src.Rect.Dy(); y++ {
		if ctx.Err() != nil {
			return 0, 0, 0, 0
		}
		row := src.Pix[y*src.Stride:][:4*src.Rect.Dx()]
		ink := false
		prevR, prevB := bg, bg
		for x := 0; x < len(row); x += 4 {
			r, g, b := int(row[x]), int(row[x+1]), int(row[x+2])
			if row[x+3] != 255 {
				return 0, 0, 0, 0
			}
			if r != bg || g != bg || b != bg {
				ink = true
				dark = max(dark, bg-min(r, g, b))
				light = max(light, max(r, g, b)-bg)
				if r != b {
					edges++
				}
			}
			forward += max(prevB-r, r-prevB)
			reverse += max(prevR-b, b-prevR)
			prevR, prevB = r, b
		}
		if ink {
			run++
			inkRows++
			if run == 1 {
				lines++
			}
			if run > 10 {
				return 0, 0, 0, 0
			}
			tallest = max(tallest, run)
		}
		if run > 0 && (!ink || y == src.Rect.Dy()-1) {
			short := run >= 5 && run <= 6
			shortPair = shortPair || previousShort && short
			previousShort = short
			run = 0
		}
	}
	// Faint multiline text can lose its first row at native contrast.
	// Keep normal-contrast text on the native path unless the ninth
	// pixel is an occasional descender among shorter lines.
	if tallest >= 9 {
		descender := tallest == 9 && 2*inkRows <= 15*lines
		if lines < 3 || (!descender && max(dark, light) > 64) {
			return 0, 0, 0, 0
		}
	}
	if tallest < 5 || edges < 24 || reverse <= 2*forward || min(dark, light) != 0 || max(dark, light) < 24 {
		return 0, 0, 0, 0
	}
	// Separate thin horizontal strokes in short lines and in mixed-height
	// groups admitted by the descender check above.
	scaleY = 3
	if shortPair || tallest == 9 {
		scaleY = 4
	}
	return bg, max(dark, light), tallest, scaleY
}

// Reconstructed strokes can obscure a short label beside a number. Only
// compare plain labels followed by digits, never alphanumeric codes or prices.
func numberedLabel(text string) (string, string) {
	text = compactText(text)
	i := strings.IndexFunc(text, unicode.IsDigit)
	if i <= 0 || strings.IndexFunc(text[:i], func(r rune) bool { return !unicode.Is(unicode.Han, r) }) >= 0 ||
		strings.IndexFunc(text[i:], func(r rune) bool { return !unicode.IsDigit(r) }) >= 0 {
		return "", ""
	}
	return text[:i], text[i:]
}

func hasUncertainLabel(result Result) bool {
	for _, b := range result.Blocks {
		if b.Confidence < .95 && suspectCurrency.MatchString(b.Text) {
			return true
		}
		if b.Confidence < .92 {
			if label, _ := numberedLabel(b.Text); label != "" {
				return true
			}
		}
	}
	return false
}

func verifySubpixelLabels(first, original Result) Result {
	blocks := slices.Clone(first.Blocks)
	for i, b := range blocks {
		label, number := numberedLabel(b.Text)
		currency := b.Confidence < .95 && suspectCurrency.MatchString(b.Text)
		if !currency && (label == "" || b.Confidence >= .92) {
			continue
		}
		for _, other := range original.Blocks {
			if other.Confidence < .90 || other.Confidence <= b.Confidence || blockOverlapRatio(b, other) < .8 ||
				other.Width < .75*b.Width || other.Width > 1.25*b.Width {
				continue
			}
			word, digits := numberedLabel(other.Text)
			if (currency && other.Confidence >= .96 && sameAmountWithCurrency(b.Text, other.Text)) ||
				(!currency && digits == number && oneLetterEdit([]rune(label), []rune(word))) {
				blocks[i].Text, blocks[i].Confidence = other.Text, other.Confidence
				break
			}
		}
	}
	return resultFromBlocks(blocks)
}

// Retain all three horizontal samples and interpolate only vertically.
// Both axes span the full input, so boxes remain normalized independently.
func expandSubpixels(ctx context.Context, src *image.RGBA) *image.RGBA {
	bg, contrast, tallest, sy := subpixelContrast(ctx, src)
	if contrast == 0 {
		return nil
	}
	// Keep the original contrast for mixed-height groups. Extra gain
	// fills narrow gaps in the taller characters.
	gain := 100
	if tallest <= 8 && sy == 4 {
		gain = 215
	} else if tallest <= 8 {
		gain = 200
	}
	return renderSubpixels(ctx, src, bg, contrast, sy, gain)
}

func renderSubpixels(ctx context.Context, src *image.RGBA, bg, contrast, sy, gain int) *image.RGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, 3*w, sy*h))
	for y := 0; y < sy*h; y++ {
		if ctx.Err() != nil {
			return nil
		}
		// Linear interpolation around the center of the original pixel.
		offset := 2*(y%sy) + 1 - sy
		weight := max(offset, -offset)
		neighbor := y/sy + 1
		if offset < 0 {
			neighbor = y/sy - 1
		}
		row := src.Pix[y/sy*src.Stride:]
		other := src.Pix[min(h-1, max(0, neighbor))*src.Stride:]
		out := dst.Pix[y*dst.Stride:]
		for x := 0; x < w; x++ {
			for c := 0; c < 3; c++ {
				i := 4*x + c
				v := ((2*sy-weight)*int(row[i]) + weight*int(other[i])) / (2 * sy)
				diff := max(v-bg, bg-v) * 255 / contrast
				shade := uint8(255 - min(255, diff*gain/100))
				j := 4 * (3*x + c)
				out[j], out[j+1], out[j+2], out[j+3] = shade, shade, shade, 255
			}
		}
	}
	return dst
}
