// Package delegationtree is the native port of DesignMe's DelegationTree:
// one orchestrator and the agents and steps it hands work to, with a
// rolled-up cost and token total for every branch.
package delegationtree

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/czn574775237/mygo-designme/internal/lane1tokens"
	"github.com/czn574775237/mygo-designme/internal/lane3glyphs"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Status is an agent's or a step's state, as upstream AgentNodeStatus.
type Status string

const (
	Queued  Status = "queued"
	Running Status = "running"
	Waiting Status = "waiting"
	Done    Status = "done"
	Failed  Status = "failed"
)

// Fix is the small button under a failed step, like "Use accent.500".
type Fix struct {
	Label   string
	OnClick func()
}

// Approval is the pair of buttons under a step that waits for a person.
type Approval struct {
	ApproveLabel string
	HoldLabel    string
	OnApprove    func()
	OnHold       func()
}

// Node is the orchestrator or one agent or step in the run. Cost and Tokens
// are what the node spent on its own; a branch adds everything under it.
type Node struct {
	ID       string
	Name     string
	Task     string
	Status   Status
	Color    string // "l", "m", "t", "p", "b" or a --dm-av-* suffix
	Icon     string // "spark", "globe", "palette", "edit", "cpu", "file", "file-text"
	App      string // a step that works in an app, e.g. "figma" or "slack"
	Cost     float64
	Tokens   int
	Seconds  int
	Rerouted bool
	Fix      *Fix
	Approval *Approval
	Children []Node
}

// Live holds values that may change after the view is made. A nil signal
// falls back to the matching static Props field. Live.Root should be made
// with ui.NewSignalFunc[Node](v, nil), since a Node holds callbacks and a
// slice.
type Live struct {
	Root      *ui.Signal[Node]
	Seconds   *ui.Signal[int]
	Selected  *ui.Signal[string]
	Collapsed *ui.Signal[[]string]
}

// Props is the static configuration of the tree.
type Props struct {
	Root              Node
	Title             string
	Status            string
	Seconds           int
	Collapsed         []string
	Selected          string
	OnCollapsedChange func([]string)
	OnSelectedChange  func(string)
	FormatCost        func(float64) string
	Variant           string // "panel" (default) or "bare"
	Slim              bool
	// Settled draws the running marks as still rings, for static captures.
	Settled bool
	Live    *Live
}

func (p Props) rootOf() Node {
	if p.Live != nil && p.Live.Root != nil {
		return p.Live.Root.Get()
	}
	return p.Root
}

func (p Props) rootPeek() Node {
	if p.Live != nil && p.Live.Root != nil {
		return p.Live.Root.Peek()
	}
	return p.Root
}

func (p Props) secondsOf() int {
	if p.Live != nil && p.Live.Seconds != nil {
		return p.Live.Seconds.Get()
	}
	return p.Seconds
}

func alpha(c s.Color, a float32) s.Color { return s.RGBA(c.R, c.G, c.B, a) }

