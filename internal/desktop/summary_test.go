package desktop

import (
	"fmt"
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

func TestSummariesAdvanceWithoutGaps(t *testing.T) {
	ctx := t.Context()
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	topic := storage.Transcript{Title: "Long"}
	for i := range 40 {
		topic.Messages = append(topic.Messages, workspace.Message{Role: workspace.User, Text: fmt.Sprintf("prompt-%02d", i)},
			workspace.Message{Role: workspace.AssistantRole, Text: "answer"})
	}
	chats, err := a.store.ImportTranscripts(ctx, []storage.Transcript{topic})
	if err != nil {
		t.Fatal(err)
	}
	chat := chats[0]
	chat.Model.ID = "fixture"
	requests := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- string(body)
		io.WriteString(w, `{"choices":[{"message":{"content":"previous summary"}}]}`)
	}))
	defer server.Close()
	cfg := workspace.Provider{ID: "p", API: workspace.ChatCompletions, Endpoint: server.URL}
	first, err := a.summaryFor(ctx, chat, cfg, "summarize", 76)
	if err != nil || first.Through != 64 {
		t.Fatal(first, err)
	}
	if body := <-requests; !strings.Contains(body, "prompt-00") || !strings.Contains(body, "prompt-31") || strings.Contains(body, "prompt-32") {
		t.Fatal("wrong initial window")
	}
	if err := a.store.SaveSummary(ctx, chat.BranchID, first); err != nil {
		t.Fatal(err)
	}
	second, err := a.summaryFor(ctx, chat, cfg, "summarize", 76)
	if err != nil || second.Through != 76 {
		t.Fatal(second, err)
	}
	if body := <-requests; !strings.Contains(body, "previous summary") || !strings.Contains(body, "prompt-32") || strings.Contains(body, "prompt-38") {
		t.Fatal("incorrect continuation")
	}
}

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
