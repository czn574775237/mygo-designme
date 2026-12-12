// Package lane1tokens holds the few DesignMe token values that the lane 1
// components need but the shared, frozen tokens package does not expose.
// Values are transcribed from designme.css at upstream commit
// 4af23ba27e97c8df09dd8acde2e8dd5f71e11771; each helper names its source.
package lane1tokens

import (
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
)

func alpha(c s.Color, a float32) s.Color { return s.RGBA(c.R, c.G, c.B, a) }

// Strip is --dm-strip: designme.css:555 (Studio light #fafafa) and
// designme.css:599 (Studio dark #181818).
func Strip(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.Hex("#181818")
	}
	return s.Hex("#fafafa")
}

// AvatarInk is the agent mark colour and the ink for its first letter.
// Values are --dm-av-l/m/t/p/b and their -ink partners in designme.css:43-44.
// "l" is Design, "m" Build, "t" Research, "p" Copy, "b" QA.
func AvatarInk(key string) (s.Color, s.Color) {
	switch key {
	case "l":
		return s.Hex("#834ff5"), s.Hex("#ffffff")
	case "m":
		return s.Hex("#27cf86"), s.Hex("#052616")
	case "t":
		return s.Hex("#28c9d8"), s.Hex("#042428")
	case "p":
		return s.Hex("#fda154"), s.Hex("#301804")
	case "b":
		return s.Hex("#126fe6"), s.Hex("#ffffff")
	}
	return s.Hex("#116ff8"), s.Hex("#ffffff")
}

// Btn2 is the Studio secondary button's vertical gradient:
// --dm-btn2-1/2 at designme.css:575 (light) and :612 (dark).
func Btn2(t tokens.Theme) (s.Color, s.Color) {
	if t.Mode == tokens.Dark {
		return s.Hex("#1f1f1f"), s.Hex("#1f1f1f")
	}
	return s.Hex("#ffffff"), s.Hex("#ffffff")
}

// Btn2Depth is --dm-btn2-depth in designme.css:576 and :613.
func Btn2Depth(t tokens.Theme) s.Attr {
	if t.Mode == tokens.Dark {
		return s.Shadow(s.BoxShadow{Spread: 1, Color: s.RGBA(255, 255, 255, 0.1)})
	}
	return s.Shadow(s.BoxShadow{Spread: 1, Color: s.RGBA(0, 0, 0, 0.12)})
}

// Btn2Hover is --dm-btn2-hover in designme.css:577 and :614.
func Btn2Hover(t tokens.Theme) s.Attr {
	if t.Mode == tokens.Dark {
		return s.Shadow(s.BoxShadow{Spread: 1, Color: s.RGBA(255, 255, 255, 0.16)}, s.BoxShadow{Spread: 99, Color: s.RGBA(255, 255, 255, 0.035)})
	}
	return s.Shadow(s.BoxShadow{Spread: 1, Color: s.RGBA(0, 0, 0, 0.16)}, s.BoxShadow{Spread: 99, Color: s.RGBA(0, 0, 0, 0.025)})
}

// OnTint is --dm-on-tint-btn in designme.css:54 and :86.
func OnTint(t tokens.Theme) s.Attr {
	if t.Mode == tokens.Dark {
		return s.Shadow(s.BoxShadow{Spread: 1, Color: s.RGBA(255, 255, 255, 0.1)})
	}
	return s.Shadow(s.BoxShadow{Spread: 1, Color: s.RGBA(0, 0, 0, 0.08)})
}

// Hair is --dm-hair in designme.css:558/592; tokens.Hair is only set for
// Studio, so the other styles need the shared neutral value too.
func Hair(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.RGBA(255, 255, 255, 0.09)
	}
	return s.RGBA(0, 0, 0, 0.08)
}

// ChipFill is --dm-chip-fill from designme.css:55/87, used by the risk tag.
func ChipFill(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.RGBA(255, 255, 255, 0.06)
	}
	return s.RGBA(0, 0, 0, 0.04)
}

// Primary returns the background and ink of a primary pill. Studio's
// .dm-pill.dm-primary is the ink button (designme.css:175 and :564/:605),
// not the accent used by Soft and Blueprint.
func Primary(t tokens.Theme) (s.Color, s.Color) {
	if t.Style == tokens.Studio {
		return t.Ink, t.OnButton
	}
	return t.Accent, t.OnAccent
}

var _ = alpha
