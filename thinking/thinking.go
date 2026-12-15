// Package thinking is the native port of DesignMe's Thinking trace: a
// header that says what the work came to, over a list of steps that turn
// green as they finish.
package thinking

import (
	"strings"
	"time"

	"github.com/czn574775237/mygo-designme/internal/glyphs"
	"github.com/czn574775237/mygo-designme/internal/lane3glyphs"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepState is upstream's running / retry / done.
type StepState string

const (
	Running StepState = "running"
	Retry   StepState = "retry"
	Done    StepState = "done"
)

// Step is one line of the trace.
type Step struct {
	Key       string
	Label     string
	State     StepState
	Result    string
	ResultTip string
	Time      string
}

// Live holds values that change after the view is made.
type Live struct {
	Running *ui.Signal[bool]
	Seconds *ui.Signal[int]
	Open    *ui.Signal[bool]
	Steps   *ui.Signal[[]Step]
}

// Props is the static configuration.
type Props struct {
	Steps            []Step
	Running          bool
	Seconds          int
	Title            string
	Summary          string
	CollapseWhenDone bool
	Open             bool
	DefaultOpen      *bool // nil uses upstream's true
	OnOpenChange     func(bool)
	Live             *Live
}

// New builds the trace. It runs once; changes arrive through Props.Live.
func New(t tokens.Theme, p Props) ui.Element {
	// Upstream's defaultOpen is true; an explicit Open signal wins.
	open := true
	if p.DefaultOpen != nil {
		open = *p.DefaultOpen
	}
	if p.Open {
		open = true
	}
	openSig := p.OpenValue()
	if openSig == nil {
		openSig = ui.NewSignal(open)
	}

	runningOf := func() bool {
		if p.Live != nil && p.Live.Running != nil {
			return p.Live.Running.Get()
		}
		return p.Running
	}
	secondsOf := func() int {
		if p.Live != nil && p.Live.Seconds != nil {
			return p.Live.Seconds.Get()
		}
		return p.Seconds
	}
	stepsOf := func() []Step {
		if p.Live != nil && p.Live.Steps != nil {
			return p.Live.Steps.Get()
		}
		return p.Steps
	}
	doneOf := func() bool { return !runningOf() && len(stepsOf()) > 0 }

	studio := t.Style == tokens.Studio
	root := ui.Box().Style(s.Of(tokens.Font(t, t.WeightRegular), s.Width(420), s.FontSize(14), s.LineHeight(1.5)))
	if studio {
		root.Style(s.Of(
			tokens.Font(t, t.WeightRegular), s.Background(t.Surface), s.Radius(t.RadiusCard), studioShadowAttr(t),
			s.Width(420), s.FontSize(14), s.LineHeight(1.5), s.Overflow(s.Clip),
		))
	}
	headerStyle := s.Of(
		tokens.Font(t, t.WeightRegular),
		s.Width(436), s.Margin(0, -8), s.Padding(6, t.Space2), s.Gap(10), s.Align(s.Center),
		s.Radius(10*t.RK), s.Background(s.Transparent), s.TextColor(t.FG),
		s.FontWeight(t.WeightRegular),
	)
	if studio {
		headerStyle = s.Of(
			tokens.Font(t, t.WeightRegular),
			s.Width(s.Fill), s.MinHeight(48), s.Padding(t.Space4), s.Gap(10), s.Align(s.Start),
			s.Radius(0), s.Background(s.Transparent), s.TextColor(t.FG),
			s.FixedLineHeight(20),
		)
	}
	root.Children(func() {
		ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label("Toggle thinking steps").Expanded(openSig).OnClick(func() {
			v := !openSig.Peek()
			openSig.Set(v)
			if p.OnOpenChange != nil {
				p.OnOpenChange(v)
			}
		}).Style(headerStyle).Children(func() {
			headerMark(t, runningOf, doneOf)
			headerTitle(t, p, runningOf, doneOf)
			ui.Show(func() bool { return !doneOf() }, func() {
				ui.Text(func() string { return itoa(secondsOf()) + "s" }).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
					s.TextColor(t.Muted), s.FontSize(13),
					s.When(studio, s.Of(s.Grow(1))),
				))
			})
			if studio {
				ui.Show(doneOf, func() { ui.Box().Style(s.Grow(1)) })
			}
			thinkingChevron(t, studio, openSig)
		})

		ui.Show(openSig, func() {
			list := ui.Column().Style(s.Of(
				tokens.Font(t, t.WeightRegular),
				s.Gap(0), s.Padding(6, 0, 0, 0),
				ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Height: true, Opacity: true}),
				s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)),
				s.When(studio, s.Of(s.Padding(10, t.Space4), s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Line))),
			))
			list.Children(func() {
				ui.For(stepsOf, func(st Step) string {
					if st.Key != "" {
						return st.Key
					}
					return st.Label
				}, func(st Step) {
					step(t, st, func() bool {
						all := stepsOf()
						return len(all) > 0 && all[len(all)-1].Key != st.Key && all[len(all)-1].Label != st.Key
					})
				})
			})
		})
	})

	if p.CollapseWhenDone && p.Live != nil && p.Live.Running != nil {
		c := ui.Current()
		cancels := []func(){}
		ui.OnCleanup(func() {
			for _, cancel := range cancels {
				cancel()
			}
		})
		// Upstream folds the trace 2500ms after the work finishes. c.After
		// runs on the main thread and is cancelled with the component.
		cancels = append(cancels, c.After(2500*time.Millisecond, func() {
			if !runningOf() && len(stepsOf()) > 0 {
				openSig.Set(false)
			}
		}))
	}
	return root
}

