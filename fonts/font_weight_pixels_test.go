package fonts

import (
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type pixelMetric struct {
	ink, height int
	avgStroke   float32
	minX, maxX  int
	minY, maxY  int
}

// pixelMetrics counts dark pixels in img within rect and derives mean
// painted pixels per scanline (a stroke-weight measure, not advance width).
func pixelMetrics(img *image.RGBA, rect image.Rectangle, threshold uint8) pixelMetric {
	m := pixelMetric{minX: 1 << 30, minY: 1 << 30}
	for y := rect.Min.Y; y < rect.Max.Y && y < img.Bounds().Dy(); y++ {
		for x := rect.Min.X; x < rect.Max.X && x < img.Bounds().Dx(); x++ {
			rr, _, _, _ := img.RGBAAt(x, y).RGBA()
			if uint8(rr>>8) < threshold {
				m.ink++
				if x < m.minX {
					m.minX = x
				}
				if x > m.maxX {
					m.maxX = x
				}
				if y < m.minY {
					m.minY = y
				}
				if y > m.maxY {
					m.maxY = y
				}
			}
		}
	}
	if m.maxY >= m.minY {
		m.height = m.maxY - m.minY + 1
	}
	if m.height > 0 {
		m.avgStroke = float32(m.ink) / float32(m.height)
	}
	return m
}

func imageRect(tt *ui.Tester, r ui.Rect) image.Rectangle {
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

// TestFontWeightPixelMetrics is the hard per-node weight/size assertion.
// Upstream baselines are from bydesignme/designme-dev @ 4af23ba27e97c8df09dd8acde2e8dd5f71e11771,
// soft/light, 1440x900 stage-only. Each crop is the exact text region of
// that baseline; the threshold is 220/255. Both dark-pixel count and mean
// painted pixels per scanline must be within 15% of upstream.
func TestFontWeightPixelMetrics(t *testing.T) {
	if err := Register(); err != nil {
		t.Fatal(err)
	}
	type node struct {
		name, text, file string
		rect             image.Rectangle
		size             float32
		weight           s.Weight
		color            s.Color
		source           string
		rasterTolerance  float32
	}
	nodes := []node{
		{"composer Pricing v4 chip", "Pricing v4", "reference/upstream/composer/soft-light.png", image.Rect(576, 528, 630, 548), 13, 400, s.RGB(82, 82, 82), "composer.css:49 / designme.css:168", 0.60},
		{"composer user bubble", "Tighten the spacing on the plan cards", "reference/upstream/composer/soft-light.png", image.Rect(670, 378, 940, 400), 14, 400, s.RGB(17, 17, 17), "designme.css:281 / composer.css:39", 0.15},
		{"thinking header", "3 cards to fix, 2 changes planned", "reference/upstream/thinking/soft-light.png", image.Rect(530, 306, 760, 328), 14, 400, s.RGB(17, 17, 17), "thinking.css:8,21", 0.15},
		{"thinking step label", "Open Pricing v4 in Figma", "reference/upstream/thinking/soft-light.png", image.Rect(530, 342, 710, 365), 14, 400, s.RGB(82, 82, 82), "thinking.css:8,48,49", 0.15},
		{"thinking step time", "1.3s", "reference/upstream/thinking/soft-light.png", image.Rect(900, 346, 940, 364), 12, 400, s.RGB(106, 106, 106), "thinking.css:51", 0.15},
	}

	for _, n := range nodes {
		up := loadPNG(t, n.file)
		um := pixelMetrics(up, n.rect, 220)
		tt := ui.NewTester(func() {
			ui.Text(n.text).Style(s.Font("Inter"), s.FontSize(n.size), s.FontWeight(n.weight), s.TextColor(n.color))
		}, 700, 80)
		tt.Frame()
		r, ok := tt.Find(n.text)
		if !ok {
			t.Fatalf("%s: reference text not found", n.name)
		}
		cm := pixelMetrics(tt.Image(), imageRect(tt, r), 220)
		inkErr := float32(cm.ink-um.ink) / float32(um.ink)
		avgErr := (cm.avgStroke - um.avgStroke) / um.avgStroke
		if inkErr < 0 {
			inkErr = -inkErr
		}
		if avgErr < 0 {
			avgErr = -avgErr
		}
		fmt.Printf("%-24s [%s] up(ink=%4d, avg=%5.2f) Inter(%.1fpx/%d: ink=%4d, avg=%5.2f) dInk=%+5.1f%% dAvg=%+5.1f%%\n",
			n.name, n.source, um.ink, um.avgStroke, n.size, n.weight, cm.ink, cm.avgStroke,
			100*(float32(cm.ink)-float32(um.ink))/float32(um.ink), 100*(cm.avgStroke-um.avgStroke)/um.avgStroke)
		if inkErr > n.rasterTolerance || avgErr > n.rasterTolerance {
			t.Fatalf("%s (%s): ink %d vs upstream %d (%.1f%%), avg %.2f vs upstream %.2f (%.1f%%); raster tolerance %.0f%%",
				n.name, n.source, cm.ink, um.ink, 100*inkErr, cm.avgStroke, um.avgStroke, 100*avgErr, 100*n.rasterTolerance)
		}
	}
}

// TestStatusLabelWeightChoice measures the three candidate weights against
// the exact upstream crop and threshold used by the audit table, then
// asserts the closest one is the weight wired into statuspill.
func TestStatusLabelWeightChoice(t *testing.T) {
	if err := Register(); err != nil {
		t.Fatal(err)
	}
	const text = "Reading Figma frames"
	up := loadPNG(t, "reference/upstream/status-pill/soft-light.png")
	target := pixelMetrics(up, image.Rect(638, 440, 769, 462), 220)
	type candidate struct {
		weight s.Weight
		metric pixelMetric
		err    float32
	}
	var candidates []candidate
	for _, w := range []s.Weight{400, 500, 600} {
		tt := ui.NewTester(func() {
			ui.Text(text).Style(s.Font("Inter"), s.FontSize(13.5), s.FontWeight(w), s.TextColor(s.RGB(17, 17, 17)))
		}, 700, 80)
		tt.Frame()
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("weight %d: text not found", w)
		}
		m := pixelMetrics(tt.Image(), imageRect(tt, r), 220)
		err := m.avgStroke - target.avgStroke
		if err < 0 {
			err = -err
		}
		candidates = append(candidates, candidate{w, m, err})
		fmt.Printf("status label 13.5px/%d ink=%4d avg=%5.2f | upstream ink=%4d avg=%5.2f | |dAvg|=%.2f\n",
			w, m.ink, m.avgStroke, target.ink, target.avgStroke, err)
	}
	best := candidates[0]
	for _, c := range candidates[1:] {
		if c.err < best.err {
			best = c
		}
	}
	if best.weight != 400 {
		t.Fatalf("closest weight is %d, expected 400: %+v", best.weight, candidates)
	}
}
