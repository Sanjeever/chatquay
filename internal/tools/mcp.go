package tools

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/Sanjeever/chatquay/internal/provider"
)

const (
	maxMCPFrame = 256 << 10
	maxMCPBytes = 4 << 20
)

type mcpClient struct {
	proc   *exec.Cmd
	input  io.WriteCloser
	output *bufio.Scanner
	stdout io.ReadCloser
	cancel context.CancelFunc
	id     int
	remote *httpSession
}

func openMCP(ctx context.Context, server Server) (*mcpClient, []provider.Tool, error) {
	if server.Endpoint != "" {
		client := &mcpClient{remote: &httpSession{endpoint: server.Endpoint, bearer: server.Bearer, remaining: maxMCPBytes}}
		defs, err := client.initialize(ctx)
		if err != nil {
			client.close()
			return nil, nil, err
		}
		return client, defs, nil
	}
	procCtx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(procCtx, server.Program, server.Args...)
	configureProcess(cmd)
	cmd.WaitDelay = 2 * time.Second
	input, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, nil, fmt.Errorf("MCP server %q: cannot initialize input", server.Name)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		input.Close()
		return nil, nil, fmt.Errorf("MCP server %q: cannot initialize output", server.Name)
	}
	if err := cmd.Start(); err != nil {
		cancel()
		input.Close()
		output.Close()
		return nil, nil, fmt.Errorf("MCP server %q: cannot start program", server.Name)
	}
	scanner := bufio.NewScanner(io.LimitReader(output, maxMCPBytes))
	scanner.Buffer(make([]byte, 4096), maxMCPFrame)
	client := &mcpClient{proc: cmd, input: input, output: scanner, stdout: output, cancel: cancel}
	context.AfterFunc(procCtx, func() {
		input.Close()
		output.Close()
	})
	definitions, err := client.initialize(ctx)
	if err != nil {
		client.close()
		return nil, nil, fmt.Errorf("MCP server %q: %w", server.Name, err)
	}
	return client, definitions, nil
}

func (m *mcpClient) initialize(ctx context.Context) ([]provider.Tool, error) {
	var server struct {
		ProtocolVersion string
		Capabilities    map[string]json.RawMessage
	}
	if err := m.request(ctx, "initialize", map[string]any{"protocolVersion": "2025-11-25",
		"capabilities": map[string]any{}, "clientInfo": map[string]string{"name": "ChatQuay", "version": "0.1.0"}}, &server); err != nil {
		return nil, err
	}
	switch server.ProtocolVersion {
	case "2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25":
	default:
		return nil, errors.New("unsupported MCP protocol version")
	}
	if m.remote != nil {
		if server.ProtocolVersion == "2024-11-05" {
			return nil, errors.New("MCP server does not support Streamable HTTP")
		}
		m.remote.version = server.ProtocolVersion
	}
	if err := m.write(ctx, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}); err != nil {
		return nil, err
	}
	if _, ok := server.Capabilities["tools"]; !ok {
		return nil, nil
	}
	var result []provider.Tool
	cursor := ""
	for range 8 {
		var page struct {
			NextCursor string
			Tools      []struct {
				Name, Description string
				InputSchema       json.RawMessage
			}
		}
		params := map[string]any{}
		if cursor != "" {
			params["cursor"] = cursor
		}
		if err := m.request(ctx, "tools/list", params, &page); err != nil {
			return nil, err
		}
		for _, tool := range page.Tools {
			if len(result) >= 64 || len(tool.InputSchema) > maxResult || len(tool.Description) > 4096 ||
				tool.Name == "" || !json.Valid(tool.InputSchema) {
				return nil, errors.New("MCP tool catalog exceeds supported limits")
			}
			result = append(result, provider.Tool{Name: tool.Name, Description: tool.Description, Schema: tool.InputSchema})
		}
		if page.NextCursor == "" {
			return result, nil
		}
		cursor = page.NextCursor
	}
	return nil, errors.New("MCP tool catalog exceeds eight pages")
}

func safeName(value string) string {
	raw := []byte(value)
	if len(raw) > 50 {
		raw = raw[:50]
	}
	for i, ch := range raw {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-') {
			raw[i] = '_'
		}
	}
	return string(raw)
}

func (m *mcpClient) write(ctx context.Context, value any) error {
	if m.remote != nil {
		return m.remote.post(ctx, value, 0, nil)
	}
	data, err := json.Marshal(value)
	if err != nil || len(data) >= maxMCPFrame {
		return errors.New("invalid MCP request")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	timeout := time.AfterFunc(10*time.Second, m.cancel)
	defer timeout.Stop()
	if _, err := m.input.Write(append(data, '\n')); err != nil {
		return errors.New("cannot write MCP request")
	}
	return nil
}

func (m *mcpClient) request(ctx context.Context, method string, params any, result any) error {
	m.id++
	if m.remote != nil {
		return m.remote.post(ctx, map[string]any{"jsonrpc": "2.0", "id": m.id, "method": method, "params": params}, m.id, result)
	}
	timeout := time.AfterFunc(10*time.Second, m.cancel)
	defer timeout.Stop()
	if err := m.write(ctx, map[string]any{"jsonrpc": "2.0", "id": m.id, "method": method, "params": params}); err != nil {
		return err
	}
	for range 128 {
		if !m.output.Scan() {
			break
		}
		var response struct {
			ID     json.RawMessage
			Result json.RawMessage
			Error  json.RawMessage
			Method string
		}
		if json.Unmarshal(m.output.Bytes(), &response) != nil {
			return errors.New("invalid MCP response")
		}
		if response.Method != "" && len(response.ID) != 0 {
			if err := m.write(ctx, map[string]any{"jsonrpc": "2.0", "id": response.ID,
				"error": map[string]any{"code": -32601, "message": "Method not supported"}}); err != nil {
				return err
			}
			continue
		}
		var id int
		if json.Unmarshal(response.ID, &id) != nil || id != m.id {
			continue
		}
		if len(response.Error) > 0 || json.Unmarshal(response.Result, result) != nil {
			return errors.New("MCP request failed")
		}
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.New("MCP server did not return a response within the limits")
}

func (m *mcpClient) close() {
	if m.remote != nil {
		m.remote.close()
		return
	}
	m.input.Close()
	m.stdout.Close()
	m.cancel()
	_ = m.proc.Wait()
}
