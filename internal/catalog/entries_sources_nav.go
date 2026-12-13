package catalog

import (
	citationhovercard "github.com/czn574775237/mygo-designme/citationhovercard"
	"github.com/czn574775237/mygo-designme/sourcestack"
	"github.com/czn574775237/mygo-designme/toolrail"
	"github.com/czn574775237/mygo-designme/zoombar"
)

// Sources and output, and the workspace's canvas tools.
func init() {
	Register(Entry{Name: "citation-hover-card", Title: "Citation hover card", Category: SourcesOutput, Demo: citationhovercard.Demo})
	Register(Entry{Name: "source-stack", Title: "Source stack", Category: SourcesOutput, Demo: sourcestack.Demo})
	Register(Entry{Name: "tool-rail", Title: "Tool rail", Category: Workspace, Demo: toolrail.Demo})
	Register(Entry{Name: "zoom-bar", Title: "Zoom bar", Category: Workspace, Demo: zoombar.Demo})
}
