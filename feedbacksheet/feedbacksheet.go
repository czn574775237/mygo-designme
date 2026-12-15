// Package feedbacksheet is the native port of DesignMe's FeedbackSheet: thumbs
// under an answer, and a short sheet for the reasons and comment behind a bad
// rating.
package feedbacksheet

import (
	"slices"
	"strings"
	"time"

	"github.com/czn574775237/mygo-designme/internal/lane2"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rating is one thumb, as upstream's FeedbackRating.
type Rating string

const (
	RatingNone Rating = ""
	RatingUp   Rating = "up"
	RatingDown Rating = "down"
)

// Feedback is what Send hands to OnSubmit.
type Feedback struct {
	Reasons []string
	Comment string
}

// Live holds the values that may change after the view is made. A nil signal
// falls back to the matching Props field.
type Live struct {
	Rating   *ui.Signal[Rating]
	Open     *ui.Signal[bool]
	Selected *ui.Signal[[]string]
	Comment  *ui.Signal[string]
	Sending  *ui.Signal[bool]
	Sent     *ui.Signal[*Feedback]
}

// Props is the static configuration.
type Props struct {
	// Message is the answer being rated, shown above the thumbs.
	Message string

	Rating   Rating
	Open     bool
	Selected []string
	Comment  string
	Sending  bool
	Sent     *Feedback

	Question    string
	Reasons     []string
	Placeholder string
	Note        string
	// Card gives the sheet a card of its own; the zero value sits flat under
	// an answer, as upstream's bare default.
	Card bool
	// Thanks replaces upstream's default thank-you line.
	Thanks func(Feedback) string

	OnRatingChange   func(Rating)
	OnOpenChange     func(bool)
	OnSelectedChange func([]string)
	OnCommentChange  func(string)
	OnSentChange     func(*Feedback)
	// OnSubmit receives the picked reasons and the trimmed comment. An error
	// keeps the sheet open so the person can try again.
	OnSubmit func(Feedback) error
	Live     *Live
}

// DefaultReasons is upstream's REASONS list.
var DefaultReasons = []string{"Wrong spacing", "Ignored my tokens", "Too many changes", "Broke the layout"}

// DefaultThanks is upstream's THANKS line.
func DefaultThanks(f Feedback) string {
	verb := "use this"
	if len(f.Reasons) > 0 {
		verb = "avoid this"
	}
	return "Thanks. The agent will " + verb + " next time in this project."
}

// SameFeedback is a ui.Signal equality function for *Feedback.
func SameFeedback(a, b *Feedback) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Comment == b.Comment && slices.Equal(a.Reasons, b.Reasons)
}

var (
	upOutline   = lane2.Icon("up-thumb", false)
	downOutline = lane2.Icon("down-thumb", false)
	upFilled    = filledThumb("M7.5 10.5V20H5a1.5 1.5 0 0 1-1.5-1.5V12A1.5 1.5 0 0 1 5 10.5zM7.5 10.5 11 3.5a2.2 2.2 0 0 1 2.4 2.6L13 9.5h5.3a2 2 0 0 1 2 2.4l-1.3 6.3a2.2 2.2 0 0 1-2.2 1.8H7.5")
	downFilled  = filledThumb("M16.5 13.5V4H19a1.5 1.5 0 0 1 1.5 1.5V12a1.5 1.5 0 0 1-1.5 1.5zM16.5 13.5 13 20.5a2.2 2.2 0 0 1-2.4-2.6l.4-3.4H5.7a2 2 0 0 1-2-2.4L5 5.8A2.2 2.2 0 0 1 7.2 4h9.3")
	thanksIcon  = lane2.Icon("ok", false)
	thanksThin  = lane2.Icon("ok", true)
)

