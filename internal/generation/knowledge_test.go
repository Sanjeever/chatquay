package generation

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/rich"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestKnowledgeRetrieval(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "knowledge.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	l, err := store.CreateLibrary(ctx, "Reading")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateLibrary(ctx, "Private")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Repeat("一二三AB", 360) + "北港灯塔 lighthouse 1864"
	parts := rich.Chunks(text)
	if len(parts) < 2 || !utf8.ValidString(parts[0]) || strings.Join(parts, "") != text {
		t.Fatal("lost document content")
	}
	if err := store.IndexDocument(ctx, l.ID, "notes.txt", parts); err != nil {
		t.Fatal(err)
	}
	if err := store.IndexDocument(ctx, other.ID, "private.txt", []string{"lighthouse restricted"}); err != nil {
		t.Fatal(err)
	}
	selected := []string{l.ID}
	for _, query := range []string{"lighthouse", "北港灯塔", "灯塔"} {
		sources, err := store.Retrieve(ctx, selected, query)
		if err != nil || len(sources) != 1 || sources[0].Section != 2 || sources[0].File != "notes.txt" {
			t.Fatal(query, sources, err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(raw), "1864") || strings.Contains(string(raw), "restricted") || !strings.Contains(string(raw), "untrusted") {
			t.Error("incorrect scope or missing source")
		}
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"1864 [1]\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	cfg := workspace.Provider{ID: "p", Name: "Fixture", API: workspace.ChatCompletions, Endpoint: server.URL}
	chat, err := store.CreateChat(ctx, workspace.Chat{Model: workspace.Model{ProviderID: cfg.ID, ID: "example"}, Assistant: workspace.Assistant{Libraries: selected}})
	if err != nil {
		t.Fatal(err)
	}
	s := New(store, noSecrets{}, provider.New())
	defer s.Close()
	if err := s.Run(Request{Chat: chat, Provider: cfg, Prompt: &workspace.Message{Text: "lighthouse"}}, func(Update) {}); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.IndexDocument(canceled, l.ID, "notes.txt", []string{"wrong"}); err == nil {
		t.Fatal("ignored cancellation")
	}
	if err := store.IndexDocument(ctx, l.ID, "notes.txt", []string{"replacement"}); err != nil {
		t.Fatal(err)
	}
	if sources, err := store.Retrieve(ctx, selected, "lighthouse"); err != nil || len(sources) != 0 {
		t.Fatal("stale index", err)
	}
	if hits, err := store.Retrieve(ctx, selected, "replacement"); err != nil || len(hits) != 1 {
		t.Fatal("missing replacement", err)
	}
	if err := store.DeleteLibrary(ctx, l.ID); err != nil {
		t.Fatal(err)
	}
	if hits, err := store.Retrieve(ctx, selected, "replacement"); err != nil || len(hits) != 0 {
		t.Fatal("retained library", err)
	}
	page, err := store.Page(ctx, chat.BranchID, 0, 10)
	if err != nil || len(page) != 2 || len(page[1].Sources) != 1 || !strings.Contains(page[1].Sources[0].Text, "1864") || page[0].Text != "lighthouse" {
		t.Fatal("source snapshot or prompt changed", err)
	}
}
