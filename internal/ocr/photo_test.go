package ocr

import (
	"bytes"
	"context"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"snaptrans/internal/capture"
)

func TestPhotoTextNeedsUncoveredStrokes(t *testing.T) {
	ctx := context.Background()
	for _, ink := range []byte{8, 248} {
		frame := image.NewRGBA(image.Rect(0, 0, 120, 80))
		crop := frame.SubImage(image.Rect(10, 5, 110, 65)).(*image.RGBA)
		for y := 5; y < 65; y++ {
			for x := 10; x < 110; x++ {
				v := byte(70 + (x*y)%90)
				crop.SetRGBA(x, y, color.RGBA{v, v + 15, v, 255})
			}
		}
		require.Nil(t, photoText(ctx, crop, nil))
		for y := 20; y <= 40; y += 5 {
			for x := 20; x < 55; x++ {
				crop.SetRGBA(x, y, color.RGBA{ink, ink, ink, 255})
			}
		}
		before := bytes.Clone(frame.Pix)
		dst := photoText(ctx, crop, nil)
		require.NotNil(t, dst)
		require.Equal(t, image.Rect(0, 0, 200, 120), dst.Rect)
		require.Less(t, dst.RGBAAt(40, 30).R, byte(100))
		require.Nil(t, photoText(ctx, crop, []Block{{X: .08, Y: .2, Width: .4, Height: .45}}))
		require.Equal(t, before, frame.Pix)
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		require.Nil(t, photoText(canceled, crop, nil))
		crop.SetRGBA(50, 40, color.RGBA{})
		require.Nil(t, photoText(ctx, crop, nil))
	}
}

func TestPhotoLinesPreserveNumbersAndSeparateColumns(t *testing.T) {
	old := Block{Text: "ID 30718", X: .3, Y: .1, Width: .2, Height: .1, Confidence: .97}
	full := Block{Text: "Customer ID 30718", X: .1, Y: .1, Width: .4, Height: .1, Confidence: .93}
	row := Block{Text: "Payment status", X: .1, Y: .5, Width: .5, Height: .1, Confidence: .96}
	first := resultFromBlocks([]Block{old})
	second := resultFromBlocks([]Block{full, row})
	require.Equal(t, second, recoverPhotoLines(first, second))
	require.Equal(t, second, recoverPhotoLines(Result{}, second))
	require.Empty(t, recoverPhotoLines(Result{}, first).Blocks)
	for _, s := range []string{"Customer ID 30719", "Customer 2 ID 30718", "Customer -ID 30718", "Customer ID 30.718"} {
		edited := full
		edited.Text = s
		got := recoverPhotoLines(first, resultFromBlocks([]Block{edited, row}))
		require.Equal(t, []Block{old, row}, got.Blocks)
	}
	left := Block{Text: "Other", X: .1, Y: .1, Width: .15, Height: .1, Confidence: .94}
	split := resultFromBlocks([]Block{left, old, row})
	require.Equal(t, split, recoverPhotoLines(split, second))
	require.Equal(t, old, first.Blocks[0])
}

