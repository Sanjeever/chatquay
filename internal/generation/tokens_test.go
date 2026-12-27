package generation

import (
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestEstimateTokens(t *testing.T) {
	for text, want := range map[string]int{
		"":             0,
		"hello world!": 3,
		"灯塔":           2,
		"a灯塔bc":        3,
		"12345678":     2,
	} {
		if got := EstimateTokens(text); got != want {
			t.Errorf("EstimateTokens(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestContextWindow(t *testing.T) {
	if got := ContextBudget(workspace.Provider{}, "small", workspace.Assistant{Context: 512}); got != 256 {
		t.Fatalf("small window budget = %d", got)
	}
	if got := EstimateMessage("灯塔", []workspace.Attachment{{MIME: "image/png"}, {MIME: "text/plain", Data: []byte("abcd")}}); got != 1043 {
		t.Fatalf("draft estimate = %d", got)
	}
	p := workspace.Provider{Capabilities: map[string]workspace.ModelCapability{"model": {Context: 128_000}}}
	if got := ContextWindow(p, "model", workspace.Assistant{}); got != 128_000 {
		t.Fatalf("capability window = %d", got)
	}
	if got := ContextWindow(p, "model", workspace.Assistant{Context: 32_000}); got != 32_000 {
		t.Fatalf("assistant override = %d", got)
	}
	if got := ContextWindow(workspace.Provider{}, "model", workspace.Assistant{Context: 64_000}); got != 64_000 {
		t.Fatalf("assistant window = %d", got)
	}
	if got := ContextWindow(workspace.Provider{}, "model", workspace.Assistant{}); got != defaultContextWindow {
		t.Fatalf("default window = %d", got)
	}
	if got := ContextBudget(p, "model", workspace.Assistant{MaxOutput: 8_000}); got != 120_000 {
		t.Fatalf("budget = %d", got)
	}
}
