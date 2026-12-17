package ocr

import (
	"context"
	"encoding/base64"
	"image"
	"io"
	"sync"

	"snaptrans/internal/capture"
)

// ImageInput borrows encoded image bytes or a WebView data URL for one request.
// A native PNG never needs to travel through an intermediate data URL.
type ImageInput struct {
	encoded []byte
	dataURL string
	crop    *image.RGBA
	encode  func() ([]byte, error)
}

// ImageFromSelection borrows both immutable views for this request. A
// prepared crop can go straight to the worker without encoding the original
// selection. Retries and alternate engines share the same fallback PNG.
func ImageFromSelection(ctx context.Context, native, standard *image.RGBA) ImageInput {
	return ImageInput{crop: native, encode: sync.OnceValues(func() ([]byte, error) {
		return capture.EncodeOCRPNG(ctx, standard)
	})}
}

// ImageFromCrop borrows the unscaled native selection and its standard
// (possibly enlarged) PNG for one request. Never retain either in a cache.
func ImageFromCrop(encoded []byte, crop *image.RGBA) ImageInput {
	return ImageInput{encoded: encoded, crop: crop}
}

func ImageFromBytes(encoded []byte) ImageInput { return ImageInput{encoded: encoded} }
func ImageFromDataURL(url string) ImageInput   { return ImageInput{dataURL: url} }

func (in ImageInput) bytes() ([]byte, error) {
	if in.encode != nil {
		return in.encode()
	}
	if in.encoded != nil {
		return in.encoded, nil
	}
	return DecodeImageDataURL(in.dataURL)
}

type imageCommand struct {
	line                []byte
	width, height, size int
}

func (in ImageInput) command() (imageCommand, error) {
	raw, err := in.bytes()
	if err != nil {
		return imageCommand{}, err
	}
	width, height := imageDimensions(raw)
	// Only the standard base64 alphabet goes between the quotes. Never insert
	// the caller's data URL directly into the line-oriented JSON protocol.
	const prefix = "{\"image_base64\":\""
	const suffix = "\"}\n"
	n := base64.StdEncoding.EncodedLen(len(raw))
	line := make([]byte, len(prefix)+n+len(suffix))
	copy(line, prefix)
	base64.StdEncoding.Encode(line[len(prefix):len(prefix)+n], raw)
	copy(line[len(prefix)+n:], suffix)
	return imageCommand{line: line, width: width, height: height, size: len(raw)}, nil
}

func (cmd imageCommand) writeTo(w io.Writer) error {
	n, err := w.Write(cmd.line)
	if err == nil && n != len(cmd.line) {
		return io.ErrShortWrite
	}
	return err
}
