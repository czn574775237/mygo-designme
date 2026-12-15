// Package reasoningtrail is the native port of DesignMe's ReasoningTrail: the
// agent's plan, notes, sources or edits under a header that folds away.
package reasoningtrail

import (
	"strconv"
	"time"

	"github.com/czn574775237/mygo-designme/internal/glyphs"
	"github.com/czn574775237/mygo-designme/internal/lane3glyphs"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepState is upstream's done / now / next.
type StepState string

const (
	StepDone StepState = "done"
	StepNow  StepState = "now"
	StepNext StepState = "next"
)

// PlanStep is one line of the plan.
type PlanStep struct {
	Label  string
	Detail string
	State  StepState
}

// TrailSource is one file, frame or page the agent read.
type TrailSource struct {
	Label   string
	Kind    string // "figma", "ts", "tsx", "web"
	Tip     string
	Reading bool
}

// Edit is one drafted change, shown as a small diff.
type Edit struct {
	File    string
	Detail  string
	Removed []string
	Added   []string
}

// View selects what the trail shows.
type View string

const (
	ViewPlan    View = "plan"
	ViewNotes   View = "notes"
	ViewSources View = "sources"
	ViewEdits   View = "edits"
)

// Live holds values that change after the view is made.
type Live struct {
	Running *ui.Signal[bool]
	Seconds *ui.Signal[int]
	Plan    *ui.Signal[[]PlanStep]
	Notes   *ui.Signal[[]string]
	Sources *ui.Signal[[]TrailSource]
	Edits   *ui.Signal[[]Edit]
	View    *ui.Signal[View]
	Open    *ui.Signal[bool]
}

// Props is the static configuration. Settled skips entrance animations.
type Props struct {
	Running      bool
	Seconds      int
	Title        string
	Plan         []PlanStep
	Notes        []string
	Sources      []TrailSource
	Edits        []Edit
	View         View
	DefaultView  View
	OnViewChange func(View)
	Open         bool
	DefaultOpen  *bool
	OnOpenChange func(bool)
	// Panel draws its own card in Soft and Blueprint. Solid 2's trail is
	// bare in a chat thread by default; Studio always draws its card.
	Panel   bool
	Settled bool
	Live    *Live
}

// strip is upstream --dm-strip (designme.css:555 light, :599 dark).
func strip(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.Hex("#181818")
	}
	return s.Hex("#fafafa")
}

func (p Props) runningOf() func() bool {
	return func() bool {
		if p.Live != nil && p.Live.Running != nil {
			return p.Live.Running.Get()
		}
		return p.Running
	}
}

func (p Props) secondsOf() func() int {
	return func() int {
		if p.Live != nil && p.Live.Seconds != nil {
			return p.Live.Seconds.Get()
		}
		return p.Seconds
	}
}

func (p Props) planOf() func() []PlanStep {
	return func() []PlanStep {
		if p.Live != nil && p.Live.Plan != nil {
			return p.Live.Plan.Get()
		}
		return p.Plan
	}
}

func (p Props) notesOf() func() []string {
	return func() []string {
		if p.Live != nil && p.Live.Notes != nil {
			return p.Live.Notes.Get()
		}
		return p.Notes
	}
}

func (p Props) sourcesOf() func() []TrailSource {
	return func() []TrailSource {
		if p.Live != nil && p.Live.Sources != nil {
			return p.Live.Sources.Get()
		}
		return p.Sources
	}
}

func (p Props) editsOf() func() []Edit {
	return func() []Edit {
		if p.Live != nil && p.Live.Edits != nil {
			return p.Live.Edits.Get()
		}
		return p.Edits
	}
}

func (p Props) flowViewOf() func() View {
	return func() View {
		if p.Live != nil && p.Live.View != nil {
			return p.Live.View.Get()
		}
		if p.View != "" {
			return p.View
		}
		if p.DefaultView != "" {
			return p.DefaultView
		}
		if len(p.Plan) > 0 {
			return ViewPlan
		}
		if len(p.Notes) > 0 {
			return ViewNotes
		}
		if len(p.Sources) > 0 {
			return ViewSources
		}
		if len(p.Edits) > 0 {
			return ViewEdits
		}
		return ViewPlan
	}
}

