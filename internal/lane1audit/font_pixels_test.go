// Package lane1audit holds the lane 1 font gate. The hard assertions compare
// the real component node with an isolated Inter rendering of the same string
// at the same size, weight and colour, under both 190 and 220 thresholds.
// Upstream Chromium raster statistics are kept as a raster-only numeric table:
// TTF vs WOFF2 differences are not a pass/fail criterion.
package lane1audit

import (
	"crypto/sha256"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/czn574775237/mygo-designme/fonts"
	"github.com/czn574775237/mygo-designme/internal/lane1shots"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type metric struct {
	ink, height int
	avg         float32
}

// pixels counts dark pixels and derives mean painted pixels per scanline.
// Both rasters use the same 18px line-box denominator: Chromium spreads a
// 13px glyph over 14 rows where Core Text uses 12, so dividing by each
// raster's own ink span would measure rasterization, not stroke weight.
func pixels(img *image.RGBA, rect image.Rectangle, threshold uint8) metric {
	m := metric{}
	minY, maxY := 1<<30, -1
	for y := rect.Min.Y; y < rect.Max.Y && y < img.Bounds().Dy(); y++ {
		for x := rect.Min.X; x < rect.Max.X && x < img.Bounds().Dx(); x++ {
			r, _, _, _ := img.RGBAAt(x, y).RGBA()
			if uint8(r>>8) < threshold {
				m.ink++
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
		m.height = maxY - minY + 1
	}
	if m.height > 0 {
		m.avg = float32(m.ink) / 18
	}
	return m
}

// outlineHash hashes the painted glyph mask cropped to its own ink bounds.
// Under one rasterizer, equal hashes mean the same face/outline at the same
// size and weight; a different family, face or weight produces a different
// mask. It is the hard face/outline consistency gate.
func outlineHash(img *image.RGBA, rect image.Rectangle, threshold uint8) (string, int) {
	minX, minY, maxX, maxY := 1<<30, 1<<30, -1, -1
	for y := rect.Min.Y; y < rect.Max.Y && y < img.Bounds().Dy(); y++ {
		for x := rect.Min.X; x < rect.Max.X && x < img.Bounds().Dx(); x++ {
			r, _, _, _ := img.RGBAAt(x, y).RGBA()
			if uint8(r>>8) < threshold {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		return "empty", 0
	}
	buf := make([]byte, 0, (maxX-minX+1)*(maxY-minY+1))
	ink := 0
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			r, _, _, _ := img.RGBAAt(x, y).RGBA()
			if uint8(r>>8) < threshold {
				buf = append(buf, 1)
				ink++
			} else {
				buf = append(buf, 0)
			}
		}
	}
	return fmt.Sprintf("%x", sha256.Sum256(buf)), ink
}

func darkest(img *image.RGBA, rect image.Rectangle) uint8 {
	min := uint8(255)
	for y := rect.Min.Y; y < rect.Max.Y && y < img.Bounds().Dy(); y++ {
		for x := rect.Min.X; x < rect.Max.X && x < img.Bounds().Dx(); x++ {
			r, _, _, _ := img.RGBAAt(x, y).RGBA()
			if v := uint8(r >> 8); v < min {
				min = v
			}
		}
	}
	return min
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func baseline(t *testing.T, file string) *image.RGBA {
	f, err := os.Open(filepath.Join("..", "..", file))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	out := image.NewRGBA(img.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			out.Set(x, y, img.At(x, y))
		}
	}
	return out
}

type node struct {
	name, comp, find, text, css string
	rect                        image.Rectangle // upstream crop, soft/light baseline
	nativeX, nativeY            float32         // stable native geometry in the 1440x900 stage
	size                        float32
	weight                      int
	color                       s.Color
	hard                        bool // text node (not an input) used for the face/outline gate
}

func nodes(th tokens.Theme) []node {
	return []node{
		{"approval queue title", "approval-queue", "Publish the pricing page", "Publish the pricing page", "approval-queue.css:13", image.Rect(555, 302, 710, 320), 556, 300, 13, th.WeightMedium, th.FG, true},
		{"permission gate question", "permission-gate", "Allow the agent to edit Figma?", "Allow the agent to edit Figma?", "permission-gate.css:14", image.Rect(576, 316, 790, 332), 580, 313, 14, th.WeightMedium, th.FG, true},
		{"permission gate scope", "permission-gate", "Read frames", "Read frames", "permission-gate.css:20", image.Rect(576, 379, 670, 393), 580, 374, 13.5, th.WeightRegular, th.FG, true},
		{"plan review title", "plan-review", "Plan: redesign the pricing page", "Plan: redesign the pricing page", "plan-review.css:13", image.Rect(556, 287, 770, 304), 558, 287, 13.5, th.WeightMedium, th.FG, true},
		{"permission gate subtitle", "permission-gate", "It needs this to apply the pricing fixes", "It needs this to apply the pricing fixes", "permission-gate.css:15", image.Rect(578, 340, 808, 358), 580, 345.5, 13, th.WeightRegular, th.Muted, false},
		// The step is an input node: fractional caret padding shifts the
		// antialias phase by a few pixels, so it stays raster-only.
		{"plan review step", "plan-review", "Step 1", "Read the pricing frames and the brand tokens", "plan-review.css:19", image.Rect(556, 347, 845, 365), 546, 336.67, 13, th.WeightRegular, th.FG, false},
	}
}

func renderReal(t *testing.T, n node) (*image.RGBA, image.Rectangle, ui.Rect) {
	tt := ui.NewTester(lane1shots.ShotView(tokens.Soft, tokens.Light, n.comp), 1440, 900)
	tt.Frame()
	r, ok := tt.Find(n.find)
	if !ok {
		t.Fatalf("%s: real node %q not found", n.name, n.find)
	}
	if n.find == n.text && !tt.HasText(n.text) {
		t.Fatalf("%s: text %q missing", n.name, n.text)
	}
	return tt.Image(), image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)), r
}

func renderIsolated(t *testing.T, n node, pos ui.Rect) (*image.RGBA, image.Rectangle) {
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(s.Width(1440), s.Height(900))).Children(func() {
			ui.Text(n.text).Style(tokens.Font(tokens.Resolve(tokens.Soft, tokens.Light), n.weight), s.FontSize(n.size), s.FixedLineHeight(pos.H), s.TextColor(n.color), s.Position(s.Absolute), s.Left(pos.X), s.Top(pos.Y))
		})
	}, 1440, 900)
	tt.Frame()
	r, ok := tt.Find(n.text)
	if !ok {
		t.Fatalf("%s: isolated text not found", n.name)
	}
	return tt.Image(), image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
}

