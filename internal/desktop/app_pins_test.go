package desktop

import (
	"bytes"
	"encoding/base64"
	"github.com/stretchr/testify/require"
	"image"
	"image/png"
	"testing"
)

func TestPinCoordinatesStayInsideNegativeOriginMonitor(t *testing.T) {
	work := image.Rect(-1920, -200, 0, 880)
	r := fitPinRect(-2100, -400, 800, 600, work)
	require.Equal(t, image.Rect(-1920, -200, -1120, 400), r)
	r = fitPinRect(-200, 700, 4000, 2000, work)
	require.True(t, r.In(work))
	require.Equal(t, 1920, r.Dx())
	require.Equal(t, 960, r.Dy())
}
func TestPinZoomKeepsMouseAnchorOnNegativeMonitor(t *testing.T) {
	work := image.Rect(-2560, -400, 0, 1040)
	source := image.Pt(800, 400)
	bounds := image.Rect(-1500, -200, -700, 200)
	cursor := image.Pt(-1300, -100)
	zoomed := pinZoomRect(bounds, work, source, cursor, true)
	require.Equal(t, image.Rect(-1520, -210, -640, 230), zoomed)
	require.Equal(t, bounds, pinZoomRect(zoomed, work, source, cursor, false))
	atEdge := image.Rect(-800, 640, 0, 1040)
	require.True(t, pinZoomRect(atEdge, work, source, image.Pt(-790, 650), true).In(work))
}

func TestPinZoomKeepsLongTextAspectAndStaysOnScreen(t *testing.T) {
	work := image.Rect(1920, -180, 3000, 1700)
	for _, source := range []image.Point{image.Pt(1400, 28), image.Pt(28, 1400), image.Pt(750, 381)} {
		rect := fitPinRect(2080, -140, source.X, source.Y, work)
		for i := 0; i < 100; i++ {
			rect = pinZoomRect(rect, work, source, rect.Min, i >= 50)
			require.True(t, rect.In(work))
			require.False(t, rect.Empty())
			if source.X > source.Y {
				require.InDelta(t, float64(rect.Dx()*source.Y)/float64(source.X), rect.Dy(), 1)
			} else {
				require.InDelta(t, float64(rect.Dy()*source.X)/float64(source.Y), rect.Dx(), 1)
			}
		}
	}
}

func TestPinOnlyAcceptsBoundedPNGs(t *testing.T) {
	_, err := decodePinImage("https://example.com/image.png")
	require.Error(t, err)
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 5, 3))))
	img, err := decodePinImage("data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()))
	require.NoError(t, err)
	require.Equal(t, image.Rect(0, 0, 5, 3), img.Bounds())
}
