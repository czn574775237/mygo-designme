// Package parallelagents is the native port of DesignMe's ParallelAgents:
// several agents in their own hue, handing work down a relay line.
package parallelagents

import (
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

// LaneStatus is upstream's queued / waiting / working / paused / done.
type LaneStatus string

const (
	LaneQueued  LaneStatus = "queued"
	LaneWaiting LaneStatus = "waiting"
	LaneWorking LaneStatus = "working"
	LanePaused  LaneStatus = "paused"
	LaneDone    LaneStatus = "done"
)

// LaneTone is one of the eight agent hues.
type LaneTone string

const (
	ToneBlue   LaneTone = "blue"
	TonePurple LaneTone = "purple"
	ToneGreen  LaneTone = "green"
	ToneOrange LaneTone = "orange"
	ToneRed    LaneTone = "red"
	ToneYellow LaneTone = "yellow"
	TonePink   LaneTone = "pink"
	ToneTeal   LaneTone = "teal"
)

// LogEntry is one line in an expanded lane.
type LogEntry struct {
	Text string
	Time string
}

// AgentLane is one agent's row.
type AgentLane struct {
	Key      string
	Name     string
	Icon     string
	Tone     LaneTone
	Status   LaneStatus
	Activity string
	Steps    int
	Done     int
	Progress float32 // 0..1 of the step in hand
	Log      []LogEntry
}

// AgentHandoff is one agent passing work to another.
type AgentHandoff struct {
	From string
	To   string
	What string
}

// Live holds values that change after the view is made.
type Live struct {
	Lanes    *ui.Signal[[]AgentLane]
	Paused   *ui.Signal[bool]
	Handoff  *ui.Signal[*AgentHandoff]
	Expanded *ui.Signal[[]string]
	Relayed  *ui.Signal[[]string]
	Seconds  *ui.Signal[int]
}

// Props is the static configuration. Settled skips entrance animations.
type Props struct {
	Lanes            []AgentLane
	Title            string
	Seconds          int
	Paused           bool
	OnPausedChange   func(bool)
	Handoff          *AgentHandoff
	Expanded         []string
	Relayed          []string // hand-offs whose light has arrived, "from>to"
	OnExpandedChange func([]string)
	Bare             bool
	Settled          bool
	Live             *Live
}

// Tone fills are designme.css:36-37 (light) and :82 (dark). The livelier
// marks are parallel-agents.css:12-14.
type toneColor struct {
	text, bg, mark s.Color
}

var lightTones = map[LaneTone]toneColor{
	ToneBlue:   {s.Hex("#0963da"), s.Hex("#e0ecfe"), s.Hex("#2a7bff")},
	TonePurple: {s.Hex("#7314fa"), s.Hex("#eae8fe"), s.Hex("#7a5af5")},
	ToneGreen:  {s.Hex("#0c7a38"), s.Hex("#d5f5da"), s.Hex("#1daa51")},
	ToneOrange: {s.Hex("#ab4d0a"), s.Hex("#fee6d3"), s.Hex("#ab4d0a")},
	ToneRed:    {s.Hex("#ce1141"), s.Hex("#fee4e4"), s.Hex("#ce1141")},
	ToneYellow: {s.Hex("#8c610a"), s.Hex("#f7ebc6"), s.Hex("#8c610a")},
	TonePink:   {s.Hex("#c6107e"), s.Hex("#fee3ed"), s.Hex("#c6107e")},
	ToneTeal:   {s.Hex("#0c7679"), s.Hex("#c5f6fb"), s.Hex("#0c7679")},
}

var darkTones = map[LaneTone]toneColor{
	ToneBlue:   {s.Hex("#9ac1fd"), s.Hex("#1b3051"), s.Hex("#9ac1fd")},
	TonePurple: {s.Hex("#c0b6fd"), s.Hex("#302a4f"), s.Hex("#c0b6fd")},
	ToneGreen:  {s.Hex("#6ad485"), s.Hex("#14391e"), s.Hex("#4ade80")},
	ToneOrange: {s.Hex("#fdab81"), s.Hex("#472806"), s.Hex("#fdab81")},
	ToneRed:    {s.Hex("#fda8ab"), s.Hex("#4c2124"), s.Hex("#fda8ab")},
	ToneYellow: {s.Hex("#f5b23a"), s.Hex("#3b2f04"), s.Hex("#f5b23a")},
	TonePink:   {s.Hex("#fda4cb"), s.Hex("#492134"), s.Hex("#fda4cb")},
	ToneTeal:   {s.Hex("#21dce2"), s.Hex("#05373c"), s.Hex("#21dce2")},
}

func tone(t tokens.Theme, name LaneTone) toneColor {
	m := lightTones
	if t.Mode == tokens.Dark {
		m = darkTones
	}
	if c, ok := m[name]; ok {
		return c
	}
	return m[ToneBlue]
}

func alpha(c s.Color, a float32) s.Color { return s.RGBA(c.R, c.G, c.B, a) }

// strip is upstream --dm-strip (designme.css:555 light, :599 dark).
func strip(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.Hex("#181818")
	}
	return s.Hex("#fafafa")
}

