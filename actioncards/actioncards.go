// Package actioncards is the native port of DesignMe's ActionCards: what is
// waiting on a person, each card with a button and a small picture of what
// that button opens.
package actioncards

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/czn574775237/mygo-designme/internal/glyphs"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PictureKind picks what a card's preview lists.
type PictureKind string

const (
	Commit PictureKind = "commit"
	Dates  PictureKind = "dates"
	Follow PictureKind = "follow"
)

// Move is one close-date change in a dates picture.
type Move struct {
	Name, Was, To string
}

// Picture is the small list drawn beside the words. Only the fields its Kind
// uses are read.
type Picture struct {
	Kind     PictureKind
	Teams    []string
	Moves    []Move
	Accounts []string
}

// Card is one next step.
type Card struct {
	ID      string
	Title   string
	Detail  string
	Action  string
	Picture Picture
	Handled bool
}

// Live holds the values that may change after the view is made.
type Live struct {
	Cards *ui.Signal[[]Card]
}

// Props is the static configuration. Handled cards show Undo instead of the
// action; clicking writes the change through Live.Cards when one is given.
type Props struct {
	Cards    []Card
	OnAction func(string)
	OnUndo   func(string)
	Live     *Live
}

// SameCards is a ui.Signal equality function for []Card.
func SameCards(a, b []Card) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := a[i], b[i]
		if x.ID != y.ID || x.Title != y.Title || x.Detail != y.Detail || x.Action != y.Action || x.Handled != y.Handled {
			return false
		}
		if x.Picture.Kind != y.Picture.Kind || len(x.Picture.Teams) != len(y.Picture.Teams) || len(x.Picture.Moves) != len(y.Picture.Moves) || len(x.Picture.Accounts) != len(y.Picture.Accounts) {
			return false
		}
		for j := range x.Picture.Teams {
			if x.Picture.Teams[j] != y.Picture.Teams[j] {
				return false
			}
		}
		for j := range x.Picture.Moves {
			if x.Picture.Moves[j] != y.Picture.Moves[j] {
				return false
			}
		}
		for j := range x.Picture.Accounts {
			if x.Picture.Accounts[j] != y.Picture.Accounts[j] {
				return false
			}
		}
	}
	return true
}

func alpha(c s.Color, a float32) s.Color { return s.RGBA(c.R, c.G, c.B, a) }

func hair(t tokens.Theme) s.Color {
	return alpha(tokens.Mix(t.Line, t.FG, 0.91), 0.5)
}

func radius(t tokens.Theme, base float32) float32 {
	if t.Style == tokens.Blueprint {
		return 0
	}
	return base
}

func count(p Picture) int {
	switch p.Kind {
	case Dates:
		return len(p.Moves)
	case Follow:
		return len(p.Accounts)
	}
	return len(p.Teams)
}

// New builds the cards. State changes through Props.Live or the callbacks.
func New(t tokens.Theme, p Props) ui.Element {
	cardsSig := ui.NewSignalFunc(p.Cards, SameCards)
	if p.Live != nil && p.Live.Cards != nil {
		cardsSig = p.Live.Cards
	}
	write := func(id string, handled bool) {
		list := append([]Card{}, cardsSig.Peek()...)
		for i := range list {
			if list[i].ID == id {
				list[i].Handled = handled
			}
		}
		cardsSig.Set(list)
	}
	act := func(id string) {
		write(id, true)
		if p.OnAction != nil {
			p.OnAction(id)
		}
	}
	undo := func(id string) {
		write(id, false)
		if p.OnUndo != nil {
			p.OnUndo(id)
		}
	}

	held := ui.NewSignal(false)
	root := ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(t.Space3), s.Align(s.Center), s.Font(t.Sans), s.TextColor(t.FG)))
	root.OnHover(func(in bool) { held.Set(in) })
	root.Children(func() {
		ui.Dynamic(func() {
			for i, c := range cardsSig.Get() {
				card(t, c, i, act, undo, held)
			}
		})
	})
	return root
}

