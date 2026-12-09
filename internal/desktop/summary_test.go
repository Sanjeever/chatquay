package desktop

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/credentials"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

type testSecrets struct{}

func (testSecrets) Get(string) (string, error) { return "", credentials.ErrNotFound }
func (testSecrets) Set(string, string) error   { return nil }
func (testSecrets) Delete(string) error        { return nil }

func TestSummaryStopsAtCutoff(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		io.WriteString(w, `{"choices":[{"message":{"content":"summary"}}]}`)
	}))
	defer server.Close()
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "workspace.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	chat, err := store.CreateChat(ctx, workspace.Chat{Model: workspace.Model{ProviderID: "p", ID: "m"}})
	if err != nil {
		t.Fatal(err)
	}
	reply := workspace.Message{Text: "answer"}
	if _, err := store.BeginTurn(ctx, chat, nil, &workspace.Message{Text: "question"}, &reply); err != nil {
		t.Fatal(err)
	}
	reply.Status = workspace.Complete
	if err := store.SaveReply(ctx, reply); err != nil {
		t.Fatal(err)
	}
	later := workspace.Message{Text: "later answer"}
	if _, err := store.BeginTurn(ctx, chat, nil, &workspace.Message{Text: "later question"}, &later); err != nil {
		t.Fatal(err)
	}
	later.Status = workspace.Complete
	if err := store.SaveReply(ctx, later); err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := workspace.Provider{ID: "p", Name: "Fixture", API: workspace.ChatCompletions, Endpoint: server.URL}
	summary, err := a.summaryFor(ctx, chat, cfg, "summarize", reply.Position)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Text != "summary" || summary.Through != reply.Position {
		t.Fatalf("summary = %+v", summary)
	}
	if strings.Contains(body, "later") {
		t.Fatalf("summary request included messages after the cutoff: %s", body)
	}
}
