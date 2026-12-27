package desktop

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestQueueDrainsOnlyAfterCompletedTurn(t *testing.T) {
	type request struct {
		prompt string
		finish chan string
	}
	requests := make(chan request, 4)
	shutdown := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Messages []struct{ Content string } }
		if json.NewDecoder(r.Body).Decode(&input) != nil || len(input.Messages) == 0 {
			t.Error("invalid chat request")
			return
		}
		item := request{input.Messages[len(input.Messages)-1].Content, make(chan string, 1)}
		requests <- item
		select {
		case reason := <-item.finish:
			io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"},\"finish_reason\":\""+reason+"\"}]}\n\ndata: [DONE]\n\n")
		case <-r.Context().Done():
		case <-shutdown:
		}
	}))
	defer server.Close()
	defer close(shutdown)
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "queue.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.SaveProvider(ctx, workspace.Provider{Name: "Fixture", API: workspace.ChatCompletions, Endpoint: server.URL, Models: []string{"fixture"}}); err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	a.defaults.Set(modelDefaults{DisableTitles: true})
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 960, 720)
	defer tt.Close()
	jobs := func() {
		tt.Frame()
		for len(a.work) > 0 {
			job := <-a.work
			job()
			tt.Frame()
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	wait := func(want string) chan string {
		t.Helper()
		select {
		case item := <-requests:
			if item.prompt != want {
				t.Fatalf("received %q want %q", item.prompt, want)
			}
			jobs()
			return item.finish
		case <-time.After(3 * time.Second):
			t.Fatal("missing request", want)
			return nil
		}
	}
	send := func(text string) {
		click("Message")
		tt.Type(text)
		tt.Key(ui.Cmd, ui.KeyEnter)
		jobs()
	}
	send("one")
	first := wait("one")
	if !tt.HasExactText("Running") {
		t.Fatal("missing sidebar activity")
	}
	send("two")
	send("three")
	if !tt.HasExactText("Queued 2") {
		t.Fatal("missing queue count")
	}
	if len(a.active.Peek().pending.Peek()) != 2 {
		t.Fatal("follow-ups missing")
	}
	first <- "stop"
	a.workers.Wait()
	jobs()
	second := wait("two")
	second <- "length"
	a.workers.Wait()
	jobs()
	c := a.active.Peek()
	if len(requests) != 0 || c.busy.Peek() || !c.paused.Peek() || len(c.pending.Peek()) != 1 {
		t.Fatal("truncated response did not park remaining message")
	}
	if a.running.PeekLen() != 0 {
		t.Fatal("stale activity")
	}
	click("Resume queue")
	jobs()
	third := wait("three")
	send("four")
	click("Stop generating")
	a.workers.Wait()
	jobs()
	if !c.paused.Peek() || len(requests) != 0 || len(c.pending.Peek()) != 1 {
		t.Fatal("sent after cancellation")
	}
	third <- "stop"
	restored, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	rc := restored.active.Peek()
	if !rc.paused.Peek() || len(rc.pending.Peek()) != 1 || rc.pending.Peek()[0].Text != "four" {
		t.Fatal("lost queued text or resumed automatically")
	}
}

func TestComposerQueue(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "queue.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(raw), "follow-up") || strings.Contains(string(raw), "unsent") {
			t.Error("wrong queued request")
		}
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"reply\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	cfg, err := store.SaveProvider(ctx, workspace.Provider{Name: "test", API: workspace.ChatCompletions, Endpoint: server.URL, Models: []string{"fixture"}})
	if err != nil {
		t.Fatal(err)
	}
	chat, err := store.CreateChat(ctx, workspace.Chat{Title: "Queue", Model: workspace.Model{ID: "fixture", ProviderID: cfg.ID}})
	if err != nil {
		t.Fatal(err)
	}
	var reply workspace.Message
	if _, err := store.BeginTurn(ctx, chat, nil, &workspace.Message{Text: "first"}, &reply); err != nil {
		t.Fatal(err)
	}
	reply.Text = "done"
	reply.Status = workspace.Complete
	if err := store.SaveReply(ctx, reply); err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 860, 610)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	run := func() {
		t.Helper()
		if len(a.work) == 0 {
			t.Fatal("no queued workspace operation")
		}
		for len(a.work) > 0 {
			job := <-a.work
			job()
			tt.Frame()
		}
	}
	c := a.active.Peek()
	c.busy.Set(true)
	tt.Frame()
	click("Message")
	tt.Type("follow-up")
	click("Queue message")
	run()
	if len(c.pending.Peek()) != 1 || c.draft.Peek() != "" {
		t.Fatal(c.pending.Peek(), c.draft.Peek(), c.notice.Peek(), c.queueWrite.Peek())
	}
	click("Queued (1)")
	if _, ok := tt.Find("Edit queued message"); !ok {
		t.Fatal("missing edit action")
	}
	tt.Key(0, ui.KeyEscape)
	click("Stop generating")
	c.busy.Set(false)
	c.draft.Set("unsent")
	tt.Frame()
	a.drainQueue(c)
	if len(a.work) != 0 || !c.paused.Peek() {
		t.Fatal("stop did not pause queue")
	}
	click("Resume queue")
	run()
	a.workers.Wait()
	tt.Frame()
	if c.busy.Peek() || len(c.pending.Peek()) != 0 || c.draft.Peek() != "unsent" {
		t.Fatal("queued turn did not leave the new draft intact")
	}
	page, err := store.Page(ctx, chat.BranchID, 0, 8)
	if err != nil || len(page) != 4 || page[2].Text != "follow-up" || page[3].Text != "reply" || page[3].Status != workspace.Complete {
		t.Fatal(page, err)
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
