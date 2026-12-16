// Compiled by check-upgrade.ps1 alongside a pinned copy of the legacy stores.
package upgrade

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/config"
	"snaptrans/internal/history"
	oldcfg "snaptrans/legacy/internal/config"
	oldhist "snaptrans/legacy/internal/history"
)

func TestSettingsRoundTrip(t *testing.T) {
	root := filepath.Join(t.TempDir(), "迁移 test")
	path, env := filepath.Join(root, "config.json"), filepath.Join(root, ".env")
	previous, current := oldcfg.NewStoreAt(path, env), config.NewStoreAt(path, env)
	seed := oldcfg.Default()
	seed.APIKey, seed.BaseURL, seed.Model = "synthetic-upgrade-key", "https://example.invalid/v1", "fixture"
	seed.Theme, seed.Glossary = "dark", "example = 示例"
	seed.PersistentOCR, seed.AutoDirection = false, false
	require.NoError(t, previous.Save(seed))
	require.NoError(t, os.WriteFile(env, []byte("SNAPTRANS_PERSISTENT_OCR=true\nSNAPTRANS_AUTO_DIRECTION=true\n"), 0600))
	cfg, err := current.Load()
	require.NoError(t, err)
	require.Equal(t, seed.APIKey, cfg.APIKey)
	require.Equal(t, seed.Glossary, cfg.Glossary)
	require.False(t, cfg.PersistentOCR)
	require.False(t, cfg.AutoDirection)
	require.Equal(t, 5, cfg.OCRIdleMinutes)
	cfg.RecordHistory, cfg.OCRIdleMinutes = false, 15
	require.NoError(t, current.Save(cfg))
	for _, name := range []string{path, path + ".bak"} {
		raw, err := os.ReadFile(name)
		require.NoError(t, err)
		require.NotContains(t, string(raw), seed.APIKey)
	}
	rollback, err := previous.Load()
	require.NoError(t, err)
	require.Equal(t, seed.APIKey, rollback.APIKey)
	require.Equal(t, seed.Model, rollback.Model)
	require.Equal(t, seed.BaseURL, rollback.BaseURL)
	require.Equal(t, seed.Theme, rollback.Theme)
	again, err := current.Load()
	require.NoError(t, err)
	require.False(t, again.RecordHistory)
	require.Equal(t, 15, again.OCRIdleMinutes)

	rollback.Theme = "light"
	require.NoError(t, previous.Save(rollback))
	again, err = current.Load()
	require.NoError(t, err)
	require.Equal(t, "light", again.Theme)
	require.Equal(t, seed.APIKey, again.APIKey)
	require.False(t, again.RecordHistory, "saving with v0.2.1 must not re-enable logging on upgrade")
	require.Equal(t, 5, again.OCRIdleMinutes, "legacy editors do not know the idle timeout")
}

func TestHistoryRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "迁移 test", "history.json")
	old := oldhist.NewStore(path, 50)
	require.NoError(t, old.Add("recent", "近期", "to-zh"))
	require.NoError(t, old.AddLearning("saved", "收藏", "example"))
	first, err := old.List()
	require.NoError(t, err)
	require.Len(t, first, 2)
	current := history.NewStore(path, 50)
	items, err := current.List()
	require.NoError(t, err)
	require.Len(t, items, 2)
	require.Equal(t, first[0].ID, items[0].ID)
	require.Equal(t, "example", items[0].Example)
	require.True(t, items[0].Favorite)
	require.NoError(t, current.Add("preview", "预览", "to-zh"))
	old = oldhist.NewStore(path, 50)
	visible, err := old.List()
	require.NoError(t, err)
	require.Len(t, visible, 3)
	require.Equal(t, "preview", visible[0].Source)
	require.NoError(t, old.ClearRecent())
	current = history.NewStore(path, 50)
	after, err := current.List()
	require.NoError(t, err)
	require.Len(t, after, 1)
	require.Equal(t, items[0], after[0])
	require.NoError(t, os.WriteFile(path, []byte("["), 0600))
	got, err := current.List()
	require.NoError(t, err)
	require.Equal(t, after, got)
	require.NoError(t, old.DeleteSaved(after[0].ID))
	current = history.NewStore(path, 50)
	got, err = current.List()
	require.NoError(t, err)
	require.Empty(t, got)
	require.NoError(t, os.WriteFile(path, []byte("["), 0600))
	got, err = current.List()
	require.NoError(t, err)
	require.Empty(t, got)
	require.NoError(t, current.Add("new", "新增", "to-zh"))
	require.NoError(t, current.Add("more", "更多", "to-zh"))
	require.NoError(t, old.Clear())
	got, err = history.NewStore(path, 50).List()
	require.NoError(t, err)
	require.Empty(t, got)
}
