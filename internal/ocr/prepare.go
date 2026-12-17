package ocr

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"

	"snaptrans/internal/capture"
)

type preparedCrop struct {
	command  imageCommand
	source   image.Rectangle
	region   image.Rectangle
	subpixel bool
}

func (p *preparedCrop) restore(result Result) Result {
	if p.region == p.source {
		return result // full-frame scaling preserves normalized coordinates on each axis
	}
	offset := p.region.Min.Sub(p.source.Min)
	w, h := float64(p.source.Dx()), float64(p.source.Dy())
	sx, sy := float64(p.region.Dx())/w, float64(p.region.Dy())/h
	for i := range result.Blocks {
		b := &result.Blocks[i]
		b.X = float64(offset.X)/w + b.X*sx
		b.Y = float64(offset.Y)/h + b.Y*sy
		b.Width *= sx
		b.Height *= sy
	}
	return result
}

// Only prepare small spreadsheet or RGB subpixel crops, or large images
// with substantial solid margins.
func prepareCrop(ctx context.Context, in *ImageInput) *preparedCrop {
	frame := in.crop
	if frame == nil {
		// Bound the data URL allocation. Already-decoded PNG bytes are
		// bounded by pixel count below, not by their compression ratio.
		if len(in.dataURL) > 48<<20 {
			return nil
		}
		raw, err := in.bytes()
		if err != nil {
			return nil
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil || !eligibleCrop(cfg.Width, cfg.Height) {
			return nil
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil
		}
		// Preserve the old path for indexed, translucent and 16-bit PNGs.
		switch v := img.(type) {
		case *image.RGBA:
			frame = v
		case *image.NRGBA:
			if !v.Opaque() {
				return nil
			}
			frame = &image.RGBA{Pix: v.Pix, Stride: v.Stride, Rect: v.Rect}
		default:
			return nil
		}
		in.crop = frame
	}
	bounds := frame.Bounds()
	if !eligibleCrop(bounds.Dx(), bounds.Dy()) || ctx.Err() != nil {
		return nil
	}
	region := bounds
	var next *image.RGBA
	subpixel := false
	if bounds.Dx()*bounds.Dy() >= 1024*768 {
		region = contentBounds(ctx, frame)
		if region == bounds {
			return nil
		}
		next = frame.SubImage(region).(*image.RGBA)
	} else {
		next = spreadsheetText(ctx, frame)
		if next == nil && bounds.Dx() <= 480 && bounds.Dy() <= 480 && bounds.Dx()*bounds.Dy() <= 96*1024 {
			next = expandSubpixels(ctx, frame)
			subpixel = next != nil
		}
		if next == nil {
			return nil
		}
	}
	command, err := preparedCommand(ctx, next)
	if err != nil {
		return nil
	}
	return &preparedCrop{command: command, source: bounds, region: region, subpixel: subpixel}
}

func preparedCommand(ctx context.Context, frame *image.RGBA) (imageCommand, error) {
	if frame == nil {
		return imageCommand{}, errors.New("no prepared OCR frame")
	}
	data, err := capture.EncodeOCRPNG(ctx, frame)
	if err != nil {
		return imageCommand{}, err
	}
	return ImageFromBytes(data).command()
}

// A high gain can join adjacent strokes in a tiny price. Verify the
// malformed field at the native RGB sample ratio with no contrast boost.
func fractionCommand(ctx context.Context, src *image.RGBA) (imageCommand, error) {
	bg, contrast, _, _ := subpixelContrast(ctx, src)
	if contrast == 0 {
		return imageCommand{}, errors.New("missing RGB subpixel contrast")
	}
	return preparedCommand(ctx, renderSubpixels(ctx, src, bg, contrast, 3, 100))
}

func eligibleCrop(w, h int) bool {
	if w < 16 || h < 8 || w > 8192 || h > 8192 {
		return false
	}
	return (w <= 640 && h <= 640 && w*h <= 192*1024) ||
		(w*h >= 1024*768 && w*h <= 4096*2160)
}

// Only omit complete strips of identical pixels. Examine each row even
// when a margin looks empty so a single punctuation mark is retained.
func contentBounds(ctx context.Context, src *image.RGBA) image.Rectangle {
	r := src.Bounds()
	bg := src.Pix[:4]
	if bg[3] != 255 {
		return r
	}
	flat := bytes.Repeat(bg, r.Dx())
	left, right, top, bottom := r.Dx(), 0, r.Dy(), 0
	for y := 0; y < r.Dy(); y++ {
		if y%16 == 0 && ctx.Err() != nil {
			return r
		}
		row := src.Pix[y*src.Stride:][:len(flat)]
		if bytes.Equal(row, flat) {
			continue
		}
		top, bottom = min(top, y), y+1
		for x := 0; x < left; x++ {
			if !bytes.Equal(row[x*4:x*4+4], bg) {
				left = x
				break
			}
		}
		for x := r.Dx() - 1; x >= right; x-- {
			if !bytes.Equal(row[x*4:x*4+4], bg) {
				right = x + 1
				break
			}
		}
		if (right-left)*(bottom-top) > r.Dx()*r.Dy()/2 {
			return r
		}
	}
	if bottom == 0 {
		return r
	}
	// Keep one detector stride of context on every available side.
	crop := image.Rect(left&^31, top&^31, (right+31)&^31, (bottom+31)&^31)
	crop = crop.Inset(-32).Add(r.Min).Intersect(r)
	if min(crop.Dx(), crop.Dy()) < 96 || crop.Dx()*crop.Dy() > r.Dx()*r.Dy()/2 {
		return r
	}
	return crop
}
