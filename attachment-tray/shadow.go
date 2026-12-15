package attachmenttray

import (
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
)

// upstream --dm-shadow at designme.css:51,86,448,465,565,600.
func shAlpha(c s.Color, a float32) s.Color { return s.RGBA(c.R, c.G, c.B, float32(c.A)/255*a) }

func cardShadow(t tokens.Theme) s.Attr {
	switch t.Style {
	case tokens.Blueprint:
		return s.Shadow(s.BoxShadow{Spread: 1, Color: shAlpha(t.Line, 0.5)})
	case tokens.Studio:
		if t.Mode == tokens.Dark {
			return s.Shadow(
				s.BoxShadow{Spread: 1, Color: s.RGBA(255, 255, 255, 0.1)},
				s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.5)},
				s.BoxShadow{Y: 2, Blur: 10, Spread: -4, Color: s.RGBA(0, 0, 0, 0.6)},
			)
		}
		return s.Shadow(
			s.BoxShadow{Spread: 1, Color: s.RGBA(0, 0, 0, 0.07)},
			s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.04)},
			s.BoxShadow{Y: 2, Blur: 10, Spread: -4, Color: s.RGBA(0, 0, 0, 0.12)},
		)
	}
	return t.ShadowAttr()
}

func btn2Depth(t tokens.Theme) s.Attr {
	if t.Mode == tokens.Dark {
		return s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(255, 255, 255, 0.1)})
	}
	return s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(0, 0, 0, 0.12)})
}

func btn2Hover(t tokens.Theme) s.Attr {
	if t.Mode == tokens.Dark {
		return s.Shadow(
			s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(255, 255, 255, 0.16)},
			s.BoxShadow{Inset: true, Spread: 99, Color: s.RGBA(255, 255, 255, 0.035)},
		)
	}
	return s.Shadow(
		s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(0, 0, 0, 0.16)},
		s.BoxShadow{Inset: true, Spread: 99, Color: s.RGBA(0, 0, 0, 0.025)},
	)
}
