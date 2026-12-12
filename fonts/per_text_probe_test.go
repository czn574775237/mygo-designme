package fonts

import (
	"testing"

	"github.com/czn574775237/mygo-designme/composer"
	"github.com/czn574775237/mygo-designme/thinking"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// inkSpan returns the left edge and painted width of the dark pixels inside
// a text box. Text advance and ink differ by font family, so equality with
// an explicit s.Font("Inter") render proves which face was actually used.
func inkSpan(tt *ui.Tester, r ui.Rect, threshold uint32) (int, int) {
	img := tt.Image()
	minX, maxX := 1<<30, -1
	x0, y0 := int(r.X)-2, int(r.Y)-2
	x1, y1 := int(r.X+r.W)+2, int(r.Y+r.H)+2
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > img.Bounds().Dx() {
		x1 = img.Bounds().Dx()
	}
	if y1 > img.Bounds().Dy() {
		y1 = img.Bounds().Dy()
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rr, _, _, _ := img.RGBAAt(x, y).RGBA()
			if rr < threshold<<8 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if maxX < 0 {
		return 0, 0
	}
	return minX, maxX - minX + 1
}

// TestPerTextFace checks the sites the product flagged: thinking step label
// and time, and the composer TextArea placeholder. Each is compared with
// the same string rendered by an isolated Inter Regular text node.
func TestPerTextFace(t *testing.T) {
	if err := Register(); err != nil {
		t.Fatal(err)
	}
	th := tokens.Resolve(tokens.Soft, tokens.Light)

	type site struct {
		name, text string
		size       float32
		tt         *ui.Tester
		find       string
	}
	sites := []site{
		{"thinking step label", "Open Pricing v4 in Figma", 14, nil, "Open Pricing v4 in Figma"},
		{"thinking step time", "1.3s", 12, nil, "1.3s"},
		{"composer placeholder", "Ask the design agent, or attach a frame", 14, nil, "Message"},
	}

	thinkingTester := ui.NewTester(func() {
		thinking.New(th, thinking.Props{Steps: []thinking.Step{
			{Key: "1", Label: "Open Pricing v4 in Figma", State: thinking.Done, Result: "6 frames", Time: "1.3s"},
		}})
	}, 700, 300)
	thinkingTester.Frame()
	composerTester := ui.NewTester(func() { composer.New(th, composer.Props{}) }, 700, 300)
	composerTester.Frame()

	for i := range sites {
		if i < 2 {
			sites[i].tt = thinkingTester
		} else {
			sites[i].tt = composerTester
		}
	}

	for _, site := range sites {
		r, ok := site.tt.Find(site.find)
		if !ok {
			t.Fatalf("%s: %q not found", site.name, site.find)
		}
		_, actual := inkSpan(site.tt, r, 200)

		ref := ui.NewTester(func() {
			ui.Text(site.text).Style(s.Font("Inter"), s.FontSize(site.size), s.FontWeight(400), s.TextColor(s.RGB(0, 0, 0)))
		}, 700, 80)
		ref.Frame()
		rr, ok := ref.Find(site.text)
		if !ok {
			t.Fatalf("%s: reference text not found", site.name)
		}
		_, want := inkSpan(ref, rr, 200)
		t.Logf("%-22s actual=%d Inter=%d", site.name, actual, want)
		if actual != want {
			t.Errorf("%s: ink width %d, Inter Regular renders %d", site.name, actual, want)
		}
	}
}