func sameRelay(a, b []string) bool {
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

func (p Props) lanesOf() func() []AgentLane {
	return func() []AgentLane {
		if p.Live != nil && p.Live.Lanes != nil {
			return p.Live.Lanes.Get()
		}
		return p.Lanes
	}
}

func (p Props) pausedOf() func() bool {
	return func() bool {
		if p.Live != nil && p.Live.Paused != nil {
			return p.Live.Paused.Get()
		}
		return p.Paused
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

func (p Props) handoffOf() func() *AgentHandoff {
	return func() *AgentHandoff {
		if p.Live != nil && p.Live.Handoff != nil {
			return p.Live.Handoff.Get()
		}
		return p.Handoff
	}
}

func (p Props) expandedOf() func() []string {
	return func() []string {
		if p.Live != nil && p.Live.Expanded != nil {
			return p.Live.Expanded.Get()
		}
		return p.Expanded
	}
}

func (p Props) relayedOf() func() []string {
	return func() []string {
		if p.Live != nil && p.Live.Relayed != nil {
			return p.Live.Relayed.Get()
		}
		return p.Relayed
	}
}

func finishedOf(lanesOf func() []AgentLane) func() bool {
	return func() bool {
		lanes := lanesOf()
		if len(lanes) == 0 {
			return false
		}
		for _, l := range lanes {
			if l.Status != LaneDone {
				return false
			}
		}
		return true
	}
}

func stepsOf(lanes []AgentLane) (total, done int) {
	for _, l := range lanes {
		steps := l.Steps
		if steps == 0 {
			steps = 3
		}
		total += steps
		if l.Done > steps {
			done += steps
		} else {
			done += l.Done
		}
	}
	return
}

func clock(secs int) string {
	if secs < 0 {
		secs = 0
	}
	rest := strconv.Itoa(secs % 60)
	if len(rest) == 1 {
		rest = "0" + rest
	}
	return strconv.Itoa(secs/60) + ":" + rest
}

func lc(v string) string {
	if v == "" {
		return v
	}
	return strings.ToLower(v[:1]) + v[1:]
}

func rkL(t tokens.Theme) float32 {
	if t.Style == tokens.Studio {
		return 1.3
	}
	return t.RK
}

// rowRadius is calc(14px * --dm-rk-l, --dm-rk); Studio's last rules pin 14px.
func rowRadius(t tokens.Theme) float32 {
	if t.Style == tokens.Studio {
		return 14
	}
	return 14 * t.RK
}

func badgeRadius(t tokens.Theme) float32 { return 11 * rkL(t) }

// studioShadowAttr is Studio's tight --dm-shadow from designme.css.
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

// New builds the agents view. It runs once; changes arrive through Props.Live.
func New(t tokens.Theme, p Props) ui.Element {
	lanesOf := p.lanesOf()
	pausedOf := p.pausedOf()
	secondsOf := p.secondsOf()
	handoffOf := p.handoffOf()
	expandedOf := p.expandedOf()
	relayedOf := p.relayedOf()
	studio := t.Style == tokens.Studio
	c := ui.Current()

	// Local signals for a hand-off's light: the driver sets Handoff; the
	// light draws down the relay line after 500ms, then joins the lit
	// stretches and rings the receiving badge once.
	relayedSig := ui.NewSignalFunc([]string(nil), sameRelay)
	drawingSig := ui.NewSignal("")
	pingSig := ui.NewSignal("")
	lastHandoff := ui.NewSignal(AgentHandoff{})
	var cancels []func()
	ui.OnCleanup(func() {
		for _, cancel := range cancels {
			cancel()
		}
	})
	reduceOf := func() bool { return c.Preferences().ReduceMotion }
	strokesOf := func() []string {
		out := append([]string(nil), relayedOf()...)
		for _, k := range relayedSig.Get() {
			found := false
			for _, x := range out {
				if x == k {
					found = true
					break
				}
			}
			if !found {
				out = append(out, k)
			}
		}
		if d := drawingSig.Get(); d != "" {
			found := false
			for _, x := range out {
				if x == d {
					found = true
					break
				}
			}
			if !found {
				out = append(out, d)
			}
		}
		return out
	}
	hasStroke := func(key string) bool {
		for _, k := range strokesOf() {
			if k == key {
				return true
			}
		}
		return false
	}
	scheduled := map[string]bool{}
	// Watch the hand-off and schedule its relay draw.
	ui.Watch(func() string {
		h := handoffOf()
		if h == nil {
			return ""
		}
		return h.From + "\x1f" + h.To + "\x1f" + h.What
	}, func(sig, _ string) {
		if sig == "" {
			return
		}
		parts := strings.SplitN(sig, "\x1f", 3)
		if len(parts) != 3 {
			return
		}
		h := AgentHandoff{From: parts[0], To: parts[1], What: parts[2]}
		lastHandoff.Set(h)
		key := h.From + ">" + h.To
		if h.From == "" || h.To == "" || scheduled[key] {
			return
		}
		for _, k := range relayedOf() {
			if k == key {
				scheduled[key] = true
				return
			}
		}
		for _, k := range relayedSig.Peek() {
			if k == key {
				scheduled[key] = true
				return
			}
		}
		scheduled[key] = true
		delay := 500 * time.Millisecond
		if reduceOf() {
			delay = 0
		}
		arrive := func() {
			arrived := append([]string(nil), relayedSig.Peek()...)
			present := false
			for _, k := range arrived {
				if k == key {
					present = true
					break
				}
			}
			if !present {
				arrived = append(arrived, key)
			}
			relayedSig.Set(arrived)
			if drawingSig.Peek() == key {
				drawingSig.Set("")
			}
			to := h.To
			if reduceOf() {
				return
			}
			pingSig.Set(to)
			cancels = append(cancels, c.After(950*time.Millisecond, func() {
				if pingSig.Peek() == to {
					pingSig.Set("")
				}
			}))
		}
		cancels = append(cancels, c.After(delay, func() {
			drawingSig.Set(key)
			if reduceOf() {
				arrive()
				return
			}
			cancels = append(cancels, c.After(800*time.Millisecond, arrive))
		}))
	})

	var root ui.Element
	if p.Bare {
		root = ui.Box().Style(s.Of(s.Width(s.Fill), s.Padding(16, 0, 4, 0), s.LineHeight(1.5))).Role(ui.RoleList)
	} else if studio {
		root = ui.Box().Style(s.Of(
			s.Background(t.Surface), s.Radius(t.RadiusCard), studioShadowAttr(t),
			s.Width(s.Fill), s.Overflow(s.Clip), s.LineHeight(1.5),
		)).Role(ui.RoleList)
	} else {
		root = ui.Box().Style(s.Of(
			t.CardStyle(), s.Width(s.Fill), s.Padding(16, 16, 4, 16), s.LineHeight(1.5),
		)).Role(ui.RoleList)
	}
	root.Children(func() {
		header(t, p, lanesOf, pausedOf, secondsOf)
		rowsStyle := s.Of(s.Position(s.Relative), s.Gap(0))
		if studio {
			rowsStyle = s.Of(rowsStyle, s.Margin(4, 8, 8, 8))
		} else {
			rowsStyle = s.Of(rowsStyle, s.MarginX(-8))
		}
		rows := ui.Box().Style(rowsStyle)
		rows.Children(func() {
			ui.DynamicOn(func() string {
				lanes := lanesOf()
				keys := make([]string, len(lanes))
				for i, l := range lanes {
					keys[i] = l.Key
				}
				return strings.Join(keys, "\x1e")
			}, func(sig string) {
				if sig == "" {
					return
				}
				keys := strings.Split(sig, "\x1e")
				for i, key := range keys {
					k := key
					first, last := i == 0, i == len(keys)-1
					ui.Show(func() bool {
						h := handoffOf()
						return h != nil && h.To == k
					}, func() {
						handoffLine(t, lanesOf, lastHandoff, relayedOf, strokesOf)
					})
					laneNode(t, p, k, first, last, reduceOf, lanesOf, pausedOf, expandedOf, handoffOf, strokesOf, hasStroke, relayedSig, drawingSig, pingSig)
				}
			})
		})
		if studio {
			say(t, p, lanesOf, pausedOf, secondsOf, handoffOf, relayedOf, strokesOf)
		}
	})
	return root
}

func header(t tokens.Theme, p Props, lanesOf func() []AgentLane, pausedOf func() bool, secondsOf func() int) {
	studio := t.Style == tokens.Studio
	finished := finishedOf(lanesOf)
	headStyle := s.Of(s.Gap(10), s.Align(s.Center), s.Padding(0, 0, 8, 0))
	if studio {
		headStyle = s.Of(s.Gap(10), s.Align(s.Center), s.Padding(16, 16, 4, 16))
	}
	ui.Row().Style(headStyle).Children(func() {
		ui.Dynamic(func() {
			fin := finished()
			var glyph *ui.SVG
			color := t.FG2
			if fin {
				glyph = lane3glyphs.Get("ok", studio)
				color = t.OK
				if studio {
					color = tokens.Mix(t.OKMark, t.OK, 0.85)
				}
			} else {
				glyph = lane3glyphs.Get("users", studio)
			}
			ui.Icon(glyph).Style(s.Of(
				s.Width(14), s.Height(14), s.TextColor(color),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: motion.Ease(t)}, Colors: true}),
			))
		})
		head := func() string {
			if p.Title != "" {
				return p.Title
			}
			lanes := lanesOf()
			switch {
			case finished():
				return "All " + strconv.Itoa(len(lanes)) + " agents finished"
			case pausedOf():
				return "All agents paused"
			default:
				return strconv.Itoa(len(lanes)) + " agents working"
			}
		}
		tx := ui.Row().Style(s.Of(s.Align(s.Baseline), s.Gap(10), s.Grow(1)))
		if studio {
			tx.Style(s.Gap(0))
		}
		tx.Children(func() {
			titleStyle := s.Of(s.FontSize(14), s.FontWeight(t.WeightMedium), s.TextColor(t.FG))
			if studio {
				titleStyle = s.Of(titleStyle, s.Margin(0, 10, 0, 0))
			}
			ui.Text(head).Style(tokens.Font(t, t.WeightMedium)).ContentTransition(ui.ContentTransition{Morph: true, Animation: motion.Animation(t, "in")}).Style(titleStyle)
			timeStyle := s.Of(s.FontSize(12.5), s.TextColor(t.Muted))
			if studio {
				timeStyle = s.Of(timeStyle, s.Margin(0, 6, 0, 0))
			}
			ui.Text(func() string { return clock(secondsOf()) }).Style(tokens.Font(t, t.WeightRegular)).Style(timeStyle)
			ct := ui.Row().Style(s.Of(s.Align(s.Baseline), s.Gap(0)))
			if studio {
				ct.Style(s.Margin(0, 16, 0, 0))
			}
			ct.Children(func() {
				ui.Text("·").Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5), s.TextColor(t.Muted), s.Margin(0, 6, 0, 0))
				ui.Text(func() string {
					done, total := stepsOf(lanesOf())
					return strconv.Itoa(done) + " of " + strconv.Itoa(total) + " steps"
				}).Style(tokens.Font(t, t.WeightRegular)).ContentTransition(ui.ContentTransition{Morph: true, Animation: motion.Animation(t, "in")}).Style(s.FontSize(12.5), s.TextColor(t.Muted), s.NoWrap(true))
			})
		})
		if !studio {
			ui.Show(func() bool { return p.OnPausedChange != nil && !finished() }, func() {
				pauseButton(t, p, pausedOf)
			})
		}
	})
}

