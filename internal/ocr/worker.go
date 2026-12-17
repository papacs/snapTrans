package ocr

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// errWorkerInterrupted marks a broken request/response pipe. A caller can
// retry this read-only operation once within its original deadline.
var errWorkerInterrupted = errors.New("OCR worker pipe interrupted")

// Worker keeps a single RapidOCR-json process alive and feeds it base64
// images through stdin. RapidOCR-json v0.2.0 runs in an infinite loop when
// started without an image path: it prints "OCR init completed." and then
// reads one JSON command per line, answering each with one JSON result.
// Keeping the process alive avoids the per-selection cold start.
type Worker struct {
	// Only automatic mode owns two independent local engines.
	pair       [2]*Worker
	executable string
	language   string
	timeout    time.Duration

	mu           sync.Mutex
	cmd          *exec.Cmd
	stdin        io.WriteCloser
	stdout       io.Reader
	processGuard io.Closer
	ready        bool
	closed       bool
	users        int
	idleTimeout  time.Duration
	idleTimer    *time.Timer

	// RapidOCR exposes a line-oriented request/response protocol over one
	// stdin/stdout pair. These context-aware gates prevent two callers from
	// consuming each other's response and avoid the goroutine leak caused by
	// waiting on a sync.Mutex after the caller has already cancelled.
	startGate chan struct{}
	runGate   chan struct{}
}

func NewRapidOCRWorker(path string, timeout time.Duration) *Worker {
	return NewWorkerForLanguage(path, timeout, "default")
}

func NewWorkerForLanguage(path string, timeout time.Duration, language string) *Worker {
	if language == "auto" {
		return &Worker{pair: [2]*Worker{NewRapidOCRWorker(path, timeout), NewWorkerForLanguage(path, timeout, "th")}}
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Worker{
		executable: path,
		language:   language,
		timeout:    timeout,
		startGate:  newWorkerGate(),
		runGate:    newWorkerGate(),
	}
}

func newWorkerGate() chan struct{} {
	gate := make(chan struct{}, 1)
	gate <- struct{}{}
	return gate
}

func acquireWorkerGate(ctx context.Context, gate chan struct{}) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-gate:
		// Cancellation can become ready at the same time as the gate. Never
		// let that request start OCR or consume the next request's slot.
		if err := ctx.Err(); err != nil {
			releaseWorkerGate(gate)
			return err
		}
		return nil
	}
}

func releaseWorkerGate(gate chan struct{}) {
	gate <- struct{}{}
}

func (w *Worker) acquireStart(ctx context.Context) error {
	return acquireWorkerGate(ctx, w.startGate)
}

func (w *Worker) releaseStart() {
	releaseWorkerGate(w.startGate)
}

func (w *Worker) acquireRun(ctx context.Context) error {
	return acquireWorkerGate(ctx, w.runGate)
}

func (w *Worker) releaseRun() {
	releaseWorkerGate(w.runGate)
}

