// Package tokens reproduces DesignMe's Blueprint, Soft and Studio theme
// tokens for MyGo's native style attributes. Values are transcribed from
// packages/react/src/designme.css at upstream commit
// 4af23ba27e97c8df09dd8acde2e8dd5f71e11771; the six themes are the three
// styles crossed with light and dark.
package tokens

import (
	s "github.com/egoist/mygo/style"
)

// Style is one of the three DesignMe visual styles.
type Style uint8

const (
	Blueprint Style = iota
	Soft
	Studio
)

var styleNames = [3]string{"blueprint", "soft", "studio"}

func (v Style) String() string {
	if v > Studio {
		return "unknown"
	}
	return styleNames[v]
}

// ParseStyle accepts the values of the upstream data-style attribute.
func ParseStyle(name string) (Style, bool) {
	for i, n := range styleNames {
		if n == name {
			return Style(i), true
		}
	}
	return Blueprint, false
}

// Mode is the light or dark appearance.
type Mode uint8

const (
	Light Mode = iota
	Dark
)

func (v Mode) String() string {
	if v == Dark {
		return "dark"
	}
	return "light"
}

// ParseMode accepts the values of the upstream data-theme attribute.
func ParseMode(name string) (Mode, bool) {
	switch name {
	case "light":
		return Light, true
	case "dark":
		return Dark, true
	}
	return Light, false
}

// Theme is a resolved set of DesignMe tokens. Colors are concrete sRGB
// values: resolving a theme never reads the window's own appearance, so a
// gallery can show all six themes in one native window.
type Theme struct {
	Style Style
	Mode  Mode

	Page, Stage, Surface, Raised                 s.Color
	Chip, Hover, Press, Wash, Row                s.Color
	Soft, SoftHover, SoftRing, Disabled, DisFill s.Color

	FG, FG2, Muted, Faint                              s.Color
	Rail, Line, LineStrong, FieldLine, FieldLineStrong s.Color
	Focus                                              s.Color

	Accent, OnAccent, AccentFG, AccentMark, AccentBG, Accent2 s.Color
	Ink, OnInk, OnButton                                      s.Color

	OK, OKBg, OKMark       s.Color
	Warn, WarnBg, WarnMark s.Color
	Bad, BadBg, BadMark    s.Color

	Shadow, ShadowPop, ShadowToast, BtnDepth, BtnPress, Hair s.Color
	Shadows, ShadowPops                                      []s.BoxShadow

	// Radii and lengths, in DIPs (upstream CSS pixels).
	RK, RadiusCard, RadiusLg, RadiusIn, RadiusSm, RadiusXs, RadiusPill, RadiusTiny float32
	RadiusField, RadiusBox, RadiusTag                                              float32
	Space1, Space2, Space3, Space4, Space5, Space6, Space8                         float32
	FieldH                                                                         float32

	// Font weights, as CSS numeric weights.
	WeightRegular, WeightMedium, WeightSemibold, WeightBold int

	// Font families registered with ui.RegisterFont by the gallery.
	Sans, Mono string

	// Upstream easing and durations, kept for parity notes and measurements.
	Ease, DurationFast, Duration, DurationSlow            string
	DurationIn, DurationOut, DurationPress, DurationGlide string
}

func hex(v string) s.Color { return s.Hex(v) }

func alpha(c s.Color, a float32) s.Color {
	return s.RGBA(c.R, c.G, c.B, a)
}

