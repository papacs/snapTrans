package ocr

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFieldMaskAndColumnSegmentation(t *testing.T) {
	frame := image.NewRGBA(image.Rect(0, 0, 170, 130))
	crop := frame.SubImage(image.Rect(40, 10, 150, 120)).(*image.RGBA)
	draw.Draw(crop, crop.Rect, image.White, image.Point{}, draw.Src)
	draw.Draw(crop, image.Rect(50, 30, 68, 90), image.Black, image.Point{}, draw.Src)
	draw.Draw(crop, image.Rect(80, 30, 99, 90), image.Black, image.Point{}, draw.Src)
	ctx := context.Background()
	mask := fieldMask(ctx, crop)
	require.NotNil(t, mask)
	require.Equal(t, []image.Rectangle{image.Rect(10, 20, 28, 80), image.Rect(40, 20, 59, 80)}, glyphBoxes(mask))
	require.Nil(t, verifyGlyphField(ctx, crop, Result{}))
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	require.Nil(t, fieldMask(cancelCtx, crop))
	crop.SetRGBA(50, 20, color.RGBA{})
	require.Nil(t, fieldMask(ctx, crop))
	crop.SetRGBA(50, 20, color.RGBA{255, 255, 255, 255})
	crop.SetRGBA(40, 30, color.RGBA{15, 15, 15, 255})
	require.Nil(t, fieldMask(ctx, crop))
}
