package transcript

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestImportTopics(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := storage.Open(ctx, filepath.Join(dir, "test.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	path := filepath.Join(dir, "session.json")
	save := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save(`{"name":"Harbor","settings":{"tools":true},"messages":[
		{"role":"system","contentParts":[{"type":"text","text":"private"}]},
		{"role":"user","contentParts":[{"type":"text","text":"灯塔"}]},
		{"role":"assistant","contentParts":[{"type":"text","text":"A"},{"type":"tool-call","text":"private"},{"type":"text","text":"B"}]}],
		"threads":[{"name":"Old","messages":[{"role":"user","contentParts":[{"type":"text","text":"archive"}]}]}]}`)
	chats, err := Import(ctx, store, path)
	if err != nil || len(chats) != 2 || chats[1].Title != "Harbor / Old" || chats[0].Tools {
		t.Fatalf("chats=%v err=%v", chats, err)
	}
	if err := Export(ctx, store, chats[0].BranchID, chats[0].Title, "json", path); err != nil {
		t.Fatal(err)
	}
	copy, err := Import(ctx, store, path)
	if err != nil || len(copy) != 1 || copy[0].ID == chats[0].ID {
		t.Fatalf("copy=%v err=%v", copy, err)
	}
	page, err := store.Page(ctx, copy[0].BranchID, 0, 10)
	if err != nil || len(page) != 2 || page[0].Text != "灯塔" || page[1].Text != "AB" || page[1].Role != workspace.AssistantRole {
		t.Fatalf("messages=%v err=%v", page, err)
	}
	hits, err := store.Search(ctx, "archive")
	if err != nil || len(hits) != 1 || hits[0].ChatID != chats[1].ID {
		t.Fatalf("hits=%v err=%v", hits, err)
	}
	for _, bad := range []string{
		`{"format":"chatquay-transcript","version":2,"messages":[]}`,
		`{"name":"X","messages":[{"role":"user","contentParts":[{"type":"text","text":"ok"}]}],"threads":[{"messages":[null]}]}`,
		`{"format":"chatquay-config","messages":[]}`, `{}`, `{`,
	} {
		save(bad)
		if _, err := Import(ctx, store, path); !errors.Is(err, ErrFormat) {
			t.Fatalf("accepted %q: %v", bad, err)
		}
	}
	if all, err := store.Chats(ctx); err != nil || len(all) != 3 {
		t.Fatalf("unexpected partial import: %v %v", all, err)
	}
}