// The three pictures keep different paces, as upstream's PACE table.
var paces = []struct {
	step, mv, at int
}{{3600, 700, 0}, {3000, 600, 700}, {4200, 800, 1400}}

func card(t tokens.Theme, c Card, cardIdx int, act, undo func(string), held *ui.Signal[bool]) {
	cardRadius := radius(t, t.RadiusCard)
	itemRadius := radius(t, t.RadiusCard-10)
	// At the 440px stage width the container query is below 480px: the row
	// stacks, the picture takes 46% and the card is 168px tall.
	const cardH = 168
	ui.Row().Style(s.Of(
		s.Width(440), s.Height(cardH), s.Radius(cardRadius),
		s.Background(t.Surface), s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: hair(t)}),
		s.Overflow(s.Clip),
		ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true})),
	)).Role(ui.RoleGroup).Label(c.Title).Children(func() {
		ui.Column().Style(s.Of(
			s.Grow(1), s.Height(s.Fill), s.Align(s.Start), s.Justify(s.Start),
			s.Gap(6), s.Padding(t.Space4),
		)).Children(func() {
			ui.Text(c.Title).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(14), s.FixedLineHeight(19), s.TextColor(t.FG))
			ui.Text(c.Detail).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(13), s.FixedLineHeight(19), s.TextColor(t.Muted), s.MarginBottom(t.Space4)))
			if c.Handled {
				ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(5))).Children(func() {
					ui.Icon(glyphs.Get("check", t.Style == tokens.Studio)).Style(s.Width(12), s.Height(12), s.TextColor(t.OKMark))
					ui.Text("Handled").Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.Muted))
				})
			}
			if c.Handled {
				secondary(t, "Undo "+c.Title, "Undo", func() { undo(c.ID) })
			} else {
				secondary(t, c.Action, c.Action, func() { act(c.ID) })
			}
		})
		ui.Box().Style(s.Of(
			s.Width(s.Percent(46)), s.Height(s.Fill), s.Overflow(s.Clip), s.Position(s.Relative),
		)).AccessHidden(true).Children(func() {
			n := count(c.Picture)
			if n == 0 {
				return
			}
			// Sequence: last item (slip above), all items, then the first two
			// again so the loop can wrap unseen.
			seq := make([]int, 0, n+3)
			seq = append(seq, n-1)
			for i := range n {
				seq = append(seq, i)
			}
			seq = append(seq, 0, 1%n)
			pos := ui.NewSignal(1) // index into seq
			doneSeq := ui.NewSignal(-1)
			snap := ui.NewSignal(false)
			h := itemHeight(c.Picture)
			step := paces[cardIdx%len(paces)]
			// The loop marks the item's control, dwells, scrolls up to the
			// next item, then wraps unseen with all marks cleared.
			var start, move, settled func()
			at := func(ms int, fn func()) {
				if cc := ui.Current(); cc != nil {
					cc.After(time.Duration(ms)*time.Millisecond, fn)
				}
			}
			start = func() {
				if cc := ui.Current(); cc == nil || cc.Preferences().ReduceMotion {
					return
				}
				if held.Peek() {
					at(150, start)
					return
				}
				doneSeq.Set(pos.Peek())
				dwell := step.step - step.mv - 500
				if dwell < 300 {
					dwell = 300
				}
				at(dwell, move)
			}
			move = func() {
				if cc := ui.Current(); cc == nil || cc.Preferences().ReduceMotion {
					return
				}
				if held.Peek() {
					at(150, move)
					return
				}
				doneSeq.Set(-1)
				snap.Set(false)
				pos.Set(pos.Peek() + 1)
				at(step.mv+60, settled)
			}
			settled = func() {
				if pos.Peek() == n+1 {
					snap.Set(true)
					pos.Set(1)
					doneSeq.Set(-1)
					at(16, start)
					return
				}
				start()
			}
			at(step.at+900, start)

			track := ui.Column().Style(s.Of(
				s.Position(s.Absolute), s.Left(8), s.Right(t.Space4), s.Top(0), s.Gap(15),
				s.Dynamic(func() s.Attr {
					p := pos.Get()
					y := (float32(cardH)-h)/2 - float32(p)*(h+15)
					tr := motion.Transition(t, "base", ui.Transition{Pose: true})
					if snap.Get() {
						tr.Animation.Duration = 0
					}
					return s.Of(ui.Animate(tr), s.Y(float32(math.Round(float64(y)))))
				}),
			))
			track.Children(func() {
				for seqPos, itemIdx := range seq {
					seqPos, itemIdx := seqPos, itemIdx
					item(t, c.Picture, itemIdx, itemRadius,
						func() bool { return pos.Get() == seqPos },
						func() bool { return c.Handled || doneSeq.Get() == seqPos })
				}
			})
		})
	})
}

