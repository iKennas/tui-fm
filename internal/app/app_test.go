package app

import (
	"testing"

	"github.com/iKennas/tui-fm/internal/fm"
)

func TestBulkRenameInModel(t *testing.T) {
	plan := fm.BulkRenamePlan{Find: "old", Replace: "new"}
	if plan.Apply("fold.txt") != "fnew.txt" {
		t.Fatal("rename plan")
	}
}

func TestNewModelDefaults(t *testing.T) {
	m := NewModel("")
	if m.cwd == "" {
		t.Fatal("expected cwd")
	}
	if m.selected == nil {
		t.Fatal("selected map")
	}
}

func TestFilterIntegration(t *testing.T) {
	entries := []fm.Entry{{Name: "alpha"}, {Name: "beta"}}
	out := fm.FilterEntries(entries, "alp")
	if len(out) != 1 || out[0].Name != "alpha" {
		t.Fatalf("filter: %+v", out)
	}
}
