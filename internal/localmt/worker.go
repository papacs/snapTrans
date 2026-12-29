// Package localmt runs the optional offline preview independently of the
// final translation. It never receives screenshots or provider credentials.
package localmt

import (
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"snaptrans/internal/childprocess"
)

//go:embed worker.py
var script string

type Worker struct {
	lifetime     context.Context
	root, python string
	requests     chan request
}

type request struct {
	ctx       context.Context
	direction string
	lines     []string
	reply     chan []string
}

// Installed returns nil for a normal installation without the optional pack.
// Only the explicit installer writes the activation marker.
func Installed(lifetime context.Context) *Worker {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return nil
	}
	root := filepath.Join(base, "snapTrans", "local-translation", "v1")
	path, err := os.ReadFile(filepath.Join(root, "python.txt"))
	python := strings.TrimSpace(string(path))
	if err != nil || !filepath.IsAbs(python) || !strings.EqualFold(filepath.Base(python), "python.exe") {
		return nil
	}
	w := &Worker{lifetime: lifetime, root: root, python: python, requests: make(chan request)}
	go w.run()
	return w
}

// Translate returns nil if unavailable. An empty input warms the models.
// A canceled client can leave immediately while the worker drains its reply.
func (w *Worker) Translate(ctx context.Context, direction string, lines []string) []string {
	r := request{ctx, direction, lines, make(chan []string, 1)}
	select {
	case w.requests <- r:
	case <-ctx.Done():
		return nil
	case <-w.lifetime.Done():
		return nil
	}
	select {
	case output := <-r.reply:
		return output
	case <-ctx.Done():
	case <-w.lifetime.Done():
	}
	return nil
}

// One owner serializes JSONL, including idle release, process errors and exit.
func (w *Worker) run() {
	var p *process
	var idle <-chan time.Time
	var retryAfter time.Time
	for {
		select {
		case <-w.lifetime.Done():
			p.close()
			return
		case <-idle:
			p.close()
			p, idle = nil, nil
		case r := <-w.requests:
			if r.ctx.Err() != nil || time.Now().Before(retryAfter) {
				r.reply <- nil
				continue
			}
			if p == nil {
				p = w.start()
			}
			var out []string
			if p != nil {
				out = p.exchange(r)
			}
			if out == nil {
				p.close()
				p = nil
				retryAfter = time.Now().Add(10 * time.Second)
			}
			r.reply <- out
			idle = time.After(5 * time.Minute)
		}
	}
}

type process struct {
	cmd   *exec.Cmd
	in    io.WriteCloser
	out   *json.Decoder
	guard io.Closer
}

func (w *Worker) start() *process {
	cmd := exec.CommandContext(w.lifetime, w.python, "-I", "-S", "-B", "-u", "-c", script)
	cmd.Dir = w.root
	cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot"), "TEMP=" + os.TempDir(), "TMP=" + os.TempDir()}
	hideWindow(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil
	}
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		in.Close()
		return nil
	}
	guard, err := childprocess.Guard(cmd.Process)
	if err != nil {
		in.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil
	}
	return &process{cmd, in, json.NewDecoder(out), guard}
}

func (p *process) exchange(r request) []string {
	timer := time.AfterFunc(6*time.Second, func() { _ = p.cmd.Process.Kill() })
	defer timer.Stop()
	var output []string
	if json.NewEncoder(p.in).Encode(map[string]any{"direction": r.direction, "lines": r.lines}) != nil ||
		p.out.Decode(&output) != nil || len(output) != len(r.lines) {
		return nil
	}
	return output
}

func (p *process) close() {
	if p != nil {
		p.in.Close()
		_ = p.guard.Close()
		_ = p.cmd.Process.Kill()
		_ = p.cmd.Wait()
	}
}
