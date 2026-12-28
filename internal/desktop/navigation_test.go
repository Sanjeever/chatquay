package desktop

import (
	"fmt"
	"testing"
	"time"

	"github.com/Sanjeever/chatquay/internal/generation"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestSearchKeepsSelectedSettingsPageWhenHistoryArrives(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.CreateChat(t.Context(), workspace.Chat{Title: "Reading notes"}); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 960, 690)
	defer tt.Close()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("reading")
	if !tt.HasExactText("Reading") {
		t.Fatal("settings pages should be searchable immediately")
	}
	tt.Advance(200 * time.Millisecond)
	a.workers.Wait()
	tt.Frame()
	if !tt.HasExactText("Reading notes") {
		t.Fatal("expected a matching chat alongside the settings page")
	}
	tt.Key(0, ui.KeyEnter)
	if !a.settings.Peek() || a.configPage.Peek() != "reading" || !tt.HasExactText("Message font size") {
		t.Fatal("history displaced the selected settings page")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}

func TestReadingDuringGeneration(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	topic := storage.Transcript{Title: "History"}
	for i := range 200 {
		topic.Messages = append(topic.Messages, workspace.Message{Role: workspace.User, Text: fmt.Sprintf("Question %d", i)}, workspace.Message{Role: workspace.AssistantRole, Text: "Answer"})
	}
	chats, err := a.store.ImportTranscripts(ctx, []storage.Transcript{topic})
	if err != nil {
		t.Fatal(err)
	}
	chat := chats[0]
	data, err := a.loadConversation(ctx, chat, 28)
	if err != nil {
		t.Fatal(err)
	}
	current := data.mount()
	a.sessions[chat.ID] = current
	a.active.Set(current)
	current.busy.Set(true)
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 960, 690)
	defer tt.Close()
	run := func() {
		for len(a.work) > 0 {
			job := <-a.work
			job()
			tt.Frame()
		}
	}
	run()
	old := current.rows.Peek()
	prompt := workspace.Message{Text: "new prompt"}
	var reply workspace.Message
	if _, err := a.store.BeginTurn(ctx, chat, nil, &prompt, &reply); err != nil {
		t.Fatal(err)
	}
	a.receive(current, generation.Update{Branch: chat.BranchID, Prompt: &prompt, Reply: reply}, nil, chat.Model, 0)
	reply.Text = "live text"
	a.receive(current, generation.Update{Branch: chat.BranchID, Reply: reply}, nil, chat.Model, 0)
	tt.Frame()
	if len(current.rows.Peek()) != len(old) || current.rows.Peek()[0] != old[0] || !tt.HasExactText("Generating · Jump to latest") {
		t.Fatal("reading window changed")
	}
	if err := tt.Click("Later messages"); err != nil {
		t.Fatal(err)
	}
	run()
	if current.anchor.Position != old[len(old)-1].message.Peek().Position+1 {
		t.Fatal("incorrect next page", current.anchor)
	}
	a.adjacentPrompt(current, 80, true)
	run()
	if current.anchor.Position != 81 {
		t.Fatal(current.anchor)
	}
	a.adjacentPrompt(current, 81, false)
	run()
	if current.anchor.Position != 79 {
		t.Fatal(current.anchor)
	}
	a.newest(current)
	run()
	rows := current.rows.Peek()
	if len(rows) != storage.PageSize || rows[len(rows)-1].message.Peek().Text != "live text" {
		t.Fatal("lost uncheckpointed reply")
	}
}
