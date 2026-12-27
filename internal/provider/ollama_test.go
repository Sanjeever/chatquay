package provider

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestOllamaChat(t *testing.T) {
	ctx := t.Context()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			io.WriteString(w, `{"models":[{"name":"local:latest"}]}`)
		case "/api/chat":
			body, err := io.ReadAll(r.Body)
			if err != nil || !json.Valid(body) || !strings.Contains(string(body), `"num_predict":24`) {
				t.Errorf("request %s: %v", body, err)
			}
			if strings.Contains(string(body), `"stream":false`) {
				io.WriteString(w, `{"message":{"content":"Title"},"done":true}`)
				return
			}
			for _, want := range []string{`"images":["YWJj"]`, `"think":true`, `"type":"function"`, `"role":"system"`} {
				if !strings.Contains(string(body), want) {
					t.Errorf("missing %s in %s", want, body)
				}
			}
			io.WriteString(w, `{"message":{"thinking":"thinking"}}
{"message":{"content":"see","tool_calls":[{"function":{"name":"lookup","arguments":{"n":1}}}]}}
{"done":true,"prompt_eval_count":13,"eval_count":4}
`)
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	client := New()
	cfg := workspace.Provider{Endpoint: server.URL, API: workspace.Ollama}
	models, err := client.Models(ctx, cfg, "")
	if err != nil || len(models) != 1 || models[0] != "local:latest" {
		t.Fatalf("%v %v", models, err)
	}
	input := Input{Model: models[0], Instruction: "system text", Effort: "true", Assistant: workspace.Assistant{MaxOutput: 24},
		Tools: []Tool{{Name: "lookup", Schema: json.RawMessage(`{"type":"object"}`)}}}
	history := History(cfg.API, []workspace.HistoryMessage{{Role: workspace.User, Text: "ask", Attachments: []workspace.Attachment{{MIME: "image/png", Data: []byte("abc")}}}})
	var reply Delta
	round, err := client.Stream(ctx, cfg, "", input, history, func(d Delta) error { reply.Text += d.Text; reply.Reasoning += d.Reasoning; return nil })
	if err != nil || reply.Text != "see" || reply.Reasoning != "thinking" || round.Usage.Total != 17 || len(round.Calls) != 1 || round.Calls[0].Arguments != `{"n":1}` {
		t.Fatalf("%+v %+v %v", reply, round, err)
	}
	round.Calls[0].Output = "result"
	next, err := round.Continue(cfg.API, history)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(next)
	if err != nil || !strings.Contains(string(raw), `"tool_name":"lookup"`) || !strings.Contains(string(raw), `"content":"result"`) || !strings.Contains(string(raw), `"thinking":"thinking"`) {
		t.Fatalf("%s %v", raw, err)
	}
	title, err := client.Text(ctx, cfg, "", models[0], "", "hello", 24)
	if err != nil || title != "Title" {
		t.Fatalf("%s %v", title, err)
	}
}

func TestOllamaIncomplete(t *testing.T) {
	for _, test := range []struct {
		raw  string
		want error
	}{
		{`{"message":{"content":"partial"}}`, ErrInterrupted},
		{`{"message":{"content":"partial"},"done":true}`, context.Canceled},
	} {
		_, err := readOllama(t.Context(), strings.NewReader(test.raw), func(d Delta) error {
			if test.want == context.Canceled {
				return context.Canceled
			}
			return nil
		})
		if !errors.Is(err, test.want) {
			t.Fatal(err)
		}
	}
}