// New builds the trail. It runs once; changes arrive through Props.Live.
func New(t tokens.Theme, p Props) ui.Element {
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
	runningOf := p.runningOf()
	secondsOf := p.secondsOf()
	planOf := p.planOf()
	notesOf := p.notesOf()
	sourcesOf := p.sourcesOf()
	editsOf := p.editsOf()
	flowView := p.flowViewOf()
	studio := t.Style == tokens.Studio

	hasData := func(v View) bool {
		switch v {
		case ViewPlan:
			return len(planOf()) > 0
		case ViewNotes:
			return len(notesOf()) > 0
		case ViewSources:
			return len(sourcesOf()) > 0
		case ViewEdits:
			return len(editsOf()) > 0
		}
		return false
	}
	tabOf := func() View {
		picked := flowView()
		if hasData(picked) || (runningOf() && picked != ViewPlan) {
			return picked
		}
		for _, v := range []View{ViewPlan, ViewNotes, ViewSources, ViewEdits} {
			if hasData(v) {
				return v
			}
		}
		return picked
	}

	var root ui.Element
	if studio {
		// reasoning-trail.css:28: a card of its own in Studio.
		root = ui.Box().Style(s.Of(
			s.Background(t.Surface), s.Radius(t.RadiusCard), studioShadowAttr(t),
			s.Width(s.Fill), s.Overflow(s.Clip),
		)).Role(ui.RoleList)
	} else if p.Panel {
		root = ui.Box().Style(s.Of(
			s.Background(t.Surface), s.Radius(t.RadiusCard), s.Shadow(t.ShadowPops[0], t.ShadowPops[1:]...),
			s.Width(s.Fill), s.Padding(6), s.LineHeight(1.5),
		)).Role(ui.RoleList)
	} else {
		root = ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Padding(6, 0), s.LineHeight(1.5),
		)).Role(ui.RoleList)
	}
	if studio {
		root.Style(s.Of(s.LineHeight(1.5)))
	}

	root.Children(func() {
		ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label("Toggle reasoning trail").Expanded(openSig).OnClick(func() {
			v := !openSig.Peek()
			openSig.Set(v)
			if p.OnOpenChange != nil {
				p.OnOpenChange(v)
			}
		}).Style(headerStyle(t, studio)).Children(func() {
			mark(t, runningOf)
			title(t, p, runningOf, secondsOf, studio)
			chevron(t, studio, openSig)
		})

		ui.Show(openSig, func() {
			body := ui.Box().Style(s.Of(
				ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Height: true, Opacity: true}),
				s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)),
			)).Role(ui.RoleList)
			body.Children(func() {
				ui.DynamicOn(tabOf, func(v View) {
					inner := ui.Box().Style(s.Dynamic(func() s.Attr {
						return bodyStyle(t, studio, v)
					}))
					inner.Children(func() {
						switch v {
						case ViewNotes:
							notes(t, p, notesOf)
						case ViewSources:
							sources(t, p, sourcesOf)
						case ViewEdits:
							edits(t, p, editsOf)
						default:
							plan(t, p, planOf, studio)
						}
					})
				})
			})
			if studio {
				foot(t, p, planOf, sourcesOf, editsOf, runningOf)
			}
		})
	})
	return root
}

// studioShadow is the Studio --dm-shadow from designme.css (a tight ring,
// 1px contact and a short soft drop) rather than the taller token stack.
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

// OpenValue returns the caller's open signal, if any.
func (p Props) OpenValue() *ui.Signal[bool] {
	if p.Live != nil {
		return p.Live.Open
	}
	return nil
}

func headerStyle(t tokens.Theme, studio bool) s.Attr {
	if studio {
		// reasoning-trail.css:31-34: no header hover in Studio; the
		// chevron takes the hover instead.
		return s.Of(
			s.Gap(12), s.Width(s.Fill), s.MinHeight(60), s.Padding(0, 23, 0, 16),
			s.Radius(0), s.FontSize(13.5), s.TextColor(t.FG),
			ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		)
	}
	return s.Of(
		s.Gap(10), s.Width(s.Fill), s.Padding(10, 12),
		s.Radius(t.RadiusIn), s.FontSize(13.5), s.TextColor(t.FG), s.LineHeight(1.5),
		s.Hover(s.Background(t.Row)), s.Pressed(s.Background(t.Press)),
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
	)
}

