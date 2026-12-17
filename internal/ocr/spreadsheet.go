package ocr

import (
	"context"
	"image"
	"image/color"
	"image/draw"

	"snaptrans/internal/capture"
)

// Spreadsheet applications mark numbers stored as text with a green
// triangle. At low zoom the detector can read these as additional digits.
// Only touch an OCR copy and require equal spacing in the same column.
func spreadsheetText(ctx context.Context, src *image.RGBA) *image.RGBA {
	r := src.Bounds()
	if r.Dx() < 48 || r.Dy() < 32 {
		return nil
	}
	type key struct{ x, size int }
	columns := make(map[key][]int)

	for y := r.Min.Y; y < r.Max.Y; y++ {
		if ctx.Err() != nil {
			return nil
		}
		row := src.Pix[(y-r.Min.Y)*src.Stride:][:r.Dx()*4]
		for i := 0; i < len(row); i += 4 {
			if row[i+3] != 255 {
				return nil
			}
			if row[i] != 0 || row[i+1] != 128 || row[i+2] != 0 {
				continue
			}
			x := r.Min.X + i/4
			if size := cornerSize(src, x, y); size > 0 {
				k := key{x, size}
				columns[k] = append(columns[k], y)
			}
		}
	}
	var dst *image.RGBA
	tiny := false
	rgbRows := make(map[int]int)
	for k, ys := range columns {
		for i := 2; i < len(ys); i++ {
			pitch := ys[i] - ys[i-1]
			if pitch < max(12, 2*k.size) || pitch > 96 || ys[i-1]-ys[i-2] != pitch {
				continue
			}
			if dst == nil {
				dst = image.NewRGBA(r)
				draw.Draw(dst, r, src, r.Min, draw.Src)
			}
			tiny = tiny || pitch <= 20
			for _, y := range ys[i-2 : i+1] {
				if pitch <= 18 {
					rgbRows[y] = max(rgbRows[y], pitch)
				}
				bg := src.RGBAAt(k.x+k.size, y)
				for dy := 0; dy < k.size; dy++ {
					for dx := 0; dx < k.size-dy; dx++ {
						dst.SetRGBA(k.x+dx, y+dy, bg)
					}
				}
			}
		}
	}
	if tiny {
		enlarged, err := capture.EnlargeForOCR(ctx, dst)
		if err != nil {
			return nil
		}
		restoreSheetRows(ctx, dst, enlarged, rgbRows)
		return enlarged
	}
	return dst
}

// Each scanline loses exactly one pixel. Require the rest of the square
// and its bottom and right edges to be the same solid cell background.
func cornerSize(src *image.RGBA, x, y int) int {
	green := color.RGBA{0, 128, 0, 255}
	if src.RGBAAt(x-1, y) == green || src.RGBAAt(x, y-1) == green {
		return 0
	}
	size := 1
	for size <= 10 && src.RGBAAt(x+size, y) == green {
		size++
	}
	if size < 4 || size > 10 || !image.Pt(x+size, y+size).In(src.Rect) {
		return 0
	}
	bg := src.RGBAAt(x+size, y)
	for dy := 1; dy <= size; dy++ {
		for dx := 0; dx <= size; dx++ {
			want := bg
			if dx+dy < size {
				want = green
			}
			if src.RGBAAt(x+dx, y+dy) != want {
				return 0
			}
		}
	}
	return size
}

// At very low zoom, interpolating across whole pixels can close the top
// of a six. For confirmed RGB ClearType, sample at 1/4 and 3/4 of the
// original pixel, between the R/G and G/B subpixel centres respectively.
// Leave unmarked rows and other antialiasing on the bilinear path.
func restoreSheetRows(ctx context.Context, src, dst *image.RGBA, rows map[int]int) {
	w := src.Rect.Dx()
	for start, pitch := range rows {
		if ctx.Err() != nil {
			return
		}
		top := start - src.Rect.Min.Y
		bottom := min(src.Rect.Dy(), top+pitch)
		forward, reverse, edges := 0, 0, 0
		for y := top; y < bottom; y++ {
			row := src.Pix[y*src.Stride:][:4*w]
			for x := 4; x < len(row); x += 4 {
				r, b := int(row[x]), int(row[x+2])
				if max(r-b, b-r) < 40 {
					continue
				}
				prevR, prevB := int(row[x-4]), int(row[x-2])
				forward += max(prevB-r, r-prevB)
				reverse += max(prevR-b, b-prevR)
				edges++
			}
		}
		if edges < 24 || reverse <= 2*forward {
			continue
		}
		for y := top; y < bottom; y++ {
			in := src.Pix[y*src.Stride:]
			out := dst.Pix[2*y*dst.Stride:]
			for x := 0; x < w; x++ {
				p := in[4*x:]
				for c := 0; c < 2; c++ {
					v := byte((3*int(p[2*c]) + int(p[1])) / 4)
					j := 4 * (2*x + c)
					out[j], out[j+1], out[j+2] = v, v, v
				}
			}
			copy(out[dst.Stride:], out[:dst.Stride])
		}
	}
}