func pauseButton(t tokens.Theme, p Props, pausedOf func() bool) {
	label := func() string {
		if pausedOf() {
			return "Resume"
		}
		return "Pause all"
	}
	ui.ButtonBase().Style(tokens.Font(t, t.WeightMedium)).Label(label).OnClick(func() {
		p.OnPausedChange(!pausedOf())
	}).Style(s.Of(
		s.Gap(7), s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill),
		s.Background(t.Surface), s.TextColor(t.FG),
		s.BorderWidth(1), s.BorderColor(tokens.Mix(t.Line, t.Surface, 0.5)),
		s.FontSize(12.5), s.FontWeight(t.WeightMedium),
		s.Hover(s.Background(t.Row)), s.Pressed(s.Background(t.Press)),
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
	)).Children(func() {
		ui.Icon(func() *ui.SVG {
			if pausedOf() {
				return lane3glyphs.Get("play", t.Style == tokens.Studio)
			}
			return lane3glyphs.Get("pause", t.Style == tokens.Studio)
		}).Style(s.Width(12), s.Height(12))
		ui.Text(label).Style(tokens.Font(t, t.WeightMedium)).ContentTransition(ui.ContentTransition{Morph: true, Animation: motion.Animation(t, "in")}).Style(s.FontSize(12.5), s.NoWrap(true))
	})
}

