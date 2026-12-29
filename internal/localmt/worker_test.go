package localmt

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNoWorkerWithoutOptIn(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	require.Nil(t, Installed(context.Background()))
}

func TestInstalledWorker(t *testing.T) {
	if os.Getenv("SNAPTRANS_TEST_PREVIEW") == "" {
		t.Skip("requires optional local model pack")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	w := Installed(ctx)
	require.NotNil(t, w)
	start := time.Now()
	require.NotNil(t, w.Translate(ctx, "", nil))
	t.Log("warm", time.Since(start))
	for _, test := range []struct{ direction, source, expected string }{
		{"to-zh", "Please send the updated schedule by 15:30.", "15"},
		{"to-zh", "The review meeting is tomorrow morning.", "明"},
		{"to-en", "明天上午开会。", "morning"},
	} {
		start = time.Now()
		got := w.Translate(ctx, test.direction, []string{test.source})
		t.Log(got, time.Since(start))
		require.Len(t, got, 1)
		require.Contains(t, got[0], test.expected)
	}
	cancel()
	require.Nil(t, w.Translate(ctx, "to-zh", []string{"later"}))
}
