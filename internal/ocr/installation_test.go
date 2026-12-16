package ocr

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckInstallationIsReadOnlyAndValidatesAssets(t *testing.T) {
	dir, profile, _ := runtimeProfileFixture(t)
	exe := filepath.Join(dir, profile.executable.name)
	cache := t.TempDir()
	check := func(lang string) string { return checkInstallation(exe, lang, cache, profile) }
	require.Equal(t, "verified", check("default"))
	require.Equal(t, "thai", check("th"))
	require.Equal(t, "thai", check("auto"))
	require.NoDirExists(t, filepath.Join(cache, "snapTrans"))
	keys := filepath.Join(dir, "models", "keys.txt")
	require.NoError(t, os.WriteFile(keys, make([]byte, profile.files[3].size), 0600))
	require.Equal(t, "models", check("default"))
	require.Equal(t, "models", check("auto"))
	require.Equal(t, "verified", checkBundledModels(exe, "th", profile))
	require.Equal(t, "models", checkBundledModels(exe, "auto", profile))
	require.NoError(t, os.Remove(filepath.Join(dir, "models", "det.onnx")))
	require.Equal(t, "models", check("th"))
	require.NoError(t, os.WriteFile(exe, []byte("custom build"), 0600))
	require.Equal(t, "custom", check("default"))
	require.Equal(t, "unsupported", check("th"))
	require.Equal(t, "unsupported", check("auto"))
}
