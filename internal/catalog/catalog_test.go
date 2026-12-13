package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/czn574775237/mygo-designme/tokens"
	"github.com/egoist/mygo/ui"
)

// upstream is the full DesignMe library at the pinned upstream commit, in
// llms.txt order. A missing name means a component was never registered.
var upstream = []string{
	"live-answer", "composer", "answer-action-bar", "response-versions",
	"model-picker", "attachment-tray", "feedback-sheet",

	"thinking", "reasoning-trail", "parallel-agents", "delegation-tree",
	"approval-queue", "trace-view", "web-search", "agent-run-timeline",
	"context-meter", "run-cost", "toast-stack", "toast", "status-pill",
	"step-loader", "thinking-states",

	"plan-review", "permission-gate", "decision-prompt", "action-cards",
	"inline-text-diff",

	"terminal-stream", "citation-hover-card", "source-stack",

	"tool-rail", "zoom-bar", "run-drawer", "command-palette", "team-memory",
	"tool-connections", "knowledge-sources", "recurring-jobs", "file-explorer",

	"line-chart", "health-score", "stat-cards",

	"date-picker", "segmented-control", "event-calendar", "meeting-card",

	"tooltip", "search-input", "form",

	"banner", "comments", "notifications", "profile-menu", "context-menu",

	"set-limit",
}

// galleryOnly are compositions with no upstream original: the complete turn,
// and the card that gathers every kind of content. They must still ship docs,
// and nothing else may appear that upstream does not have.
var galleryOnly = []string{"answer-thread", "everything-card"}

func TestCatalogComplete(t *testing.T) {
	if len(upstream) != 55 {
		t.Fatalf("upstream list has %d names, want 55", len(upstream))
	}
	extra := make(map[string]bool, len(galleryOnly))
	for _, name := range galleryOnly {
		extra[name] = true
	}
	have := make(map[string]Entry, len(entries))
	for _, e := range Entries() {
		if _, dup := have[e.Name]; dup {
			t.Errorf("duplicate %q", e.Name)
		}
		have[e.Name] = e
	}
	for _, name := range upstream {
		e, ok := have[name]
		if !ok {
			t.Errorf("missing component %q", name)
			continue
		}
		if e.Title == "" || e.Demo == nil {
			t.Errorf("%q has an incomplete entry", name)
		}
		if _, ok := ParseCategory(e.Category.String()); !ok {
			t.Errorf("%q has unknown category %v", name, e.Category)
		}
		delete(have, name)
	}
	for name := range have {
		if extra[name] {
			continue
		}
		t.Errorf("unregistered upstream component %q", name)
	}
	for _, name := range galleryOnly {
		if _, ok := ParseCategory("showcase"); !ok {
			t.Fatal("showcase category missing")
		}
		if _, ok := Find(name); !ok {
			t.Errorf("gallery-only component %q not registered", name)
			continue
		}
		if _, err := os.Stat(filepath.Join("..", "..", "docs", "components", name, "parity.md")); err != nil {
			t.Errorf("gallery-only component %q has no parity.md", name)
		}
	}
}

func TestCatalogUniqueAndOrdered(t *testing.T) {
	seen := map[string]bool{}
	last := Category(0)
	for i, e := range Entries() {
		if seen[e.Name] {
			t.Errorf("%q appears twice", e.Name)
		}
		seen[e.Name] = true
		if i > 0 && e.Category < last {
			t.Errorf("entries are not in category order at %q", e.Name)
		}
		last = e.Category
	}
	if got := len(Groups()); got == 0 || got > int(categoryCount) {
		t.Errorf("Groups() = %d", got)
	}
}

func TestEveryDemoRenders(t *testing.T) {
	themes := []tokens.Theme{
		tokens.Resolve(tokens.Blueprint, tokens.Light),
		tokens.Resolve(tokens.Soft, tokens.Dark),
		tokens.Resolve(tokens.Studio, tokens.Light),
	}
	for _, e := range Entries() {
		entry := e
		for _, th := range themes {
			theme := th
			tt := ui.NewTester(func() { entry.Demo(theme) }, 600, 520)
			if texts := tt.Texts(); len(texts) == 0 {
				t.Errorf("%s (%v/%v) painted no text", entry.Name, theme.Style, theme.Mode)
			}
			if u := tt.Untracked(); len(u) > 0 {
				t.Errorf("%s (%v/%v) untracked reads: %v", entry.Name, theme.Style, theme.Mode, u)
			}
			tt.Close()
		}
	}
}

func TestBatches(t *testing.T) {
	list := make([]Entry, 13)
	for i := range list {
		list[i].Name = string(rune('a' + i))
	}
	batches := Batches(list)
	if len(batches) != 3 || len(batches[0]) != BatchSize || len(batches[2]) != 1 {
		t.Fatalf("Batches(13) = %d pages", len(batches))
	}
	if got := Batches(nil); got != nil {
		t.Errorf("Batches(nil) = %v", got)
	}
}

func TestDocsForEveryComponent(t *testing.T) {
	for _, e := range Entries() {
		for _, file := range []string{"README.md", "parity.md"} {
			path := filepath.Join("..", "..", "docs", "components", e.Name, file)
			b, err := os.ReadFile(path)
			if err != nil {
				t.Errorf("%s: %v", e.Name, err)
				continue
			}
			if len(strings.TrimSpace(string(b))) < 80 {
				t.Errorf("%s: %s is too short", e.Name, path)
			}
		}
	}
}
