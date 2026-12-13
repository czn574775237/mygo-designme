package catalog

import (
	"github.com/czn574775237/mygo-designme/commandpalette"
	"github.com/czn574775237/mygo-designme/rundrawer"
	"github.com/czn574775237/mygo-designme/tokens"
)

// The run drawer and command palette of the workspace group.
func init() {
	add := func(name, title string, demo func(tokens.Theme)) {
		Register(Entry{Name: name, Title: title, Category: Workspace, Demo: demo})
	}
	add("run-drawer", "Run drawer", rundrawer.Demo)
	add("command-palette", "Command palette", commandpalette.Demo)
}
