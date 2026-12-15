// Package traceview is the native port of DesignMe's TraceView: one agent run
// as a waterfall of spans on a shared time axis, with latency and tokens.
package traceview

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/czn574775237/mygo-designme/internal/glyphs"
	"github.com/czn574775237/mygo-designme/internal/lane3glyphs"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Kind is upstream's SpanKind.
type Kind string

const (
	Agent     Kind = "agent"
	LLM       Kind = "llm"
	Tool      Kind = "tool"
	Retrieval Kind = "retrieval"
)

// Span is one step of the run. Leave Running true while it has no duration
// yet; its bar then grows to Props.Time.
type Span struct {
	ID       string
	Name     string
	Kind     Kind
	Start    float64
	Duration float64
	Running  bool
	Tokens   int
	Input    string
	Output   string
	Children []Span
}

// Live holds values that may change after the view is made. A nil signal
// falls back to the matching static Props field. Live.Spans should be made
// with ui.NewSignalFunc[[]Span](v, nil), since a Span holds a slice.
type Live struct {
	Spans    *ui.Signal[[]Span]
	Time     *ui.Signal[*float64]
	Selected *ui.Signal[string]
}

// Props is the static configuration of the waterfall.
type Props struct {
	Title            string
	Spans            []Span
	Time             *float64
	Axis             float64
	SlowAfter        float64
	Status           string
	Selected         string
	DefaultSelected  string
	OnSelectedChange func(string)
	Live             *Live
}

func (p Props) spansOf() []Span {
	if p.Live != nil && p.Live.Spans != nil {
		return p.Live.Spans.Get()
	}
	return p.Spans
}

func (p Props) timeOf() *float64 {
	if p.Live != nil && p.Live.Time != nil {
		return p.Live.Time.Get()
	}
	return p.Time
}

func (p Props) slowAfter() float64 {
	if p.SlowAfter > 0 {
		return p.SlowAfter
	}
	return 2
}

func (p Props) selectedValue(fallback *ui.Signal[string]) *ui.Signal[string] {
	if p.Live != nil && p.Live.Selected != nil {
		return p.Live.Selected
	}
	return fallback
}

type row struct {
	span  Span
	level int
}

func flatten(list []Span, level int, out *[]row) {
	for _, sp := range list {
		*out = append(*out, row{span: sp, level: level})
		flatten(sp.Children, level+1, out)
	}
}

func tokensOf(s Span) int {
	if s.Tokens != 0 {
		return s.Tokens
	}
	n := 0
	for _, k := range s.Children {
		n += tokensOf(k)
	}
	return n
}

func spent(s Span, now float64) int {
	if s.Start > now {
		return 0
	}
	if s.Tokens != 0 {
		return s.Tokens
	}
	n := 0
	for _, k := range s.Children {
		n += spent(k, now)
	}
	return n
}

func took(s Span, now *float64) float64 {
	if !s.Running {
		return math.Max(0, s.Duration)
	}
	if now == nil {
		return 0
	}
	return math.Max(0, *now-s.Start)
}

func running(s Span) bool { return s.Running }

func sec(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) + "s" }

func short(v int) string {
	if v < 1000 {
		return strconv.Itoa(v)
	}
	d := float64(v) / 1000
	text := strconv.FormatFloat(d, 'f', 1, 64)
	text = strings.TrimSuffix(text, ".0")
	return text + "k"
}

func kindInfo(k Kind) (string, *ui.SVG) {
	switch k {
	case Agent:
		return "Agent", localSvg("cpu", false)
	case LLM:
		return "LLM call", localSvg("spark", false)
	case Tool:
		return "Tool call", localSvg("term", false)
	case Retrieval:
		return "Retrieval", lane3glyphs.Get("search", false)
	}
	return "Agent", localSvg("cpu", false)
}

func kindLabel(k Kind) string {
	label, _ := kindInfo(k)
	return label
}

func alpha(c s.Color, a float32) s.Color { return s.RGBA(c.R, c.G, c.B, a) }

func strip(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.Hex("#181818")
	}
	return s.Hex("#fafafa")
}

