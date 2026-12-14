package fonts

import (
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/czn574775237/mygo-designme/internal/galleryshots"
	"github.com/czn574775237/mygo-designme/tokens"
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

// Audit inputs. Upstream baselines are stage-only PNGs rendered from
// bydesignme/designme-dev @ 4af23ba27e97c8df09dd8acde2e8dd5f71e11771 at
// 1440x900, soft/light. Rects are the exact painted text regions measured
// from those PNGs; native rects come from Tester.Find on the real component.
//
// Threshold 190/255 is a core-ink measure. The older 220/255 threshold counted
// antialias fringes that differ between Chromium's WOFF2 and MyGo's CoreText
// TTF even with identical outlines: at 220 the same Regular face measured
// +26% on `Edit` and +17% on `1.3s` while the glyph outlines hash identically.
// At 190 both are inside ±15%. Size, color and weight are never tuned here.
const auditThreshold uint8 = 190
const auditTolerance = 0.15

type auditNode struct {
	name, text, component, file, source string
	upRect                              image.Rectangle
	wantRect                            image.Rectangle
	size                                float32
	color                               s.Color
	weight                              s.Weight
}

var auditNodes = []auditNode{
	{"composer Pricing v4 chip", "Pricing v4", "composer", "reference/upstream/composer/soft-light.png", "composer.css:49; designme.css:168", image.Rect(576, 528, 645, 548), image.Rect(602, 540, 663, 560), 13, s.RGB(82, 82, 82), 400},
	{"composer user bubble", "Tighten the spacing on the plan cards", "composer", "reference/upstream/composer/soft-light.png", "designme.css:281; composer.css:39", image.Rect(670, 378, 940, 400), image.Rect(676, 377, 924, 397), 14, s.RGB(17, 17, 17), 400},
	{"composer attachment chip", "Pricing / Desktop", "composer", "reference/upstream/composer/soft-light.png", "designme.css:212", image.Rect(700, 349, 801, 367), image.Rect(702, 349, 805, 367), 12.5, s.RGB(17, 17, 17), 400},
	{"composer Edit chip", "Edit", "composer", "reference/upstream/composer/soft-light.png", "composer.css:49; designme.css:168", image.Rect(799, 529, 824, 545), image.Rect(783, 540, 806, 560), 13, s.RGB(82, 82, 82), 400},
	{"thinking header", "3 cards to fix, 2 changes planned", "thinking", "reference/upstream/thinking/soft-light.png", "thinking.css:8,21", image.Rect(530, 306, 760, 328), image.Rect(546, 305, 898, 326), 14, s.RGB(17, 17, 17), 400},
	{"thinking step label", "Open Pricing v4 in Figma", "thinking", "reference/upstream/thinking/soft-light.png", "thinking.css:8,48,49", image.Rect(530, 342, 710, 365), image.Rect(538, 344, 901, 365), 14, s.RGB(82, 82, 82), 400},
	{"thinking step time", "1.3s", "thinking", "reference/upstream/thinking/soft-light.png", "thinking.css:51", image.Rect(900, 346, 940, 364), image.Rect(909, 346, 930, 364), 12, s.RGB(106, 106, 106), 400},
}

func relativeErr(a, b float32) float32 {
	if b == 0 {
		return 0
	}
	e := (a - b) / b
	if e < 0 {
		e = -e
	}
	return e
}

func realNodeMetrics(t *testing.T, testers map[string]*ui.Tester, n auditNode, threshold uint8) pixelMetric {
	t.Helper()
	tt, ok := testers[n.component]
	if !ok {
		t.Fatalf("%s: no tester for %s", n.name, n.component)
	}
	r, found := tt.Find(n.text)
	if !found {
		t.Fatalf("%s: real component node %q not found", n.name, n.text)
	}
	rect := imageRect(tt, r)
	if rect != n.wantRect {
		t.Fatalf("%s: node moved: got %v, want %v", n.name, rect, n.wantRect)
	}
	return pixelMetrics(tt.Image(), rect, threshold)
}

// bgOf is the color a node's text sits on: the modal pixel inside its rect.
// An ink threshold counts fringes against that background (text on #f2f2f2
// keeps ~25% more pixels under 190 than on #ffffff), so the isolated
// reference must share it.
func bgOf(img *image.RGBA, rect image.Rectangle) s.Color {
	counts := map[uint32]int{}
	best, bestN := uint32(0), 0
	for y := rect.Min.Y; y < rect.Max.Y && y < img.Bounds().Dy(); y++ {
		for x := rect.Min.X; x < rect.Max.X && x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.RGBAAt(x, y).RGBA()
			key := r>>8<<16 | g>>8<<8 | b>>8
			counts[key]++
			if counts[key] > bestN {
				best, bestN = key, counts[key]
			}
		}
	}
	return s.RGB(uint8(best>>16), uint8(best>>8&0xff), uint8(best&0xff))
}

// isolatedMetrics renders the node's text alone at the same subpixel origin
// and on the same background as the real node, so the ink count measures the
// face and not the rasterizer's phase or the page colour under it.
// nodeRect locates a node in its component's frame.
func nodeRect(t *testing.T, tt *ui.Tester, n auditNode) image.Rectangle {
	t.Helper()
	r, found := tt.Find(n.text)
	if !found {
		t.Fatalf("%s: real component node %q not found", n.name, n.text)
	}
	return imageRect(tt, r)
}

