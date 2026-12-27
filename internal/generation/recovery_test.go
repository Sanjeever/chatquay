package generation

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

type failingTools struct {
	echoTools
	count atomic.Int32
}

func (f *failingTools) Call(context.Context, workspace.ToolCall) (string, error) {
	f.count.Add(1)
	return "", errors.New("private diagnostic")
}

func TestContinueWithoutRepeatingTools(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "test.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var rounds atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if rounds.Add(1) == 1 {
			io.WriteString(w, `{"choices":[{"message":{"tool_calls":[{"id":"one","function":{"name":"echo","arguments":"{}"}},{"id":"two","function":{"name":"echo","arguments":"{}"}}]}}]}`)
			return
		}
		raw := string(body)
		if strings.Contains(raw, "private diagnostic") || strings.Contains(raw, `"tools":`) || !strings.Contains(raw, "Skipped after") || !strings.Contains(raw, "Tool failed") {
			t.Error("unsafe recovery round")
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"Finished without tools"}}]}`)
	}))
	defer server.Close()
	cfg := workspace.Provider{ID: "p", Endpoint: server.URL, API: workspace.ChatCompletions, Buffered: true}
	chat, err := store.CreateChat(ctx, workspace.Chat{Model: workspace.Model{ProviderID: "p", ID: "test"}})
	if err != nil {
		t.Fatal(err)
	}
	service := New(store, noSecrets{}, provider.New())
	defer service.Close()
	tools := &failingTools{}
	request := Request{Chat: chat, Provider: cfg, Prompt: &workspace.Message{Text: "test"},
		OpenTools:            func(context.Context) (Tools, error) { return tools, nil },
		ContinueWithoutTools: func(ctx context.Context, name string) bool { return name == "echo" }}
	if err := service.Run(request, func(Update) {}); err != nil {
		t.Fatal(err)
	}
	reply, err := store.Message(ctx, chat.BranchID, 2)
	if err != nil || tools.count.Load() != 1 || rounds.Load() != 2 || reply.Status != workspace.Complete || len(reply.ToolCalls) != 2 || reply.ToolCalls[1].Status != workspace.ToolFailed {
		t.Fatal(reply, err)
	}
}
