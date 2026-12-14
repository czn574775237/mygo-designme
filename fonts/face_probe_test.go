package fonts

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestFaceSelection is the minimal native probe for weight selection: the
// same string is rendered with s.Font("Inter") and each weight, then the
// painted ink is measured. Distinct ink proves distinct registered faces.
func TestFaceSelection(t *testing.T) {
	if err := Register(); err != nil {
		t.Fatal(err)
	}
	weights := []struct {
		name   string
		weight s.Weight
	}{
		{"Regular", s.Regular}, {"Medium", s.Medium}, {"Semibold", s.Semibold}, {"Bold", s.Bold},
	}
	const text = "Checking the pricing page"
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Gap(16), s.Padding(8)).Children(func() {
			for _, w := range weights {
				ui.Text(text).Style(s.Font("Inter"), s.FontSize(20), s.FontWeight(w.weight), s.TextColor(s.RGB(0, 0, 0)))
			}
		})
	}, 600, 240)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	inks := make([]int, 0, len(weights))
	lasts := make([]int, 0, len(weights))
	for i, w := range weights {
		y0, y1 := 8+i*40, 8+i*40+32
		ink, inkX := 0, 0
		for y := y0; y < y1 && y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				c := img.At(x, y).(interface {
					RGBA() (uint32, uint32, uint32, uint32)
				})
				r, _, _, _ := c.RGBA()
				if r < 0x8000 {
					ink++
					if x > inkX {
						inkX = x
					}
				}
			}
		}
		fmt.Printf("%-8s ink=%5d lastX=%d\n", w.name, ink, inkX)
		inks = append(inks, ink)
		lasts = append(lasts, inkX)
	}
	// Ink alone proves the face: a heavier face paints more dark pixels.
	// lastX is printed for diagnosis only: Inter Medium's advances round to
	// the same right edge as Regular's at 20px, so a wider span is not a
	// property every heavier weight has.
	for i := 1; i < len(inks); i++ {
		if inks[i] <= inks[i-1] {
			t.Fatalf("weight %s did not select a heavier registered face: ink=%v lastX=%v", weights[i].name, inks, lasts)
		}
	}
}
