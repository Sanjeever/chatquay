package desktop

import (
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
)

func TestNativePreferences(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	if a.notifications.Peek() || !a.showTray.Peek() {
		t.Fatal("unexpected desktop defaults")
	}
	if item := a.trayMenu().ItemByID("quick"); item == nil || item.Label != "Quick Chat" {
		t.Fatal("English tray item missing")
	}
	a.language.Set("zh-Hans")
	menu := a.trayMenu()
	if item := menu.ItemByID("quick"); item == nil || item.Label != "快捷聊天" || item.Click == nil {
		t.Fatal("Chinese tray item missing")
	}
	if err := a.store.SetSetting(t.Context(), "notifications", "on"); err != nil {
		t.Fatal(err)
	}
	if err := a.store.SetSetting(t.Context(), "tray", "off"); err != nil {
		t.Fatal(err)
	}
	reloaded, err := loadApp(t.Context(), a.store, testSecrets{})
	if err != nil || !reloaded.notifications.Peek() || reloaded.showTray.Peek() {
		t.Fatal("desktop preferences not retained", err)
	}
}

func TestEmptyStartKeepsDraft(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	old := a.active.Peek().id
	if err := a.store.SaveDraftText(ctx, old, "pending draft"); err != nil {
		t.Fatal(err)
	}
	if err := a.store.SetSetting(ctx, "new_on_launch", "on"); err != nil {
		t.Fatal(err)
	}
	var blank string
	for i := range 2 {
		b, err := loadApp(ctx, a.store, testSecrets{})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			blank = b.active.Peek().id
		}
		if blank == old || b.active.Peek().id != blank || b.active.Peek().draft.Peek() != "" || len(b.chats.Peek()) != 2 {
			t.Fatal("opened a draft or duplicated an empty conversation")
		}
	}
	if draft, err := a.store.Draft(ctx, old); err != nil || draft.Text != "pending draft" {
		t.Fatal("lost draft", err)
	}
}

func loadNativeTestApp(t *testing.T) (*app, error) {
	s, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "native.sqlite"), true)
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() { s.Close() })
	return loadApp(t.Context(), s, testSecrets{})
}
