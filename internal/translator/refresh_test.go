package translator

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRefreshReplacesOnlySuccessfulMemo(t *testing.T) {
	for _, mode := range []string{"image", "text"} {
		t.Run(mode, func(t *testing.T) {
			var calls atomic.Int32
			prefix := ""
			if mode == "text" {
				prefix = "[1] "
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := calls.Add(1)
				w.Header().Set("Content-Type", "text/event-stream")
				if n == 3 {
					fmt.Fprint(w, "data: INVALID\n\n")
					return
				}
				fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":\"%s译文%d\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", prefix, n)
			}))
			defer server.Close()
			client := NewOpenAICompatible(Options{APIKey: "test", BaseURL: server.URL, Model: "test"})
			input := testScreenshot(t)
			for _, tc := range []struct {
				fresh    bool
				expected string
			}{{false, "译文1"}, {true, "译文2"}, {false, "译文2"}, {true, ""}, {false, "译文2"}} {
				ctx := context.Background()
				if tc.fresh {
					ctx = WithFreshTranslation(ctx)
				}
				var got string
				token := func(s string) { got += s }
				var err error
				if mode == "image" {
					err = client.TranslateImage(ctx, input, DirectionToChinese, func(Direction) {}, token)
				} else {
					err = client.Translate(ctx, "test", DirectionToChinese, token)
				}
				if tc.expected == "" {
					require.Error(t, err)
				} else {
					require.NoError(t, err)
					tc.expected = prefix + tc.expected
				}
				require.Equal(t, tc.expected, got)
			}
			require.EqualValues(t, 3, calls.Load())
		})
	}
}

func TestVisionStreamsFirstHeaderlessWordBeforeEnd(t *testing.T) {
	first := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		writeBoundaryChunk(w, "发票", "")
		w.(http.Flusher).Flush()
		select {
		case <-first:
		case <-time.After(3 * time.Second):
			t.Error("buffered the first visible word")
		}
		writeBoundaryChunk(w, "金额", "stop")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()
	client := NewOpenAICompatible(Options{APIKey: "test", BaseURL: server.URL, Model: "test"})
	var got string
	err := client.TranslateImage(context.Background(), testScreenshot(t), DirectionAuto, func(Direction) {}, func(token string) {
		got += token
		if got == "发票" {
			close(first)
		}
	})
	require.NoError(t, err)
	require.Equal(t, "发票金额", got)
}