func sameStrings(a, b []string) bool {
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

func contains(list []string, key string) bool {
	for _, k := range list {
		if k == key {
			return true
		}
	}
	return false
}

func sum(n Node) float64 {
	v := n.Cost
	for _, k := range n.Children {
		v += sum(k)
	}
	return v
}

func sumTokens(n Node) int {
	v := n.Tokens
	for _, k := range n.Children {
		v += sumTokens(k)
	}
	return v
}

func find(n Node, id string) (Node, bool) {
	if n.ID == id {
		return n, true
	}
	for _, k := range n.Children {
		if got, ok := find(k, id); ok {
			return got, true
		}
	}
	return Node{}, false
}

func fmtCost(v float64) string {
	return "$" + strconv.FormatFloat(v, 'f', 2, 64)
}

func tokensShort(v int) string {
	if v < 1000 {
		return strconv.Itoa(v)
	}
	d := float64(v) / 1000
	text := strconv.FormatFloat(d, 'f', 1, 64)
	text = strings.TrimSuffix(text, ".0")
	return text + "k"
}

func clock(secs int) string {
	if secs < 0 {
		secs = 0
	}
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}

var word = map[Status]string{
	Queued: "queued", Running: "running", Waiting: "needs you", Done: "done", Failed: "failed",
}

func kinds(k, lv int) string {
	if k == 1 {
		if lv > 0 {
			return "1 step"
		}
		return "1 agent"
	}
	if lv > 0 {
		return strconv.Itoa(k) + " steps"
	}
	return strconv.Itoa(k) + " agents"
}

func statusLine(root Node, given string) string {
	if given != "" {
		return given
	}
	running, failed := 0, 0
	waiting, finished, anyDone := false, root.Status == Done, false
	var walk func(Node, bool)
	walk = func(n Node, rootNode bool) {
		if !rootNode {
			if n.Status == Running {
				running++
			}
			if n.Status == Failed && !n.Rerouted {
				failed++
			}
			if n.Status == Waiting {
				waiting = true
			}
			if n.Status == Done {
				anyDone = true
			}
		}
		for _, k := range n.Children {
			walk(k, false)
		}
	}
	walk(root, true)
	switch {
	case finished:
		return "Done"
	case waiting:
		return "Needs you"
	case failed > 0 && running == 0:
		if failed == 1 {
			return "1 failed"
		}
		return strconv.Itoa(failed) + " failed"
	case running > 0:
		return strconv.Itoa(running) + " running"
	case anyDone:
		return "Wrapping up"
	}
	return "Starting"
}

func runState(root Node) Status {
	running, failed, waiting := false, false, false
	for _, k := range root.Children {
		var walk func(Node)
		walk = func(n Node) {
			if n.Status == Running {
				running = true
			}
			if n.Status == Failed && !n.Rerouted {
				failed = true
			}
			if n.Status == Waiting {
				waiting = true
			}
			for _, c := range n.Children {
				walk(c)
			}
		}
		walk(k)
	}
	switch {
	case root.Status == Done:
		return Done
	case waiting:
		return Waiting
	case failed && !running:
		return Failed
	}
	return Running
}

func (p Props) selectedValue(fallback *ui.Signal[string]) *ui.Signal[string] {
	if p.Live != nil && p.Live.Selected != nil {
		return p.Live.Selected
	}
	return fallback
}

func (p Props) collapsedValue(fallback *ui.Signal[[]string]) *ui.Signal[[]string] {
	if p.Live != nil && p.Live.Collapsed != nil {
		return p.Live.Collapsed
	}
	return fallback
}

func rkM(t tokens.Theme) float32 {
	if t.Style == tokens.Studio {
		return 1.4
	}
	return t.RK
}

func rkS(t tokens.Theme) float32 {
	if t.Style == tokens.Studio {
		return 1.6
	}
	return t.RK
}

func rowRadius(t tokens.Theme) float32    { return 8 * rkM(t) }
func avatarRadius(t tokens.Theme) float32 { return 6 * rkS(t) }
func toggleRadius(t tokens.Theme) float32 { return 4 * rkS(t) }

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

func hasAsk(n Node) bool {
	return (n.Status == Failed && n.Fix != nil && !n.Rerouted && n.Fix.Label != "") ||
		(n.Status == Waiting && n.Approval != nil)
}

func markRadiusFor(n Node, lv int) float32 {
	if lv == 0 {
		return 9
	}
	switch n.Status {
	case Done, Failed, Waiting:
		return 9
	}
	return 7
}

// layoutNode is one visible row for the connector drawing.
type layoutNode struct {
	n      Node
	lv     int
	cy     float32
	r      float32
	open   bool
	parent *layoutNode
	kids   []*layoutNode
}

func layoutTree(root Node, collapsed []string, askH float32) ([]*layoutNode, *layoutNode) {
	var nodes []*layoutNode
	var y float32
	var walk func(n Node, lv int, parent *layoutNode) *layoutNode
	walk = func(n Node, lv int, parent *layoutNode) *layoutNode {
		ln := &layoutNode{n: n, lv: lv, cy: y + 16, r: markRadiusFor(n, lv), parent: parent}
		nodes = append(nodes, ln)
		y += 32
		if hasAsk(n) {
			y += askH
		}
		ln.open = !contains(collapsed, n.ID) || len(n.Children) == 0
		if ln.open {
			for _, c := range n.Children {
				ln.kids = append(ln.kids, walk(c, lv+1, ln))
			}
		}
		return ln
	}
	rootLn := walk(root, 0, nil)
	return nodes, rootLn
}

// drawTreeLines paints the rails and branches under the rows: one SVG in
// upstream, drawn here with the same geometry (6px offset, 22px per level,
// 8px corner radius, miter cut in Blueprint).
func drawTreeLines(p *ui.Painter, r ui.Rect, t tokens.Theme, studio bool, nodes []*layoutNode, root *layoutNode) {
	if root == nil {
		return
	}
	R := float32(8)
	cut := t.Style == tokens.Blueprint
	if cut {
		R = 10
	}
	rail := t.Rail
	if studio {
		rail = t.Line
	}
	flow := tokens.Mix(t.AccentMark, t.Surface, 0.30)
	bad := tokens.Mix(t.BadMark, t.Surface, 0.70)
	if studio {
		bad = tokens.Mix(t.BadMark, t.Surface, 0.55)
	}
	w := float32(1.5)
	xOf := func(ln *layoutNode) float32 { return r.X + 15 + float32(ln.lv)*22 }
	yOf := func(ln *layoutNode) float32 { return r.Y + 4 + ln.cy }

	type seg struct {
		path  ui.Path
		color s.Color
	}
	var baseSegs, topSegs []seg

	for _, P := range nodes {
		if len(P.kids) == 0 || !P.open {
			continue
		}
		x0 := xOf(P)
		y0 := yOf(P) + P.r - 1
		end := y0
		reach := y0
		for _, k := range P.kids {
			by := yOf(k) - R
			if by > end {
				end = by
			}
			if k.n.Status != Queued && by > reach {
				reach = by
			}
		}
		if end-y0 > 2 {
			var path ui.Path
			path.MoveTo(x0, y0).LineTo(x0, end)
			if cut {
				path.Join(ui.MiterJoin)
			} else {
				path.Join(ui.RoundJoin)
			}
			baseSegs = append(baseSegs, seg{path: path, color: rail})
		}
		if reach-y0 > 2 {
			var path ui.Path
			path.MoveTo(x0, y0).LineTo(x0, reach)
			topSegs = append(topSegs, seg{path: path, color: flow})
		}
		for _, k := range P.kids {
			kby := yOf(k) - R
			var path ui.Path
			if cut {
				path.MoveTo(x0, kby-0.75).LineTo(x0, kby).LineTo(x0+R, yOf(k)).LineTo(xOf(k)-k.r+1, yOf(k))
				path.Join(ui.MiterJoin)
			} else {
				path.MoveTo(x0, kby).QuadTo(x0, yOf(k), x0+R, yOf(k)).LineTo(xOf(k)-k.r+1, yOf(k))
				path.Join(ui.RoundJoin)
			}
			col := rail
			if k.n.Status == Failed && !k.n.Rerouted {
				col = bad
			} else if k.n.Status != Queued && reach >= kby-0.5 {
				col = flow
			}
			topSegs = append(topSegs, seg{path: path, color: col})
		}
	}
	for _, sg := range baseSegs {
		sg.path.Cap(ui.RoundCap)
		p.StrokePath(&sg.path, w, sg.color)
	}
	for _, sg := range topSegs {
		sg.path.Cap(ui.RoundCap)
		p.StrokePath(&sg.path, w, sg.color)
	}
}

// New builds the tree. It runs once; changes arrive through Props.Live.
func New(t tokens.Theme, p Props) ui.Element {
	if p.Variant == "" {
		p.Variant = "panel"
	}
	bare := p.Variant == "bare"
	selected := ui.NewSignal(p.Selected)
	collapsed := ui.NewSignalFunc(append([]string(nil), p.Collapsed...), sameStrings)
	sel := p.selectedValue(selected)
	col := p.collapsedValue(collapsed)
	money := p.FormatCost
	if money == nil {
		money = fmtCost
	}
	studio := t.Style == tokens.Studio

	rootStyle := s.Of(
		s.Width(440), tokens.Font(t, t.WeightRegular),
		s.FontSize(13), s.LineHeight(1.4), s.TextColor(t.FG),
	)
	if bare {
		rootStyle = s.Of(s.Width(s.Fill), tokens.Font(t, t.WeightRegular), s.FontSize(13), s.LineHeight(1.4), s.TextColor(t.FG))
	} else if studio {
		rootStyle = s.Of(
			s.Width(440), tokens.Font(t, t.WeightRegular),
			s.Background(t.Surface), s.Radius(t.RadiusCard), studioShadowAttr(t),
			s.Overflow(s.Clip), s.Padding(8, 8, 0, 8),
			s.FontSize(13), s.LineHeight(1.4), s.TextColor(t.FG),
		)
	} else {
		rootStyle = s.Of(
			rootStyle, s.Background(t.Surface), s.Radius(t.RadiusCard),
			s.Shadow(t.ShadowPops[0], t.ShadowPops[1:]...),
			s.Padding(11, 16, 4, 16),
		)
	}
	root := ui.Box().Style(rootStyle)

	collapsedPeek := func() []string {
		if p.Live != nil && p.Live.Collapsed != nil {
			return p.Live.Collapsed.Peek()
		}
		return col.Peek()
	}

	root.Children(func() {
		if !p.Slim {
			header(t, p, money, studio)
		}
		ui.Dynamic(func() {
			rootNode := p.rootOf()
			if rootNode.ID == "" {
				return
			}
			treeStyle := s.Of(
				s.Position(s.Relative), s.Width(s.Fill), s.Padding(4, 0, 4, 0),
			)
			if !bare {
				treeStyle = s.Of(treeStyle, s.MarginX(-8))
			}
			treeEl := ui.Box().Style(treeStyle).Role(ui.RoleTree).Label("Agents")
			treeEl.Draw(func(painter *ui.Painter, r ui.Rect) {
				askH := float32(36)
				if studio {
					askH = 33
				}
				nodes, rootLn := layoutTree(p.rootPeek(), collapsedPeek(), askH)
				drawTreeLines(painter, r, t, studio, nodes, rootLn)
			})
			treeEl.Children(func() {
				ui.Dynamic(func() {
					_ = p.rootOf()
					_ = col.Get()
					treeEl.Repaint()
				})
				nodeView(t, p, rootNode, 0, sel, col, money)
			})
		})
		footer(t, p, sel, money, studio)
	})
	return root
}

func header(t tokens.Theme, p Props, money func(float64) string, studio bool) {
	dot := s.Dynamic(func() s.Attr {
		c := t.AccentMark
		switch runState(p.rootOf()) {
		case Done:
			c = t.OKMark
		case Failed:
			c = t.BadMark
		}
		return s.Background(c)
	})
	pad := s.Of(s.Padding(4, 0, 12, 0))
	if studio {
		pad = s.Of(s.Padding(8, 8, 12, 8))
	}
	ui.Row().Style(s.Of(
		s.Width(s.Fill), s.Align(s.Start), s.Gap(t.Space3), pad,
	)).Children(func() {
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(p.Title).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(14), s.FontWeight(t.WeightMedium), s.NoWrap(true), s.MaxLines(1)))
			ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(6), s.FontSize(12.5), s.TextColor(t.Muted), s.NoWrap(true))).Children(func() {
				ui.Box().Style(s.Of(s.Width(6), s.Height(6), s.NoShrink(true), s.Radius(t.RadiusPill), dot))
				ui.Text(func() string { return statusLine(p.rootOf(), p.Status) }).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5), s.TextColor(t.Muted))
				ui.Text("·").Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5), s.TextColor(t.Muted))
				ui.Text(func() string { return clock(p.secondsOf()) }).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12.5), s.TextColor(t.Muted))
			})
		})
		ui.Text(func() string { return money(sum(p.rootOf())) }).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(14), s.FontWeight(t.WeightMedium), s.TextColor(t.FG), s.NoShrink(true))
	})
}

