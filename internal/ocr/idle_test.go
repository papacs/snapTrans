package ocr

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/config"
)

func isSleeping(w *Worker) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return !w.ready && w.cmd == nil && w.idleTimer == nil
}

func TestIdleReleaseCannotInterruptActiveOrQueuedRecognition(t *testing.T) {
	w := NewRapidOCRWorker("", time.Second)
	defer w.Close()
	w.ready = true
	w.beginUse()
	w.SetIdleTimeout(10 * time.Millisecond)
	w.beginUse()
	w.endUse()
	require.Never(t, func() bool { return isSleeping(w) }, 40*time.Millisecond, time.Millisecond)
	w.endUse()
	require.Eventually(t, func() bool { return isSleeping(w) }, time.Second, time.Millisecond)
	require.False(t, w.closed)
}

func TestIdleTimeoutCoversBothModelsAndHonorsChanges(t *testing.T) {
	pair := NewWorkerForLanguage("", time.Second, "auto")
	defer pair.Close()
	for _, w := range pair.pair {
		w.ready = true
	}
	pair.SetIdleTimeout(time.Hour)
	pair.SetIdleTimeout(0)
	for _, w := range pair.pair {
		require.Nil(t, w.idleTimer)
		require.True(t, w.ready)
	}
	pair.SetIdleTimeout(15 * time.Millisecond)
	require.Eventually(t, func() bool { return isSleeping(pair.pair[0]) && isSleeping(pair.pair[1]) }, time.Second, time.Millisecond)
	for _, w := range pair.pair {
		w.ready = true
	}
	pair.SetIdleTimeout(time.Hour)
	pair.Close()
	for _, w := range pair.pair {
		require.True(t, isSleeping(w))
		require.ErrorContains(t, w.Start(context.Background()), "closed")
	}
}

// Only the worker created by this test is interrupted. Never enumerate or
// touch an installed application's processes.
func TestLocalWorkerSleepAndRecovery(t *testing.T) {
	path, exe := os.Getenv("SNAPTRANS_BENCH_IMAGE"), os.Getenv("SNAPTRANS_OCR_EXE")
	if os.Getenv("SNAPTRANS_TEST_OCR_RECOVERY") != "1" || path == "" || exe == "" {
		t.Skip("needs synthetic fixture and local OCR")
	}
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	idle := 120 * time.Millisecond
	if os.Getenv("SNAPTRANS_TEST_FULL_IDLE") == "1" {
		idle = time.Duration(config.Default().OCRIdleMinutes) * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), idle+40*time.Second)
	defer cancel()
	w := NewRapidOCRWorker(exe, 15*time.Second)
	defer w.Close()
	w.SetIdleTimeout(idle)
	input := ImageFromBytes(raw)
	reference, err := w.RunImage(ctx, input)
	require.NoError(t, err)
	require.NotEmpty(t, reference.Blocks)
	started := time.Now()
	require.Eventually(t, func() bool { return isSleeping(w) }, idle+4*time.Second, 50*time.Millisecond)
	elapsed := time.Since(started)
	require.GreaterOrEqual(t, elapsed, idle-20*time.Millisecond)
	t.Logf("idle child exited after %s, worker is reusable", elapsed)
	w.SetIdleTimeout(time.Minute)
	require.NoError(t, w.Start(ctx))
	next, err := w.RunImage(ctx, input)
	require.NoError(t, err)
	require.Equal(t, reference, next)
	w.mu.Lock()
	child := w.cmd.Process
	w.mu.Unlock()
	require.NoError(t, child.Kill())
	recovered, retried, err := w.RunWithRecovery(ctx, input)
	require.True(t, retried)
	require.NoError(t, err)
	require.Equal(t, reference, recovered)
	t.Logf("wake and recovery matched all %d text boxes", len(reference.Blocks))
}
