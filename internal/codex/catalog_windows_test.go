package codex

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRecentCatalogNeedsFreshVisibleExplicitModel(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "models_cache.json")
	now := time.Date(2026, 12, 29, 6, 0, 0, 0, time.UTC)
	cache := fmt.Sprintf(`{"client_version":"0.180.0","fetched_at":%q,"models":[{"slug":"test-model","visibility":"list"},{"slug":"hidden","visibility":"hide"}]}`, now.Format(time.RFC3339))
	require.NoError(t, os.WriteFile(path, []byte(cache), 0600))
	got, version := recentCatalog(home, "test-model", now.Add(4*time.Minute))
	require.Equal(t, path, got)
	require.Equal(t, "0.180.0", version)
	for _, model := range []string{"", "missing", "hidden"} {
		got, _ = recentCatalog(home, model, now)
		require.Empty(t, got)
	}
	for _, at := range []time.Time{now.Add(-time.Second), now.Add(5 * time.Minute)} {
		got, _ = recentCatalog(home, "test-model", at)
		require.Empty(t, got)
	}
	for _, setting := range []string{`model_catalog_json = "custom.json"`, `profile="custom"`} {
		require.NoError(t, os.WriteFile(filepath.Join(home, "config.toml"), []byte(setting), 0600))
		got, _ = recentCatalog(home, "test-model", now)
		require.Empty(t, got)
	}
	require.NoError(t, os.Remove(filepath.Join(home, "config.toml")))
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	got, _ = recentCatalog(home, "test-model", now)
	require.Empty(t, got)
}

func TestDesktopCatalogLaunchAndFallback(t *testing.T) {
	for _, mode := range []string{"catalog-ok", "catalog-rejected", "catalog-version-mismatch"} {
		t.Run(mode, func(t *testing.T) {
			fake := fakeExecutable(t, mode)
			root := filepath.Join(t.TempDir(), "目录 with spaces")
			t.Setenv("LOCALAPPDATA", root)
			t.Setenv("USERPROFILE", root)
			t.Setenv("CODEX_HOME", "")
			path := filepath.Join(root, "OpenAI", "Codex", "bin", "test", "codex.exe")
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
			binary, err := os.ReadFile(fake)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(path, binary, 0700))
			catalog := filepath.Join(root, ".codex", "models_cache.json")
			require.NoError(t, os.MkdirAll(filepath.Dir(catalog), 0700))
			version := "0.180.0"
			if mode == "catalog-version-mismatch" {
				version = "0.179.0"
			}
			cache := fmt.Sprintf(`{"client_version":%q,"fetched_at":%q,"models":[{"slug":"test-model","visibility":"list"}]}`, version, time.Now().Format(time.RFC3339))
			require.NoError(t, os.WriteFile(catalog, []byte(cache), 0600))
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			// Exercise the unmodified inspection path first. The initial virus
			// scan of a newly copied executable can exceed the probe budget.
			native, err := start(ctx, path)
			require.NoError(t, err)
			defer native.close()
			flag := fmt.Sprintf("model_catalog_json=%q", catalog)
			require.NotContains(t, native.cmd.Args, flag)
			c, _, err := takeWarm(ctx, "", "test-model")
			require.NoError(t, err)
			defer c.close()
			if mode == "catalog-ok" {
				require.Contains(t, c.cmd.Args, flag)
			} else {
				require.NotContains(t, c.cmd.Args, flag)
			}
			require.Equal(t, 1, c.seq, "only initialize is sent during process warm-up")
		})
	}
}
