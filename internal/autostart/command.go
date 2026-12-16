package autostart

import (
	"path/filepath"
	"strings"
)

// DesiredCommand migrates a standard portable install when the user saves
// Settings. Preserve custom launchers, extra arguments and development builds.
func DesiredCommand(previous, executable string, enabled bool) string {
	if !enabled {
		return ""
	}
	next := `"` + executable + `"`
	if strings.TrimSpace(previous) == "" {
		return next
	}
	old := strings.TrimSpace(previous)
	if strings.HasPrefix(old, `"`) && strings.HasSuffix(old, `"`) && len(old) >= 2 {
		old = old[1 : len(old)-1]
	}
	if strings.Contains(old, `"`) || !filepath.IsAbs(old) ||
		!strings.EqualFold(filepath.Base(old), "snapTrans.exe") ||
		!strings.EqualFold(filepath.Base(executable), "snapTrans.exe") {
		return previous
	}
	return next
}
