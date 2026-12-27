package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

const (
	maxResult  = 48 << 10
	maxServers = 8
	maxTools   = 128
)

type Server struct {
	ID, Name, Program string
	Args              []string
	// Endpoint selects Streamable HTTP instead of launching a local program.
	Endpoint string `json:"endpoint,omitempty"`
	// Bearer exists only for an authorized generation and is never serialized.
	Bearer string `json:"-"`
}

type Config struct {
	Search         string
	SearchEndpoint string
	Servers        []Server
}

func (c Config) SearchEnabled() bool { return c.Search != "" && c.Search != "off" }

// Decode reads stored configuration and accepts the earlier single-server
// shape while that shape may still exist in existing workspaces.
func Decode(raw string) (Config, error) {
	var cfg Config
	if strings.TrimSpace(raw) == "" {
		return cfg, nil
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return Config{}, err
	}
	var legacy struct {
		Program string
		Args    []string
	}
	if err := json.Unmarshal([]byte(raw), &legacy); err != nil {
		return Config{}, err
	}
	if legacy.Program != "" && len(cfg.Servers) == 0 {
		cfg.Servers = []Server{{ID: "legacy", Name: "MCP", Program: legacy.Program, Args: legacy.Args}}
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	switch c.Search {
	case "", "off", "tavily", "brave", "exa", "perplexity", "searxng":
	default:
		return errors.New("unsupported search engine")
	}
	if c.Search == "searxng" {
		if _, err := searxngEndpoint(c.SearchEndpoint); err != nil {
			return err
		}
	}
	if len(c.Servers) > maxServers {
		return fmt.Errorf("configure at most %d MCP servers", maxServers)
	}
	seen := make(map[string]bool)
	for _, server := range c.Servers {
		if server.ID == "" || server.ID == "search" || len(server.ID) > 128 {
			return errors.New("MCP server id is required")
		}
		if seen[server.ID] {
			return fmt.Errorf("duplicate MCP server id %q", server.ID)
		}
		seen[server.ID] = true
		if strings.TrimSpace(server.Name) == "" {
			return errors.New("MCP server name is required")
		}
		if server.Endpoint != "" {
			u, err := url.Parse(server.Endpoint)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(server.Endpoint, "#") || server.Program != "" || len(server.Args) != 0 {
				return errors.New("invalid MCP HTTP endpoint or mixed transports")
			}
			continue
		}
		if strings.TrimSpace(server.Program) == "" {
			return errors.New("MCP program is required")
		}
		if len(server.Args) > 64 {
			return fmt.Errorf("MCP server %q has too many arguments", server.Name)
		}
		for _, arg := range server.Args {
			if len(arg) > 4096 || strings.ContainsRune(arg, 0) {
				return fmt.Errorf("MCP server %q has an invalid argument", server.Name)
			}
		}
	}
	return nil
}

func searxngEndpoint(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("enter a valid SearXNG HTTP(S) URL")
	}
	base := strings.TrimRight(u.String(), "/")
	if !strings.HasSuffix(base, "/search") {
		base += "/search"
	}
	return base, nil
}

type toolTarget struct {
	client *mcpClient
	server string
	name   string
}

type Session struct {
	webApproval Approval
	mcpApproval Approval
	skills      map[string]string
	loadSkill   func(context.Context, string) (string, error)
	agent       *agentSession
	definitions []provider.Tool
	search      string
	endpoint    string
	key         string
	servers     []*mcpClient
	targets     map[string]toolTarget
}