// OpenValue returns the caller's open signal, if any.
func (p Props) OpenValue() *ui.Signal[bool] {
	if p.Live != nil {
		return p.Live.Open
	}
	return nil
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func headerMark(t tokens.Theme, runningOf func() bool, doneOf func() bool) {
	studio := t.Style == tokens.Studio
	box := ui.Box().Style(s.Of(
		s.Width(18), s.Height(18), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			if studio {
				if doneOf() {
					return s.Of(s.TextColor(t.Surface), s.Background(t.OKMark), s.Radius(t.RadiusPill))
				}
				return s.Of(s.TextColor(t.AccentMark), s.Background(s.Transparent))
			}
			if doneOf() {
				return s.Of(s.TextColor(t.OK), s.Background(s.Transparent))
			}
			return s.Of(s.TextColor(t.AccentMark), s.Background(s.Transparent))
		}),
	))
	if studio {
		box.Style(s.Of(s.Width(16), s.Height(16), s.Margin(2, 2, 0, 0)))
	}
	box.Children(func() {
		ui.Show(doneOf, func() {
			if studio {
				ui.Icon(lane3glyphs.Tick()).Style(s.Of(
					s.Width(10), s.Height(10),
					s.Enter(s.Opacity(0), s.Scale(0.5)),
					ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Opacity: true, Pose: true}),
				))
			} else {
				ui.Icon(lane3glyphs.Get("ok", false)).Style(s.Of(
					s.Width(14), s.Height(14),
					s.Enter(s.Opacity(0), s.Scale(0.4)),
					ui.Animate(&ui.Transition{Animation: motion.Animation(t, "fast"), Opacity: true, Pose: true}),
				))
			}
		}, func() {
			thinkingDots(t, runningOf)
		})
	})
}

func headerTitle(t tokens.Theme, p Props, runningOf func() bool, doneOf func() bool) {
	studio := t.Style == tokens.Studio
	title := func() string {
		if doneOf() {
			if p.Summary != "" {
				return p.Summary
			}
			n := len(p.Steps)
			if p.Live != nil && p.Live.Steps != nil {
				n = len(p.Live.Steps.Peek())
			}
			if n == 1 {
				return "1 step"
			}
			return itoa(n) + " steps"
		}
		if p.Title == "" {
			return "Working on it"
		}
		return p.Title
	}
	titleStyle := s.Of(
		s.FontSize(14), s.TextColor(t.FG), s.FontWeight(t.WeightRegular),
	)
	if studio {
		titleStyle = s.Of(titleStyle, s.FontWeight(t.WeightMedium), s.FixedLineHeight(20))
	} else {
		titleStyle = s.Of(titleStyle, s.Grow(1))
	}
	ui.Text(title).Style(tokens.Font(t, t.WeightRegular)).ContentTransition(ui.ContentTransition{Morph: true, Animation: motion.Animation(t, "in")}).Style(titleStyle)
}

