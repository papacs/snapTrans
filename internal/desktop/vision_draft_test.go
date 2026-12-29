package desktop

import (
	"context"
	"image"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/ocr"
	"snaptrans/internal/translator"
)

func TestVisionBandsKeepPhysicalCoordinatesAndOriginalBoxes(t *testing.T) {
	frame := image.NewRGBA(image.Rect(-950, -100, 800, 1100))
	rect := image.Rect(-730, -30, -130, 670)
	crop := frame.SubImage(rect).(*image.RGBA)
	// A changing pixel near the right edge prevents a cut except in the gap.
	for y := 0; y < rect.Dy(); y++ {
		if y < 164 || y >= 196 {
			crop.Pix[y*crop.Stride+(rect.Dx()-1)*4] = byte(y%2 + 1)
		}
	}
	cut := visionBreak(crop)
	require.Equal(t, 180, cut)
	p := visionPlan{selection: rect, content: rect, cut: cut}
	top, bottom := p.bands(TranslateRegionRequest{CaptureID: 7, X: rect.Min.X, Y: rect.Min.Y, Width: rect.Dx(), Height: rect.Dy()})
	require.Equal(t, image.Rect(-730, -30, -130, 150), top.bounds(frame))
	require.Equal(t, image.Rect(-730, 150, -130, 670), bottom.bounds(frame))
	require.Equal(t, uint64(7), bottom.CaptureID)
	part := ocr.Result{Text: "Test", Blocks: []ocr.Block{{X: .25, Y: .5, Height: .1}}}
	joined := joinVisionBands(p.project(part, top.bounds(frame)), p.project(part, bottom.bounds(frame)))
	require.InDelta(t, 90.0/700, joined.Blocks[0].Y, 1e-8)
	require.InDelta(t, 440.0/700, joined.Blocks[1].Y, 1e-8)
	require.InDelta(t, 52.0/700, joined.Blocks[1].Height, 1e-8)
	require.Equal(t, .5, part.Blocks[0].Y)
	for y := 164; y < 196; y++ {
		crop.Pix[y*crop.Stride+(rect.Dx()-1)*4] = byte(y%2 + 1)
	}
	require.Zero(t, visionBreak(crop))
}

func TestDenseVisionBreakFindsEarlierGapWithoutUpscaling(t *testing.T) {
	for _, size := range []image.Point{{1268, 690}, {1274, 584}, {775, 253}} {
		crop := image.NewRGBA(image.Rectangle{Max: size})
		for y := 0; y < size.Y; y++ {
			if y < 101 || y >= 107 {
				crop.Pix[y*crop.Stride] = byte(y%2 + 1)
			}
		}
		require.Equal(t, 104, visionBreak(crop), "size %v", size)
	}
	require.Zero(t, visionBreak(image.NewRGBA(image.Rect(0, 0, 706, 83))))
}

func TestVisionOverlapPreservesOneOwnerAndRebasesTrimmedMargins(t *testing.T) {
	content := image.Rect(-700, -20, 14, 119)
	crop := image.NewRGBA(content)
	for y := 0; y < content.Dy(); y++ {
		crop.Pix[y*crop.Stride] = byte(y)
	}
	p := visionPlan{selection: content.Inset(-12), content: content}
	p.split(crop)
	require.Positive(t, p.overlap)
	upper, lower := p.bands(TranslateRegionRequest{X: -700, Y: -20, Width: 714, Height: 139})
	part := func(r TranslateRegionRequest) ocr.Result {
		rect := r.bounds(crop)
		require.True(t, rect.Dy() >= 96 || nativeVisionStrip(rect))
		box := func(y int, text string) ocr.Block {
			return ocr.Block{Text: text, X: .1, Y: float64(content.Min.Y+y-r.Y) / float64(r.Height), Height: 12.0 / float64(r.Height)}
		}
		original := ocr.Result{Blocks: []ocr.Block{box(p.cut-14, "above"), box(p.cut+2, "below")}}
		projected := p.project(original, rect)
		require.Equal(t, .1, original.Blocks[0].X)
		return projected
	}
	joined := joinVisionBands(part(upper), part(lower))
	require.Equal(t, "above\nbelow", joined.Text)
	require.Len(t, joined.Blocks, 2)
	require.InDelta(t, 12+71.4, joined.Blocks[0].X*float64(p.selection.Dx()), 1e-6)
	require.InDelta(t, 12+p.cut+2, joined.Blocks[1].Y*float64(p.selection.Dy()), 1e-6)
	require.InDelta(t, 12, joined.Blocks[1].Height*float64(p.selection.Dy()), 1e-6)
}

func TestDocumentDraftKeepsIndicesAndPublishesEarly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := ocr.Result{}
	for i, line := range []string{"Please check the updated schedule before", "tomorrow morning.", "M", "reader@example.org", "Email address", "Next item", "Another item", "More text", "Another label", "The first part", "Second part", "Third part", "Last part"} {
		y := float64(i) * .07
		if i == 1 {
			y = .032
		}
		result.Blocks = append(result.Blocks, ocr.Block{Text: line, X: .1, Y: y, Width: .7, Height: .03})
		result.Text += line + "\n"
	}
	result.Text += strings.Repeat("extra words ", 60)
	var updates [][]string
	calls := 0
	worker := fakePreview(func(_ context.Context, d string, lines []string) []string {
		calls++
		require.Equal(t, "to-zh", d)
		require.NotContains(t, lines, "reader@example.org")
		require.NotContains(t, lines, "M")
		if calls == 1 {
			require.Equal(t, []string{"Please check the updated schedule before tomorrow morning.", "Email address"}, lines)
		}
		values := make([]string, len(lines))
		for i := range values {
			values[i] = "译文"
		}
		return values
	})
	streamVisionDraft(ctx, worker, result, image.Pt(600, 700), translator.DirectionAuto, func(rows []string) {
		updates = append(updates, rows)
		if len(updates) == 2 {
			cancel()
		}
	})
	require.Len(t, updates, 2)
	require.Equal(t, 2, calls)
	require.Len(t, updates[0], len(result.Blocks))
	require.Equal(t, []string{"译文", "", "", "", "译文", ""}, updates[0][:6])
	require.Equal(t, "译文", updates[1][5])
}
