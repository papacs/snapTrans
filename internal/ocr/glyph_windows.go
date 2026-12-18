package ocr

import (
	"image"
	"runtime"
	"sync"
	"unsafe"

	"github.com/lxn/win"
)

// Use local fonts only. Cache small masks, never an input image or a GDI handle.
var systemGlyphs = sync.OnceValue(renderSystemGlyphs)

func renderSystemGlyphs() []glyphShape {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dc := win.CreateCompatibleDC(0)
	if dc == 0 {
		return nil
	}
	defer win.DeleteDC(dc)
	const size = 160
	header := win.BITMAPINFOHEADER{BiSize: uint32(unsafe.Sizeof(win.BITMAPINFOHEADER{})), BiWidth: size, BiHeight: -size, BiPlanes: 1, BiBitCount: 32, BiCompression: win.BI_RGB}
	var bits unsafe.Pointer
	bitmap := win.CreateDIBSection(dc, &header, win.DIB_RGB_COLORS, &bits, 0, 0)
	if bitmap == 0 {
		return nil
	}
	defer win.DeleteObject(win.HGDIOBJ(bitmap))
	old := win.SelectObject(dc, win.HGDIOBJ(bitmap))
	if old == 0 || bits == nil {
		return nil
	}
	defer win.SelectObject(dc, old)
	pixels := unsafe.Slice((*byte)(bits), size*size*4)
	mask := image.NewGray(image.Rect(0, 0, size, size))
	win.SetTextColor(dc, 0xffffff)
	win.SetBkMode(dc, win.TRANSPARENT)
	var shapes []glyphShape
	// Compare standalone currency signs against their closest letter shapes
	// too. Full-width yen often falls back to a different Windows typeface.
	const common = "0123456789€£¥$%+SZABOQIlETGLFRCgbsz"
	for _, face := range []struct {
		name, chars string
		height      int32
		standalone  bool
	}{
		{"Segoe UI", common, 100, false},
		{"Arial", common, 100, false},
		{"Microsoft YaHei UI", common, 100, false},
		{"SimSun", "￥ＹY", 100, true},
		{"Arial", "€CE3Y", 128, true},
	} {
		for _, weight := range []int32{win.FW_NORMAL, win.FW_BOLD} {
			f := win.LOGFONT{LfHeight: -face.height, LfWeight: weight, LfQuality: win.ANTIALIASED_QUALITY}
			for i, c := range face.name {
				f.LfFaceName[i] = uint16(c)
			}
			font := win.CreateFontIndirect(&f)
			if font == 0 {
				continue
			}
			prev := win.SelectObject(dc, win.HGDIOBJ(font))
			if prev != 0 {
				// Include confusable letters so ambiguous symbols do not become numbers.
				for _, r := range face.chars {
					clear(pixels)
					ch := uint16(r)
					if !win.TextOut(dc, 8, 0, &ch, 1) || !win.GdiFlush() {
						continue
					}
					for i := range mask.Pix {
						mask.Pix[i] = pixels[4*i] >> 7
					}
					boxes := glyphBoxes(mask)
					if len(boxes) == 1 {
						switch r {
						case '￥':
							r = '¥'
						case 'Ｙ':
							r = 'Y'
						}
						shape := shapeOf(mask, boxes[0], r)
						shape.standalone = face.standalone
						shapes = append(shapes, shape)
					}
				}
				win.SelectObject(dc, prev)
			}
			win.DeleteObject(win.HGDIOBJ(font))
		}
	}
	return shapes
}
