// Package lane3glyphs holds the extra locally drawn icons used by the lane-3
// components. No third-party icon set or DesignMe brand artwork is embedded;
// each path is a neutral stand-in, sized and weighted to its upstream icon.
package lane3glyphs

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

var paths = map[string]string{
	"copy":       `<rect x="5" y="5" width="8" height="9" rx="1"/><path d="M3 11V3h7"/>`,
	"up-thumb":   `<path d="M5.5 13.5V7l3.2-5 1 .5-.7 4H13a1.5 1.5 0 0 1 1.5 1.7l-.8 4.5a1.7 1.7 0 0 1-1.7 1.3H5.5z"/><rect x="2" y="7" width="3.5" height="6.5" rx="1"/>`,
	"down-thumb": `<path d="M10.5 2.5V9L7.3 14l-1-.5.7-4H3a1.5 1.5 0 0 1-1.5-1.7l.8-4.5A1.7 1.7 0 0 1 3.8 2h6.7z"/><rect x="10.5" y="9" width="3.5" height="6.5" rx="1"/>`,
	"chev-r":     `<polyline points="6 3.5 10.5 8 6 12.5"/>`,
	"chev-d":     `<polyline points="3.5 6 8 10.5 12.5 6"/>`,
	"eye":        `<path d="M1.5 8S4 3.5 8 3.5 14.5 8 14.5 8 12 12.5 8 12.5 1.5 8 1.5 8z"/><circle cx="8" cy="8" r="2"/>`,
	"users":      `<circle cx="6" cy="6" r="2.5"/><path d="M1.5 13.5c0-2.5 2-4 4.5-4s4.5 1.5 4.5 4"/><path d="M10.5 4a2.5 2.5 0 0 1 0 5M11.5 9.7c1.8.4 3 1.7 3 3.8"/>`,
	"search":     `<circle cx="7" cy="7" r="4.5"/><path d="M10.3 10.3 14 14"/>`,
	"palette":    `<path d="M8 2a6 6 0 0 0 0 12h1.2c1 0 1.5-.7 1.5-1.5 0-.9-.6-1.3-.6-2 0-.8.7-1.5 1.5-1.5H13A2 2 0 0 0 15 7c0-2.8-3.1-5-7-5z"/><circle cx="5" cy="6" r=".8" fill="currentColor" stroke="none"/><circle cx="8" cy="4.5" r=".8" fill="currentColor" stroke="none"/><circle cx="11" cy="6" r=".8" fill="currentColor" stroke="none"/>`,
	"ok":         `<circle cx="8" cy="8" r="6"/><path d="m5 8 2 2 4-4"/>`,
	"play":       `<path d="M5.5 3.5 12.5 8l-7 4.5z"/>`,
	"pause":      `<path d="M6 4v8M10 4v8"/>`,
}

var cache = map[string]*ui.SVG{}

func svg(name string, thin bool) *ui.SVG {
	stroke := 1.7
	if thin {
		stroke = 1.5
	}
	key := fmt.Sprintf("%s/%g", name, stroke)
	if v, ok := cache[key]; ok {
		return v
	}
	data := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="%g" stroke-linecap="round" stroke-linejoin="round">%s</svg>`, stroke, paths[name]))
	v := ui.MustParseSVG(data)
	cache[key] = v
	return v
}

// Get returns a parsed icon by the upstream icon name.
func Get(name string, thin bool) *ui.SVG { return svg(name, thin) }

// Tick is upstream ReasoningTrail's 24-unit tick: 10px on screen with a
// 3.2-unit stroke (reasoning-trail.css:61).
var tick = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12.5 4.5 4.5L19 7.5"/></svg>`))

func Tick() *ui.SVG { return tick }
