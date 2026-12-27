package desktop

import (
	"slices"
	"testing"

	"github.com/Sanjeever/chatquay/internal/tools"
	"github.com/egoist/mygo/ui"
)

func TestPerChatTools(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	cfg := tools.Config{Search: "searxng", SearchEndpoint: "http://127.0.0.1", Servers: []tools.Server{{ID: "one", Name: "Fixture service", Program: "fixture"}}}
	if len(selectedToolSources(cfg, nil)) != 0 {
		t.Fatal("implicit tool access")
	}
	a.toolConfig.Set(cfg)
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 930, 700)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		for len(a.work) > 0 {
			job := <-a.work
			job()
			tt.Frame()
		}
	}
	click("Conversation tools")
	click("Fixture service")
	current := a.active.Peek()
	chat, err := a.store.Chat(t.Context(), current.id)
	if err != nil || !chat.Tools || !slices.Equal(chat.Assistant.Tools, []string{"one"}) {
		t.Fatal(chat, err)
	}
	cfg.Servers = append(slices.Clone(cfg.Servers), tools.Server{ID: "two", Name: "New service", Program: "fixture-2"})
	if !slices.Equal(selectedToolSources(cfg, chat.Assistant.Tools), []string{"one"}) {
		t.Fatal("granted added server")
	}
	click("Fixture service")
	if current.chat.Peek().Tools || len(current.chat.Peek().Assistant.Tools) != 0 {
		t.Fatal("failed to revoke access")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
