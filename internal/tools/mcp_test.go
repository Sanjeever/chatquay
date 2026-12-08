package tools

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestConfiguredMCP(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	s, err := Open(ctx, Config{Program: binary, Args: []string{"-test.run=^TestMCPFixtureProcess$", "--", "chatquay-mcp-fixture"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	definitions := s.Definitions()
	if len(definitions) != 1 || definitions[0].Name != "mcp_1_fixture_echo" {
		t.Fatalf("tools = %+v", definitions)
	}
	output, err := s.Call(ctx, workspace.ToolCall{Name: definitions[0].Name, Arguments: `{"value":"灯塔"}`})
	if err != nil || output != "灯塔" {
		t.Fatalf("result = %q, %v", output, err)
	}
	if _, err := s.Call(ctx, workspace.ToolCall{Name: "unconfigured", Arguments: "{}"}); err == nil {
		t.Fatal("unconfigured tool accepted")
	}
}

func TestMCPFixtureProcess(t *testing.T) {
	if os.Args[len(os.Args)-1] != "chatquay-mcp-fixture" {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var request struct {
			ID     int
			Method string
			Params struct {
				Cursor, Name string
				Arguments    json.RawMessage
			}
		}
		if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
			os.Exit(2)
		}
		if request.ID == 0 {
			continue
		}
		result := ""
		switch request.Method {
		case "initialize":
			result = `{"protocolVersion":"2025-11-25","capabilities":{"tools":{}}}`
		case "tools/list":
			if request.Params.Cursor == "" {
				result = `{"tools":[],"nextCursor":"second"}`
			} else {
				result = `{"tools":[{"name":"fixture.echo","inputSchema":{"type":"object"}}]}`
			}
		case "tools/call":
			var args struct{ Value string }
			if request.Params.Name != "fixture.echo" || json.Unmarshal(request.Params.Arguments, &args) != nil {
				os.Exit(2)
			}
			raw, _ := json.Marshal(args.Value)
			result = `{"content":[{"type":"text","text":` + string(raw) + `}]}`
		}
		if strings.TrimSpace(result) == "" {
			os.Exit(2)
		}
		fmt.Printf("{\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":%s}\n", request.ID, result)
	}
	os.Exit(0)
}