func step(t tokens.Theme, st Step, hasNext func() bool) {
	studio := t.Style == tokens.Studio
	markSize := float32(18)
	if studio {
		markSize = 16
	}
	enter := s.Of(s.Opacity(0), s.Y(6))
	if t.Style == tokens.Blueprint {
		enter = s.Of(s.Opacity(0), s.ClipInset(s.Inset{Top: 100, Percent: true}))
	}
	rowPad := float32(6)
	if studio {
		rowPad = 5
	}
	root := ui.Row().Style(s.Of(
		tokens.Font(t, t.WeightRegular),
		ui.Animate(&ui.Transition{Animation: ui.Animation{
			Duration: motion.ExactDuration(t, "step-enter"), Ease: motion.Ease(t),
		}, Opacity: true, Position: true, ClipInset: true}),
		s.Enter(enter), s.Exit(s.Opacity(0)),
		s.Gap(10), s.Padding(rowPad, 0), s.Align(s.Start),
	))
	root.Children(func() {
		ui.Show(hasNext, func() {
			left, top, bottom, width, radius := float32(8.25), float32(29), float32(-5), float32(1.5), float32(1)
			railColor := t.Line
			if studio {
				left, top, bottom, width, radius = 7.5, 26.5, -2.5, 1, 0
			}
			if t.Style == tokens.Blueprint {
				left, width, radius = 8.5, 1, 0
			}
			base := s.Of(
				s.Position(s.Absolute), s.Left(left), s.Top(top), s.Bottom(bottom),
				s.Width(width), s.Radius(radius), s.Background(railColor),
			)
			if t.Style == tokens.Blueprint {
				base = s.Of(s.Position(s.Absolute), s.Left(left), s.Top(top), s.Bottom(bottom),
					s.Width(width), s.Radius(1), s.Background(s.Transparent),
					ui.GradientFill(ui.Stripes{Color: t.Rail, Width: 3, Gap: 3, Angle: 180}))
			}
			ui.Box().Style(base)
			if st.State == Done {
				doneColor := tokens.Mix(t.OK, t.Line, 0.55)
				grow := motion.Animation(t, "base")
				if studio {
					doneColor = t.LineStrong
					grow = motion.Animation(t, "slow")
				}
				if t.Style == tokens.Blueprint {
					doneColor = t.OK
					grow = motion.Animation(t, "base")
				}
				ui.Box().Style(s.Of(
					s.Position(s.Absolute), s.Left(left), s.Top(top), s.Bottom(bottom),
					s.Width(width), s.Radius(radius), s.Background(doneColor),
					s.Origin(0.5, 0), s.Enter(s.ScaleY(0)),
					ui.Animate(&ui.Transition{Animation: grow, Pose: true}),
				))
			}
		})
		mark := ui.Box().Style(s.Of(
			s.Width(markSize), s.Height(markSize), s.Align(s.Center), s.Justify(s.Center),
			s.Radius(markRadius(t)), s.When(studio, s.Of(s.Margin(1.5, 2, 0, 0))),
			s.Dynamic(func() s.Attr {
				switch st.State {
				case Running:
					if studio {
						return s.Of(s.Background(s.Transparent), s.TextColor(t.FG))
					}
					return s.Of(s.Background(t.AccentBG), s.TextColor(t.AccentMark))
				case Retry:
					if studio {
						return s.Of(s.Background(s.Transparent), s.TextColor(t.WarnMark))
					}
					return s.Of(s.Background(t.WarnBg), s.TextColor(t.Warn))
				case Done:
					if studio {
						return s.Of(s.Background(t.OKMark), s.TextColor(t.Surface))
					}
					return s.Of(s.Background(t.OKBg), s.TextColor(t.OK))
				}
				return s.TextColor(t.Muted)
			}),
		))
		mark.Children(func() {
			if st.State == Running {
				pulse := ui.Keyframes([]ui.Keyframe{{Value: 0.35}, {At: 1800000000, Value: 1}},
					ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
				ui.Box().Style(s.Of(
					s.Position(s.Absolute), s.Width(markSize), s.Height(markSize),
					s.Background(t.AccentBG), s.Radius(t.RadiusPill), ui.LiveOpacity(pulse),
				))
			}
			switch st.State {
			case Running:
				ui.Spinner().Style(s.Width(markSize-8), s.Height(markSize-8)).Label("Running step")
			case Retry:
				if studio {
					ui.Icon(glyphs.Get("clock", false)).Style(s.Width(16), s.Height(16))
				} else {
					ui.Icon(glyphs.Get("clock", studio)).Style(s.Width(markSize-6), s.Height(markSize-6))
				}
			case Done:
				if studio {
					ui.Icon(lane3glyphs.Tick()).Style(s.Width(10), s.Height(10))
				} else {
					ui.Icon(glyphs.Get("check", studio)).Style(s.Width(markSize-6), s.Height(markSize-6))
				}
			}
		})

		ui.Column().Style(s.Of(tokens.Font(t, t.WeightRegular), s.Grow(1), s.Gap(0))).Children(func() {
			ui.Row().Style(s.Of(tokens.Font(t, t.WeightRegular), s.Gap(t.Space2), s.Align(s.Baseline))).Children(func() {
				labStyle := s.Of(s.Grow(1), s.FontSize(14), s.TextColor(t.FG), s.FontWeight(t.WeightRegular),
					s.When(st.State == Done, s.TextColor(t.FG2)))
				if studio {
					labStyle = s.Of(s.Grow(1), s.FontSize(14), s.FontWeight(t.WeightRegular), s.TextColor(t.FG), s.FixedLineHeight(19),
						s.When(st.State == Done, s.TextColor(t.FG2)))
				}
				ui.Text(st.Label).Style(tokens.Font(t, t.WeightRegular)).Style(labStyle)
				if st.State == Done && st.Time != "" {
					dur := s.Of(s.FontWeight(t.WeightRegular), s.TextColor(t.Muted), s.FontSize(12))
					if studio {
						dur = s.Of(dur, s.FixedLineHeight(19))
					}
					ui.Text(st.Time).Style(tokens.Font(t, t.WeightRegular)).Style(dur)
				}
			})
			if st.Result != "" {
				words(t, st.Result, st.State == Retry)
			}
		})
	})
}

// StepConnector draws the upstream hairline between two step marks. It is a
// separate helper so the gallery can place it between rows without a
// per-step absolute overlay.
func StepConnector(t tokens.Theme, done bool) ui.Element {
	lineStyle := s.Of(s.Width(1.5), s.Height(11), s.Margin(0, 0, 0, 8.25))
	if t.Style == tokens.Blueprint {
		lineStyle = s.Of(lineStyle, s.BorderWidth(0, 0, 0, 1.5), s.BorderStyle(s.Dashed), s.BorderColor(t.Line))
	} else {
		lineStyle = s.Of(lineStyle, s.Background(t.Line))
	}
	line := ui.Box().Style(lineStyle)
	if done {
		line.Style(s.Background(tokens.Mix(t.OK, t.Line, 0.55)))
	}
	return line
}

// markRadius follows upstream `.dm-tk-st .dm-mk{border-radius:50%}` in
// every style: the step mark is always a circle, whatever the card radius.
func markRadius(t tokens.Theme) float32 {
	return t.RadiusPill
}

// words reveals a finished result one word every 45ms, matching upstream's
// Words component (420ms fade/rise, 3px blur in Soft and Blueprint).
func words(t tokens.Theme, text string, warn bool) {
	all := strings.Split(text, " ")
	wordDur := motion.ExactDuration(t, "word")
	if t.Style == tokens.Studio {
		wordDur = 560 * time.Millisecond
	} else if t.Style == tokens.Blueprint {
		wordDur = 300 * time.Millisecond
	}
	rowStyle := s.Of(s.Wrap(true), s.Gap(0))
	if t.Style == tokens.Studio {
		rowStyle = s.Of(rowStyle, s.FixedLineHeight(17))
	}
	ui.Row().Style(rowStyle).Children(func() {
		for i, w := range all {
			word := w
			if i < len(all)-1 {
				word += "\u00a0"
			}
			entry := s.Of(s.Opacity(0), s.Y(3))
			if t.Style != tokens.Studio {
				entry = s.Of(entry, s.Blur(2))
			}
			ui.Text(word).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
				s.FontSize(13), s.FontWeight(t.WeightRegular),
				s.TextColor(func() s.Color {
					if warn {
						return t.Warn
					}
					return t.Muted
				}),
				ui.Animate(&ui.Transition{Animation: ui.Animation{
					Duration: wordDur, Ease: motion.Ease(t),
					Delay: time.Duration(i) * 45 * time.Millisecond,
				}, Opacity: true, Pose: true}),
				s.Enter(entry),
			))
		}
	})
}