// kindColor is the chart palette's identity slots (designme.css:422 and
// :425): --dm-c2 for LLM calls, --dm-c6 for tools and --dm-c3 for
// retrievals, with Blueprint's blue third slot (:429-431).
func kindColor(t tokens.Theme, k Kind) s.Color {
	dark := t.Mode == tokens.Dark
	switch k {
	case LLM:
		if dark {
			return s.Hex("#9b7bff")
		}
		return s.Hex("#7c4dff")
	case Tool:
		if dark {
			return s.Hex("#22cce8")
		}
		return s.Hex("#00a2bf")
	case Retrieval:
		if t.Style == tokens.Blueprint {
			if dark {
				return s.Hex("#2f86ff")
			}
			return s.Hex("#0a66ff")
		}
		if dark {
			return s.Hex("#1fd160")
		}
		return s.Hex("#00a23d")
	}
	return t.Muted
}

func endOf(rows []row, now *float64) float64 {
	end := 0.0
	for _, r := range rows {
		e := r.span.Start + r.span.Duration
		if r.span.Running {
			if now != nil {
				e = *now
			} else {
				e = r.span.Start
			}
		}
		if e > end {
			end = e
		}
	}
	return end
}

func statusLine(shown []row, live bool, nSlow int, given string) string {
	if given != "" {
		return given
	}
	n := len(shown)
	if live {
		if n == 1 {
			return "Running · 1 span"
		}
		return "Running · " + strconv.Itoa(n) + " spans"
	}
	line := "Done · " + strconv.Itoa(n) + " spans"
	if nSlow > 0 {
		line += ", " + strconv.Itoa(nSlow) + " slow"
	}
	return line
}

func tickStep(span float64) float64 {
	switch {
	case span <= 6:
		return 1
	case span <= 15:
		return 2
	case span <= 30:
		return 5
	}
	return 10
}

func axisTicks(span float64) []float64 {
	var out []float64
	step := tickStep(span)
	for v := 0.0; v < span; v += step {
		out = append(out, v)
	}
	return out
}

// New builds the waterfall. It runs once; changes arrive through Props.Live.
func New(t tokens.Theme, p Props) ui.Element {
	initial := p.Selected
	if initial == "" {
		initial = p.DefaultSelected
	}
	sel := ui.NewSignal(initial)
	selSig := p.selectedValue(sel)
	studio := t.Style == tokens.Studio

	root := ui.Box().Style(s.Of(
		s.Width(440), tokens.Font(t, t.WeightRegular),
		s.FontSize(13), s.TextColor(t.FG),
	))
	root.Style(t.CardStyle())
	root.Style(s.Padding(15, t.Space4, 0, t.Space4))
	if studio {
		root.Style(s.Overflow(s.Clip))
	}

	root.Children(func() {
		ui.Dynamic(func() { top(t, p) })
		ui.Dynamic(func() { rows(t, p, selSig) })
		ui.Dynamic(func() { details(t, p, selSig) })
	})
	return root
}

