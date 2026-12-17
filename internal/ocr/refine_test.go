package ocr

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func refinementFixture(t *testing.T, w, h int, faint bool) ImageInput {
	t.Helper()
	frame := image.NewGray(image.Rect(0, 0, w, h))
	for i := range frame.Pix {
		frame.Pix[i] = 254
	}
	if faint {
		for y := 5; y < 11; y++ {
			for x := 2; x < 22; x += 2 {
				frame.SetGray(x, y, color.Gray{Y: 244})
			}
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, frame))
	return ImageFromBytes(buf.Bytes())
}

func TestRefinementPreservesCoordinatesAndHonorsCancellation(t *testing.T) {
	input := refinementFixture(t, 201, 101, true)
	weak := Result{Text: "x", Blocks: []Block{{Text: "x", Confidence: .4, Width: .3, Height: .1}}}
	good := Result{Text: "Order", Blocks: []Block{{Text: "Order", Confidence: .95, Width: .3, Height: .1}}}
	calls := 0
	read := func(pass context.Context, in ImageInput) (Result, error) {
		calls++
		deadline, ok := pass.Deadline()
		require.True(t, ok)
		require.LessOrEqual(t, time.Until(deadline), 1500*time.Millisecond)
		img, err := png.Decode(bytes.NewReader(in.encoded))
		require.NoError(t, err)
		require.Equal(t, image.Rect(0, 0, 402, 202), img.Bounds())
		require.Equal(t, img.At(4, 12), img.At(5, 12))
		require.NotEqual(t, img.At(4, 12), img.At(6, 12))
		return good, nil
	}
	got, err := refineRecognition(context.Background(), input, weak, read)
	require.NoError(t, err)
	require.Equal(t, good, got)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	got, err = refineRecognition(ctx, input, weak, read)
	require.NoError(t, err)
	require.Equal(t, weak, got)
	require.Equal(t, 1, calls)

	got, err = refineRecognition(context.Background(), input, weak, func(context.Context, ImageInput) (Result, error) {
		return Result{}, errors.New("optional read failed")
	})
	require.NoError(t, err)
	require.Equal(t, weak, got)
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	got, err = refineRecognition(ctx, input, weak, func(context.Context, ImageInput) (Result, error) {
		cancel()
		return good, nil
	})
	require.ErrorIs(t, err, context.Canceled)
	require.Empty(t, got)
}

func TestRefinementSkipsBlankUnscoredAndLargeInputs(t *testing.T) {
	ctx := context.Background()
	weak := Result{Blocks: []Block{{Confidence: .3}}}
	faint := refinementFixture(t, 200, 100, true)
	require.NotNil(t, refinementImage(ctx, faint, Result{}))
	require.Nil(t, refinementImage(ctx, refinementFixture(t, 200, 100, false), Result{}))
	require.Nil(t, refinementImage(ctx, faint, Result{Text: "custom without boxes"}))
	require.Nil(t, refinementImage(ctx, faint, Result{Blocks: []Block{{Text: "no score"}}}))
	require.Nil(t, refinementImage(ctx, refinementFixture(t, 641, 100, true), weak))
	require.Nil(t, refinementImage(ctx, refinementFixture(t, 600, 500, true), weak))
	require.Nil(t, refinementImage(ctx, ImageFromBytes([]byte("invalid")), weak))
	require.Nil(t, refinementImage(ctx, ImageFromDataURL("bad base64"), weak))
	covered := Result{Blocks: []Block{
		{X: 0, Y: .04, Width: .2, Height: .08, Confidence: .92},
		{X: 0, Y: .4, Width: .2, Height: .08, Confidence: .95},
	}}
	require.Nil(t, refinementImage(ctx, faint, covered))
	covered.Blocks[0].X = .7
	require.NotNil(t, refinementImage(ctx, faint, covered))
}

