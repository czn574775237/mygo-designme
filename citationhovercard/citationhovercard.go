// Package citationhovercard is the native port of DesignMe's
// CitationHoverCard: an answer with numbered citations, each showing the
// exact source passage on hover, focus or a tap.
package citationhovercard

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/czn574775237/mygo-designme/internal/lane1tokens"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Source is one numbered citation target.
type Source struct {
	// Mark is one or two letters on the source's coloured mark.
	Mark string
	// Color is the mark's fill.
	Color s.Color
	Site  string
	Title string
	// Quote is the passage the answer relies on.
	Quote string
	// Highlight is the part of Quote the answer relies on, drawn in the
	// accent's tint.
	Highlight string
	// Meta is the quiet line in the card's foot, like "Read 4 days ago".
	Meta string
	// Href is kept for parity; native views have no browser to open it in.
	Href string
}

// Live holds values that may change after the view is made. Open is the
// open source's index, or -1.
type Live struct {
	Open *ui.Signal[int]
}

// Props is the static configuration. New runs once.
type Props struct {
	Text         string
	Sources      []Source
	OpenLabel    string
	OnOpenSource func(Source, int)
	// Open opens a source's card from outside, or closes it with -1.
	// Nil means closed until a citation is hovered, focused or tapped.
	Open         *int
	OnOpenChange func(int)
	Live         *Live
}

var marker = regexp.MustCompile(`\[(\d+)\]`)

func alpha(c s.Color, a float32) s.Color { return s.RGBA(c.R, c.G, c.B, a) }

func markInk(c s.Color) s.Color {
	lum := 0.2126*float32(c.R)/255 + 0.7152*float32(c.G)/255 + 0.0722*float32(c.B)/255
	if lum > 0.55 {
		return s.RGBA(10, 10, 10, 0.92)
	}
	return s.RGBA(255, 255, 255, 1)
}

func ext() *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M6.5 3.5H3v9.5h9.5V9.5"/><path d="M8 8l5-5M9 3h4v4"/></svg>`))
}

func bpPick(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return alpha(t.AccentMark, 0.12)
	}
	return alpha(t.Accent, 0.32)
}

// chipRadius mirrors calc(6px * var(--dm-rk-s, var(--dm-rk))): Blueprint is
// square, Soft uses --dm-rk 1.7 and Studio --dm-rk-s 1.6.
func chipRadius(t tokens.Theme) float32 {
	switch t.Style {
	case tokens.Blueprint:
		return 0
	case tokens.Studio:
		return 6 * 1.6
	}
	return 6 * t.RK
}

// sel is --dm-sel: the accent tint behind a highlighted passage.
func sel(t tokens.Theme) s.Color {
	pct := float32(0.06)
	if t.Mode == tokens.Dark {
		pct = 0.09
	}
	if t.Style == tokens.Blueprint {
		pct = 0.07
		if t.Mode == tokens.Dark {
			pct = 0.10
		}
	}
	return alpha(t.Accent, pct)
}