func chevron(t tokens.Theme, studio bool, open *ui.Signal[bool]) {
	iconSize := float32(12)
	halo := float32(0)
	topMargin := float32(0)
	if studio {
		iconSize = 14
		halo = 7
		topMargin = -halo
	}
	iconStyle := s.Of(
		s.Width(iconSize), s.Height(iconSize), s.TextColor(t.Muted),
		ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Pose: true, Colors: true}),
		s.Dynamic(func() s.Attr {
			if open.Get() {
				return s.Attr{}
			}
			return s.Rotate(-90)
		}),
	)
	if !studio {
		ui.Icon(lane3glyphs.Get("chev-d", studio)).Style(iconStyle)
		return
	}
	box := ui.Box().Style(s.Of(
		s.Width(iconSize+2*halo), s.Height(iconSize+2*halo),
		s.Margin(topMargin, -halo, -halo, -halo), s.Padding(halo),
		s.Radius(t.RadiusPill), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent),
		s.Hover(s.Background(t.Row)), s.Pressed(s.Background(t.Press)),
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
	))
	box.Children(func() {
		ui.Icon(lane3glyphs.Get("chev-d", studio)).Style(iconStyle)
	})
}

// mark is upstream's Think: four 3.4px dots in a 2x2 grid inside 14px,
// positioned at +/-3.6px from the centre (designme.css:290-292). While
// running the group turns 180 degrees over 1.6s (designme.css:293-296).
func mark(t tokens.Theme, runningOf func() bool) {
	ui.Dynamic(func() {
		color := t.FG2
		st := s.Of(s.Width(14), s.Height(14), s.Position(s.Relative), s.NoShrink(true))
		if t.Style == tokens.Studio {
			color = t.FG // reasoning-trail.css:35
			st = s.Of(st, s.Margin(0, 1))
		}
		if runningOf() {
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
					s.Background(color),
				))
			}
		})
	})
}

func title(t tokens.Theme, p Props, runningOf func() bool, secondsOf func() int, studio bool) {
	weight := t.WeightRegular
	if studio {
		weight = t.WeightMedium // reasoning-trail.css:36
	}
	head := func() string {
		if p.Title != "" {
			return p.Title
		}
		if runningOf() {
			return "Reasoning"
		}
		secs := secondsOf()
		if secs < 1 {
			secs = 1
		}
		return "Reasoned for " + strconv.Itoa(secs) + "s"
	}
	titleStyle := s.Of(
		s.FontSize(13.5), s.FontWeight(s.Weight(weight)), s.TextColor(t.FG),
	)
	if studio {
		titleStyle = s.Of(titleStyle, s.NoShrink(true))
	} else {
		titleStyle = s.Of(titleStyle, s.Grow(1))
	}
	ui.Text(head).Style(tokens.Font(t, weight)).Style(titleStyle)
	if studio {
		ui.Text(func() string {
			if runningOf() {
				return strconv.Itoa(secondsOf()) + "s"
			}
			return ""
		}).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
			s.FontSize(13), s.TextColor(t.Muted), s.Grow(1),
		))
	} else {
		ui.Show(runningOf, func() {
			ui.Text(func() string { return strconv.Itoa(secondsOf()) + "s" }).
				Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
				s.FontSize(13), s.TextColor(t.Muted),
			))
		})
	}
}

func bodyStyle(t tokens.Theme, studio bool, view View) s.Attr {
	if studio {
		// reasoning-trail.css:44-45: 10px 16px, or 16px all round on sources.
		padding := s.Padding(10, 16)
		if view == ViewSources {
			padding = s.Padding(16)
		}
		return s.Of(padding, s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Line), s.Gap(0))
	}
	return s.Of(s.Padding(4, 12, 10, 12), s.Gap(0)) // reasoning-trail.css:11
}

// rowEnter is the shared dm-enter for a row at position i.
func rowEnter(t tokens.Theme, i int) s.Attr {
	entry := s.Of(s.Opacity(0), s.Y(6))
	if t.Style != tokens.Blueprint {
		entry = s.Of(entry, s.Blur(4))
	}
	return s.Enter(entry, ui.Animate(&ui.Transition{
		Animation: ui.Animation{
			Duration: motion.Animation(t, "slow").Duration, Ease: motion.Ease(t),
			Delay: time.Duration(i*50) * time.Millisecond,
		},
		Opacity: true, Pose: true,
	}))
}