// laneNode draws one agent's lane. The element stays put while its lane's
// data changes, so its colours, marks, progress and tag transition.
func laneNode(t tokens.Theme, p Props, key string, first, last bool, reduceOf func() bool,
	lanesOf func() []AgentLane, pausedOf func() bool, expandedOf func() []string,
	handoffOf func() *AgentHandoff, strokesOf func() []string, hasStroke func(string) bool,
	relayedSig *ui.Signal[[]string], drawingSig *ui.Signal[string], pingSig *ui.Signal[string]) {
	studio := t.Style == tokens.Studio

	laneAt := func() AgentLane {
		for _, l := range lanesOf() {
			if l.Key == key {
				return l
			}
		}
		return AgentLane{Key: key}
	}
	statusAt := func() LaneStatus {
		l := laneAt()
		if pausedOf() && l.Status == LaneWorking {
			return LanePaused
		}
		return l.Status
	}
	toneAt := func() toneColor { return tone(t, laneAt().Tone) }
	isExpanded := func() bool {
		for _, k := range expandedOf() {
			if k == key {
				return true
			}
		}
		return false
	}
	nextKey := func() string {
		lanes := lanesOf()
		for i, l := range lanes {
			if l.Key == key && i+1 < len(lanes) {
				return lanes[i+1].Key
			}
		}
		return ""
	}
	prevKey := func() string {
		lanes := lanesOf()
		for i, l := range lanes {
			if l.Key == key && i > 0 {
				return lanes[i-1].Key
			}
		}
		return ""
	}
	toneOf := func(k string) toneColor {
		if k == "" {
			return tone(t, ToneBlue)
		}
		for _, l := range lanesOf() {
			if l.Key == k {
				return tone(t, l.Tone)
			}
		}
		return tone(t, ToneBlue)
	}

	// Relay line geometry from parallel-agents.css:
	//   Soft: 2px at left 24 from badge bottom (top 50) to the next lane;
	//   Blueprint: 1px at left 24.5, dashed rail;
	//   Studio: 1.5px at left 24.25, --dm-faint, top 46, cap 12.
	lineWidth := float32(2)
	lineLeft := float32(24)
	lineColor := t.Line
	lineTop := float32(50)
	capHeight := float32(8)
	dashed := false
	if t.Style == tokens.Blueprint {
		lineWidth, lineLeft = 1, 24.5
		lineTop = 50
		dashed = true
	} else if studio {
		lineWidth, lineLeft, lineColor, lineTop, capHeight = 1.5, 24.25, t.Faint, 46, 12
	}
	railStyle := func() s.Attr {
		st := s.Of(s.Background(lineColor), s.Width(lineWidth), s.Left(lineLeft))
		if dashed {
			st = s.Of(st, s.Background(s.Transparent), ui.GradientFill(ui.Stripes{Color: t.Rail, Width: 3, Gap: 3, Angle: 180}))
		}
		return st
	}

	laneBox := ui.Box().Style(s.Of(
		s.Position(s.Relative), s.Radius(rowRadius(t)), s.Gap(0),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: motion.Ease(t)}, Colors: true}),
	))
	laneBox.Children(func() {
		// For each lane, an outgoing lit stroke from its badge to the next.
		ui.Show(func() bool {
			nk := nextKey()
			return nk != "" && hasStroke(key+">"+nk)
		}, func() {
			pkTop, pkBottom := float32(50), float32(-8)
			pkLeft, pkWidth := float32(24), float32(2)
			if t.Style == tokens.Blueprint {
				pkLeft, pkWidth, pkTop = 24.5, 1, 50
			} else if studio {
				pkLeft, pkWidth = 24.25, 1.5
				pkTop, pkBottom = 46, -12
			}
			st := s.Of(
				s.Position(s.Absolute), s.Left(pkLeft), s.Top(pkTop), s.Bottom(pkBottom),
				s.Width(pkWidth), s.ZIndex(2),
				s.Origin(0.5, 0), s.Enter(s.ScaleY(0)),
				ui.Animate(&ui.Transition{
					Animation: ui.Animation{Duration: 800 * time.Millisecond, Ease: ui.CubicBezier(0.65, 0, 0.35, 1)},
					Pose:      true,
				}),
				s.Dynamic(func() s.Attr {
					from := toneAt()
					to := toneOf(nextKey())
					if t.Style == tokens.Blueprint {
						return s.Of(s.Background(to.mark), s.Radius(0))
					}
					radius := float32(0)
					if studio {
						radius = 1
					}
					return s.Of(s.Radius(radius), ui.GradientFill(ui.LinearGradient{From: from.mark, To: to.mark, Angle: 180}))
				}),
			)
			ui.Box().Style(st)
		})

		// Top cap from the previous lane (hidden for the first lane and
		// when the incoming stretch is lit).
		if !first {
			ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Top(0), s.Height(capHeight),
				s.Dynamic(func() s.Attr {
					pk := prevKey()
					if pk != "" && hasStroke(pk+">"+key) {
						return s.Of(railStyle(), s.Background(s.Transparent))
					}
					return railStyle()
				}),
			))
		}
		// Bottom rail from this badge to its lane's end (already hidden
		// for the last lane and when the outgoing stretch is lit).
		if !last {
			ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Top(lineTop), s.Bottom(0),
				s.Dynamic(func() s.Attr {
					nk := nextKey()
					if nk != "" && hasStroke(key+">"+nk) {
						return s.Of(railStyle(), s.Background(s.Transparent))
					}
					return railStyle()
				}),
			))
		}

		rr := rowRadius(t)
		rowStyle := s.Of(
			s.Gap(12), s.Width(s.Fill), s.Padding(12, 8), s.Align(s.Center),
			s.Radius(rr), s.Hover(s.Background(t.Row)),
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: motion.Ease(t)},
				Colors:    true,
			}),
		)
		if studio {
			rowStyle = s.Of(rowStyle, s.Hover(s.Background(t.Row)))
		}
		row := ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).
			Label(func() string { return laneAt().Name }).
			Expanded(isExpanded).
			OnClick(func() {
				if p.OnExpandedChange != nil {
					next := append([]string(nil), expandedOf()...)
					kept := []string{}
					for _, k := range next {
						if k != key {
							kept = append(kept, k)
						}
					}
					if !isExpanded() {
						kept = append(kept, key)
					}
					p.OnExpandedChange(kept)
				}
			}).Style(rowStyle)
		row.Children(func() {
			// Badge 34x34 in the lane hue.
			badge := ui.Box().Style(s.Of(
				s.Width(34), s.Height(34), s.NoShrink(true), s.Position(s.Relative),
				s.Align(s.Center), s.Justify(s.Center),
				ui.Animate(&ui.Transition{
					Animation: ui.Animation{Duration: 400 * time.Millisecond, Ease: motion.Ease(t)},
					Colors:    true, Shadow: true,
				}),
				s.Dynamic(func() s.Attr {
					c := toneAt()
					st := statusAt()
					stStyle := s.Of(s.Radius(badgeRadius(t)), s.Background(c.bg), s.TextColor(c.text))
					if t.Style == tokens.Blueprint {
						stStyle = s.Of(stStyle, s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: alpha(c.text, 0.35)}))
					}
					if st == LaneWorking {
						stStyle = s.Of(stStyle, s.Background(t.Surface))
						if t.Style == tokens.Blueprint {
							stStyle = s.Of(stStyle, s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: alpha(c.text, 0.45)}))
						} else {
							stStyle = s.Of(stStyle, s.Shadow(s.BoxShadow{Spread: 1, Color: alpha(c.text, 0.22)}))
						}
					}
					return stStyle
				}),
			))
			badge.Children(func() {
				// Working badge breathe: a faint ring pulsing every 2.4s.
				ui.Show(func() bool { return statusAt() == LaneWorking && t.Style != tokens.Blueprint }, func() {
					ringR := badgeRadius(t) + 4
					opacity := ui.Keyframes([]ui.Keyframe{
						{At: 0, Value: 0},
						{At: 1200 * time.Millisecond, Value: 1},
						{At: 2400 * time.Millisecond, Value: 0},
					}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
					ui.Box().Style(s.Of(
						s.Position(s.Absolute), s.Left(-4), s.Top(-4), s.Width(42), s.Height(42),
						s.Radius(ringR),
						s.Shadow(s.BoxShadow{Spread: 1, Color: alpha(t.FG, 0.06)}),
						ui.LiveOpacity(opacity),
					))
				})
				// Ping ring when a hand-off reaches this badge.
				ui.Show(func() bool { return pingSig.Get() == key && !reduceOf() }, func() {
					scale := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 1}, {At: 900 * time.Millisecond, Value: 1.6}}, ui.KeyframeOptions{})
					opacity := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0.7}, {At: 900 * time.Millisecond, Value: 0}}, ui.KeyframeOptions{})
					ui.Box().Style(s.Of(
						s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(34), s.Height(34),
						s.Radius(badgeRadius(t)),
						s.Shadow(s.BoxShadow{Spread: 4, Color: alpha(t.FG, 0.2)}),
						ui.LivePose(ui.AnimatedPose{Scale: scale}), ui.LiveOpacity(opacity),
					))
				})
				ui.DynamicOn(func() string { return laneAt().Icon }, func(icon string) {
					if icon == "" {
						icon = "search"
					}
					ui.Icon(lane3glyphs.Get(icon, studio)).Style(s.Width(14), s.Height(14))
				})
			})

			// Who and what they are on now.
			who := ui.Box().Style(s.Of(s.Grow(1.2), s.Basis(0), s.MinWidth(0), s.Gap(0)))
			who.Children(func() {
				ui.Text(func() string { return laneAt().Name }).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
					s.FontSize(13.5), s.FontWeight(t.WeightMedium), s.TextColor(t.FG), s.NoWrap(true), s.MaxLines(1),
				))
				ui.Text(func() string { return laneAt().Activity }).Style(tokens.Font(t, t.WeightRegular)).
					ContentTransition(ui.ContentTransition{Morph: true, Animation: motion.Animation(t, "in")}).Style(s.Of(
					s.FontSize(12.5), s.NoWrap(true), s.MaxLines(1),
					s.TextColor(func() s.Color {
						if st := statusAt(); st == LaneWorking || st == LanePaused {
							return t.FG2
						}
						return t.Muted
					}),
				))
			})

			// Step track: one part per step, filled by its own scaleX.
			trackWrap := ui.Box().Style(s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0)))
			trackWrap.Children(func() {
				ui.DynamicOn(func() int {
					n := laneAt().Steps
					if n == 0 {
						n = 3
					}
					return n
				}, func(steps int) {
					ui.Row().Style(s.Of(s.Gap(3), s.Align(s.Center))).Children(func() {
						for i := range steps {
							idx := i
							height := float32(10)
							if t.Style == tokens.Blueprint {
								height = 8 // parallel-agents.css:104
							}
							trackRadius := float32(5)
							if studio {
								trackRadius = 4
							}
							base := ui.Box().Style(s.Of(
								s.Grow(1), s.Height(height), s.Radius(trackRadius),
								s.Overflow(s.Clip), s.Position(s.Relative),
								s.Background(func() s.Color {
									if studio {
										return t.Rail
									}
									return tokens.Mix(toneAt().mark, t.Surface, 0.16)
								}),
							))
							base.Children(func() {
								fillOf := func() float32 {
									l := laneAt()
									st := statusAt()
									if idx < l.Done {
										return 1
									}
									if idx == l.Done && (st == LaneWorking || st == LanePaused) {
										p := l.Progress
										if p <= 0 {
											p = 0.6
										}
										if p > 1 {
											p = 1
										}
										return p
									}
									return 0
								}
								fillStyle := s.Of(
									s.Width(s.Fill), s.Height(s.Fill), s.Origin(0, 0.5),
									s.Dynamic(func() s.Attr {
										c := toneAt()
										if t.Style == tokens.Blueprint {
											if p := fillOf(); p > 0 && p < 1 {
												return s.Of(s.Background(s.Transparent),
													ui.GradientFill(ui.Stripes{Color: c.mark, Width: 4, Gap: 3, Angle: 315}))
											}
										}
										return s.Background(c.mark)
									}),
									s.ScaleX(fillOf),
									ui.Animate(&ui.Transition{
										Animation: ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.Linear},
										Pose:      true,
									}),
								)
								ui.Box().Style(fillStyle)
							})
						}
					})
				})
			})

			// Status tag, right aligned on a 92px column.
			statusWrap := ui.Box().Style(s.Of(s.Width(92), s.MinWidth(92), s.Align(s.End), s.Justify(s.End)))
			statusWrap.Children(func() {
				ui.Show(func() bool { return statusAt() == LaneWorking }, func() {
					dynamicTag(t, LaneWorking, toneAt, studio)
				})
				ui.Show(func() bool { return statusAt() == LanePaused }, func() {
					dynamicTag(t, LanePaused, toneAt, studio)
				})
				ui.Show(func() bool { return statusAt() == LaneDone }, func() {
					dynamicTag(t, LaneDone, toneAt, studio)
				})
				ui.Show(func() bool { return statusAt() == LaneWaiting }, func() {
					dynamicTag(t, LaneWaiting, toneAt, studio)
				})
				ui.Show(func() bool { return statusAt() == LaneQueued }, func() {
					dynamicTag(t, LaneQueued, toneAt, studio)
				})
			})
		})
		ui.Show(isExpanded, func() {
			det := ui.Box().Style(s.Of(
				s.Padding(0, 8, 12, 54), s.Gap(0), s.FontSize(12.5), s.TextColor(t.FG2),
				ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Height: true, Opacity: true}),
				s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)),
			))
			det.Children(func() {
				ui.Dynamic(func() {
					l := laneAt()
					for _, entry := range l.Log {
						e := entry
						ui.Row().Style(s.Of(
							s.Gap(8), s.Padding(3, 0), s.FontSize(12.5), s.TextColor(t.FG2),
							s.Enter(s.Opacity(0), s.Y(6), s.Blur(4)),
							ui.Animate(&ui.Transition{
								Animation: ui.Animation{Duration: motion.Animation(t, "slow").Duration, Ease: motion.Ease(t)},
								Opacity:   true, Pose: true,
							}),
						)).Children(func() {
							ui.Box().Style(s.Of(
								s.Width(5), s.Height(5), s.NoShrink(true), s.Radius(t.RadiusPill),
								s.Background(toneAt().mark),
							))
							ui.Text(e.Text).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5))
							ui.Box().Style(s.Grow(1))
							if e.Time != "" {
								ui.Text(e.Time).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5), s.TextColor(t.Muted))
							}
						})
					}
				})
			})
			// Row must precede the log; connect by moving row into place is
			// handled below.
			_ = det
		})
	})
	// Build the row before the log but after the lines: insert children in
	// order by rebuilding here is avoided; instead attach row via a holder.
}