func itemHeight(p Picture) float32 {
	switch p.Kind {
	case Dates, Follow:
		return 84
	}
	return 87
}

func secondary(t tokens.Theme, label, text string, fn func()) {
	st := s.Of(
		s.Height(28), s.Padding(0, 11), s.Radius(radius(t, t.RadiusPill)), s.FontSize(12.5),
		s.Background(t.Surface), s.TextColor(t.FG),
		s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: hair(t)}),
		s.Hover(s.Background(t.Row)),
		ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true})),
	)
	if t.Style == tokens.Blueprint {
		st = s.Of(
			s.Height(28), s.Padding(0, 11), s.Radius(0), s.FontSize(12.5),
			s.Background(t.Surface), s.TextColor(t.FG),
			s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: alpha(t.Rail, 0.5)}),
			s.Hover(s.Background(t.Wash)),
			ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true})),
		)
	}
	if t.Style == tokens.Studio {
		st = s.Of(
			s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill), s.FontSize(12.5),
			s.Background(t.Surface), s.TextColor(t.FG),
			s.Shadow(s.BoxShadow{Spread: 1, Color: t.Hair}),
			s.Hover(s.Background(t.Row)),
			ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true})),
		)
	}
	ui.ButtonBase().Label(label).OnClick(fn).Style(st).Children(func() {
		ui.Text(text).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5), s.TextColor(t.FG))
	})
}

func windowShadow(t tokens.Theme) s.Attr {
	if t.Style == tokens.Blueprint {
		return s.Shadow(s.BoxShadow{Spread: 1, Color: alpha(t.FG, 0.18)})
	}
	if t.Mode == tokens.Dark {
		return s.Shadow(
			s.BoxShadow{Spread: 1, Color: hair(t)},
			s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.22)},
			s.BoxShadow{Y: 4, Blur: 10, Spread: -4, Color: s.RGBA(0, 0, 0, 0.24)},
			s.BoxShadow{Y: 12, Blur: 24, Spread: -12, Color: s.RGBA(0, 0, 0, 0.28)},
		)
	}
	return s.Shadow(
		s.BoxShadow{Spread: 1, Color: hair(t)},
		s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.02)},
		s.BoxShadow{Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, 0.025)},
		s.BoxShadow{Y: 6, Blur: 12, Spread: -6, Color: s.RGBA(0, 0, 0, 0.03)},
		s.BoxShadow{Y: 12, Blur: 24, Spread: -12, Color: s.RGBA(0, 0, 0, 0.035)},
	)
}

