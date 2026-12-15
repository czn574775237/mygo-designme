// Package approvalqueue is the native port of DesignMe's ApprovalQueue: every
// agent run in one list, grouped as Needs you, Running and Done, with live
// clocks and Approve / Retry buttons.
package approvalqueue

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/czn574775237/mygo-designme/internal/glyphs"
	"github.com/czn574775237/mygo-designme/internal/lane1icons"
	"github.com/czn574775237/mygo-designme/internal/lane1tokens"
	"github.com/czn574775237/mygo-designme/internal/lane3glyphs"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Group is upstream's InboxGroup.
type Group string

const (
	Needs   Group = "needs"
	Running Group = "running"
	Done    Group = "done"
)

// Run is one row of the inbox. Color is the avatar key: "l" Design, "m"
// Build, "t" Research, "p" Copy, "b" QA (designme.css:43-44).
type Run struct {
	ID, Title, Agent, Color string
	Group                   Group
	Detail                  string
	Failed                  bool
	Why                     string
	Seconds                 int
	Ended                   string
}

// Live holds the values that may change after the view is made.
type Live struct {
	Runs *ui.Signal[[]Run]
}

// Props is the static configuration. New runs once; callbacks change signals.
type Props struct {
	Runs      []Run
	OnApprove func(string)
	OnRetry   func(string)
	Title     string // defaults to "Inbox"
	Live      *Live
	// FrozenSpinner pins the running indicator to phase zero for static
	// capture; live views leave it false and keep MyGo's turning spinner.
	FrozenSpinner bool
}

var groups = []struct {
	Key   Group
	Label string
}{{Needs, "Needs you"}, {Running, "Running"}, {Done, "Done"}}

// SameRuns is a ui.Signal equality function for []Run.
func SameRuns(a, b []Run) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (p Props) runs() func() []Run {
	return func() []Run {
		if p.Live != nil && p.Live.Runs != nil {
			return p.Live.Runs.Get()
		}
		return p.Runs
	}
}

func clock(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	return strconv.Itoa(seconds/60) + ":" + pad2(seconds%60)
}

func pad2(v int) string {
	if v < 10 {
		return "0" + strconv.Itoa(v)
	}
	return strconv.Itoa(v)
}

func rkM(t tokens.Theme) float32 {
	if t.Style == tokens.Studio {
		return 1.4
	}
	return t.RK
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

// New builds the inbox. The one-second clock is cancelled with the view.
func New(t tokens.Theme, p Props) ui.Element {
	if p.Title == "" {
		p.Title = "Inbox"
	}
	runsOf := p.runs()
	tick := ui.NewSignal(0)
	c := ui.Current()
	var cancel func()
	var start func()
	start = func() {
		cancel = c.After(time.Second, func() {
			tick.Set(tick.Peek() + 1)
			cancel = nil
			start()
		})
	}
	start()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})

	// Each running run counts on from the seconds it had when last given.
	base := map[string]struct{ s, at int }{}
	clockOf := func(r Run) string {
		b, ok := base[r.ID]
		if !ok || b.s != r.Seconds {
			base[r.ID] = struct{ s, at int }{r.Seconds, tick.Get()}
			return clock(r.Seconds)
		}
		return clock(r.Seconds + tick.Get() - b.at)
	}

	studio := t.Style == tokens.Studio
	rootStyle := s.Of(
		s.Width(440), s.Padding(t.Space4, t.Space4, t.Space2, t.Space4),
		s.FontSize(14), s.LineHeight(1.5), s.Font(t.Sans), s.TextColor(t.FG),
	)
	if studio {
		rootStyle = s.Of(
			s.Background(t.Surface), s.Radius(t.RadiusCard), studioShadowAttr(t),
			s.Width(440), s.Padding(t.Space4, t.Space4, t.Space2, t.Space4),
			s.FontSize(14), s.LineHeight(1.5), s.Font(t.Sans), s.TextColor(t.FG),
		)
	} else {
		rootStyle = s.Of(rootStyle, t.CardStyle())
	}
	root := ui.Box().Style(rootStyle).Role(ui.RoleList).Label("Agent inbox")
	root.Children(func() {
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(t.Space3), s.Padding(0, 0, 4, 0))).Children(func() {
			tile := s.Of(s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center),
				s.Radius(t.RadiusSm), s.Background(t.Chip), s.TextColor(t.FG2))
			if studio {
				tile = s.Of(tile, s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: t.Hair}))
			}
			ui.Box().Style(tile).Children(func() {
				ui.Icon(lane1icons.Get("mail", studio)).Style(s.Width(16), s.Height(16))
			})
			// .dm-aib-h b: CSS line 13, 500 / 14px / 20px.
			ui.Text(p.Title).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(14), s.FixedLineHeight(20), s.FontWeight(t.WeightMedium), s.Grow(1), s.TextColor(t.FG)))
		})

		ui.Dynamic(func() {
			all := runsOf()
			for _, g := range groups {
				rows := []Run{}
				for _, r := range all {
					if r.Group == g.Key {
						rows = append(rows, r)
					}
				}
				if len(rows) == 0 {
					continue
				}
				section(t, g.Label, rows, p, studio, clockOf)
			}
		})
	})
	return root
}

