package galleryshots

import (
	"github.com/czn574775237/mygo-designme/internal/catalog"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GalleryState is the gallery's signal-backed selection. It is exported so
// the web entry point can deep-link a component before the window opens.
type GalleryState struct {
	Category *ui.Signal[catalog.Category]
	Batch    *ui.Signal[int]
	Selected *ui.Signal[string]
	Style    *ui.Signal[tokens.Style]
	Mode     *ui.Signal[tokens.Mode]
}

// NewGalleryState returns the default gallery state, optionally opened on a
// component slug.
func NewGalleryState(component string) *GalleryState {
	st := &GalleryState{
		Category: ui.NewSignal(catalog.Conversation),
		Batch:    ui.NewSignal(0),
		Selected: ui.NewSignal(""),
		Style:    ui.NewSignal(tokens.Soft),
		Mode:     ui.NewSignal(tokens.Light),
	}
	if e, ok := catalog.Find(component); ok {
		st.Category.Set(e.Category)
		st.Selected.Set(e.Name)
	}
	return st
}

// View is the native gallery window's view: a category menu on the left, a
// batch of component cards in the middle, and one component at a time when
// selected.
func View() func() { return ViewState(NewGalleryState("")) }

// ViewState is View with caller-owned state. One keyed Dynamic rebuilds the
// gallery when the category, batch, selection, style or mode changes, so no
// region can keep a stale copy of the selection.
func ViewState(st *GalleryState) func() {
	return func() {
		ui.DynamicOn(func() galleryKey {
			cat := st.Category.Get()
			batch := st.Batch.Get()
			if batch < 0 {
				batch = 0
			}
			if group, _ := groupOf(cat); batch >= len(catalog.Batches(group.Entries)) {
				batch = max(0, len(catalog.Batches(group.Entries))-1)
			}
			return galleryKey{
				Category: cat,
				Batch:    batch,
				Selected: st.Selected.Get(),
				Style:    st.Style.Get(),
				Mode:     st.Mode.Get(),
			}
		}, func(k galleryKey) {
			draw(st, k)
		})
	}
}

type galleryKey struct {
	Category catalog.Category
	Batch    int
	Selected string
	Style    tokens.Style
	Mode     tokens.Mode
}

func groupOf(c catalog.Category) (catalog.Group, bool) {
	for _, g := range catalog.Groups() {
		if g.Category == c {
			return g, true
		}
	}
	return catalog.Group{}, false
}

func draw(st *GalleryState, k galleryKey) {
	t := tokens.Resolve(k.Style, k.Mode)
	group, ok := groupOf(k.Category)
	if !ok {
		groups := catalog.Groups()
		if len(groups) == 0 {
			return
		}
		group = groups[0]
	}
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.FontSize(14), s.Background(t.Page), s.Font(t.Sans), s.TextColor(t.FG))).Children(func() {
		header(st, t, k)
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))).Children(func() {
			sidebar(st, t, k, group)
			mainPane(st, t, k, group)
		})
	})
}

func header(st *GalleryState, t tokens.Theme, k galleryKey) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill), s.Height(56), s.Padding(0, 16), s.Gap(10),
		s.Align(s.Center), s.Background(t.Stage),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Line),
	)).Children(func() {
		ui.Text("mygo-designme").Style(s.Of(s.FontWeight(s.Weight(600)), s.TextColor(t.FG)))
		ui.Text(itoa(len(catalog.Entries())) + " components · " + itoa(len(catalog.Groups())) + " groups").
			Style(s.Of(s.FontSize(12), s.TextColor(t.Muted)))
		ui.Box().Style(s.Grow(1))
		ui.Text("Style").Style(s.Of(s.FontSize(12), s.TextColor(t.Muted)))
		for _, v := range []tokens.Style{tokens.Blueprint, tokens.Soft, tokens.Studio} {
			value := v
			ui.Button(value.String()).OnClick(func() { st.Style.Set(value) }).Style(pickerStyle(t, k.Style == value))
		}
		ui.Text("Theme").Style(s.Of(s.FontSize(12), s.TextColor(t.Muted)))
		for _, v := range []tokens.Mode{tokens.Light, tokens.Dark} {
			value := v
			ui.Button(value.String()).OnClick(func() { st.Mode.Set(value) }).Style(pickerStyle(t, k.Mode == value))
		}
	})
}