func top(t tokens.Theme, p Props) {
	var all []row
	flatten(p.spansOf(), 0, &all)
	now := p.timeOf()
	nowVal := math.Inf(1)
	if now != nil {
		nowVal = *now
	}
	shown := make([]row, 0, len(all))
	live, nSlow := false, 0
	for _, r := range all {
		if r.span.Start > nowVal {
			continue
		}
		shown = append(shown, r)
		if running(r.span) {
			live = true
		}
		if r.span.Kind == Tool && took(r.span, now) > p.slowAfter() {
			nSlow++
		}
	}
	end := endOf(all, now)
	axis := p.Axis
	if axis <= 0 {
		axis = math.Max(1, math.Ceil(end))
	}
	total := 0
	for _, sp := range p.spansOf() {
		total += spent(sp, nowVal)
	}

	ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space3))).Children(func() {
		ui.Box().Style(s.Of(
			s.Width(32), s.Height(32), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.Radius(9*t.RK), s.Background(t.Chip), s.TextColor(t.FG2),
		)).Children(func() {
			ui.Icon(localSvg("cpu", t.Style == tokens.Studio)).Style(s.Width(16), s.Height(16))
		})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(0))).Children(func() {
			ui.Text(p.Title).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(15), s.FixedLineHeight(20))
			ui.Text(statusLine(shown, live, nSlow, p.Status)).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(13), s.FixedLineHeight(18), s.TextColor(t.Muted), s.NoWrap(true), s.MaxLines(1))
		})
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(t.Space3), s.NoShrink(true))).Children(func() {
			ui.Text(short(total) + " tokens").Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(12.5), s.TextColor(t.Muted), s.NoWrap(true)))
			shownEnd := math.Min(end, nowVal)
			ui.Text(sec(shownEnd)).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(14), s.NoWrap(true)))
		})
	})

	ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space3), s.Padding(t.Space2, 0, t.Space3, 44), s.FontSize(12), s.TextColor(t.Muted))).Role(ui.RoleList).Label("Spans by kind").Children(func() {
		for _, k := range []Kind{LLM, Tool, Retrieval} {
			n := 0
			for _, r := range shown {
				if r.span.Kind == k {
					n++
				}
			}
			col := kindColor(t, k)
			labelCol, numCol := t.Muted, t.FG2
			if n == 0 {
				labelCol, numCol = t.Disabled, t.Disabled
			}
			ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(5))).Role(ui.RoleListItem).Children(func() {
				opacity := float32(1)
				if n == 0 {
					opacity = 0.45
				}
				ui.Box().Style(s.Of(s.Width(8), s.Height(8), s.Radius(t.RadiusTiny), s.Background(col), s.Opacity(opacity)))
				ui.Text(kindLabel(k)).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(labelCol))
				ui.Text(strconv.Itoa(n)).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12), s.TextColor(numCol))
			})
		}
	})

	// the axis: a label every other tick, over the same columns as the rows
	labels := []float64{}
	step := tickStep(axis)
	for v := 0.0; v < axis; v += step * 2 {
		labels = append(labels, v)
	}
	ui.Row().Style(s.Of(
		s.Width(s.Fill), s.Height(30), s.Align(s.Center), s.Gap(t.Space2),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(alpha(t.Line, 0.5)),
		s.FontSize(12), s.TextColor(t.Muted),
	)).Children(func() {
		ui.Box().Style(s.Of(s.Width(173), s.NoShrink(true))).Children(func() {
			ui.Text("Span").Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.Muted), s.Padding(0, 0, 0, 44))
		})
		ui.Box().Style(s.Of(s.Grow(1), s.Height(18), s.Position(s.Relative))).Children(func() {
			for i, v := range labels {
				translate := float32(-50)
				if i == 0 {
					translate = 0
				}
				labelBox := ui.Box().Style(s.Of(
					s.Position(s.Absolute), s.Left(s.Percent(float32(v/axis*100))), s.Top(0),
					s.TranslatePercent(translate, 0),
				))
				labelBox.Children(func() {
					ui.Text(fmt.Sprintf("%gs", v)).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(12), s.TextColor(t.Muted), s.NoWrap(true)))
				})
			}
		})
		ui.Text("Tokens").Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(12), s.TextColor(t.Muted), s.Width(40), s.TextAlign(s.End), s.NoShrink(true), s.NoWrap(true)))
		ui.Text("Time").Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(12), s.TextColor(t.Muted), s.Width(44), s.TextAlign(s.End), s.NoShrink(true), s.NoWrap(true)))
	})
}

