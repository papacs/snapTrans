package ocr

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/capture"
)

func TestSparseFramePreparationIgnoresPNGCompression(t *testing.T) {
	ctx := context.Background()
	src := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	draw.Draw(src, src.Rect, image.White, image.Point{}, draw.Src)
	draw.Draw(src, image.Rect(520, 280, 710, 491), image.Black, image.Point{}, draw.Src)
	full, err := capture.EncodePNGBytes(src)
	require.NoError(t, err)
	require.Greater(t, len(full), 1<<20)
	small, err := capture.EncodeOCRPNG(ctx, src)
	require.NoError(t, err)
	require.Less(t, len(small), 1<<20)
	reference := ImageFromCrop(small, src)
	want := prepareCrop(ctx, &reference)
	require.NotNil(t, want)
	for _, png := range [][]byte{full, small} {
		input := ImageFromBytes(png)
		got := prepareCrop(ctx, &input)
		require.NotNil(t, got)
		require.Equal(t, want.region, got.region)
		require.Equal(t, want.command, got.command)
	}
}

func TestContentBoundsPreserveEveryMarkAndRestoreCoordinates(t *testing.T) {
	ctx := context.Background()
	frame := image.NewRGBA(image.Rect(-200, -50, 1600, 1050))
	r := image.Rect(-100, 20, 1180, 980)
	src := frame.SubImage(r).(*image.RGBA)
	draw.Draw(src, r, image.White, image.Point{}, draw.Src)
	require.Equal(t, r, contentBounds(ctx, src))
	// Nonzero origin and a larger stride must not include neighbouring pixels.
	ink := image.Rect(115, 214, 402, 470)
	draw.Draw(src, ink, image.Black, image.Point{}, draw.Src)
	src.SetRGBA(536, 491, color.RGBA{254, 255, 255, 255})
	original := slices.Clone(frame.Pix)
	region := contentBounds(ctx, src)
	require.True(t, ink.In(region))
	require.True(t, image.Pt(536, 491).In(region))
	require.True(t, region.In(r))
	require.Less(t, region.Dx()*region.Dy(), r.Dx()*r.Dy()/2)
	p := preparedCrop{source: r, region: region}
	result := p.restore(Result{Blocks: []Block{{
		X:      float64(ink.Min.X-region.Min.X) / float64(region.Dx()),
		Y:      float64(ink.Min.Y-region.Min.Y) / float64(region.Dy()),
		Width:  float64(ink.Dx()) / float64(region.Dx()),
		Height: float64(ink.Dy()) / float64(region.Dy()),
	}}})
	b := result.Blocks[0]
	require.InDelta(t, ink.Min.X, b.X*float64(r.Dx())+float64(r.Min.X), 1e-8)
	require.InDelta(t, ink.Min.Y, b.Y*float64(r.Dy())+float64(r.Min.Y), 1e-8)
	require.InDelta(t, ink.Dx(), b.Width*float64(r.Dx()), 1e-8)
	require.InDelta(t, ink.Dy(), b.Height*float64(r.Dy()), 1e-8)
	require.True(t, slices.Equal(original, frame.Pix))
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	require.Equal(t, r, contentBounds(canceled, src))
	src.SetRGBA(r.Min.X+1, r.Min.Y, color.RGBA{A: 255})
	src.SetRGBA(r.Max.X-1, r.Max.Y-1, color.RGBA{A: 255})
	require.Equal(t, r, contentBounds(ctx, src))
}

func TestSubpixelTenPixelRowsRequireFaintMultilineText(t *testing.T) {
	ctx := context.Background()
	src := image.NewRGBA(image.Rect(0, 0, 80, 56))
	paint := func(lines, height int, contrast uint8) {
		draw.Draw(src, src.Rect, image.White, image.Point{}, draw.Src)
		a, b := uint8(255)-contrast, uint8(255)-contrast/2
		for i := 0; i < lines; i++ {
			for y := 4 + 16*i; y < 4+16*i+height; y++ {
				for x := 8; x < 72; x += 4 {
					src.SetRGBA(x, y, color.RGBA{255, b, a, 255})
					src.SetRGBA(x+1, y, color.RGBA{a, b, 255, 255})
				}
			}
		}
	}
	paint(3, 10, 48)
	got := expandSubpixels(ctx, src)
	require.NotNil(t, got)
	require.Equal(t, image.Pt(240, 168), got.Bounds().Size())
	for _, tc := range []struct {
		lines, height int
		contrast      uint8
	}{
		{2, 10, 48}, {3, 11, 48}, {3, 10, 120}, {3, 10, 16},
	} {
		paint(tc.lines, tc.height, tc.contrast)
		require.Nil(t, expandSubpixels(ctx, src), "%+v", tc)
	}
}

