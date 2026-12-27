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
