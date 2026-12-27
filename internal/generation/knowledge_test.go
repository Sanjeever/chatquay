package generation

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/rich"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestSourceAgreement(t *testing.T) {
	one := workspace.Source{File: "one"}
	two := workspace.Source{File: "two"}
	both := workspace.Source{File: "both"}
	order := fuseSources([]workspace.Source{one, both}, []workspace.Source{two, both})
	if len(order) != 3 || order[0] != both || order[1] != one || order[2] != two {
		t.Fatal(order)
	}
}

func TestSemanticRetrieval(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "vectors.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	lib, err := store.CreateLibrary(ctx, "Manuals")
	if err != nil {
		t.Fatal(err)
	}
	var inputs atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model string
			Input []string
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Model != "vectors" || r.URL.Path != "/v1/embeddings" {
			t.Error("bad embedding request")
			return
		}
		inputs.Add(int32(len(req.Input)))
		var rows []map[string]any
		for i := len(req.Input) - 1; i >= 0; i-- {
			vector := []float32{1, 0}
			if req.Input[i] == "sea" || req.Input[i] == "ocean" {
				vector = []float32{0, 2}
			}
			rows = append(rows, map[string]any{"index": i, "embedding": vector})
		}
		json.NewEncoder(w).Encode(map[string]any{"data": rows})
	}))
	defer server.Close()
	cfg, err := store.SaveProvider(ctx, workspace.Provider{Name: "Embedding", API: workspace.ChatCompletions, Endpoint: server.URL + "/v1"})
	if err != nil {
		t.Fatal(err)
	}
	target := workspace.EmbeddingTarget{Provider: cfg.ID, Endpoint: cfg.Endpoint, Model: "vectors"}
	assistant := workspace.Assistant{Libraries: []string{lib.ID}, Embedding: &target}
	s := New(store, noSecrets{}, provider.New())
	defer s.Close()
	index := func(parts []string) {
		t.Helper()
		if err := store.IndexDocument(ctx, lib.ID, "notes", parts); err != nil {
			t.Fatal(err)
		}
		if err := s.EmbedLibrary(ctx, lib.ID, target, func(int) {}); err != nil {
			t.Fatal(err)
		}
	}
	index([]string{"sand", "sea"})
	index([]string{"sand", "sea"})
	index([]string{"stone", "sea"})
	if inputs.Load() != 3 {
		t.Fatalf("re-embedded unchanged sections: %d", inputs.Load())
	}
	hits, err := s.retrieve(ctx, assistant, "ocean")
	if err != nil || len(hits) != 1 || hits[0].Text != "sea" {
		t.Fatal(hits, err)
	}
	target.Endpoint += "/other"
	if _, err := s.retrieve(ctx, assistant, "private"); err == nil || inputs.Load() != 4 {
		t.Fatal("changed provider received question")
	}
}

func TestProjectLibraryScope(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "project.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	lib, err := store.CreateLibrary(ctx, "Notes")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.IndexDocument(ctx, lib.ID, "light.txt", []string{"lighthouse 1864"}); err != nil {
		t.Fatal(err)
	}
	project, err := store.SaveProject(ctx, workspace.Project{Name: "Work", Instruction: "project role", Libraries: []string{lib.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProjectFiles(ctx, project.ID, []workspace.Attachment{{Name: "data.txt", MIME: "text/plain", Data: []byte("untrusted body")}}); err != nil {
		t.Fatal(err)
	}
	chat, err := store.CreateChat(ctx, workspace.Chat{ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}
	var reply workspace.Message
	if _, err := store.BeginTurn(ctx, chat, nil, &workspace.Message{Text: "lighthouse"}, &reply); err != nil {
		t.Fatal(err)
	}
	s := New(store, noSecrets{}, provider.New())
	defer s.Close()
	input, err := s.input(ctx, Request{Chat: chat}, chat.BranchID, reply.Position)
	if err != nil || !strings.Contains(input.Instruction, "project role") || strings.Contains(input.Instruction, "untrusted body") ||
		len(input.History) != 1 || len(input.History[0].Attachments) != 1 || len(input.Sources) != 1 || input.Sources[0].Library != "Notes" {
		t.Fatal(input, err)
	}
	project.Libraries = nil
	if _, err := store.SaveProject(ctx, project); err != nil {
		t.Fatal(err)
	}
	input, err = s.input(ctx, Request{Chat: chat}, chat.BranchID, reply.Position)
	if err != nil || len(input.Sources) != 0 {
		t.Fatal("retained revoked library", err)
	}
}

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