func TestExpandOnlyTinyRGBSubpixels(t *testing.T) {
	ctx := context.Background()
	frame := image.NewRGBA(image.Rect(0, 0, 100, 42))
	crop := frame.SubImage(image.Rect(20, 4, 80, 32)).(*image.RGBA)
	paint := func(h int, first, last color.RGBA) {
		draw.Draw(crop, crop.Rect, image.White, image.Point{}, draw.Src)
		for y := 10; y < 10+h; y++ {
			for x := 25; x < 70; x += 4 {
				crop.SetRGBA(x, y, first)
				crop.SetRGBA(x+1, y, last)
			}
		}
	}
	a, b := color.RGBA{255, 140, 50, 255}, color.RGBA{50, 140, 255, 255}
	paint(8, a, b)
	before := slices.Clone(frame.Pix)
	expanded := expandSubpixels(ctx, crop)
	require.NotNil(t, expanded)
	require.Equal(t, image.Rect(0, 0, 180, 84), expanded.Rect)
	require.Equal(t, uint8(255), expanded.RGBAAt(15, 19).R)
	require.Equal(t, uint8(0), expanded.RGBAAt(17, 19).R)
	require.Equal(t, before, frame.Pix)
	paint(6, a, b)
	require.Equal(t, 84, expandSubpixels(ctx, crop).Rect.Dy(), "isolated short row")
	draw.Draw(crop, image.Rect(20, 26, 80, 32), crop, image.Pt(20, 10), draw.Src)
	require.Equal(t, image.Rect(0, 0, 180, 112), expandSubpixels(ctx, crop).Rect, "two short rows, including bottom edge")
	paint(8, b, a)
	require.Nil(t, expandSubpixels(ctx, crop), "reverse channel order")
	paint(10, a, b)
	require.Nil(t, expandSubpixels(ctx, crop), "larger text")
	paint(9, a, b)
	require.Nil(t, expandSubpixels(ctx, crop), "isolated nine-pixel line")
	draw.Draw(crop, image.Rect(20, 4, 80, 9), crop, image.Pt(20, 10), draw.Src)
	draw.Draw(crop, image.Rect(20, 20, 80, 27), crop, image.Pt(20, 10), draw.Src)
	require.Equal(t, image.Rect(0, 0, 180, 112), expandSubpixels(ctx, crop).Rect, "one descender among small lines")
	draw.Draw(crop, image.Rect(20, 20, 80, 29), crop, image.Pt(20, 10), draw.Src)
	require.Nil(t, expandSubpixels(ctx, crop), "predominantly taller text")
	gray := color.RGBA{120, 120, 120, 255}
	paint(7, gray, gray)
	require.Nil(t, expandSubpixels(ctx, crop), "grayscale")
	paint(8, a, b)
	crop.SetRGBA(21, 4, color.RGBA{})
	require.Nil(t, expandSubpixels(ctx, crop), "transparency")
}

func TestRecoverRowsKeepsDisputedNumber(t *testing.T) {
	row := func(text string, y float64) Block {
		return Block{X: .1, Y: y, Width: .5, Height: .1, Text: text, Confidence: .95}
	}
	old := Result{Text: "12.50", Blocks: []Block{row("12.50", .4)}}
	more := Result{Blocks: []Block{row("Total", .2), row("112.50", .4), row("Paid", .6)}}
	got := recoverMissingRows(old, more, nil)
	require.Equal(t, "Total\n12.50\nPaid", got.Text)
	require.Equal(t, old.Blocks[0], got.Blocks[1])
	more.Blocks[1].Y = .1
	require.Equal(t, old, recoverMissingRows(old, more, nil))
	more.Blocks[1].Y = .4
	more.Blocks[1].Text = "19.50"
	require.Equal(t, old, recoverMissingRows(old, more, nil))
}