// Use only local stock images. Never check photos or renders into the repo.
func TestLocalPhotoQuality(t *testing.T) {
	root, dir := os.Getenv("SNAPTRANS_PHOTO_DIR"), os.Getenv("SNAPTRANS_QUALITY_DIR")
	if root == "" || dir == "" {
		t.Skip("set local wallpaper and synthetic sample directories")
	}
	data, err := os.ReadFile(filepath.Join(dir, "schedule.png"))
	require.NoError(t, err)
	mask, err := png.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	expected := []string{"Customer ID 30718", "会议时间 09:45", "Train ticket 8165", "余额 69.80 元", "Check payment status"}
	ctx := context.Background()
	w := NewRapidOCRWorker(os.Getenv("SNAPTRANS_OCR_EXE"), 15*time.Second)
	defer w.Close()
	require.NoError(t, w.Start(ctx))
	require.True(t, w.usesBundledModels())
	var images, score, empty int
	for _, name := range []string{"Screen/img100.jpg", "Screen/img101.png", "Screen/img102.jpg", "Screen/img103.png", "Screen/img104.jpg", "Screen/img105.jpg", "Wallpaper/Theme1/img3.jpg", "Wallpaper/Theme1/img13.jpg"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if os.IsNotExist(err) {
			continue
		}
		require.NoError(t, err)
		photo, _, err := image.Decode(bytes.NewReader(data))
		require.NoError(t, err)
		if !mask.Bounds().In(photo.Bounds()) {
			continue
		}
		origin := photo.Bounds().Size().Sub(mask.Bounds().Size()).Div(2)
		for _, depth := range []int{65, 90} {
			for _, dark := range []bool{false, true} {
				for _, text := range []bool{false, true} {
					src := photoFixture(photo, origin, mask, depth, dark, text)
					raw, err := capture.EncodeOCRPNG(ctx, src)
					require.NoError(t, err)
					got, err := w.RunImage(ctx, ImageFromBytes(raw))
					require.NoError(t, err)
					if !text {
						if len(got.Blocks) == 0 {
							empty++
						} else {
							t.Logf("unmarked %s %d dark=%t: %q", name, depth, dark, got.Text)
						}
						require.LessOrEqual(t, len(got.Blocks), 1)
						continue
					}
					n := matchingLines(expected, got)
					t.Logf("%s %d dark=%t matched=%d %q", name, depth, dark, n, got.Text)
					images++
					score += n
					if n == 5 {
						require.Len(t, got.Blocks, 5)
						for i, b := range got.Blocks {
							require.InDelta(t, 22+29*i, (b.Y+b.Height/2)*float64(src.Rect.Dy()), 9)
						}
					}
				}
			}
		}
	}
	require.Positive(t, images)
	t.Logf("exact rows %d/%d, empty controls %d/%d", score, 5*images, empty, images)
	require.GreaterOrEqual(t, score, 4*images)
	if images == 32 {
		require.GreaterOrEqual(t, score, 150)
		require.Equal(t, images, empty)
	}
}

func photoFixture(photo image.Image, origin image.Point, mask image.Image, depth int, dark, text bool) *image.RGBA {
	src := image.NewRGBA(mask.Bounds())
	for y := 0; y < src.Rect.Dy(); y++ {
		for x := 0; x < src.Rect.Dx(); x++ {
			c := color.RGBAModel.Convert(photo.At(origin.X+x, origin.Y+y)).(color.RGBA)
			ink := 0
			if text {
				ink = min(225, max(0, 251-int(color.GrayModel.Convert(mask.At(x, y)).(color.Gray).Y)))
			}
			mix := func(b byte) uint8 {
				v, fg := int(b)*depth/100, 248
				if dark {
					v = 255 - (255-int(b))*depth/100
					fg = 8
				}
				return uint8((v*(225-ink) + ink*fg) / 225)
			}
			src.SetRGBA(x, y, color.RGBA{mix(c.R), mix(c.G), mix(c.B), 255})
		}
	}
	return src
}