// Resolve returns the fully resolved theme for style and mode.
func Resolve(style Style, mode Mode) Theme {
	t := Theme{
		Style:  style,
		Mode:   mode,
		Sans:   "Inter",
		Mono:   "JetBrains Mono",
		Space1: 4, Space2: 8, Space3: 12, Space4: 16, Space5: 20, Space6: 24, Space8: 32,
		FieldH:        40,
		WeightRegular: 400, WeightMedium: 500, WeightSemibold: 600, WeightBold: 700,
		RadiusPill: 999,
	}

	if mode == Dark {
		t.Page, t.Stage, t.Surface, t.Raised = hex("#111111"), hex("#1c1c1c"), hex("#262626"), hex("#363636")
		t.FG, t.FG2, t.Muted, t.Faint = hex("#f2f2f2"), hex("#c9c9c9"), hex("#c0c0c0"), hex("#555555")
		t.Rail, t.Line, t.LineStrong, t.FieldLine, t.FieldLineStrong = hex("#414141"), hex("#333333"), hex("#808080"), hex("#747474"), hex("#a3a3a3")
		t.Chip, t.Hover, t.Press, t.Wash = hex("#303030"), hex("#373737"), hex("#3f3f3f"), hex("#2c2c2c")
		t.Row = alpha(t.FG, 0.055)
		t.Soft, t.SoftHover = hex("#323232"), hex("#3a3a3a")
		t.SoftRing = s.RGBA(255, 255, 255, 0.035)
		t.Disabled = hex("#737373")
		t.DisFill = t.Soft
		t.Accent, t.OnAccent, t.AccentFG, t.AccentMark = hex("#116ff8"), hex("#ffffff"), hex("#9dc4ff"), hex("#2f86ff")
		t.Accent2, t.AccentBG = hex("#dbe8ff"), alpha(t.Accent, 0.13)
		t.Ink, t.OnInk = hex("#f2f2f2"), hex("#161616")
		t.OK, t.OKBg, t.OKMark = hex("#4ade80"), hex("#14391e"), hex("#1fd160")
		t.Warn, t.WarnBg, t.WarnMark = hex("#ffc247"), s.RGBA(255, 184, 40, 0.2), hex("#ffa940")
		t.Bad, t.BadBg, t.BadMark = hex("#ffaca4"), hex("#4c221f"), hex("#f97066")
		t.ShadowToast = s.RGBA(255, 255, 255, 0.05)
		t.ShadowPops = []s.BoxShadow{
			{Color: s.RGBA(255, 255, 255, 0.12)},
			{Y: 2, Blur: 4, Color: s.RGBA(0, 0, 0, 0.26)},
			{Y: 8, Blur: 20, Spread: -8, Color: s.RGBA(0, 0, 0, 0.34)},
			{Y: 20, Blur: 40, Spread: -18, Color: s.RGBA(0, 0, 0, 0.4)},
		}
	} else {
		t.Page, t.Stage, t.Surface, t.Raised = hex("#f7f7f7"), hex("#fafafa"), hex("#ffffff"), hex("#ffffff")
		t.FG, t.FG2, t.Muted, t.Faint = hex("#171717"), hex("#525252"), hex("#6a6a6a"), hex("#c4c4c4")
		t.Rail, t.Line, t.LineStrong, t.FieldLine, t.FieldLineStrong = hex("#d4d4d4"), hex("#e8e8e8"), hex("#858585"), hex("#d4d4d4"), hex("#b3b3b3")
		t.Chip, t.Hover, t.Press, t.Wash, t.Row = hex("#f3f3f3"), hex("#ebebeb"), hex("#e3e3e3"), hex("#f9f9f9"), hex("#fafafa")
		t.Soft, t.SoftHover = hex("#ececec"), hex("#e3e3e3")
		t.SoftRing = s.RGBA(0, 0, 0, 0.03)
		t.Disabled = hex("#a6a6a6")
		t.DisFill = t.Soft
		t.Accent, t.OnAccent, t.AccentFG, t.AccentMark = hex("#116ff8"), hex("#ffffff"), hex("#0f5fd5"), hex("#0a66ff")
		t.Accent2, t.AccentBG = hex("#1062de"), alpha(t.Accent, 0.09)
		t.Ink, t.OnInk = hex("#1b1b1b"), hex("#ffffff")
		t.OK, t.OKBg, t.OKMark = hex("#0c7c39"), hex("#daf8df"), hex("#00a23d")
		t.Warn, t.WarnBg, t.WarnMark = hex("#9a4704"), hex("#ffe5b8"), hex("#f76700")
		t.Bad, t.BadBg, t.BadMark = hex("#d0111c"), hex("#fee4e1"), hex("#f04438")
		t.ShadowToast = s.RGBA(0, 0, 0, 0.03)
		t.ShadowPops = []s.BoxShadow{
			{Color: s.RGBA(0, 0, 0, 0.05)},
			{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.03)},
			{Y: 4, Blur: 8, Spread: -4, Color: s.RGBA(0, 0, 0, 0.04)},
			{Y: 10, Blur: 20, Spread: -8, Color: s.RGBA(0, 0, 0, 0.05)},
			{Y: 20, Blur: 36, Spread: -16, Color: s.RGBA(0, 0, 0, 0.07)},
		}
	}

	switch style {
	case Blueprint:
		if mode == Light {
			t.Page, t.Stage = hex("#f3f3f0"), hex("#fafaf8")
			t.FG, t.FG2, t.Muted, t.Faint = hex("#121212"), hex("#4a4a46"), hex("#666660"), hex("#bdbdb6")
			t.Rail, t.Line, t.LineStrong = hex("#d2d2cb"), hex("#e3e3dd"), hex("#858580")
			t.FieldLine, t.FieldLineStrong = hex("#d2d2cb"), hex("#b0b0a9")
			t.Chip, t.Hover, t.Press, t.Wash, t.Row = hex("#f1f1ed"), hex("#e8e8e3"), hex("#dededa"), hex("#f6f6f3"), hex("#fafaf8")
			t.Soft, t.SoftHover = hex("#ebebe6"), hex("#e1e1db")
			t.SoftRing = s.RGBA(20, 20, 12, 0.045)
			t.Disabled = hex("#a3a39c")
			t.Accent, t.OnAccent, t.AccentFG, t.AccentMark = hex("#c2f23c"), hex("#121212"), t.FG, hex("#00a23d")
			t.Accent2, t.AccentBG = hex("#b2e32f"), alpha(t.Accent, 0.07)
			t.Ink, t.OnInk = hex("#121212"), hex("#ffffff")
			t.Ease, t.DurationFast, t.Duration, t.DurationSlow = "cubic-bezier(.65,0,.25,1)", ".14s", ".3s", ".44s"
			t.DurationIn, t.DurationOut, t.DurationPress, t.DurationGlide = ".22s", ".12s", ".06s", ".16s"
		} else {
			t.LineStrong = hex("#80807a")
			t.SoftRing = s.RGBA(255, 255, 255, 0.04)
			t.Accent, t.OnAccent, t.AccentFG, t.AccentMark = hex("#d4f84a"), hex("#121212"), hex("#d4f84a"), hex("#d4f84a")
			t.Accent2, t.AccentBG = hex("#e0ff6e"), alpha(t.Accent, 0.10)
			t.Ease, t.DurationFast, t.Duration, t.DurationSlow = "cubic-bezier(.65,0,.25,1)", ".14s", ".3s", ".44s"
			t.DurationIn, t.DurationOut, t.DurationPress, t.DurationGlide = ".22s", ".12s", ".06s", ".16s"
		}
		t.Shadow = alpha(t.Line, 0.5)
		t.ShadowPop = alpha(t.Rail, 0.5)
		t.ShadowPops = []s.BoxShadow{
			{Color: alpha(t.Line, 0.5)},
			{Y: 12, Blur: 28, Spread: -14, Color: s.RGBA(20, 20, 12, 0.22)},
		}
		if mode == Dark {
			t.ShadowPop = alpha(t.LineStrong, 0.45)
			t.ShadowPops[0].Color = alpha(t.LineStrong, 0.45)
			t.ShadowPops[1].Color = s.RGBA(0, 0, 0, 0.7)
			t.ShadowPops[1].Y, t.ShadowPops[1].Blur, t.ShadowPops[1].Spread = 16, 32, -14
		}
		t.ShadowToast = t.ShadowPop
		t.RK, t.RadiusCard, t.RadiusLg, t.RadiusIn, t.RadiusSm, t.RadiusXs, t.RadiusTiny = 1, 0, 0, 0, 0, 0, 0
		t.RadiusField, t.RadiusBox, t.RadiusTag = 0, 0, 0
	case Soft:
		t.RK = 1.7
		t.RadiusCard = 16 * t.RK
		t.RadiusLg, t.RadiusIn, t.RadiusSm, t.RadiusXs = 20*t.RK, 12*t.RK, 8*t.RK, 4*t.RK
		t.RadiusField, t.RadiusBox, t.RadiusTag, t.RadiusTiny = 10, 14, 7, 3
		t.Shadow = s.RGBA(0, 0, 0, 0.045)
		if mode == Dark {
			t.Shadow = s.RGBA(255, 255, 255, 0.06)
			t.ShadowPops = []s.BoxShadow{
				{Color: s.RGBA(255, 255, 255, 0.06)},
				{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.22)},
				{Y: 4, Blur: 10, Spread: -4, Color: s.RGBA(0, 0, 0, 0.24)},
				{Y: 12, Blur: 24, Spread: -12, Color: s.RGBA(0, 0, 0, 0.28)},
			}
		} else {
			t.ShadowPops = []s.BoxShadow{
				{Color: s.RGBA(0, 0, 0, 0.045)},
				{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.02)},
				{Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, 0.025)},
				{Y: 6, Blur: 12, Spread: -6, Color: s.RGBA(0, 0, 0, 0.03)},
				{Y: 12, Blur: 24, Spread: -12, Color: s.RGBA(0, 0, 0, 0.035)},
			}
		}
		t.Ease, t.DurationFast, t.Duration, t.DurationSlow = "cubic-bezier(.22,1,.36,1)", ".22s", ".45s", ".7s"
		t.DurationIn, t.DurationOut, t.DurationPress, t.DurationGlide = ".36s", ".16s", ".06s", ".26s"
	case Studio:
		if mode == Dark {
			t.Page, t.Stage, t.Surface, t.Raised = hex("#0a0a0a"), hex("#0a0a0a"), hex("#141414"), hex("#1c1c1c")
			t.FG, t.FG2, t.Muted, t.Faint = hex("#f5f5f5"), hex("#cfcfcf"), hex("#bdbdbd"), hex("#474747")
			t.Rail, t.Line, t.LineStrong = hex("#2e2e2e"), hex("#2a2a2a"), hex("#7a7a7a")
			t.FieldLine, t.FieldLineStrong = hex("#4d4d4d"), hex("#8f8f8f")
			t.Chip, t.Hover, t.Press, t.Wash = hex("#1f1f1f"), hex("#232323"), hex("#2a2a2a"), hex("#181818")
			t.Row = alpha(t.FG, 0.07)
			t.Soft, t.SoftHover = hex("#1f1f1f"), hex("#262626")
			t.SoftRing = s.RGBA(255, 255, 255, 0.06)
			t.Disabled = hex("#666666")
			t.Ink, t.OnInk, t.OnButton = hex("#f5f5f5"), hex("#0a0a0a"), hex("#0a0a0a")
			t.Accent, t.OnAccent, t.AccentFG, t.AccentMark = hex("#f5f5f5"), hex("#0a0a0a"), hex("#f5f5f5"), hex("#f5f5f5")
			t.Accent2, t.AccentBG = hex("#ffffff"), alpha(t.Accent, 0.13)
			t.Hair = s.RGBA(255, 255, 255, 0.09)
			t.Shadow = s.RGBA(255, 255, 255, 0.1)
			t.ShadowPops = []s.BoxShadow{
				{Color: s.RGBA(255, 255, 255, 0.1)},
				{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.5)},
				{Y: 2, Blur: 10, Spread: -4, Color: s.RGBA(0, 0, 0, 0.6)},
			}
			t.BtnDepth = s.RGBA(245, 245, 245, 0.9)
			t.BtnPress = s.RGBA(0, 0, 0, 0.3)
		} else {
			t.Page, t.Stage = hex("#f7f7f7"), hex("#f7f7f7")
			t.FG, t.FG2, t.Muted, t.Faint = hex("#0a0a0a"), hex("#525252"), hex("#6a6a6a"), hex("#c4c4c4")
			t.Rail, t.Line, t.LineStrong = hex("#d4d4d4"), hex("#e5e5e5"), hex("#858585")
			t.FieldLine, t.FieldLineStrong = hex("#d4d4d4"), hex("#b3b3b3")
			t.Chip, t.Hover, t.Press, t.Wash = hex("#f3f3f3"), hex("#ebebeb"), hex("#e3e3e3"), hex("#f9f9f9")
			t.Row = alpha(t.FG, 0.05)
			t.Soft, t.SoftHover = hex("#ececec"), hex("#e3e3e3")
			t.SoftRing = s.RGBA(0, 0, 0, 0.03)
			t.Disabled = hex("#a6a6a6")
			t.Ink, t.OnInk, t.OnButton = hex("#1b1b1b"), hex("#ffffff"), hex("#ffffff")
			t.Accent, t.OnAccent, t.AccentFG, t.AccentMark = hex("#116ff8"), hex("#ffffff"), hex("#0f5fd5"), hex("#0a66ff")
			t.Accent2, t.AccentBG = hex("#1062de"), alpha(t.Accent, 0.09)
			t.Hair = s.RGBA(0, 0, 0, 0.08)
			t.Shadow = s.RGBA(0, 0, 0, 0.07)
			t.ShadowPops = []s.BoxShadow{
				{Color: s.RGBA(0, 0, 0, 0.08)},
				{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.04)},
				{Y: 12, Blur: 28, Spread: -12, Color: s.RGBA(0, 0, 0, 0.22)},
			}
			t.BtnDepth = s.RGBA(10, 10, 10, 0.92)
			t.BtnPress = s.RGBA(0, 0, 0, 0.5)
		}
		t.DisFill = t.Soft
		t.ShadowToast = t.ShadowPop
		t.RK, t.RadiusCard, t.RadiusLg, t.RadiusIn, t.RadiusSm, t.RadiusXs, t.RadiusTiny = 1, 22, 24, 10, 8, 6, 4
		t.RadiusField, t.RadiusBox, t.RadiusTag = 10, 16, 999
		t.Ease, t.DurationFast, t.Duration, t.DurationSlow = "cubic-bezier(.23,1,.32,1)", ".22s", ".34s", ".56s"
		t.DurationIn, t.DurationOut, t.DurationPress, t.DurationGlide = ".34s", ".22s", ".06s", ".22s"
	}
	return t
}