func thinkingChevron(t tokens.Theme, studio bool, open *ui.Signal[bool]) {
	iconSize := float32(12)
	halo := float32(6)
	top := -halo
	if studio {
		iconSize = 14
		halo = 7
		top = -halo + 3
	}
	radius := t.RadiusPill
	if t.Style == tokens.Blueprint {
		radius = 0
	}
	haloColor := s.RGBA(t.FG.R, t.FG.G, t.FG.B, 0.05)
	box := ui.Box().Style(s.Of(
		s.Width(iconSize+2*halo), s.Height(iconSize+2*halo),
		s.Margin(top, -halo, -halo, -halo), s.Padding(halo),
		s.Radius(radius), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent),
		s.Hover(s.Background(haloColor)), s.Pressed(s.Background(t.Press)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.Ease(t)}, Colors: true}),
	))
	box.Children(func() {
		ui.Icon(glyphs.Get("chevron", studio)).Style(s.Of(
			s.Width(iconSize), s.Height(iconSize), s.TextColor(t.Muted),
			s.Hover(s.TextColor(t.FG)),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 320 * time.Millisecond, Ease: motion.Ease(t)}, Pose: true, Colors: true}),
			s.Dynamic(func() s.Attr {
				if open.Get() {
					return s.Attr{}
				}
				return s.Rotate(-90)
			}),
		))
	})
}

