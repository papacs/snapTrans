package ocr

import (
	"context"
	"image"
	"math/bits"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type glyphShape struct {
	char       rune
	aspect     float64
	rows       [32]uint32
	standalone bool
}

func shapeOf(mask *image.Gray, r image.Rectangle, char rune) glyphShape {
	g := glyphShape{char: char, aspect: float64(r.Dx()) / float64(r.Dy())}
	for y := range g.rows {
		for x := 0; x < 32; x++ {
			i := mask.PixOffset(r.Min.X+(2*x+1)*r.Dx()/64, r.Min.Y+(2*y+1)*r.Dy()/64)
			g.rows[y] |= uint32(mask.Pix[i]) << x
		}
	}
	return g
}

// Refuse close ties between different characters, including visually similar
// letters. Scores are shape similarities, not model confidence estimates.
func matchGlyph(mask *image.Gray, r image.Rectangle, standalone bool) (rune, float64) {
	if r.Dy() < 24 || r.Dx() < 5 {
		return 0, 0
	}
	sample := shapeOf(mask, r, 0)
	var char rune
	best, next := 0., 0.
	for _, ref := range systemGlyphs() {
		if ref.standalone && !standalone {
			continue
		}
		if sample.aspect < .8*ref.aspect || sample.aspect > 1.2*ref.aspect {
			continue
		}
		both, total := 0, 0
		for i, a := range sample.rows {
			b := ref.rows[i]
			both += bits.OnesCount32(a & b)
			total += bits.OnesCount32(a) + bits.OnesCount32(b)
		}
		score := float64(2*both) / float64(max(1, total))
		if score > best {
			if char != ref.char {
				next = best
			}
			char, best = ref.char, score
		} else if char != ref.char {
			next = max(next, score)
		}
	}
	if best < .90 || best-next < .04 {
		return 0, best
	}
	return char, best
}

// Split a single high-contrast field only at empty columns.
func glyphBoxes(mask *image.Gray) []image.Rectangle {
	var boxes []image.Rectangle
	var box image.Rectangle
	for x := 0; x < mask.Rect.Dx(); x++ {
		top, bottom := mask.Rect.Dy(), 0
		for y := 0; y < mask.Rect.Dy(); y++ {
			if mask.Pix[y*mask.Stride+x] != 0 {
				top = min(top, y)
				bottom = y + 1
			}
		}
		if top < bottom {
			box = box.Union(image.Rect(x, top, x+1, bottom))
		} else if !box.Empty() {
			boxes = append(boxes, box)
			box = image.Rectangle{}
			if len(boxes) > 16 {
				return nil
			}
		}
	}
	if !box.Empty() {
		boxes = append(boxes, box)
	}
	return boxes
}

func fieldMask(ctx context.Context, src *image.RGBA) *image.Gray {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	if w < 16 || h < 32 || w > 640 || h > 360 || w*h > 192*1024 {
		return nil
	}
	brightness := func(p []byte) int { return (int(p[0])*3 + int(p[1])*6 + int(p[2])) / 10 }
	bg := brightness(src.Pix)
	dark, light := 0, 0
	gray := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		if ctx.Err() != nil {
			return nil
		}
		row := src.Pix[y*src.Stride:][:4*w]
		for x := 0; x < w; x++ {
			p := row[4*x:][:4]
			v := brightness(p)
			if p[3] != 255 || (x == 0 || y == 0 || x == w-1 || y == h-1) && (p[0] != src.Pix[0] || p[1] != src.Pix[1] || p[2] != src.Pix[2]) {
				return nil
			}
			dark = max(dark, bg-v)
			light = max(light, v-bg)
			gray.Pix[y*w+x] = byte(max(bg-v, v-bg))
		}
	}
	contrast := max(dark, light)
	if contrast < 72 || min(dark, light) > 4 {
		return nil
	}
	for i, v := range gray.Pix {
		gray.Pix[i] = 0
		if int(v)*2 >= contrast {
			gray.Pix[i] = 1
		}
	}
	return gray
}

var plainAmount = regexp.MustCompile("^[0-9]{1,12}[.,][0-9]{2}$")

func verifyGlyphField(ctx context.Context, src *image.RGBA, first Result) *Result {
	if len(first.Blocks) > 1 {
		return nil
	}
	text := compactText(first.Text)
	// The stock dictionary can transcribe the euro symbol as an E.
	number := strings.TrimPrefix(text, "E")
	amount := plainAmount.MatchString(number)
	if !amount && utf8.RuneCountInString(text) > 1 {
		return nil
	}
	mask := fieldMask(ctx, src)
	if mask == nil {
		return nil
	}
	boxes := glyphBoxes(mask)
	if len(boxes) == 0 || (!amount && len(boxes) != 1) || (amount && len(boxes) != len(number)+1) {
		return nil
	}
	firstBox := boxes[0]
	char, similarity := matchGlyph(mask, firstBox, !amount)
	if char == 0 || ctx.Err() != nil {
		return nil
	}
	bounds := firstBox
	if amount {
		// Some bundled dictionaries lack euro and pound signs. A missing prefix
		// needs an independent matching shape and a verified digit sequence.
		if !unicode.Is(unicode.Sc, char) || len(first.Blocks) != 1 || (number != text && char != '€') {
			return nil
		}
		for i, ch := range number {
			box := boxes[i+1]
			if box.Min.X-boxes[i].Max.X > firstBox.Dy()/2 {
				return nil
			}
			if ch == '.' || ch == ',' {
				if box.Dy()*2 >= firstBox.Dy() || box.Min.Y < firstBox.Min.Y+firstBox.Dy()/2 {
					return nil
				}
			} else {
				if box.Dy()*2 < firstBox.Dy() || box.Dy() > 2*firstBox.Dy() || box.Min.Y >= firstBox.Max.Y || box.Max.Y <= firstBox.Min.Y {
					return nil
				}
				if match, _ := matchGlyph(mask, box, false); match != ch {
					return nil
				}
			}
			bounds = bounds.Union(box)
		}
		text = string(char) + number
	} else {
		// A wide capital O and a narrow zero differ in both contour and
		// aspect. Never infer an O from an empty read (a circle or icon).
		wideO := char == 'O' && text == "0" && similarity >= .94 && firstBox.Dx()*5 >= firstBox.Dy()*4
		if !wideO && !unicode.IsDigit(char) && !unicode.Is(unicode.Sc, char) && !strings.ContainsRune("%+ZSBAQ", char) {
			return nil
		}
		if firstBox.Dy()*3 < mask.Rect.Dy() || firstBox.Dx()*6 < mask.Rect.Dx() {
			return nil
		}
		if text == string(char) {
			return &first
		}
		text = string(char)
	}
	w, h := float64(mask.Rect.Dx()), float64(mask.Rect.Dy())
	box := Block{Text: text, X: float64(bounds.Min.X) / w, Y: float64(bounds.Min.Y) / h, Width: float64(bounds.Dx()) / w, Height: float64(bounds.Dy()) / h}
	if len(first.Blocks) == 1 && blockOverlapRatio(box, first.Blocks[0]) < .75 {
		return nil
	}
	// The engine's confidence belongs to a different reading.
	return &Result{Text: text, Blocks: []Block{box}}
}