// New builds the answer and its citation cards. It runs once; changes
// arrive through Props.Live.
func New(t tokens.Theme, p Props) ui.Element {
	if p.OpenLabel == "" {
		p.OpenLabel = "Open source"
	}
	initial := -1
	if p.Open != nil {
		initial = *p.Open
	}
	open := ui.NewSignal(initial)
	if p.Live != nil && p.Live.Open != nil {
		open = p.Live.Open
	}
	current := func() int {
		v := open.Get()
		if v < 0 || v >= len(p.Sources) {
			return -1
		}
		return v
	}

	studio := t.Style == tokens.Studio
	openBG := func() s.Color {
		if t.Style == tokens.Blueprint {
			return bpPick(t)
		}
		return t.AccentBG
	}
	popOpen := make([]*ui.Signal[bool], len(p.Sources))
	for i := range popOpen {
		popOpen[i] = ui.NewSignal(i == initial)
	}
	set := func(i int) {
		if open.Peek() == i {
			return
		}
		open.Set(i)
		for j, sig := range popOpen {
			sig.Set(j == i)
		}
		if p.OnOpenChange != nil {
			p.OnOpenChange(i)
		}
	}

	var hideCancel func()
	cancelHide := func() {
		if hideCancel != nil {
			hideCancel()
			hideCancel = nil
		}
	}
	hideSoon := func(i int) {
		cancelHide()
		c := ui.Current()
		if c == nil {
			if open.Peek() == i {
				set(-1)
			}
			return
		}
		hideCancel = c.After(140*time.Millisecond, func() {
			hideCancel = nil
			if open.Peek() == i {
				set(-1)
			}
		})
	}

	// Outside presses and Escape are handled by each card's popover; keep the
	// shared open index in step when one closes.
	for i := range popOpen {
		i := i
		ui.Watch(func() bool { return popOpen[i].Get() }, func(on, _ bool) {
			if !on && open.Peek() == i {
				open.Set(-1)
				if p.OnOpenChange != nil {
					p.OnOpenChange(-1)
				}
			}
		})
	}
	// External changes to the shared open signal open/close the matching card.
	ui.Watch(func() int { return current() }, func(i, prev int) {
		cancelHide()
		for j, sig := range popOpen {
			if sig.Peek() != (j == i) {
				sig.Set(j == i)
			}
		}
		_ = prev
	})

	anchors := make([]ui.Element, len(p.Sources))
	haveAnchor := make([]bool, len(p.Sources))

	citation := func(n int) ui.Element {
		i := n - 1
		b := ui.ButtonBase().Label("Source " + strconv.Itoa(n) + ": " + p.Sources[i].Title)
		b.OnClick(func() { set(i) })
		b.OnHover(func(in bool) {
			if in {
				cancelHide()
				set(i)
			} else {
				hideSoon(i)
			}
		})
		b.OnFocus(func(in bool) {
			if in {
				cancelHide()
				set(i)
			}
		})
		b.Style(s.Of(
			s.MinWidth(18), s.Height(18), s.Padding(0, 5), s.Margin(0, 1, 0, 3),
			s.Radius(chipRadius(t)), s.Background(t.Hover), s.TextColor(t.FG2),
			s.Font(t.Sans), s.FontWeight(t.WeightRegular), s.FontSize(11), s.FontFeatures("tnum"),
			s.Dynamic(func() s.Attr {
				if current() == i {
					return s.Of(s.Background(openBG()), s.TextColor(t.AccentFG))
				}
				return s.Attr{}
			}),
			s.Hover(s.Background(openBG()), s.TextColor(t.AccentFG)),
			s.Pressed(s.Background(t.Press)),
			ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		))
		b.Children(func() {
			ui.Text(strconv.Itoa(n)).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(11), s.FontFeatures("tnum"))
		})
		return b
	}

	outer := ui.Box().Style(s.Of(s.Width(s.Fill), s.Align(s.Center)))
	outer.Children(func() {
		root := ui.Box().Style(s.Of(s.Width(440), s.Gap(8), s.Align(s.Start)))
		root.Children(func() {
			paragraphs := strings.Split(p.Text, "\n\n")
			for _, par := range paragraphs {
				if par == "" {
					continue
				}
				row := ui.Box().Style(s.Of(
					s.Direction(s.Horizontal), s.Wrap(true), s.GapX(3.5), s.Width(s.Fill),
					s.Font(t.Sans), s.FontSize(14), s.LineHeight(1.8), s.TextColor(t.FG),
				))
				row.Children(func() {
					for _, tok := range strings.Fields(par) {
						word, cites, tail := parseWord(tok, len(p.Sources))
						if len(cites) == 0 {
							ui.Text(tok).Role(ui.RoleText).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
								s.FontSize(14), s.LineHeight(1.8), s.TextColor(t.FG),
							))
							continue
						}
						// The word can break before its citation, as inline boxes
						// do in the browser; the citation and trailing punctuation
						// stay together.
						if word != "" {
							ui.Text(word).Role(ui.RoleText).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
								s.FontSize(14), s.LineHeight(1.8), s.TextColor(t.FG),
							))
						}
						ui.Box().Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.NoWrap(true))).Children(func() {
							for _, n := range cites {
								b := citation(n)
								if n-1 >= 0 && n-1 < len(anchors) && !haveAnchor[n-1] {
									anchors[n-1] = b
									haveAnchor[n-1] = true
								}
							}
							if tail != "" {
								ui.Text(tail).Role(ui.RoleText).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
									s.FontSize(14), s.LineHeight(1.8), s.TextColor(t.FG),
								))
							}
						})
					}
				})
			}

			for i := range p.Sources {
				i := i
				if !haveAnchor[i] {
					continue
				}
				ui.PopoverBase(anchors[i], popOpen[i], func(panel ui.Element) {
					cardInto(t, p, i, panel, studio, hideSoon, cancelHide)
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6})
			}
		})
	})
	return outer
}

