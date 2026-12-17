package ocr

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSpreadsheetOnlyRemovesRepeatedCorners(t *testing.T) {
	ctx := context.Background()
	frame := image.NewRGBA(image.Rect(-60, -100, 100, 100))
	src := frame.SubImage(image.Rect(-50, -50, 50, 50)).(*image.RGBA)
	green := color.RGBA{0, 128, 0, 255}
	corner := func(x, y, size int) {
		for i := 0; i < size; i++ {
			for j := 0; j < size-i; j++ {
				src.SetRGBA(x+j, y+i, green)
			}
		}
	}
	draw.Draw(src, src.Rect, image.White, image.Point{}, draw.Src)
	corner(10, -45, 5)
	corner(10, -21, 5)
	corner(11, 3, 5)
	require.Nil(t, spreadsheetText(ctx, src))
	corner(10, 3, 5)
	require.Nil(t, spreadsheetText(ctx, src), "an extra green pixel breaks the shape")
	draw.Draw(src, image.Rect(10, 3, 16, 9), image.White, image.Point{}, draw.Src)
	corner(10, 3, 5)
	src.SetRGBA(19, -45, green)
	original := slices.Clone(frame.Pix)
	clean := spreadsheetText(ctx, src)
	require.NotNil(t, clean)
	require.Equal(t, src.Rect, clean.Rect)
	require.Equal(t, green, clean.RGBAAt(19, -45))
	for _, y := range []int{-45, -21, 3} {
		require.Equal(t, color.RGBA{255, 255, 255, 255}, clean.RGBAAt(10, y))
	}
	require.Equal(t, original, frame.Pix)
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	require.Nil(t, spreadsheetText(cancelCtx, src))
	src.SetRGBA(40, 30, color.RGBA{})
	require.Nil(t, spreadsheetText(ctx, src))
	draw.Draw(src, src.Rect, image.White, image.Point{}, draw.Src)
	for _, y := range []int{-45, -28, -11} {
		corner(10, y, 5)
	}
	got := spreadsheetText(ctx, src)
	require.NotNil(t, got)
	require.Equal(t, image.Rect(0, 0, 200, 200), got.Rect)
	in := ImageFromCrop(nil, src)
	prepared := prepareCrop(ctx, &in)
	require.NotNil(t, prepared)
	require.False(t, prepared.subpixel)
	require.Equal(t, src.Rect, prepared.region)
	require.Equal(t, 200, prepared.command.width)
}

func TestLocalExcelQuality(t *testing.T) {
	dir := os.Getenv("SNAPTRANS_EXCEL_DIR")
	if dir == "" {
		t.Skip("run scripts/render-ocr-excel.ps1 with desktop Excel")
	}
	data, err := os.ReadFile(filepath.Join(dir, "cells.txt"))
	require.NoError(t, err)
	want := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(data), "\r", "")), "\n")
	require.Len(t, want, 18)
	ctx := context.Background()
	w := NewRapidOCRWorker(os.Getenv("SNAPTRANS_OCR_EXE"), 15*time.Second)
	defer w.Close()
	require.NoError(t, w.Start(ctx))
	require.True(t, w.usesBundledModels())
	total, fields, boxes := 0, 0, 0
	for _, style := range []string{"plain", "banded", "dark"} {
		for _, zoom := range []int{70, 85, 100, 125} {
			name := fmt.Sprintf("%s-%d", style, zoom)
			raw, err := os.ReadFile(filepath.Join(dir, name+".png"))
			require.NoError(t, err)
			result, err := w.RunImage(ctx, ImageFromBytes(raw))
			require.NoError(t, err)
			var cells [18][]string
			for _, b := range result.Blocks {
				col, row := int((b.X+b.Width/2)*3), int((b.Y+b.Height/2)*6)
				require.True(t, col >= 0 && col < 3 && row >= 0 && row < 6, name)
				cells[row*3+col] = append(cells[row*3+col], compactText(b.Text))
			}
			correct := 0
			for i, cell := range cells {
				if len(cell) == 1 {
					boxes++
				}
				if len(cell) == 1 && cell[0] == compactText(want[i]) {
					correct++
					if i >= 3 && i%3 != 0 {
						fields++
					}
				} else {
					t.Logf("miss %s cell %d want=%q got=%q", name, i, want[i], cell)
				}
			}
			total += correct
			t.Logf("%s exact cells %d/18 boxes %d", name, correct, len(result.Blocks))
		}
	}
	t.Logf("Excel exact cells %d/216 identifiers and amounts %d/120 single boxes %d/216", total, fields, boxes)
	require.Equal(t, 216, boxes)
	require.GreaterOrEqual(t, total, 212)
	require.GreaterOrEqual(t, fields, 118)
}

func TestSheetSubpixelSamplingRequiresRGBAndMarkedRows(t *testing.T) {
	ctx := context.Background()
	src := image.NewRGBA(image.Rect(-20, 50, 80, 90))
	paint := func(a, b color.RGBA) {
		draw.Draw(src, src.Rect, image.White, image.Point{}, draw.Src)
		for y := 50; y < 90; y++ {
			for x := -20; x < 78; x += 4 {
				src.SetRGBA(x, y, a)
				src.SetRGBA(x+1, y, b)
			}
		}
	}
	a, b := color.RGBA{255, 140, 50, 255}, color.RGBA{50, 140, 255, 255}
	paint(a, b)
	dst := image.NewRGBA(image.Rect(0, 0, 200, 80))
	draw.Draw(dst, dst.Rect, image.White, image.Point{}, draw.Src)
	rows := map[int]int{60: 17}
	restoreSheetRows(ctx, src, dst, rows)
	require.Equal(t, byte(226), dst.RGBAAt(0, 20).R)
	require.Equal(t, byte(72), dst.RGBAAt(1, 21).R)
	require.Equal(t, byte(255), dst.RGBAAt(0, 19).R)
	require.Equal(t, byte(255), dst.RGBAAt(1, 54).R)
	paint(b, a)
	draw.Draw(dst, dst.Rect, image.White, image.Point{}, draw.Src)
	before := slices.Clone(dst.Pix)
	restoreSheetRows(ctx, src, dst, rows)
	require.Equal(t, before, dst.Pix)
}
