package desktop

import (
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/tools"
	"github.com/egoist/mygo/ui"
)

func TestAgentReview(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "agent.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, err := loadApp(t.Context(), store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	c := a.active.Peek()
	c.directory.Set(t.TempDir())
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 900, 630)
	defer tt.Close()
	for _, allow := range []bool{false, true} {
		request := &agentApproval{Operation: tools.Operation{Name: "workspace_write", Directory: c.directory.Peek(), Path: "plan.md", Before: "v1", After: "v2", Replace: true}, Endpoint: "http://127.0.0.1", Decision: make(chan bool, 1)}
		c.approval.Set(request)
		tt.Frame()
		if !tt.HasExactText("v1") || !tt.HasExactText("v2") || !tt.Focused("Deny") {
			t.Fatal("approval must show old and new contents and default to deny")
		}
		if allow {
			if err := tt.Click("Write once"); err != nil {
				t.Fatal(err)
			}
			c.approval.Set(nil)
			tt.Frame()
		} else {
			tt.Key(0, ui.KeyEscape)
		}
		select {
		case got := <-request.Decision:
			if got != allow {
				t.Fatal(got)
			}
		default:
			t.Fatal("missing decision")
		}
	}
	if err := tt.Click("Turn off Agent"); err != nil {
		t.Fatal(err)
	}
	if c.directory.Peek() != "" {
		t.Fatal("retained access")
	}
}
