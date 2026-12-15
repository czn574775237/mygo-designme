// Package notifications is the native port of DesignMe's Notifications: an
// inbox where agent updates and mentions arrive, split by filter tabs.
package notifications

import (
	"fmt"
	"time"

	"github.com/czn574775237/mygo-designme/internal/glyphs"
	"github.com/czn574775237/mygo-designme/internal/lane1tokens"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Item is one line of the inbox. Subject is drawn in medium weight, Text in
// regular, and Time sits under them.
type Item struct {
	ID      string
	Kind    string
	Subject string
	Text    string
	Time    string
	// Icon names a glyph, shown on a tile in the tint of Tone.
	Icon string
	// Tone is ok, warn, bad, accent or neutral.
	Tone string
	// Avatar replaces the icon with a person's initials.
	AvatarInitials string
	AvatarColor    string
	Read           bool
}

// Filter is one underline tab.
type Filter struct {
	Value string
	Label string
}

// Live holds values that may change after the view is made.
type Live struct {
	Items  *ui.Signal[[]Item]
	Filter *ui.Signal[string]
}

// Props is the static configuration of the inbox.
type Props struct {
	Items           []Item
	Filters         []Filter
	Filter          string
	Title           string
	MarkAllLabel    string
	EmptyLabel      string
	EmptyDetail     string
	MarkUnreadLabel string
	OnItemsChange   func([]Item)
	OnOpen          func(Item)
	OnFilterChange  func(string)
	Live            *Live
}

// SameItems is a ui.Signal equality function for []Item.
func SameItems(a, b []Item) bool {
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

var defaultFilters = []Filter{{"all", "All"}, {"agent", "Agent"}, {"mention", "Mentions"}}

func (p Props) filters() []Filter {
	if len(p.Filters) > 0 {
		return p.Filters
	}
	return defaultFilters
}

func toneColors(t tokens.Theme, tone string) (s.Color, s.Color) {
	switch tone {
	case "ok":
		return t.OKBg, t.OK
	case "warn":
		return t.WarnBg, t.Warn
	case "bad":
		return t.BadBg, t.Bad
	case "accent":
		return t.AccentBG, t.AccentFG
	}
	return t.Chip, t.FG2
}

// softenedRadius is a radius scaled by --dm-rk-m (1.4 in Studio, --dm-rk
// otherwise); Blueprint squares everything.
func scaledRadius(t tokens.Theme, base float32) float32 {
	if t.Style == tokens.Blueprint {
		return 0
	}
	if t.Style == tokens.Studio {
		return base * 1.4
	}
	return base * t.RK
}

// New builds the inbox. It runs once; changes arrive through Props.Live.
func New(t tokens.Theme, p Props) ui.Element {
	if p.Title == "" {
		p.Title = "Inbox"
	}
	if p.MarkAllLabel == "" {
		p.MarkAllLabel = "Mark all read"
	}
	if p.EmptyLabel == "" {
		p.EmptyLabel = "Nothing here yet"
	}
	if p.EmptyDetail == "" {
		p.EmptyDetail = "New updates and mentions show up here"
	}
	if p.MarkUnreadLabel == "" {
		p.MarkUnreadLabel = "Mark as unread"
	}
	var filterSig *ui.Signal[string]
	var itemsSig *ui.Signal[[]Item]
	if p.Live != nil {
		filterSig, itemsSig = p.Live.Filter, p.Live.Items
	}
	if filterSig == nil {
		initial := p.Filter
		if initial == "" {
			initial = "all"
		}
		filterSig = ui.NewSignal(initial)
	}
	if itemsSig == nil {
		itemsSig = ui.NewSignalFunc(p.Items, SameItems)
	}
	studio := t.Style == tokens.Studio
	filters := p.filters()
	c := ui.Current()
	pending := ui.NewSignalFunc([]string(nil), func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	var timers []func()
	ui.OnCleanup(func() {
		for _, stop := range timers {
			stop()
		}
	})

	shownOf := func() []Item {
		cur := filterSig.Get()
		all := itemsSig.Get()
		if cur == "all" {
			return all
		}
		out := make([]Item, 0, len(all))
		for _, x := range all {
			if x.Kind == cur {
				out = append(out, x)
			}
		}
		return out
	}
	unreadOf := func() int {
		n := 0
		for _, x := range itemsSig.Get() {
			if !x.Read {
				n++
			}
		}
		return n
	}
	update := func(fn func([]Item)) {
		next := append([]Item(nil), itemsSig.Get()...)
		fn(next)
		itemsSig.Set(next)
		if p.OnItemsChange != nil {
			p.OnItemsChange(next)
		}
	}
	mark := func(id string, read bool) {
		update(func(list []Item) {
			for i := range list {
				if list[i].ID == id {
					list[i].Read = read
				}
			}
		})
	}
	markAll := func() {
		rows := make([]string, 0)
		for _, x := range shownOf() {
			if !x.Read {
				rows = append(rows, x.ID)
			}
		}
		update(func(list []Item) {
			for i := range list {
				list[i].Read = true
			}
		})
		// dots clear one row after another, 50ms apart, as upstream.
		pending.Set(append([]string(nil), rows...))
		for i, id := range rows {
			id := id
			timers = append(timers, c.After(time.Duration(i)*50*time.Millisecond, func() {
				next := make([]string, 0, len(pending.Peek()))
				for _, k := range pending.Peek() {
					if k != id {
						next = append(next, k)
					}
				}
				pending.Set(next)
			}))
		}
	}

	rowHover := tokens.Mix(t.FG, t.Surface, 0.05)

	root := ui.Box().Style(s.Of(
		t.CardStyle(), s.Width(s.Fill), s.Padding(t.Space4),
		tokens.Font(t, t.WeightRegular), s.FontSize(13), s.TextColor(t.FG),
	)).Role(ui.RoleRegion).Label("Notifications")
	root.Children(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(t.Space2))).Children(func() {
			// head: the bell, the title, the unread count and Mark all read
			head := s.Of(s.Align(s.Center), s.Gap(t.Space3), s.Margin(0, -t.Space4, 0, -t.Space4), s.Padding(0, t.Space4, t.Space4, t.Space4))
			if studio {
				head = s.Of(
					s.Align(s.Center), s.Gap(t.Space3), s.Margin(-t.Space4, -t.Space4, 0, -t.Space4),
					s.Padding(t.Space4, t.Space4, t.Space4, t.Space4), s.FixedLineHeight(20),
					s.Background(lane1tokens.Strip(t)), s.Radius(t.RadiusCard, t.RadiusCard, 0, 0),
				)
			} else {
				head = s.Of(head, s.FixedLineHeight(20))
			}
			ui.Row().Style(head).Children(func() {
				hi := s.Of(
					s.Width(30), s.Height(30), s.Radius(scaledRadius(t, 10)), s.Align(s.Center), s.Justify(s.Center),
					s.Background(t.Chip), s.TextColor(t.FG2), s.NoShrink(true),
				)
				if studio {
					hi = s.Of(hi, s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: t.Hair}))
				}
				ui.Box().Style(hi).Children(func() {
					ui.Icon(bellIcon(studio)).Style(s.Width(14), s.Height(14))
				})
				ui.Text(p.Title).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(14), s.TextColor(t.FG)))
				ui.Show(func() bool { return unreadOf() > 0 }, func() {
					ui.Text(func() string { return fmt.Sprintf("%d", unreadOf()) }).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
						s.MinWidth(20), s.Height(20), s.Padding(0, 6), s.MarginLeft(-t.Space1),
						s.Radius(notifRadius(t)), s.Background(t.Accent), s.TextColor(t.OnAccent),
						s.FontSize(11), s.Align(s.Center), s.Justify(s.Center),
						ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true})),
					)).Label(func() string { return fmt.Sprintf("%d unread", unreadOf()) })
				})
				ui.Box().Style(s.Grow(1))
				ui.ButtonBase().Style(tokens.Font(t, t.WeightMedium)).Label(p.MarkAllLabel).OnClick(markAll).Style(s.Of(
					s.Height(28), s.Padding(0, t.Space2), s.MarginRight(-t.Space2), s.Radius(notifRadius(t)), s.FontSize(12.5),
					s.Background(s.Transparent), s.TextColor(t.FG2),
					s.Hover(s.Background(t.Row), s.TextColor(t.FG)),
					ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
				)).Children(func() {
					ui.Text(p.MarkAllLabel).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(12.5), s.TextColor(t.FG2)))
				})
			})

			// underline filter tabs on a hairline that runs edge to edge
			filterBox := ui.Row().Style(s.Of(
				s.Position(s.Relative), s.Gap(t.Space4), s.Padding(0, t.Space4),
				s.Margin(-t.Space2, -t.Space4, t.Space2, -t.Space4),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(notifLine(t)),
				s.Align(s.Center),
			)).Role(ui.RoleTabList).Label("Filter")
			if studio {
				filterBox.Style(s.Background(lane1tokens.Strip(t)), s.BorderColor(t.Line))
			}
			tabs := make([]ui.Element, len(filters))
			filterBox.Children(func() {
				for i, f := range filters {
					f := f
					i := i
					selected := func() bool { return filterSig.Get() == f.Value }
					btn := ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label(f.Label).Role(ui.RoleTab).OnClick(func() {
						filterSig.Set(f.Value)
						if p.OnFilterChange != nil {
							p.OnFilterChange(f.Value)
						}
					})
					tabs[i] = btn
					btn.Style(s.Of(
						s.Position(s.Relative), s.Height(32), s.Padding(0), s.FontSize(13),
						s.Background(s.Transparent),
						s.TextColor(func() s.Color {
							if selected() {
								return t.FG
							}
							return t.Muted
						}),
						s.Hover(s.TextColor(t.FG)),
						ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
					))
					btn.OnKey(func(k ui.KeyEvent) bool {
						dir := 0
						if k.Key == ui.KeyRight {
							dir = 1
						} else if k.Key == ui.KeyLeft {
							dir = -1
						}
						if dir == 0 {
							return false
						}
						nextIdx := (i + dir + len(filters)) % len(filters)
						filterSig.Set(filters[nextIdx].Value)
						if p.OnFilterChange != nil {
							p.OnFilterChange(filters[nextIdx].Value)
						}
						tabs[nextIdx].Focus()
						return true
					})
					btn.Children(func() {
						ui.Text(f.Label).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
							s.FontSize(13),
							s.TextColor(func() s.Color {
								if selected() {
									return t.FG
								}
								return t.Muted
							}),
						))
						ui.Box().Style(s.Of(
							s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(-1), s.Height(2),
							s.Radius(2, 2, 0, 0),
							s.Background(func() s.Color {
								if selected() {
									return t.FG
								}
								return s.Transparent
							}),
							ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true})),
						))
					})
				}
			})

			// the list
			ui.Column().Style(s.Of(
				s.Margin(0, -t.Space2, -t.Space2, -t.Space2),
			)).Role(ui.RoleTabPanel).Label("Notifications").Children(func() {
				ui.Show(func() bool { return len(shownOf()) > 0 }, func() {
					ui.ForStore(func() []rowItem {
						cur := filterSig.Get()
						list := shownOf()
						out := make([]rowItem, len(list))
						for i, x := range list {
							out[i] = rowItem{Item: x, Index: i, Filter: cur}
						}
						return out
					}, func(x rowItem) string { return x.Filter + "|" + x.ID }, func(store *ui.Store[rowItem]) {
						row(t, store, p, pending, rowHover, mark)
					})
				}, func() {
					emptyState(t, p, studio)
				})
			})
		})
	})
	return root
}

