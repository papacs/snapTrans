package ocr

import (
	"context"
	"image"
	"slices"
	"strings"
	"unicode"

	"snaptrans/internal/capture"
)

// White and black labels on photos tend to be neutral even when their
// surroundings are strongly coloured. Measure distance from each endpoint
// using the channel furthest from it, so a single bright channel isn't ink.
func photoText(ctx context.Context, src *image.RGBA, known []Block) *image.RGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	if w < 32 || h < 12 || ctx.Err() != nil {
		return nil
	}
	var tones [256]int
	for y := 0; y < h; y++ {
		if ctx.Err() != nil {
			return nil
		}
		row := src.Pix[y*src.Stride:][:4*w]
		for i := 0; i < len(row); i += 4 {
			if row[i+3] != 255 {
				return nil
			}
			tones[row[i+1]]++
		}
	}
	// Flat panels, icons and antialiasing alone rarely fill many midtones.
	levels := 0
	for _, n := range tones[16:240] {
		if n >= max(4, w*h/1000) {
			levels++
		}
	}
	if levels < 32 {
		return nil
	}

	covered := coveredText(w, h, known)
	distance := func(i int, white bool) int {
		p := src.Pix[i : i+3]
		if white {
			return 255 - int(min(p[0], p[1], p[2]))
		}
		return int(max(p[0], p[1], p[2]))
	}
	var total, missing, rows [2]int
	for y := 3; y < h-3; y++ {
		if ctx.Err() != nil {
			return nil
		}
		var ink [2]int
		for x := 0; x < w; x++ {
			i := y*src.Stride + 4*x
			for side := 0; side < 2; side++ {
				white := side == 1
				v := distance(i, white)
				if v >= 32 || min(distance(i-3*src.Stride, white), distance(i+3*src.Stride, white)) <= v+20 {
					continue
				}
				total[side]++
				if covered.Pix[y*w+x] == 0 {
					ink[side]++
				}
			}
		}
		for side, n := range ink {
			missing[side] += n
			if n >= 3 {
				rows[side]++
			}
		}
	}
	side := 0
	if total[1] > total[0] {
		side = 1
	}
	if total[side] < 32 || total[side]*2 < 3*total[1-side] {
		return nil
	}
	// A clipped initial letter leaves fewer strokes than a missing row.
	partial := len(known) >= 2 && missing[side] >= 6 && rows[side] >= 2
	if !partial && (missing[side] < 16 || rows[side] < 3) {
		return nil
	}

	// Preserve antialiased edges while clipping distant background colours.
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		if ctx.Err() != nil {
			return nil
		}
		for x := 0; x < w; x++ {
			i := y*src.Stride + 4*x
			value := distance(i, side == 1)
			shade := byte(min(255, value*255/155))
			// In a shadow the foreground and background can both look
			// black. Estimate local brightness over a 3x3 neighbourhood
			// and bound the gain to avoid magnifying near-black noise.
			if partial {
				sum, n := 0, 0
				for yy := max(0, y-1); yy <= min(h-1, y+1); yy++ {
					for xx := max(0, x-1); xx <= min(w-1, x+1); xx++ {
						sum += distance(yy*src.Stride+4*xx, side == 1)
						n++
					}
				}
				shade = byte(min(255, value*224/max(56, sum/n)))
			}
			p := dst.Pix[y*dst.Stride+4*x:][:4]
			p[0], p[1], p[2], p[3] = shade, shade, shade, 255
		}
	}
	enlarged, _ := capture.EnlargeForOCR(ctx, dst)
	return enlarged
}

// Only fill clear gaps. A filtered photo can produce spurious characters,
// even on a page with a high mean score. Never replace a complete line.
func recoverPhotoLines(first, second Result) Result {
	if meanScore(second) < .9 || len(second.Blocks) < 2 || len(second.Blocks) > 128 {
		return first
	}
	blocks := slices.Clone(first.Blocks)
	originalCount := len(blocks)
	for _, b := range second.Blocks {
		if b.Confidence < .85 {
			continue
		}
		var matches []int
		for i, old := range blocks {
			if old.Y >= b.Y+b.Height || b.Y >= old.Y+old.Height {
				continue
			}
			matches = append(matches, i)
			if len(matches) > 2 {
				break
			}
		}
		switch len(matches) {
		case 0:
			if supportedPhotoRow(first.Blocks, b) && len([]rune(compactText(b.Text))) >= 4 {
				blocks = append(blocks, b)
			}
		case 1:
			if i := matches[0]; i < originalCount && restoresPhotoPrefix(blocks[i], b) {
				blocks[i] = b
			}
		case 2:
			i, j := matches[0], matches[1]
			if j < originalCount && restoresPhotoFragments(blocks[i], blocks[j], b) {
				blocks[i] = b
				blocks = slices.Delete(blocks, j, j+1)
				originalCount--
			}
		}
	}
	if len(blocks) < 2 {
		return first
	}
	sortBlocks(blocks)
	return resultFromBlocks(blocks)
}

