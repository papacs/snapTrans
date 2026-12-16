package ocr

import (
	"log/slog"
	"time"
)

// SetIdleTimeout changes the lifetime of the child process only. A sleeping
// worker can be started again, unlike a closed worker. Zero keeps it warm.
func (w *Worker) SetIdleTimeout(timeout time.Duration) {
	if w.pair[0] != nil {
		for _, engine := range w.pair {
			engine.SetIdleTimeout(timeout)
		}
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.idleTimeout != timeout {
		w.idleTimeout = timeout
		w.scheduleIdleLocked()
	}
}

// Count queued requests too. Starting the worker from an active request is
// nested, so initialization finishing must not arm a timer during recognition.
func (w *Worker) beginUse() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopIdleLocked()
	w.users++
}

func (w *Worker) endUse() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.users--
	if w.users == 0 {
		w.scheduleIdleLocked()
	}
}

func (w *Worker) stopIdleLocked() {
	if w.idleTimer != nil {
		w.idleTimer.Stop()
		w.idleTimer = nil
	}
}

func (w *Worker) scheduleIdleLocked() {
	w.stopIdleLocked()
	if w.closed || !w.ready || w.users != 0 || w.idleTimeout <= 0 {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(w.idleTimeout, func() {
		w.mu.Lock()
		// Stop may lose a race with a callback already waiting for the lock.
		if timer != w.idleTimer || w.users != 0 || w.closed {
			w.mu.Unlock()
			return
		}
		w.closeProcessLocked()
		w.mu.Unlock()
		slog.Info("OCR engine released after inactivity")
	})
	w.idleTimer = timer
}