// SetExecutable updates the configured OCR executable path. The change
// takes effect on the next (re)start.
func (w *Worker) SetExecutable(path string) {
	if w.pair[0] != nil {
		for _, engine := range w.pair {
			engine.SetExecutable(path)
		}
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.executable = path
}

// Start launches the OCR process and blocks until it has initialized. It
// is safe to call concurrently: concurrent callers wait for the in-flight
// start and return once the worker is ready.
func (w *Worker) Start(ctx context.Context) error {
	if w.pair[0] != nil {
		return w.startPair(ctx, (*Worker).Start)
	}
	w.beginUse()
	defer w.endUse()
	if err := w.acquireStart(ctx); err != nil {
		return err
	}
	defer w.releaseStart()

	w.mu.Lock()
	closed := w.closed
	alreadyReady := w.ready
	w.mu.Unlock()
	if closed {
		return errors.New("ocr worker is closed")
	}
	if alreadyReady {
		return nil
	}
	return w.startProcess(ctx)
}

func (w *Worker) startProcess(ctx context.Context) error {
	w.mu.Lock()
	w.closeProcessLocked()
	configuredPath := w.executable
	w.mu.Unlock()

	cwd, _ := os.Getwd()
	executable, _ := os.Executable()
	resolved, err := ResolveExecutablePath(configuredPath, cwd, executable)
	if err != nil {
		return err
	}

	// Startup cancellation is handled explicitly below. The child must not be
	// tied to the short-lived warm-up context after it reports ready.
	cmd, err := workerCommand(context.Background(), resolved, w.language)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("ocr worker: stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("ocr worker: stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("ocr worker: stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ocr worker: start: %w", err)
	}
	guard, err := guardOCRProcess(cmd.Process)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return fmt.Errorf("ocr worker: guard process: %w", err)
	}

	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		_ = guard.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return errors.New("ocr worker is closed")
	}
	w.cmd = cmd
	w.stdin = stdin
	w.stdout = stdout
	w.processGuard = guard
	w.mu.Unlock()
	go func() { _, _ = io.Copy(io.Discard, stderr) }()

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)

	initDone := make(chan struct{})
	initErr := make(chan error, 1)
	go func() {
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			if strings.Contains(strings.ToLower(line), "init completed") {
				close(initDone)
				return
			}
		}
		if err := scanner.Err(); err != nil {
			initErr <- err
			return
		}
		initErr <- errors.New("ocr worker: process exited during initialization")
	}()

	select {
	case <-ctx.Done():
		w.stopProcess()
		return ctx.Err()
	case err := <-initErr:
		w.stopProcess()
		return err
	case <-initDone:
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.cmd != cmd {
		return errors.New("ocr worker stopped during initialization")
	}
	w.ready = true
	return nil
}

func workerCommand(ctx context.Context, resolvedExecutable, language string) (*exec.Cmd, error) {
	cmd := exec.CommandContext(ctx, resolvedExecutable, "--ensureAscii=1")
	cmd.Dir = filepath.Dir(resolvedExecutable)
	if language == "th" {
		if err := configureThaiOCR(cmd); err != nil {
			return nil, err
		}
	} else {
		configureOCRRuntime(cmd)
	}
	configureOCRCommand(cmd)
	return cmd, nil
}

// Run submits the image data URL and returns the parsed result. It waits
// for the worker to be ready first, so the first request may also perform
// the initial process warm-up.
func (w *Worker) Run(ctx context.Context, imageDataURL string) (Result, error) {
	return w.RunImage(ctx, ImageFromDataURL(imageDataURL))
}

// RunWithRecovery is for persistent engines. A broken pipe means that this
// worker discarded its child. Retry once on a clean process within the caller's
// OCR deadline. Cancellations, timeouts and parse errors never trigger a restart.
func (w *Worker) RunWithRecovery(ctx context.Context, input ImageInput) (result Result, retried bool, err error) {
	result, err = w.RunImage(ctx, input)
	if !errors.Is(err, errWorkerInterrupted) {
		return result, false, err
	}
	if err := ctx.Err(); err != nil {
		return Result{}, false, err
	}
	result, err = w.RunImage(ctx, input)
	return result, true, err
}

