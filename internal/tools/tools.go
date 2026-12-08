package tools

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

const maxResult = 48 << 10

type Config struct {
	Search, Program string
	Args            []string
}

type Session struct {
	definitions []provider.Tool
	search      string
	key         string
	mcp         *mcpClient
	names       map[string]string
}

func Open(ctx context.Context, cfg Config, key string) (*Session, error) {
	session := &Session{search: cfg.Search, key: key, names: make(map[string]string)}
	if key != "" && (cfg.Search == "tavily" || cfg.Search == "brave") {
		session.definitions = append(session.definitions, provider.Tool{Name: "web_search",
			Description: "Search the web for current information.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`)})
	}
	if cfg.Program != "" {
		client, definitions, names, err := openMCP(ctx, cfg)
		if err != nil {
			return nil, err
		}
		session.mcp, session.names = client, names
		session.definitions = append(session.definitions, definitions...)
	}
	return session, nil
}

func (s *Session) Definitions() []provider.Tool { return s.definitions }

func (s *Session) Call(ctx context.Context, call workspace.ToolCall) (string, error) {
	if !json.Valid([]byte(call.Arguments)) || len(call.Arguments) > maxResult {
		return "", errors.New("invalid tool arguments")
	}
	if call.Name == "web_search" && s.key != "" {
		var args struct{ Query string }
		if json.Unmarshal([]byte(call.Arguments), &args) != nil || args.Query == "" || len(args.Query) > 2048 {
			return "", errors.New("invalid web search query")
		}
		return search(ctx, s.search, s.key, args.Query)
	}
	name, ok := s.names[call.Name]
	if !ok || s.mcp == nil {
		return "", errors.New("provider requested an unavailable tool")
	}
	var output struct {
		Content []struct{ Type, Text string }
	}
	err := s.mcp.request(ctx, "tools/call", map[string]any{"name": name, "arguments": json.RawMessage(call.Arguments)}, &output)
	if err != nil {
		return "", err
	}
	var text strings.Builder
	for _, item := range output.Content {
		if item.Type == "text" {
			if text.Len()+len(item.Text)+1 > maxResult {
				return "", errors.New("tool response exceeds 48 KiB")
			}
			text.WriteString(item.Text)
			text.WriteByte('\n')
		}
	}
	return strings.TrimSpace(text.String()), nil
}

func (s *Session) Close() error {
	if s.mcp != nil {
		s.mcp.close()
	}
	return nil
}