// rowPadding is the .dm-rtr-li padding: 6px 0 6px 24px, Studio 28px.
func rowStyle(t tokens.Theme, studio bool, now bool) s.Attr {
	pad := float32(24)
	st := s.Of(s.Position(s.Relative), s.FontSize(13.5), s.TextColor(t.FG2))
	if studio {
		pad = 28
		st = s.Of(st, s.FixedLineHeight(20))
	}
	st = s.Of(st, s.Padding(6, 0, 6, pad))
	if now {
		st = s.Of(st, s.TextColor(t.FG))
	}
	return st
}

func markColumn(t tokens.Theme, studio bool, fn func()) {
	top := float32(7)
	if studio {
		top = 8
	}
	ui.Box().Style(s.Of(
		s.Position(s.Absolute), s.Left(0), s.Top(top),
		s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(t.Muted),
	)).Children(fn)
}

func dot(t tokens.Theme, color s.Color) {
	ui.Box().Style(s.Of(s.Width(6), s.Height(6), s.Radius(t.RadiusPill), s.Background(color)))
}

// plan is the rail-and-marks version of the step list.
func plan(t tokens.Theme, p Props, planOf func() []PlanStep, studio bool) {
	ui.For(planOf, func(st PlanStep) string { return st.Label }, func(step PlanStep) {
		steps := planOf()
		index := 0
		for i, s := range steps {
			if s.Label == step.Label && s.State == step.State {
				index = i
				break
			}
		}
		hasNext := index < len(steps)-1
		row := ui.Box().Style(s.Of(
			rowStyle(t, studio, step.State == StepNow),
			rowEnter(t, index),
		))
		row.Children(func() {
			if hasNext {
				planRail(t, studio, step.State == StepDone)
			}
			markColumn(t, studio, func() {
				stepMark(t, step.State, studio)
			})
			ui.Box().Style(s.Of(s.Gap(0))).Children(func() {
				ui.Text(step.Label).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(13.5)))
				detail := "Next"
				if step.State == StepDone {
					if step.Detail != "" {
						detail = step.Detail
					} else {
						detail = "Done"
					}
				} else if step.State == StepNow {
					detail = "Working"
				}
				d := s.Of(s.FontSize(12), s.TextColor(t.Muted))
				if studio {
					d = s.Of(d, s.FontSize(12), s.TextColor(t.Muted), s.FixedLineHeight(18))
				} else {
					d = s.Of(d, s.Margin(1, 0, 0, 0))
				}
				ui.Text(detail).Style(tokens.Font(t, t.WeightRegular)).Style(d)
			})
		})
	})
}

func planRail(t tokens.Theme, studio, done bool) {
	// reasoning-trail.css:14,50-53: 1px hairline, left 7.5, top 25, bottom
	// -6; Studio top 28, bottom -4, --dm-line with a --dm-line-strong fill.
	left, top, width := float32(7.5), float32(25), float32(1)
	bottom := float32(-6)
	if studio {
		top, bottom = 28, -4
	}
	base := s.Of(
		s.Position(s.Absolute), s.Left(left), s.Top(top), s.Bottom(bottom),
		s.Width(width), s.Background(t.Rail),
	)
	if studio {
		base = s.Of(
			s.Position(s.Absolute), s.Left(left), s.Top(top), s.Bottom(bottom),
			s.Width(width), s.Background(t.Line),
		)
	}
	ui.Box().Style(base)

	if studio && done {
		fill := s.Of(
			s.Position(s.Absolute), s.Left(left), s.Top(top), s.Bottom(bottom),
			s.Width(width), s.Background(t.LineStrong),
		)
		fill = s.Of(fill, s.Origin(0.5, 0), s.Enter(s.ScaleY(0)),
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: 440 * time.Millisecond, Ease: ui.CubicBezier(0.65, 0, 0.35, 1), Delay: 200 * time.Millisecond},
				Pose:      true,
			}))
		ui.Box().Style(fill)
	}
}

