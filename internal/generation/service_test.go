package generation

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Sanjeever/chatquay/internal/credentials"
	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

type noSecrets struct{}
type echoTools struct{}

func (echoTools) Definitions() []provider.Tool {
	return []provider.Tool{{Name: "echo", Schema: json.RawMessage(`{"type":"object"}`)}}
}

func (echoTools) Call(context.Context, workspace.ToolCall) (string, error) { return "tool-output", nil }
func (echoTools) Close() error                                             { return nil }

func (noSecrets) Get(string) (string, error) { return "", credentials.ErrNotFound }
func (noSecrets) Set(string, string) error   { return nil }
func (noSecrets) Delete(string) error        { return nil }

func TestHistoryScope(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "scope.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.SetSetting(ctx, "memory", "private memory"); err != nil {
		t.Fatal(err)
	}
	topics, err := store.ImportTranscripts(ctx, []storage.Transcript{{Title: "History", Messages: []workspace.Message{
		{Role: workspace.User, Text: "old"}, {Role: workspace.AssistantRole, Text: "old answer"},
		{Role: workspace.User, Text: "recent"}, {Role: workspace.AssistantRole, Text: "recent answer"},
		{Role: workspace.User, Text: "current"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	chat := topics[0]
	s := New(store, noSecrets{}, provider.New())
	defer s.Close()
	chat.Assistant = workspace.Assistant{Instruction: "role", HistoryTurns: 2, ExcludeMemory: true}
	input, err := s.input(ctx, Request{Chat: chat}, chat.BranchID, 6)
	if err != nil || input.Instruction != "role" || len(input.History) != 3 || input.History[0].Text != "recent" || input.History[2].Text != "current" {
		t.Fatalf("%+v %v", input, err)
	}
	chat.Assistant = workspace.Assistant{}
	input, err = s.input(ctx, Request{Chat: chat}, chat.BranchID, 6)
	if err != nil || len(input.History) != 5 || !strings.Contains(input.Instruction, "private memory") {
		t.Fatalf("%+v %v", input, err)
	}
}

func BenchmarkTextHistory(b *testing.B) {
	ctx := b.Context()
	store, err := storage.Open(ctx, filepath.Join(b.TempDir(), "history.sqlite"), true)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()
	topic := storage.Transcript{Title: "History"}
	for range 512 {
		topic.Messages = append(topic.Messages, workspace.Message{Role: workspace.User, Text: "Show me an example. 举个例子。"},
			workspace.Message{Role: workspace.AssistantRole, Text: "Here is some **Markdown** with 中文 and a code block.\n\n```go\nvar n int\n```"})
	}
	chats, err := store.ImportTranscripts(ctx, []storage.Transcript{topic})
	if err != nil {
		b.Fatal(err)
	}
	chat := chats[0]
	chat.Assistant.Context = 128000
	s := New(store, noSecrets{}, provider.New())
	defer s.Close()
	b.ReportAllocs()
	for b.Loop() {
		in, err := s.input(ctx, Request{Chat: chat}, chat.BranchID, 1025)
		if err != nil || len(in.History) != 1024 {
			b.Fatal(len(in.History), err)
		}
	}
}

func TestToolCallProgress(t *testing.T) {
	var mu sync.Mutex
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		round := requests
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		if round == 1 {
			io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_1\",\"function\":{\"name\":\"echo\",\"arguments\":\"{\\\"value\\\":\\\"x\\\"}\"}}]}}]}\n\n")
			io.WriteString(w, "data: {\"choices\":[{\"finish_reason\":\"tool_calls\"}],\"usage\":{\"prompt_tokens\":5,\"completion_tokens\":1,\"total_tokens\":6}}\n\n")
			io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"done\"}}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":2,\"total_tokens\":12}}\n\n")
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer server.Close()
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "workspace.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	service := New(store, noSecrets{}, provider.New())
	defer service.Close()
	cfg := workspace.Provider{ID: "p", Name: "Fixture", API: workspace.ChatCompletions, Endpoint: server.URL}
	chat, err := store.CreateChat(ctx, workspace.Chat{Model: workspace.Model{ProviderID: cfg.ID, ID: "model"}})
	if err != nil {
		t.Fatal(err)
	}
	var seen []workspace.Message
	err = service.Run(Request{
		Chat: chat, Provider: cfg, Prompt: &workspace.Message{Text: "test"},
		OpenTools: func(context.Context) (Tools, error) { return echoTools{}, nil },
	}, func(update Update) { seen = append(seen, update.Reply) })
	if err != nil {
		t.Fatal(err)
	}
	var running, complete bool
	for _, message := range seen {
		for _, call := range message.ToolCalls {
			running = running || call.Status == workspace.ToolRunning
			complete = complete || call.Status == workspace.ToolComplete && call.Output == "tool-output"
		}
	}
	if !running || !complete {
		t.Fatalf("tool updates = %+v", seen)
	}
	reply, err := store.Message(ctx, chat.BranchID, 2)
	if err != nil || reply.Text != "done" || len(reply.ToolCalls) != 1 ||
		reply.ToolCalls[0].Status != workspace.ToolComplete || reply.ToolCalls[0].Output != "tool-output" {
		t.Fatalf("persisted reply = %+v, %v", reply, err)
	}
	if len(reply.AvailableTools) != 1 || reply.AvailableTools[0] != "echo" {
		t.Fatal("missing discovered tools", reply.AvailableTools)
	}
	if reply.Usage.Input != 15 || reply.Usage.Context != 12 {
		t.Fatalf("usage = %+v", reply.Usage)
	}
	if reply.Created <= 0 || reply.FirstOutput <= 0 || reply.Elapsed < reply.FirstOutput {
		t.Fatal("invalid generation timings", reply.Created, reply.FirstOutput, reply.Elapsed)
	}
}

func TestIndependentTurnsAndPartialReply(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Model string }
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"received\"}}]}\n\n")
		w.(http.Flusher).Flush()
		if input.Model == "slow" {
			<-r.Context().Done()
			return
		}
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer server.Close()
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "workspace.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	service := New(store, noSecrets{}, provider.New())
	defer service.Close()
	cfg := workspace.Provider{ID: "p", Name: "Fixture", API: workspace.ChatCompletions, Endpoint: server.URL}
	var chats []workspace.Chat
	for _, id := range []string{"slow", "fast"} {
		chat, err := store.CreateChat(ctx, workspace.Chat{Model: workspace.Model{ProviderID: cfg.ID, ID: id}})
		if err != nil {
			t.Fatal(err)
		}
		chats = append(chats, chat)
	}
	partial := make(chan struct{})
	var once sync.Once
	run := func(chat workspace.Chat) <-chan error {
		done := make(chan error, 1)
		go func() {
			done <- service.Run(Request{Chat: chat, Provider: cfg, Prompt: &workspace.Message{Text: "test"}}, func(u Update) {
				if chat.Model.ID == "slow" && u.Reply.Text != "" {
					once.Do(func() { close(partial) })
				}
			})
		}()
		return done
	}
	slow := run(chats[0])
	select {
	case <-partial:
	case err := <-slow:
		t.Fatalf("slow turn ended early: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("no partial reply")
	}
	fast := run(chats[1])
	select {
	case err := <-fast:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("independent turn was blocked")
	}
	service.Stop(chats[0].ID)
	select {
	case err := <-slow:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("stop did not cancel the stream")
	}
	for i, want := range []workspace.Status{workspace.Stopped, workspace.Complete} {
		msg, err := store.Message(ctx, chats[i].BranchID, 2)
		if err != nil || msg.Text != "received" || msg.Status != want {
			t.Fatalf("persisted reply %d: %+v, %v", i, msg, err)
		}
	}
}
