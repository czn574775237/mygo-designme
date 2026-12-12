// Package fontaudit hard-asserts per-node font weight on the real lane-2
// gallery demos. It follows the E0 gate: ink and mean painted pixels per
// scanline, not advance width, with core-ink at 190/255 and the strict
// face check at 220/255.
package fontaudit

import (
	"fmt"
	"image"
	"testing"

	answeractionbar "github.com/czn574775237/mygo-designme/answer-action-bar"
	attachmenttray "github.com/czn574775237/mygo-designme/attachment-tray"
	"github.com/czn574775237/mygo-designme/fonts"
	responseversions "github.com/czn574775237/mygo-designme/response-versions"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type metric struct {
	ink       int
	avgStroke float32
}

// coreInk counts pixels darker than threshold in a rect and derives the
// mean painted pixels per scanline over the ink's own height.
func coreInk(img *image.RGBA, rect image.Rectangle, threshold uint8) metric {
	ink, minY, maxY := 0, 1<<30, -1
	for y := rect.Min.Y; y < rect.Max.Y && y < img.Bounds().Dy(); y++ {
		for x := rect.Min.X; x < rect.Max.X && x < img.Bounds().Dx(); x++ {
			r, _, _, _ := img.RGBAAt(x, y).RGBA()
			if uint8(r>>8) < threshold {
				ink++
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	m := metric{ink: ink}
	if maxY >= minY {
		m.avgStroke = float32(ink) / float32(maxY-minY+1)
	}
	return m
}

func rectOf(r ui.Rect) image.Rectangle {
	return image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
}

func diff(a, b float32) float32 {
	if b == 0 {
		return 0
	}
	d := (a - b) / b
	if d < 0 {
		return -d
	}
	return d
}

type node struct {
	component, text, source string
	size                    float32
	weight                  int
	color                   func(tokens.Theme) s.Color
	demo                    func(tokens.Theme)
}

func softTheme() tokens.Theme { return tokens.Resolve(tokens.Soft, tokens.Light) }

func stage(t tokens.Theme, inner func()) {
	ui.Box().Style(s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Page),
		s.Font(t.Sans), s.FontSize(14), s.TextColor(t.FG),
		s.Align(s.Center), s.Justify(s.Center),
	)).Children(func() {
		ui.Box().Style(s.Of(s.Width(440), s.Align(s.Center))).Children(func() { inner() })
	})
}

// isolated renders one text at one size/weight/color, as E0's audit does.
func isolated(text string, size float32, weight int, color s.Color, threshold uint8) metric {
	tt := ui.NewTester(func() {
		ui.Text(text).Style(s.Font("Inter"), s.FontSize(size), s.FontWeight(weight), s.TextColor(color))
	}, 700, 80)
	defer tt.Close()
	tt.Frame()
	r, ok := tt.Find(text)
	if !ok {
		panic("fontaudit: isolated text not found: " + text)
	}
	return coreInk(tt.Image(), rectOf(r), threshold)
}

func TestLane2NodeFontWeights(t *testing.T) {
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	th := softTheme()
	fg := func(t tokens.Theme) s.Color { return t.FG }
	muted := func(t tokens.Theme) s.Color { return t.Muted }
	accent := func(t tokens.Theme) s.Color { return t.AccentFG }
	nodes := []node{
		{"attachment-tray", "Drop files here", "attachment-tray.css:8", 13.5, 500, fg, attachmenttray.GalleryDemo},
		{"attachment-tray", "add sample files", "attachment-tray.css:34", 13.5, 500, accent, attachmenttray.GalleryDemo},
		{"attachment-tray", "brief.pdf", "attachment-tray.css:40", 13, 400, fg, attachmenttray.GalleryDemo},
		{"attachment-tray", "2.4 MB · 12 pages", "attachment-tray.css:42", 12, 400, muted, attachmenttray.GalleryDemo},
		{"attachment-tray", "The agent can read 3 files now", "attachment-tray.css:55", 12.5, 400, muted, attachmenttray.GalleryDemo},
		{"answer-action-bar", "How much do people save on the yearly Pro plan?", "designme.css:280", 14, 400, fg, answeractionbar.GalleryDemo},
		{"answer-action-bar", "Pro", "designme.css:281", 14, 400, fg, answeractionbar.GalleryDemo},
		{"answer-action-bar", "2 / 2", "answer-action-bar.css:40", 12, 400, muted, answeractionbar.GalleryDemo},
		{"answer-action-bar", "Sonnet 5.5 · 4.8s", "answer-action-bar.css:51", 12, 400, muted, answeractionbar.GalleryDemo},
		{"answer-action-bar", "Fixes the saving: 21%, not 15%", "answer-action-bar.css:62", 12.5, 400, muted, answeractionbar.GalleryDemo},
		{"response-versions", "Write a headline for the pricing page", "designme.css:280", 14, 400, fg, responseversions.GalleryDemo},
		{"response-versions", "One", "designme.css:281", 14, 400, fg, responseversions.GalleryDemo},
		{"response-versions", "2 / 2", "response-versions.css:26", 12, 400, muted, responseversions.GalleryDemo},
	}
	// One real demo render per component: every node is measured from that
	// same frame, not from a synthetic text-only tester.
	actual := map[string]*ui.Tester{}
	for _, n := range nodes {
		if _, ok := actual[n.component]; ok {
			continue
		}
		tt := ui.NewTester(func() { stage(th, func() { n.demo(th) }) }, 1440, 900)
		tt.Frame()
		actual[n.component] = tt
	}
	defer func() {
		for _, tt := range actual {
			tt.Close()
		}
	}()

	fmt.Println("| Component | Node | CSS source | Size / weight | 190 core ink: actual / isolated 400/500 | Δink / Δavg | 220 strict: actual / isolated same weight | Δink / Δavg | 220 vs other weight |")
	fmt.Println("| --- | --- | --- | --- | --- | --- | --- | --- | --- |")
	for _, n := range nodes {
		tt := actual[n.component]
		r, ok := tt.Find(n.text)
		if !ok {
			t.Fatalf("%s / %q: node not found in GalleryDemo", n.component, n.text)
		}
		core := coreInk(tt.Image(), rectOf(r), 190)
		strict := coreInk(tt.Image(), rectOf(r), 220)
		isoCore := isolated(n.text, n.size, n.weight, n.color(th), 190)
		isoStrict := isolated(n.text, n.size, n.weight, n.color(th), 220)
		other := 400
		if n.weight == 400 {
			other = 500
		}
		isoOther := isolated(n.text, n.size, other, n.color(th), 220)
		dInk := diff(float32(core.ink), float32(isoCore.ink))
		dAvg := diff(core.avgStroke, isoCore.avgStroke)
		sInk := diff(float32(strict.ink), float32(isoStrict.ink))
		sAvg := diff(strict.avgStroke, isoStrict.avgStroke)
		oInk := diff(float32(strict.ink), float32(isoOther.ink))
		oAvg := diff(strict.avgStroke, isoOther.avgStroke)
		fmt.Printf("| %s | %s | %s | %.1f / %d | %d / %d | %+.1f%% / %+.1f%% | %d / %d | %+.1f%% / %+.1f%% | vs %d: %+.1f%% / %+.1f%% |\n",
			n.component, n.text, n.source, n.size, n.weight,
			core.ink, isoCore.ink, 100*dInk, 100*dAvg,
			strict.ink, isoStrict.ink, 100*sInk, 100*sAvg,
			other, 100*oInk, 100*oAvg)
		if dInk > 0.15 || dAvg > 0.15 {
			t.Errorf("%s / %q: core-ink ink %d vs isolated %d (%.1f%%), avg %.2f vs %.2f (%.1f%%); both must be within 15%%",
				n.component, n.text, core.ink, isoCore.ink, 100*dInk, core.avgStroke, isoCore.avgStroke, 100*dAvg)
		}
		if sInk > 0.15 || sAvg > 0.15 {
			t.Errorf("%s / %q: strict ink %d vs isolated %d (%.1f%%), avg %.2f vs %.2f (%.1f%%); face not proven",
				n.component, n.text, strict.ink, isoStrict.ink, 100*sInk, strict.avgStroke, isoStrict.avgStroke, 100*sAvg)
		}
	}
}
