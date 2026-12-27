package desktop

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestShortcutRecording(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	a.settings.Set(true)
	a.configPage.Set("shortcuts")
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 970, 750)
	defer tt.Close()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyN)
	if !tt.CapturingKeys() {
		t.Fatal("accepted an existing shortcut")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	if tt.CapturingKeys() {
		t.Fatal("new shortcut not recorded")
	}
	if err := tt.Click("Apply shortcuts"); err != nil {
		t.Fatal(err)
	}
	for len(a.work) > 0 {
		job := <-a.work
		job()
		tt.Frame()
	}
	a.settings.Set(false)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	if tt.Focused("Search chats, messages, and commands") {
		t.Fatal("old binding retained")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	if !tt.Focused("Search chats, messages, and commands") {
		t.Fatal("new binding missing")
	}
	saved, err := loadApp(t.Context(), a.store, testSecrets{})
	if err != nil || saved.shortcuts.Peek()[keySearch] != (ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF}) {
		t.Fatal("lost shortcut", err)
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
