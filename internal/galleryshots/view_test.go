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

func TestSinglePreviewScalesToWindow(t *testing.T) {
	if got := fitScale("attachment-tray", 1440, 900); got < 1.5 || got > 2.5 {
		t.Fatalf("1440x900 scale = %v, want a full-size preview", got)
	}
	if got := fitScale("attachment-tray", 1568, 900); got < 1.5 {
		t.Fatalf("wider window scale = %v, want >= 1.5", got)
	}
	if got := fitScale("attachment-tray", 640, 400); got != 0.6 {
		t.Fatalf("tiny window scale = %v, want floor 0.6", got)
	}
	if got := fitScale("unknown", 1440, 900); got <= 0 {
		t.Fatalf("unknown component scale = %v", got)
	}
}
