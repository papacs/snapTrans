package codex

import (
	"context"
	"log/slog"
	"time"
)

// Copy the signals for a single preparation under the pool lock. Closing
// the pool invalidates this lease without changing another caller's signals.
type warmHandoff struct {
	ready, runtimeReady, sessionStarting chan struct{}
	cancelWarm                           context.CancelFunc
	admittedEpoch                        uint64
}

// A process that has reached account/read is doing work the foreground
// request would have to repeat. Give that RPC a bounded head start, while
// reserving most of a short caller deadline for recovery and inference.
func (h warmHandoff) checkout(ctx context.Context, path, model string) (*connection, uint64, error) {
	if h.ready == nil {
		return takeWarm(ctx, path, model)
	}
	started := time.Now()
	for _, stage := range []struct {
		name  string
		done  <-chan struct{}
		limit time.Duration
	}{
		{"initialize", h.runtimeReady, 150 * time.Millisecond},
		{"account", h.sessionStarting, time.Second},
		{"session", nil, time.Second},
	} {
		limit := stage.limit
		if deadline, ok := ctx.Deadline(); ok {
			limit = min(limit, time.Until(deadline)/3)
		}
		timer := time.NewTimer(limit)
		select {
		case <-h.ready:
			timer.Stop()
			slog.Info("Codex prewarm wait", "elapsed_ms", time.Since(started).Milliseconds(), "stage", stage.name, "timeout", false)
			return takeWarm(ctx, path, model, h.admittedEpoch)
		case <-stage.done:
			timer.Stop()
		case <-timer.C:
			slog.Info("Codex prewarm wait", "elapsed_ms", time.Since(started).Milliseconds(), "stage", stage.name, "timeout", true)
			if stage.name == "account" {
				return h.recoverSlowAccount(ctx, path, model)
			}
			if h.cancelWarm != nil {
				h.cancelWarm()
			}
			return takeWarm(ctx, path, model, h.admittedEpoch)
		case <-ctx.Done():
			timer.Stop()
			return nil, h.admittedEpoch, ctx.Err()
		}
	}
	return takeWarm(ctx, path, model, h.admittedEpoch)
}

// A slow account/read may be nearly done or completely stuck. Let the usual
// cold fallback check its subscription without discarding that progress.
// Neither path receives input. Only the winning connection can start a turn.
func (h warmHandoff) recoverSlowAccount(ctx context.Context, path, model string) (*connection, uint64, error) {
	defer h.cancelWarm()
	epoch := h.admittedEpoch
	resolved, err := resolveExecutable(path)
	if err != nil {
		return nil, epoch, err
	}
	cold, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-h.ready:
			warmProcess.Lock()
			available := warmProcess.epoch == epoch && warmProcess.idle != nil && warmProcess.path == resolved
			warmProcess.Unlock()
			if available {
				cancel()
			}
		case <-cold.Done():
		}
	}()
	c, err := startRuntime(cold, path, resolved, model)
	if err == nil {
		stop := context.AfterFunc(cold, c.close)
		err = c.requireSubscription()
		if stop() && err == nil && cold.Err() == nil {
			c.ctx = ctx
			slog.Info("Codex account recovery", "winner", "foreground")
			return c, epoch, nil
		}
		c.close()
	}
	if ctx.Err() != nil {
		return nil, epoch, ctx.Err()
	}
	if cold.Err() != nil {
		slog.Info("Codex account recovery", "winner", "prewarm")
		return takeWarm(ctx, path, model, epoch)
	}
	return nil, epoch, err
}