// TestLane1FaceOutlineAndTypography is the hard gate: the real node must use
// the same face/outline, size, weight and colour as isolated Inter at the
// upstream CSS values. Both 190 and 220 thresholds are asserted, with ink and
// mean stroke within 15%. Text, layout and state presence are also asserted.
func TestLane1FaceOutlineAndTypography(t *testing.T) {
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	th := tokens.Resolve(tokens.Soft, tokens.Light)
	for _, n := range nodes(th) {
		if !n.hard {
			continue
		}
		real, rr, pos := renderReal(t, n)
		iso, ir := renderIsolated(t, n, pos)
		if got := darkest(real, rr); got != n.color.R {
			t.Errorf("%s (%s): colour R=%d, upstream %d", n.name, n.css, got, n.color.R)
		}
		// Layout: left edge follows the upstream column; native centres a
		// slightly different panel height, so y/x are pinned as stable native
		// geometry and compared to the upstream crop with a documented offset.
		if rr.Min.X < n.rect.Min.X-12 || rr.Min.X > n.rect.Min.X+12 {
			t.Errorf("%s: layout x=%d, upstream crop x=%d", n.name, rr.Min.X, n.rect.Min.X)
		}
		if abs(float32(rr.Min.X)-n.nativeX) > 1 || abs(float32(rr.Min.Y)-n.nativeY) > 1 {
			t.Errorf("%s: native layout moved: got (%d,%d), want (%.0f,%.0f)", n.name, rr.Min.X, rr.Min.Y, n.nativeX, n.nativeY)
		}
		for _, threshold := range []uint8{190, 220} {
			realHash, _ := outlineHash(real, rr, threshold)
			isoHash, _ := outlineHash(iso, ir, threshold)
			if realHash != isoHash {
				t.Errorf("%s (%s, t=%d): face/outline mismatch: real %s isolated %s", n.name, n.css, threshold, realHash[:12], isoHash[:12])
			}
			rm, im := pixels(real, rr, threshold), pixels(iso, ir, threshold)
			dInk := float32(rm.ink-im.ink) / float32(im.ink)
			dAvg := (rm.avg - im.avg) / im.avg
			if dInk < 0 {
				dInk = -dInk
			}
			if dAvg < 0 {
				dAvg = -dAvg
			}
			if dInk > 0.15 || dAvg > 0.15 {
				t.Errorf("%s (%s, t=%d): real-vs-isolated ink %d/%d (%.1f%%), avg %.2f/%.2f (%.1f%%); both must be ≤15%%",
					n.name, n.css, threshold, rm.ink, im.ink, 100*dInk, rm.avg, im.avg, 100*dAvg)
			}
			fmt.Printf("%-26s t=%d real(ink=%4d avg=%5.2f) isolated(ink=%4d avg=%5.2f) dInk=%+5.1f%% dAvg=%+5.1f%% hash=%s\n",
				n.name, threshold, rm.ink, rm.avg, im.ink, im.avg, 100*(float32(rm.ink)-float32(im.ink))/float32(im.ink), 100*(rm.avg-im.avg)/im.avg, realHash[:12])
		}
	}
}

