package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestWorkspaceApproval(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	file := filepath.Join(root, "notes.txt")
	session, err := Open(ctx, Config{}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if len(session.Definitions()) != 0 {
		t.Fatal("implicit local access")
	}
	decision := errors.New("denied")
	var reviews []Operation
	var concurrent bool
	err = session.EnableAgent(root, func(ctx context.Context, op Operation) error {
		reviews = append(reviews, op)
		if concurrent {
			return os.WriteFile(file, []byte("edited concurrently"), 0600)
		}
		return decision
	})
	if err != nil {
		t.Fatal(err)
	}
	write := workspace.ToolCall{Name: "workspace_write", Arguments: `{"path":"notes.txt","text":"本地确认"}`}
	if _, err := session.Call(ctx, write); !errors.Is(err, decision) {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("wrote without approval")
	}
	decision = nil
	if _, err := session.Call(ctx, write); err != nil {
		t.Fatal(err)
	}
	read := workspace.ToolCall{Name: "workspace_read", Arguments: `{"path":"notes.txt"}`}
	if text, err := session.Call(ctx, read); err != nil || text != "本地确认" {
		t.Fatal(text, err)
	}
	if text, err := session.Call(ctx, workspace.ToolCall{Name: "workspace_list", Arguments: `{"path":"."}`}); err != nil || !strings.Contains(text, "notes.txt") {
		t.Fatal(text, err)
	}
	if len(reviews) != 4 || reviews[2].After != "本地确认" {
		t.Fatal("missing data preview")
	}
	for _, args := range []string{`{"path":"../outside"}`, `{"path":".env"}`, `{"path":"/tmp/source"}`} {
		if _, err := session.Call(ctx, workspace.ToolCall{Name: "workspace_read", Arguments: args}); err == nil {
			t.Fatal(args)
		}
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink("notes.txt", filepath.Join(root, "alias")); err != nil {
			t.Fatal(err)
		}
		if _, err := session.Call(ctx, workspace.ToolCall{Name: "workspace_read", Arguments: `{"path":"alias"}`}); err == nil {
			t.Fatal("accepted symlink")
		}
	}
	if len(reviews) != 4 {
		t.Fatal("invalid path reached approval")
	}
	concurrent = true
	if _, err := session.Call(ctx, write); err == nil {
		t.Fatal("ignored concurrent change")
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != "edited concurrently" {
		t.Fatal(string(got), err)
	}
	concurrent = false
	if _, err := session.Call(ctx, write); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != "本地确认" {
		t.Fatal(string(got), err)
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := session.Call(cancelCtx, write); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
