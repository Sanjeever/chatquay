package desktop

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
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
	main.SetTitleBar(ui.TitleBar{Height: 56, Right: 138, Bottom: 56})
	actions, ok := main.Find("Conversation actions")
	if !ok || actions.X+actions.W > 1160-138 || main.DragRegionAt(actions.Center()) {
		t.Fatalf("conversation actions overlap the Windows caption buttons or drag region: %+v", actions)
	}
	if !main.DragRegionAt(ui.Point{X: 550, Y: 26}) {
		t.Fatal("conversation title bar lost its drag region")
	}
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
	main.SetTitleBar(ui.TitleBar{Height: 42, Left: 82, Bottom: 34})
	drawer, ok := main.Find("Chats")
	if !ok || drawer.X < 82 {
		t.Fatalf("chat drawer trigger overlaps the macOS window buttons: %+v", drawer)
	}
	main.SetTitleBar(ui.TitleBar{})
	fullscreen, ok := main.Find("Chats")
	if !ok || fullscreen.X >= drawer.X {
		t.Fatalf("chat drawer did not reclaim the macOS control inset in full screen: %+v", fullscreen)
	}
	main.Key(ui.Cmd|ui.Shift, ui.KeyM)
	if _, ok := main.Find("Add provider"); !ok {
		t.Fatal("model shortcut did not open the provider entry point")
	}
	main.Key(0, ui.KeyEscape)
	if !main.Focused("Message") {
		t.Fatal("closing the model picker did not return focus to the composer")
	}
	main.Key(ui.Cmd, ui.KeyK)
	if !main.Focused("Search chats, messages, and commands") {
		t.Fatal("search did not focus its input")
	}
	main.Type("new chat")
	if _, ok := main.Find("New chat"); !ok {
		t.Fatal("search did not match the new chat command")
	}
	main.Key(0, ui.KeyEscape)
	if !main.Focused("Message") {
		t.Fatal("closing search did not restore the composer focus")
	}
	a.sendWithEnter.Set(true)
	beforeComposition := a.active.Peek().draft.Peek()
	main.Compose("ni", 2)
	main.Key(0, ui.KeyEnter)
	if a.active.Peek().draft.Peek() != beforeComposition || a.active.Peek().notice.Peek() != "" {
		t.Fatal("Enter submitted the draft during IME composition")
	}
	main.Type("你")
	if !strings.Contains(a.active.Peek().draft.Peek(), "你") {
		t.Fatal("IME candidate was not committed to the draft")
	}
	for _, tester := range []*ui.Tester{main, panel} {
		if len(tester.Untracked())+len(tester.StaticEffects()) != 0 {
			t.Fatalf("invalid bindings: %v, %v", tester.Untracked(), tester.StaticEffects())
		}
	}
}

func TestComposerKeepsDraftThroughSetupAndFirstMessage(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		t.Run(language, func(t *testing.T) {
			a, err := loadNativeTestApp(t)
			if err != nil {
				t.Fatal(err)
			}
			a.language.Set(language)
			a.quitting = true
			current := a.active.Peek()
			tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 620, 480)
			defer tt.Close()
			tt.SetReduceMotion(true)
			message := a.words("Message", "消息")
			initial, ok := tt.Find(message)
			if !ok || initial.Y < 120 || initial.Y > 280 {
				t.Fatalf("empty chat composer is outside the center of the window: %+v", initial)
			}
			if err := tt.Click(message); err != nil {
				t.Fatal(err)
			}
			tt.Type("A draft")
			if err := tt.Click(a.words("Send message", "发送消息")); err != nil {
				t.Fatal(err)
			}
			if _, ok := tt.Find(a.words("Base URL", "基础 URL")); !ok || current.busy.Peek() {
				t.Fatal("sending without a provider should open setup")
			}
			tt.Key(0, ui.KeyEscape)
			if err := tt.Click(message); err != nil {
				t.Fatal(err)
			}
			current.rows.Set([]*messageRow{newRow(workspace.Message{ID: 1, Position: 1, Role: workspace.User, Text: "First message"})})
			tt.Frame()
			docked, ok := tt.Find(message)
			if !ok || docked.Y < 330 || !tt.Focused(message) || current.draft.Peek() != "A draft" {
				t.Fatalf("composer did not dock with focus and draft intact: %+v", docked)
			}
			if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
				t.Fatal(tt.Untracked(), tt.StaticEffects())
			}
		})
	}
}