func notifRadius(t tokens.Theme) float32 {
	if t.Style == tokens.Blueprint {
		return 0
	}
	return t.RadiusPill
}

func notifLine(t tokens.Theme) s.Color {
	return tokens.Mix(t.Line, t.Surface, 0.5)
}

type rowItem struct {
	Item
	Index  int
	Filter string
}

func row(t tokens.Theme, item *ui.Store[rowItem], p Props, pending *ui.Signal[[]string], hover s.Color, mark func(string, bool)) {
	studio := t.Style == tokens.Studio
	x := item.Peek()
	rowRadius := float32(0)
	if t.Style != tokens.Blueprint {
		rowRadius = t.RadiusCard - t.Space2
	}
	enterDur := motion.Animation(t, "slow")
	enterDur.Delay = time.Duration(x.Index) * 40 * time.Millisecond
	blur := float32(3)
	if studio {
		blur = 0
	}
	rowBox := ui.Row().Style(s.Of(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space3),
		s.Padding(t.Space2), s.Radius(rowRadius), s.Position(s.Relative),
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
		s.Hover(s.Background(hover)),
		ui.Animate(&ui.Transition{Animation: enterDur, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0), s.Y(6), s.Blur(blur)), s.Exit(s.Opacity(0), s.Y(-4)),
	)).Group()
	rowBox.Children(func() {
		ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label(func() string {
			cur := item.Get()
			return cur.Subject + " " + cur.Text
		}).OnClick(func() {
			cur := item.Peek()
			mark(cur.ID, true)
			if p.OnOpen != nil {
				y := cur.Item
				y.Read = true
				p.OnOpen(y)
			}
		}).Style(s.Of(
			s.Grow(1), s.MinWidth(0), s.Padding(0), s.Gap(t.Space3), s.Background(s.Transparent), s.Align(s.Center),
		)).Children(func() {
			tile(t, x.Item, studio)
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(0))).Children(func() {
				ui.Row().Style(s.Of(s.Wrap(true), s.GapX(4), s.GapY(0))).Children(func() {
					ui.Text(func() string { return item.Get().Subject }).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
						s.FontSize(13), s.FixedLineHeight(19), s.TextColor(t.FG),
					))
					ui.Show(func() bool { return item.Get().Text != "" }, func() {
						ui.Text(func() string { return item.Get().Text }).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
							s.FontSize(13), s.FixedLineHeight(19), s.TextColor(t.FG2),
						))
					})
				})
				ui.Text(func() string { return item.Get().Time }).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
					s.FontSize(11.5), s.FixedLineHeight(15), s.TextColor(t.Muted), s.PaddingTop(2),
				))
			})
		})

		// the unread dot and, on a read row, the hollow Mark as unread button
		// that takes its place under the pointer or with focus in the row.
		markerRadius := t.RadiusPill
		if t.Style == tokens.Blueprint {
			markerRadius = 0
		}
		showing := func() bool {
			cur := item.Get()
			if !cur.Read {
				return false
			}
			for _, id := range pending.Get() {
				if id == cur.ID {
					return false
				}
			}
			return true
		}
		ui.Box().Style(s.Of(s.Position(s.Relative), s.Width(7), s.Height(7), s.NoShrink(true))).Children(func() {
			ui.Box().Style(s.Of(
				s.Width(7), s.Height(7), s.Radius(markerRadius), s.Background(t.AccentMark),
				ui.Animate(&ui.Transition{
					Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: motion.Ease(t)},
					Opacity:   true, Pose: true,
				}),
				s.Opacity(func() float32 {
					if showing() {
						return 0
					}
					return 1
				}),
				s.Pose(func() s.Transform {
					if showing() {
						return s.Transform{Scale: 0.01}
					}
					return s.Transform{Scale: 1}
				}),
			))
			ui.Show(func() bool { return item.Get().Read }, func() {
				ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label(p.MarkUnreadLabel).OnClick(func() {
					mark(item.Peek().ID, false)
				}).Style(s.Of(
					s.Position(s.Absolute), s.Left(-8.5), s.Top(-8.5), s.Width(24), s.Height(24),
					s.Radius(notifRadius(t)), s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Transparent), s.Hover(s.Background(t.Hover)),
					s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)),
					ui.Animate(motion.Transition(t, "fast", ui.Transition{Opacity: true, Colors: true})),
				)).Children(func() {
					ui.Box().Style(s.Of(
						s.Width(7), s.Height(7), s.Radius(markerRadius),
						s.Shadow(s.BoxShadow{Inset: true, Spread: 1.5, Color: t.Muted}),
					))
				})
			})
		})
	})
}

