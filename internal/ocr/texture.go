package ocr

import (
	"context"
	"image"
)

// Look for thin strokes in both axes. Opposing samples cancel a linear
// brightness gradient. Using radii one and two suppresses broad ripples
// while keeping punctuation, horizontal bars and narrow vertical strokes.
func texturedStrokes(ctx context.Context, gray *image.Gray) bool {
	w, h := gray.Rect.Dx(), gray.Rect.Dy()
	deltas := make([]int16, len(gray.Pix))
	var dark, light int64
	ink := 0
	for y := 2; y < h-2; y++ {
		if ctx.Err() != nil {
			return false
		}
		for x := 2; x < w-2; x++ {
			i := y*gray.Stride + x
			d := -8 * int(gray.Pix[i])
			for _, step := range [...]int{1, 2, gray.Stride, 2 * gray.Stride} {
				d += int(gray.Pix[i-step]) + int(gray.Pix[i+step])
			}
			d /= 2
			deltas[i] = int16(d)
			if d > 12 {
				dark += int64(d * d)
				ink++
			} else if d < -12 {
				light += int64(d * d)
				ink++
			}
		}
	}
	// Dense textures and symmetric responses are poor evidence of text.
	if ink < 16 || ink > w*h/5 || 2*max(dark, light) < 3*min(dark, light) {
		return false
	}
	sign := 1
	if light > dark {
		sign = -1
	}
	for i, d := range deltas {
		gray.Pix[i] = uint8(255 - min(255, max(0, sign*int(d)-6)))
	}
	return true
}