func (w *Worker) RunImage(ctx context.Context, input ImageInput) (Result, error) {
	// Defer preparation until an engine owns the pipe. Both language models
	// can safely write the same immutable command to their separate pipes.
	prepare := sync.OnceValues(input.command)
	if w.pair[0] != nil {
		return w.runPair(ctx, func(engine *Worker, ctx context.Context) (Result, error) {
			return engine.runCommand(ctx, prepare)
		})
	}
	// A quality pass shares the original request deadline. Recovery from a
	// broken pipe remains separate and is never triggered by a failed refinement.
	ctx, cancel := w.runContext(ctx)
	defer cancel()
	var prepared *preparedCrop
	bundled := false
	first, err := w.runCommand(ctx, func() (imageCommand, error) {
		bundled = w.language != "th" && w.usesBundledModels()
		if bundled {
			prepared = prepareCrop(ctx, &input)
			if prepared != nil {
				return prepared.command, nil
			}
		}
		return prepare()
	})
	if err != nil || !bundled {
		return first, err
	}
	if prepared != nil {
		first = prepared.restore(first)
		weak := len(first.Blocks) == 0 || meanScore(first) < .65
		checkFraction := prepared.subpixel && !weak && slices.ContainsFunc(first.Blocks, suspectFraction)
		checkLabels := prepared.subpixel && hasUncertainLabel(first)
		if weak || checkLabels || checkFraction {
			// Share the same single optional read and request deadline.
			if retry, stop := optionalReadContext(ctx); retry != nil {
				defer stop()
				next := prepare
				if checkFraction {
					next = func() (imageCommand, error) { return fractionCommand(retry, input.crop) }
				}
				raw, err := w.runCommand(retry, next)
				if err == nil && retry.Err() == nil {
					if checkFraction {
						return verifyFractions(first, raw), nil
					}
					if weak && meanScore(raw) > meanScore(first) {
						return raw, nil
					}
					if checkLabels {
						return verifySubpixelLabels(first, raw), nil
					}
				}
			}
		}
		return first, ctx.Err()
	}
	return refineRecognition(ctx, input, first, func(ctx context.Context, next ImageInput) (Result, error) {
		return w.runCommand(ctx, next.command)
	})
}

func (w *Worker) usesBundledModels() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	// Only a verified runtime profile appends this flag to workerCommand.
	return w.ready && w.cmd != nil && len(w.cmd.Args) > 0 && w.cmd.Args[len(w.cmd.Args)-1] == "--models=."
}

func (w *Worker) runCommand(ctx context.Context, prepare func() (imageCommand, error)) (result Result, err error) {
	startedAt := time.Now()
	var queueElapsed, startupElapsed, prepareElapsed, exchangeElapsed, parseElapsed time.Duration
	var imageWidth, imageHeight, imageSize int
	defer func() {
		slog.Info("OCR engine request", "mode", "persistent", "queue_ms", queueElapsed.Milliseconds(),
			"startup_ms", startupElapsed.Milliseconds(), "prepare_ms", prepareElapsed.Milliseconds(),
			"recognize_ms", exchangeElapsed.Milliseconds(), "parse_ms", parseElapsed.Milliseconds(),
			"total_ms", time.Since(startedAt).Milliseconds(), "image_width", imageWidth,
			"image_height", imageHeight, "image_bytes", imageSize, "success", err == nil)
	}()
	runCtx, cancel := w.runContext(ctx)
	defer cancel()
	w.beginUse()
	defer w.endUse()
	queueErr := w.acquireRun(runCtx)
	queueElapsed = time.Since(startedAt)
	if queueErr != nil {
		return Result{}, queueErr
	}
	defer w.releaseRun()

	startupStarted := time.Now()
	if err := w.ensureReady(runCtx); err != nil {
		startupElapsed = time.Since(startupStarted)
		return Result{}, err
	}
	startupElapsed = time.Since(startupStarted)
	if err := runCtx.Err(); err != nil {
		return Result{}, err
	}

	w.mu.Lock()
	if !w.ready || w.stdin == nil || w.stdout == nil {
		w.mu.Unlock()
		return Result{}, errors.New("ocr worker is not ready")
	}
	stdin := w.stdin
	stdout := w.stdout
	w.mu.Unlock()

	prepareStarted := time.Now()
	command, err := prepare()
	if err != nil {
		return Result{}, err
	}
	imageWidth, imageHeight, imageSize = command.width, command.height, command.size
	prepareElapsed = time.Since(prepareStarted)
	if err := runCtx.Err(); err != nil {
		return Result{}, err
	}

	type output struct {
		data []byte
		err  error
	}
	resultCh := make(chan output, 1)
	exchangeStarted := time.Now()
	go func() {
		if err := command.writeTo(stdin); err != nil {
			resultCh <- output{err: fmt.Errorf("ocr worker: write command: %w", err)}
			return
		}
		raw, err := readOneResult(stdout)
		resultCh <- output{data: raw, err: err}
	}()

	select {
	case <-runCtx.Done():
		exchangeElapsed = time.Since(exchangeStarted)
		// A request already written to the stream cannot be abandoned safely:
		// its late response would otherwise be consumed by the next capture.
		// Let the next capture wake a clean process, never restart on Escape.
		w.stopProcess()
		if errors.Is(runCtx.Err(), context.Canceled) {
			return Result{}, runCtx.Err()
		}
		return Result{}, fmt.Errorf("RapidOCR timed out after %s: %w", w.timeout, runCtx.Err())
	case out := <-resultCh:
		exchangeElapsed = time.Since(exchangeStarted)
		if out.err != nil {
			w.stopProcess()
			if err := runCtx.Err(); err != nil {
				return Result{}, err
			}
			return Result{}, fmt.Errorf("%w: %w", errWorkerInterrupted, out.err)
		}
		if err := runCtx.Err(); err != nil {
			return Result{}, err
		}
		parseStarted := time.Now()
		result, err = ExtractResultFromJSON(out.data, imageWidth, imageHeight)
		parseElapsed = time.Since(parseStarted)
		return result, err
	}
}

