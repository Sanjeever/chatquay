package desktop

import (
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestPromptLibrary(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "prompts.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.SaveProvider(ctx, workspace.Provider{Name: "Local", API: workspace.Ollama, Endpoint: "http://127.0.0.1", Models: []string{"test"}}); err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 960, 690)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Prompt library")
	click("New prompt")
	tt.Type("review")
	click("Prompt")
	tt.Type("Review using {{provider}} / {{model}}")
	click("Save")
	for len(a.work) > 0 {
		job := <-a.work
		job()
		tt.Frame()
	}
	list, err := loadPrompts(ctx, store)
	if err != nil || len(list) != 1 || list[0].Command != "review" {
		t.Fatal(list, err)
	}
	click("/review")
	draft := a.active.Peek().draft
	if draft.Peek() != "Review using Local / test" {
		t.Fatal(draft.Peek())
	}
	click("Message")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("先检查 /review")
	tt.Key(0, ui.KeyTab)
	if draft.Peek() != "先检查 Review using Local / test" || a.active.Peek().busy.Peek() {
		t.Fatal(draft.Peek())
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
