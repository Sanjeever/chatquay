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

func loadNativeTestApp(t *testing.T) (*app, error) {
	s, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "native.sqlite"), true)
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() { s.Close() })
	return loadApp(t.Context(), s, testSecrets{})
}