// nodeView draws one row and, when its branch is open, the rows under it.
func nodeView(t tokens.Theme, p Props, n Node, lv int, sel *ui.Signal[string], col *ui.Signal[[]string], money func(float64) string) {
	ui.Dynamic(func() {
		open := !contains(col.Get(), n.ID)
		selected := sel.Get() == n.ID
		hasKids := len(n.Children) > 0
		studio := t.Style == tokens.Studio
		branchCost := n.Cost
		if hasKids {
			branchCost = sum(n)
		}

		rowStyle := s.Of(
			s.Width(s.Fill), s.MinHeight(32), s.Align(s.Center),
			s.Padding(0, 8, 0, 6+float32(lv)*22),
			s.Radius(rowRadius(t)), s.Position(s.Relative),
			s.Hover(s.Background(mixFG(t, 0.05))),
			ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		)
		if studio {
			rowStyle = s.Of(
				s.Width(s.Fill), s.MinHeight(32), s.Align(s.Center),
				s.Padding(0, 8, 0, 6+float32(lv)*22),
				s.Radius(rowRadius(t)), s.Position(s.Relative),
				s.Hover(s.Background(t.Row)),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: motion.Ease(t)}, Colors: true}),
			)
		}
		if selected {
			if studio {
				rowStyle = s.Of(rowStyle, s.Background(rowOn(t)))
			} else {
				rowStyle = s.Of(rowStyle, s.Background(mixFG(t, 0.05)),
					s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: tokens.Mix(t.Line, t.Surface, 0.5)}))
			}
		}

		ui.Box().Style(s.Of(s.Width(s.Fill))).Children(func() {
			row := ui.Row().Style(rowStyle).Focusable().Role(ui.RoleTreeItem).
				Label(n.Name + ", " + word[n.Status] + ", " + n.Task)
			if hasKids {
				row.Expanded(open)
			}
			row.OnClick(func() {
				sel.Set(n.ID)
				if p.OnSelectedChange != nil {
					p.OnSelectedChange(n.ID)
				}
			})
			row.Children(func() {
				mark(t, n, lv == 0, p.Settled)
				avatar(t, n, lv)
				w := ui.Row().Style(s.Of(
					s.Grow(1), s.MinWidth(0), s.Align(s.Baseline), s.Gap(t.Space2),
					s.Enter(s.Opacity(0), s.Y(8), s.Blur(3)),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 560 * time.Millisecond, Ease: motion.Ease(t)}, Opacity: true, Pose: true}),
				))
				w.Children(func() {
					tx := ui.Row().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Align(s.Baseline), s.Gap(t.Space2)))
					tx.Children(func() {
						nmStyle := s.Of(s.FontSize(13), s.FontWeight(t.WeightMedium), s.TextColor(t.FG), s.NoWrap(true), s.MaxLines(1), s.Shrink(0))
						if n.Status == Queued {
							nmStyle = s.Of(s.FontSize(13), s.FontWeight(t.WeightMedium), s.TextColor(t.FG2), s.NoWrap(true), s.MaxLines(1), s.Shrink(0))
						}
						ui.Text(n.Name).Style(tokens.Font(t, t.WeightMedium)).Style(nmStyle)
						if hasKids {
							ui.ButtonBase().Label("Toggle " + n.Name).Expanded(open).OnClick(func() {
								next := append([]string(nil), col.Peek()...)
								if contains(next, n.ID) {
									kept := next[:0]
									for _, k := range next {
										if k != n.ID {
											kept = append(kept, k)
										}
									}
									next = kept
								} else {
									next = append(next, n.ID)
								}
								col.Set(next)
								if p.OnCollapsedChange != nil {
									p.OnCollapsedChange(next)
								}
							}).Style(s.Of(
								s.Width(16), s.Height(16), s.Padding(0), s.Background(s.Transparent),
								s.BorderWidth(0), s.Radius(toggleRadius(t)), s.TextColor(t.Muted),
								s.Margin(0, 0, 0, -6), s.AlignSelf(s.Center),
								s.Hover(s.Background(mixFG(t, 0.09)), s.TextColor(t.FG)),
								ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
							)).Children(func() {
								rot := s.Attr{}
								if !open {
									rot = s.Rotate(-90)
								}
								ui.Icon(lane3glyphs.Get("chev-d", t.Style == tokens.Studio)).Style(s.Of(
									s.Width(12), s.Height(12), rot,
									ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 320 * time.Millisecond, Ease: motion.Ease(t)}, Pose: true}),
								))
							})
						}
						subColor := t.Muted
						if n.Rerouted {
							subColor = t.Muted
						} else {
							switch n.Status {
							case Waiting:
								subColor = t.AccentFG
							case Failed:
								subColor = t.Bad
							}
						}
						ui.Text(n.Task).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
							s.Grow(1), s.MinWidth(0),
							s.FontSize(12), s.TextColor(subColor), s.NoWrap(true), s.MaxLines(1),
						))
					})
					// Time and rolled-up cost on the right.
					if lv > 0 {
						q := ui.Row().Style(s.Of(s.Gap(4), s.FontSize(12), s.TextColor(t.Muted), s.NoWrap(true), s.Shrink(0)))
						q.Children(func() {
							if n.Seconds >= 1 {
								ui.Text(strconv.Itoa(n.Seconds)+"s ·").Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.Muted))
							}
							if !(n.Status == Queued && branchCost == 0) {
								costColor := t.FG2
								if n.Rerouted {
									costColor = t.Muted
								}
								ui.Text(money(branchCost)).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(costColor))
							}
						})
					}
				})
			})

			if n.Status == Failed && n.Fix != nil && !n.Rerouted && n.Fix.Label != "" {
				padB := float32(8)
				if studio {
					padB = 5
				}
				ui.Box().Style(s.Of(
					s.Padding(0, 8, padB, 6+float32(lv)*22+56),
					ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Height: true, Opacity: true}),
					s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)),
				)).Children(func() {
					ui.ButtonBase().Label(n.Fix.Label).OnClick(n.Fix.OnClick).Style(s.Of(
						s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill),
						s.Background(t.Surface), s.TextColor(t.FG),
						s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: tokens.Mix(t.Line, t.Surface, 0.5)}),
						s.FontSize(12.5), s.FontWeight(t.WeightMedium),
						s.Hover(s.Background(t.Row)),
					)).Children(func() {
						ui.Text(n.Fix.Label).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5))
					})
				})
			}
			if n.Status == Waiting && n.Approval != nil {
				padB := float32(8)
				if studio {
					padB = 5
				}
				ui.Row().Style(s.Of(
					s.Gap(8), s.Padding(0, 8, padB, 6+float32(lv)*22+56),
					ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Height: true, Opacity: true}),
					s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)),
				)).Children(func() {
					approve := n.Approval.ApproveLabel
					if approve == "" {
						approve = "Approve"
					}
					bg, fg := lane1tokens.Primary(t)
					hover := t.Accent2
					ui.ButtonBase().Label(approve).OnClick(n.Approval.OnApprove).Style(s.Of(
						s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill),
						s.Background(bg), s.TextColor(fg),
						s.FontSize(12.5), s.FontWeight(t.WeightMedium),
						s.Hover(s.Background(hover)),
					)).Children(func() {
						ui.Text(approve).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5))
					})
					if n.Approval.OnHold != nil {
						hold := n.Approval.HoldLabel
						if hold == "" {
							hold = "Hold"
						}
						ui.ButtonBase().Label(hold).OnClick(n.Approval.OnHold).Style(s.Of(
							s.Height(28), s.Padding(0, 11), s.Radius(t.RadiusPill),
							s.Background(t.Surface), s.TextColor(t.FG),
							s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: tokens.Mix(t.Line, t.Surface, 0.5)}),
							s.FontSize(12.5), s.FontWeight(t.WeightMedium),
							s.Hover(s.Background(t.Row)),
						)).Children(func() {
							ui.Text(hold).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5))
						})
					}
				})
			}

			if hasKids {
				ui.Show(open, func() {
					kids := ui.Box().Style(s.Of(
						s.Width(s.Fill), s.Gap(0),
						ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Height: true, Opacity: true}),
						s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)),
					))
					kids.Children(func() {
						for _, child := range n.Children {
							nodeView(t, p, child, lv+1, sel, col, money)
						}
					})
				})
			}
		})
	})
}

