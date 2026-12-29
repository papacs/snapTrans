//go:build !windows

package codex

import (
	"context"
	"os/exec"
)

func configureCommand(_ *exec.Cmd)                            {}
func inferenceCatalog(context.Context, string, string) string { return "" }
func resolveExecutable(path string) (string, error) {
	if path == "" {
		path = "codex"
	}
	return exec.LookPath(path)
}
