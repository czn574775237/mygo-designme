package motion

import (
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Reveal is the shared appear/dismiss motion for popovers, menus and
// tooltips: a short rise and fade, never applied to text that is already on
// screen (Static shots and first frames stay settled).
func Reveal(t tokens.Theme) s.Attr {
	return s.Of(
		ui.Animate(Transition(t, "out", ui.Transition{Opacity: true, Pose: true, ScaleContent: true})),
		s.Enter(s.Opacity(0), s.Y(4), s.Scale(0.985)),
		s.Exit(s.Opacity(0), s.Y(2), s.Scale(0.99)),
	)
}
