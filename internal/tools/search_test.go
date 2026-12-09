package tools

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestSearXNGSession(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" || r.URL.Query().Get("format") != "json" || r.URL.Query().Get("q") != "fixture" {
			t.Errorf("request = %s", r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"results":[{"title":"Result","url":"https://example.com","content":"Snippet"}]}`))
	}))
	defer server.Close()
	session, err := Open(t.Context(), Config{Search: "searxng", SearchEndpoint: server.URL}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if definitions := session.Definitions(); len(definitions) != 1 || definitions[0].Name != "web_search" {
		t.Fatalf("tools = %+v", definitions)
	}
	output, err := session.Call(t.Context(), workspace.ToolCall{Name: "web_search", Arguments: `{"query":"fixture"}`})
	if err != nil || !strings.Contains(output, "Result") || !strings.Contains(output, "https://example.com") {
		t.Fatalf("search = %q, %v", output, err)
	}
}
