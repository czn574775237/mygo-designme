// Package catalog is the single registry of ported DesignMe components.
// Component packages register themselves from entries_<group>.go, so adding a
// component touches its package, its docs and one registration file; the
// gallery and screenshot exporters never need a second list.
package catalog

import (
	"sort"

	"github.com/czn574775237/mygo-designme/tokens"
)

// Category is one upstream library section.
type Category uint8

const (
	Conversation Category = iota
	AgentStatus
	ReviewApprove
	SourcesOutput
	Workspace
	ChartsTables
	Dates
	FormsInputs
	Collaboration
	Product
	Showcase
	categoryCount
)

var categories = [categoryCount]struct {
	slug, label string
}{
	{"conversation", "Conversation"},
	{"agent-status", "Agent status"},
	{"review", "Review and approve"},
	{"sources", "Sources and output"},
	{"workspace", "Workspace"},
	{"charts", "Charts and tables"},
	{"dates", "Dates"},
	{"forms", "Forms and inputs"},
	{"collaboration", "Collaboration"},
	{"product", "Product"},
	{"showcase", "Showcase"},
}

// String returns the URL-friendly category slug.
func (c Category) String() string {
	if c >= categoryCount {
		return "unknown"
	}
	return categories[c].slug
}

// Label is the category's display name.
func (c Category) Label() string {
	if c >= categoryCount {
		return "Unknown"
	}
	return categories[c].label
}

// ParseCategory accepts a slug produced by String.
func ParseCategory(slug string) (Category, bool) {
	for i, c := range categories {
		if c.slug == slug {
			return Category(i), true
		}
	}
	return Conversation, false
}

// AllCategories returns the sections in upstream order.
func AllCategories() []Category {
	out := make([]Category, categoryCount)
	for i := range out {
		out[i] = Category(i)
	}
	return out
}

// Entry is one component in the gallery.
type Entry struct {
	Name     string // upstream slug, e.g. "model-picker"
	Title    string // upstream display title, e.g. "Model picker"
	Category Category
	Demo     func(tokens.Theme)
}

var (
	entries []Entry
	byName  = map[string]Entry{}
)

// Register adds one component. Component packages call it from init; a
// duplicate name is a wiring bug and panics at startup.
func Register(e Entry) {
	if e.Name == "" || e.Title == "" || e.Demo == nil {
		panic("catalog: incomplete entry " + e.Name)
	}
	if e.Category >= categoryCount {
		panic("catalog: invalid category for " + e.Name)
	}
	if _, ok := byName[e.Name]; ok {
		panic("catalog: duplicate component " + e.Name)
	}
	entries = append(entries, e)
	byName[e.Name] = e
}

// Entries returns every registered component in category order, then by
// name. The copy belongs to the caller.
func Entries() []Entry {
	out := append([]Entry(nil), entries...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Find returns the component with the given upstream slug.
func Find(name string) (Entry, bool) {
	e, ok := byName[name]
	return e, ok
}

// Group is one category with its components.
type Group struct {
	Category Category
	Label    string
	Entries  []Entry
}

// Groups returns the populated categories in upstream order. Empty
// categories are left out, so the gallery never shows a dead section.
func Groups() []Group {
	out := make([]Group, 0, categoryCount)
	for _, c := range AllCategories() {
		var list []Entry
		for _, e := range Entries() {
			if e.Category == c {
				list = append(list, e)
			}
		}
		if len(list) > 0 {
			out = append(out, Group{Category: c, Label: c.Label(), Entries: list})
		}
	}
	return out
}

// BatchSize is the number of components shown together in the gallery.
const BatchSize = 6

// Batches splits entries into pages of at most BatchSize.
func Batches(list []Entry) [][]Entry {
	if len(list) == 0 {
		return nil
	}
	out := make([][]Entry, 0, (len(list)+BatchSize-1)/BatchSize)
	for len(list) > 0 {
		n := BatchSize
		if len(list) < n {
			n = len(list)
		}
		out = append(out, list[:n])
		list = list[n:]
	}
	return out
}