// A patch of background can cut into two different words. The second
// pass must cover both fragments and recover the beginnings of both words.
// Never join complete cells, codes, numbers or punctuation.
func restoresPhotoFragments(left, right, full Block) bool {
	if left.X > right.X {
		left, right = right, left
	}
	gap := right.X - left.X - left.Width
	if full.Confidence < .9 || gap <= 0 || gap > full.Width/3 ||
		blockOverlapRatio(left, full) < .7 || blockOverlapRatio(right, full) < .7 ||
		left.X <= full.X || right.X+right.Width > full.X+1.05*full.Width {
		return false
	}
	for _, s := range []string{left.Text, right.Text, full.Text} {
		for _, ch := range s {
			if ch != ' ' && !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z') {
				return false
			}
		}
	}
	a, b, words := strings.Fields(left.Text), strings.Fields(right.Text), strings.Fields(full.Text)
	if len(a) != 1 || len(a[0]) < 4 || len(b) < 2 || len(b[0]) < 4 || len(words) != len(b)+1 ||
		len(words[0]) <= len(a[0]) || !strings.HasSuffix(words[0], a[0]) ||
		len(words[1]) <= len(b[0]) || !slices.Equal(b[1:], words[2:]) {
		return false
	}
	// At a clipped edge the first stroke can be missing. Only the first
	// letter of the second fragment may differ.
	return strings.HasSuffix(words[1], b[0][1:])
}

// Keep the higher threshold for isolated detections. A less certain
// missed line must share a left margin with at least two original lines.
func supportedPhotoRow(known []Block, b Block) bool {
	if b.Confidence >= .9 {
		return true
	}
	if b.Confidence < .88 {
		return false
	}
	aligned := 0
	for _, other := range known {
		if other.Confidence >= .85 && max(other.X-b.X, b.X-other.X) < .02 && other.Height >= .5*b.Height && other.Height <= 2*b.Height {
			aligned++
		}
	}
	return aligned >= 2
}

// A clipped first glyph may be incomplete. Only allow extra letters on the
// left of a matching suffix, leaving all digits, signs and punctuation intact.
func restoresPhotoPrefix(old, b Block) bool {
	if blockOverlapRatio(old, b) < .65 || b.Width < 1.08*old.Width || old.X-b.X < .08*old.Width {
		return false
	}
	before, after := []rune(compactText(old.Text)), []rune(compactText(b.Text))
	if len(before) < 5 || len(after) <= len(before) || !unicode.IsLetter(before[0]) ||
		!strings.ContainsFunc(string(before[1:]), unicode.IsLetter) {
		return false
	}
	prefix, ok := strings.CutSuffix(string(after), string(before[1:]))
	return ok && (b.Confidence >= .88 || strings.HasSuffix(string(after), string(before))) &&
		!strings.ContainsFunc(prefix, func(r rune) bool { return !unicode.IsLetter(r) })
}

// A diagonal frame or cable touching both edges can look like one digit.
// Only discard it after a successful, empty 2x read. Require a continuous,
// narrow stripe whose centre follows the same diagonal across the crop.
func diagonalArtifact(frame *image.RGBA, b Block) bool {
	if b.Confidence <= 0 || b.Confidence >= .35 ||
		b.Y > .01 || b.Y+b.Height < .99 {
		return false
	}
	w, h := frame.Rect.Dx(), frame.Rect.Dy()
	left, right := max(0, int(b.X*float64(w))), min(w, int((b.X+b.Width)*float64(w)))
	width := right - left
	if h < 96 || width < 40 || width > h {
		return false
	}
	// A real digit normally has a cap, a base, a gap, or multiple strokes.
	center := func(y int) int {
		row := frame.Pix[y*frame.Stride+4*left:][:4*width]
		lo, hi := 255, 0
		for i := 0; i < len(row); i += 4 {
			v := int(row[i+1])
			lo = min(lo, v)
			hi = max(hi, v)
		}
		if hi-lo < 55 {
			return -1
		}
		start, end := width, -1
		for i := 0; i < len(row); i += 4 {
			if 2*int(row[i+1]) < lo+hi {
				if end >= 0 && i/4 != end+1 {
					return -1
				}
				start = min(start, i/4)
				end = i / 4
			}
		}
		if end-start < 2 || (end-start+1)*4 > width {
			return -1
		}
		return (start + end) / 2
	}
	a, z := center(0), center(h-1)
	if a < 0 || z < 0 || max(a-z, z-a) < width/3 {
		return false
	}
	for y := 1; y < h-1; y++ {
		x := center(y)
		delta := x - (a + (z-a)*y/(h-1))
		if x < 0 || max(delta, -delta) > max(3, width/20) {
			return false
		}
	}
	return true
}
