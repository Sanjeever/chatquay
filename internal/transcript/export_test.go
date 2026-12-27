package transcript

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestExportAllPaths(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := storage.Open(ctx, filepath.Join(dir, "all.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	chats, err := s.ImportTranscripts(ctx, []storage.Transcript{
		{Title: "Test", Messages: []workspace.Message{{Role: workspace.User, Text: "prompt"}, {Role: workspace.AssistantRole, Text: "first"}}},
		{Title: "Unrelated", Messages: []workspace.Message{{Role: workspace.User, Text: "private"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	chat := chats[0]
	cutoff := int64(1)
	var reply workspace.Message
	branch, err := s.BeginTurn(ctx, chat, &cutoff, nil, &reply)
	if err != nil {
		t.Fatal(err)
	}
	reply.Text, reply.Status = "second", workspace.Complete
	if err := s.SaveReply(ctx, reply); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "export.json")
	if err := Export(ctx, s, branch, "Test", "history", path); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !json.Valid(raw) || strings.Contains(string(raw), "private") {
		t.Fatal("invalid or unscoped export", err)
	}
	copies, err := Import(ctx, s, path)
	if err != nil || len(copies) != 2 {
		t.Fatal(copies, err)
	}
	for i, want := range []string{"second", "first"} {
		page, err := s.Page(ctx, copies[i].BranchID, 0, 4)
		if err != nil || len(page) != 2 || page[1].Text != want || page[0].Text != "prompt" {
			t.Fatal(page, err)
		}
	}
}

func TestExport(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := storage.Open(ctx, filepath.Join(dir, "test.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	chat, err := store.CreateChat(ctx, workspace.Chat{Title: "A <script>"})
	if err != nil {
		t.Fatal(err)
	}
	prompt := workspace.Message{Text: "你好</p><script>", Attachments: []workspace.Attachment{
		{Name: "a<img>.txt", MIME: "text/plain", Data: []byte("private")},
	}}
	reply := workspace.Message{Reasoning: "private", Text: "OK & done"}
	if _, err := store.BeginTurn(ctx, chat, nil, &prompt, &reply); err != nil {
		t.Fatal(err)
	}
	reply.Status = workspace.Complete
	if err := store.SaveReply(ctx, reply); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "copy")
	for _, ext := range []string{"md", "txt", "html", "json"} {
		if err := Export(ctx, store, chat.BranchID, chat.Title, ext, path); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got := string(data)
		if strings.Contains(got, "private") || !strings.Contains(got, "你好") || !strings.Contains(got, ".txt") ||
			strings.Index(got, "OK") < strings.Index(got, "你好") {
			t.Fatalf("%s export: %s", ext, got)
		}
		switch ext {
		case "html":
			if strings.Contains(got, "<script>") || strings.Contains(got, "<img>") || !strings.Contains(got, "OK &amp; done") {
				t.Fatal(got)
			}
		case "json":
			var doc struct {
				Title    string
				Messages []entry
			}
			if err := json.Unmarshal(data, &doc); err != nil || doc.Title != chat.Title || len(doc.Messages) != 2 ||
				doc.Messages[0].Text != prompt.Text || doc.Messages[1].Role != workspace.AssistantRole {
				t.Fatalf("%v: %s", err, got)
			}
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := Export(canceled, store, chat.BranchID, "overwrite", "md", path); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := Export(ctx, store, -1, "missing", "txt", path); err == nil {
		t.Fatal("exported missing branch")
	}
	if data, err := os.ReadFile(path); err != nil || !json.Valid(data) {
		t.Fatal("lost previous export")
	}
}