func sidebar(st *GalleryState, t tokens.Theme, k galleryKey, group catalog.Group) {
	ui.ScrollView().Style(s.Of(
		s.Width(248), s.Height(s.Fill), s.Padding(12), s.Gap(4),
		s.Background(t.Stage), s.BorderWidth(0, 1, 0, 0), s.BorderColor(t.Line),
	)).Children(func() {
		ui.Text("Components").Style(s.Of(s.FontSize(11), s.FontWeight(600), s.TextColor(t.Muted), s.Padding(6, 8)))
		for _, g := range catalog.Groups() {
			cat := g
			active := cat.Category == group.Category
			ui.ButtonBase().Label(cat.Label).OnClick(func() {
				st.Category.Set(cat.Category)
				st.Batch.Set(0)
				st.Selected.Set("")
			}).Style(s.Of(
				s.Width(s.Fill), s.Height(36), s.Padding(0, 10), s.Gap(8),
				s.Radius(t.RadiusSm), s.FontSize(13), s.TextColor(t.FG2),
				s.Background(s.Transparent), s.Justify(s.SpaceBetween),
				s.Hover(s.Background(t.Row)),
				s.When(active, s.Background(t.Accent), s.TextColor(t.OnAccent),
					s.Hover(s.Background(t.Accent), s.TextColor(t.OnAccent)),
					s.Pressed(s.Background(t.Accent))),
				ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
			)).Children(func() {
				ui.Text(cat.Label)
				count := t.Muted
				if active {
					count = t.OnAccent
				}
				ui.Text(itoa(len(cat.Entries))).Style(s.Of(s.FontSize(11), s.TextColor(count)))
			})
		}

		if len(group.Entries) == 0 {
			return
		}
		ui.Divider().Style(s.Of(s.Margin(10, 0), s.BorderColor(t.Line)))
		ui.Text(group.Label).Style(s.Of(s.FontSize(11), s.FontWeight(600), s.TextColor(t.Muted), s.Padding(6, 8)))
		for _, e := range group.Entries {
			entry := e
			active := entry.Name == k.Selected
			ui.ButtonBase().Label(entry.Name).OnClick(func() { st.Selected.Set(entry.Name) }).Style(s.Of(
				s.Width(s.Fill), s.Height(30), s.Padding(0, 10),
				s.Radius(t.RadiusSm), s.FontSize(12.5), s.TextColor(t.FG2),
				s.Background(s.Transparent), s.Justify(s.Start),
				s.Hover(s.Background(t.Row)),
				s.When(active, s.Background(t.Wash), s.TextColor(t.FG),
					s.Hover(s.Background(t.Wash), s.TextColor(t.FG))),
				ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
			)).Children(func() {
				ui.Text(entry.Name).Style(s.Of(s.FontSize(12.5), s.TextColor(t.FG2)))
			})
		}
	})
}

func mainPane(st *GalleryState, t tokens.Theme, k galleryKey, group catalog.Group) {
	batches := catalog.Batches(group.Entries)
	ui.Column().Style(s.Of(
		s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Background(t.Page),
	)).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(12, 20), s.Gap(8), s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Line))).Children(func() {
			ui.Text(group.Label).Style(s.Of(s.FontSize(14), s.FontWeight(s.Weight(600)), s.TextColor(t.FG)))
			ui.Text(itoa(len(group.Entries)) + " in this section").Style(s.Of(s.FontSize(12), s.TextColor(t.Muted)))
			ui.Box().Style(s.Grow(1))
			for i := range batches {
				index := i
				active := k.Batch == index && k.Selected == ""
				ui.Button("Batch " + itoa(i+1)).OnClick(func() {
					st.Batch.Set(index)
					st.Selected.Set("")
				}).Style(s.Of(
					s.Height(30), s.Padding(0, 12), s.Radius(t.RadiusPill), s.FontSize(12),
					s.TextColor(t.FG2), s.Background(s.Transparent), s.Hover(s.Background(t.Row)),
					s.When(active, s.Background(t.Accent), s.TextColor(t.OnAccent),
						s.Hover(s.Background(t.Accent), s.TextColor(t.OnAccent))),
					ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
				))
			}
		})

		if k.Selected != "" {
			single(st, t, k.Selected, group)
			return
		}
		grid(st, t, batches, k.Batch)
	})
}

