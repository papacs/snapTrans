package codex

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestForegroundReusesProcessWhilePreparationFinishes(t *testing.T) {
	for _, tc := range []struct {
		name, mode, instructions string
		processReady             bool
	}{
		{"thread", "prepared-handoff", "translate only", false},
		{"different direction", "prepared-handoff", "different translation direction", false},
		{"cold account", "prepared-account-handoff", "translate only", false},
		{"idle account", "prepared-account-handoff", "translate only", true},
		{"during fallback", "prepared-account-handoff", "translate only", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := fakeExecutable(t, tc.mode)
			marker := filepath.Join(t.TempDir(), "warm-ready")
			t.Setenv("SNAPTRANS_CODEX_FAKE_WARM_READY", marker)
			t.Setenv("SNAPTRANS_CODEX_FAKE_ATTEMPT", marker+".attempt")
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if tc.processReady {
				require.NoError(t, Warm(ctx, path))
			}
			warmed := make(chan error, 1)
			go func() { warmed <- WarmSession(ctx, path, "test-model", "translate only", "low") }()
			// File creation precedes the write. Wait for a readable PID rather
			// than racing an empty or temporarily locked file on Windows.
			var raw []byte
			require.Eventually(t, func() bool {
				data, err := os.ReadFile(marker)
				if err != nil || len(data) == 0 {
					return false
				}
				raw = data
				return true
			}, 5*time.Second, 10*time.Millisecond)
			pid, err := strconv.Atoi(string(raw))
			require.NoError(t, err)
			request, finish := DeferSessionRefill(ctx)
			defer finish()
			finished := make(chan error, 1)
			go func() {
				_, err := StreamFast(request, path, "test-model", tc.instructions, "source", "low", func(string) {})
				finished <- err
			}()
			require.Eventually(t, func() bool {
				warmProcess.Lock()
				defer warmProcess.Unlock()
				return warmProcess.active > 1
			}, time.Second, 5*time.Millisecond)
			// Simulate releasing the mouse shortly before the account check
			// or thread setup completes, beyond the process startup grace.
			if tc.name == "during fallback" {
				require.Eventually(t, func() bool {
					_, err := os.Stat(marker + ".fallback")
					return err == nil
				}, 4*time.Second, 10*time.Millisecond)
			} else {
				time.Sleep(250 * time.Millisecond)
			}
			require.NoError(t, os.WriteFile(marker+".release", nil, 0600))
			require.NoError(t, <-finished)
			require.NoError(t, <-warmed)
			borrowed, epoch, err := takeWarm(ctx, path, "")
			require.NoError(t, err)
			defer returnWarm(borrowed, borrowed.cmd.Path, epoch)
			require.Equal(t, pid, borrowed.cmd.Process.Pid, "keep the initialized process even if the prepared prompt differs")
			stats := preparedSessionStats(t, borrowed)
			require.Equal(t, float64(1), stats["turnStarts"], "only the foreground request may submit content")
		})
	}
}

func TestPreparationWaitIsBounded(t *testing.T) {
	for _, mode := range []string{"prewarm-session-hang", "prepared-account-hang"} {
		t.Run(mode, func(t *testing.T) { checkBoundedPreparation(t, mode) })
	}
}

func TestCancelDuringAccountRecoveryStopsBothProcesses(t *testing.T) {
	path := fakeExecutable(t, "prepared-account-handoff")
	marker := filepath.Join(t.TempDir(), "ready")
	t.Setenv("SNAPTRANS_CODEX_FAKE_WARM_READY", marker)
	t.Setenv("SNAPTRANS_CODEX_FAKE_ATTEMPT", marker+".attempt")
	parent, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	warmed := make(chan error, 1)
	go func() { warmed <- WarmSessionRequested(parent, path, "test-model", "translate only", "low") }()
	require.Eventually(t, func() bool { _, err := os.Stat(marker); return err == nil }, 4*time.Second, 10*time.Millisecond)
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := StreamFast(ctx, path, "test-model", "translate only", "source", "low", func(string) { t.Error("unexpected output") })
		done <- err
	}()
	require.Eventually(t, func() bool { _, err := os.Stat(marker + ".fallback"); return err == nil }, 4*time.Second, 10*time.Millisecond)
	cancel()
	require.ErrorIs(t, <-done, context.Canceled)
	require.ErrorIs(t, <-warmed, context.Canceled)
	warmProcess.Lock()
	defer warmProcess.Unlock()
	require.Nil(t, warmProcess.idle)
	require.Zero(t, warmProcess.active)
}

