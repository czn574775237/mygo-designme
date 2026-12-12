package tokens

import "github.com/egoist/mygo/ui"

// State holds a gallery's style and mode as signals. Its Theme memo follows
// both, so a view can rebuild the component it shows with ui.Dynamic without
// ever reading a signal untracked.
type State struct {
	Style *ui.Signal[Style]
	Mode  *ui.Signal[Mode]
	theme *ui.Memo[Theme]
}

// NewState creates signal-backed theme state. Call it inside a view, so the
// memo is disposed with the view that owns it.
func NewState(style Style, mode Mode) *State {
	st := &State{
		Style: ui.NewSignal(style),
		Mode:  ui.NewSignal(mode),
	}
	st.theme = ui.NewMemoFunc(
		func() Theme { return Resolve(st.Style.Get(), st.Mode.Get()) },
		func(a, b Theme) bool { return a.Style == b.Style && a.Mode == b.Mode },
	)
	return st
}

// Theme is the memo that follows the style and mode signals.
func (st *State) Theme() *ui.Memo[Theme] { return st.theme }

// Current returns the resolved theme without subscribing the caller. Use it
// in handlers and screenshots, not in a view body.
func (st *State) Current() Theme { return st.theme.Peek() }