func cardInto(t tokens.Theme, p Props, i int, panel ui.Element, studio bool, hideSoon func(int), cancelHide func()) {
	src := p.Sources[i]
	panel.Role(ui.RoleDialog).Label("Source")
	panel.Style(t.CardStyle()).Style(s.Of(
		s.Width(290), s.Padding(t.Space4), s.Gap(0),
		ui.Animate(motion.Transition(t, "out", ui.Transition{Opacity: true, Pose: true, ScaleContent: true})),
		s.Enter(s.Opacity(0), s.Y(4), s.Scale(0.97)),
		s.Exit(s.Opacity(0), s.Y(2), s.Scale(0.98)),
	))
	if studio {
		panel.Style(s.Overflow(s.Clip))
	}
	panel.OnHover(func(in bool) {
		if in {
			cancelHide()
		} else {
			hideSoon(i)
		}
	})
	panel.Children(func() {
		header := ui.Box().Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(t.Space2)))
		header.Children(func() {
			mark := ui.Box().Style(s.Of(
				s.Width(20), s.Height(20), s.Radius(chipRadius(t)/1.5), s.Align(s.Center), s.Justify(s.Center),
				s.Font(t.Sans), s.FontWeight(t.WeightMedium), s.FontSize(9),
			))
			if studio {
				mark.Style(s.Of(s.Background(t.Chip), s.TextColor(t.FG2), s.Shadow(s.BoxShadow{Spread: 1, Color: t.Hair, Inset: true})))
			} else {
				mark.Style(s.Of(s.Background(src.Color), s.TextColor(markInk(src.Color))))
			}
			mark.Children(func() { ui.Text(src.Mark) })
			ui.Text(src.Site).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.Muted))
		})
		ui.Text(src.Title).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
			s.FontSize(13), s.TextColor(t.FG), s.MarginTop(t.Space2), s.MarginBottom(6),
		))
		quoteStyle := s.Of(
			s.Width(s.Fill), s.FontSize(12.5), s.LineHeight(1.55), s.TextColor(t.FG2),
			s.PaddingLeft(10), s.Shadow(s.BoxShadow{Inset: true, X: 2, Color: t.Faint}),
		)
		if src.Highlight != "" && strings.Contains(src.Quote, src.Highlight) {
			ui.RichText(func() {
				before, after, _ := strings.Cut(src.Quote, src.Highlight)
				if before != "" {
					ui.Text(before)
				}
				ui.Text(src.Highlight).Style(s.Of(
					s.Background(sel(t)), s.TextColor(t.AccentFG),
					s.Padding(0, 2), s.Radius(t.RadiusTiny),
				))
				if after != "" {
					ui.Text(after)
				}
			}).Style(tokens.Font(t, t.WeightRegular)).Style(quoteStyle)
		} else {
			ui.Text(src.Quote).Style(tokens.Font(t, t.WeightRegular)).Style(quoteStyle)
		}
		footStyle := s.Of(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.MarginTop(t.Space3), s.PaddingTop(t.Space4),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(alpha(t.Line, 0.5)),
			s.Font(t.Sans), s.FontSize(12),
		)
		if studio {
			footStyle = s.Of(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
				s.MarginTop(t.Space3), s.MarginLeft(-t.Space4), s.MarginRight(-t.Space4), s.MarginBottom(-t.Space4),
				s.Padding(t.Space4+5, t.Space4), s.Background(lane1tokens.Strip(t)),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Line),
				s.Font(t.Sans), s.FontSize(12), s.FixedLineHeight(18),
			)
		}
		foot := ui.Box().Style(footStyle)
		foot.Children(func() {
			ui.Text(src.Meta).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.Muted))
			link := ui.ButtonBase().Label(p.OpenLabel).Role(ui.RoleLink)
			link.OnClick(func() {
				if p.OnOpenSource != nil {
					p.OnOpenSource(src, i)
				}
			})
			link.Style(s.Of(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(t.Space1),
				s.Padding(0), s.Background(s.Transparent), s.TextColor(t.AccentFG),
				s.Font(t.Sans), s.FontWeight(t.WeightRegular), s.FontSize(12),
				s.Hover(s.Underline(true)),
				ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
			))
			link.Children(func() {
				ui.Text(p.OpenLabel).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(12), s.TextColor(t.AccentFG))
				ui.Icon(ext()).Style(s.Of(s.Width(12), s.Height(12), s.TextColor(t.AccentFG)))
			})
		})
	})
}

// parseWord splits a whitespace-free token into its word, the citations
// that point at a real source, and the punctuation after them.
func parseWord(tok string, sources int) (string, []int, string) {
	locs := marker.FindAllStringSubmatchIndex(tok, -1)
	if len(locs) == 0 {
		return tok, nil, ""
	}
	base, tail := "", ""
	cites := []int{}
	at := 0
	for _, loc := range locs {
		n, _ := strconv.Atoi(tok[loc[2]:loc[3]])
		if n < 1 || n > sources {
			continue
		}
		if len(cites) == 0 {
			base = tok[at:loc[0]]
		} else {
			tail += tok[at:loc[0]]
		}
		cites = append(cites, n)
		at = loc[1]
	}
	if len(cites) == 0 {
		return tok, nil, ""
	}
	tail += tok[at:]
	return base, cites, tail
}
