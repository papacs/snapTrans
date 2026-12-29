package desktop

import (
	"context"
	"crypto/sha256"
	"image"
	"sync"
	"time"

	"snaptrans/internal/config"
	"snaptrans/internal/ocr"
)

type ocrRegion struct {
	captureID uint64
	rect      image.Rectangle
}

type ocrCacheKey struct {
	nativePreview bool // Never reuse a reduced-work preview for an explicit OCR request.
	region        ocrRegion
	digest        [32]byte
	size          image.Point // zero for data URLs, physical OCR dimensions for RGBA
	settings      ocrWorkerSettings
}

func dataURLCacheKey(cfg config.Config, data string) ocrCacheKey {
	return ocrCacheKey{digest: sha256.Sum256([]byte(data)), settings: workerSettings(cfg)}
}

type ocrCacheEntry struct {
	key     ocrCacheKey
	result  ocr.Result
	expires time.Time
	timer   *time.Timer
}

const (
	maxOCRResults  = 4
	maxOCRText     = 64 << 10
	maxOCRBlocks   = 2048
	ocrReuseWindow = 2 * time.Minute
)

// Most recently used first. Entries own only text, normalized boxes and a
// digest, never the image, a subimage, or a data URL.
type ocrResultCache struct {
	mu      sync.Mutex
	entries []ocrCacheEntry
	single  bool
	epoch   uint64
}

func (c *ocrResultCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clearLocked()
}

func (c *ocrResultCache) clearLocked() {
	c.discardLocked(0)
	c.entries = nil
	c.epoch++
}

func (c *ocrResultCache) setHistoryRecording(enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	single := !enabled
	if c.single != single {
		c.single = single
		c.clearLocked()
	}
}

func cloneOCRResult(result ocr.Result) ocr.Result {
	result.Blocks = append([]ocr.Block(nil), result.Blocks...)
	return result
}

// An immutable capture ID permits a lookup before cropping or hashing. A new
// capture must match the pixel digest and size, even at identical coordinates.
func (c *ocrResultCache) lookupRegion(region ocrRegion, settings ocrWorkerSettings) (ocr.Result, bool) {
	if region.captureID == 0 {
		return ocr.Result{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lookupLocked(ocrCacheKey{region: region, settings: settings}, true)
}

func (c *ocrResultCache) cachedLayout(ctx context.Context, cfg config.Config, crop *image.RGBA, captureID uint64) (ocr.Result, bool) {
	ref := ocrRegion{captureID: captureID, rect: crop.Bounds()}
	settings := workerSettings(cfg)
	native := nativeVisionStrip(ref.rect)
	if result, ok := c.lookupRegion(ref, settings); ok && !native {
		return result, true
	}
	c.mu.Lock()
	possible := false
	for _, entry := range c.entries {
		if entry.key.nativePreview == native && entry.key.size == crop.Bounds().Size() && entry.key.settings == settings {
			possible = true
			break
		}
	}
	c.mu.Unlock()
	if !possible {
		return ocr.Result{}, false
	}
	key, err := regionCacheKey(ctx, cfg, crop)
	if err != nil {
		return ocr.Result{}, false
	}
	key.region = ref
	key.nativePreview = native
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lookupLocked(key, false)
}

// Bound the lifetime even if the app stays idle in the tray. An old timer
// may already be running after Clear, so check each current deadline.
func (c *ocrResultCache) expire() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pruneLocked(time.Now())
}

func (c *ocrResultCache) discardLocked(keep int) {
	for _, e := range c.entries[keep:] {
		e.timer.Stop()
	}
	clear(c.entries[keep:])
	c.entries = c.entries[:keep]
}

func (c *ocrResultCache) pruneLocked(now time.Time) {
	live := c.entries[:0]
	for _, e := range c.entries {
		if now.Before(e.expires) {
			live = append(live, e)
		} else {
			e.timer.Stop()
		}
	}
	clear(c.entries[len(live):])
	c.entries = live
}

func (c *ocrResultCache) lookupLocked(key ocrCacheKey, byRegion bool) (ocr.Result, bool) {
	c.pruneLocked(time.Now())
	for i, e := range c.entries {
		if e.key.nativePreview != key.nativePreview || e.key.settings != key.settings {
			continue
		}
		if byRegion {
			if e.key.region != key.region {
				continue
			}
		} else {
			if e.key.size != key.size || e.key.digest != key.digest {
				continue
			}
			e.key.region = key.region
		}
		copy(c.entries[1:i+1], c.entries[:i])
		c.entries[0] = e
		c.epoch++ // A late extraction cannot displace the selection just reused.
		return cloneOCRResult(e.result), true
	}
	return ocr.Result{}, false
}

func (c *ocrResultCache) Run(ctx context.Context, key ocrCacheKey, extract func() (ocr.Result, error)) (ocr.Result, error) {
	if err := ctx.Err(); err != nil {
		return ocr.Result{}, err
	}
	c.mu.Lock()
	if result, ok := c.lookupLocked(key, false); ok {
		c.mu.Unlock()
		return result, ctx.Err()
	}
	c.epoch++
	epoch := c.epoch
	c.mu.Unlock()
	result, err := extract()
	if err != nil {
		return result, err
	}
	if err := ctx.Err(); err != nil {
		return ocr.Result{}, err
	}
	if len(result.Text) == 0 || len(result.Text) > maxOCRText || len(result.Blocks) > maxOCRBlocks {
		return result, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.epoch == epoch && ctx.Err() == nil {
		c.insertLocked(key, result)
	}
	return result, ctx.Err()
}

func (c *ocrResultCache) insertLocked(key ocrCacheKey, result ocr.Result) {
	// The original single-result budget applies to all entries combined.
	text, blocks := len(result.Text), len(result.Blocks)
	keep := 0
	for _, e := range c.entries {
		text += len(e.result.Text)
		blocks += len(e.result.Blocks)
		if c.single || keep >= maxOCRResults-1 || text > maxOCRText || blocks > maxOCRBlocks {
			break
		}
		keep++
	}
	c.discardLocked(keep)
	c.entries = append(c.entries, ocrCacheEntry{})
	copy(c.entries[1:], c.entries[:keep])
	c.entries[0] = ocrCacheEntry{key: key, result: cloneOCRResult(result), expires: time.Now().Add(ocrReuseWindow)}
	c.entries[0].timer = time.AfterFunc(ocrReuseWindow, c.expire)
}
