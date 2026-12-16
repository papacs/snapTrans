package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"snaptrans/internal/config"

	"github.com/stretchr/testify/require"
)

func TestLowMemoryRendererIsAppliedOnRestart(t *testing.T) {
	store := config.NewStoreAt(filepath.Join(t.TempDir(), "config.json"), "")
	require.NoError(t, os.WriteFile(store.Path, []byte(`{"theme":"dark"}`), 0600))
	start := func() bool {
		app := NewApp(nil)
		t.Cleanup(app.lifetimeStop)
		return NewOptions(app, nil, store).Windows.WebviewGpuIsDisabled
	}
	require.False(t, start())
	cfg := config.Default()
	cfg.LowMemoryMode = true
	require.NoError(t, store.Save(cfg))
	require.True(t, start())
	cfg.LowMemoryMode = false
	require.NoError(t, store.Save(cfg))
	require.False(t, start())
}

func TestSharedWindowAllowsSettingsScreenshots(t *testing.T) {
	appOptions := NewOptions(NewApp(nil), nil, nil)

	require.NotNil(t, appOptions.Windows)
	require.True(t, appOptions.StartHidden)
	require.False(t, appOptions.Windows.ContentProtection, "settings share the capture window and must remain capturable")
	require.False(t, appOptions.Windows.WebviewIsTransparent)
	require.False(t, appOptions.Windows.WindowIsTranslucent)
	require.Equal(t, uint8(255), appOptions.BackgroundColour.A)
	require.NotNil(t, appOptions.AssetServer)
	require.NotNil(t, appOptions.AssetServer.Handler)
}
