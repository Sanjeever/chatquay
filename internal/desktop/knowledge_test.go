package desktop

import (
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/egoist/mygo/ui"
)

func TestLibrarySearch(t *testing.T) {
	ctx := t.Context()
	s, err := storage.Open(ctx, filepath.Join(t.TempDir(), "lib.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	l, err := s.CreateLibrary(ctx, "Test")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.IndexDocument(ctx, l.ID, "notes.txt", []string{"first", "港口灯塔"}); err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(ctx, s, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	a.settings.Set(true)
	a.configPage.Set("knowledge")
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 1050, 730)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Documents")
	for len(a.work) > 0 {
		job := <-a.work
		job()
		tt.Frame()
	}
	click("Search locally")
	tt.Type("灯塔")
	tt.Key(0, ui.KeyEnter)
	a.workers.Wait()
	tt.Frame()
	click("notes.txt §2")
	if a.preview.Peek() == nil || string(a.preview.Peek().Data) != "港口灯塔" {
		t.Fatal("failed to locate excerpt")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
