package delegationtree

import "github.com/czn574775237/mygo-designme/tokens"

// StageProps is the settled mid-run state from Solid 2's Demo.tsx: three
// agents at work, research done, design running, copy queued.
func StageProps(t tokens.Theme) Props {
	return Props{
		Title:   "Redesign the pricing page",
		Seconds: 5,
		Settled: true,
		Root: Node{
			ID: "root", Name: "Orchestrator", Task: "3 agents at work", Status: Running,
			Icon: "spark", Cost: .02, Tokens: 1000,
			Children: []Node{
				{
					ID: "res", Name: "Research", Task: "Notes in Pricing v4", Status: Done,
					Color: "l", Icon: "globe", Cost: .07, Tokens: 700, Seconds: 4,
					Children: []Node{{
						ID: "res1", Name: "Read the pages", Task: "5 pages, 12k words", Status: Done,
						Icon: "file-text", Cost: .04, Tokens: 500, Seconds: 2,
					}},
				},
				{
					ID: "des", Name: "Design", Task: "Plan cards in Figma", Status: Running,
					Color: "p", Icon: "palette", Cost: .06, Tokens: 600, Seconds: 4,
					Children: []Node{
						{ID: "des1", Name: "Update cards", Task: "Pricing v4", Status: Running, App: "figma", Cost: .04, Tokens: 400, Seconds: 2},
						{ID: "des2", Name: "Brand tokens", Task: "Colours and spacing", Status: Queued, App: "figma"},
					},
				},
				{ID: "cop", Name: "Copy", Task: "Rewrite the plan blurbs", Status: Queued, Icon: "edit", Color: "m", Tokens: 200},
			},
		},
	}
}

// Demo draws the settled upstream demo state.
func Demo(t tokens.Theme) {
	New(t, StageProps(t))
}
