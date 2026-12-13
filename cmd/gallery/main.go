// Command gallery is the native MyGo gallery for the ported DesignMe
// components. The same app builds for the desktop and for browsers
// (js/wasm); -shots exports 1440×900 offscreen PNGs instead of opening a
// window.
package main

import (
	"flag"
	"log"

	"github.com/czn574775237/mygo-designme/fonts"
	"github.com/czn574775237/mygo-designme/internal/galleryshots"
	mygo "github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	shots := flag.Bool("shots", false, "export offscreen 1440x900 screenshots and exit")
	out := flag.String("out", "shots", "directory for -shots output")
	component := flag.String("component", "", "open this component slug")
	flag.Parse()

	if err := fonts.Register(); err != nil {
		log.Fatal(err)
	}
	if *shots {
		if err := galleryshots.WriteShots(*out); err != nil {
			log.Fatal(err)
		}
		return
	}

	name := *component
	if name == "" {
		name = initialComponent()
	}
	ensureCanvasBackingStore()
	state := galleryshots.NewGalleryState(name)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "mygo-designme gallery",
			Width:   1440,
			Height:  900,
			Content: ui.View(galleryshots.ViewState(state)),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
