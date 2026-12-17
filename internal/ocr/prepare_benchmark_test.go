package ocr

import (
	"context"
	"image"
	"image/draw"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/capture"
)

func BenchmarkVerifyStockCache(b *testing.B) {
	exe := os.Getenv("SNAPTRANS_OCR_EXE")
	if exe == "" {
		b.Skip("set SNAPTRANS_OCR_EXE to the bundled engine")
	}
	cache := b.TempDir()
	check := func() {
		cmd := exec.Command(exe, "--ensureAscii=1")
		applied, err := applyOCRRuntimeProfile(cmd, cache, stockOCRRuntimeProfile)
		require.NoError(b, err)
		require.True(b, applied)
	}
	check()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		check()
	}
}

func BenchmarkSparseSelectionPNG(b *testing.B) {
	ctx := context.Background()
	frame := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	draw.Draw(frame, frame.Rect, image.White, image.Point{}, draw.Src)
	draw.Draw(frame, image.Rect(250, 100, 580, 420), image.Black, image.Point{}, draw.Src)
	for _, name := range []string{"Eager", "OnDemand"} {
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var in ImageInput
				if name == "Eager" {
					data, err := capture.EncodeOCRPNG(ctx, frame)
					require.NoError(b, err)
					in = ImageFromCrop(data, frame)
				} else {
					in = ImageFromSelection(ctx, frame, frame)
				}
				if prepareCrop(ctx, &in) == nil {
					b.Fatal("expected a smaller selection")
				}
			}
		})
	}
}
