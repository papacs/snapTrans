package capture

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	"math"
)

// TrimVisionMargins makes JPEG bytes stable across small changes in solid
// padding. Keep every different pixel plus a four-pixel border, or leave
// the selection alone. Never change the original frame or display coordinates.
func TrimVisionMargins(frame image.Image, rect image.Rectangle) image.Rectangle {
	rgba, ok := frame.(*image.RGBA)
	const padding = 4
	if !ok || !rect.In(rgba.Bounds()) || rect.Dx() <= padding*2 || rect.Dy() <= padding*2 || rect.Dx()*rect.Dy() > 1500000 {
		return rect
	}
	bg := rgba.RGBAAt(rect.Min.X, rect.Min.Y)
	if bg.A != 255 {
		return rect
	}
	content := image.Rectangle{Min: rect.Max, Max: rect.Min}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if rgba.RGBAAt(x, y) == bg {
				continue
			}
			if x < rect.Min.X+padding || x >= rect.Max.X-padding || y < rect.Min.Y+padding || y >= rect.Max.Y-padding {
				return rect
			}
			content.Min.X = min(x, content.Min.X)
			content.Min.Y = min(y, content.Min.Y)
			content.Max.X = max(x+1, content.Max.X)
			content.Max.Y = y + 1
		}
	}
	if content.Dx() < 8 || content.Dy() < 8 {
		return rect
	}
	return content.Inset(-padding)
}

// EncodeVisionCrop keeps the physical selection and avoids OCR upscaling.
// Bound the long edge and JPEG payload to reduce upload and vision prefill.
func EncodeVisionCrop(frame image.Image, rect image.Rectangle) (string, error) {
	return EncodeVisionCropContext(context.Background(), frame, rect)
}

func EncodeVisionCropContext(ctx context.Context, frame image.Image, rect image.Rectangle) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if frame == nil {
		return "", errors.New("no screenshot is available")
	}
	rect = rect.Intersect(frame.Bounds())
	if rect.Empty() {
		return "", errors.New("selection is outside the captured frame")
	}
	ratio := math.Min(1, 1600.0/float64(maxInt(rect.Dx(), rect.Dy())))
	target := image.NewRGBA(image.Rect(0, 0, maxInt(1, int(math.Round(float64(rect.Dx())*ratio))), maxInt(1, int(math.Round(float64(rect.Dy())*ratio)))))
	if ratio == 1 {
		draw.Draw(target, target.Bounds(), frame, rect.Min, draw.Src)
	} else if err := scaleBilinear(ctx, target, frame, rect); err != nil {
		return "", err
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(contextWriter{ctx: ctx, writer: &encoded}, target, &jpeg.Options{Quality: 90}); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes()), nil
}