func section(t tokens.Theme, name string, rows []Run, p Props, studio bool, clockOf func(Run) string) {
	ui.Box().Style(s.Of(s.Width(s.Fill), s.Gap(0))).Children(func() {
		head := s.Of(s.FontSize(12), s.FixedLineHeight(18), s.TextColor(t.Muted), s.Align(s.Center), s.Gap(t.Space2), s.Padding(12, 0, 4, 0))
		if studio {
			head = s.Of(s.FontSize(11.5), s.FixedLineHeight(16), s.TextColor(t.Muted), s.Align(s.Center), s.Gap(t.Space2), s.Padding(16, 0, 4, 0))
		}
		ui.Row().Style(head).Children(func() {
			size := float32(12)
			if studio {
				size = 11.5
			}
			ui.Text(name).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(size))
			ui.Text(strconv.Itoa(len(rows))).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(size))
		})
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(0))).Children(func() {
			ui.For(rows, func(r Run) string { return r.ID }, func(r Run) {
				row(t, r, p, studio, clockOf)
			})
		})
	})
}

func row(t tokens.Theme, r Run, p Props, studio bool, clockOf func(Run) string) {
	st := s.Of(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space3), s.Padding(8, 0, 8, 0),
		s.Radius(10*rkM(t)), s.FontSize(13),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(0.25, 0.1, 0.25, 1)}, Colors: true}),
	)
	if studio {
		st = s.Of(st, s.Hover(s.Background(t.Row)))
	}
	if r.Failed && r.Group == Needs {
		st = s.Of(st, s.TextColor(t.Bad))
	}
	ui.Row().Style(st).Role(ui.RoleListItem).Children(func() {
		var bg, ink s.Color
		if r.Color == "" {
			bg, ink = t.Accent, t.OnAccent
		} else {
			bg, ink = lane1tokens.AvatarInk(colorKey(r.Color))
		}
		ui.Box().Style(s.Of(s.Width(28), s.Height(28), s.Radius(t.RadiusSm), s.Align(s.Center), s.Justify(s.Center), s.Background(bg), s.TextColor(ink))).Children(func() {
			ui.Text(firstLetter(r.Agent)).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(11), s.FontWeight(t.WeightMedium), s.TextColor(ink))
		})

		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(0), s.MaxLines(1))).Children(func() {
			// .dm-aib-t b: CSS line 25, 500, inherits 13px.
			ui.Text(r.Title).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(13), s.FontWeight(t.WeightMedium), s.TextColor(t.FG), s.NoWrap(true), s.MaxLines(1)))
			detail := r.Detail
			if r.Group == Done {
				detail = r.Agent
			}
			if detail != "" {
				col := t.Muted
				if r.Failed && r.Group == Needs {
					col = t.Bad // CSS line 27
				}
				d := ui.Text(detail).Style(tokens.Font(t, t.WeightRegular)).
					ContentTransition(ui.ContentTransition{Morph: true, Animation: ui.Animation{Duration: 170 * time.Millisecond, Ease: motion.Ease(t)}}).
					Style(s.Of(s.FontSize(12), s.FontWeight(t.WeightRegular), s.TextColor(col), s.NoWrap(true), s.MaxLines(1)))
				if r.Why != "" {
					d.Tooltip(r.Why)
				}
			}
		})

		right := ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(6), s.FontSize(12.5), s.TextColor(t.FG2), s.Shrink(0)))
		right.Children(func() {
			switch r.Group {
			case Needs:
				if r.Failed && p.OnRetry != nil {
					action(t, studio, "Retry", r, p.OnRetry)
				} else if !r.Failed && p.OnApprove != nil {
					approve(t, studio, r, p.OnApprove)
				}
			case Running:
				spin := spiRing(t, studio, p.FrozenSpinner)
				spin().Style(s.Width(11), s.Height(11), s.TextColor(t.AccentFG))
				// .dm-aib-r .dm-num inherits 12.5px / FG2.
				ui.Text(func() string { return clockOf(r) }).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5), s.TextColor(t.FG2))
			case Done:
				mark := t.OK
				if studio {
					mark = t.OKMark // CSS line 39
				}
				ui.Icon(lane3glyphs.Get("ok", studio)).Style(s.Width(12), s.Height(12), s.TextColor(mark))
				ui.Text(r.Ended).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5), s.TextColor(t.FG2))
			}
		})
	})
}

