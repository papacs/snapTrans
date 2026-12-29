package codex

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Only the auto-detected desktop CLI may use its own recent catalog. A
// static catalog avoids synchronous refreshes on stream metadata changes.
// Keep login, inspection, custom installations and model discovery native.
func inferenceCatalog(ctx context.Context, executable, model string) string {
	if model == "" || os.Getenv("CODEX_HOME") != "" || !strings.EqualFold(executable, desktopExecutable(os.Getenv("LOCALAPPDATA"))) {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	path, version := recentCatalog(filepath.Join(home, ".codex"), model, time.Now())
	if path == "" {
		return ""
	}
	// The cache can be shared by several CLI builds. Do not pin a catalog
	// written by another version, even when the model names happen to match.
	probe, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(probe, executable, "--version")
	configureCommand(cmd)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	banner, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "codex-cli ")
	if !ok || strings.SplitN(banner, "-", 2)[0] != version {
		return ""
	}
	return path
}

func recentCatalog(home, model string, now time.Time) (string, string) {
	path := filepath.Join(home, "models_cache.json")
	data, err := readSmallFile(path, 8<<20)
	if err != nil {
		return "", ""
	}
	var cache struct {
		Version string    `json:"client_version"`
		Fetched time.Time `json:"fetched_at"`
		Models  []struct{ Slug, Visibility string }
	}
	if json.Unmarshal(data, &cache) != nil || cache.Version == "" || now.Before(cache.Fetched) || now.Sub(cache.Fetched) >= 5*time.Minute {
		return "", ""
	}
	// Never override a configured catalog or a selected profile.
	settings, err := readSmallFile(filepath.Join(home, "config.toml"), 1<<20)
	if (err != nil && !os.IsNotExist(err)) || bytes.Contains(settings, []byte("model_catalog_json")) || bytes.Contains(settings, []byte("profile")) {
		return "", ""
	}
	for _, m := range cache.Models {
		if m.Slug == model && m.Visibility == "list" {
			return path, cache.Version
		}
	}
	return "", ""
}

func readSmallFile(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, os.ErrInvalid
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, limit+1))
}
