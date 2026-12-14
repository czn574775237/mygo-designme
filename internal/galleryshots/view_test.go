package galleryshots

import (
	"testing"

	"github.com/czn574775237/mygo-designme/internal/catalog"
	"github.com/czn574775237/mygo-designme/tokens"
	"github.com/egoist/mygo/ui"
)

func TestGalleryCategoryAndBatchNavigation(t *testing.T) {
	st := NewGalleryState("")
	tt := ui.NewTester(ViewState(st), 1440, 900)
	if !tt.HasText("mygo-designme") {
		t.Fatalf("header missing: %q", tt.Texts())
	}
	groups := catalog.Groups()
	if len(groups) < 2 {
		t.Skip("not enough categories registered yet")
	}
	target := groups[1]
	if err := tt.Click(target.Label); err != nil {
		t.Fatal(err)
	}
	if st.Category.Peek() != target.Category {
		t.Fatalf("category = %v, want %v", st.Category.Peek(), target.Category)
	}
	batches := catalog.Batches(target.Entries)
	first := target.Entries[0]
	if len(batches) > 1 {
		if err := tt.Click("Batch 2"); err != nil {
			t.Fatal(err)
		}
		if st.Batch.Peek() != 1 || st.Selected.Peek() != "" {
			t.Fatalf("batch=%d selected=%q", st.Batch.Peek(), st.Selected.Peek())
		}
		if !tt.HasText(batches[1][0].Title) {
			t.Errorf("batch 2 card %q missing", batches[1][0].Title)
		}
		first = batches[1][0]
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if st.Selected.Peek() != first.Name {
		t.Fatalf("selected = %q, want %q", st.Selected.Peek(), first.Name)
	}
	if !tt.HasText("Copy slug") {
		t.Errorf("single view missing: %q", tt.Texts())
	}
	if err := tt.Click("← " + target.Label); err != nil {
		t.Fatal(err)
	}
	if st.Selected.Peek() != "" {
		t.Errorf("back did not clear selection")
	}

	if err := tt.Click(tokens.Studio.String()); err != nil {
		t.Fatal(err)
	}
	if st.Style.Peek() != tokens.Studio {
		t.Errorf("style = %v", st.Style.Peek())
	}
}

func TestGalleryDeepLink(t *testing.T) {
	entries := catalog.Entries()
	if len(entries) == 0 {
		t.Fatal("catalog is empty")
	}
	e := entries[len(entries)-1]
	st := NewGalleryState(e.Name)
	if st.Selected.Peek() != e.Name || st.Category.Peek() != e.Category {
		t.Fatalf("deep link = %q/%v", st.Selected.Peek(), st.Category.Peek())
	}
	tt := ui.NewTester(ViewState(st), 1440, 900)
	if !tt.HasText(e.Title) {
		t.Errorf("deep-linked title %q missing", e.Title)
	}
}

// The single-component stage renders the demo at 1:1: its pixels are the
// port's own layout, not an enlarged copy of it.
func TestSinglePreviewRendersAtNaturalSize(t *testing.T) {
	const text = "Tighten the spacing on the plan cards"
	for _, size := range [][2]float32{{1440, 900}, {1600, 1000}} {
		st := NewGalleryState("composer")
		tt := ui.NewTester(ViewState(st), size[0], size[1])
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("%0.fx%0.f: demo text missing: %q", size[0], size[1], tt.Texts())
		}
		if r.H < 14 || r.H > 26 {
			t.Fatalf("%0.fx%0.f: demo text height = %.1f, want its natural size", size[0], size[1], r.H)
		}
		if r.W > stageWidth {
			t.Fatalf("%0.fx%0.f: demo text width = %.1f, wider than the stage %d", size[0], size[1], r.W, stageWidth)
		}
	}
}

// A 1:1 stage grows with its demo, so the last line of a tall component stays
// visible instead of being clipped by a fixed footprint.
func TestSinglePreviewShowsWholeDemo(t *testing.T) {
	st := NewGalleryState("attachment-tray")
	tt := ui.NewTester(ViewState(st), 1440, 900)
	if !tt.HasText("The agent can read 3 files now") {
		t.Fatalf("demo footer clipped: %q", tt.Texts())
	}
}