// spiRing draws upstream's .dm-spin: an 11px ring with a right-side gap
// (border 1.5px, border-right transparent), turning .8s linear while live.
func spiRing(t tokens.Theme, studio, frozen bool) func() ui.Element {
	return func() ui.Element {
		box := ui.Box().Style(s.Of(s.Width(11), s.Height(11), s.TextColor(t.AccentFG)))
		if !frozen {
			rot := ui.Keyframes([]ui.Keyframe{
				{At: 0, Value: 0},
				{At: 800 * time.Millisecond, Value: 360},
			}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			box.Style(ui.LivePose(ui.AnimatedPose{Rotate: rot}))
		}
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			rad := r.W/2 - 0.75
			const steps = 24
			var path ui.Path
			// The right border is transparent: keep the 270° arc from 45°
			// clockwise through left and top to 315°.
			for i := 0; i <= steps; i++ {
				a := (45 + 270*float32(i)/steps) * math.Pi / 180
				x := cx + float32(math.Cos(float64(a)))*rad
				y := cy + float32(math.Sin(float64(a)))*rad
				if i == 0 {
					path.MoveTo(x, y)
				} else {
					path.LineTo(x, y)
				}
			}
			path.Cap(ui.ButtCap)
			p.StrokePath(&path, 1.5, t.AccentFG)
		})
		return box
	}
}

func approve(t tokens.Theme, studio bool, r Run, fn func(string)) {
	if studio {
		from, to, on, hoverFrom, hoverTo, depth, press := studioPrimary(t)
		ui.ButtonBase().Style(tokens.Font(t, t.WeightMedium)).Label("Approve " + r.Title).OnClick(func() { fn(r.ID) }).Style(s.Of(
			s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill), s.FontSize(12.5), s.FontWeight(t.WeightMedium),
			s.Background(from), s.TextColor(on), depth,
			ui.GradientFill(ui.LinearGradient{From: from, To: to, Angle: 180}),
			s.Hover(ui.GradientFill(ui.LinearGradient{From: hoverFrom, To: hoverTo, Angle: 180}), depth),
			s.Pressed(press),
			ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		)).Children(func() {
			ui.Text("Approve").Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5), s.FontWeight(t.WeightMedium))
		})
		return
	}
	ui.ButtonBase().Style(tokens.Font(t, t.WeightMedium)).Label("Approve " + r.Title).OnClick(func() { fn(r.ID) }).Style(s.Of(
		s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill), s.FontSize(12.5), s.FontWeight(t.WeightMedium),
		s.Background(t.Accent), s.TextColor(t.OnAccent),
		s.Hover(s.Background(t.Accent2)),
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
	)).Children(func() {
		ui.Text("Approve").Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5), s.FontWeight(t.WeightMedium))
	})
}

func action(t tokens.Theme, studio bool, label string, r Run, fn func(string)) {
	// Upstream Retry is a .dm-pill.dm-sm: 28px tall, pill radius, 0 11px
	// padding, on-tint ring, with the icon inside the button.
	var st s.Attr
	if studio {
		top, bottom := lane1tokens.Btn2(t)
		st = s.Of(
			s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill), s.Align(s.Center), s.Justify(s.Center), s.Gap(7),
			s.TextColor(t.FG), s.FontSize(12.5), s.FontWeight(t.WeightMedium),
			s.Background(top), ui.GradientFill(ui.LinearGradient{From: top, To: bottom, Angle: 180}),
			lane1tokens.Btn2Depth(t),
			s.Hover(lane1tokens.Btn2Hover(t)),
			s.Pressed(btn2Press(t)),
			ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		)
	} else {
		st = s.Of(
			s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill), s.Align(s.Center), s.Justify(s.Center), s.Gap(7),
			s.TextColor(t.FG), s.FontSize(12.5), s.FontWeight(t.WeightMedium),
			s.Background(t.Surface), lane1tokens.OnTint(t),
			s.Hover(onTintHover(t)),
			ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		)
	}
	ui.ButtonBase().Label(label + " " + r.Title).OnClick(func() { fn(r.ID) }).Style(st).Children(func() {
		ui.Icon(glyphs.Get("refresh", studio)).Style(s.Width(12), s.Height(12))
		ui.Text(label).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5), s.FontWeight(t.WeightMedium), s.TextColor(t.FG))
	})
}

