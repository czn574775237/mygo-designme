// Command webgallery renders the E0 components in a browser. It builds to
// WebAssembly with `mygo build -platform web`; the component view is the same
// galleryshots.Demo used by the native gallery, not a second implementation.
// Text comes from the browser and no display capture is involved.
package main

import (
	"log"

	"github.com/czn574775237/mygo-designme/internal/galleryshots"
	"github.com/czn574775237/mygo-designme/tokens"
	mygo "github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	ensureCanvasBackingStore()
	p := pageParams()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "mygo-designme — " + p.Component,
			Content: ui.View(view(p)),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// view fills the browser canvas with one component's settled demo state.
func view(p Params) func() {
	t := tokens.Resolve(p.resolvedStyle(), p.resolvedMode())
	return func() {
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Page),
			s.Font(t.Sans), s.FontSize(14), s.TextColor(t.FG),
			s.Align(s.Center), s.Justify(s.Center),
		)).Children(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.MaxWidth(560), s.Padding(24))).Children(func() {
				galleryshots.Demo(t, p.Component)
			})
		})
	}
}