func grid(st *GalleryState, t tokens.Theme, batches [][]catalog.Entry, batch int) {
	if batch < 0 || batch >= len(batches) {
		return
	}
	entries := batches[batch]
	// DynamicOn remakes this pane whole on every change, and a remake skips
	// the Enter pose: turn a signal over on the next frame so the cards ease
	// in from the new build itself.
	appear := ui.NewSignal(false)
	first := true
	ui.OnFrame(func(ui.Frame) bool {
		if first {
			first = false
			return true
		}
		appear.Set(true)
		return false
	})
	ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Padding(20))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(16), s.Wrap(true), s.Align(s.Start))).Children(func() {
			for _, e := range entries {
				entry := e
				card(t, entry, appear, func() { st.Selected.Set(entry.Name) })
			}
		})
	})
}

func card(t tokens.Theme, e catalog.Entry, appear *ui.Signal[bool], open func()) {
	const previewW, previewH = float32(320), float32(240)
	h := previewHeights[e.Name]
	if h <= 0 {
		h = 440
	}
	scale := previewH / h
	if w := previewW / 440; w < scale {
		scale = w
	}
	if scale > 0.70 {
		scale = 0.70
	}

	ui.Column().Style(s.Of(
		s.Width(360), s.Height(330), s.NoShrink(true), s.Background(t.Surface),
		s.Radius(t.RadiusLg), t.ShadowAttr(), s.Overflow(s.Clip),
		ui.Animate(motion.Transition(t, "out", ui.Transition{Pose: true, Opacity: true})),
		s.Dynamic(func() s.Attr {
			if appear.Get() {
				return s.Attr{}
			}
			return s.Of(s.Opacity(0), s.Y(10))
		}),
	)).Children(func() {
		ui.Row().Style(s.Of(
			s.Width(s.Fill), s.Height(42), s.Padding(0, 12), s.Gap(6), s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Line),
		)).Children(func() {
			ui.Text(e.Title).Style(s.Of(s.FontSize(12.5), s.FontWeight(s.Weight(600)), s.TextColor(t.FG), s.Grow(1), s.NoWrap(true), s.MaxLines(1)))
			ui.Button("Open").OnClick(open).Style(s.Of(
				s.Height(24), s.Padding(0, 9), s.Radius(t.RadiusPill), s.FontSize(11),
				s.Background(t.Wash), s.TextColor(t.FG2), s.Hover(s.Background(t.Row)),
			))
		})
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(10),
			s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
		)).Selectable().Children(func() {
			bh := h + 8
			ui.Box().Style(s.Of(s.Width(440*scale), s.Height(bh*scale))).Children(func() {
				// Cache rasterizes the demo at the preview's scale: glyphs
				// rasterize at a transform's scale (rasterscale), but an
				// icon's mask is made for the layout's size, so as it is it
				// would show a 0.7x mask stretched, soft.
				ui.Box().Style(s.Of(
					s.Width(440), s.Height(bh), s.NoShrink(true), s.Scale(scale),
					s.MarginLeft(-440*(1-scale)/2), s.MarginTop(-bh*(1-scale)/2),
				)).Cache().Children(func() {
					e.Demo(t)
				})
			})
		})
	})
}