// TestLane1StateCopy asserts the state/label copy of the batch's settled
// demos. Signal-driven states are additionally covered by each package's
// ui.NewTester tests.
func TestLane1StateCopy(t *testing.T) {
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		comp string
		want []string
	}{
		{"approval-queue", []string{"Inbox", "Needs you", "Running", "Done", "Publish the pricing page", "Waiting for your approval", "Approve Publish the pricing page", "Failed: rate limited by Figma", "Retry Export tokens to CSS", "1:43", "0:39"}},
		{"permission-gate", []string{"Allow the agent to edit Figma?", "It needs this to apply the pricing fixes", "Read frames", "Edit frames", "Publish library", "Risky", "For this task", "Allow 2 scopes", "Not now"}},
		{"plan-review", []string{"Plan: redesign the pricing page", "About 4 min", "Click a step to edit it", "Add a step", "Ask for changes", "Approve plan", "Step 1", "Step 5"}},
	}
	for _, c := range cases {
		tt := ui.NewTester(lane1shots.ShotView(tokens.Soft, tokens.Light, c.comp), 1440, 900)
		tt.Frame()
		for _, w := range c.want {
			if !tt.HasText(w) {
				t.Errorf("%s: missing state copy %q in %q", c.comp, w, tt.Texts())
			}
		}
	}
}

// TestLane1UpstreamRasterOnlyTable prints the upstream Chromium raw ink
// difference as a report. It deliberately asserts nothing: TTF vs WOFF2
// raster statistics are not a pass/fail gate under the product's decision.
func TestLane1UpstreamRasterOnlyTable(t *testing.T) {
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	th := tokens.Resolve(tokens.Soft, tokens.Light)
	for _, n := range nodes(th) {
		up := baseline(t, "reference/upstream/"+n.comp+"/soft-light.png")
		real, rr, _ := renderReal(t, n)
		for _, threshold := range []uint8{190, 220} {
			um := pixels(up, n.rect, threshold)
			rm := pixels(real, rr, threshold)
			fmt.Printf("RASTER-ONLY %-26s t=%d upstream(ink=%4d avg=%5.2f) native(ink=%4d avg=%5.2f) dInk=%+6.1f%% dAvg=%+6.1f%%\n",
				n.name, threshold, um.ink, um.avg, rm.ink, rm.avg,
				100*(float32(rm.ink)-float32(um.ink))/float32(um.ink), 100*(rm.avg-um.avg)/um.avg)
		}
	}
}
