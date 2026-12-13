// Package galleryshots holds the native gallery view and its offscreen
// 1440×900 screenshot exporter. No WebView or display capture is involved:
// ui.Render paints a frame in memory with MyGo's own text and raster stack.
package galleryshots

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/czn574775237/mygo-designme/internal/catalog"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Selection identifies one of the exported combinations.
type Selection struct {
	Component string
	Style     tokens.Style
	Mode      tokens.Mode
}

// Components are the registered component slugs, in gallery order.
var Components = func() []string {
	entries := catalog.Entries()
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Name
	}
	return out
}()

// Key is suitable for ui.DynamicOn: changing any field rebuilds the stage.
type Key struct {
	Component string
	Style     tokens.Style
	Mode      tokens.Mode
}

func (sel Selection) Key() Key {
	return Key{sel.Component, sel.Style, sel.Mode}
}

// Demo makes the settled state of one component. The copy matches the
// upstream demo pages at the moments used for the Playwright baselines.
func Demo(t tokens.Theme, component string) {
	e, ok := catalog.Find(component)
	if !ok {
		panic("galleryshots: unknown component " + component)
	}
	e.Demo(t)
}

// ShotView is the exact view rasterized for both the gallery stage and the
// exported PNGs: a 1440×900 page with the component centred in a 440px stage.
func ShotView(sel Selection) func() {
	t := tokens.Resolve(sel.Style, sel.Mode)
	return func() {
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Page),
			s.Font(t.Sans), s.FontSize(14), s.TextColor(t.FG),
			s.Align(s.Center), s.Justify(s.Center),
		)).Children(func() {
			ui.Box().Style(s.Of(s.Width(440), s.Align(s.Center))).Children(func() {
				Demo(t, sel.Component)
			})
		})
	}
}

// Render paints one 1440×900 frame offscreen.
func Render(sel Selection) *image.RGBA {
	return ui.Render(ShotView(sel), 1440, 900, 1)
}

// WriteShots exports all combinations under outDir, in
// <component>/<style>-<mode>.png form.
func WriteShots(outDir string) error {
	for _, name := range Components {
		if err := os.MkdirAll(filepath.Join(outDir, name), 0o755); err != nil {
			return err
		}
	}
	for _, style := range []tokens.Style{tokens.Blueprint, tokens.Soft, tokens.Studio} {
		for _, mode := range []tokens.Mode{tokens.Light, tokens.Dark} {
			for _, name := range Components {
				sel := Selection{Component: name, Style: style, Mode: mode}
				img := Render(sel)
				path := filepath.Join(outDir, name, fmt.Sprintf("%s-%s.png", style, mode))
				f, err := os.Create(path)
				if err != nil {
					return err
				}
				err = png.Encode(f, img)
				if cerr := f.Close(); err == nil {
					err = cerr
				}
				if err != nil {
					return fmt.Errorf("%s: %w", path, err)
				}
				fmt.Println("wrote", path)
			}
		}
	}
	return nil
}