// item draws one picture row: a focused white window or a dimmed grey slip.
func item(t tokens.Theme, p Picture, index int, itemRadius float32, focused, handled func() bool) {
	slipBG := tokens.Mix(t.FG, t.Surface, 0.04)
	outer := ui.Column().Style(s.Of(
		s.Width(s.Fill), s.Gap(0), s.Padding(10, 12), s.Radius(itemRadius),
		s.Dynamic(func() s.Attr {
			if focused() {
				return s.Of(s.Background(t.Surface), windowShadow(t), s.Opacity(1))
			}
			return s.Of(s.Background(slipBG), s.Shadow(s.BoxShadow{Spread: 1, Color: hair(t)}), s.Opacity(0.7))
		}),
		ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true, Shadow: true, Opacity: true})),
	))
	outer.Children(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill), s.Gap(8),
			s.Dynamic(func() s.Attr {
				if focused() {
					return s.Of(s.Opacity(1))
				}
				return s.Of(s.Opacity(0))
			}),
			ui.Animate(motion.Transition(t, "base", ui.Transition{Opacity: true})),
		)).Children(func() {
			switch p.Kind {
			case Dates:
				if index < len(p.Moves) {
					m := p.Moves[index]
					ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8), s.MinHeight(18))).Children(func() {
						tile(t, icon("cal"), s.Hex("#d73341"), s.Hex("#ffffff"))
						ui.Text(m.Name).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
							s.FontSize(12), s.TextColor(t.FG), s.MaxLines(1), s.Grow(1),
						))
					})
					ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(6))).Children(func() {
						ui.Text(m.Was).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
							s.FontSize(12), s.TextColor(t.Muted), s.Strikethrough(true),
						))
						ui.Icon(icon("right")).Style(s.Width(12), s.Height(12), s.TextColor(t.Muted))
						tag(t, func() string { return m.To }, "", handled)
					})
					ui.Box().Style(s.Of(s.Width(s.Percent(72)), s.Height(6), s.Radius(3), s.Background(t.Chip)))
				}
			case Follow:
				if index < len(p.Accounts) {
					ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8), s.MinHeight(18))).Children(func() {
						tile(t, icon("mail"), s.Hex("#126fe6"), s.Hex("#ffffff"))
						ui.Text(p.Accounts[index]).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
							s.FontSize(12), s.TextColor(t.FG), s.MaxLines(1), s.Grow(1),
						))
					})
					ui.Box().Style(s.Of(s.Width(s.Percent(88)), s.Height(6), s.Radius(3), s.Background(t.Chip)))
					ui.Row().Style(s.Of(s.Align(s.Center), s.MinHeight(18))).Children(func() {
						tag(t, func() string {
							label := "Drafted"
							if handled() {
								label = "Sent"
							}
							if t.Style == tokens.Blueprint {
								label = strings.ToUpper(label)
							}
							return label
						}, "spark", handled)
					})
				}
			default:
				if index < len(p.Teams) {
					ui.Text(p.Teams[index]).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
						s.FontSize(12), s.FixedLineHeight(15), s.TextColor(t.FG),
					))
					for r := range 2 {
						ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8), s.MinHeight(18))).Children(func() {
							w := float32(0.60)
							if r == 1 {
								w = 0.44
							}
							ui.Box().Style(s.Of(s.Width(s.Percent(w*100)), s.Height(6), s.Radius(3), s.Background(t.Chip)))
							ui.Box().Style(s.Grow(1))
							done := func() bool { return r == 0 || handled() }
							markR := radius(t, t.RadiusPill)
							mark := ui.Box().Style(s.Of(
								s.Width(14), s.Height(14), s.Radius(markR),
								s.Align(s.Center), s.Justify(s.Center),
								s.Dynamic(func() s.Attr {
									if done() {
										return s.Of(s.Background(t.Faint), s.Shadow(s.BoxShadow{Color: s.Transparent}), s.TextColor(t.Surface))
									}
									return s.Of(s.Background(s.Transparent), s.Shadow(s.BoxShadow{Inset: true, Spread: 1.5, Color: t.Faint}), s.TextColor(t.Surface))
								}),
								ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true, Shadow: true})),
							))
							mark.Children(func() {
								ui.Icon(glyphs.Get("check", t.Style == tokens.Studio)).Style(s.Of(
									s.Width(9), s.Height(9), s.TextColor(t.Surface),
									s.Dynamic(func() s.Attr {
										if done() {
											return s.Of(s.Opacity(1), s.Scale(1))
										}
										return s.Of(s.Opacity(0), s.Scale(0.5))
									}),
									ui.Animate(motion.Transition(t, "fast", ui.Transition{Opacity: true, Pose: true})),
								))
							})
						})
					}
				}
			}
		})
	})
}