func onTintHover(t tokens.Theme) s.Attr {
	if t.Mode == tokens.Dark {
		return s.Shadow(s.BoxShadow{Spread: 1, Color: s.RGBA(255, 255, 255, 0.16)})
	}
	return s.Shadow(s.BoxShadow{Spread: 1, Color: s.RGBA(0, 0, 0, 0.14)})
}

func btn2Press(t tokens.Theme) s.Attr {
	if t.Mode == tokens.Dark {
		return s.Shadow(
			s.BoxShadow{Spread: 1, Color: s.RGBA(255, 255, 255, 0.18)},
			s.BoxShadow{Spread: 99, Color: s.RGBA(255, 255, 255, 0.06)},
		)
	}
	return s.Shadow(
		s.BoxShadow{Spread: 1, Color: s.RGBA(0, 0, 0, 0.18)},
		s.BoxShadow{Spread: 99, Color: s.RGBA(0, 0, 0, 0.05)},
	)
}

// studioPrimary is Studio's ink primary button: the --dm-btn-1/2 gradient,
// on-btn ink, depth ring and hover lightening (designme.css:567-577, :606-616).
func studioPrimary(t tokens.Theme) (from, to, on, hoverFrom, hoverTo s.Color, depth, press s.Attr) {
	mixHex := func(a s.Color, b uint8, w float32) s.Color {
		return tokens.Mix(a, s.RGBA(b, b, b, 255), w)
	}
	if t.Mode == tokens.Dark {
		from, to, on = s.Hex("#ffffff"), s.Hex("#e0e0e0"), s.Hex("#0a0a0a")
		hoverFrom, hoverTo = mixHex(from, 0x80, 0.88), to
		depth = s.Shadow(
			s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(245, 245, 245, 0.9)},
			s.BoxShadow{Inset: true, Y: 3, Blur: 5, Spread: -2, Color: s.Hex("#ffffff")},
			s.BoxShadow{Inset: true, Y: -3, Blur: 5, Spread: -3, Color: s.RGBA(0, 0, 0, 0.18)},
			s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.5)},
			s.BoxShadow{Blur: 14, Color: s.RGBA(255, 255, 255, 0.16)},
		)
		press = s.Shadow(
			s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(245, 245, 245, 0.9)},
			s.BoxShadow{Inset: true, Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.3)},
			s.BoxShadow{Inset: true, Y: -3, Blur: 5, Spread: -3, Color: s.RGBA(0, 0, 0, 0.2)},
			s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.4)},
		)
		return
	}
	from, to, on = s.Hex("#2a2a2a"), s.Hex("#0a0a0a"), s.Hex("#ffffff")
	hoverFrom, hoverTo = mixHex(from, 0x80, 0.88), to
	depth = s.Shadow(
		s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(10, 10, 10, 0.92)},
		s.BoxShadow{Inset: true, Y: 3, Blur: 6, Spread: -2, Color: s.RGBA(255, 255, 255, 0.42)},
		s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(255, 255, 255, 0.06)},
		s.BoxShadow{Inset: true, Y: -3, Blur: 5, Spread: -3, Color: s.RGBA(0, 0, 0, 0.45)},
		s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.08)},
		s.BoxShadow{Y: 4, Blur: 12, Spread: -4, Color: s.RGBA(0, 0, 0, 0.16)},
	)
	press = s.Shadow(
		s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(10, 10, 10, 0.92)},
		s.BoxShadow{Inset: true, Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.5)},
		s.BoxShadow{Inset: true, Y: -3, Blur: 5, Spread: -3, Color: s.RGBA(0, 0, 0, 0.5)},
		s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.1)},
	)
	return
}

func colorKey(v string) string {
	if i := strings.LastIndex(v, "--dm-av-"); i >= 0 {
		v = v[i+len("--dm-av-"):]
	}
	v = strings.Trim(v, " )")
	if v == "" {
		return "b"
	}
	return v[:1]
}

func firstLetter(v string) string {
	for _, r := range v {
		return strings.ToUpper(string(r))
	}
	return ""
}
