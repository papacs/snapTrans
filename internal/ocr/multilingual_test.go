package ocr

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAutomaticOCRMatchesPositionsPreservesLatinAndRestoresMissedThai(t *testing.T) {
	mk := func(text string, y, score float64) Block {
		return Block{Text: text, Y: y, Width: 0.5, Height: 0.08, Confidence: score}
	}
	base := Result{Blocks: []Block{mk("订单", 0, .93), mk("Invoice 1234", .15, .89), mk("Tni", .45, .21), mk("1,250.00", .6, .98)}}
	thai := Result{Blocks: []Block{mk("ใบแจ้งหนี้", .452, .98), mk("สวัสดีครับ", .3, .95), mk("Invo1ce 1234", .15, .99), mk("ดด", 0, .97), mk("฿ 1,250", .6, .99), mk("ข", .8, .6)}}
	got := mergeRecognitions(base, thai)
	require.Equal(t, "订单\nInvoice 1234\nสวัสดีครับ\nใบแจ้งหนี้\n1,250.00", got.Text)
	require.Len(t, got.Blocks, 5)
	require.Equal(t, .45, got.Blocks[3].Y)
	require.Equal(t, "Tni", base.Blocks[2].Text)
	require.Equal(t, "ใบแจ้งหนี้", mergeRecognitions(Result{}, Result{Blocks: thai.Blocks[:1]}).Text)
}

func TestOCRScoreIsLocalAndBounded(t *testing.T) {
	got, err := ExtractResultFromJSON([]byte(`{"code":100,"data":[{"text":"first","score":0.94,"box":[0,0,6,6]},{"text":"second","score":2,"box":[0,9,6,14]}]}`), 20, 20)
	require.NoError(t, err)
	require.Equal(t, 0.94, got.Blocks[0].Confidence)
	require.Zero(t, got.Blocks[1].Confidence)
	b, err := json.Marshal(got)
	require.NoError(t, err)
	require.NotContains(t, string(b), "0.94")
	require.NotContains(t, strings.ToLower(string(b)), "confidence")
}

func TestAutoCancelsSiblingAndRejectsPartialRecognition(t *testing.T) {
	pair := NewWorkerForLanguage("missing", time.Second, "auto")
	defer pair.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	failure := errors.New("missing language model")
	got, err := pair.runPair(ctx, func(w *Worker, ctx context.Context) (Result, error) {
		if w.language == "th" {
			return Result{}, failure
		}
		<-ctx.Done()
		return Result{Text: "incomplete"}, ctx.Err()
	})
	require.ErrorIs(t, err, failure)
	require.Empty(t, got.Text)
	cancel()
	_, err = pair.Run(ctx, "ignored")
	require.ErrorIs(t, err, context.Canceled)
	pair.Close()
	require.ErrorContains(t, pair.Start(context.Background()), "closed")
}

func TestLocalMixedOCR(t *testing.T) {
	path := os.Getenv("SNAPTRANS_MIXED_TEST_IMAGE")
	if path == "" {
		t.Skip("requires the synthetic Chinese, English and Thai test document")
	}
	exe := os.Getenv("SNAPTRANS_OCR_EXE")
	require.NotEmpty(t, exe)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	require.NoError(t, PrepareThaiOCR(ctx, exe, "auto"))
	require.Equal(t, "verified", CheckInstallation(exe, "auto"))
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	input := base64.StdEncoding.EncodeToString(raw)
	pair := NewWorkerForLanguage(exe, 20*time.Second, "auto")
	defer pair.Close()
	require.NoError(t, pair.Start(ctx))
	got, err := pair.Run(ctx, input)
	require.NoError(t, err)
	for _, part := range []string{"订单确认", "2026-12-16", "商家已收到货款", "1,250.00", "Invoice No. 1234", "ใบแจ้งหนี้", "ยอดรวม 1,250 บาท", "Grand total", "120.00", "信用卡", "สวัสดีครับ", "012-345-6789"} {
		require.Contains(t, got.Text, part)
	}
	require.Len(t, got.Blocks, 9)
	one := NewRapidOCR(exe, 20*time.Second)
	one.Language = "auto"
	again, err := one.ExtractResult(ctx, input)
	require.NoError(t, err)
	require.Equal(t, got, again)
}
