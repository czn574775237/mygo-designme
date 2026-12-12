package lane2

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Icons the E0 glyph registry does not have. They are drawn locally from
// plain paths: no third-party icon set or DesignMe artwork is embedded.
// Upstream icon names and sizes are kept in the parity docs.
var iconPaths = map[string]string{
	"copy":       `<rect x="5.5" y="5.5" width="8" height="8" rx="1"/><path d="M10.5 5.5V4a1 1 0 0 0-1-1h-5a1 1 0 0 0-1 1v5a1 1 0 0 0 1 1h1.5"/>`,
	"chev-l":     `<polyline points="10 3.5 5.5 8 10 12.5"/>`,
	"chev-r":     `<polyline points="6 3.5 10.5 8 6 12.5"/>`,
	"up-thumb":   `<path d="M5.5 13V7l3-5 1 .5a1.5 1.5 0 0 1 .8 1.6L10 7h3a1.4 1.4 0 0 1 1.4 1.7l-1 5A1.4 1.4 0 0 1 12 14.8H5.5z"/><path d="M2.5 7h3v7.8h-3z"/>`,
	"down-thumb": `<path d="M10.5 3v6l-3 5-1-.5a1.5 1.5 0 0 1-.8-1.6L6 9H3a1.4 1.4 0 0 1-1.4-1.7l1-5A1.4 1.4 0 0 1 4 1.2h6.5z"/><path d="M13.5 9h-3V1.2h3z"/>`,
	"vol":        `<path d="M3 6h2.5L9 3v10L5.5 10H3z"/><path d="M11 6a3 3 0 0 1 0 4M12.8 4.2a5.5 5.5 0 0 1 0 7.6"/>`,
	"pause":      `<rect x="4.5" y="3" width="2.5" height="10" rx=".6"/><rect x="9" y="3" width="2.5" height="10" rx=".6"/>`,
	"play":       `<path d="M5 3.2 12.5 8 5 12.8z"/>`,
}

var iconCache = map[string]*ui.SVG{}

// Get returns a locally drawn icon; thin matches Studio's lighter strokes.
func Get(name string, thin bool) *ui.SVG {
	stroke := 1.6
	if thin {
		stroke = 1.45
	}
	key := fmt.Sprintf("%s/%g", name, stroke)
	if v, ok := iconCache[key]; ok {
		return v
	}
	path, ok := iconPaths[name]
	if !ok {
		return nil
	}
	data := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="%g" stroke-linecap="round" stroke-linejoin="round">%s</svg>`, stroke, path))
	v := ui.MustParseSVG(data)
	iconCache[key] = v
	return v
}
