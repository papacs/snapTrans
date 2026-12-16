package ocr

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNativeAndDataURLCommandsMatch(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 131, 67))))
	raw := buf.Bytes()
	encoded := base64.StdEncoding.EncodeToString(raw)
	want, err := ImageFromBytes(raw).command()
	require.NoError(t, err)
	require.Equal(t, 131, want.width)
	require.Equal(t, 67, want.height)
	require.Equal(t, len(raw), want.size)
	require.Equal(t, "{\"image_base64\":\""+encoded+"\"}\n", string(want.line))
	for _, data := range []string{encoded, "data:image/png;base64," + encoded[:8] + "\r\n" + encoded[8:]} {
		got, err := ImageFromDataURL(data).command()
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	_, err = ImageFromDataURL("data:image/png;base64,invalid\"}\n{}").command()
	require.Error(t, err)
}

func TestAutoOCRWritesOneCompleteLinePerEngine(t *testing.T) {
	w := NewWorkerForLanguage("", time.Second, "auto")
	defer w.Close()
	var writes [2]bytes.Buffer
	for i, engine := range w.pair {
		engine.ready = true
		engine.stdin = testOCRInput{Writer: &writes[i], Closer: io.NopCloser(strings.NewReader(""))}
		engine.stdout = strings.NewReader("{\"code\":100,\"data\":[{\"text\":\"Sample\"}]}\n")
	}
	raw := []byte{0, 1, 2, 3, 4, 5, 250, 251, 252, 253, 254, 255}
	got, err := w.RunImage(context.Background(), ImageFromBytes(raw))
	require.NoError(t, err)
	require.Equal(t, "Sample", got.Text)
	for i := range writes {
		line := writes[i].Bytes()
		require.Equal(t, 1, bytes.Count(line, []byte{'\n'}))
		var request struct {
			Data []byte `json:"image_base64"`
		}
		require.NoError(t, json.Unmarshal(line, &request))
		require.Equal(t, raw, request.Data)
	}
}

type shortCommandWriter struct{}

func (shortCommandWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestWorkerRejectsPartialWriteAndSkipsCanceledPreparation(t *testing.T) {
	cmd, err := ImageFromBytes([]byte("sample")).command()
	require.NoError(t, err)
	require.ErrorIs(t, cmd.writeTo(shortCommandWriter{}), io.ErrShortWrite)
	w := NewRapidOCRWorker("", time.Second)
	defer w.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = w.runCommand(ctx, func() (imageCommand, error) {
		t.Fatal("cancelled request prepared an image")
		return imageCommand{}, nil
	})
	require.ErrorIs(t, err, context.Canceled)
}