func rows(t tokens.Theme, p Props, sel *ui.Signal[string]) {
	var all []row
	flatten(p.spansOf(), 0, &all)
	now := p.timeOf()
	nowVal := math.Inf(1)
	if now != nil {
		nowVal = *now
	}
	axis := p.Axis
	if axis <= 0 {
		axis = math.Max(1, math.Ceil(endOf(all, now)))
	}
	open := sel.Get()
	live := false
	for _, r := range all {
		if r.span.Start <= nowVal && running(r.span) {
			live = true
		}
	}

	ui.Column().Style(s.Of(s.Width(s.Fill), s.Padding(0, 0, t.Space4, 0))).Role(ui.RoleGroup).Label("Spans").Children(func() {
		for _, r := range all {
			if r.span.Start > nowVal {
				continue
			}
			sp := r.span
			kind, icon := kindInfo(sp.Kind)
			col := kindColor(t, sp.Kind)
			latency := took(sp, now)
			slow := sp.Kind == Tool && latency > p.slowAfter()
			label := sp.Name + ", " + kind + ", "
			if running(sp) {
				label += "running, "
			}
			label += sec(latency) + ", " + strconv.Itoa(tokensOf(sp)) + " tokens"
			if slow {
				label += ", slow"
			}
			selected := open == sp.ID
			st := s.Of(
				s.Width(s.Fill), s.MinHeight(32), s.Align(s.Center), s.Justify(s.Start), s.Gap(t.Space2),
				s.Padding(0), s.Radius(10*t.RK), s.FontSize(13),
				s.Hover(s.Background(t.Row)),
				ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
			)
			if selected {
				st = s.Of(st, s.Background(t.Row))
			}
			btn := ui.ButtonBase().Label(label).Expanded(selected).OnClick(func(id string) func() {
				return func() {
					if sel.Peek() == id {
						sel.Set("")
						if p.OnSelectedChange != nil {
							p.OnSelectedChange("")
						}
						return
					}
					sel.Set(id)
					if p.OnSelectedChange != nil {
						p.OnSelectedChange(id)
					}
				}
			}(sp.ID)).Style(st)
			btn.Children(func() {
				ui.Row().Style(s.Of(s.Width(173), s.NoShrink(true), s.Align(s.Center), s.Gap(7), s.Padding(0, 0, 0, 19+float32(r.level)*16))).Children(func() {
					tile, ink := tokens.Mix(col, t.Surface, 0.13), tokens.Mix(col, t.FG, 0.7)
					if t.Style == tokens.Studio {
						tile, ink = t.Chip, t.FG2
					}
					ui.Box().Style(s.Of(
						s.Width(18), s.Height(18), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
						s.Radius(t.RadiusTiny), s.Background(tile), s.TextColor(ink),
					)).Children(func() {
						ui.Icon(icon).Style(s.Width(11), s.Height(11))
					})
					ui.Text(sp.Name).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(13), s.NoWrap(true), s.MaxLines(1))
					if slow {
						ui.Text("slow").Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
							s.FontSize(10.5), s.Padding(1, 5), s.Radius(t.RadiusTag),
							s.Background(t.WarnBg), s.TextColor(t.Warn),
						))
					}
				})

				ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(60), s.Height(20), s.Position(s.Relative))).Children(func() {
					for _, v := range axisTicks(axis) {
						ui.Box().Style(s.Of(
							s.Position(s.Absolute), s.Left(s.Percent(float32(v/axis*100))),
							s.Top(0), s.Bottom(0), s.Width(1), s.Background(t.Line),
						))
					}
					if now != nil && live {
						ui.Box().Style(s.Of(
							ui.Animate(motion.Transition(t, "base", ui.Transition{Opacity: true})),
							s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(1),
							s.Left(s.Percent(float32(*now/axis*100))), s.Background(t.AccentMark), s.Opacity(0.75),
						))
					}
					width := math.Max(latency/axis*100, 0)
					left := sp.Start / axis * 100
					barStyle := s.Of(
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.Linear}, Width: true}),
						s.Position(s.Absolute), s.Top(5), s.Height(10), s.MinWidth(3),
						s.Left(s.Percent(float32(left))), s.Width(s.Percent(float32(width))),
						s.Radius(t.RadiusTiny), s.Background(col),
					)
					if sp.Kind == Agent {
						barStyle = s.Of(barStyle, s.Top(9), s.Height(2), s.Radius(1), s.Background(t.Faint))
					}
					if slow {
						barStyle = s.Of(barStyle, s.Background(t.WarnMark),
							ui.GradientFill(ui.Stripes{Color: tokens.Mix(t.WarnMark, t.Surface, 0.55), Width: 3, Gap: 3, Angle: 135}))
					}
					barBox := ui.Box().Style(barStyle)
					if running(sp) && sp.Kind != Agent {
						barBox.Children(func() {
							ui.Box().Style(s.Of(
								s.Position(s.Absolute), s.Right(-1), s.Top(-2), s.Bottom(-2), s.Width(2),
								s.Radius(1), s.Background(col),
							))
						})
					}
				})

				ui.Text(short(tokensOf(sp))).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.Muted), s.Width(40), s.TextAlign(s.End), s.NoShrink(true))
				timeColor := t.FG2
				if slow {
					timeColor = t.Warn
				}
				ui.Text(sec(latency)).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5), s.TextColor(timeColor), s.Width(44), s.TextAlign(s.End), s.NoShrink(true))
			})
		}
	})
}