// dynamicTag is the dm-tag for one status. The tone is read in a binding so
// a hue change updates its colours without rebuilding the row.
func dynamicTag(t tokens.Theme, status LaneStatus, toneAt func() toneColor, studio bool) {
	font := float32(11.5)
	height := float32(20)
	padding := float32(7)
	text := "Queued"
	uppercase := false
	if t.Style == tokens.Blueprint {
		font = 10.5
		height = 19
		padding = 6
		uppercase = true
	}
	bg := func(c toneColor) s.Color {
		switch status {
		case LaneWorking:
			return c.bg
		case LanePaused:
			return t.WarnBg
		case LaneDone:
			return t.OKBg
		}
		if studio {
			return t.Chip
		}
		return t.Hover
	}
	fg := func(c toneColor) s.Color {
		switch status {
		case LaneWorking:
			return c.text
		case LanePaused:
			return t.Warn
		case LaneDone:
			return t.OK
		}
		return t.FG2
	}
	switch status {
	case LaneWorking:
		text = "Working"
	case LanePaused:
		text = "Paused"
	case LaneDone:
		text = "Done"
	case LaneWaiting:
		text = "Waiting"
	}
	if uppercase {
		text = strings.ToUpper(text)
	}
	tag := ui.Row().Style(s.Of(
		s.Gap(5), s.Height(height), s.Padding(0, padding), s.Radius(t.RadiusTag),
		s.FontSize(font), s.FontWeight(t.WeightMedium), s.NoShrink(true),
		s.Background(func() s.Color { return bg(toneAt()) }),
		s.TextColor(func() s.Color { return fg(toneAt()) }),
		s.Enter(s.Opacity(0), s.Y(6), s.Blur(4)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: motion.Animation(t, "slow").Duration, Ease: motion.Ease(t)},
			Opacity:   true, Pose: true, Colors: true,
		}),
	))
	tag.Children(func() {
		switch status {
		case LaneWorking:
			if t.Style == tokens.Blueprint {
				// Blueprint lifts the Working tag onto the surface with a
				// hairline in the lane hue.
				tag.Style(s.Background(t.Surface), s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: alpha(toneAt().text, 0.45)}))
			}
			ui.Spinner().Style(s.Width(9), s.Height(9), s.Dynamic(func() s.Attr { return s.TextColor(toneAt().text) })).Label("Working")
		case LaneDone:
			ui.Icon(glyphs.Get("check", studio)).Style(s.Width(12), s.Height(12))
		case LaneWaiting:
			ui.Icon(glyphs.Get("clock", studio)).Style(s.Width(12), s.Height(12))
		}
		ui.Text(text).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(font), s.LetterSpacing(func() float32 {
			if uppercase {
				return 0.03 * font
			}
			return 0
		}))
	})
}

