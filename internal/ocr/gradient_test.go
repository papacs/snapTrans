package ocr

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"snaptrans/internal/capture"
)

// Construct two dimensional backgrounds from a synthetic browser text mask.
// In particular there is no single flat background colour in a column.
func gradientFixture(mask image.Image, light bool, kind int) *image.RGBA {
	dst := image.NewRGBA(mask.Bounds())
	w, h := dst.Rect.Dx(), dst.Rect.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			base := 172 + x*25/w + y*40/h
			if kind > 0 {
				base += int(13 * math.Sin(float64(x)/20+float64(y)/45))
			}
			if kind > 1 {
				base += int(4 * math.Cos(float64(x)/3-float64(y)/15))
			}
			if kind == 3 {
				base += (x*31 + y*83 + x*y) % 3
			}
			ink := min(225, max(0, 251-int(color.GrayModel.Convert(mask.At(x, y)).(color.Gray).Y)))
			value := base - ink*18/225
			if light {
				value = 255 - value
			}
			if kind >= 4 {
				value += int(6 * math.Sin(float64(y)/float64(kind-2)+float64(x)/45))
				value = min(248, max(0, value))
			}
			v := uint8(value)
			dst.SetRGBA(x, y, color.RGBA{R: v, G: v + 3, B: v + 6, A: 255})
		}
	}
	return dst
}

func TestTextureFilterRejectsUnmarkedRipplesAndCancellation(t *testing.T) {
	frame := image.NewGray(image.Rect(0, 0, 240, 110))
	for y := 0; y < frame.Rect.Dy(); y++ {
		for x := 0; x < frame.Rect.Dx(); x++ {
			value := 110 + 6*math.Sin(float64(y)/2+float64(x)/45) + 4*math.Cos(float64(x)/3)
			frame.SetGray(x, y, color.Gray{Y: uint8(value)})
		}
	}
	before := bytes.Clone(frame.Pix)
	require.False(t, texturedStrokes(context.Background(), frame))
	require.Equal(t, before, frame.Pix)
	require.Nil(t, recoverFaintText(context.Background(), frame, nil))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.False(t, texturedStrokes(ctx, frame))
	require.Equal(t, before, frame.Pix)
}

func TestLocalGradientQuality(t *testing.T) {
	ctx := context.Background()
	dir := os.Getenv("SNAPTRANS_QUALITY_DIR")
	if dir == "" {
		t.Skip("render the synthetic browser samples first")
	}
	data, err := os.ReadFile(filepath.Join(dir, "schedule.png"))
	require.NoError(t, err)
	mask, err := png.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	expected := []string{"Customer ID 30718", "会议时间 09:45", "Train ticket 8165", "余额 69.80 元", "Check payment status"}
	w := NewRapidOCRWorker(os.Getenv("SNAPTRANS_OCR_EXE"), 15*time.Second)
	defer w.Close()
	for _, light := range []bool{false, true} {
		for k := 0; k < 9; k++ {
			src := gradientFixture(mask, light, k)
			raw, err := capture.EncodeOCRPNG(ctx, src)
			require.NoError(t, err)
			in := ImageFromBytes(raw)
			before, err := w.runCommand(ctx, in.command)
			require.NoError(t, err)
			got, err := w.RunImage(ctx, in)
			require.NoError(t, err)
			initial, final := matchingLines(expected, before), matchingLines(expected, got)
			t.Logf("gradient=%d light=%t before=%d after=%d", k, light, initial, final)
			require.GreaterOrEqual(t, final, initial)
			require.Len(t, got.Blocks, len(expected))
			for i, b := range got.Blocks {
				require.InDelta(t, 22+i*29, (b.Y+b.Height/2)*float64(src.Rect.Dy()), 9)
			}
			require.Equal(t, 5, final)
		}
	}
}
