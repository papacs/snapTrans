//go:build windows

package capture

import (
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMonitorCallbackKeepsEachEnumerationIndependent(t *testing.T) {
	var first, second []monitorEntry
	rect := winRect{Left: -2560, Top: -100, Right: 0, Bottom: 1340}
	collectMonitor(1, 0, &rect, &first)
	rect = winRect{Right: 1920, Bottom: 1080}
	collectMonitor(2, 0, &rect, &second)
	collectMonitor(2, 0, &rect, &first)
	require.Len(t, first, 2)
	require.Equal(t, int32(-2560), first[0].rect.Left)
	require.Equal(t, first[1:], second)
}

// Exercise the real Windows callback more times than the runtime's finite
// callback table permits. This reads monitor geometry only, never screen pixels.
func TestRepeatedMonitorEnumeration(t *testing.T) {
	if testing.Short() {
		t.Skip("native monitor enumeration stress test")
	}
	displays, err := physicalMonitors()
	if err != nil {
		t.Skipf("no interactive desktop: %v", err)
	}
	t.Logf("Active displays: %+v", displays)
	const workers = 4
	failures := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1024; j++ {
				entries, err := enumerateMonitors()
				if err != nil {
					failures <- err
					return
				}
				for _, m := range entries {
					if m.handle == 0 || m.rect.Right <= m.rect.Left || m.rect.Bottom <= m.rect.Top {
						failures <- errors.New("invalid monitor bounds")
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
}
