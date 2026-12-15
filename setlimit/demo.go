package setlimit

import (
	"github.com/czn574775237/mygo-designme/tokens"
	"github.com/egoist/mygo/ui"
)

// StageProps is the settled state shared by the gallery and the shot
// exporters: the cap at 170, below the $184 forecast, as Solid's Demo.
func StageProps(t tokens.Theme) Props {
	pause := true
	editable := true
	return Props{
		Value:              170,
		PauseAtCap:         &pause,
		Editable:           &editable,
		OnValueChange:      func(float64) {},
		OnPauseAtCapChange: func(bool) {},
	}
}

// Demo is the settled upstream demo state used by the gallery and shots. The
// bar, the typed cap and the switch work at once; nothing is left animating.
func Demo(t tokens.Theme) {
	cap := ui.NewSignal(float64(170))
	pause := ui.NewSignal(true)
	New(t, Props{
		Value:              170,
		Live:               &Live{Value: cap, PauseAtCap: pause},
		OnValueChange:      func(v float64) { cap.Set(v) },
		OnPauseAtCapChange: func(v bool) { pause.Set(v) },
	})
}