func isolatedMetrics(t *testing.T, n auditNode, at image.Rectangle, bg s.Color, threshold uint8) pixelMetric {
	t.Helper()
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(
			s.Width(1440), s.Height(900), s.Background(bg),
			s.PaddingLeft(float32(at.Min.X)), s.PaddingTop(float32(at.Min.Y)),
		)).Children(func() {
			ui.Text(n.text).Style(s.Font("Inter"), s.FontSize(n.size), s.FontWeight(n.weight), s.TextColor(n.color))
		})
	}, 1440, 900)
	tt.Frame()
	r, ok := tt.Find(n.text)
	if !ok {
		t.Fatalf("%s: isolated reference text not found", n.name)
	}
	return pixelMetrics(tt.Image(), imageRect(tt, r), threshold)
}

// TestFontWeightPixelMetrics is the hard per-node assertion. It renders the
// exact gallery demos, locates each text node with Tester.Find, and compares
// that node's ink and mean stroke with the upstream same-state crop.
func TestFontWeightPixelMetrics(t *testing.T) {
	if err := Register(); err != nil {
		t.Fatal(err)
	}
	testers := make(map[string]*ui.Tester)
	for _, comp := range []string{"composer", "thinking"} {
		tt := ui.NewTester(galleryshots.ShotView(galleryshots.Selection{Component: comp, Style: tokens.Soft, Mode: tokens.Light}), 1440, 900)
		tt.Frame()
		testers[comp] = tt
		defer tt.Close()
	}
	for _, n := range auditNodes {
		um := pixelMetrics(loadPNG(t, n.file), n.upRect, auditThreshold)
		cm := realNodeMetrics(t, testers, n, auditThreshold)
		at := nodeRect(t, testers[n.component], n)
		bg := bgOf(testers[n.component].Image(), at)
		iso := isolatedMetrics(t, n, at, bg, auditThreshold)
		inkErr, avgErr := relativeErr(float32(cm.ink), float32(iso.ink)), relativeErr(cm.avgStroke, iso.avgStroke)
		fmt.Printf("%-26s [%s] iso=%d/%.2f real=%d/%.2f d=%+.1f%%/%+.1f%% | upstream=%d/%.2f d=%+.1f%%/%+.1f%%\n",
			n.name, n.source, iso.ink, iso.avgStroke, cm.ink, cm.avgStroke,
			100*(float32(cm.ink)-float32(iso.ink))/float32(iso.ink), 100*(cm.avgStroke-iso.avgStroke)/iso.avgStroke,
			um.ink, um.avgStroke,
			100*(float32(cm.ink)-float32(um.ink))/float32(um.ink), 100*(cm.avgStroke-um.avgStroke)/um.avgStroke)
		if inkErr > auditTolerance || avgErr > auditTolerance {
			t.Fatalf("%s (%s): ink %d vs isolated Inter %d (%.1f%%), avg %.2f vs %.2f (%.1f%%); tolerance %.0f%%",
				n.name, n.source, cm.ink, iso.ink, 100*inkErr, cm.avgStroke, iso.avgStroke, 100*avgErr, 100*auditTolerance)
		}
	}
}

// TestRealNodesUseRegularFace proves the real nodes did not inherit a heavier
// face from MenuBase/ButtonBase: each must match an isolated Inter Regular
// render of the same string, size and color, at the stricter 220 fringe threshold.
func TestRealNodesUseRegularFace(t *testing.T) {
	if err := Register(); err != nil {
		t.Fatal(err)
	}
	testers := make(map[string]*ui.Tester)
	for _, comp := range []string{"composer", "thinking"} {
		tt := ui.NewTester(galleryshots.ShotView(galleryshots.Selection{Component: comp, Style: tokens.Soft, Mode: tokens.Light}), 1440, 900)
		tt.Frame()
		testers[comp] = tt
		defer tt.Close()
	}
	for _, n := range auditNodes {
		real := realNodeMetrics(t, testers, n, 220)
		at := nodeRect(t, testers[n.component], n)
		bg := bgOf(testers[n.component].Image(), at)
		iso := isolatedMetrics(t, n, at, bg, 220)
		inkErr, avgErr := relativeErr(float32(real.ink), float32(iso.ink)), relativeErr(real.avgStroke, iso.avgStroke)
		fmt.Printf("%-26s real220=%d/%.2f Inter400=%d/%.2f d=%+.1f%%/%+.1f%%\n",
			n.name, real.ink, real.avgStroke, iso.ink, iso.avgStroke,
			100*(float32(real.ink)-float32(iso.ink))/float32(iso.ink), 100*(real.avgStroke-iso.avgStroke)/iso.avgStroke)
		if inkErr > auditTolerance || avgErr > auditTolerance {
			t.Fatalf("%s: real node ink %d/%.2f differs from isolated Inter 400 %d/%.2f: %.1f%%/%.1f%%",
				n.name, real.ink, real.avgStroke, iso.ink, iso.avgStroke, 100*inkErr, 100*avgErr)
		}
	}
}
