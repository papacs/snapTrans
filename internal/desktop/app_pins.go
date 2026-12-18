package desktop

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"math"
	"strings"
)

type PinRequest struct {
	Image string `json:"image"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
}

func decodePinImage(data string) (image.Image, error) {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(data, prefix) || len(data) > 24*1024*1024 {
		return nil, errors.New("pin requires a PNG under 18 MB")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(data, prefix))
	if err != nil {
		return nil, err
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 16000000 {
		return nil, errors.New("pin image must be within 16 megapixels")
	}
	return png.Decode(bytes.NewReader(raw))
}
func (a *App) PinImage(request PinRequest) error {
	a.mu.Lock()
	enabled := a.cfg.Features.Pin
	a.mu.Unlock()
	if !enabled {
		return errors.New("pinning is disabled in settings")
	}
	img, err := decodePinImage(request.Image)
	if err != nil {
		return err
	}
	return showNativePin(img, request.X, request.Y)
}

// Existing pins must remain manageable after the feature is switched off.
func (a *App) ActivePinCount() int { return activePinCount() }
func (a *App) RestorePins()        { restoreAllPins() }
func (a *App) ClosePins()          { closeAllPins() }

// Clamp in physical desktop coordinates, including negative monitor origins.
func fitPinRect(x, y, w, h int, work image.Rectangle) image.Rectangle {
	if work.Empty() || w <= 0 || h <= 0 {
		return image.Rectangle{}
	}
	if w > work.Dx() || h > work.Dy() {
		size := scaledPinSize(image.Pt(w, h), work.Size())
		w, h = size.X, size.Y
	}
	x = max(work.Min.X, min(x, work.Max.X-w))
	y = max(work.Min.Y, min(y, work.Max.Y-h))
	return image.Rect(x, y, x+w, y+h)
}

// Compute both dimensions from the source bitmap. Rounding a scaled window
// repeatedly would distort long, narrow text captures.
func scaledPinSize(source, limit image.Point) image.Point {
	scale := min(float64(limit.X)/float64(source.X), float64(limit.Y)/float64(source.Y))
	return image.Pt(max(1, int(math.Round(float64(source.X)*scale))), max(1, int(math.Round(float64(source.Y)*scale))))
}

func pinZoomRect(bounds, work image.Rectangle, source, cursor image.Point, zoomIn bool) image.Rectangle {
	if bounds.Empty() || work.Empty() {
		return bounds
	}
	if !cursor.In(bounds) {
		cursor = bounds.Min.Add(bounds.Size().Div(2))
	}
	factor := 1.1
	if !zoomIn {
		factor = 1 / factor
	}
	longSide := int(math.Round(float64(max(bounds.Dx(), bounds.Dy())) * factor))
	longSide = max(min(40, max(source.X, source.Y)), longSide)
	size := scaledPinSize(source, image.Pt(min(work.Dx(), longSide), min(work.Dy(), longSide)))
	// Keep the source point under the pointer stationary until an edge of
	// the desktop work area forces us to clamp.
	focus := cursor.Sub(bounds.Min)
	x := cursor.X - int(math.Round(float64(focus.X)*float64(size.X)/float64(bounds.Dx())))
	y := cursor.Y - int(math.Round(float64(focus.Y)*float64(size.Y)/float64(bounds.Dy())))
	return fitPinRect(x, y, size.X, size.Y, work)
}