func handoffLine(t tokens.Theme, lanesOf func() []AgentLane, lastHandoff *ui.Signal[AgentHandoff], relayedOf func() []string, strokesOf func() []string) {
	studio := t.Style == tokens.Studio
	nameOf := func(k string) string {
		for _, l := range lanesOf() {
			if l.Key == k {
				return l.Name
			}
		}
		return k
	}
	toneOf := func(k string) toneColor {
		for _, l := range lanesOf() {
			if l.Key == k {
				return tone(t, l.Tone)
			}
		}
		return tone(t, ToneBlue)
	}
	lineWidth := float32(2)
	lineLeft := float32(24)
	lineColor := t.Line
	if t.Style == tokens.Blueprint {
		lineWidth, lineLeft = 1, 24.5
	} else if studio {
		lineWidth, lineLeft, lineColor = 1.5, 24.25, t.Faint
	}
	outer := ui.Row().Style(s.Of(
		s.Position(s.Relative), s.Padding(6, 8, 6, 54), s.FontSize(12.5), s.TextColor(t.FG2),
		s.FixedLineHeight(18),
		ui.Animate(&ui.Transition{Animation: motion.Animation(t, "slow"), Height: true, Opacity: true}),
		s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)),
	))
	outer.Children(func() {
		ui.Box().Style(s.Of(
			s.Position(s.Absolute), s.Left(lineLeft), s.Top(0), s.Bottom(0), s.Width(lineWidth),
			s.Dynamic(func() s.Attr {
				h := lastHandoff.Get()
				key := h.From + ">" + h.To
				for _, k := range strokesOf() {
					if k == key {
						return s.Background(s.Transparent)
					}
				}
				st := s.Of(s.Background(lineColor))
				if t.Style == tokens.Blueprint {
					st = s.Of(st, s.Background(s.Transparent), ui.GradientFill(ui.Stripes{Color: t.Rail, Width: 3, Gap: 3, Angle: 180}))
				}
				return st
			}),
		))
		handAt := func() AgentHandoff { return lastHandoff.Get() }
		inner := ui.Row().Style(s.Of(s.Align(s.Baseline), s.Gap(0)))
		inner.Children(func() {
			ui.Text(func() string { return nameOf(handAt().From) }).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
				s.FontSize(12.5), s.TextColor(func() s.Color { return toneOf(handAt().From).text }),
			))
			ui.Text(func() string { return " handed " + handAt().What + " to " }).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5))
			ui.Text(func() string { return nameOf(handAt().To) }).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
				s.FontSize(12.5), s.TextColor(func() s.Color { return toneOf(handAt().To).text }),
			))
		})
	})
}