func mixFG(t tokens.Theme, a float32) s.Color {
	return s.RGBA(t.FG.R, t.FG.G, t.FG.B, a)
}

func rowOn(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.RGBA(255, 255, 255, 0.12)
	}
	return s.RGBA(0, 0, 0, 0.065)
}

func footer(t tokens.Theme, p Props, sel *ui.Signal[string], money func(float64) string, studio bool) {
	ui.Dynamic(func() {
		root := p.rootOf()
		picked := root
		level := 0
		if id := sel.Get(); id != "" {
			if n, ok, lv := findLevel(root, id, 0); ok {
				picked, level = n, lv
			}
		}
		pk := len(picked.Children)
		split := " · " + money(picked.Cost)
		if pk > 0 {
			amount := sum(picked) - picked.Cost
			split = " · its own " + money(picked.Cost) + " · " + kinds(pk, level) + " " + money(amount)
		}
		style := s.Of(
			s.Width(s.Fill), s.Padding(16, 0, 12, 0),
			s.Margin(4, 0, 0, 0),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(tokens.Mix(t.Line, t.Surface, 0.5)),
			s.FontSize(12), s.TextColor(t.Muted), s.LineHeight(18.0/12.0),
		)
		if studio {
			style = s.Of(
				s.Width(s.Fill), s.Padding(21, 16),
				s.Margin(7, -8, 0, -8),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Line),
				s.Background(stripColor(t)), s.Radius(0, 0, t.RadiusCard, t.RadiusCard),
				s.FontSize(12), s.TextColor(t.Muted), s.FixedLineHeight(18),
			)
		}
		ui.Box().Style(style).Children(func() {
			ui.RichText(func() {
				ui.Text(picked.Name).Style(tokens.Font(t, t.WeightMedium)).Style(s.TextColor(t.FG2))
				ui.Text(split).Style(tokens.Font(t, t.WeightRegular))
				ui.Text(" · " + tokensShort(sumTokens(picked)) + " tokens").Style(tokens.Font(t, t.WeightRegular))
			}).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.Muted))
		})
	})
}

