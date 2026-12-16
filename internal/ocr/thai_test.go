package ocr

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestThaiAssetRejectsBadDownloadsAndReusesVerifiedCache(t *testing.T) {
	data := "กข"
	keys := ocrRuntimeAsset{name: "keys.txt", sourceDir: t.TempDir(), size: int64(len(data)), digest: fmt.Sprintf("%x", sha256.Sum256([]byte(data)))}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/keys":
			fmt.Fprint(w, data)
		case "/invalid":
			fmt.Fprint(w, "abcdef")
		case "/large":
			fmt.Fprint(w, data+data)
		default:
			w.WriteHeader(503)
		}
	}))
	defer server.Close()
	ctx := context.Background()
	for _, path := range []string{"/invalid", "/large", "/unavailable"} {
		require.Error(t, installThaiAsset(ctx, keys, server.URL+path))
		require.NoFileExists(t, keys.path(""))
	}
	model := keys
	model.model = true
	require.ErrorContains(t, installThaiAsset(ctx, model, server.URL+"/keys"), "version or checksum")
	require.NoError(t, os.WriteFile(keys.path(""), []byte("broken"), 0600))
	require.NoError(t, installThaiAsset(ctx, keys, server.URL+"/keys"))
	server.Close()
	require.NoError(t, installThaiAsset(ctx, keys, server.URL+"/keys"))
	got, err := os.ReadFile(keys.path(""))
	require.NoError(t, err)
	require.Equal(t, data, string(got))
}

func TestThaiWorkerRejectsUnsupportedEngine(t *testing.T) {
	cmd, err := workerCommand(context.Background(), filepath.Join(t.TempDir(), "custom.exe"), "th")
	require.ErrorContains(t, err, "Thai OCR unavailable")
	require.Nil(t, cmd)
}

// Opt-in Windows test with synthetic text. Only the model files use the network.
func TestLocalThaiOCR(t *testing.T) {
	path := os.Getenv("SNAPTRANS_THAI_TEST_IMAGE")
	if path == "" {
		t.Skip("requires a synthetic Thai invoice and the stock Windows runtime")
	}
	exe := os.Getenv("SNAPTRANS_OCR_EXE")
	require.NotEmpty(t, exe)
	t.Setenv("LOCALAPPDATA", filepath.Join(t.TempDir(), "泰文 OCR"))
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	require.NoError(t, PrepareThaiOCR(ctx, exe, "th"))
	require.Equal(t, "verified", CheckInstallation(exe, "th"))
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	image := base64.StdEncoding.EncodeToString(raw)
	worker := NewWorkerForLanguage(exe, 15*time.Second, "th")
	defer worker.Close()
	got, err := worker.Run(ctx, image)
	require.NoError(t, err)
	require.Contains(t, got.Text, "ใบแจ้งหนี้")
	require.Contains(t, got.Text, "ยอดรวม 1,250 บาท")
	require.Contains(t, got.Text, "Invoice No. 1234")
	require.NotEmpty(t, got.Blocks)
	once := NewRapidOCR(exe, 15*time.Second)
	once.Language = "th"
	again, err := once.ExtractResult(ctx, image)
	require.NoError(t, err)
	require.Equal(t, got, again)
}