func details(t tokens.Theme, p Props, sel *ui.Signal[string]) {
	closeDetails := func() {
		sel.Set("")
		if p.OnSelectedChange != nil {
			p.OnSelectedChange("")
		}
	}
	ui.Show(func() bool { return sel.Get() != "" }, func() {
		ui.Dynamic(func() {
			id := sel.Get()
			var all []row
			flatten(p.spansOf(), 0, &all)
			var cur Span
			found := false
			for _, r := range all {
				if r.span.ID == id {
					cur, found = r.span, true
					break
				}
			}
			if !found {
				return
			}
			now := p.timeOf()
			axis := p.Axis
			if axis <= 0 {
				axis = math.Max(1, math.Ceil(endOf(all, now)))
			}
			latency := took(cur, now)
			col := kindColor(t, cur.Kind)
			_, icon := kindInfo(cur.Kind)
			wide := s.Of(
				ui.Animate(motion.Transition(t, "out", ui.Transition{Opacity: true, Pose: true})),
				s.Width(s.Fill), s.Gap(t.Space3), s.Padding(10, 16, 16, 60),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(alpha(t.Line, 0.5)), s.Position(s.Relative),
				s.Enter(s.Opacity(0), s.Y(4)), s.Exit(s.Opacity(0), s.Y(2)),
			)
			if t.Style == tokens.Studio {
				wide = s.Of(
					ui.Animate(motion.Transition(t, "out", ui.Transition{Opacity: true, Pose: true})),
					s.Width(s.Fill), s.Gap(t.Space3), s.Padding(16, 16, 16, 60),
					s.Background(strip(t)), s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Line),
					s.Radius(0, 0, t.RadiusCard, t.RadiusCard), s.Position(s.Relative),
					s.Enter(s.Opacity(0), s.Y(4)), s.Exit(s.Opacity(0), s.Y(2)),
				)
			}
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Margin(0, -16, 0, -16))).Children(func() {
				ui.Column().Style(s.Of(s.Width(s.Fill))).Role(ui.RoleRegion).Label("Span details").Children(func() {
					ui.Column().Style(wide).Children(func() {
						ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(t.Space2), s.MinHeight(28))).Children(func() {
							tile, ink := tokens.Mix(col, t.Surface, 0.13), tokens.Mix(col, t.FG, 0.7)
							if t.Style == tokens.Studio {
								tile, ink = t.Chip, t.FG2
							}
							ui.Box().Style(s.Of(
								s.Position(s.Absolute), s.Left(-37), s.Top(5),
								s.Width(18), s.Height(18), s.Align(s.Center), s.Justify(s.Center),
								s.Radius(t.RadiusTiny), s.Background(tile), s.TextColor(ink),
							)).Children(func() { ui.Icon(icon).Style(s.Width(11), s.Height(11)) })
							ui.Text(cur.Name).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(13), s.NoWrap(true), s.MaxLines(1), s.MinWidth(0)))
							if cur.Kind == Tool && latency > p.slowAfter() {
								ui.Text("slow").Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
									s.FontSize(10.5), s.Padding(1, 5), s.Radius(t.RadiusTag), s.Background(t.WarnBg), s.TextColor(t.Warn),
								))
							}
							ui.Box().Style(s.Grow(1))
							ui.ButtonBase().Label("Close details").OnClick(closeDetails).Style(s.Of(
								s.Width(28), s.Height(28), s.Padding(0), s.Radius(t.RadiusPill),
								s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(t.FG2),
								s.Hover(s.Background(t.Hover)),
								ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
							)).Children(func() { ui.Icon(glyphs.Get("x", t.Style == tokens.Studio)).Style(s.Width(13), s.Height(13)) })
						})

						ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(6), s.Radius(t.RadiusTiny), s.Background(t.Line), s.Position(s.Relative))).Children(func() {
							width := math.Max(latency/axis*100, 0)
							ui.Box().Style(s.Of(
								ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.Linear}, Width: true}),
								s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.MinWidth(3),
								s.Left(s.Percent(float32(cur.Start/axis*100))), s.Width(s.Percent(float32(width))),
								s.Radius(t.RadiusTiny), s.Background(col),
							))
						})

						ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(t.Space2))).Children(func() {
							field(t, "Kind", kindLabel(cur.Kind))
							field(t, "Starts at", sec(cur.Start))
							field(t, "Latency", sec(latency))
							field(t, "Tokens", strconv.Itoa(tokensOf(cur)))
						})

						ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
							ioRow(t, "Input", cur.Input)
							if running(cur) {
								ioRow(t, "Output", "Running…")
							} else {
								ioRow(t, "Output", cur.Output)
							}
						})
					})
				})
			})
		})
	})
}

func field(t tokens.Theme, label, value string) {
	ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(0))).Children(func() {
		ui.Text(label).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.Muted))
		ui.Text(value).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(13), s.NoWrap(true), s.MaxLines(1))
	})
}

func ioRow(t tokens.Theme, label, value string) {
	if value == "" {
		value = "–"
	}
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(10))).Children(func() {
		ui.Text(label).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.Muted), s.Width(44), s.NoShrink(true))
		ui.Text(value).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
			s.FontSize(12), s.Font(t.Mono), s.TextColor(t.FG2), s.Background(t.Chip),
			s.Padding(5, t.Space3), s.Radius(t.RadiusSm), s.NoWrap(true), s.MaxLines(1), s.Grow(1),
		))
	})
}
