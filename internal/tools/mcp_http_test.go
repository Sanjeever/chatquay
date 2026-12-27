package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestStreamableHTTP(t *testing.T) {
	var closed atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
			t.Error("missing SSE negotiation")
		}
		if r.Header.Get("Authorization") != "Bearer token-fixture" {
			t.Error("missing MCP authentication")
		}
		var msg struct {
			ID     int
			Method string
		}
		if r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
				t.Error(err)
				return
			}
		}
		if msg.Method != "initialize" && (r.Header.Get("MCP-Session-Id") != "session" || r.Header.Get("MCP-Protocol-Version") != "2025-06-18") {
			t.Error("lost session")
		}
		if r.Method == http.MethodDelete {
			closed.Store(true)
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch msg.Method {
		case "initialize":
			w.Header().Set("MCP-Session-Id", "session")
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"protocolVersion":"2025-06-18","capabilities":{"tools":{}}}}`, msg.ID)
		case "notifications/initialized":
			w.WriteHeader(202)
		case "tools/list":
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			io.WriteString(w, ": connected\r\n\r\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\"}\r\n\r\n")
			fmt.Fprintf(w, `data: {"jsonrpc":"2.0","id":%d,
data: "result":{"tools":[{"name":"echo","inputSchema":{"type":"object"}}]}}

`, msg.ID)
		case "tools/call":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"structuredContent":{"text":"灯塔"}}}`, msg.ID)
		default:
			t.Error("unexpected request")
		}
	}))
	defer server.Close()
	cfg := Config{Search: "searxng", SearchEndpoint: server.URL, Servers: []Server{{Name: "Local", ID: "remote", Endpoint: server.URL, Bearer: "token-fixture"}}}
	if raw, err := json.Marshal(cfg); err != nil || strings.Contains(string(raw), "token-fixture") {
		t.Fatal("serialized an MCP credential")
	}
	session, err := Open(t.Context(), cfg, "", []string{"remote"})
	if err != nil {
		t.Fatal(err)
	}
	if len(session.Definitions()) != 1 {
		t.Fatal(session.Definitions())
	}
	if _, err := session.Call(t.Context(), workspace.ToolCall{Name: "web_search", Arguments: `{"query":"invalid"}`}); err == nil {
		t.Fatal("called an unselected search source")
	}
	call := workspace.ToolCall{Name: session.Definitions()[0].Name, Arguments: "{}"}
	answer, err := session.Call(t.Context(), call)
	if err != nil || answer != `{"text":"灯塔"}` {
		t.Fatal(answer, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := session.Call(ctx, call); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := session.Close(); err != nil || !closed.Load() {
		t.Fatal("session not terminated", err)
	}
}

func TestHTTPTransportLimits(t *testing.T) {
	for _, url := range []string{"file:///x", "http://user:pass@localhost", "https://example.com/mcp?token=x"} {
		if err := (Config{Servers: []Server{{ID: "test", Name: "Test", Endpoint: url}}}).Validate(); err == nil {
			t.Fatal("accepted unsafe endpoint")
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			t.Error("followed redirect")
			return
		}
		http.Redirect(w, r, "/next", 307)
	}))
	defer server.Close()
	if _, err := Open(t.Context(), Config{Servers: []Server{{Name: "Test", ID: "test", Endpoint: server.URL + "/mcp"}}}, "", nil); err == nil {
		t.Fatal("redirect accepted")
	}
	if _, err := readMCPEvents(strings.NewReader("data: "+strings.Repeat("x", maxMCPFrame)+"\n\n"), 1); err == nil {
		t.Fatal("oversize event accepted")
	}
}
