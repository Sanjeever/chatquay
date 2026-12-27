package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/provider"
)

func (s *Session) EnableProgram(program string) error {
	if s.agent == nil || !filepath.IsAbs(program) || len(s.definitions) >= maxTools || s.agent.program != "" {
		return errors.New("choose a working folder and a single executable")
	}
	info, err := os.Lstat(program)
	if err != nil || !info.Mode().IsRegular() || runtime.GOOS == "windows" && !strings.EqualFold(filepath.Ext(program), ".exe") || runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0 {
		return errors.New("invalid executable")
	}
	s.agent.program = program
	s.agent.executable = info
	s.definitions = append(s.definitions, provider.Tool{Name: "workspace_run", Description: "Propose one invocation of the user-selected program " + filepath.Base(program) + ". Requires user review of arguments and separate review before sharing output. Timeout 30 seconds. Do not request shell expansion.",
		Schema: json.RawMessage(`{"type":"object","properties":{"args":{"type":"array","items":{"type":"string"},"maxItems":32}},"required":["args"],"additionalProperties":false}`)})
	return nil
}

type limitedOutput struct {
	data     bytes.Buffer
	cancel   context.CancelFunc
	exceeded bool
}

func (w *limitedOutput) Write(p []byte) (int, error) {
	if w.data.Len()+len(p) > 32<<10 {
		w.exceeded = true
		w.cancel()
		return 0, errors.New("output limit exceeded")
	}
	return w.data.Write(p)
}

func (a *agentSession) run(parent context.Context, raw string) (string, error) {
	var input struct {
		// Args are the exact arguments passed to the approved executable.
		Args []string `json:"args"`
	}
	if json.Unmarshal([]byte(raw), &input) != nil || input.Args == nil || len(input.Args) > 32 {
		return "", errors.New("invalid program arguments")
	}
	var preview strings.Builder
	preview.WriteString(strconv.QuoteToASCII(a.program))
	for _, arg := range input.Args {
		if len(arg) > 2048 || strings.ContainsRune(arg, 0) {
			return "", errors.New("invalid program argument")
		}
		preview.WriteByte('\n')
		preview.WriteString(strconv.QuoteToASCII(arg))
	}
	op := Operation{Name: "workspace_run", Directory: a.root.Name(), After: preview.String()}
	if err := a.approve(parent, op); err != nil {
		return "", err
	}
	if err := parent.Err(); err != nil {
		return "", err
	}
	executable, err := os.Lstat(a.program)
	if err != nil || !os.SameFile(a.executable, executable) || executable.ModTime() != a.executable.ModTime() {
		return "", errors.New("program changed since selection")
	}
	directory, err := os.Stat(op.Directory)
	original, statErr := a.root.Stat(".")
	if err != nil || statErr != nil || !os.SameFile(directory, original) {
		return "", errors.New("working directory changed")
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.program, input.Args...)
	cmd.Dir = op.Directory
	cmd.Env = []string{}
	for _, key := range []string{"PATH", "LANG", "SystemRoot", "TMPDIR", "TEMP", "TMP"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	configureProcess(cmd)
	cmd.WaitDelay = 2 * time.Second
	out := &limitedOutput{cancel: cancel}
	cmd.Stdout, cmd.Stderr = out, out
	err = cmd.Run()
	cancel()
	if parent.Err() != nil {
		return "", parent.Err()
	}
	if out.exceeded {
		return "", errors.New("program exceeded output limit")
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", errors.New("program timed out")
	}
	if err != nil && cmd.ProcessState == nil {
		return "", errors.New("could not start program")
	}
	if cmd.ProcessState == nil || !cmd.ProcessState.Exited() {
		return "", errors.New("program interrupted")
	}
	result := "exit_code=" + strconv.Itoa(cmd.ProcessState.ExitCode())
	if out.data.Len() == 0 {
		return result, nil
	}
	op.Name = "workspace_output"
	op.After = result + "\n" + strings.ToValidUTF8(out.data.String(), "�")
	if len(op.After) > maxResult || bytes.IndexByte(out.data.Bytes(), 0) >= 0 {
		return "", errors.New("invalid program output")
	}
	if err := a.approve(parent, op); err != nil {
		return "", err
	}
	return op.After, parent.Err()
}
