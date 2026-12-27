package desktop

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/egoist/mygo/ui"
)

func TestOrganizer(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "organizer.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var topics []storage.Transcript
	for i := range 5000 {
		topics = append(topics, storage.Transcript{Title: fmt.Sprintf("Record %04d", i)})
	}
	chats, err := store.ImportTranscripts(ctx, topics)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetSetting(ctx, "active_chat", chats[0].ID); err != nil {
		t.Fatal(err)
	}
	folder := "wrong"
	if err := store.Organize(ctx, []string{chats[0].ID, "missing"}, &folder, nil); err == nil {
		t.Fatal("stale batch accepted")
	}
	if first, err := store.Chat(ctx, chats[0].ID); err != nil || first.Folder != "" {
		t.Fatal("batch did not roll back")
	}
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 1020, 690)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	run := func() {
		for len(a.work) > 0 {
			job := <-a.work
			job()
			tt.Frame()
		}
	}
	click("Manage chats")
	tt.Type("Record 000")
	click("Select all")
	if !tt.HasExactText("10 selected") {
		t.Fatal("incorrect selection")
	}
	click("Folder")
	tt.Type("Study")
	click("Move")
	run()
	click("Select all")
	click("Archive")
	run()
	first, err := store.Chat(ctx, chats[0].ID)
	if err != nil || first.Folder != "Study" || !first.Archived || !a.active.Peek().chat.Peek().Archived {
		t.Fatal(first, err)
	}
	click("Archived")
	click("Select all")
	click("Unarchive")
	run()
	if a.active.Peek().chat.Peek().Archived {
		t.Fatal("archive not restored")
	}
	click("Close")
	tt.Frame()
	if !tt.HasExactText("Study") {
		t.Fatal("missing folder")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
