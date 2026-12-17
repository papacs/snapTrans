package capture

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"math"
)

// OCRScaleForRect mirrors the frontend's ocrScaleForRect: selections whose
// short side is smaller than 96 px are enlarged (up to 5x) so the OCR model
// sees legible glyphs. Keeping the backend and frontend crops identical
// guarantees the OCR input does not change when TranslateRegion is used.
func OCRScaleForRect(rect image.Rectangle) float64 {
	shortSide := rect.Dx()
	if rect.Dy() < shortSide {
		shortSide = rect.Dy()
	}
	if shortSide <= 0 {
		return 1
	}

	scale := math.Ceil(96.0 / float64(shortSide))
	return math.Max(1, math.Min(5, scale))
}

// CropForOCR extracts rect from frame, applying the same upscaling rule as
// the frontend crop pipeline with high-quality bilinear filtering.
func CropForOCR(frame image.Image, rect image.Rectangle) *image.RGBA {
	img, _ := CropForOCRContext(context.Background(), frame, rect)
	return img
}

// CropForOCRContext returns an independent image and can stop during upscaling.
func CropForOCRContext(ctx context.Context, frame image.Image, rect image.Rectangle) (*image.RGBA, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	scale := OCRScaleForRect(rect)
	dstWidth := maxInt(1, intRound(float64(rect.Dx())*scale))
	dstHeight := maxInt(1, intRound(float64(rect.Dy())*scale))

	target := image.NewRGBA(image.Rect(0, 0, dstWidth, dstHeight))
	if err := scaleBilinear(ctx, target, frame, rect); err != nil {
		return nil, err
	}
	return target, nil
}

// EnlargeForOCR doubles a bounded OCR input without cropping its edges.
// It uses the same pixel centers as the original selection.
func EnlargeForOCR(ctx context.Context, src image.Image) (*image.RGBA, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rect := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, rect.Dx()*2, rect.Dy()*2))
	if err := scaleBilinear(ctx, dst, src, rect); err != nil {
		return nil, err
	}
	return dst, nil
}

// scaleBilinear resizes the srcRect region of src into target using
// bilinear interpolation with center-aligned source coordinates.
func scaleBilinear(ctx context.Context, target *image.RGBA, src image.Image, srcRect image.Rectangle) error {
	srcWidth := srcRect.Dx()
	srcHeight := srcRect.Dy()
	if srcWidth <= 0 || srcHeight <= 0 {
		return ctx.Err()
	}

	sampleRect := srcRect.Intersect(src.Bounds())
	if sampleRect.Empty() {
		return ctx.Err()
	}

	dstWidth := target.Bounds().Dx()
	dstHeight := target.Bounds().Dy()
	if dstWidth <= 0 || dstHeight <= 0 {
		return ctx.Err()
	}
	if srcWidth == dstWidth && srcHeight == dstHeight && srcRect.In(src.Bounds()) {
		draw.Draw(target, target.Bounds(), src, srcRect.Min, draw.Src)
		return ctx.Err()
	}

	minX := sampleRect.Min.X
	minY := sampleRect.Min.Y
	maxX := sampleRect.Max.X - 1
	maxY := sampleRect.Max.Y - 1

	// Fast path: RGBA frames dominate captures, and RGBAAt avoids the
	// interface conversion cost of At for every sampled pixel.
	rgbaFrame, isRGBA := src.(*image.RGBA)

	for y := 0; y < dstHeight; y++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		sy := (float64(y)+0.5)*float64(srcHeight)/float64(dstHeight) - 0.5 + float64(minY)
		y0 := int(math.Floor(sy))
		fy := sy - float64(y0)
		y0c := clampInt(y0, minY, maxY)
		y1c := clampInt(y0+1, minY, maxY)

		for x := 0; x < dstWidth; x++ {
			sx := (float64(x)+0.5)*float64(srcWidth)/float64(dstWidth) - 0.5 + float64(minX)
			x0 := int(math.Floor(sx))
			fx := sx - float64(x0)
			x0c := clampInt(x0, minX, maxX)
			x1c := clampInt(x0+1, minX, maxX)

			var top color.RGBA
			if isRGBA {
				top = blendRGBA(
					blendRGBA(rgbaFrame.RGBAAt(x0c, y0c), rgbaFrame.RGBAAt(x1c, y0c), fx),
					blendRGBA(rgbaFrame.RGBAAt(x0c, y1c), rgbaFrame.RGBAAt(x1c, y1c), fx),
					fy,
				)
			} else {
				blended := blendPair(
					blendPair(src.At(x0c, y0c), src.At(x1c, y0c), fx),
					blendPair(src.At(x0c, y1c), src.At(x1c, y1c), fx),
					fy,
				)
				top = color.RGBA{R: blended.R, G: blended.G, B: blended.B, A: blended.A}
			}
			target.SetRGBA(x, y, top)
		}
	}
	return ctx.Err()
}

// Keep the generic sampler's 16-bit interpolation and rounding without boxing
// each RGBA sample into color.Color, which allocates for every source pixel.
func blendRGBA(left, right color.RGBA, fraction float64) color.RGBA {
	return color.RGBA{
		R: uint8(lerp16(uint32(left.R)*0x101, uint32(right.R)*0x101, fraction) >> 8),
		G: uint8(lerp16(uint32(left.G)*0x101, uint32(right.G)*0x101, fraction) >> 8),
		B: uint8(lerp16(uint32(left.B)*0x101, uint32(right.B)*0x101, fraction) >> 8),
		A: uint8(lerp16(uint32(left.A)*0x101, uint32(right.A)*0x101, fraction) >> 8),
	}
}

type rgba8 struct {
	R, G, B, A uint8
}

// RGBA implements color.Color for premultiplied 8-bit RGBA values so nested
// blendPair calls can reuse the same interpolation path.
func (c rgba8) RGBA() (uint32, uint32, uint32, uint32) {
	r := uint32(c.R) * 0x101
	g := uint32(c.G) * 0x101
	b := uint32(c.B) * 0x101
	a := uint32(c.A) * 0x101
	return r, g, b, a
}

// blendPair linearly interpolates two colors in premultiplied 16-bit space
// and returns the result as 8-bit premultiplied RGBA.
func blendPair(left color.Color, right color.Color, fraction float64) rgba8 {
	lr, lg, lb, la := left.RGBA()
	rr, rg, rb, ra := right.RGBA()

	return rgba8{
		R: uint8(lerp16(lr, rr, fraction) >> 8),
		G: uint8(lerp16(lg, rg, fraction) >> 8),
		B: uint8(lerp16(lb, rb, fraction) >> 8),
		A: uint8(lerp16(la, ra, fraction) >> 8),
	}
}

func lerp16(left uint32, right uint32, fraction float64) uint32 {
	return uint32(float64(left) + (float64(right)-float64(left))*fraction)
}

func clampInt(value int, min int, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