func stepMark(t tokens.Theme, state StepState, studio bool) {
	if studio {
		// reasoning-trail.css:57-60: a 16px disc; done green, now a
		// turning ring, next a hairline circle.
		switch state {
		case StepDone:
			ui.Box().Style(s.Of(
				s.Width(16), s.Height(16), s.Radius(t.RadiusPill),
				s.Background(t.OKMark), s.TextColor(t.Surface), s.Align(s.Center), s.Justify(s.Center),
				s.Enter(s.Opacity(0), s.Scale(0.5)),
				ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Opacity: true, Pose: true}),
			)).Children(func() {
				ui.Icon(lane3glyphs.Tick()).Style(s.Width(10), s.Height(10))
			})
		case StepNow:
			ui.Spinner().Style(s.Of(s.Width(16), s.Height(16), s.TextColor(t.FG))).Label("Working")
		default:
			ui.Box().Style(s.Of(s.Width(16), s.Height(16), s.Radius(t.RadiusPill), s.BorderWidth(1), s.BorderColor(t.LineStrong)))
		}
		return
	}
	switch state {
	case StepDone:
		ui.Icon(glyphs.Get("check", false)).Style(s.Of(s.Width(12), s.Height(12), s.TextColor(t.OK)))
	case StepNow:
		pulse(t)
	default:
		dot(t, t.Faint)
	}
}

// pulse is designme's .dm-pulse: a 6px dot with a soft ping ring every 1.8s.
func pulse(t tokens.Theme) {
	ui.Box().Style(s.Of(s.Position(s.Relative), s.Width(6), s.Height(6), s.Radius(t.RadiusPill), s.Background(t.Muted))).Children(func() {
		scale := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 1}, {At: 1440 * time.Millisecond, Value: 2.8}, {At: 1800 * time.Millisecond, Value: 2.8}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		opacity := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0.45}, {At: 1440 * time.Millisecond, Value: 0}, {At: 1800 * time.Millisecond, Value: 0}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		ui.Box().Style(s.Of(
			s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(6), s.Height(6),
			s.Radius(t.RadiusPill), s.Background(t.Muted),
			ui.LivePose(ui.AnimatedPose{Scale: scale}), ui.LiveOpacity(opacity),
		))
	})
}

func notes(t tokens.Theme, p Props, notesOf func() []string) {
	studio := t.Style == tokens.Studio
	list := notesOf()
	if len(list) == 0 {
		empty(t, "notes")
		return
	}
	for i, note := range list {
		n := note
		row := ui.Box().Style(s.Of(rowStyle(t, studio, false), rowEnter(t, i)))
		row.Children(func() {
			markColumn(t, studio, func() { dot(t, t.Faint) })
			ui.Text(n).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(13.5)))
		})
	}
}

func sources(t tokens.Theme, p Props, sourcesOf func() []TrailSource) {
	gap := float32(6) // reasoning-trail.css:19
	if t.Style == tokens.Studio {
		gap = 8 // reasoning-trail.css:72
	}
	list := sourcesOf()
	if len(list) == 0 {
		empty(t, "sources")
		return
	}
	ui.Row().Style(s.Of(s.Gap(gap), s.Wrap(true))).Children(func() {
		for _, src := range list {
			name := src.Label
			if src.Tip != "" {
				name = src.Tip
			}
			icon := "file"
			switch src.Kind {
			case "figma":
				icon = "frame"
			case "web":
				icon = "web"
			}
			ui.Row().Label(name).Style(s.Of(
				s.Gap(6), s.Height(26), s.Padding(0, 10, 0, 8), s.Radius(t.RadiusPill),
				s.Background(t.Surface), s.TextColor(t.FG), s.FontSize(12.5),
				ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
				s.Hover(s.Background(t.Row)),
			)).Children(func() {
				ui.Icon(lane3glyphs.Get(icon, t.Style == tokens.Studio)).Style(s.Of(s.Width(12), s.Height(12)))
				if src.Reading {
					ui.Text(src.Label).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5))
				} else {
					ui.Text(src.Label).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5))
				}
			})
		}
	})
}