func TestNarrowComposerKeepsActionsVisible(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		a, err := loadNativeTestApp(t)
		if err != nil {
			t.Fatal(err)
		}
		a.language.Set(language)
		c := a.active.Peek()
		chat := c.chat.Peek()
		chat.Model.ID = "very-long-provider-model-name-with-a-large-context-window"
		c.chat.Set(chat)
		c.rows.Set([]*messageRow{newRow(workspace.Message{ID: 2, Position: 2, Role: workspace.AssistantRole, Text: "Test", Status: workspace.Generating})})
		c.directory.Set(t.TempDir())
		c.busy.Set(true)
		c.pending.Set([]workspace.Pending{{ID: 1, BranchID: chat.BranchID, Text: "next"}})
		c.draft.Set(strings.Repeat("Draft text 你好\n", 24))
		tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(true) }, 420, 320)
		for _, scale := range []float32{1, 1.25, 1.5, 2} {
			tt.SetScale(scale)
			tt.Frame()
			model, found := tt.Find(chat.Model.ID)
			queue, q := tt.Find(a.words("Queue message", "加入队列"))
			stop, ok := tt.Find(a.words("Stop generating", "停止生成"))
			if !found || !q || !ok || stop.Y+stop.H > 320 || stop.X+stop.W > 420 || model.X+model.W > queue.X || queue.X+queue.W > stop.X {
				t.Fatal(language, scale, model, queue, stop)
			}
		}
		tt.Close()
	}
}

