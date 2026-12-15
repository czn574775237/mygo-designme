package runcost

import "github.com/czn574775237/mygo-designme/tokens"

// StageProps is the settled upstream demo state: a run in progress at 107 of
// 2,000 credits, with the pause cap on at 90%.
func StageProps(t tokens.Theme) Props {
	return Props{
		Used:     107,
		Budget:   2000,
		CapAt:    90,
		Status:   Running,
		OnAction: func() {},
		Rows: []Row{
			{Label: "Input tokens", Value: 1213},
			{Label: "Output tokens", Value: 316},
			{Label: "Tool calls", Value: 0},
		},
	}
}

// Demo is the settled upstream demo state used by the gallery and shots.
func Demo(t tokens.Theme) {
	New(t, StageProps(t))
}
