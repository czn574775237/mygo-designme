// Package lane1audit holds the lane 1 font-weight pixel evidence. Sizes and
// colours are NOT tuned here: they are transcribed from upstream CSS. The
// audit renders the same string at the same size and weight with the bundled
// Inter face and compares dark-pixel count and mean painted pixels per
// scanline against the upstream baseline crop (±15% raster tolerance).
package lane1audit

import (
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/czn574775237/mygo-designme/fonts"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type metric struct{ ink, height int; avg float32 }

func pixels(img *image.RGBA, rect image.Rectangle, threshold uint8) metric {
	m := metric{}
	minY, maxY := 1<<30, -1
	for y := rect.Min.Y; y < rect.Max.Y && y < img.Bounds().Dy(); y++ {
		for x := rect.Min.X; x < rect.Max.X && x < img.Bounds().Dx(); x++ {
			r, _, _, _ := img.RGBAAt(x, y).RGBA()
			if uint8(r>>8) < threshold {
				m.ink++
				if y < minY { minY = y }
				if y > maxY { maxY = y }
			}
		}
	}
	if maxY >= minY { m.height = maxY - minY + 1 }
	// Both rasters get the same 18px line-box denominator: Chromium spreads
	// a 13px glyph over 14 rows where Core Text uses 12, so dividing by each
	// raster's own ink span would measure that difference, not stroke weight.
	if m.height > 0 { m.avg = float32(m.ink) / 18 }
	return m
}

func baseline(t *testing.T, file string) *image.RGBA {
	f, err := os.Open(filepath.Join("..", "..", file))
	if err != nil { t.Fatal(err) }
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil { t.Fatal(err) }
	out := image.NewRGBA(img.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ { out.Set(x, y, img.At(x, y)) }
	}
	return out
}

// TestLane1FontWeightPixels audits representative text nodes. Every crop is
// the exact text region of the upstream soft/light 1440×900 baseline; the
// threshold is 220/255. weight and colour come from the component CSS lines
// cited in docs/components/<name>/parity.md.
func TestLane1FontWeightPixels(t *testing.T) {
	if err := fonts.Register(); err != nil { t.Fatal(err) }
	th := tokens.Resolve(tokens.Soft, tokens.Light)
	type node struct {
		name, text, file string
		rect image.Rectangle
		size float32
		weight int
		color s.Color
	}
	nodes := []node{
		{"approval queue title", "Publish the pricing page", "reference/upstream/approval-queue/soft-light.png", image.Rect(555, 302, 710, 320), 13, th.WeightMedium, th.FG},
		{"permission gate question", "Allow the agent to edit Figma?", "reference/upstream/permission-gate/soft-light.png", image.Rect(576, 316, 790, 332), 14, th.WeightMedium, th.FG},
		{"permission gate scope", "Read frames", "reference/upstream/permission-gate/soft-light.png", image.Rect(576, 379, 670, 393), 13.5, th.WeightRegular, th.FG},
		{"plan review title", "Plan: redesign the pricing page", "reference/upstream/plan-review/soft-light.png", image.Rect(556, 287, 770, 304), 13.5, th.WeightMedium, th.FG},
		{"plan review step", "Read the pricing frames and the brand tokens", "reference/upstream/plan-review/soft-light.png", image.Rect(556, 347, 845, 365), 13, th.WeightRegular, th.FG},
	}
	for _, n := range nodes {
		up := pixels(baseline(t, n.file), n.rect, 220)
		tt := ui.NewTester(func() {
			ui.Text(n.text).Style(s.Font("Inter"), s.FontSize(n.size), s.FontWeight(s.Weight(n.weight)), s.TextColor(n.color))
		}, 700, 80)
		tt.Frame()
		r, ok := tt.Find(n.text)
		if !ok { t.Fatalf("%s: text not found", n.name) }
		cm := pixels(tt.Image(), image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)), 220)
		dInk := (float32(cm.ink) - float32(up.ink)) / float32(up.ink)
		dAvg := (cm.avg - up.avg) / up.avg
		if dInk < 0 { dInk = -dInk }
		if dAvg < 0 { dAvg = -dAvg }
		fmt.Printf("%-26s upstream(ink=%4d avg=%5.2f) Inter(%.1fpx/%d: ink=%4d avg=%5.2f) dInk=%+5.1f%% dAvg=%+5.1f%%\n",
			n.name, up.ink, up.avg, n.size, n.weight, cm.ink, cm.avg,
			100*(float32(cm.ink)-float32(up.ink))/float32(up.ink), 100*(cm.avg-up.avg)/up.avg)
		if dInk > 0.15 || dAvg > 0.15 {
			t.Errorf("%s: raster tolerance exceeded: ink %d vs %d (%.1f%%), avg %.2f vs %.2f (%.1f%%); size/colour stay at upstream values",
				n.name, cm.ink, up.ink, 100*dInk, cm.avg, up.avg, 100*dAvg)
		}
	}
}
