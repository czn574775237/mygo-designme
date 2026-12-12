// Package lane1icons holds the small, locally drawn icons used by the lane 1
// components. No third-party icon set or brand artwork is embedded: the
// permission-gate header uses a neutral frame glyph in place of the demo's
// brand mark for trademark reasons.

package lane1icons

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

var paths = map[string]string{
	"mail":   `<rect x="2" y="3.5" width="12" height="9" rx="1"/><polyline points="2.5 4.5 8 9 13.5 4.5"/>`,
	"shield": `<path d="M8 1.8 13.4 4v4c0 3.1-2.1 5.4-5.4 6.2C4.7 13.4 2.6 11.1 2.6 8V4z"/><polyline points="5.6 8 7.3 9.8 10.6 6.2"/>`,
	"upload": `<polyline points="8 11 8 2.5"/><polyline points="4.5 6 8 2.5 11.5 6"/><path d="M2.5 10v2.5h11V10"/>`,
	"plus":   `<polyline points="8 3 8 13"/><polyline points="3 8 13 8"/>`,
	// think4 is upstream's Think mark: a 14px box with four 3.4px dots at
	// ±3.6px from centre (designme.css:290-292, motion.tsx:10).
	"think4": `<circle cx="3.9" cy="3.9" r="1.95" fill="currentColor" stroke="none"/><circle cx="12.1" cy="3.9" r="1.95" fill="currentColor" stroke="none"/><circle cx="12.1" cy="12.1" r="1.95" fill="currentColor" stroke="none"/><circle cx="3.9" cy="12.1" r="1.95" fill="currentColor" stroke="none"/>`,
	"frame":  `<rect x="2.5" y="2.5" width="11" height="11"/><path d="M8 2.5v11M2.5 8h11"/>`,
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

// Get returns a locally drawn icon. "frame" stands in for a brand mark.
func Get(name string, thin bool) *ui.SVG { return svg(name, thin) }

// HeaderGlyph is the neutral frame used in permission-gate's header. Its 0.8px
// stroke on a 14px glyph matches the upstream filled mark's ink coverage
// (~70px inside a 16px box) without copying the brand shape.
var headerGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="0.8" stroke-linecap="round" stroke-linejoin="round"><rect x="2.5" y="2.5" width="11" height="11"/><path d="M8 2.5v11M2.5 8h11"/></svg>`))

// HeaderGlyph returns the neutral permission-gate header mark.
func HeaderGlyph() *ui.SVG { return headerGlyph }