func TestClippedIDRequiresExtraInkAndAnUnchangedPrefix(t *testing.T) {
	mask := image.NewRGBA(image.Rect(10, 10, 210, 110))
	draw.Draw(mask, mask.Rect, image.White, image.Point{}, draw.Src)
	old := Block{Text: "Customer ID 3071", Confidence: .91, X: .1, Y: .1, Width: .4, Height: .14}
	next := Block{Text: "Customer ID 30718", Confidence: .96, X: .07, Y: .1, Width: .465, Height: .14}
	require.False(t, clippedIdentifier(mask, old, next), "empty margin")
	draw.Draw(mask, image.Rect(110, 23, 115, 31), image.Black, image.Point{}, draw.Src)
	require.True(t, clippedIdentifier(mask, old, next))
	for _, text := range []string{"Customer ID 30728", "Customer ID 307189", "Customer ID 13071", "Customer ID 3071.8"} {
		candidate := next
		candidate.Text = text
		require.False(t, clippedIdentifier(mask, old, candidate))
	}
	for _, text := range []string{"Subtotal 3071", "3071", "USD 30.71", "Due 2027-03-2"} {
		a, b := old, next
		a.Text, b.Text = text, text+"8"
		require.False(t, clippedIdentifier(mask, a, b))
	}
	revised := next
	revised.Confidence = .90
	require.False(t, clippedIdentifier(mask, old, revised))
	draw.Draw(mask, image.Rect(109, 20, 113, 34), image.Black, image.Point{}, draw.Src)
	require.False(t, clippedIdentifier(mask, old, next), "grid rule")
}

func TestGradientRejectsNoiseAndBlankBackground(t *testing.T) {
	ctx := context.Background()
	frame := image.NewGray(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			frame.SetGray(x, y, color.Gray{Y: uint8(100 + y/2 + x/8)})
		}
	}
	require.Nil(t, recoverFaintText(ctx, frame, nil))
	for i := range frame.Pix {
		frame.Pix[i] = uint8(110 + (i*71+i/31)%53)
	}
	require.Nil(t, recoverFaintText(ctx, frame, nil))
}

func TestVerifySubpixelLabelsRequiresSameNumberAndPosition(t *testing.T) {
	line := Block{Text: "候车宝 124", Confidence: .88, X: .2, Y: .4, Width: .3, Height: .1}
	first := Result{Text: line.Text, Blocks: []Block{line}}
	require.True(t, hasUncertainLabel(first))
	check := func(text string, confidence, y float64) Result {
		candidate := line
		candidate.Text, candidate.Confidence, candidate.Y = text, confidence, y
		return verifySubpixelLabels(first, Result{Blocks: []Block{candidate}})
	}
	got := check("候车室124", .95, .41)
	require.Equal(t, "候车室124", got.Text)
	require.Equal(t, line.Y, got.Blocks[0].Y)
	require.Equal(t, line, first.Blocks[0])
	require.Equal(t, first, check("候车室 123", .99, .4))
	require.Equal(t, first, check("候车室 124", .99, .6))
	require.Equal(t, first, check("候车室 124", .85, .4))
	require.Equal(t, first, check("售票处 124", .99, .4))
	for _, text := range []string{"USD 12.50", "金额 15.80", "A456", "车次 G888", "124", "取件时间 09:15"} {
		label, _ := numberedLabel(text)
		require.Empty(t, label)
	}
}

func TestPreparedSelectionOnlyEncodesFallbackOnDemand(t *testing.T) {
	ctx := context.Background()
	frame := image.NewRGBA(image.Rect(0, 0, 1400, 960))
	draw.Draw(frame, frame.Rect, image.White, image.Point{}, draw.Src)
	draw.Draw(frame, image.Rect(200, 250, 410, 450), image.Black, image.Point{}, draw.Src)
	crop := frame.SubImage(image.Rect(100, 50, 1280, 890)).(*image.RGBA)
	input := ImageFromSelection(ctx, crop, crop)
	encode := input.encode
	calls := 0
	input.encode = func() ([]byte, error) { calls++; return encode() }
	small := prepareCrop(ctx, &input)
	require.NotNil(t, small)
	require.Zero(t, calls)
	require.Less(t, small.command.width, crop.Rect.Dx())
	// A weak first read must still receive the complete original selection.
	fallback, err := input.bytes()
	require.NoError(t, err)
	expected, err := capture.EncodeOCRPNG(ctx, crop)
	require.NoError(t, err)
	require.Equal(t, expected, fallback)
	again, err := input.bytes()
	require.NoError(t, err)
	require.Same(t, &fallback[0], &again[0])
}

func TestSelectionFallbackUsesScaledPixelsAndHonorsCancellation(t *testing.T) {
	native := image.NewRGBA(image.Rect(0, 0, 125, 28))
	scaled := capture.CropForOCR(native, native.Rect)
	input := ImageFromSelection(context.Background(), native, scaled)
	cmd, err := input.command()
	require.NoError(t, err)
	require.Equal(t, scaled.Rect.Size(), image.Pt(cmd.width, cmd.height))
	require.Same(t, native, input.crop)
	ctx, cancel := context.WithCancel(context.Background())
	canceled := ImageFromSelection(ctx, native, scaled)
	cancel()
	_, err = canceled.command()
	require.ErrorIs(t, err, context.Canceled)
}
