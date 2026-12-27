package desktop

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestWritingReview(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), "original") || strings.Contains(string(raw), "private context") {
			t.Error("unexpected content")
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"译文"}}]}`)
	}))
	defer server.Close()
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	p := workspace.Provider{ID: "p", Name: "Fixture", Endpoint: server.URL, API: workspace.ChatCompletions}
	a.providers.Set([]workspace.Provider{p})
	a.defaults.Set(modelDefaults{Writing: modelRef{Provider: p.ID, ID: "writer"}})
	a.memory.Set("private context")
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 960, 730)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Message")
	tt.Type("original")
	click("Conversation tools")
	click("Translate or proofread…")
	click("Run")
	a.workers.Wait()
	tt.Frame()
	if a.active.Peek().draft.Peek() != "original" || !tt.HasExactText("译文") {
		t.Fatal("missing review", tt.Texts())
	}
	click("Replace draft")
	if a.active.Peek().draft.Peek() != "译文" || a.active.Peek().busy.Peek() {
		t.Fatal("draft not replaced")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
