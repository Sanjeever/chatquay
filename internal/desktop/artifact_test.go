package desktop

import (
	"slices"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestArtifactHTML(t *testing.T) {
	a, err := loadNativeTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	source := "<main><h1>Test preview</h1><img src='https://example.invalid/a'><script>hidden</script></main>"
	a.active.Peek().rows.Set([]*messageRow{newRow(workspace.Message{ID: 1, Position: 1, Role: workspace.AssistantRole, Status: workspace.Complete, Text: "```html\n" + source + "\n```"})})
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 950, 680)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Collapse code")
	if _, ok := tt.Find("Expand code"); !ok {
		t.Fatal("code not collapsed")
	}
	click("Expand code")
	click("Open artifact")
	if strings.TrimSpace(a.artifact.Peek().Source) != source {
		t.Fatal("source lost")
	}
	click("Text preview")
	for len(a.work) > 0 {
		job := <-a.work
		job()
		tt.Frame()
	}
	labels := tt.Texts()
	start := slices.Index(labels, "Close artifact")
	if start < 0 || !slices.Contains(labels[start:], "Test preview") || strings.Contains(strings.Join(labels[start:], " "), "hidden") {
		t.Fatal("unsafe or empty preview", labels)
	}
	click("Source")
	click("Close artifact")
	if a.artifact.Peek() != nil {
		t.Fatal("preview not closed")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