func checkBoundedPreparation(t *testing.T, mode string) {
	path := fakeExecutable(t, mode)
	marker := filepath.Join(t.TempDir(), "attempt")
	t.Setenv("SNAPTRANS_CODEX_FAKE_ATTEMPT", marker)
	warmCtx, cancelWarm := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelWarm()
	warmed := make(chan error, 1)
	go func() { warmed <- WarmSession(warmCtx, path, "test-model", "translate only", "low") }()
	require.Eventually(t, func() bool { _, err := os.Stat(marker); return err == nil }, 5*time.Second, 10*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := StreamFast(ctx, path, "test-model", "translate only", "source", "low", func(string) {})
	require.NoError(t, err)
	require.Equal(t, "[1] 你好", output)
	require.ErrorIs(t, <-warmed, context.Canceled)
	require.NoError(t, ctx.Err(), "hung session preparation must leave time for foreground recovery")
}

func TestClosedIdleRuntimeDropsItsRetentionTimer(t *testing.T) {
	path := fakeExecutable(t, "fast")
	require.NoError(t, Warm(context.Background(), path))
	CloseIdle()
	warmProcess.Lock()
	defer warmProcess.Unlock()
	require.Nil(t, warmProcess.idle)
	require.Nil(t, warmProcess.timer, "a stopped timer closure must not retain the closed runtime and its buffers")
}

func TestExpiredOldIdleTimerCannotCloseReturnedRuntime(t *testing.T) {
	path := fakeExecutable(t, "fast")
	require.NoError(t, Warm(context.Background(), path))
	warmProcess.Lock()
	first, oldTimer := warmProcess.idle, warmProcess.timer
	warmProcess.Unlock()
	// Reproduce an old AfterFunc callback that has already been scheduled,
	// then paused before acquiring the pool lock. Timer.Stop cannot stop it.
	queued, release, expired := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		close(queued)
		<-release
		expireWarm(first, oldTimer)
		close(expired)
	}()
	<-queued
	borrowed, epoch, err := takeWarm(context.Background(), path, "")
	require.NoError(t, err)
	require.Same(t, first, borrowed)
	returnWarm(borrowed, borrowed.cmd.Path, epoch)
	warmProcess.Lock()
	currentTimer := warmProcess.timer
	warmProcess.Unlock()
	defer currentTimer.Stop()
	close(release)
	<-expired
	warmProcess.Lock()
	current, timer := warmProcess.idle, warmProcess.timer
	warmProcess.Unlock()
	require.Same(t, first, current, "an old idle lease must not close the reused process")
	require.Same(t, currentTimer, timer)
	require.Nil(t, first.cmd.ProcessState)
	expireWarm(first, currentTimer)
	warmProcess.Lock()
	current, timer = warmProcess.idle, warmProcess.timer
	warmProcess.Unlock()
	require.Nil(t, current)
	require.Nil(t, timer)
	require.NotNil(t, first.cmd.ProcessState, "the current timer must still release its own process")
}

func TestColdSuccessfulRequestPreparesItsActualNextSession(t *testing.T) {
	path := fakeExecutable(t, "prepared")
	key := sessionKey{model: "test-model", instructions: "translate to English", effort: "low"}
	ctx, finish := DeferSessionRefill(context.Background())
	defer finish()
	_, err := StreamFast(ctx, path, key.model, key.instructions, "source", key.effort, func(string) {})
	require.NoError(t, err)
	warmProcess.Lock()
	first := warmProcess.idle
	warmProcess.Unlock()
	require.NotNil(t, first)
	finish()
	require.Eventually(t, func() bool {
		warmProcess.Lock()
		defer warmProcess.Unlock()
		return !warmProcess.warming && warmProcess.idle == first && first.hasPreparedSession(key)
	}, 5*time.Second, 10*time.Millisecond, "a cold successful translation must recover preparation using its actual direction and prompt")
	borrowed, epoch, err := takeWarm(context.Background(), path, "")
	require.NoError(t, err)
	defer returnWarm(borrowed, borrowed.cmd.Path, epoch)
	stats := preparedSessionStats(t, borrowed)
	require.Equal(t, float64(2), stats["threadStarts"])
	require.Equal(t, float64(1), stats["turnStarts"], "refill prepares an unused thread without resending content")
}

func TestResponseIdleDeadlineExcludesLocalInputPreparation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := streamFast(ctx, fakeExecutable(t, "slow-input"), "test-model", "translate only", "source", "low", 150*time.Millisecond, func(string) {})
	require.NoError(t, err)
	require.Equal(t, "[1] 你好", output)
}

func TestLocalInputPreparationStillHonorsOverallDeadline(t *testing.T) {
	path := fakeExecutable(t, "input-prep-hang")
	require.NoError(t, WarmSession(context.Background(), path, "test-model", "translate only", "low"))
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	_, err := streamFast(ctx, path, "test-model", "translate only", "source", "low", 50*time.Millisecond, func(string) {})
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
