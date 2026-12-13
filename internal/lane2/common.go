// Package lane2 holds the small shared pieces of the chat/composer/input
// ports. Colors are transcribed from packages/react/src/designme.css at
// upstream commit 4af23ba27e97c8df09dd8acde2e8dd5f71e11771; the file:line for
// each value is recorded in the components' parity docs.
package lane2

import (
	"math"

	"github.com/czn574775237/mygo-designme/internal/glyphs"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func alpha(c s.Color, a float32) s.Color { return s.RGBA(c.R, c.G, c.B, a) }

func motionTransition(t tokens.Theme) *ui.Transition {
	return motion.Transition(t, "fast", ui.Transition{Colors: true, Pose: true})
}

// Icon picks a lane icon first, then the frozen E0 glyph registry.
func Icon(name string, thin bool) *ui.SVG {
	if _, ok := iconPaths[name]; ok {
		return Get(name, thin)
	}
	return glyphs.Get(name, thin)
}

// SplitWords is upstream's text.split(' ').filter(Boolean).
func SplitWords(text string) []string {
	out := []string{}
	cur := ""
	for _, r := range text {
		if r == ' ' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// Highlight is upstream's --dm-hl-ok (designme.css:56,86): the changed
// phrase in an answer.
func Highlight(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.RGBA(60, 207, 126, 0.24)
	}
	return s.Hex("#d3f1df")
}

// Strip is Studio's --dm-strip (designme.css:555,599): the foot under a
// card's content.
func Strip(t tokens.Theme) s.Color {
	if t.Mode == tokens.Dark {
		return s.Hex("#181818")
	}
	return s.Hex("#fafafa")
}

// Ghost and Ghost2 are Studio's empty-state sketch colors
// (designme.css:563,604).
func Ghost(t tokens.Theme) (s.Color, s.Color) {
	if t.Mode == tokens.Dark {
		return s.Hex("#262626"), s.Hex("#1e1e1e")
	}
	return s.Hex("#ededed"), s.Hex("#f4f4f4")
}

// Bubble draws upstream's .dm-bub (designme.css:280): the person's message
// above an answer. 14px/1.45, FG, padding 9/13, max 85% of the stage.
func Bubble(t tokens.Theme, text string) {
	ui.Box().Style(s.Of(
		s.MaxWidth(374), s.Align(s.End), s.Background(t.Hover),
		s.Margin(0, 0, 0, s.AutoMargin),
		s.Radius(t.RadiusCard), s.Padding(9, 13),
		tokens.Font(t, t.WeightRegular), s.FontSize(14), s.LineHeight(1.45),
		s.TextColor(t.FG),
	)).Children(func() {
		ui.Text(text).Style(tokens.Font(t, t.WeightRegular))
	})
}

// IconButton is one 28px upstream .dm-ib (designme.css:163,
// answer-action-bar.css:27, response-versions.css:20) in a toolbar.
func IconButton(t tokens.Theme, name, label string, size float32, on s.Attr) ui.Element {
	return ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label(label).Style(s.Of(
		ui.Animate(motionTransition(t)),
		s.Width(28), s.Height(28), s.Radius(t.RadiusPill),
		s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(t.FG2), s.Background(s.Transparent),
		s.Hover(s.Background(t.Row)),
		s.Pressed(s.Background(t.Press)),
		on,
	)).Children(func() {
		ui.Icon(Icon(name, t.Style == tokens.Studio)).Style(s.Width(size), s.Height(size))
	})
}

// Spinner uses upstream's ring color for the file being read.
func Spinner(t tokens.Theme, color s.Color) {
	ui.Spinner().Style(s.Width(12), s.Height(12), s.TextColor(color)).Label("Reading file")
}

// FmtBytes is upstream's bytes() in AttachmentTray.tsx:51.
func FmtBytes(b float64) string {
	if b > 1e6 {
		return formatFloat(b/1e6, 1) + " MB"
	}
	kb := math.Round(b / 1e3)
	if kb < 1 {
		kb = 1
	}
	return formatFloat(kb, 0) + " KB"
}

func formatFloat(v float64, decimals int) string {
	if decimals == 0 {
		return Itoa(int(v))
	}
	n := int(math.Round(v * 10))
	return Itoa(n/10) + "." + Itoa(n%10)
}

// Itoa avoids strconv for the handful of counters these components draw.
func Itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// Clock is upstream's clock() in AnswerActionBar.tsx:61.
func Clock(seconds float32) string {
	if seconds < 0 {
		seconds = 0
	}
	v := int(seconds)
	return Itoa(v/60) + ":" + pad2(v%60)
}

func pad2(v int) string {
	if v < 10 {
		return "0" + Itoa(v)
	}
	return Itoa(v)
}
