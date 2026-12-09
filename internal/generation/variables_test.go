package generation

import (
	"testing"
	"time"
)

func TestExpandVariables(t *testing.T) {
	now := time.Date(2026, 12, 9, 14, 5, 0, 0, time.FixedZone("CST", 8*60*60))
	got := ExpandVariables("{{model}} via {{provider}} on {{date}} at {{time}} {{timezone}} {{unknown}}",
		Variables{Provider: "Local", Model: "model-one", Now: now})
	want := "model-one via Local on 2026-12-09 at 14:05 CST {{unknown}}"
	if got != want {
		t.Fatalf("expanded = %q, want %q", got, want)
	}
	if unchanged := ExpandVariables("no variables", Variables{}); unchanged != "no variables" {
		t.Fatalf("plain text changed to %q", unchanged)
	}
}
