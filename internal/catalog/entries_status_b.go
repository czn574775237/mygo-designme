package catalog

import (
	"github.com/czn574775237/mygo-designme/agentruntimeline"
	"github.com/czn574775237/mygo-designme/contextmeter"
	"github.com/czn574775237/mygo-designme/runcost"
)

// Agent-run status components: the timeline, the context meter and run cost.
func init() {
	Register(Entry{
		Name:     "agent-run-timeline",
		Title:    "Agent run timeline",
		Category: AgentStatus,
		Demo:     agentruntimeline.Demo,
	})
	Register(Entry{
		Name:     "context-meter",
		Title:    "Context meter",
		Category: AgentStatus,
		Demo:     contextmeter.Demo,
	})
	Register(Entry{
		Name:     "run-cost",
		Title:    "Run cost",
		Category: AgentStatus,
		Demo:     runcost.Demo,
	})
}
