package modelpicker

import (
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
)

// upstream --dm-shadow / --dm-shadow-pop at designme.css:51-52,448-449,
// 465-466,565-566,600-601. tokens.Theme.ShadowAttr is not the card shadow
// for Blueprint or Studio light, so the owned packages carry this fix locally.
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

func popShadow(t tokens.Theme) s.Attr {
	switch t.Style {
	case tokens.Blueprint:
		if t.Mode == tokens.Dark {
			return s.Shadow(
				s.BoxShadow{Spread: 1, Color: shAlpha(t.LineStrong, 0.45)},
				s.BoxShadow{Y: 16, Blur: 32, Spread: -14, Color: s.RGBA(0, 0, 0, 0.7)},
			)
		}
		return s.Shadow(
			s.BoxShadow{Spread: 1, Color: shAlpha(t.Rail, 0.5)},
			s.BoxShadow{Y: 12, Blur: 28, Spread: -14, Color: s.RGBA(20, 20, 12, 0.22)},
		)
	case tokens.Studio:
		if t.Mode == tokens.Dark {
			return s.Shadow(
				s.BoxShadow{Spread: 1, Color: s.RGBA(255, 255, 255, 0.1)},
				s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.5)},
				s.BoxShadow{Y: 12, Blur: 28, Spread: -12, Color: s.RGBA(0, 0, 0, 0.8)},
			)
		}
		return s.Shadow(
			s.BoxShadow{Spread: 1, Color: s.RGBA(0, 0, 0, 0.08)},
			s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.04)},
			s.BoxShadow{Y: 12, Blur: 28, Spread: -12, Color: s.RGBA(0, 0, 0, 0.22)},
		)
	}
	if t.Mode == tokens.Dark {
		return s.Shadow(
			s.BoxShadow{Spread: 1, Color: s.RGBA(255, 255, 255, 0.12)},
			s.BoxShadow{Y: 2, Blur: 4, Color: s.RGBA(0, 0, 0, 0.26)},
			s.BoxShadow{Y: 8, Blur: 20, Spread: -8, Color: s.RGBA(0, 0, 0, 0.34)},
			s.BoxShadow{Y: 20, Blur: 40, Spread: -18, Color: s.RGBA(0, 0, 0, 0.4)},
		)
	}
	return s.Shadow(
		s.BoxShadow{Spread: 1, Color: s.RGBA(0, 0, 0, 0.05)},
		s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.03)},
		s.BoxShadow{Y: 4, Blur: 8, Spread: -4, Color: s.RGBA(0, 0, 0, 0.04)},
		s.BoxShadow{Y: 10, Blur: 20, Spread: -8, Color: s.RGBA(0, 0, 0, 0.05)},
		s.BoxShadow{Y: 20, Blur: 36, Spread: -16, Color: s.RGBA(0, 0, 0, 0.07)},
	)
}

// Upstream --dm-on-tint-btn and --dm-btn2-* are inset rings; lane1tokens
// currently builds them as outer shadows, so the owned packages carry the
// upstream inset values locally.
func softOnTint(t tokens.Theme, hover bool) s.Attr {
	a := float32(0.08)
	if hover {
		a = 0.14
	}
	if t.Mode == tokens.Dark {
		a = 0.1
		if hover {
			a = 0.16
		}
	}
	return s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: s.RGBA(0, 0, 0, a)})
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