// thinkingDots draws upstream's Think mark: four 3.4px dots in a 2x2 grid
// inside 14px, turning 0->90->180 degrees over 1.6s while running.
func thinkingDots(t tokens.Theme, runningOf func() bool) {
	ui.Dynamic(func() {
		running := runningOf()
		st := s.Of(s.Width(14), s.Height(14), s.Position(s.Relative), s.NoShrink(true))
		if running {
			rot := ui.Keyframes([]ui.Keyframe{
				{At: 0, Value: 0},
				{At: 800 * time.Millisecond, Value: 90},
				{At: 1600 * time.Millisecond, Value: 180},
			}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			st = s.Of(st, ui.LivePose(ui.AnimatedPose{Rotate: rot}))
		}
		box := ui.Box().Style(st)
		box.Children(func() {
			for _, at := range [][2]float32{{1.7, 1.7}, {8.9, 1.7}, {8.9, 8.9}, {1.7, 8.9}} {
				ui.Box().Style(s.Of(
					s.Position(s.Absolute), s.Left(at[0]), s.Top(at[1]),
					s.Width(3.4), s.Height(3.4), s.Radius(t.RadiusPill),
					s.Background(t.AccentMark),
				))
			}
		})
	})
}

func studioShadowAttr(t tokens.Theme) s.Attr {
	if t.Mode == tokens.Dark {
		return s.Shadow(
			s.BoxShadow{Color: s.RGBA(255, 255, 255, 0.10)},
			s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.5)},
			s.BoxShadow{Y: 2, Blur: 10, Spread: -4, Color: s.RGBA(0, 0, 0, 0.6)},
		)
	}
	return s.Shadow(
		s.BoxShadow{Color: s.RGBA(0, 0, 0, 0.07)},
		s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.04)},
		s.BoxShadow{Y: 2, Blur: 10, Spread: -4, Color: s.RGBA(0, 0, 0, 0.12)},
	)
}
