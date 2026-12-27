package desktop

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/tools"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestConfigRoundTrip(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	source, err := storage.Open(ctx, filepath.Join(dir, "source.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	provider, err := source.SaveProvider(ctx, workspace.Provider{
		Name: "Local", Endpoint: "http://127.0.0.1:1", API: workspace.ChatCompletions, Models: []string{"m"},
		Capabilities: map[string]workspace.ModelCapability{"m": {Context: 64_000}},
		Headers:      map[string]string{"X-Title": "ChatQuay"},
		Body:         map[string]json.RawMessage{"enable_thinking": json.RawMessage("true")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := source.SaveAssistant(ctx, workspace.Assistant{Name: "Helper",
		Model: workspace.Model{ProviderID: provider.ID, ID: "m"}, Tools: []string{"search", "mcp-one"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := source.SaveProject(ctx, workspace.Project{Name: "Work", Instruction: "Be brief", Memory: "Prefers tables"}); err != nil {
		t.Fatal(err)
	}
	toolConfig, err := json.Marshal(tools.Config{
		Search: "searxng", SearchEndpoint: "https://search.example.com",
		Servers: []tools.Server{{ID: "mcp-one", Name: "MCP", Program: "/bin/echo", Args: []string{"x"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := source.SetSetting(ctx, "tools", string(toolConfig)); err != nil {
		t.Fatal(err)
	}
	app, err := loadApp(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.json")
	if err := app.exportConfig(ctx, path); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"chatquay-config"`)) || bytes.Contains(raw, []byte(`"api_key"`)) {
		t.Fatalf("exported configuration = %s", raw)
	}

	target, err := storage.Open(ctx, filepath.Join(dir, "target.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	targetApp, err := loadApp(ctx, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := targetApp.importConfig(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if outcome.Result != (storage.ImportResult{Providers: 1, Assistants: 1, Projects: 1}) {
		t.Fatalf("import result = %+v", outcome.Result)
	}
	if len(outcome.Providers) != 1 || len(outcome.Assistants) != 1 || len(outcome.Projects) != 1 {
		t.Fatalf("imported configuration = %+v", outcome)
	}
	if outcome.Providers[0].Capabilities["m"].Context != 64_000 || outcome.Providers[0].Headers["X-Title"] != "ChatQuay" {
		t.Fatalf("imported provider = %+v", outcome.Providers[0])
	}
	if outcome.Assistants[0].Model.ProviderID != outcome.Providers[0].ID ||
		len(outcome.Assistants[0].Tools) != 2 || outcome.Assistants[0].Tools[1] != "mcp-one" {
		t.Fatalf("imported assistant = %+v", outcome.Assistants[0])
	}
	if outcome.Projects[0].Memory != "Prefers tables" {
		t.Fatalf("imported project = %+v", outcome.Projects[0])
	}
	if outcome.Tools.Search != "searxng" || len(outcome.Tools.Servers) != 1 || outcome.Tools.Servers[0].ID != "mcp-one" {
		t.Fatalf("imported tools = %+v", outcome.Tools)
	}
	again, err := targetApp.importConfig(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Tools.Servers) != 1 || again.Providers[1].Name != "Local (imported)" {
		t.Fatalf("second import = %+v", again)
	}
}

func TestMergeLatestToolSettings(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := a.store.SetSetting(ctx, "tools", `{"Servers":[{"ID":"active","Name":"Current","Program":"fixture"}]}`); err != nil {
		t.Fatal(err)
	}
	raw, _, err := a.mergeTools(ctx, json.RawMessage(`{"Servers":[{"ID":"other","Name":"Second","Program":"new"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := tools.Decode(raw)
	if err != nil || len(got.Servers) != 2 || got.Servers[0].ID != "active" {
		t.Fatal("overwrote the existing server", err)
	}
}
