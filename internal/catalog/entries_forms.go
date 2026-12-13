package catalog

import (
	"github.com/czn574775237/mygo-designme/form"
	"github.com/czn574775237/mygo-designme/searchinput"
	"github.com/czn574775237/mygo-designme/tooltip"
)

// Forms and inputs: the toolbar with hover labels, the scoped search field and
// the agent-drafted brief.
func init() {
	Register(Entry{Name: "tooltip", Title: "Tooltip", Category: FormsInputs, Demo: tooltip.Demo})
	Register(Entry{Name: "search-input", Title: "Search input", Category: FormsInputs, Demo: searchinput.Demo})
	Register(Entry{Name: "form", Title: "Form", Category: FormsInputs, Demo: form.Demo})
}
