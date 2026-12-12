package toast_test

import (
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/czn574775237/mygo-designme/fonts"
	"github.com/czn574775237/mygo-designme/terminal-stream"
	"github.com/czn574775237/mygo-designme/toast"
	"github.com/czn574775237/mygo-designme/toast-stack"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type fontMetric struct {
	ink, height int
	avg         float32
}

// fontMetrics counts painted pixels in rect. Threshold 190 is the core-ink
// cut; 220 is the strict face-identity cut used by E0. Mean painted pixels
// per scanline is a stroke measure, not advance width.
func fontMetrics(img *image.RGBA, rect image.Rectangle, threshold uint8) fontMetric {
	m := fontMetric{}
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
		m.avg = float32(m.ink) / float32(m.height)
	}
	return m
}

func nodeRect(tt *ui.Tester, r ui.Rect) image.Rectangle {
	return image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
}

func lane4PNG(t *testing.T, path string) *image.RGBA {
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

type auditNode struct {
	component, name, text, file string
	rect                        image.Rectangle
	size                        float32
	weight                      int
	color                       s.Color
	view                        func(tokens.Theme) func()
}

func diff(a, b fontMetric) (float32, float32) {
	if b.ink == 0 || b.avg == 0 {
		return 0, 0
	}
	di := float32(a.ink-b.ink) / float32(b.ink)
	da := (a.avg - b.avg) / b.avg
	if di < 0 {
		di = -di
	}
	if da < 0 {
		da = -da
	}
	return di, da
}

// TestLane4FontAudit is the E0-basis per-node audit. It renders the real
// component with ui.NewTester, locates each node with tt.Find, and compares
// core-ink (190) and strict-ink (220) counts and mean stroke with the exact
// upstream soft/light crop. An isolated Inter render at the same upstream
// size/weight/color is measured at 220 to prove the real node uses that face.
func TestLane4FontAudit(t *testing.T) {
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	th := tokens.Resolve(tokens.Soft, tokens.Light)
	nodes := []auditNode{
		{"toast", "title", "Slide 7 doesn’t match", "reference/upstream/toast/soft-light.png", image.Rect(545, 405, 755, 416), 13, th.WeightMedium, th.FG, toast.StageDemo},
		{"toast", "description", "The sheet says 41k, not 14k", "reference/upstream/toast/soft-light.png", image.Rect(548, 423, 782, 434), 12, th.WeightRegular, th.Muted, toast.StageDemo},
		{"toast", "Skip button", "Skip", "reference/upstream/toast/soft-light.png", image.Rect(769, 473, 807, 501), 12.5, th.WeightMedium, th.FG, toast.StageDemo},

		{"toast-stack", "top title", "12 slides ready", "reference/upstream/toast-stack/soft-light.png", image.Rect(622, 313, 713, 325), 13, th.WeightMedium, th.FG, toaststack.StageDemo},
		{"toast-stack", "top description", "Q3 planning deck", "reference/upstream/toast-stack/soft-light.png", image.Rect(622, 332, 822, 343), 12, th.WeightRegular, th.Muted, toaststack.StageDemo},
		{"toast-stack", "Undo button", "Undo", "reference/upstream/toast-stack/soft-light.png", image.Rect(790, 380, 832, 409), 12.5, th.WeightMedium, th.FG, toaststack.StageDemo},
		{"toast-stack", "middle title", "Frames synced", "reference/upstream/toast-stack/soft-light.png", image.Rect(578, 452, 672, 464), 13, th.WeightMedium, th.FG, toaststack.StageDemo},
		{"toast-stack", "middle description", "6 frames from Pricing.fig", "reference/upstream/toast-stack/soft-light.png", image.Rect(578, 469, 854, 482), 12, th.WeightRegular, th.Muted, toaststack.StageDemo},
		{"toast-stack", "View diff button", "View diff", "reference/upstream/toast-stack/soft-light.png", image.Rect(831, 601, 882, 611), 12.5, th.WeightMedium, th.FG, toaststack.StageDemo},

		{"terminal-stream", "Passed tag", "Passed", "reference/upstream/terminal-stream/soft-light.png", image.Rect(646, 266, 687, 277), 12, th.WeightRegular, th.FG2, terminalstream.StageDemo},
		{"terminal-stream", "Exit tag", "Exit 1", "reference/upstream/terminal-stream/soft-light.png", image.Rect(848, 399, 890, 410), 11.5, th.WeightMedium, th.Bad, terminalstream.StageDemo},
		{"terminal-stream", "fold button", "Show 3 more lines", "reference/upstream/terminal-stream/soft-light.png", image.Rect(558, 421, 663, 430), 12, th.WeightRegular, th.Muted, terminalstream.StageDemo},
		{"terminal-stream", "agent note", "The test expects whole dollars, but formatPrice always adds cents. Dropping them for round amounts.", "reference/upstream/terminal-stream/soft-light.png", image.Rect(540, 534, 924, 566), 12.5, th.WeightRegular, th.FG2, terminalstream.StageDemo},
		{"terminal-stream", "summary", "Ran 3 commands", "reference/upstream/terminal-stream/soft-light.png", image.Rect(541, 629, 646, 641), 13, th.WeightRegular, th.FG, terminalstream.StageDemo},
	}

	fmt.Println("| Component | Node | Upstream 190 ink/avg | Real 190 ink/avg | Δ190 ink/avg | Upstream 220 ink/avg | Real 220 ink/avg | Δ220 ink/avg | Isolated 220 ink/avg | Δiso/up 220 |")
	fmt.Println("| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |")
	for _, n := range nodes {
		up := lane4PNG(t, n.file)
		up190, up220 := fontMetrics(up, n.rect, 190), fontMetrics(up, n.rect, 220)
		tt := ui.NewTester(n.view(th), 1440, 900)
		tt.Frame()
		r, ok := tt.Find(n.text)
		if !ok {
			t.Errorf("%s/%s: tt.Find(%q) failed", n.component, n.name, n.text)
			continue
		}
		nat190, nat220 := fontMetrics(tt.Image(), nodeRect(tt, r), 190), fontMetrics(tt.Image(), nodeRect(tt, r), 220)
		iso := ui.NewTester(func() {
			ui.Text(n.text).Style(tokens.Font(th, n.weight), s.FontSize(n.size), s.TextColor(n.color), s.Width(384))
		}, 1000, 160)
		iso.Frame()
		ir, ok := iso.Find(n.text)
		if !ok {
			t.Errorf("%s/%s: isolated tt.Find failed", n.component, n.name)
			continue
		}
		iso220 := fontMetrics(iso.Image(), nodeRect(iso, ir), 220)

		d190i, d190a := diff(nat190, up190)
		d220i, d220a := diff(nat220, up220)
		dIUi, dIUa := diff(iso220, up220)
		fmt.Printf("| %s | %s | %d/%.2f | %d/%.2f | %+.1f%%/%+.1f%% | %d/%.2f | %d/%.2f | %+.1f%%/%+.1f%% | %d/%.2f | %+.1f%%/%+.1f%% |\n",
			n.component, n.name, up190.ink, up190.avg, nat190.ink, nat190.avg,
			100*(float32(nat190.ink)-float32(up190.ink))/max(float32(up190.ink), 1), 100*(nat190.avg-up190.avg)/max(up190.avg, 1),
			up220.ink, up220.avg, nat220.ink, nat220.avg,
			100*(float32(nat220.ink)-float32(up220.ink))/max(float32(up220.ink), 1), 100*(nat220.avg-up220.avg)/max(up220.avg, 1),
			iso220.ink, iso220.avg, 100*dIUi, 100*dIUa)

		// A tinted chip background is darker than 220 on its red channel,
		// so it is counted as ink; those rows are reported, not gated.
		tinted := n.name == "Passed tag" || n.name == "Exit tag"
		if !tinted && up190.ink > 0 && (d190i > 0.15 || d190a > 0.15) {
			t.Errorf("%s/%s core-ink: ink %.1f%% avg %.1f%% (limit 15%%)", n.component, n.name, 100*d190i, 100*d190a)
		}
		if !tinted && up220.ink > 0 && (d220i > 0.15 || d220a > 0.15) {
			t.Errorf("%s/%s strict-ink: ink %.1f%% avg %.1f%% (limit 15%%)", n.component, n.name, 100*d220i, 100*d220a)
		}
		// E0's 220 face proof: an isolated Inter 400 render at the exact
		// upstream size and color must match the upstream crop within 15%.
		if n.weight == th.WeightRegular && !tinted && up220.ink > 0 && (dIUi > 0.15 || dIUa > 0.15) {
			t.Errorf("%s/%s Inter 400 identity: isolated ink %.1f%% avg %.1f%% vs upstream (limit 15%%)", n.component, n.name, 100*dIUi, 100*dIUa)
		}
	}
}

func max(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
