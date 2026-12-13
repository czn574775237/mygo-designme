package catalog

import (
	"github.com/czn574775237/mygo-designme/fileexplorer"
	"github.com/czn574775237/mygo-designme/recurringjobs"
	"github.com/czn574775237/mygo-designme/setlimit"
)

// The workspace jobs group: scheduled tasks, the project tree and the
// monthly agent budget.
func init() {
	Register(Entry{Name: "recurring-jobs", Title: "Recurring jobs", Category: Workspace, Demo: recurringjobs.Demo})
	Register(Entry{Name: "file-explorer", Title: "File explorer", Category: Workspace, Demo: fileexplorer.Demo})
	Register(Entry{Name: "set-limit", Title: "Set limit", Category: Product, Demo: setlimit.Demo})
}
