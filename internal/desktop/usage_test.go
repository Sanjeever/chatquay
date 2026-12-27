package desktop

import (
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestUsagePage(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	chat := a.active.Peek().chat.Peek()
	var reply workspace.Message
	if _, err := a.store.BeginTurn(ctx, chat, nil, &workspace.Message{Text: "private question"}, &reply); err != nil {
		t.Fatal(err)
	}
	reply.Provider, reply.Model, reply.Text, reply.Status = "private service", "secret model", "private reply", workspace.Complete
	reply.Usage = workspace.Usage{Input: 11, Output: 17, Total: 28}
	if err := a.store.SaveReply(ctx, reply); err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.ForkChat(ctx, chat, 2, "private title"); err != nil {
		t.Fatal(err)
	}
	if err := a.store.Compact(ctx); err != nil {
		t.Fatal(err)
	}
	d, err := a.store.Diagnostics(ctx)
	if err != nil || d.SQLite == "" || d.Size <= 0 || d.Schema <= 0 {
		t.Fatal(d, err)
	}
	report := diagnosticText(d)
	for _, s := range []string{"private", "secret", chat.ID, chat.Model.ProviderID} {
		if s != "" && strings.Contains(report, s) {
			t.Fatal("unexpected data in diagnostics")
		}
	}
	a.settings.Set(true)
	a.configPage.Set("usage")
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 1024, 768)
	defer tt.Close()
	a.workers.Wait()
	tt.Frame()
	if !tt.HasExactText("28") || !tt.HasExactText("private service / secret model") {
		t.Fatal("shared usage missing or counted twice")
	}
	if err := tt.Click("Filter by model or provider"); err != nil {
		t.Fatal(err)
	}
	tt.Type("unmatched")
	if !tt.HasExactText("No matching models") {
		t.Fatal("filter did not apply")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
