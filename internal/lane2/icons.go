package lane2

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Generic icons used by lane 2, transcribed verbatim from upstream
// packages/react/src/lib/icons.tsx at
// 4af23ba27e97c8df09dd8acde2e8dd5f71e11771 (viewBox 0 0 24 24). Only the
// Studio tick inside the read badge uses its own 16x16 geometry from
// AttachmentTray.tsx:73. Brand marks are not embedded.
var iconPaths = map[string]string{
	"x":            `<path d="M6 6l12 12M18 6 6 18"/>`,
	"check":        `<path d="m5 12.5 4.5 4.5L19 7.5"/>`,
	"ok":           `<circle cx="12" cy="12" r="9"/><path d="m8.2 12.3 2.6 2.6 5-5.2"/>`,
	"plus":         `<path d="M12 5v14M5 12h14"/>`,
	"upload":       `<path d="M12 16V4M6.5 9 12 3.5 17.5 9M5 20h14"/>`,
	"copy":         `<rect x="8.5" y="8.5" width="11" height="11" rx="2"/><path d="M15.5 8.5V6a2 2 0 0 0-2-2h-7a2 2 0 0 0-2 2v7a2 2 0 0 0 2 2h2"/>`,
	"refresh":      `<path d="M20 12a8 8 0 1 1-2.4-5.7M20 4v4.5h-4.5"/>`,
	"chev-l":       `<path d="m15 6-6 6 6 6"/>`,
	"chev-r":       `<path d="m9 6 6 6-6 6"/>`,
	"up-thumb":     `<path d="M7.5 10.5V20H5a1.5 1.5 0 0 1-1.5-1.5V12A1.5 1.5 0 0 1 5 10.5zM7.5 10.5 11 3.5a2.2 2.2 0 0 1 2.4 2.6L13 9.5h5.3a2 2 0 0 1 2 2.4l-1.3 6.3a2.2 2.2 0 0 1-2.2 1.8H7.5"/>`,
	"down-thumb":   `<path d="M16.5 13.5V4H19a1.5 1.5 0 0 1 1.5 1.5V12a1.5 1.5 0 0 1-1.5 1.5zM16.5 13.5 13 20.5a2.2 2.2 0 0 1-2.4-2.6l.4-3.4H5.7a2 2 0 0 1-2-2.4L5 5.8A2.2 2.2 0 0 1 7.2 4h9.3"/>`,
	"vol":          `<path d="M5 9.5h3.5L13 5v14l-4.5-4.5H5zM16.5 9a4 4 0 0 1 0 6M19 6.5a7.5 7.5 0 0 1 0 11"/>`,
	"pause":        `<path d="M8 5v14M16 5v14"/>`,
	"play":         `<path d="M7 5v14l12-7z"/>`,
	"atx-okc":      `<path pathLength="1" d="M4.6 8.3l2.3 2.3 4.5-4.8"/>`,
}

var iconBoxes = map[string]string{"atx-okc": "0 0 16 16"}
var iconStrokes = map[string]float64{"atx-okc": 2.6}

var iconCache = map[string]*ui.SVG{}

// Get returns a locally parsed generic icon. thin selects Studio's 1.5px
// stroke from designme.css:656; other styles use 1.7px (designme.css:152).
func Get(name string, thin bool) *ui.SVG {
	stroke := 1.7
	if thin {
		stroke = 1.5
	}
	if s, ok := iconStrokes[name]; ok {
		stroke = s
	}
	key := fmt.Sprintf("%s/%g", name, stroke)
	if v, ok := iconCache[key]; ok {
		return v
	}
	path, ok := iconPaths[name]
	if !ok {
		return nil
	}
	box := iconBoxes[name]
	if box == "" {
		box = "0 0 24 24"
	}
	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + box + `" width="16" height="16" fill="none" stroke="currentColor" stroke-width="` +
		formatStroke(stroke) + `" stroke-linecap="round" stroke-linejoin="round">` + path + `</svg>`)
	v := ui.MustParseSVG(data)
	iconCache[key] = v
	return v
}

func formatStroke(v float64) string {
	if v == 2.6 {
		return "2.6"
	}
	if v == 1.5 {
		return "1.5"
	}
	return "1.7"
}
