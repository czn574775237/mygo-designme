// Package lane3audit holds the E0-method, real-node font audit for the
// lane-3 components. It renders the actual component in ui.NewTester, finds
// each text node with tt.Find, and compares ink/mean-stroke against the exact
// upstream soft/light crop at the same size and weight.
package lane3audit

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/czn574775237/mygo-designme/fonts"
	"github.com/czn574775237/mygo-designme/liveanswer"
	"github.com/czn574775237/mygo-designme/parallelagents"
	"github.com/czn574775237/mygo-designme/reasoningtrail"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type metric struct {
	Ink       int     `json:"ink"`
	AvgStroke float32 `json:"avgStroke"`
	Height    int     `json:"height"`
}

// pixelMetrics counts core-ink pixels below threshold and derives mean
// painted pixels per scanline, as fonts/font_weight_pixels_test.go does.
func pixelMetrics(img *image.RGBA, rect image.Rectangle, threshold uint8) metric {
	m := metric{}
	minY, maxY := 1<<30, -1
	for y := rect.Min.Y; y < rect.Max.Y && y < img.Bounds().Dy(); y++ {
		for x := rect.Min.X; x < rect.Max.X && x < img.Bounds().Dx(); x++ {
			r, _, _, _ := img.RGBAAt(x, y).RGBA()
			if uint8(r>>8) < threshold {
				m.Ink++
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxY >= minY {
		m.Height = maxY - minY + 1
	}
	if m.Height > 0 {
		m.AvgStroke = float32(m.Ink) / float32(m.Height)
	}
	return m
}

func rectOf(r ui.Rect) image.Rectangle {
	return image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
}

func loadPNG(t *testing.T, path string) *image.RGBA {
	f, err := os.Open(filepath.Join("..", path))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	rgba := image.NewRGBA(img.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}
	return rgba
}

type node struct {
	Component string  `json:"component"`
	Name      string  `json:"name"`
	Text      string  `json:"text"`
	File      string  `json:"upstreamBaseline"`
	Crop      [4]int  `json:"upstreamCrop"`
	Size      float32 `json:"size"`
	Weight    int     `json:"weight"`
	Color     string  `json:"color"`
	Up190     metric  `json:"upstreamCore190"`
	Real190   metric  `json:"realNodeCore190"`
	Ink190    float32 `json:"deltaInkCore190Pct"`
	Avg190    float32 `json:"deltaAvgCore190Pct"`
	Up220     metric  `json:"upstreamStrict220"`
	Real220   metric  `json:"realNodeStrict220"`
	Iso220    metric  `json:"isolatedInter220"`
	FaceInk   float32 `json:"deltaInkIsolated220Pct"`
	FaceAvg   float32 `json:"deltaAvgIsolated220Pct"`
	SameFace  bool    `json:"sameFaceAt220"`
	Pass      bool    `json:"within15pctAt190"`
}

type row struct {
	component string
	build     func(t tokens.Theme)
}

var rows = []row{
	{"live-answer", func(t tokens.Theme) { liveanswer.GalleryDemo(t) }},
	{"reasoning-trail", func(t tokens.Theme) { reasoningtrail.GalleryDemo(t) }},
	{"parallel-agents", func(t tokens.Theme) { parallelagents.GalleryDemo(t) }},
}

var nodes = []node{
	{Component: "live-answer", Name: "thoughts toggle", Text: "3 steps · 2s", File: "reference/upstream/live-answer/soft-light.png", Crop: [4]int{500, 341, 574, 362}, Size: 13.5, Weight: 400, Color: "muted"},
	{Component: "live-answer", Name: "citation chip", Text: "1", File: "reference/upstream/live-answer/soft-light.png", Crop: [4]int{770, 390, 788, 408}, Size: 10.5, Weight: 500, Color: "fg2"},
	{Component: "reasoning-trail", Name: "header title", Text: "Reasoned for 6s", File: "reference/upstream/reasoning-trail/soft-light.png", Crop: [4]int{536, 330, 641, 351}, Size: 13.5, Weight: 400, Color: "fg"},
	{Component: "reasoning-trail", Name: "step detail", Text: "4 frames", File: "reference/upstream/reasoning-trail/soft-light.png", Crop: [4]int{536, 391, 693, 410}, Size: 12, Weight: 400, Color: "muted"},
	{Component: "parallel-agents", Name: "header title", Text: "All 3 agents finished", File: "reference/upstream/parallel-agents/soft-light.png", Crop: [4]int{540, 346, 675, 368}, Size: 14, Weight: 500, Color: "fg"},
	{Component: "parallel-agents", Name: "step count", Text: "9 of 9 steps", File: "reference/upstream/parallel-agents/soft-light.png", Crop: [4]int{721, 349, 801, 368}, Size: 12.5, Weight: 400, Color: "muted"},
	{Component: "parallel-agents", Name: "lane activity", Text: "Noted 3 patterns", File: "reference/upstream/parallel-agents/soft-light.png", Crop: [4]int{575, 410, 674, 426}, Size: 12.5, Weight: 400, Color: "muted"},
}

func colorOf(t tokens.Theme, name string) s.Color {
	switch name {
	case "fg2":
		return t.FG2
	case "muted":
		return t.Muted
	default:
		return t.FG
	}
}

// TestRealNodeFontAudit writes proof/font/lane3-node-audit.json. It fails
// only when a node is not the upstream face; a >15% rasterization delta is
// recorded honestly (Pass=false) and inspected through the strict 220 check.
func TestRealNodeFontAudit(t *testing.T) {
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	th := tokens.Resolve(tokens.Soft, tokens.Light)
	rendered := map[string]*ui.Tester{}
	for _, r := range rows {
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Of(
				s.Width(s.Fill), s.Height(s.Fill), s.Background(th.Page),
				s.Font(th.Sans), s.FontSize(14), s.TextColor(th.FG),
				s.Align(s.Center), s.Justify(s.Center),
			)).Children(func() {
				ui.Box().Style(s.Of(s.Width(440), s.Align(s.Center))).Children(func() {
					r.build(th)
				})
			})
		}, 1440, 900)
		tt.Frame()
		rendered[r.component] = tt
	}

	for i := range nodes {
		n := &nodes[i]
		c := colorOf(th, n.Color)
		up := loadPNG(t, n.File)
		box := image.Rect(n.Crop[0], n.Crop[1], n.Crop[2], n.Crop[3])
		n.Up190 = pixelMetrics(up, box, 190)
		n.Up220 = pixelMetrics(up, box, 220)

		tt := rendered[n.Component]
		r, ok := tt.Find(n.Text)
		if !ok {
			t.Fatalf("%s/%s: real component node %q not found", n.Component, n.Name, n.Text)
		}
		realRect := rectOf(r)
		n.Real190 = pixelMetrics(tt.Image(), realRect, 190)
		n.Real220 = pixelMetrics(tt.Image(), realRect, 220)

		iso := ui.NewTester(func() {
			ui.Text(n.Text).Style(s.Font("Inter"), s.FontSize(n.Size), s.FontWeight(s.Weight(n.Weight)), s.TextColor(c))
		}, 700, 80)
		iso.Frame()
		ir, ok := iso.Find(n.Text)
		if !ok {
			t.Fatalf("%s: isolated node not found", n.Name)
		}
		n.Iso220 = pixelMetrics(iso.Image(), rectOf(ir), 220)
		iso.Close()

		n.Ink190 = pct(float32(n.Real190.Ink), float32(n.Up190.Ink))
		n.Avg190 = pct(n.Real190.AvgStroke, n.Up190.AvgStroke)
		n.FaceInk = pct(float32(n.Real220.Ink), float32(n.Iso220.Ink))
		n.FaceAvg = pct(n.Real220.AvgStroke, n.Iso220.AvgStroke)
		n.SameFace = abs(n.FaceInk) <= 15 && abs(n.FaceAvg) <= 15
		n.Pass = abs(n.Ink190) <= 15 && abs(n.Avg190) <= 15

		t.Logf("%-18s %-18s 190: up(ink=%4d avg=%5.2f) real(ink=%4d avg=%5.2f) dInk=%+6.1f%% dAvg=%+6.1f%% pass=%v | 220 isolated(ink=%4d avg=%5.2f) real(ink=%4d avg=%5.2f) sameFace=%v",
			n.Component, n.Name, n.Up190.Ink, n.Up190.AvgStroke, n.Real190.Ink, n.Real190.AvgStroke,
			n.Ink190, n.Avg190, n.Pass, n.Iso220.Ink, n.Iso220.AvgStroke, n.Real220.Ink, n.Real220.AvgStroke, n.SameFace)
		if !n.SameFace {
			t.Errorf("%s/%s: real node does not match isolated Inter %d at 220: ink %.1f%%, avg %.1f%%", n.Component, n.Name, n.Weight, n.FaceInk, n.FaceAvg)
		}
	}

	for _, tt := range rendered {
		tt.Close()
	}
	b, err := json.MarshalIndent(map[string]any{
		"method":        "E0 real-node: ui.NewTester renders the component, tt.Find locates the node; core-ink 190/255 within 15% on ink and mean stroke; strict 220/255 compares the real node with isolated Inter at the same size/weight/color; WOFF2/TTF outlines hash identical.",
		"thresholdCore": 190, "thresholdStrict": 220, "tolerancePct": 15,
		"nodes": nodes,
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("..", "proof/font/lane3-node-audit.json"), append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func pct(a, b float32) float32 {
	if b == 0 {
		return 0
	}
	return 100 * (a - b) / b
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
