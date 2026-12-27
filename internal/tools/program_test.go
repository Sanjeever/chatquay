package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestAgentProgramFixture(t *testing.T) {
	if len(os.Args) < 3 || os.Args[len(os.Args)-2] != "chatquay-program-fixture" {
		return
	}
	if os.Getenv("CHATQUAY_PRIVATE_TEST") != "" {
		os.Exit(2)
	}
	switch os.Args[len(os.Args)-1] {
	case "many":
		fmt.Print(strings.Repeat("x", 40000))
	case "wait":
		time.Sleep(4 * time.Second)
	case "ok":
		if err := os.WriteFile("ran", []byte("ok"), 0600); err != nil {
			os.Exit(1)
		}
		fmt.Print("program output")
	}
	os.Exit(0)
}

func TestAgentProgramReview(t *testing.T) {
	t.Setenv("CHATQUAY_PRIVATE_TEST", "hidden")
	ctx := t.Context()
	s, err := Open(ctx, Config{}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	dir := t.TempDir()
	var grantRun, grantOutput bool
	denied := errors.New("denied")
	var reviewed bool
	err = s.EnableAgent(dir, func(ctx context.Context, op Operation) error {
		switch op.Name {
		case "workspace_run":
			if !grantRun {
				return denied
			}
		case "workspace_output":
			if !strings.Contains(op.After, "program output") {
				t.Fatal("wrong output")
			}
			reviewed = true
			if !grantOutput {
				return denied
			}
		default:
			t.Fatal("unexpected operation")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	call := func(ctx context.Context, mode string) (string, error) {
		data, _ := json.Marshal(map[string][]string{"args": {"-test.run=^TestAgentProgramFixture$", "--", "chatquay-program-fixture", mode}})
		return s.Call(ctx, workspace.ToolCall{Name: "workspace_run", Arguments: string(data)})
	}
	if _, err := call(ctx, "ok"); err == nil {
		t.Fatal("command tool available by default")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.EnableProgram(exe); err != nil {
		t.Fatal(err)
	}
	if _, err := call(ctx, "ok"); !errors.Is(err, denied) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("ran before approval")
	}
	grantRun = true
	if text, err := call(ctx, "ok"); !errors.Is(err, denied) || text != "" || !reviewed {
		t.Fatal(text, err)
	}
	grantOutput = true
	if text, err := call(ctx, "ok"); err != nil || text != "exit_code=0\nprogram output" {
		t.Fatal(text, err)
	}
	if _, err := call(ctx, "many"); err == nil {
		t.Fatal("accepted excessive output")
	}
	timed, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if _, err := call(timed, "wait"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
