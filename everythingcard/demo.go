package everythingcard

import "github.com/czn574775237/mygo-designme/tokens"

// Demo is the settled example the gallery and shots show: a run in review,
// with the active step's fill at 0, as Solid's Demo passes.
func Demo(t tokens.Theme) {
	New(t, Props{Step: 2})
}
