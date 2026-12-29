//go:build !windows

package localmt

import "os/exec"

func hideWindow(*exec.Cmd) {}