func TestComposerModelPicker(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "test.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	provider, err := store.SaveProvider(t.Context(), workspace.Provider{
		Name: "Local Models", Endpoint: "http://127.0.0.1:1", API: workspace.ChatCompletions,
		Models: []string{"first-model", "second-model"},
	})
	if err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(t.Context(), store, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.quitting = true
	tester := ui.NewTester(func() {
		a.mainContext = ui.Current()
		a.view(false)
	}, 1160, 790)
	defer tester.Close()
	click := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	verifyChoice := func(want string) {
		t.Helper()
		select {
		case job := <-a.work:
			job()
			tester.Frame()
		default:
			t.Fatal("model choice did not schedule a workspace write")
		}
		chats, err := store.Chats(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		model := workspace.Model{ProviderID: provider.ID, ID: want}
		if chats[0].Model != model || a.active.Peek().chat.Peek().Model != model {
			t.Fatalf("model was not applied to workspace and conversation: %+v, %+v", chats[0].Model, a.active.Peek().chat.Peek().Model)
		}
	}
	click("first-model")
	if !tester.Focused("Filter models") {
		t.Fatal("model popover did not focus the filter")
	}
	click("Favorite second-model")
	verifyChoice("first-model")
	reloaded, err := loadApp(t.Context(), store, nil)
	if err != nil || !reloaded.favorites.PeekHas(workspace.Model{ProviderID: provider.ID, ID: "second-model"}) {
		t.Fatal("favorite was not persisted", err)
	}
	if _, ok := tester.Find("Remove favorite second-model"); !ok {
		t.Fatal("favorite action dismissed model picker")
	}
	click("Filter models")
	tester.Type("second")
	tester.Key(0, ui.KeyEnter)
	current := a.active.Peek()
	current.draft.Set("Draft waiting for selection")
	a.send(current)
	if len(a.work) != 1 || current.busy.Peek() {
		t.Fatal("send began before the selected model had been saved")
	}
	verifyChoice("second-model")
	click("second-model")
	click("Enter model ID…")
	if !tester.Focused("Model ID") {
		t.Fatal("custom model form did not focus the ID")
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("custom/model")
	tester.Key(0, ui.KeyEnter)
	verifyChoice("custom/model")
	current.rows.Set([]*messageRow{newRow(workspace.Message{
		ID: 1, Position: 1, Role: workspace.AssistantRole, Text: "A completed reply.",
		Model: "first-model", Status: workspace.Complete, Usage: workspace.Usage{Input: 12, Output: 9, Total: 21},
	})})
	tester.Frame()
	click("Reply details")
	if _, ok := tester.Find("Total tokens"); !ok {
		t.Fatal("reply details did not show token usage")
	}
	tester.Resize(740, 540)
	if close, ok := tester.Find("Close details"); !ok || close.X+close.W < 700 {
		t.Fatalf("reply details did not dock on the right in a narrow window: %+v", close)
	}
	click("Close details")
	if !tester.Focused("Conversation details") {
		t.Fatal("closing the reply inspector did not restore toolbar focus")
	}
	if len(tester.Untracked())+len(tester.StaticEffects()) != 0 {
		t.Fatalf("invalid bindings: %v, %v", tester.Untracked(), tester.StaticEffects())
	}
}

func TestTranscriptScrollSavesReadingPosition(t *testing.T) {
	messages := []workspace.Message{
		{ID: 1, Position: 1, Role: workspace.AssistantRole, Status: workspace.Complete, Text: "An earlier reply."},
		{ID: 2, Position: 2, Role: workspace.AssistantRole, Status: workspace.Complete,
			Text: strings.Repeat("A paragraph of **Markdown** with Chinese text 灯塔.\n\n", 32)},
	}
	for _, method := range []string{"wheel", "scrollbar"} {
		t.Run(method, func(t *testing.T) {
			a := &app{language: ui.NewSignal("en"), reading: ui.NewSignal(readingOptions{})}
			current := newConversation(workspace.Chat{}, workspace.Draft{}, messages, workspace.Anchor{})
			tester := ui.NewTester(func() { a.transcript(current, true, func(*messageRow) {}) }, 580, 420)
			defer tester.Close()
			list, ok := tester.Find("Messages")
			if !ok || tester.HasExactText("Jump to latest") {
				t.Fatal("transcript did not start at the latest message")
			}
			if method == "wheel" {
				tester.Scroll(list.Center(), 0, -160)
			} else {
				// At the end, the thumb covers this point just inside the bottom of the track.
				thumb := ui.Point{X: list.X + list.W - 5, Y: list.Y + list.H - 10}
				tester.MoveTo(thumb)
				tester.Drag(thumb, ui.Point{X: thumb.X, Y: list.Center().Y})
			}
			tester.Advance(250 * time.Millisecond)
			if !tester.HasExactText("Jump to latest") || current.panelAnchor.MessageID == 0 {
				t.Fatalf("scrolling up did not move the transcript and save its position: %+v", current.panelAnchor)
			}
			anchor := current.panelAnchor
			reopened := ui.NewTester(func() { a.transcript(current, true, func(*messageRow) {}) }, 580, 420)
			reopened.Advance(time.Millisecond)
			reopened.Advance(250 * time.Millisecond)
			awayFromEnd := reopened.HasExactText("Jump to latest")
			reopened.Close()
			if !awayFromEnd || current.panelAnchor != anchor {
				t.Fatalf("reopening changed the reading position from %+v to %+v", anchor, current.panelAnchor)
			}
			tester.Scroll(list.Center(), 0, 4000)
			tester.Advance(250 * time.Millisecond)
			if tester.HasExactText("Jump to latest") || current.panelAnchor != (workspace.Anchor{}) {
				t.Fatalf("returning to the end did not clear the reading position: %+v", current.panelAnchor)
			}
			if len(tester.Untracked())+len(tester.StaticEffects()) != 0 {
				t.Fatalf("invalid bindings: %v, %v", tester.Untracked(), tester.StaticEffects())
			}
		})
	}
}

func TestReadingPreferences(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	a.settings.Set(true)
	a.configPage.Set("reading")
	c := a.active.Peek()
	c.draft.Set("unsent")
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 970, 720)
	defer tt.Close()
	for _, label := range []string{"Wrap code", "Render math", "Render Markdown"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		for len(a.work) > 0 {
			job := <-a.work
			job()
			tt.Frame()
		}
	}
	reopened, err := loadApp(t.Context(), a.store, testSecrets{})
	if err != nil || !reopened.reading.Peek().WrapCode || !reopened.reading.Peek().NoMath || !reopened.reading.Peek().Plain {
		t.Fatal("lost reading settings", err)
	}
	c.rows.Set([]*messageRow{newRow(workspace.Message{ID: 1, Role: workspace.AssistantRole, Status: workspace.Complete, Text: "**raw**"})})
	a.settings.Set(false)
	tt.Frame()
	if !tt.HasExactText("**raw**") || c.draft.Peek() != "unsent" {
		t.Fatal("lost draft or plain text view")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}

func TestThemeChoicesPersistWithoutLosingDraft(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	a.active.Peek().draft.Set("unsent")
	a.settings.Set(true)
	a.configPage.Set("preferences")
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 620, 480)
	defer tt.Close()
	for _, mode := range []string{"Dark", "Light", "System"} {
		if err := tt.Click(mode); err != nil {
			t.Fatal(err)
		}
		for len(a.work) > 0 {
			job := <-a.work
			job()
			tt.Frame()
		}
		reopened, err := loadApp(t.Context(), a.store, testSecrets{})
		if err != nil || reopened.theme.Peek() != strings.ToLower(mode) {
			t.Fatalf("theme %q did not survive reopening: %v", mode, err)
		}
		if a.active.Peek().draft.Peek() != "unsent" || !a.settings.Peek() {
			t.Fatal("theme change interrupted the current workspace")
		}
	}
}

func TestSettingsPagesRender(t *testing.T) {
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
	tester := ui.NewTester(func() {
		a.mainContext = ui.Current()
		a.view(false)
	}, 1160, 790)
	defer tester.Close()
	if err := tester.Click("Add your first provider"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tester.Find("Base URL"); !ok {
		t.Fatal("empty workspace action did not open the provider form")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Resize(620, 480)
	a.settings.Set(true)
	for page, want := range map[string]string{
		"providers": "Add provider", "assistants": "Add assistant", "projects": "Add project",
		"memory": "Memory", "tools": "Add MCP server", "data": "Import JSON…", "preferences": "Quick Chat shortcut",
	} {
		a.configPage.Set(page)
		tester.Frame()
		if _, ok := tester.Find(want); !ok {
			t.Fatalf("%s page is missing %q", page, want)
		}
		if len(a.work) != 0 {
			t.Fatalf("opening %s queued unexpected workspace changes", page)
		}
	}
	if len(tester.Untracked())+len(tester.StaticEffects()) != 0 {
		t.Fatalf("invalid bindings: %v, %v", tester.Untracked(), tester.StaticEffects())
	}
}

func TestDefaultModelSelection(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "defaults.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	p, err := store.SaveProvider(ctx, workspace.Provider{Name: "Local", API: workspace.Ollama, Endpoint: "http://127.0.0.1", Models: []string{"first", "second"}})
	if err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	a.settings.Set(true)
	a.configPage.Set("models")
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 960, 700)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	run := func() {
		for len(a.work) > 0 {
			job := <-a.work
			job()
			tt.Frame()
		}
	}
	for _, label := range []string{"New chats", "Summaries", "Chat titles"} {
		click(label)
		tt.Type("second")
		tt.Key(0, ui.KeyEnter)
		run()
	}
	click("Generate titles")
	run()
	reopened, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	got := reopened.defaults.Peek()
	want := modelRef{Provider: p.ID, ID: "second"}
	if !got.DisableTitles || got.Chat != want || got.Title != want || got.Summary != want || reopened.defaultModel() != want.model() || reopened.active.Peek().chat.Peek().Model.ID != "first" {
		t.Fatal(got)
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}

func TestTopicHistory(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "topics.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	chats, err := store.ImportTranscripts(ctx, []storage.Transcript{{Title: "Topics", Messages: []workspace.Message{
		{Role: workspace.User, Text: "question"}, {Role: workspace.AssistantRole, Text: "first answer"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	old := chats[0]
	if err := store.SaveSummary(ctx, old.BranchID, workspace.Summary{Through: 2, Text: "previous"}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveDraftText(ctx, old.ID, "keep"); err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 900, 720)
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
	click("Conversation actions")
	click("New topic")
	c := a.active.Peek()
	branch := c.chat.Peek().BranchID
	if branch == old.BranchID || len(c.rows.Peek()) != 0 || c.draft.Peek() != "keep" {
		t.Fatal("topic did not reset the transcript and preserve the draft")
	}
	if summary, err := store.Summary(ctx, branch); err != nil || summary.Through != 0 || summary.Text != "" {
		t.Fatal(summary, err)
	}
	click("Conversation actions")
	click("Topics and branches…")
	click("first answer")
	if c.chat.Peek().BranchID != old.BranchID || len(c.rows.Peek()) != 2 || c.draft.Peek() != "keep" {
		t.Fatal("failed to restore previous topic")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}

func TestConversationSettings(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "options.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 900, 720)
	defer tt.Close()
	for _, label := range []string{"Conversation actions", "Conversation settings…", "Recent turns including the current prompt"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	tt.Type("2")
	if err := tt.Click("Include global and project memory"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	for len(a.work) > 0 {
		job := <-a.work
		job()
		tt.Frame()
	}
	chat, err := store.Chat(ctx, a.active.Peek().id)
	if err != nil || chat.Assistant.HistoryTurns != 2 || !chat.Assistant.ExcludeMemory || len(a.assistants.Peek()) != 0 {
		t.Fatal(chat, err)
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}

func TestQuoteInDraft(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "quote.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, err := loadApp(t.Context(), store, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.quitting = true
	c := a.active.Peek()
	c.draft.Set("原草稿")
	c.rows.Set([]*messageRow{newRow(workspace.Message{ID: 1, Position: 1, Role: workspace.AssistantRole, Status: workspace.Complete, Text: "First\r\n第二行"})})
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 900, 610)
	defer tt.Close()
	for _, label := range []string{"Message actions", "Quote in draft"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	tt.Type("Next")
	if got := c.draft.Peek(); got != "原草稿\n\n> First\n> 第二行\n\nNext" {
		t.Fatalf("draft = %q", got)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Key(ui.Cmd, ui.KeyZ)
	if got := c.draft.Peek(); got != "原草稿" {
		t.Fatalf("undo = %q", got)
	}
}

func TestTranscriptShowsToolCalls(t *testing.T) {
	a := &app{language: ui.NewSignal("en"), reading: ui.NewSignal(readingOptions{})}
	message := workspace.Message{
		ID: 1, Position: 1, Role: workspace.AssistantRole, Status: workspace.Complete, Text: "done",
		ToolCalls: []workspace.ToolCall{{
			ID: "call_1", Name: "web_search", Arguments: `{"query":"x"}`,
			Output: "Result\nhttps://example.com", Status: workspace.ToolComplete,
		}},
	}
	current := newConversation(workspace.Chat{}, workspace.Draft{}, []workspace.Message{message}, workspace.Anchor{})
	tester := ui.NewTester(func() { a.transcript(current, true, func(*messageRow) {}) }, 580, 420)
	defer tester.Close()
	if err := tester.Click("web_search"); err != nil {
		t.Fatal(err)
	}
	if !tester.HasExactText("Result") {
		t.Fatal("expanded tool card did not show its result")
	}
	if _, ok := tester.Find("example.com"); !ok {
		t.Fatal("tool card did not show its source link")
	}
	if len(tester.Untracked())+len(tester.StaticEffects()) != 0 {
		t.Fatalf("invalid bindings: %v, %v", tester.Untracked(), tester.StaticEffects())
	}
}

func BenchmarkTranscriptStream(b *testing.B) {
	a := &app{language: ui.NewSignal("en"), reading: ui.NewSignal(readingOptions{})}
	messages := make([]workspace.Message, storage.MaxPage)
	for i := range messages {
		messages[i] = workspace.Message{
			ID: int64(i + 1), Position: int64(i + 1), Role: workspace.AssistantRole, Status: workspace.Complete,
			Text: strings.Repeat("A paragraph of **Markdown** with some Chinese text 灯塔.\n\n", 1+i%7),
		}
	}
	seed := strings.Repeat("A streamed line of Markdown with Chinese text 灯塔.\n\n", 320)
	messages[len(messages)-1].Text = seed
	messages[len(messages)-1].Status = workspace.Generating
	current := newConversation(workspace.Chat{}, workspace.Draft{}, messages, workspace.Anchor{})
	tester := ui.NewTester(func() { a.transcript(current, true, func(*messageRow) {}) }, 580, 420)
	defer tester.Close()
	latest := current.rows.Peek()[len(messages)-1]
	text := seed
	b.ReportAllocs()
	for b.Loop() {
		if len(text) >= len(seed)+(8<<10) {
			text = seed
		}
		text += "A streamed update with a sentence. "
		reply := latest.message.Peek()
		reply.Text = text
		latest.message.Set(reply)
		tester.Frame()
	}
}
