package provider

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestGemini(t *testing.T) {
	ctx := t.Context()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-goog-api-key") != "fixture" || r.Header.Get("Authorization") != "" || strings.Contains(r.RequestURI, "fixture") {
			t.Error("invalid Gemini authentication")
		}
		switch r.URL.Path {
		case "/v1beta/models":
			switch r.URL.Query().Get("pageToken") {
			case "":
				io.WriteString(w, `{"models":[{"name":"models/b","supportedGenerationMethods":["generateContent"]}],"nextPageToken":"t+2&"}`)
			case "t+2&":
				io.WriteString(w, `{"models":[{"name":"models/embed","supportedGenerationMethods":["embedContent"]},{"name":"models/a","supportedGenerationMethods":["generateContent"]}]}`)
			default:
				t.Error("invalid cursor")
			}
		case "/v1beta/models/a:streamGenerateContent":
			body, err := io.ReadAll(r.Body)
			if err != nil || r.URL.RawQuery != "alt=sse" || !json.Valid(body) || strings.Contains(string(body), `"stream":`) || strings.Contains(string(body), `"model":`) {
				t.Errorf("bad request %v", err)
			}
			for _, want := range []string{`"systemInstruction"`, `"inlineData"`, `"thinkingLevel":"LOW"`, `"functionDeclarations"`} {
				if !strings.Contains(string(body), want) {
					t.Errorf("missing %s", want)
				}
			}
			io.WriteString(w, `data: {"candidates":[{"content":{"parts":[{"thought":true,"text":"why"},{"text":"hello"}]}}]}

data: {"candidates":[{"content":{"parts":[{"functionCall":{"name":"read","id":"call-x","args":{"n":2}},"thoughtSignature":"signed"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":3,"candidatesTokenCount":4,"thoughtsTokenCount":2,"totalTokenCount":9}}

`)
		case "/v1beta/models/a:generateContent":
			io.WriteString(w, `{"candidates":[{"content":{"parts":[{"thought":true,"text":"hidden"},{"text":"Title"}]},"finishReason":"STOP"}]}`)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	}))
	defer server.Close()
	c := New()
	cfg := workspace.Provider{API: workspace.Gemini, Endpoint: server.URL}
	models, err := c.Models(ctx, cfg, "fixture")
	if err != nil || strings.Join(models, ",") != "a,b" {
		t.Fatal(models, err)
	}
	input := Input{Model: "models/a", Instruction: "be brief", Effort: "low", Tools: []Tool{{Name: "read", Schema: json.RawMessage(`{"type":"object"}`)}}}
	history := History(cfg.API, []workspace.HistoryMessage{{Role: workspace.User, Text: "ask", Attachments: []workspace.Attachment{{MIME: "image/png", Data: []byte("image")}}}})
	var reply Delta
	round, err := c.Stream(ctx, cfg, "fixture", input, history, func(d Delta) error { reply.Text += d.Text; reply.Reasoning += d.Reasoning; return nil })
	if err != nil || reply.Text != "hello" || reply.Reasoning != "why" || round.Usage.Output != 6 || round.Usage.Total != 9 || len(round.Calls) != 1 {
		t.Fatalf("%+v %+v %v", reply, round, err)
	}
	round.Calls[0].Output = "file text"
	next, err := round.Continue(cfg.API, history)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(next)
	if err != nil || !strings.Contains(string(body), `"thoughtSignature":"signed"`) || !strings.Contains(string(body), `"functionResponse"`) || strings.Count(string(body), `"id":"call-x"`) != 2 || !strings.Contains(string(body), "file text") {
		t.Fatalf("%s %v", body, err)
	}
	if title, err := c.Text(ctx, cfg, "fixture", "a", "", "test", 30); err != nil || title != "Title" {
		t.Fatal(title, err)
	}
	if _, err := readStream(ctx, strings.NewReader(`data: {"candidates":[{"finishReason":"SAFETY"}]}`), cfg.API, func(Delta) error { return nil }); !errors.Is(err, ErrInterrupted) {
		t.Fatal(err)
	}
}
