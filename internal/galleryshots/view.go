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
	ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Padding(20))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(16), s.Wrap(true), s.Align(s.Start))).Children(func() {
			for _, e := range entries {
				entry := e
				card(t, entry, func() { st.Selected.Set(entry.Name) })
			}
		})
	})
}

func card(t tokens.Theme, e catalog.Entry, open func()) {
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
		s.Enter(s.Opacity(0), s.Y(10)),
		s.Exit(s.Opacity(0), s.Y(6)),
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
				ui.Box().Style(s.Of(
					s.Width(440), s.Height(bh), s.NoShrink(true), s.Scale(scale),
					s.MarginLeft(-440*(1-scale)/2), s.MarginTop(-bh*(1-scale)/2),
				)).Children(func() {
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
	sz := ui.Current().Size().Get()
	scale := fitScale(name, sz.Width, sz.Height)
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
			ui.Box().Style(s.Of(s.Width(s.Fill), s.MinHeight(620), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
				ui.Column().Style(s.Of(
					s.Width(s.Fill), s.MinHeight(620), s.Padding(28, 32),
					s.Background(t.Stage), s.BorderWidth(1), s.BorderColor(t.Line), s.Radius(t.RadiusLg),
					s.Gap(14),
					ui.Animate(motion.Transition(t, "out", ui.Transition{Pose: true, Opacity: true})),
					s.Enter(s.Opacity(0), s.Y(10)),
					s.Exit(s.Opacity(0), s.Y(6)),
				)).Children(func() {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))).Children(func() {
						ui.Text("Live preview").Style(s.Of(s.FontSize(11), s.FontWeight(600), s.TextColor(t.Muted)))
						ui.Box().Style(s.Grow(1))
						ui.Text("drag over text to select").Style(s.Of(s.FontSize(11), s.TextColor(t.Faint)))
					})
					ui.Box().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center))).Selectable().Children(func() {
						h := demoHeight(name) + 8
						ui.Box().Style(s.Of(s.Width(440*scale), s.Height(h*scale))).Children(func() {
							ui.Box().Style(s.Of(
								s.Width(440), s.Height(h), s.NoShrink(true), s.Scale(scale),
								s.MarginLeft(-440*(1-scale)/2), s.MarginTop(-h*(1-scale)/2),
							)).Children(func() {
								entry.Demo(t)
							})
						})
					})
				})
			})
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

// demoHeight is the settled demo's own height, used to fit the single-component
// preview stage to the window.
func demoHeight(name string) float32 {
	if h := previewHeights[name]; h > 0 {
		return h
	}
	return 440
}

// fitScale grows the selected demo to fill the preview stage. The sidebar and
// chrome are fixed, so the fit is computed from the window size.
func fitScale(name string, winW, winH float32) float32 {
	if winW <= 0 || winH <= 0 {
		return 1
	}
	const sidebar, scrollPad, stagePad = float32(248), float32(24), float32(32)
	const topChrome, stageChrome, safety = float32(161), float32(86), float32(12)
	availW := winW - sidebar - 2*scrollPad - 2*stagePad
	availH := winH - topChrome - 2*scrollPad - stageChrome - safety
	scale := availW / 440
	if h := availH / demoHeight(name); h < scale {
		scale = h
	}
	if scale > 2.5 {
		scale = 2.5
	}
	if scale < 0.6 {
		scale = 0.6
	}
	return scale
}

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