// Open starts only the selected sources. A nil selection enables every
// configured source, an empty selection enables none.
func Open(ctx context.Context, cfg Config, key string, selected []string) (*Session, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	chosen := make(map[string]bool)
	if selected == nil {
		if cfg.SearchEnabled() {
			chosen["search"] = true
		}
		for _, server := range cfg.Servers {
			chosen[server.ID] = true
		}
	} else {
		for _, id := range selected {
			chosen[id] = true
		}
	}
	session := &Session{targets: make(map[string]toolTarget)}
	if chosen["search"] && cfg.SearchEnabled() && (cfg.Search == "searxng" || key != "") {
		session.search, session.endpoint, session.key = cfg.Search, cfg.SearchEndpoint, key
		session.definitions = append(session.definitions, provider.Tool{Name: "web_search",
			Description: "Search the web for current information.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`)})
	}
	for _, server := range cfg.Servers {
		if !chosen[server.ID] {
			continue
		}
		client, tools, err := openMCP(ctx, server)
		if err != nil {
			session.Close()
			return nil, err
		}
		session.servers = append(session.servers, client)
		for _, tool := range tools {
			if len(session.definitions) >= maxTools {
				session.Close()
				return nil, errors.New("configured MCP tools exceed the supported limit")
			}
			name := fmt.Sprintf("mcp_%d_%s", len(session.definitions)+1, safeName(tool.Name))
			session.targets[name] = toolTarget{client: client, name: tool.Name, server: server.Name}
			session.definitions = append(session.definitions, provider.Tool{Name: name, Description: tool.Description, Schema: tool.Schema})
		}
	}
	return session, nil
}

func (s *Session) Definitions() []provider.Tool { return s.definitions }

func (s *Session) ReviewMCP(approve Approval) { s.mcpApproval = approve }

func (s *Session) EnableSkills(selected []workspace.Skill, load func(context.Context, string) (string, error)) error {
	if len(s.definitions)+len(selected) > maxTools {
		return errors.New("too many selected skills")
	}
	s.skills = make(map[string]string, len(selected))
	s.loadSkill = load
	for i, item := range selected {
		name := fmt.Sprintf("skill_%d_%s", i+1, safeName(item.Name))
		s.skills[name] = item.ID
		s.definitions = append(s.definitions, provider.Tool{Name: name, Description: "Load the selected instructions for " + item.Name + ". " + item.Description,
			Schema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)})
	}
	return nil
}

func (s *Session) Call(ctx context.Context, call workspace.ToolCall) (string, error) {
	if !json.Valid([]byte(call.Arguments)) || len(call.Arguments) > maxResult {
		return "", errors.New("invalid tool arguments")
	}
	if s.agent != nil && strings.HasPrefix(call.Name, "workspace_") {
		return s.agent.call(ctx, call)
	}
	if call.Name == "read_page" && s.webApproval != nil {
		var args struct{ URL string }
		if json.Unmarshal([]byte(call.Arguments), &args) != nil {
			return "", errors.New("invalid page address")
		}
		address, err := pageURL(args.URL)
		if err != nil {
			return "", err
		}
		if err := s.webApproval(ctx, Operation{Name: "read_page", After: address.String()}); err != nil {
			return "", err
		}
		file, err := readPage(ctx, address, publicPages)
		if err != nil {
			return "", err
		}
		body := file.Data
		if len(body) > maxResult {
			n := maxResult - 32
			for !utf8.RuneStart(body[n]) {
				n--
			}
			return string(body[:n]) + "\n[excerpt truncated]", nil
		}
		return string(body), nil
	}
	if id, ok := s.skills[call.Name]; ok {
		body, err := s.loadSkill(ctx, id)
		if err != nil || len(body) > maxResult {
			return "", errors.New("cannot load selected skill")
		}
		return body, nil
	}
	if call.Name == "web_search" {
		if s.search == "" {
			return "", errors.New("web search is disabled")
		}
		var args struct{ Query string }
		if json.Unmarshal([]byte(call.Arguments), &args) != nil || args.Query == "" || len(args.Query) > 2048 {
			return "", errors.New("invalid web search query")
		}
		return search(ctx, s.search, s.endpoint, s.key, args.Query)
	}
	target, ok := s.targets[call.Name]
	if !ok {
		return "", errors.New("provider requested an unavailable tool")
	}
	if s.mcpApproval != nil {
		op := Operation{Name: "mcp_call", After: target.server + " / " + target.name + "\n\n" + call.Arguments}
		if err := s.mcpApproval(ctx, op); err != nil {
			return "", err
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}
	var output struct {
		Content []struct{ Type, Text string }
		// IsError indicates an application-level failure in the tool.
		IsError bool
		// StructuredContent holds a machine-readable response when text is absent.
		StructuredContent json.RawMessage
	}
	err := target.client.request(ctx, "tools/call", map[string]any{"name": target.name, "arguments": json.RawMessage(call.Arguments)}, &output)
	if err != nil {
		return "", err
	}
	if output.IsError {
		return "", errors.New("MCP tool reported a failure")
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
	if text.Len() == 0 && len(output.StructuredContent) > 0 {
		if len(output.StructuredContent) > maxResult {
			return "", errors.New("tool response exceeds 48 KiB")
		}
		return string(output.StructuredContent), nil
	}
	return strings.TrimSpace(text.String()), nil
}

func (s *Session) Close() error {
	for _, server := range s.servers {
		server.close()
	}
	if s.agent != nil {
		return s.agent.root.Close()
	}
	return nil
}
