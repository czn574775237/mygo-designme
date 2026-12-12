// Command gallery is the native MyGo gallery for the E0 components. With
// -shots it exports 1440×900 offscreen PNGs instead of opening a window.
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

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "mygo-designme gallery",
			Width:   1440,
			Height:  900,
			Content: ui.View(galleryshots.View()),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
