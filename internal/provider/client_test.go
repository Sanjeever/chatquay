package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestProtocolStreams(t *testing.T) {
	for _, tc := range []struct {
		api                 workspace.API
		path, image, stream string
	}{
		{workspace.ChatCompletions, "/chat/completions", "image_url",
			"\ufeff: keepalive\r\n\r\ndata: {\"choices\":[{\"delta\":{\"reasoning_content\":\"reason\",\"content\":\"灯塔\"}}]}\r\r" +
				"data: {\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":3}}\n\ndata: [DONE]"},
		{workspace.Responses, "/responses", "input_image",
			"data: {\"type\":\"response.reasoning_summary_text.delta\",\"delta\":\"reason\"}\n\n" +
				"data: {\"type\":\"response.output_text.delta\",\ndata: \"delta\":\"灯塔\"}\n\n" +
				"data: {\"type\":\"response.completed\",\"response\":{\"usage\":{\"input_tokens\":2,\"output_tokens\":3}}}\n\n"},
		{workspace.Messages, "/messages", "base64",
			"data: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":2}}}\n\n" +
				"data: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"thinking\",\"thinking\":\"reason\"}}\n\n" +
				"data: {\"type\":\"content_block_delta\",\"index\":1,\"delta\":{\"text\":\"灯塔\"}}\n\n" +
				"data: {\"type\":\"message_delta\",\"usage\":{\"output_tokens\":3}}\n\n" +
				"data: {\"type\":\"message_stop\"}\n\n"},
	} {
		t.Run(string(tc.api), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/custom/v1/models" {
					io.WriteString(w, `{"data":[{"id":"z"},{"id":"a"},{"id":"z"}]}`)
					return
				}
				if r.URL.Path != "/custom/v1"+tc.path {
					t.Errorf("path = %s", r.URL.Path)
				}
				if tc.api == workspace.Messages {
					if r.Header.Get("x-api-key") != "fixture" || r.Header.Get("anthropic-version") == "" {
						t.Error("missing Anthropic headers")
					}
				} else if r.Header.Get("Authorization") != "Bearer fixture" {
					t.Error("missing bearer header")
				}
				var request map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
				}
				payload := request["messages"]
				if tc.api == workspace.Responses {
					payload = request["input"]
				}
				if !strings.Contains(string(payload), tc.image) || !strings.Contains(string(payload), "ask") {
					t.Errorf("invalid content payload %s", payload)
				}
				w.Header().Set("Content-Type", "text/event-stream")
				io.WriteString(w, tc.stream)
			}))
			defer server.Close()
			cfg := workspace.Provider{API: tc.api, Endpoint: server.URL + "/custom/v1" + tc.path}
			client := New()
			models, err := client.Models(t.Context(), cfg, "fixture")
			if err != nil || strings.Join(models, ",") != "a,z" {
				t.Fatalf("models = %v, %v", models, err)
			}
			history := History(tc.api, []workspace.HistoryMessage{{Role: workspace.User, Text: "ask", Attachments: []workspace.Attachment{{MIME: "image/png", Data: []byte("fixture")}}}})
			var text, reasoning string
			reply, err := client.Stream(t.Context(), cfg, "fixture", Input{Model: "temporary-id"}, history, func(d Delta) error {
				text += d.Text
				reasoning += d.Reasoning
				return nil
			})
			if err != nil || text != "灯塔" || reasoning != "reason" || reply.Usage.Total != 5 {
				t.Fatalf("reply: %q, %q, %+v, %v", text, reasoning, reply, err)
			}
		})
	}
}

func TestIncompleteStreamsKeepPartialText(t *testing.T) {
	for _, test := range []struct {
		api  workspace.API
		data string
	}{
		{workspace.ChatCompletions, "data: {\"choices\":[{\"finish_reason\":\"length\",\"delta\":{\"content\":\"part\"}}]}\n\ndata: [DONE]\n\n"},
		{workspace.Responses, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"part\"}\n\ndata: {\"type\":\"response.incomplete\"}\n\n"},
		{workspace.Messages, "data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":\"part\"}}\n\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"max_tokens\"}}\n\ndata: {\"type\":\"message_stop\"}\n\n"},
		{workspace.Ollama, `{"message":{"content":"part"},"done":true,"done_reason":"length"}`},
		{workspace.Gemini, `data: {"candidates":[{"content":{"parts":[{"text":"part"}]},"finishReason":"MAX_TOKENS"}]}`},
	} {
		var got string
		receive := func(d Delta) error { got += d.Text; return nil }
		var err error
		if test.api == workspace.Ollama {
			_, err = readOllama(t.Context(), strings.NewReader(test.data), receive)
		} else {
			_, err = readStream(t.Context(), strings.NewReader(test.data), test.api, receive)
		}
		if !errors.Is(err, ErrInterrupted) || got != "part" {
			t.Fatal(test.api, got, err)
		}
	}
}

func TestAnthropicDiscovery(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("after_id") {
		case "":
			io.WriteString(w, `{"data":[{"id":"first"}],"has_more":true,"last_id":"a+b&c"}`)
		case "a+b&c":
			io.WriteString(w, `{"data":[{"id":"second"},{"id":"first"}],"has_more":false}`)
		default:
			t.Error("invalid cursor")
		}
	}))
	defer s.Close()
	ids, err := New().Models(t.Context(), workspace.Provider{API: workspace.Messages, Endpoint: s.URL}, "")
	if err != nil || strings.Join(ids, ",") != "first,second" {
		t.Fatal(ids, err)
	}
}

func TestRedirectIsRefused(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("redirect was followed")
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	_, err := New().Models(t.Context(), workspace.Provider{API: workspace.ChatCompletions, Endpoint: redirect.URL}, "fixture")
	if fmt.Sprint(err) != "provider returned HTTP 307" {
		t.Fatalf("redirect error = %v", err)
	}
}