func single(st *GalleryState, t tokens.Theme, name string, group catalog.Group) {
	entry, ok := catalog.Find(name)
	if !ok {
		return
	}
	// As the cards: the stage is remade by DynamicOn rather than entering,
	// so ease it in from a signal turned over on the next frame.
	appear := ui.NewSignal(false)
	first := true
	ui.OnFrame(func(ui.Frame) bool {
		if first {
			first = false
			return true
		}
		appear.Set(true)
		return false
	})
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(10, 20), s.Gap(10), s.Align(s.Center))).Children(func() {
			ui.Button("← " + group.Label).OnClick(func() { st.Selected.Set("") }).Style(s.Of(
				s.Height(30), s.Padding(0, 10), s.Radius(t.RadiusPill), s.FontSize(12),
				s.Background(s.Transparent), s.TextColor(t.Muted), s.Hover(s.Background(t.Row)),
			))
			ui.Text(entry.Title).Style(s.Of(s.FontSize(14), s.FontWeight(s.Weight(600)), s.TextColor(t.FG)))
			ui.Text(entry.Name).Style(s.Of(s.Font(t.Mono), s.FontSize(11), s.TextColor(t.Muted)))
			ui.Box().Style(s.Grow(1))
			ui.Button("Copy slug").OnClick(func() {
				ui.Current().Clipboard().SetText(entry.Name)
			}).Style(s.Of(
				s.Height(30), s.Padding(0, 12), s.Radius(t.RadiusPill), s.FontSize(12),
				s.Background(t.Wash), s.TextColor(t.FG2), s.Hover(s.Background(t.Row)),
			))
		})
		ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Padding(24))).Children(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Align(s.Center))).Children(func() {
				ui.Column().Style(s.Of(
					s.Width(stageWidth), s.Padding(28, 32),
					s.Background(t.Stage), s.BorderWidth(1), s.BorderColor(t.Line), s.Radius(t.RadiusLg),
					s.Gap(14),
					ui.Animate(motion.Transition(t, "out", ui.Transition{Pose: true, Opacity: true})),
					s.Dynamic(func() s.Attr {
						if appear.Get() {
							return s.Attr{}
						}
						return s.Of(s.Opacity(0), s.Y(10))
					}),
				)).Children(func() {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))).Children(func() {
						ui.Text("Live preview").Style(s.Of(s.FontSize(11), s.FontWeight(600), s.TextColor(t.Muted)))
						ui.Box().Style(s.Grow(1))
						ui.Text("actual size · drag over text to select").Style(s.Of(s.FontSize(11), s.TextColor(t.Faint)))
					})
					ui.Box().Style(s.Of(s.Width(s.Fill), s.Align(s.Center))).Selectable().Children(func() {
						ui.Box().Style(s.Of(s.Width(440))).Children(func() {
							entry.Demo(t)
						})
					})
				})
			})
			siblings(st, t, group.Entries, name)
		})
	})
}

func pickerStyle(t tokens.Theme, selected bool) s.Attr {
	return s.Of(
		s.Height(30), s.Padding(0, 11), s.Radius(t.RadiusPill),
		s.FontSize(12), s.TextColor(t.FG2),
		s.Background(s.Transparent), s.Hover(s.Background(t.Row)),
		s.When(selected, s.Background(t.Accent), s.TextColor(t.OnAccent),
			s.Hover(s.Background(t.Accent), s.TextColor(t.OnAccent))),
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
	)
}

// siblings lists the rest of the section as jump buttons, so the 1:1 stage has
// the real navigation a component page needs instead of an empty screen.
func siblings(st *GalleryState, t tokens.Theme, entries []catalog.Entry, current string) {
	if len(entries) < 2 {
		return
	}
	ui.Row().Style(s.Of(s.Width(stageWidth), s.Align(s.Center), s.Gap(6), s.MarginTop(14), s.Wrap(true))).Children(func() {
		ui.Text("In this section").Style(s.Of(s.FontSize(11.5), s.TextColor(t.Muted), s.MarginRight(4)))
		for _, e := range entries {
			if e.Name == current {
				continue
			}
			entry := e
			ui.Button(entry.Title).OnClick(func() { st.Selected.Set(entry.Name) }).Style(s.Of(
				s.Height(26), s.Padding(0, 10), s.Radius(t.RadiusPill), s.FontSize(11.5),
				s.Background(t.Wash), s.TextColor(t.FG2), s.Hover(s.Background(t.Row)),
			))
		}
	})
}

// stageWidth is the single-component stage: the demo's own 440px width plus the
// stage inset. Demos render at 1:1 — never transform-scaled, which would only
// enlarge an already-rasterised layout.
const stageWidth = 440 + 2*32

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
