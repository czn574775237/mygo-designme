package main

import (
	"github.com/czn574775237/mygo-designme/internal/galleryshots"
	"github.com/czn574775237/mygo-designme/tokens"
)

// Params selects one component render. The docs shell puts these in the
// iframe URL so a preview can be deep-linked without a second code path.
type Params struct {
	Component string
	Style     string
	Theme     string
}

// valid falls back to the first registered component and the first theme
// pair, so a bad URL never panics inside the WASM event loop.
func (p Params) valid() Params {
	known := false
	for _, name := range galleryshots.Components {
		if name == p.Component {
			known = true
			break
		}
	}
	if !known {
		p.Component = galleryshots.Components[0]
	}
	if _, ok := tokens.ParseStyle(p.Style); !ok {
		p.Style = tokens.Blueprint.String()
	}
	if _, ok := tokens.ParseMode(p.Theme); !ok {
		p.Theme = tokens.Light.String()
	}
	return p
}

func (p Params) resolvedStyle() tokens.Style {
	style, _ := tokens.ParseStyle(p.Style)
	return style
}

func (p Params) resolvedMode() tokens.Mode {
	mode, _ := tokens.ParseMode(p.Theme)
	return mode
}