// ShadowAttr returns the style attribute for the theme's card shadow.
func (t Theme) ShadowAttr() s.Attr { return s.Shadow(t.ShadowPops) }

// CardStyle is the shared surface style of a DesignMe panel.
func (t Theme) CardStyle() s.Attr {
	return s.Of(
		s.Background(t.Surface),
		s.Radius(t.RadiusCard),
		t.ShadowAttr(),
	)
}

// Mix returns the sRGB blend of a and b, with weight a's share (0..1).
func Mix(a, b s.Color, weight float32) s.Color {
	ma, mb := weight, 1-weight
	return s.RGBA(
		uint8(float32(a.R)*ma+float32(b.R)*mb),
		uint8(float32(a.G)*ma+float32(b.G)*mb),
		uint8(float32(a.B)*ma+float32(b.B)*mb),
		255,
	)
}

// HatchColor is the grid color used by Blueprint's --dm-dis-hatch.
func HatchColor(t Theme) s.Color {
	if t.Mode == Dark {
		return s.RGBA(255, 255, 255, 0.07)
	}
	return s.RGBA(20, 20, 12, 0.09)
}

// Font returns the audited family and weight attributes for component text.
// The Inter faces are registered under one family and mygo beta.12 selects
// the nearest registered weight face (see fonts/face_probe_test.go).
func Font(t Theme, weight int) s.Attr {
	return s.Of(s.Font(t.Sans), s.FontWeight(s.Weight(weight)))
}
