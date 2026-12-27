package desktop

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestAttachmentPreview(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "test.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, err := loadApp(t.Context(), store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	data := []byte(strings.Repeat("x", previewBytes-1) + "港口")
	a.active.Peek().attachments.Set([]workspace.Attachment{{Name: "note.docx", MIME: "text/plain", Data: data}})
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 710, 560)
	defer tt.Close()
	if err := tt.Click("note.docx"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Next page"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("口") {
		t.Fatal("incorrect UTF-8 page boundary")
	}
	if err := tt.Click("Close preview"); err != nil {
		t.Fatal(err)
	}
	if len(a.active.Peek().attachments.Peek()) != 1 || a.active.Peek().busy.Peek() {
		t.Fatal("preview changed the draft or sent a request")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
