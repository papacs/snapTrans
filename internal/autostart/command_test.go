package autostart

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStartupPathMigratesOnlyPackagedApp(t *testing.T) {
	base := t.TempDir()
	old := filepath.Join(base, "旧版", "snapTrans.exe")
	next := filepath.Join(base, "new folder", "snapTrans.exe")
	quoted := `"` + next + `"`
	for _, entry := range []string{"", old, `"` + old + `"`, quoted} {
		require.Equal(t, quoted, DesiredCommand(entry, next, true))
		require.Empty(t, DesiredCommand(entry, next, false))
	}
	for _, entry := range []string{"other.exe", `"` + old + `" --custom`, filepath.Join(base, "launcher.exe")} {
		require.Equal(t, entry, DesiredCommand(entry, next, true))
	}
	require.Equal(t, old, DesiredCommand(old, filepath.Join(base, "snapTrans-dev.exe"), true))
}
