package ocr

import (
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Exercise the full worker on locally rendered Windows fonts. Score fields
// separately so a recovered digit cannot mask a lost currency sign.
func TestLocalGlyphQuality(t *testing.T) {
	dir := os.Getenv("SNAPTRANS_GLYPH_DIR")
	if dir == "" {
		t.Skip("render fixtures with scripts/render-ocr-symbols.ps1")
	}
	ctx := context.Background()
	data, err := os.ReadFile(filepath.Join(dir, "lines.txt"))
	require.NoError(t, err)
	labels := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(data), "\r", "")), "\n")
	require.GreaterOrEqual(t, len(labels), 36) // older fixtures omit the final letter controls
	worker := NewRapidOCRWorker(os.Getenv("SNAPTRANS_OCR_EXE"), 15*time.Second)
	defer worker.Close()
	require.NoError(t, worker.Start(ctx))
	require.True(t, worker.usesBundledModels())
	var correct, total [4]int
	normalized := func(s string) string { return strings.ReplaceAll(compactText(s), "￥", "¥") }
	for _, family := range []string{"Segoe UI", "Arial", "Microsoft YaHei UI"} {
		for _, weight := range []string{"Regular", "Bold"} {
			for i, label := range labels {
				name := fmt.Sprintf("%s-%s-%d.png", family, weight, i)
				data, err := os.ReadFile(filepath.Join(dir, name))
				require.NoError(t, err)
				got, err := worker.RunImage(ctx, ImageFromBytes(data))
				require.NoError(t, err)
				if i >= 36 {
					require.NotContains(t, normalized(got.Text), "¥", name)
					require.NotContains(t, got.Text, "€", name)
					continue
				}
				group := 3
				switch {
				case i < 10:
					group = 0
				case i >= 17 && i < 24:
					group = 1
				case i >= 24 && i < 30:
					group = 2
				}
				total[group]++
				if normalized(got.Text) == normalized(label) {
					correct[group]++
					require.Len(t, got.Blocks, 1)
					b := got.Blocks[0]
					require.True(t, b.X >= 0 && b.Y >= 0 && b.Width > 0 && b.Height > 0 && b.X+b.Width <= 1.001 && b.Y+b.Height <= 1.001, name)
				} else {
					t.Logf("miss %s want=%q got=%q", name, label, got.Text)
				}
				if i == 30 || i == 31 || i == 32 {
					require.NotContains(t, got.Text, "€", name)
					require.NotContains(t, got.Text, "£", name)
				}
			}
		}
	}
	t.Logf("checked %d additional currency lookalikes", 6*(len(labels)-36))
	t.Logf("digits, symbols, amounts, controls: %v of %v", correct, total)
	require.GreaterOrEqual(t, correct[0], 58)
	require.GreaterOrEqual(t, correct[1], 30)
	require.GreaterOrEqual(t, correct[2], 34)
}

func TestLocalAmountNeedsExactDigitsAndPrefix(t *testing.T) {
	dir := os.Getenv("SNAPTRANS_GLYPH_DIR")
	if dir == "" {
		t.Skip("render the glyph fixtures")
	}
	for _, i := range []int{26, 30, 31} {
		f, err := os.Open(filepath.Join(dir, fmt.Sprintf("Segoe UI-Regular-%d.png", i)))
		require.NoError(t, err)
		img, err := png.Decode(f)
		f.Close()
		require.NoError(t, err)
		src := image.NewRGBA(img.Bounds())
		draw.Draw(src, src.Rect, img, img.Bounds().Min, draw.Src)
		verify := func(text string) *Result {
			return verifyGlyphField(context.Background(), src, resultFromBlocks([]Block{{Text: text, Width: 1, Height: 1, Confidence: .9}}))
		}
		require.Nil(t, verify("32.18"))
		if i == 26 {
			result := verify("32.16")
			require.NotNil(t, result)
			require.Equal(t, "€32.16", result.Text)
			require.Less(t, result.Blocks[0].X, .1)
		} else {
			require.Nil(t, verify("32.16"))
		}
	}
}

func TestLocalCapitalORequiresZeroReading(t *testing.T) {
	dir := os.Getenv("SNAPTRANS_GLYPH_DIR")
	if dir == "" {
		t.Skip("render the glyph fixtures")
	}
	for _, family := range []string{"Segoe UI", "Arial", "Microsoft YaHei UI"} {
		for _, weight := range []string{"Regular", "Bold"} {
			for _, index := range []int{0, 33} {
				name := fmt.Sprintf("%s-%s-%d.png", family, weight, index)
				f, err := os.Open(filepath.Join(dir, name))
				require.NoError(t, err)
				img, err := png.Decode(f)
				f.Close()
				require.NoError(t, err)
				src := image.NewRGBA(img.Bounds())
				draw.Draw(src, src.Rect, img, img.Bounds().Min, draw.Src)
				verify := func(s string) *Result {
					return verifyGlyphField(context.Background(), src, resultFromBlocks([]Block{{Text: s, Width: 1, Height: 1, Confidence: .95}}))
				}
				got := verify("0")
				require.NotNil(t, got, name)
				if index == 0 {
					require.Equal(t, "0", got.Text, name)
					continue
				}
				require.Equal(t, "O", got.Text, name)
				require.Nil(t, verifyGlyphField(context.Background(), src, Result{}), name)
				require.Nil(t, verify("Q"), name)
				require.Nil(t, verify("00"), name)
			}
		}
	}
}
