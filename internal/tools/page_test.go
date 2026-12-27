package tools

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestWebPage(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("sent credentials")
		}
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/asset", 302)
		case "/body":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, `<html><nav>omit</nav><main><p>港口 &amp; sea</p><script>omit</script><img src="/asset"><iframe src="/asset"></iframe></main></html>`)
		case "/huge":
			w.Header().Set("Content-Type", "text/plain")
			io.WriteString(w, strings.Repeat("X", 2<<20+1))
		default:
			t.Error("loaded external resource")
		}
	}))
	defer server.Close()
	ctx := t.Context()
	file, err := ReadPage(ctx, server.URL+"/body")
	if err != nil || !strings.Contains(string(file.Data), "港口 & sea") || strings.Contains(string(file.Data), "omit") || !strings.HasPrefix(string(file.Data), server.URL) {
		t.Fatal(string(file.Data), err)
	}
	for _, address := range []string{server.URL + "/redirect", server.URL + "/huge", "file:///etc/hosts", "https://user:pass@example.com"} {
		if _, err := ReadPage(ctx, address); err == nil {
			t.Fatal("accepted invalid page")
		}
	}
	session, err := Open(ctx, Config{Search: "searxng", SearchEndpoint: server.URL}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	raw, _ := json.Marshal(map[string]string{"url": server.URL + "/body"})
	call := workspace.ToolCall{Name: "read_page", Arguments: string(raw)}
	denied := errors.New("denied")
	var allow bool
	if err := session.EnableWebReading(func(ctx context.Context, op Operation) error {
		if op.After != server.URL+"/body" {
			t.Fatal(op)
		}
		if !allow {
			return denied
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := session.Call(ctx, call); !errors.Is(err, denied) {
		t.Fatal(err)
	}
	allow = true
	if _, err := session.Call(ctx, call); err == nil {
		t.Fatal("model accessed loopback")
	}
	if calls.Load() != 3 {
		t.Fatal(calls.Load())
	}
}
