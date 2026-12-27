package storage

import (
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestImportConfiguration(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "workspace.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.SaveProvider(ctx, workspace.Provider{Name: "Local", Endpoint: "http://127.0.0.1", API: workspace.ChatCompletions, Models: []string{"m"}}); err != nil {
		t.Fatal(err)
	}
	vision := true
	result, err := s.Import(ctx, ImportBundle{
		Providers: []workspace.Provider{{
			ID: "old-provider", Name: "Local", Endpoint: "http://127.0.0.1", API: workspace.ChatCompletions, Models: []string{"other"},
			Capabilities: map[string]workspace.ModelCapability{"other": {Context: 64_000, Vision: &vision}},
		}},
		Assistants: []workspace.Assistant{{Name: "Helper", Instruction: "{{model}}",
			Model: workspace.Model{ProviderID: "old-provider", ID: "other"}}},
		Projects: []workspace.Project{{Name: "Work", Instruction: "Be brief", Memory: "Prefers tables"}},
		Tools:    `{"search":"brave"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result != (ImportResult{Providers: 1, Assistants: 1, Projects: 1}) {
		t.Fatalf("import result = %+v", result)
	}
	providers, err := s.Providers(ctx)
	if err != nil || len(providers) != 2 {
		t.Fatalf("providers = %+v, %v", providers, err)
	}
	var imported workspace.Provider
	for _, p := range providers {
		if p.Name == "Local (imported)" {
			imported = p
		}
	}
	if imported.ID == "" || imported.Capabilities["other"].Context != 64_000 || imported.Capabilities["other"].Vision == nil || !*imported.Capabilities["other"].Vision {
		t.Fatalf("imported provider = %+v", imported)
	}
	assistants, err := s.Assistants(ctx)
	if err != nil || len(assistants) != 1 || assistants[0].Model.ProviderID != imported.ID {
		t.Fatalf("assistants = %+v, %v", assistants, err)
	}
	projects, err := s.Projects(ctx)
	if err != nil || len(projects) != 1 || projects[0].Memory != "Prefers tables" {
		t.Fatalf("projects = %+v, %v", projects, err)
	}
	instruction, memory, _, err := s.ProjectContext(ctx, projects[0].ID, 1<<20)
	if err != nil || instruction != "Be brief" || memory != "Prefers tables" {
		t.Fatalf("project context = %q, %q, %v", instruction, memory, err)
	}
	if tools, err := s.Setting(ctx, "tools"); err != nil || tools != `{"search":"brave"}` {
		t.Fatalf("tools = %q, %v", tools, err)
	}
}

func TestProjectMemoryMigration(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "migration.sqlite")
	s, err := Open(ctx, path, true)
	if err != nil {
		t.Fatal(err)
	}
	project, err := s.SaveProject(ctx, workspace.Project{Name: "Existing", Instruction: "Keep", Memory: "Old"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := connect(path, "rw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DROP TABLE skills; DROP TABLE knowledge_search; DROP TABLE knowledge_chunks; DROP TABLE libraries; DROP TABLE generated_images; DROP TABLE queue_files; DROP TABLE pending_messages; ALTER TABLE projects DROP COLUMN memory"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("PRAGMA user_version=1"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Validate(ctx, path); err != nil {
		t.Fatalf("version 1 workspace was rejected: %v", err)
	}
	migrated, err := Open(ctx, path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer migrated.Close()
	var version int
	if err := migrated.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != schemaVersion {
		t.Fatalf("version = %d, %v", version, err)
	}
	projects, err := migrated.Projects(ctx)
	if err != nil || len(projects) != 1 || projects[0].ID != project.ID || projects[0].Memory != "" {
		t.Fatalf("projects = %+v, %v", projects, err)
	}
}