func filledThumb(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="currentColor"><path d="` + d + `"/></svg>`))
}

type state struct {
	t        tokens.Theme
	p        Props
	rating   *ui.Signal[Rating]
	open     *ui.Signal[bool]
	selected *ui.Signal[[]string]
	comment  *ui.Signal[string]
	sending  *ui.Signal[bool]
	sent     *ui.Signal[*Feedback]
	busy     *ui.Signal[bool]
	area     *ui.TextAreaElement
	// stagger is set when this sheet is opened from a closed state, so the
	// question, reasons and box rise in one after another; an initially open
	// demo stays settled.
	stagger bool
}

// New builds the feedback sheet. It runs once; later changes arrive through
// signals.
func New(t tokens.Theme, p Props) ui.Element {
	if p.Question == "" {
		p.Question = "What went wrong?"
	}
	if p.Reasons == nil {
		p.Reasons = DefaultReasons
	}
	if p.Placeholder == "" {
		p.Placeholder = "Anything else the agent should know"
	}
	if p.Note == "" {
		p.Note = "Shared with the agent for this project"
	}
	if p.Thanks == nil {
		p.Thanks = DefaultThanks
	}

	v := &state{t: t, p: p}
	v.rating = ui.NewSignal(p.Rating)
	if p.Live != nil && p.Live.Rating != nil {
		v.rating = p.Live.Rating
	}
	v.open = ui.NewSignal(p.Open)
	if p.Live != nil && p.Live.Open != nil {
		v.open = p.Live.Open
	}
	v.selected = ui.NewSignalFunc(append([]string(nil), p.Selected...), slices.Equal)
	if p.Live != nil && p.Live.Selected != nil {
		v.selected = p.Live.Selected
	}
	v.comment = ui.NewSignal(p.Comment)
	if p.Live != nil && p.Live.Comment != nil {
		v.comment = p.Live.Comment
	}
	v.busy = ui.NewSignal(p.Sending)
	v.sending = v.busy
	if p.Live != nil && p.Live.Sending != nil {
		v.sending = p.Live.Sending
	}
	v.sent = ui.NewSignalFunc(p.Sent, SameFeedback)
	if p.Live != nil && p.Live.Sent != nil {
		v.sent = p.Live.Sent
	}
	return v.view()
}

func (v *state) setRating(r Rating) {
	v.rating.Set(r)
	if v.p.OnRatingChange != nil {
		v.p.OnRatingChange(r)
	}
}

func (v *state) setOpen(open bool) {
	v.open.Set(open)
	if v.p.OnOpenChange != nil {
		v.p.OnOpenChange(open)
	}
}

func (v *state) setSelected(next []string) {
	v.selected.Set(next)
	if v.p.OnSelectedChange != nil {
		v.p.OnSelectedChange(next)
	}
}

func (v *state) setSent(f *Feedback) {
	v.sent.Set(f)
	if v.p.OnSentChange != nil {
		v.p.OnSentChange(f)
	}
}

func (v *state) view() ui.Element {
	t := v.t
	st := s.Of(s.Width(440), s.Gap(t.Space2), s.FontSize(13), s.LineHeight(1.5), tokens.Font(t, t.WeightRegular), s.TextColor(t.FG))
	if v.p.Card {
		st = s.Of(st, s.Background(t.Surface), s.Radius(t.RadiusCard), cardShadow(t), s.Padding(t.Space4))
	}
	root := ui.Box().Style(st)
	root.Children(func() {
		if v.p.Message != "" {
			ui.Text(v.p.Message).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
				s.FontSize(14), s.LineHeight(1.65), s.TextColor(t.FG),
			))
		}
		v.bar()
		ui.Show(func() bool { return v.open.Get() }, func() { v.sheet() })
		ui.Show(func() bool { return v.sent.Get() != nil }, func() { v.thanks() })
	})
	return root
}

func (v *state) bar() {
	t := v.t
	studio := t.Style == tokens.Studio
	row := ui.Row().Style(s.Of(s.Gap(2), s.Align(s.Center), s.MarginLeft(-8)))
	row.Children(func() {
		v.thumb("Good answer", RatingUp, func() bool { return v.rating.Get() == RatingUp }, func() {
			on := v.rating.Peek() != RatingUp
			if on {
				v.setRating(RatingUp)
			} else {
				v.setRating(RatingNone)
			}
			v.setOpen(false)
		}, studio)
		v.thumb("Bad answer", RatingDown, func() bool { return v.rating.Get() == RatingDown }, func() {
			on := v.rating.Peek() != RatingDown
			if on {
				v.setRating(RatingDown)
			} else {
				v.setRating(RatingNone)
			}
			v.setOpen(on)
			if on {
				v.stagger = true
				ui.Current().After(350*time.Millisecond, func() {
					if v.area != nil {
						v.area.Focus()
					}
				})
			}
		}, studio)
		ui.Show(func() bool {
			return v.sent.Get() == nil && v.rating.Get() == RatingUp
		}, func() {
			ui.Text("Thanks, noted").Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
				s.FontSize(12.5), s.TextColor(t.Muted), s.MarginLeft(6),
			)).Role(ui.RoleStatus)
		})
	})
}

func (v *state) thumb(label string, rating Rating, pressed func() bool, click func(), studio bool) {
	t := v.t
	fg := func() s.Color {
		if !pressed() {
			return t.FG2
		}
		if studio {
			return t.FG
		}
		if rating == RatingUp {
			return t.AccentFG
		}
		return t.Bad
	}
	bg := func() s.Color {
		if !pressed() {
			return s.Transparent
		}
		if studio {
			return studioRowOn(t)
		}
		if rating == RatingUp {
			return t.AccentBG
		}
		return t.BadBg
	}
	b := ui.ButtonBase().Label(label).Style(s.Of(
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		tokens.Font(t, t.WeightRegular),
		s.Width(30), s.Height(30), s.Radius(t.RadiusPill),
		s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(fg), s.Background(bg),
		s.Hover(s.Background(t.Row)), s.Pressed(s.Background(t.Press)),
	))
	b.OnClick(click)
	b.Children(func() {
		icon := upOutline
		filled := upFilled
		if rating == RatingDown {
			icon, filled = downOutline, downFilled
		}
		style := s.Of(
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: 450 * time.Millisecond, Ease: motion.Ease(t)},
				Pose:      true,
			}),
			s.Width(16), s.Height(16), s.Dynamic(func() s.Attr {
				if !studio && pressed() {
					return s.Rotate(-8)
				}
				return s.Attr{}
			}),
		)
		if studio {
			ui.Show(pressed, func() {
				ui.Icon(filled).Style(style)
			}, func() {
				ui.Icon(icon).Style(style)
			})
			return
		}
		ui.Icon(icon).Style(style)
	})
}

func (v *state) sheet() {
	t := v.t
	studio := t.Style == tokens.Studio
	panel := s.Of(s.Background(t.Surface), s.Radius(t.RadiusCard), cardShadow(t))
	pad := float32(16)
	panel = s.Of(panel, s.Width(s.Fill), s.Padding(pad), s.Gap(10), s.MarginTop(4))
	if studio {
		panel = s.Of(panel, s.Padding(16, 16, 0, 16), s.Gap(12), s.Overflow(s.Clip))
	}
	panel = s.Of(panel,
		ui.Animate(motion.Transition(t, "out", ui.Transition{Pose: true, Opacity: true})),
		s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(4)),
	)
	stagger := v.stagger
	v.stagger = false
	step := 24
	if t.Style == tokens.Blueprint {
		step = 14
	}
	enter := func(idx int) s.Attr {
		if !stagger {
			return s.Attr{}
		}
		blur := float32(4.2)
		if studio {
			blur = 0
		}
		return s.Of(
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{
					Duration: motion.Animation(t, "in").Duration,
					Ease:     motion.Ease(t),
					Delay:    time.Duration(60+idx*step) * time.Millisecond,
				},
				Opacity: true, Pose: true,
			}),
			s.Enter(s.Opacity(0), s.Y(4), s.Blur(blur)),
		)
	}
	ui.Column().Style(panel).Children(func() {
		ui.Text(v.p.Question).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
			s.FontSize(13.5), s.FixedLineHeight(20.25), s.TextColor(t.FG),
			s.When(studio, s.FontSize(14)),
			s.When(studio, s.FixedLineHeight(20)),
			enter(0),
		))

		if len(v.p.Reasons) > 0 {
			ui.Row().Style(s.Of(s.Gap(6), s.Wrap(true))).Children(func() {
				for ci, reason := range v.p.Reasons {
					reason := reason
					on := func() bool {
						return slices.Contains(v.selected.Get(), reason)
					}
					chip := ui.ButtonBase().Label(reason).Style(chipStyle(t, studio, on))
					chip.Style(enter(ci + 1))
					chip.OnClick(func() {
						next := append([]string(nil), v.selected.Peek()...)
						if slices.Contains(next, reason) {
							next = slices.DeleteFunc(next, func(x string) bool { return x == reason })
						} else {
							next = append(next, reason)
						}
						v.setSelected(next)
					})
					chip.Children(func() {
						ui.Text(reason).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
							s.FontSize(12), s.TextColor(func() s.Color {
								if on() {
									if studio {
										return t.OnButton
									}
									return t.AccentFG
								}
								return t.FG2
							}),
						))
					})
				}
			})
		}

		area := ui.TextArea(v.comment).Placeholder(v.p.Placeholder).Lines(2, 2)
		area.Label("Feedback comment")
		v.area = area
		area.Style(s.Of(
			tokens.Font(t, t.WeightRegular),
			enter(len(v.p.Reasons)+1),
			s.Width(s.Fill), s.MinHeight(61), s.Padding(10, t.Space3),
			s.Background(t.Surface), s.Radius(t.RadiusField),
			s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: alpha(t.FieldLine, 0.5)}),
			s.TextColor(t.FG), s.FontSize(13.5), s.LineHeight(1.5),
			s.Focused(s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: alpha(t.FieldLineStrong, 0.5)})),
		))
		area.OnChange(func() {
			if v.p.OnCommentChange != nil {
				v.p.OnCommentChange(v.comment.Peek())
			}
		})

		footer := s.Of(
			s.Width(s.Fill), s.Gap(6), s.MarginTop(4), s.Padding(16, 0, 0, 0), s.Align(s.Center),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(alpha(t.Line, 0.5)),
		)
		if studio {
			footer = s.Of(
				s.Width(s.Fill), s.Gap(8), s.Margin(4, -16, 0, -16), s.Padding(16), s.Align(s.Center),
				s.Background(lane2.Strip(t)), s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Line),
			)
		}
		ui.Row().Style(footer).Children(func() {
			ui.Text(v.p.Note).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
				s.FontSize(12), s.TextColor(t.Muted), s.Grow(1), s.NoWrap(true), s.MaxLines(1),
			))

			cancel := ui.ButtonBase().Label("Cancel").Style(ghostButton(t)).OnClick(func() {
				v.setOpen(false)
				v.setRating(RatingNone)
			})
			cancel.Children(func() {
				ui.Text("Cancel").Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5), s.TextColor(t.Muted))
			})

			send := ui.ButtonBase().Label("Send").Style(s.Of(
				primaryButton(t),
				ui.Animate(&ui.Transition{
					Animation: ui.Animation{Duration: 360 * time.Millisecond, Ease: ui.CubicBezier(0.34, 1.3, 0.64, 1)},
					Width:     true,
				}),
			)).Busy(func() bool { return v.sending.Get() })
			send.Disabled(func() bool { return !v.canSend() || v.sending.Get() })
			send.OnClick(v.send)
			send.Children(func() {
				ink := t.OnAccent
				if studio {
					ink = t.OnButton
				}
				ui.Show(func() bool { return v.sending.Get() }, func() {
					ui.Spinner().Style(s.Width(12), s.Height(12), s.TextColor(ink)).Label("Sending")
				}, func() {
					ui.Text("Send").Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5))
				})
			})
		})
	})
}

func (v *state) canSend() bool {
	return len(v.selected.Get()) > 0 || strings.TrimSpace(v.comment.Get()) != ""
}

func (v *state) send() {
	if !v.canSend() || v.sending.Peek() {
		return
	}
	f := Feedback{
		Reasons: append([]string(nil), v.selected.Peek()...),
		Comment: strings.TrimSpace(v.comment.Peek()),
	}
	v.busy.Set(true)
	if v.p.OnSubmit != nil {
		if err := v.p.OnSubmit(f); err != nil {
			v.busy.Set(false)
			return
		}
	}
	v.busy.Set(false)
	v.setOpen(false)
	v.setSent(&f)
}

func (v *state) thanks() {
	t := v.t
	studio := t.Style == tokens.Studio
	icon := thanksIcon
	if studio {
		icon = thanksThin
	}
	ui.Row().Style(s.Of(
		ui.Animate(motion.Transition(t, "out", ui.Transition{Pose: true, Opacity: true})),
		s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(4)),
		s.Width(s.Fill), s.Gap(t.Space2), s.Align(s.Center),
	)).Role(ui.RoleStatus).Children(func() {
		ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(t.OKMark))
		ui.Text(func() string {
			f := v.sent.Get()
			if f == nil {
				return ""
			}
			return v.p.Thanks(*f)
		}).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
			s.FontSize(13), s.FixedLineHeight(20), s.TextColor(t.FG2), s.Grow(1),
		))
	})
}

func chipStyle(t tokens.Theme, studio bool, on func() bool) s.Attr {
	bg := func() s.Color {
		if !on() {
			if studio {
				return t.Chip
			}
			return t.Hover
		}
		if studio {
			return t.FG
		}
		return t.AccentBG
	}
	fg := func() s.Color {
		if !on() {
			return t.FG2
		}
		if studio {
			return t.OnButton
		}
		return t.AccentFG
	}
	return s.Of(
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		tokens.Font(t, t.WeightRegular),
		s.Height(24), s.Padding(0, 9), s.Radius(t.RadiusPill),
		s.Align(s.Center), s.Justify(s.Center), s.FontSize(12),
		s.Background(bg), s.TextColor(fg),
		s.Hover(s.Background(t.Press)),
	)
}

func ghostButton(t tokens.Theme) s.Attr {
	return s.Of(
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		tokens.Font(t, t.WeightMedium),
		s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill),
		s.Align(s.Center), s.Justify(s.Center), s.FontSize(12.5),
		s.TextColor(t.Muted), s.Background(s.Transparent),
		s.Hover(s.Background(t.Row)),
	)
}

func primaryButton(t tokens.Theme) s.Attr {
	bg, fg := t.Accent, t.OnAccent
	if t.Style == tokens.Studio {
		bg, fg = t.FG, t.OnButton
	}
	st := s.Of(
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		tokens.Font(t, t.WeightMedium),
		s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill),
		s.Align(s.Center), s.Justify(s.Center), s.FontSize(12.5),
		s.Background(bg), s.TextColor(fg),
		s.Disabled(s.Background(t.DisFill), s.TextColor(t.Disabled)),
	)
	if t.Style != tokens.Studio {
		st = s.Of(st, s.Hover(s.Background(t.Accent2)))
	}
	return st
}

func studioRowOn(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.RGBA(t.FG.R, t.FG.G, t.FG.B, 0.12)
	}
	return s.RGBA(t.FG.R, t.FG.G, t.FG.B, 0.065)
}

func alpha(c s.Color, a float32) s.Color {
	return s.RGBA(c.R, c.G, c.B, float32(c.A)/255*a)
}