func tile(t tokens.Theme, svg *ui.SVG, bg, ink s.Color) {
	ui.Box().Style(s.Of(
		s.Width(22), s.Height(22), s.Radius(radius(t, 6*t.RK)),
		s.Background(bg), s.TextColor(ink),
		s.Align(s.Center), s.Justify(s.Center),
	)).Children(func() {
		ui.Icon(svg).Style(s.Width(12), s.Height(12))
	})
}

func tag(t tokens.Theme, label func() string, iconName string, ok func() bool) {
	bp := t.Style == tokens.Blueprint
	height, pad, fs := float32(20), float32(7), float32(11)
	if bp {
		height, pad, fs = 19, 6, 10.5
	}
	st := func() s.Attr {
		bg, fg := t.Chip, t.FG2
		if ok() {
			bg, fg = t.OKBg, t.OK
		} else if iconName != "" {
			if bp {
				if t.Mode == tokens.Dark {
					bg = alpha(t.Accent, 0.14)
				} else {
					bg = alpha(t.Accent, 0.40)
				}
			} else {
				bg = alpha(t.Accent, 0.10)
			}
			fg = t.AccentFG
		}
		return s.Of(s.Background(bg), s.TextColor(fg))
	}
	ui.Row().Style(s.Of(
		s.Height(height), s.Padding(0, pad), s.Radius(t.RadiusTag), s.Gap(4),
		s.Align(s.Center), s.FontSize(fs),
		s.Dynamic(st),
		ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true})),
	)).Children(func() {
		if iconName != "" {
			ui.Icon(icon(iconName)).Style(s.Of(
				s.Width(10), s.Height(10),
				s.Dynamic(func() s.Attr {
					if ok() {
						return s.Of(s.TextColor(t.OK))
					}
					return s.Of(s.TextColor(t.AccentFG))
				}),
			))
		}
		ui.Text(func() string { return label() }).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
			s.FontSize(fs),
			s.Dynamic(func() s.Attr {
				fg := t.FG2
				if ok() {
					fg = t.OK
				} else if iconName != "" {
					fg = t.AccentFG
				}
				return s.Of(s.TextColor(fg))
			}),
			s.When(bp, s.LetterSpacing(0.03*fs)),
		))
	})
}

var icons = map[string]string{
	"cal":   `<rect x="2.5" y="3.5" width="11" height="10" rx="1.2"/><path d="M2.5 6.5h11M5.5 2.5v2M10.5 2.5v2"/>`,
	"right": `<path d="M3.5 8h9M9 4.5 12.5 8 9 11.5"/>`,
	"mail":  `<rect x="2" y="3.5" width="12" height="9" rx="1.2"/><path d="M2.5 4.5 8 8.5l5.5-4"/>`,
	"spark": `<path d="M8 2c.4 2.9 1.5 4 4.4 4.4C9.5 6.8 8.4 7.9 8 10.8 7.6 7.9 6.5 6.8 3.6 6.4 6.5 6 7.6 4.9 8 2zM12.5 10c.2 1.3.7 1.8 2 2-1.3.2-1.8.7-2 2-.2-1.3-.7-1.8-2-2 1.3-.2 1.8-.7 2-2z" fill="currentColor" stroke="none"/>`,
}

var iconCache = map[string]*ui.SVG{}

func icon(name string) *ui.SVG {
	if v, ok := iconCache[name]; ok {
		return v
	}
	v := ui.MustParseSVG([]byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">%s</svg>`, icons[name])))
	iconCache[name] = v
	return v
}