func TestDiagonalRequiresEmptyRetryAndUnbrokenStripe(t *testing.T) {
	ctx := context.Background()
	frame := image.NewRGBA(image.Rect(0, 0, 200, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 200; x++ {
			v := byte(168 + y/6)
			if offset := x - (150 - y/3); offset >= 0 && offset < 9 {
				v = 12
			}
			frame.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	weak := Block{Text: "7", Confidence: .25, X: .5, Width: .35, Height: 1}
	read := func(first Block, second Result, fail bool) Result {
		t.Helper()
		raw, err := capture.EncodeOCRPNG(ctx, frame)
		require.NoError(t, err)
		got, err := refineRecognition(ctx, ImageFromBytes(raw), resultFromBlocks([]Block{first}), func(context.Context, ImageInput) (Result, error) {
			if fail {
				return Result{}, context.DeadlineExceeded
			}
			return second, nil
		})
		require.NoError(t, err)
		return got
	}
	require.Empty(t, read(weak, Result{}, false))
	require.Equal(t, "7", read(weak, Result{}, true).Text)
	confirmed := resultFromBlocks([]Block{{Text: "7", Confidence: .98, X: .5, Width: .35, Height: 1}})
	require.Equal(t, "7", read(weak, confirmed, false).Text)
	for _, text := range []string{"17", "A", "/"} {
		other := weak
		other.Text = text
		require.Equal(t, text, read(other, Result{}, false).Text)
	}
	short := weak
	short.Height = .92
	require.Equal(t, "7", read(short, Result{}, false).Text)
	strong := weak
	strong.Confidence = .6
	require.Equal(t, "7", read(strong, Result{}, false).Text)
	strong.Text = "9"
	flipped := resultFromBlocks([]Block{{Text: "6", Confidence: .99, X: .5, Width: .35, Height: 1}})
	require.Equal(t, "9", read(strong, flipped, false).Text)
	// A seven with a real horizontal top stroke must survive an empty retry.
	for y := 0; y < 10; y++ {
		for x := 110; x < 160; x++ {
			frame.SetRGBA(x, y, color.RGBA{12, 12, 12, 255})
		}
	}
	require.Equal(t, "7", read(weak, Result{}, false).Text)
}

func TestPhotoPrefixWeakReadingRequiresUnchangedSuffix(t *testing.T) {
	old := Block{Text: "时间09:45", X: .16, Y: .25, Width: .12, Height: .10, Confidence: .9}
	full := Block{Text: "会议时间09:45", X: .11, Y: .25, Width: .17, Height: .10, Confidence: .86}
	require.True(t, restoresPhotoPrefix(old, full))
	for _, text := range []string{"会议时间09:46", "会议期间09:45", "1会议时间09:45", "会议时间0945"} {
		full.Text = text
		require.False(t, restoresPhotoPrefix(old, full), text)
	}
}

func TestFaintTextHandlesOffsetSubImage(t *testing.T) {
	ctx := context.Background()
	frame := image.NewRGBA(image.Rect(-80, 20, 240, 240))
	src := frame.SubImage(image.Rect(-30, 60, 120, 160)).(*image.RGBA)
	flat := image.NewRGBA(image.Rect(0, 0, 150, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 150; x++ {
			v := byte(240)
			if y >= 12 && y <= 17 && x >= 15 && x < 85 {
				v = 220
			}
			c := color.RGBA{v, v, v, 255}
			src.SetRGBA(x-30, y+60, c)
			flat.SetRGBA(x, y, c)
		}
	}
	want := recoverFaintText(ctx, flat, nil)
	require.NotNil(t, want)
	require.Equal(t, want, recoverFaintText(ctx, src, nil))
	require.Nil(t, recoverFaintText(ctx, src, []Block{{X: .09, Y: .1, Width: .5, Height: .1}}))
}

func TestPhotoRowNeedsSupportNearThreshold(t *testing.T) {
	b := Block{Text: "Order 3815", X: .2, Width: .4, Height: .08, Confidence: .89}
	other := Block{X: .21, Height: .09, Confidence: .95}
	require.False(t, supportedPhotoRow(nil, b))
	require.False(t, supportedPhotoRow([]Block{other}, b))
	require.True(t, supportedPhotoRow([]Block{other, other}, b))
	b.X = .45
	require.False(t, supportedPhotoRow([]Block{other, other}, b))
	b.Confidence = .94
	require.True(t, supportedPhotoRow(nil, b))
}

func TestPhotoFragmentsRequireClippedWordsOnBothSides(t *testing.T) {
	left := Block{Text: "rack", X: .12, Y: .2, Width: .11, Height: .07, Confidence: .96}
	right := Block{Text: "nent dates", X: .32, Y: .2, Width: .21, Height: .07, Confidence: .95}
	full := Block{Text: "Track shipment dates", X: .10, Y: .2, Width: .44, Height: .08, Confidence: .94}
	footer := Block{Text: "Order 319", X: .10, Y: .65, Width: .25, Height: .08, Confidence: .95}
	original := resultFromBlocks([]Block{left, right, footer})
	enhanced := resultFromBlocks([]Block{full, footer})
	require.Equal(t, enhanced, recoverPhotoLines(original, enhanced))
	require.Equal(t, []Block{left, right, footer}, original.Blocks)
	require.True(t, restoresPhotoFragments(right, left, full))
	for _, bad := range []string{"Track shipment prices", "Track 2 shipment dates", "Track ship-ment dates", "rack shipment dates", "Track nent dates", "Track shipment 09:45"} {
		b := full
		b.Text = bad
		require.Equal(t, original, recoverPhotoLines(original, resultFromBlocks([]Block{b, footer})), bad)
	}
	for _, bad := range []string{"12.50", "A-481", "track 7", "订单编号", "Track"} {
		l := left
		l.Text = bad
		require.False(t, restoresPhotoFragments(l, right, full), bad)
	}
	b := full
	b.Confidence = .89
	require.False(t, restoresPhotoFragments(left, right, b))
	b = full
	b.Width = .16
	require.False(t, restoresPhotoFragments(left, right, b))
	extra := Block{Text: "USD", X: .74, Y: .2, Width: .07, Height: .08}
	three := resultFromBlocks([]Block{left, right, extra, footer})
	require.Equal(t, three, recoverPhotoLines(three, enhanced))
}
