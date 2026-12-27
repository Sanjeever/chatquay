package desktop

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestSkillScope(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "skill.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	a.settings.Set(true)
	a.configPage.Set("skills")
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 980, 670)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("New skill")
	tt.Type("notes")
	click("When to use")
	tt.Type("Summarize meetings")
	click("Instructions (Markdown)")
	tt.Type("private body")
	click("Save")
	for len(a.work) > 0 {
		job := <-a.work
		job()
		tt.Frame()
	}
	c := a.active.Peek()
	chat := c.chat.Peek()
	if a.generationTools(c, chat, workspace.Provider{}) != nil {
		t.Fatal("enabled skill without permission")
	}
	list := a.skills.Peek()
	if len(list) != 1 {
		t.Fatal(list)
	}
	chat.Assistant.Skills = []string{list[0].ID}
	factory := a.generationTools(c, chat, workspace.Provider{})
	session, err := factory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	defs := session.Definitions()
	if len(defs) != 1 || strings.Contains(defs[0].Description, "private body") {
		t.Fatal("skill leaked into catalog")
	}
	call := workspace.ToolCall{Name: defs[0].Name, Arguments: "{}"}
	if text, err := session.Call(ctx, call); err != nil || text != "private body" {
		t.Fatal(text, err)
	}
	if err := store.DeleteSkill(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := session.Call(ctx, call); err == nil {
		t.Fatal("deleted skill accessible")
	}
}
