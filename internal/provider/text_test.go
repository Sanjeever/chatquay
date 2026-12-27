package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestBufferedTools(t *testing.T) {
	for _, tc := range []struct {
		api  workspace.API
		body string
	}{
		{workspace.ChatCompletions, `{"choices":[{"message":{"content":"answer","reasoning_content":"why","tool_calls":[{"id":"c","function":{"name":"lookup","arguments":"{}"}}]}}],"usage":{"prompt_tokens":10,"completion_tokens":5,"prompt_tokens_details":{"cached_tokens":4}}}`},
		{workspace.Responses, `{"status":"completed","output":[{"type":"reasoning","summary":[{"text":"why"}]},{"type":"message","content":[{"type":"output_text","text":"answer"}]},{"type":"function_call","name":"lookup","arguments":"{}","call_id":"c"}],"usage":{"input_tokens":10,"output_tokens":5,"input_tokens_details":{"cached_tokens":4}}}`},
		{workspace.Messages, `{"content":[{"type":"thinking","thinking":"why","signature":"signed"},{"type":"text","text":"answer"},{"type":"tool_use","id":"c","name":"lookup","input":{}}],"usage":{"input_tokens":3,"cache_creation_input_tokens":3,"cache_read_input_tokens":4,"output_tokens":5}}`},
		{workspace.Gemini, `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"why","thought":true},{"text":"answer"},{"functionCall":{"name":"lookup","id":"c","args":{}}}]}}],"usageMetadata":{"promptTokenCount":10,"cachedContentTokenCount":4,"candidatesTokenCount":5}}`},
	} {
		t.Run(string(tc.api), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				if r.Header.Get("Accept") != "application/json" || strings.Contains(string(raw), "stream_options") || (tc.api != workspace.Gemini && !strings.Contains(string(raw), `"stream":false`)) {
					t.Error("unexpected streaming request")
				}
				io.WriteString(w, tc.body)
			}))
			defer server.Close()
			cfg := workspace.Provider{API: tc.api, Endpoint: server.URL, Buffered: true}
			var delta Delta
			round, err := New().Stream(t.Context(), cfg, "", Input{Model: "fixture"}, nil, func(d Delta) error { delta.Text += d.Text; delta.Reasoning += d.Reasoning; return nil })
			if err != nil || delta.Text != "answer" || delta.Reasoning != "why" || len(round.Calls) != 1 || round.Usage.Total != 15 || round.Usage.Input != 10 || round.Usage.CacheRead != 4 {
				t.Fatal(delta, round, err)
			}
			round.Calls[0].Output = "tool result"
			next, err := round.Continue(tc.api, nil)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(next)
			if err != nil || !strings.Contains(string(encoded), "tool result") {
				t.Fatal(err)
			}
		})
	}
}
