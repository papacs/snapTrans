package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHistoryOptOutSurvivesDowngradeAndRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := NewStoreAt(path, "")
	cfg := Default()
	cfg.APIKey = "synthetic"
	require.NoError(t, store.Save(cfg))
	cfg.RecordHistory = false
	require.NoError(t, store.Save(cfg))
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	recovered, err := store.Load()
	require.NoError(t, err)
	require.False(t, recovered.RecordHistory)
	// Emulate an older settings editor which knows nothing about history.
	require.NoError(t, os.WriteFile(path, []byte(`{"model":"legacy"}`), 0600))
	upgraded, err := store.Load()
	require.NoError(t, err)
	require.False(t, upgraded.RecordHistory)
	require.Equal(t, "legacy", upgraded.Model)
	require.Empty(t, upgraded.APIKey, "never merge credentials from a backup")
	upgraded.RecordHistory = true
	require.NoError(t, store.Save(upgraded))
	enabled, err := store.Load()
	require.NoError(t, err)
	require.True(t, enabled.RecordHistory)
}

func TestLegacyOCRUpgradeAndSavedFlagPriority(t *testing.T) {
	dir := t.TempDir()
	store := NewStoreAt(filepath.Join(dir, "config.json"), filepath.Join(dir, ".env"))
	require.NoError(t, os.WriteFile(store.EnvPath, []byte("SNAPTRANS_PERSISTENT_OCR=false\nSNAPTRANS_AUTO_DIRECTION=false\n"), 0600))
	for _, raw := range []string{"", `{"theme":"dark"}`} {
		if raw != "" {
			require.NoError(t, os.WriteFile(store.Path, []byte(raw), 0600))
		}
		cfg, err := store.Load()
		require.NoError(t, err)
		require.False(t, cfg.PersistentOCR)
		require.False(t, cfg.AutoDirection)
		require.Equal(t, 5, cfg.OCRIdleMinutes)
	}
	require.NoError(t, os.WriteFile(store.EnvPath, []byte("SNAPTRANS_PERSISTENT_OCR=true\nSNAPTRANS_AUTO_DIRECTION=true\n"), 0600))
	legacy := []byte(`{"persistentOCR":false,"autoDirection":false,"recordHistory":false,"rapidOCRPath":"D:/custom engine","deepSeekModel":"legacy-model","shortcutKey":"Ctrl+F9"}`)
	require.NoError(t, os.WriteFile(store.Path, legacy, 0600))
	cfg, err := store.Load()
	require.NoError(t, err)
	require.False(t, cfg.PersistentOCR)
	require.False(t, cfg.AutoDirection)
	require.False(t, cfg.RecordHistory)
	require.Equal(t, "legacy-model", cfg.Model)
	require.Equal(t, "D:/custom engine", cfg.RapidOCRPath)
	require.Equal(t, "Ctrl+F9", cfg.ShortcutKey)
	require.Equal(t, 5, cfg.OCRIdleMinutes)
	onDisk, err := os.ReadFile(store.Path)
	require.NoError(t, err)
	require.Equal(t, legacy, onDisk)
	for _, limit := range []int{0, 1, 5, 15} {
		cfg.OCRIdleMinutes = limit
		require.NoError(t, store.Save(cfg))
		got, err := store.Load()
		require.NoError(t, err)
		require.Equal(t, cfg, got)
	}
	for _, limit := range []int{-1, 2, 1 << 30} {
		cfg.OCRIdleMinutes = limit
		require.Equal(t, 5, cfg.WithDefaults().OCRIdleMinutes)
	}
}
