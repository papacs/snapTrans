package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInstallCheckOnlyUsesSiblingEngine(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "snapTrans.exe")
	require.Equal(t, "missing", bundledOCRStatus(path))
	dir := filepath.Join(root, "RapidOCR-json_v0.2.0")
	require.NoError(t, os.Mkdir(dir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "RapidOCR-json.exe"), []byte("modified"), 0600))
	require.NotEqual(t, "verified", bundledOCRStatus(path))
}

// Run only with the locally built portable bundle. Keep the working directory
// pointed at an intact bundle to prove it cannot hide a broken installation.
func TestLocalPortableInstallCheck(t *testing.T) {
	bundle := os.Getenv("SNAPTRANS_TEST_PACKAGE")
	if bundle == "" {
		t.Skip("requires the local portable build")
	}
	require.True(t, filepath.IsAbs(bundle))
	root := filepath.Join(t.TempDir(), "升级 test")
	require.NoError(t, os.Mkdir(root, 0700))
	for _, name := range []string{"START-HERE.txt", "Check-install.cmd", "BUILD.txt"} {
		require.FileExists(t, filepath.Join(bundle, name))
	}
	run := func(dir string, want int) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, filepath.Join(dir, "snapTrans.exe"), "--check-install", "--quiet")
		cmd.Dir = bundle
		err := cmd.Run()
		require.NoError(t, ctx.Err())
		if want == 0 {
			require.NoError(t, err)
		} else {
			require.Error(t, err)
		}
		require.NotNil(t, cmd.ProcessState)
		require.Equal(t, want, cmd.ProcessState.ExitCode())
	}
	copyFile := func(name string) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(bundle, name))
		require.NoError(t, err)
		dest := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(dest), 0700))
		require.NoError(t, os.WriteFile(dest, raw, 0700))
	}
	run(bundle, 0)
	copyFile("snapTrans.exe")
	run(root, 1)
	copyFile("RapidOCR-json_v0.2.0/RapidOCR-json.exe")
	run(root, 1)
	for _, name := range []string{"ch_PP-OCRv3_det_infer.onnx", "ch_ppocr_mobile_v2.0_cls_infer.onnx", "ch_PP-OCRv3_rec_infer.onnx", "ppocr_keys_v1.txt"} {
		copyFile("RapidOCR-json_v0.2.0/models/" + name)
	}
	run(root, 0)
	require.NoError(t, os.WriteFile(filepath.Join(root, "RapidOCR-json_v0.2.0", "models", "ppocr_keys_v1.txt"), []byte("broken dictionary"), 0600))
	run(root, 1)
	t.Log("passed intact bundle and Unicode path, rejected missing engine, missing models and modified dictionary")
}