func stripColor(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.Hex("#181818")
	}
	return s.Hex("#fafafa")
}

func findLevel(n Node, id string, lv int) (Node, bool, int) {
	if n.ID == id {
		return n, true, lv
	}
	for _, k := range n.Children {
		if got, ok, at := findLevel(k, id, lv+1); ok {
			return got, true, at
		}
	}
	return Node{}, false, 0
}

func mark(t tokens.Theme, n Node, root bool, settled bool) {
	box := ui.Box().Style(s.Of(
		s.Width(18), s.Height(18), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center), s.Radius(t.RadiusPill),
		s.TextColor(t.LineStrong),
	))
	ring := s.BoxShadow{Spread: 2, Color: t.Surface}

	switch {
	case root:
		if n.Status == Failed && !n.Rerouted {
			inner := ui.Box().Style(s.Of(
				s.Width(14), s.Height(14), s.Radius(t.RadiusPill),
				s.Background(t.BadMark), s.Shadow(ring), s.Align(s.Center), s.Justify(s.Center),
			))
			inner.Children(func() {
				ui.Icon(markGlyph(t, "x")).Style(s.Width(10), s.Height(10), s.TextColor(t.Surface))
			})
			return
		}
		ui.Box().Style(s.Of(
			s.Width(14), s.Height(14), s.Radius(t.RadiusPill),
			s.Background(t.AccentMark), s.Shadow(ring),
		))
	case n.Status == Running:
		if settled {
			ui.Box().Style(s.Of(s.Width(14), s.Height(14))).Draw(func(p *ui.Painter, r ui.Rect) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				rad := r.W / 2
				p.Fill(r, t.Surface, rad)
				var pale ui.Path
				pale.Circle(cx, cy, rad-1)
				p.FillPath(&pale, t.Surface)
				var full ui.Path
				full.Circle(cx, cy, rad-1)
				p.StrokePath(&full, 2, tokens.Mix(t.AccentMark, t.Surface, 0.22))
				// Top arc, as CSS border-top-color draws on a turning ring.
				var arc ui.Path
				const steps = 10
				for i := 0; i <= steps; i++ {
					a := (-150 + 120*float32(i)/steps) * math.Pi / 180
					x := cx + float32(math.Cos(float64(a)))*(rad-1)
					y := cy + float32(math.Sin(float64(a)))*(rad-1)
					if i == 0 {
						arc.MoveTo(x, y)
					} else {
						arc.LineTo(x, y)
					}
				}
				arc.Cap(ui.RoundCap)
				p.StrokePath(&arc, 2, t.AccentMark)
			})
		} else {
			box.Children(func() {
				ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(t.AccentMark)).Label("Running")
			})
		}
	case n.Status == Waiting:
		outer := ui.Box().Style(s.Of(
			s.Width(14), s.Height(14), s.Radius(t.RadiusPill),
			s.Background(t.AccentMark), s.Shadow(ring), s.Align(s.Center), s.Justify(s.Center),
		))
		outer.Children(func() {
			mid := ui.Box().Style(s.Of(
				s.Width(10.5), s.Height(10.5), s.Radius(t.RadiusPill),
				s.Background(t.Surface), s.Align(s.Center), s.Justify(s.Center),
			))
			mid.Children(func() {
				ui.Box().Style(s.Of(s.Width(6), s.Height(6), s.Radius(t.RadiusPill), s.Background(t.AccentMark)))
			})
		})
	case n.Status == Done:
		bg := t.OKMark
		box.Children(func() {
			inner := ui.Box().Style(s.Of(
				s.Width(14), s.Height(14), s.Radius(t.RadiusPill),
				s.Background(bg), s.Shadow(ring), s.Align(s.Center), s.Justify(s.Center),
			))
			inner.Children(func() {
				ui.Icon(markGlyph(t, "check")).Style(s.Width(10), s.Height(10), s.TextColor(t.Surface))
			})
		})
	case n.Status == Failed:
		bg := t.BadMark
		if n.Rerouted {
			bg = tokens.Mix(t.BadMark, t.Surface, 0.5)
		}
		box.Children(func() {
			inner := ui.Box().Style(s.Of(
				s.Width(14), s.Height(14), s.Radius(t.RadiusPill),
				s.Background(bg), s.Shadow(ring), s.Align(s.Center), s.Justify(s.Center),
			))
			inner.Children(func() {
				ui.Icon(markGlyph(t, "x")).Style(s.Width(10), s.Height(10), s.TextColor(t.Surface))
			})
		})
	default: // queued: a ring with a surface fill
		ui.Box().Style(s.Of(
			s.Width(14), s.Height(14), s.Radius(t.RadiusPill),
			s.Background(t.Surface),
			s.Shadow(s.BoxShadow{Inset: true, Spread: 1.75, Color: t.LineStrong}),
		))
	}
}