func TestRefinementProtectsReliableTextNumbersAndPlacement(t *testing.T) {
	row := func(text string, y, score float64) Block {
		return Block{Text: text, X: .05, Y: y, Width: .4, Height: .1, Confidence: score}
	}
	old := Result{Blocks: []Block{row("Order", .1, .94), row("Total", .3, .96)}}
	require.False(t, preferRefinement(old, old))
	require.True(t, preferRefinement(old, Result{Blocks: []Block{row("Order number", .1, .93), row("Total amount", .3, .91)}}))
	require.False(t, preferRefinement(old, Result{Blocks: []Block{row("Order number", .3, .98), row("Total amount", .1, .98)}}))
	require.False(t, preferRefinement(old, Result{Blocks: []Block{row("Order number", .1, .97), row("Tax", .3, .97)}}))
	weak := Result{Blocks: []Block{row("err", .1, .3), row("12.50", .3, .91)}}
	confident := Result{Blocks: []Block{row("Total", .1, .95), row("12.50", .3, .99)}}
	require.False(t, preferRefinement(confident, Result{Blocks: []Block{row("Total amount", .1, .95), row("112.50", .3, .99)}}))
	require.False(t, preferRefinement(weak, Result{Blocks: []Block{row("Total", .1, .95)}}))
	require.False(t, preferRefinement(weak, Result{Blocks: []Block{row("Total", .1, .95), row("112.50", .3, .99)}}))
	require.False(t, preferRefinement(weak, Result{Blocks: []Block{row("Total", .1, .4), row("12.50", .3, .99)}}))
	require.True(t, preferRefinement(weak, Result{Blocks: []Block{row("Total", .1, .95), row("12.50", .3, .99)}}))
	clipped := Result{Blocks: []Block{row("Delivery date 20", .1, .9)}}
	complete := Result{Blocks: []Block{row("Delivery date 2026-12-17", .1, .96)}}
	require.False(t, preferRefinement(clipped, complete))
	complete.Blocks[0].Width = .65
	require.True(t, preferRefinement(clipped, complete))
	leading := Result{Blocks: []Block{row("rain ticket 8165", .1, .90)}}
	withLetter := Result{Blocks: []Block{row("Train ticket 8165", .1, .96)}}
	withLetter.Blocks[0].Width = .44
	require.False(t, preferRefinement(leading, withLetter), "no new area on the left")
	withLetter.Blocks[0].X = .01
	require.True(t, preferRefinement(leading, withLetter))
	withLetter.Blocks[0].Text = "Train ticket 8166"
	require.False(t, preferRefinement(leading, withLetter))
	leading.Blocks[0].Text = "A1234"
	withLetter.Blocks[0].Text = "BA1234"
	require.False(t, preferRefinement(leading, withLetter), "do not extend codes")
	require.False(t, preferRefinement(Result{Blocks: []Block{row("USD 12.50", .1, .98)}},
		Result{Blocks: []Block{row("USD 12.500", .1, .99)}}))
}

func TestWeakPageKeepsDisputedFieldsAndRecoversOtherLines(t *testing.T) {
	input := refinementFixture(t, 220, 120, true)
	row := func(text string, y, score float64) Block {
		return Block{Text: text, X: .1, Y: y, Width: .45, Height: .1, Confidence: score}
	}
	for _, pair := range [][2]string{
		{"Subtotal 83.75", "subtotal 83.79"}, {"12.50", "112.50"},
		{"Due 2026-12-17", "Due 2026-12-11"}, {"ID AB-00317", "ID AB-00371"},
		{"Time 12:30", "Time 12:38"}, {"-15.00", "15.00"},
	} {
		old := resultFromBlocks([]Block{row("err", .1, .36), row(pair[0], .4, .84)})
		newer := resultFromBlocks([]Block{row("Title", .1, .98), row(pair[1], .4, .96), row("Paid", .6, .94)})
		got, err := refineRecognition(context.Background(), input, old, func(context.Context, ImageInput) (Result, error) {
			return newer, nil
		})
		require.NoError(t, err)
		require.Equal(t, "Title\n"+pair[0]+"\nPaid", got.Text)
		require.Equal(t, pair[1], newer.Blocks[1].Text)
		old.Blocks[1].Confidence = .4
		require.Equal(t, newer, keepDisputedFields(old, newer))
		old.Blocks[1].Confidence = .84
		newer.Blocks[1].Y = .25
		require.Equal(t, newer, keepDisputedFields(old, newer))
	}
}

func TestFractionRetryNeedsMatchingPrefixConfidenceAndPosition(t *testing.T) {
	input := refinementFixture(t, 220, 120, false)
	line := Block{Text: "Total USD 146.9(", Confidence: .94, X: .1, Y: .3, Width: .5, Height: .1}
	old := resultFromBlocks([]Block{line})
	check := func(text string, score, y float64) Result {
		t.Helper()
		retry := line
		retry.Text, retry.Confidence, retry.Y = text, score, y
		got, err := refineRecognition(context.Background(), input, old, func(context.Context, ImageInput) (Result, error) {
			return resultFromBlocks([]Block{retry}), nil
		})
		require.NoError(t, err)
		return got
	}
	got := check("Total USD 146.90", .95, .31)
	require.Equal(t, "Total USD 146.90", got.Text)
	require.Equal(t, line.Y, got.Blocks[0].Y)
	require.Equal(t, old, check("Total USD 146.80", .99, .3))
	require.Equal(t, old, check("Total USD 146.90", .93, .3))
	require.Equal(t, old, check("Total USD 146.90", .96, .5))
	require.Equal(t, old, check("Total USD 146.900", .99, .3))
	require.Nil(t, refinementImage(context.Background(), input, got))
}

