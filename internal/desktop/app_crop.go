package desktop

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"image"
	"sync"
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
	if err := ctx.Err(); err != nil {
		return ocrCacheKey{}, err
	}
	const bands = 4
	if key.size.X*key.size.Y < 1<<20 || key.size.Y < bands {
		hashRegionRows(ctx, crop, 0, key.size.Y, key.digest[:])
	} else {
		// Keep the split deterministic even when GOMAXPROCS changes.
		// Join every reader before the borrowed frame can be released.
		var sums [bands * sha256.Size]byte
		hashBand := func(i int) {
			start, end := i*key.size.Y/bands, (i+1)*key.size.Y/bands
			hashRegionRows(ctx, crop, start, end, sums[i*sha256.Size:(i+1)*sha256.Size])
		}
		var wg sync.WaitGroup
		wg.Add(bands - 1)
		for i := 1; i < bands; i++ {
			go func() {
				defer wg.Done()
				hashBand(i)
			}()
		}
		hashBand(0)
		wg.Wait()
		key.digest = sha256.Sum256(sums[:])
	}
	if err := ctx.Err(); err != nil {
		return ocrCacheKey{}, err
	}
	return key, nil
}

// Hash each run of equal scanlines as its first row number and all RGBA
// bytes. Dimensions are part of the key, so run lengths are unambiguous.
// A subimage retains its parent's stride. Never include pixels outside it.
func hashRegionRows(ctx context.Context, crop *image.RGBA, start, end int, dst []byte) {
	h := sha256.New()
	width := crop.Rect.Dx() * 4
	var previous []byte
	var index [8]byte
	for y := start; y < end; y++ {
		if (y-start)%16 == 0 && ctx.Err() != nil {
			return
		}
		offset := y * crop.Stride
		row := crop.Pix[offset : offset+width]
		if bytes.Equal(previous, row) {
			continue
		}
		binary.LittleEndian.PutUint64(index[:], uint64(y))
		h.Write(index[:])
		h.Write(row)
		previous = row
	}
	h.Sum(dst[:0])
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
	// Small selections are normally enlarged before OCR. Keep the original
	// subpixel samples available to the bundled engine and key the cache on
	// those exact pixels, including the original physical dimensions.
	native := crop
	if rgba, ok := frame.(*image.RGBA); ok && crop.Bounds().Size() != rect.Size() {
		native = rgba.SubImage(rect).(*image.RGBA)
		native.Rect = rect.Sub(rect.Min)
	}
	hashStarted := time.Now()
	key, err := regionCacheKey(ctx, cfg, native)
	if err != nil {
		return ocr.Result{}, err
	}
	if a.log != nil {
		now := time.Now()
		a.log.Infof("generation=%d backend_crop region=%dx%d scale=%.1f crop_ms=%d fingerprint_ms=%d",
			generation, rect.Dx(), rect.Dy(), capture.OCRScaleForRect(rect), now.Sub(started).Milliseconds(), now.Sub(hashStarted).Milliseconds())
	}
	key.region = ref
	return a.recognize(ctx, cfg, key, func(ctx context.Context) (ocr.ImageInput, error) {
		return ocr.ImageFromSelection(ctx, native, crop), nil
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