func tile(t tokens.Theme, x Item, studio bool) {
	if x.AvatarInitials != "" {
		bg, ink := lane1tokens.AvatarInk(x.AvatarColor)
		radius := t.RadiusPill
		if t.Style == tokens.Blueprint {
			radius = 0
		}
		ui.Box().Style(s.Of(
			s.Width(30), s.Height(30), s.Radius(radius), s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.TextColor(ink), s.NoShrink(true),
		)).Children(func() {
			ui.Text(x.AvatarInitials).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(11), s.TextColor(ink)))
		})
		return
	}
	bg, ink := toneColors(t, x.Tone)
	ui.Box().Style(s.Of(
		s.Width(30), s.Height(30), s.Radius(scaledRadius(t, 10)), s.Align(s.Center), s.Justify(s.Center),
		s.Background(bg), s.TextColor(ink), s.NoShrink(true),
	)).Children(func() {
		name := x.Icon
		if name == "" {
			name = "bell"
		}
		ui.Icon(statusIcon(name, studio)).Style(s.Width(12), s.Height(12))
	})
}

func emptyState(t tokens.Theme, p Props, studio bool) {
	artRadius := scaledRadius(t, 10)
	lineBg := t.Chip
	if studio {
		artRadius = t.RadiusCard - t.Space4
	}
	ui.Column().Style(s.Of(s.Align(s.Center), s.Gap(t.Space1), s.Padding(t.Space6, t.Space4, t.Space4, t.Space4))).Children(func() {
		art := ui.Box().Style(s.Of(
			s.Width(136), s.Height(70), s.MarginBottom(t.Space4), s.Radius(artRadius),
			s.Background(t.Surface), s.Shadow(t.ShadowPops),
		)).Group()
		if t.Style == tokens.Blueprint {
			art.Style(s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: t.Line}))
		}
		art.Children(func() {
			ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Left(14), s.Top(14), s.Width(10), s.Height(10), s.Radius(5),
				s.Background(t.Chip),
				s.Shadow(s.BoxShadow{Y: 16, Color: t.Chip}, s.BoxShadow{Y: 32, Color: t.Row}),
			))
			ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Left(32), s.Top(16), s.Width(58), s.Height(6), s.Radius(3),
				s.Background(lineBg),
				s.Shadow(s.BoxShadow{Y: 16, Color: lineBg}, s.BoxShadow{Y: 32, Color: t.Row}),
			))
		})
		ui.Text(p.EmptyLabel).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
			s.FontSize(13.5), s.FixedLineHeight(18), s.TextColor(t.FG),
		))
		ui.Text(p.EmptyDetail).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
			s.FontSize(12.5), s.FixedLineHeight(19), s.TextColor(t.Muted), s.MaxWidth(290), s.Align(s.Center),
		))
	})
}

func actionRadius(t tokens.Theme) float32 {
	if t.Style == tokens.Blueprint {
		return 0
	}
	if t.Style == tokens.Studio {
		return t.RadiusSm
	}
	return t.RadiusPill
}

func bellIcon(studio bool) *ui.SVG {
	stroke := 1.6
	if studio {
		stroke = 1.5
	}
	return ui.MustParseSVG([]byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="%g" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6.5a4 4 0 0 1 8 0c0 3 1.3 4.5 1.3 4.5H2.7S4 9.5 4 6.5z"/><path d="M6.5 13.5a1.6 1.6 0 0 0 3 0"/></svg>`, stroke)))
}

func statusIcon(name string, studio bool) *ui.SVG {
	stroke := 1.5
	if studio {
		stroke = 1.4
	}
	switch name {
	case "check":
		return ui.MustParseSVG([]byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="%g" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="8" r="6"/><polyline points="5.2 8.2 7.2 10.2 10.9 6"/></svg>`, stroke)))
	case "alert":
		return ui.MustParseSVG([]byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="%g" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="8" r="6"/><path d="M8 4.8V9M8 11.2v.3"/></svg>`, stroke)))
	}
	return glyphs.Get(name, studio)
}
