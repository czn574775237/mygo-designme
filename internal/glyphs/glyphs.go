// Package glyphs holds the small, locally drawn icons used by the ported
// components. No third-party icon set or DesignMe brand artwork is embedded.
package glyphs

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

var paths = map[string]string{
	"check":   `<polyline points="3 8 6.5 11.5 13 4"/>`,
	"clock":   `<circle cx="8" cy="8" r="6"/><polyline points="8 4.5 8 8 10.5 9.5"/>`,
	"chevron": `<polyline points="4 6 8 10 12 6"/>`,
	"clip":    `<path d="M9.5 4.5 5 9a3 3 0 0 0 4.2 4.2l5.3-5.3a2 2 0 0 0-2.8-2.8L6.4 10.4"/>`,
	"mic":     `<rect x="6" y="2.5" width="4" height="8" rx="2"/><path d="M4 8a4 4 0 0 0 8 0M8 12v2.5M5.5 14.5h5"/>`,
	"up":      `<polyline points="8 13 8 3"/><polyline points="4 7 8 3 12 7"/>`,
	"stop":    `<rect x="4" y="4" width="8" height="8" rx="1"/>`,
	"x":       `<polyline points="4 4 12 12"/><polyline points="12 4 4 12"/>`,
	"refresh": `<path d="M12.8 7.5A5 5 0 1 0 13 10"/><polyline points="13 3.5 13 7.5 9 7.5"/>`,
	"alert":   `<path d="M8 2 15 14H1z"/><path d="M8 6v4M8 11.5v.5"/>`,
	"file":    `<path d="M4 2h5l3 3v9H4z"/><path d="M9 2v3h3M6 8h4M6 10.5h4"/>`,
	"frame":   `<rect x="2.5" y="2.5" width="11" height="11"/><path d="M8 2.5v11M2.5 8h11"/>`,
	"image":   `<rect x="2" y="3" width="12" height="10" rx="1"/><circle cx="5.5" cy="6" r="1"/><polyline points="3 11 6.5 8 9 10 11 8.5 13 10.5"/>`,
	"eye":     `<path d="M1.5 8S4 3.5 8 3.5 14.5 8 14.5 8 12 12.5 8 12.5 1.5 8 1.5 8z"/><circle cx="8" cy="8" r="2"/>`,
	"edit":    `<path d="M3 13h3l7-7-3-3-7 7z"/><path d="M10 3.5 12.5 6"/>`,
	"list":    `<polyline points="3 4 13 4"/><polyline points="3 8 13 8"/><polyline points="3 12 10 12"/>`,
	"folder":  `<path d="M2 4h4l1.5 2H14v7H2z"/>`,
	"dot":     `<circle cx="8" cy="8" r="3" fill="currentColor" stroke="none"/>`,
	"think":   `<circle cx="5" cy="8" r="1" fill="currentColor" stroke="none"/><circle cx="8" cy="8" r="1" fill="currentColor" stroke="none"/><circle cx="11" cy="8" r="1" fill="currentColor" stroke="none"/>`,
	"radar":   `<path d="M 13.35 8 A 5.35 5.35 0 1 0 8 2.65" fill="none"/><circle cx="8" cy="8" r="2.6" fill="currentColor" stroke="none"/>`,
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

// Get returns a parsed icon. Names are the upstream icon names that the
// components use; "frame" stands in for an attachment frame without any
// brand marks.
func Get(name string, thin bool) *ui.SVG { return svg(name, thin) }
