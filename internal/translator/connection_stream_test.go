package translator

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPingChecksActualStreamingWithSyntheticContent(t *testing.T) {
	for _, tc := range []struct {
		name     string
		image    bool
		answer   string
		succeeds bool
	}{
		{"text", false, "OK", true}, {"image", true, "red", true}, {"wrong color", true, "green", false}, {"no text", false, "", false}, {"truncated", false, "OK", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Stream   bool
					Messages json.RawMessage
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
					return
				}
				if !req.Stream {
					t.Error("non-streaming probe")
				}
				messages := string(req.Messages)
				if strings.Contains(messages, "secret-instructions") || strings.Contains(messages, "secret-term") || strings.Contains(messages, "data:image/png;base64,") != tc.image {
					t.Error("unexpected probe content")
				}
				w.Header().Set("Content-Type", "text/event-stream")
				reason := "stop"
				if tc.name == "truncated" {
					reason = ""
				}
				writeBoundaryChunk(w, tc.answer, reason)
				fmt.Fprint(w, "data: [DONE]\n\n")
			}))
			defer server.Close()
			client := NewOpenAICompatible(Options{APIKey: "test", BaseURL: server.URL, Model: "test", SystemPrompt: "secret-instructions", Glossary: "secret-term"})
			err := client.Ping(context.Background(), tc.image)
			if tc.succeeds {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
