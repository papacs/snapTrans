package desktop

import (
	"context"
	"crypto/sha256"
	"errors"
	"image"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"snaptrans/internal/capture"
	"snaptrans/internal/config"
	"snaptrans/internal/ocr"
	"snaptrans/internal/translator"
)

func (r TranslateRegionRequest) bounds(frame image.Image) image.Rectangle {
	return image.Rect(r.X, r.Y, r.X+r.Width, r.Y+r.Height).Intersect(frame.Bounds())
}

// The frozen frame is immutable. Borrow its rows only while hashing/encoding
// a native-size crop. No frame or subimage is stored in the OCR cache.
func cropTranslationRegion(ctx context.Context, frame image.Image, region TranslateRegionRequest) (*image.RGBA, image.Rectangle, error) {
	if err := ctx.Err(); err != nil {
		return nil, image.Rectangle{}, err
	}
	rect := region.bounds(frame)
	if rect.Empty() {
		return nil, rect, errors.New("selection is outside the captured frame")
	}
	if rgba, ok := frame.(*image.RGBA); ok && capture.OCRScaleForRect(rect) == 1 {
		view := rgba.SubImage(rect).(*image.RGBA)
		view.Rect = rect.Sub(rect.Min)
		return view, rect, nil
	}
	crop, err := capture.CropForOCRContext(ctx, frame, rect)
	return crop, rect, err
}

func regionCacheKey(ctx context.Context, cfg config.Config, crop *image.RGBA) (ocrCacheKey, error) {
	key := ocrCacheKey{size: crop.Bounds().Size(), settings: workerSettings(cfg)}
	h := sha256.New()
	// A subimage retains its parent's stride. Skip the pixels outside the box.
	for y := 0; y < key.size.Y; y++ {
		if y%16 == 0 && ctx.Err() != nil {
			return ocrCacheKey{}, ctx.Err()
		}
		start := y * crop.Stride
		h.Write(crop.Pix[start : start+key.size.X*4])
	}
	h.Sum(key.digest[:0])
	return key, nil
}

func (a *App) runRegionOCR(ctx context.Context, cfg config.Config, frame image.Image, region TranslateRegionRequest, generation int) (ocr.Result, error) {
	if err := ctx.Err(); err != nil {
		return ocr.Result{}, err
	}
	started := time.Now()
	ref := ocrRegion{captureID: region.CaptureID, rect: region.bounds(frame)}
	if result, ok := a.ocrCache.lookupRegion(ref, workerSettings(cfg)); ok {
		if a.log != nil {
			a.log.Infof("generation=%d OCR request mode=cache cache_hit=true same_region=true total_ms=%d", generation, time.Since(started).Milliseconds())
		}
		return result, ctx.Err()
	}
	crop, rect, err := cropTranslationRegion(ctx, frame, region)
	if err != nil {
		return ocr.Result{}, err
	}
	key, err := regionCacheKey(ctx, cfg, crop)
	if err != nil {
		return ocr.Result{}, err
	}
	key.region = ref
	return a.recognize(ctx, cfg, key, func(ctx context.Context) (ocr.ImageInput, error) {
		encoded, err := capture.EncodeOCRPNG(ctx, crop)
		if err != nil {
			return ocr.ImageInput{}, err
		}
		if a.log != nil {
			a.log.Infof("generation=%d backend_crop region=%dx%d scale=%.1f crop_png_bytes=%d crop_ms=%d",
				generation, rect.Dx(), rect.Dy(), capture.OCRScaleForRect(rect), len(encoded), time.Since(started).Milliseconds())
		}
		return ocr.ImageFromBytes(encoded), nil
	})
}

func (a *App) startRegion(cfg config.Config, frame image.Image, region TranslateRegionRequest, direction translator.Direction, generation int) {
	// Reserve the workflow before starting any expensive work. A slow old
	// crop must never cancel the replacement when its encoding completes.
	ctx, cancel := a.newProcessingContext(region.CaptureID)
	if ctx == nil {
		return
	}
	if region.Refresh {
		ctx = translator.WithFreshTranslation(ctx)
	}
	go func() {
		defer cancel()
		if ctx.Err() != nil {
			return
		}
		started := time.Now()
		if cfg.DirectImageInput {
			a.processVisionRegion(ctx, cfg, frame, region, direction, generation, started)
			return
		}
		runtime.EventsEmit(a.ctx, "ocr-start", sentinelPayload{Generation: generation})
		result, err := a.runRegionOCR(ctx, cfg, frame, region, generation)
		a.finishOCR(ctx, cfg, result, err, direction, generation, started)
	}()
}