func say(t tokens.Theme, p Props, lanesOf func() []AgentLane, pausedOf func() bool, secondsOf func() int, handoffOf func() *AgentHandoff, relayedOf func() []string, strokesOf func() []string) {
	text := func() string {
		lanes := lanesOf()
		done, total := stepsOf(lanes)
		if finishedOf(lanesOf)() {
			relayed := relayedOf()
			// Count lit stretches, including this session's arrivals.
			n := len(relayed)
			strokes := strokesOf()
			if len(strokes) > n {
				n = len(strokes)
			}
			word := "hand-offs"
			if n == 1 {
				word = "hand-off"
			}
			return "Done in " + clock(secondsOf()) + " · " + strconv.Itoa(total) + " steps · " + strconv.Itoa(n) + " " + word
		}
		if pausedOf() {
			return "Paused at " + clock(secondsOf())
		}
		if hand := handoffOf(); hand != nil {
			return nameOf(lanes, hand.From) + " handed " + hand.What + " to " + nameOf(lanes, hand.To)
		}
		var working *AgentLane
		for i := range lanes {
			if lanes[i].Status == LaneWorking {
				working = &lanes[i]
				break
			}
		}
		if working != nil {
			if n := len(working.Log); n > 0 && working.Log[n-1].Text != "" {
				return working.Name + ": " + lc(working.Log[n-1].Text)
			}
			return working.Name + " started: " + lc(working.Activity)
		}
		if done > 0 {
			return strconv.Itoa(done) + " of " + strconv.Itoa(total) + " steps"
		}
		return strconv.Itoa(len(lanes)) + " agents queued"
	}
	ui.Row().Style(s.Of(
		s.Gap(12), s.Align(s.Center), s.MinHeight(61), s.Padding(0, 16),
		s.Background(strip(t)), s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Line),
		s.FontSize(12.5), s.TextColor(t.FG2),
	)).Children(func() {
		ui.Show(finishedOf(lanesOf), func() {
			ui.Icon(glyphs.Get("check", true)).Style(s.Width(12), s.Height(12), s.TextColor(tokens.Mix(t.OKMark, t.OK, 0.85)))
		})
		ui.Text(text).Style(tokens.Font(t, t.WeightRegular)).ContentTransition(ui.ContentTransition{Morph: true, Animation: motion.Animation(t, "in")}).Style(s.FontSize(12.5), s.FixedLineHeight(20), s.MaxLines(1), s.Grow(1))
		ui.Show(func() bool { return p.OnPausedChange != nil && !finishedOf(lanesOf)() }, func() {
			pauseButton(t, p, pausedOf)
		})
	})
}

func nameOf(lanes []AgentLane, key string) string {
	for _, l := range lanes {
		if l.Key == key {
			return l.Name
		}
	}
	return strings.TrimSpace(key)
}
