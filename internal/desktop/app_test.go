package desktop

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/egoist/mygo/ui"
)

func TestComposerSharesDraftAcrossWindows(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "test.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, err := loadApp(t.Context(), store, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.quitting = true
	main := ui.NewTester(func() {
		a.mainContext = ui.Current()
		a.view(false)
	}, 1160, 790)
	defer main.Close()
	panel := ui.NewTester(func() { a.view(true) }, 580, 420)
	defer panel.Close()
	if err := panel.Click("Message"); err != nil {
		t.Fatal(err)
	}
	panel.Type("跨窗口草稿")
	main.Frame()
	if a.active.Peek().draft.Peek() != "跨窗口草稿" {
		t.Fatalf("draft = %q", a.active.Peek().draft.Peek())
	}
	if err := main.Click("Message"); err != nil {
		t.Fatal(err)
	}
	main.Type(" Go ")
	panel.Frame()
	if draft := a.active.Peek().draft.Peek(); !strings.Contains(draft, "跨窗口草稿") || !strings.Contains(draft, "Go") {
		t.Fatalf("main window lost shared draft: %q", draft)
	}
	main.Resize(700, 500)
	if _, ok := main.Find("Chats"); !ok {
		t.Fatal("narrow window did not expose the chat drawer")
	}
	for _, tester := range []*ui.Tester{main, panel} {
		if len(tester.Untracked())+len(tester.StaticEffects()) != 0 {
			t.Fatalf("invalid bindings: %v, %v", tester.Untracked(), tester.StaticEffects())
		}
	}
}