// readOneResult reads from the given reader until a complete JSON result is
// available. RapidOCR-json may print banner lines before the result and the
// result itself may be formatted across multiple lines, so lines are
// accumulated until the JSON braces balance.
func readOneResult(reader io.Reader) ([]byte, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)

	var buffer []byte
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if len(buffer) == 0 && !strings.HasPrefix(line, "{") && !strings.HasPrefix(line, "[") {
			continue
		}
		buffer = append(buffer, line...)
		if jsonBalanced(string(buffer)) {
			return buffer, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return nil, errors.New("ocr worker: process exited before returning a result")
}

// jsonBalanced reports whether the braces and brackets in the given bytes
// are balanced, ignoring braces inside string literals.
func jsonBalanced(raw string) bool {
	depth := 0
	inString := false
	escaped := false
	for _, char := range raw {
		if inString {
			if escaped {
				escaped = false
				continue
			}
			switch char {
			case '\\':
				escaped = true
			case '"':
				inString = false
			}
			continue
		}
		switch char {
		case '"':
			inString = true
		case '{', '[':
			depth++
		case '}', ']':
			depth--
		}
	}
	return !inString && depth == 0
}

func (w *Worker) runContext(ctx context.Context) (context.Context, context.CancelFunc) {
	timeout := w.timeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < timeout {
			timeout = remaining
		}
	}
	if timeout <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, timeout)
}

func (w *Worker) ensureReady(ctx context.Context) error {
	w.mu.Lock()
	ready := w.ready
	w.mu.Unlock()
	if ready {
		return nil
	}
	return w.Start(ctx)
}

// Restart terminates the current process (if any) and starts a fresh one.
func (w *Worker) Restart(ctx context.Context) error {
	if w.pair[0] != nil {
		return w.startPair(ctx, (*Worker).Restart)
	}
	if err := w.acquireRun(ctx); err != nil {
		return err
	}
	defer w.releaseRun()
	w.stopProcess()
	return w.Start(ctx)
}

// Close terminates the worker process and releases resources.
func (w *Worker) Close() {
	if w.pair[0] != nil {
		for _, engine := range w.pair {
			engine.Close()
		}
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
	w.closeProcessLocked()
}

func (w *Worker) stopProcess() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closeProcessLocked()
}

func (w *Worker) closeProcessLocked() {
	w.stopIdleLocked()
	// Stop the reader before closing the write end. A large request can
	// still be blocked writing to a full pipe when the user presses Esc.
	if w.processGuard != nil {
		_ = w.processGuard.Close()
		w.processGuard = nil
	}
	if w.cmd != nil {
		_ = w.cmd.Process.Kill()
	}
	if w.stdin != nil {
		_ = w.stdin.Close()
		w.stdin = nil
	}
	if w.cmd != nil {
		_ = w.cmd.Wait()
		w.cmd = nil
	}
	w.stdout = nil
	w.ready = false
}
