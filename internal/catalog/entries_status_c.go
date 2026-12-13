package catalog

import (
	"github.com/czn574775237/mygo-designme/steploader"
	"github.com/czn574775237/mygo-designme/thinkingstates"
)

func init() {
	Register(Entry{
		Name:     "step-loader",
		Title:    "Step loader",
		Category: AgentStatus,
		Demo:     steploader.Demo,
	})
	Register(Entry{
		Name:     "thinking-states",
		Title:    "Thinking states",
		Category: AgentStatus,
		Demo:     thinkingstates.Demo,
	})
}
