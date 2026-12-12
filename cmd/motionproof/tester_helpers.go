package main

import "github.com/egoist/mygo/ui"

// These helpers run on the tester's main thread, inside a frame event.
var lastTester *ui.Tester

func ttHover(label string) error { return lastTester.Hover(label) }

func ttClick(label string) error { return lastTester.Click(label) }

func ttPress(label string, down bool) {
	r, ok := lastTester.Find(label)
	if !ok {
		return
	}
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	if down {
		lastTester.Press(p, 0)
	} else {
		lastTester.Release(p)
	}
}
