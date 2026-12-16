package logfile

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestErrorClassExcludesRawProviderOutput(t *testing.T) {
	require.Equal(t, "deadline", ErrorClass(fmt.Errorf("private sample: %w", context.DeadlineExceeded)))
	require.Equal(t, "error", ErrorClass(fmt.Errorf("invalid credentials TEST_SECRET\nuser text")))
	require.Equal(t, "network", ErrorClass(&url.Error{Op: "Post", URL: "https://example.invalid/?secret=test", Err: fmt.Errorf("example")}))
}
