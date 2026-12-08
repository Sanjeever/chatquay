package generation

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Sanjeever/chatquay/internal/credentials"
	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

type noSecrets struct{}

func (noSecrets) Get(string) (string, error) { return "", credentials.ErrNotFound }
func (noSecrets) Set(string, string) error   { return nil }
func (noSecrets) Delete(string) error        { return nil }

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