func avatar(t tokens.Theme, n Node, lv int) {
	var bg, ink s.Color
	app := false
	switch {
	case lv == 0:
		bg, ink = t.FG, t.Surface
	case n.Color != "":
		bg, ink = lane1tokens.AvatarInk(colorKey(n.Color))
	default:
		app = true
		bg, ink = t.Surface, t.FG
	}
	opacity := float32(1)
	if n.Rerouted {
		opacity = 0.5
	}
	box := ui.Box().Style(s.Of(
		s.Width(22), s.Height(22), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(avatarRadius(t)), s.Background(bg), s.TextColor(ink), s.Opacity(opacity),
		s.Enter(s.Opacity(0), s.Y(8), s.Blur(3)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 560 * time.Millisecond, Ease: motion.Ease(t)}, Opacity: true, Pose: true}),
	))
	if app {
		box.Style(s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: tokens.Mix(t.Rail, t.Surface, 0.5)}))
	}
	box.Children(func() {
		if n.App != "" {
			ui.Text(appInitial(n.App)).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(11), s.FontWeight(t.WeightMedium), s.TextColor(ink))
			return
		}
		name := n.Icon
		if name == "" {
			name = "spark"
			if lv > 0 {
				name = "cpu"
			}
		}
		ui.Icon(iconFor(name, t.Style == tokens.Studio)).Style(s.Width(12), s.Height(12))
	})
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

func appInitial(app string) string {
	if app == "" {
		return "•"
	}
	return strings.ToUpper(app[:1])
}
