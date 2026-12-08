package desktop

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDraftAcrossWindows(t *testing.T) {
	a := &app{draft: ui.NewSignal("")}
	main := ui.NewTester(func() { a.view(false) }, 960, 700)
	panel := ui.NewTester(func() { a.view(true) }, 580, 420)
	if err := panel.Click("Message"); err != nil {
		t.Fatal(err)
	}
	panel.Type("跨窗口草稿")
	main.Frame()
	if a.draft.Peek() != "跨窗口草稿" {
		t.Fatalf("draft = %q", a.draft.Peek())
	}
	if err := main.Click("Message"); err != nil {
		t.Fatal(err)
	}
	main.Type(" Go ")
	panel.Frame()
	if a.draft.Peek() == "跨窗口草稿" || len(a.draft.Peek()) <= len("跨窗口草稿") {
		t.Fatalf("main window lost shared draft: %q", a.draft.Peek())
	}
	if len(main.Untracked()) != 0 || len(panel.StaticEffects()) != 0 {
		t.Fatalf("invalid bindings: %v, %v", main.Untracked(), panel.StaticEffects())
	}
}