func TestPriceSuffixRequiresCurrencyAndAConfidentSecondReading(t *testing.T) {
	old := Block{Text: "Paid GBP 315.6S", Confidence: .94, X: .1, Y: .3, Width: .5, Height: .1}
	first := resultFromBlocks([]Block{old})
	require.True(t, suspectFraction(old))
	for _, text := range []string{"315.6S", "Wait 10.5s", "Paid GBP 315.65", "SKU-0013S"} {
		require.False(t, suspectFraction(Block{Text: text, Confidence: .9}))
	}
	next := old
	next.Text = "Paid GBP 315.65"
	next.Confidence = .90
	require.Equal(t, first, verifyFractions(first, resultFromBlocks([]Block{next})))
	next.Confidence = .98
	require.Equal(t, next.Text, verifyFractions(first, resultFromBlocks([]Block{next})).Text)
	next.Text = "Paid GBP 315.85"
	require.Equal(t, first, verifyFractions(first, resultFromBlocks([]Block{next})))
}

func TestCurrencyRetryRequiresUnchangedAmountAndLabel(t *testing.T) {
	line := Block{Text: "Total U5D 146.90", Confidence: .93, X: .1, Y: .3, Width: .5, Height: .1}
	first := resultFromBlocks([]Block{line})
	require.True(t, hasUncertainLabel(first))
	check := func(text string, score float64) Result {
		other := line
		other.Text, other.Confidence = text, score
		return verifySubpixelLabels(first, resultFromBlocks([]Block{other}))
	}
	verified := check("Total USD 146.90", .98)
	require.Equal(t, "Total USD 146.90", verified.Text)
	require.False(t, hasUncertainLabel(verified))
	require.Equal(t, first, check("Total USD 146.90", .95))
	require.Equal(t, first, check("Total USD 146.99", .98))
	require.Equal(t, first, check("Total UAD 146.90", .98))
	require.Equal(t, first, check("Paid USD 146.90", .98))
	require.False(t, suspectCurrency.MatchString("Invoice AC-00628"))
	require.False(t, suspectCurrency.MatchString("Total USD 146.90"))
}

func TestTinyTextCorrectionsRequireOneLetterInOneWord(t *testing.T) {
	for _, pair := range [][2]string{
		{"Service ficket 56382", "Service ticket 56382"},
		{"shipping detals", "shipping details"}, {"plan", "plane"}, {"刊款方式", "付款方式"},
	} {
		require.True(t, oneLetterChange(pair[0], pair[1]), pair)
	}
	for _, pair := range [][2]string{
		{"ticket 56382", "ticket 56383"}, {"code TXLT82", "code TXIT82"},
		{"Total 12.50", "Total 1250"}, {"Total", "Total."}, {"unit", "unit price"},
		{"unit", "unit"}, {"unit", "uni"}, {"unit", "unit1"}, {"net", "new"},
		{"Test pill", "Text bill"}, {"Total", "Model"}, {"", "A"},
	} {
		require.False(t, oneLetterChange(pair[0], pair[1]), pair)
	}
}

func TestTinyTextRetryOnlyCorrectsTighterLineInPlace(t *testing.T) {
	ctx := context.Background()
	input := refinementFixture(t, 200, 100, false)
	first := Result{Text: "Title\nService ficket 56382\n12.50", Blocks: []Block{
		{X: .1, Y: .1, Width: .35, Height: .14, Text: "Title", Confidence: .96},
		{X: .1, Y: .4, Width: .7, Height: .2, Text: "Service ficket 56382", Confidence: .91},
		{X: .1, Y: .7, Width: .3, Height: .15, Text: "12.50", Confidence: .98},
	}}
	second := Result{Blocks: []Block{
		{Text: "Wrong header"},
		{X: 22.0 / 204, Y: 45.0 / 104, Width: 140.0 / 204, Height: 14.0 / 104, Text: "Service ticket 56382", Confidence: .96},
		{Text: "112.50"},
	}}
	calls := 0
	got, err := refineRecognition(ctx, input, first, func(_ context.Context, in ImageInput) (Result, error) {
		calls++
		w, h := imageDimensions(in.encoded)
		require.Equal(t, 204, w)
		require.Equal(t, 104, h)
		return second, nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Equal(t, "Title\nService ticket 56382\n12.50", got.Text)
	require.Equal(t, "Service ficket 56382", first.Blocks[1].Text)
	expected := slices.Clone(first.Blocks)
	expected[1].Text, expected[1].Confidence = "Service ticket 56382", .96
	require.Equal(t, expected, got.Blocks)
	bounds := image.Rect(0, 0, 204, 104)
	for _, change := range []func(*Block){
		func(b *Block) { b.Y = .7 }, func(b *Block) { b.Width = .5 },
		func(b *Block) { b.Height = .2 }, func(b *Block) { b.Confidence = .92 },
		func(b *Block) { b.Text = "Service ticket 56383" },
	} {
		other := Result{Blocks: slices.Clone(second.Blocks)}
		change(&other.Blocks[1])
		require.Equal(t, first, correctTallLine(first, other, bounds))
	}
	require.Equal(t, first, correctTallLine(first, Result{}, bounds))
	require.False(t, hasTallLine(first.Blocks, 300))
	require.False(t, hasTallLine(first.Blocks[:2], 100))
	first.Blocks[1].Y = .1
	require.False(t, hasTallLine(first.Blocks, 100))
}