func edits(t tokens.Theme, p Props, editsOf func() []Edit) {
	studio := t.Style == tokens.Studio
	list := editsOf()
	if len(list) == 0 {
		empty(t, "edits")
		return
	}
	for i, e := range list {
		edit := e
		last := i == len(list)-1
		wrapper := ui.Box().Style(s.Of(s.Gap(0), rowEnter(t, i)))
		wrapper.Children(func() {
			row := ui.Box().Style(rowStyle(t, studio, false))
			row.Children(func() {
				markColumn(t, studio, func() {
					if studio {
						ui.Icon(glyphs.Get("edit", true)).Style(s.Width(12), s.Height(12))
					} else {
						ui.Icon(glyphs.Get("edit", true)).Style(s.Width(12), s.Height(12), s.TextColor(t.Muted))
					}
				})
				ui.Box().Style(s.Of(s.Gap(0))).Children(func() {
					ui.Text(edit.File).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(13.5)))
					if edit.Detail != "" {
						d := s.Of(s.FontSize(12), s.TextColor(t.Muted))
						if studio {
							d = s.Of(d, s.FontSize(12), s.TextColor(t.Muted), s.FixedLineHeight(18))
						} else {
							d = s.Of(d, s.Margin(1, 0, 0, 0))
						}
						ui.Text(edit.Detail).Style(tokens.Font(t, t.WeightRegular)).Style(d)
					}
				})
			})

			radius := 10 * t.RK
			padding := s.Attr(s.Padding(8, 10))
			margin := s.Attr(s.Margin(4, 0, 8, 0))
			lineH := float32(1.65)
			if studio {
				radius = t.RadiusBox // reasoning-trail.css:74
				padding = s.Of(s.Padding(8, 12))
				lineH = 20
			}
			if last {
				margin = s.Margin(4, 0, 6, 0)
			}
			ui.Box().Style(s.Of(
				s.Background(t.Chip), s.Radius(radius), padding, margin,
				s.LineHeight(lineH), s.Font(t.Mono),
			)).Children(func() {
				for _, line := range edit.Removed {
					ui.Text(line).Style(s.Of(s.Font(t.Mono), s.FontSize(12), s.TextColor(t.Bad), s.Strikethrough(true)))
				}
				for _, line := range edit.Added {
					ui.Text(line).Style(s.Of(s.Font(t.Mono), s.FontSize(12), s.TextColor(t.OK)))
				}
			})
		})
	}
}

func empty(t tokens.Theme, what string) {
	studio := t.Style == tokens.Studio
	row := ui.Box().Style(s.Of(rowStyle(t, studio, false), rowEnter(t, 0)))
	row.Children(func() {
		markColumn(t, studio, func() { dot(t, t.Faint) })
		ui.Text("No "+what+" yet").Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(13.5), s.TextColor(t.Muted))
	})
}

func count(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + one + "s"
}

// foot is Studio's closing strip: reasoning-trail.css:76-81.
func foot(t tokens.Theme, p Props, planOf func() []PlanStep, sourcesOf func() []TrailSource, editsOf func() []Edit, runningOf func() bool) {
	ui.Show(func() bool {
		if runningOf() {
			return false
		}
		return len(planOf()) > 0 || len(sourcesOf()) > 0 || len(editsOf()) > 0
	}, func() {
		steps := planOf()
		doneN := 0
		for _, st := range steps {
			if st.State == StepDone {
				doneN++
			}
		}
		allDone := len(steps) > 0 && doneN == len(steps)
		left := ""
		if len(steps) > 0 {
			if allDone {
				left = "All " + count(len(steps), "step") + " done"
			} else {
				left = strconv.Itoa(doneN) + " of " + count(len(steps), "step") + " done"
			}
		}
		parts := []string{}
		if n := len(sourcesOf()); n > 0 {
			parts = append(parts, count(n, "source"))
		}
		if n := len(editsOf()); n > 0 {
			parts = append(parts, count(n, "edit"))
		}
		right := ""
		for i, part := range parts {
			if i > 0 {
				right += " · "
			}
			right += part
		}
		ui.Row().Style(s.Of(
			s.Gap(12), s.Align(s.Center), s.MinHeight(61), s.Padding(0, 16),
			s.Background(strip(t)), s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Line),
			s.FontSize(12.5), s.TextColor(t.FG2),
		)).Children(func() {
			if allDone {
				ui.Box().Style(s.Of(s.Width(16), s.Height(16), s.Radius(t.RadiusPill), s.Background(t.OKMark), s.TextColor(t.Surface), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
					ui.Icon(lane3glyphs.Tick()).Style(s.Width(10), s.Height(10))
				})
			}
			ui.Text(left).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5))
			ui.Box().Style(s.Grow(1))
			ui.Text(right).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5), s.TextColor(t.Muted), s.MaxLines(1))
		})
	})
}
