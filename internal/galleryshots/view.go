package galleryshots

import (
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// View is the native gallery window's view. Signals drive the component,
// style and mode; ui.DynamicOn rebuilds only the stage when one changes.
func View() func() {
	component := ui.NewSignal(Components[0])
	style := ui.NewSignal(tokens.Soft)
	mode := ui.NewSignal(tokens.Light)
	themeOf := func() tokens.Theme { return tokens.Resolve(style.Get(), mode.Get()) }

	return func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.FontSize(14))).Children(func() {
			ui.Row().Style(s.Dynamic(func() s.Attr {
				t := themeOf()
				return s.Of(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.Align(s.Center), s.Background(t.Stage), s.Font(t.Sans))
			})).Children(func() {
				ui.Text("mygo-designme").Style(
					s.FontWeight(tokens.Resolve(tokens.Soft, tokens.Light).WeightSemibold),
					s.TextColor(func() s.Color { return themeOf().FG }),
				)
				ui.Box().Style(s.Grow(1))
				for _, name := range Components {
					n := name
					ui.Button(n).OnClick(func() { component.Set(n) }).Style(pickerStyle(themeOf, func() bool { return component.Get() == n }))
				}
				ui.Text("Style").Style(s.TextColor(func() s.Color { return themeOf().Muted }))
				for _, st := range []tokens.Style{tokens.Blueprint, tokens.Soft, tokens.Studio} {
					v := st
					ui.Button(v.String()).OnClick(func() { style.Set(v) }).Style(pickerStyle(themeOf, func() bool { return style.Get() == v }))
				}
				ui.Text("Theme").Style(s.TextColor(func() s.Color { return themeOf().Muted }))
				for _, m := range []tokens.Mode{tokens.Light, tokens.Dark} {
					v := m
					ui.Button(v.String()).OnClick(func() { mode.Set(v) }).Style(pickerStyle(themeOf, func() bool { return mode.Get() == v }))
				}
			})

			ui.Box().Style(s.Of(
				s.Width(s.Fill), s.Grow(1),
				s.Dynamic(func() s.Attr { return s.Background(themeOf().Page) }),
			)).Children(func() {
				ui.DynamicOn(func() Key {
					return Key{component.Get(), style.Get(), mode.Get()}
				}, func(k Key) {
					ShotView(Selection{Component: k.Component, Style: k.Style, Mode: k.Mode})()
				})
			})
		})
	}
}

func pickerStyle(themeOf func() tokens.Theme, selected func() bool) s.Attr {
	return s.Dynamic(func() s.Attr {
		t := themeOf()
		return s.Of(
			s.Height(32), s.Padding(0, 12), s.Radius(t.RadiusPill),
			s.FontSize(13), s.TextColor(t.FG2),
			s.Background(s.Transparent), s.Hover(s.Background(t.Row)),
			s.When(selected(), s.Background(t.Accent), s.TextColor(t.OnAccent)),
		)
	})
}
