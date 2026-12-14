// Command pixeldiff compares a component's native render with the pinned
// upstream stage screenshot and prints how far apart they are.
//
//	go run ./cmd/pixeldiff -component model-picker -style soft -theme light
//	go run ./cmd/pixeldiff -all
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/czn574775237/mygo-designme/internal/catalog"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	var (
		component = flag.String("component", "", "component slug")
		styleName = flag.String("style", "soft", "blueprint, soft or studio")
		themeName = flag.String("theme", "light", "light or dark")
		all       = flag.Bool("all", false, "compare every component with a reference")
		out       = flag.String("out", "", "write the annotated diff there")
		threshold = flag.Int("threshold", 16, "per-channel difference that counts as a mismatch")
		align     = flag.Bool("align", true, "search the offset that best lines the two frames up")
		aPath     = flag.String("a", "", "first PNG to compare")
		bPath     = flag.String("b", "", "second PNG to compare")
		aDir      = flag.String("a-dir", "", "directory of PNGs to compare")
		bDir      = flag.String("b-dir", "", "directory holding the matching PNGs")
		maxBad    = flag.Float64("max", 100, "fail when a comparison exceeds this mismatch percentage")
	)
	flag.Parse()

	if *aPath != "" || *bPath != "" {
		if *aPath == "" || *bPath == "" {
			fmt.Fprintln(os.Stderr, "need both -a and -b")
			os.Exit(2)
		}
		comparePair(*aPath, *bPath, *threshold, *align, *maxBad, false)
		return
	}
	if *aDir != "" || *bDir != "" {
		if *aDir == "" || *bDir == "" {
			fmt.Fprintln(os.Stderr, "need both -a-dir and -b-dir")
			os.Exit(2)
		}
		compareDirs(*aDir, *bDir, *threshold, *align, *maxBad)
		return
	}

	style, mode := parseStyle(*styleName), parseMode(*themeName)
	if !*all && *component == "" {
		fmt.Fprintln(os.Stderr, "need -component or -all")
		os.Exit(2)
	}

	type row struct {
		name            string
		ratio, meanDiff float64
		dx, dy          int
	}
	var rows []row
	for _, e := range catalog.Entries() {
		if !*all && e.Name != *component {
			continue
		}
		refPath := filepath.Join("reference", "upstream", e.Name, style.String()+"-"+mode.String()+".png")
		ref, err := load(refPath)
		if err != nil {
			if !*all {
				fmt.Fprintf(os.Stderr, "%s: %v\n", e.Name, err)
				os.Exit(1)
			}
			continue
		}
		got := render(e, style, mode, ref.Bounds().Dx(), ref.Bounds().Dy())
		dx, dy := 0, 0
		if *align {
			got, dx, dy = bestOffset(got, ref)
		}
		ratio, mean := diff(got, ref, uint8(*threshold))
		rows = append(rows, row{e.Name, ratio, mean, dx, dy})
		if *out != "" {
			writeDiff(*out, got, ref, uint8(*threshold))
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ratio > rows[j].ratio })
	for _, r := range rows {
		fmt.Printf("%-22s mismatch %6.2f%%  mean |d| %5.1f/255  offset %+d,%+d\n", r.name, r.ratio*100, r.meanDiff, r.dx, r.dy)
	}
}

// comparePair reports one pair of PNGs; it exits with status 1 when the
// mismatch is over maxBad (unless maxBad is 100 or more).
func comparePair(aPath, bPath string, threshold int, align bool, maxBad float64, quiet bool) {
	a, err := load(aPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", aPath, err)
		os.Exit(1)
	}
	b, err := load(bPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", bPath, err)
		os.Exit(1)
	}
	dx, dy := 0, 0
	if align {
		a, dx, dy = bestOffset(a, b)
	}
	ratio, mean := diff(a, b, uint8(threshold))
	if !quiet || ratio*100 > maxBad {
		fmt.Printf("%-52s mismatch %6.2f%%  mean |d| %5.1f/255  offset %+d,%+d\n", bPath, ratio*100, mean, dx, dy)
	}
	if maxBad < 100 && ratio*100 > maxBad {
		os.Exit(1)
	}
}

// compareDirs compares every PNG under aDir with the file at the same
// relative path under bDir. Missing reference files are counted as failures
// only when no file matches; the command exits 1 if any comparison is over
// maxBad.
func compareDirs(aDir, bDir string, threshold int, align bool, maxBad float64) {
	var files []string
	err := filepath.Walk(aDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".png") {
			return nil
		}
		rel, err := filepath.Rel(aDir, path)
		if err != nil {
			return err
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	sort.Strings(files)
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "no PNGs under", aDir)
		os.Exit(1)
	}
	worst, worstName, missing := 0.0, "", 0
	failed := false
	for _, rel := range files {
		aPath, bPath := filepath.Join(aDir, rel), filepath.Join(bDir, rel)
		if _, err := os.Stat(bPath); err != nil {
			missing++
			fmt.Printf("%-52s missing\n", bPath)
			continue
		}
		a, err := load(aPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", aPath, err)
			failed = true
			continue
		}
		b, err := load(bPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", bPath, err)
			failed = true
			continue
		}
		dx, dy := 0, 0
		if align {
			a, dx, dy = bestOffset(a, b)
		}
		ratio, mean := diff(a, b, uint8(threshold))
		fmt.Printf("%-52s mismatch %6.2f%%  mean |d| %5.1f/255  offset %+d,%+d\n", bPath, ratio*100, mean, dx, dy)
		if ratio*100 > worst {
			worst, worstName = ratio*100, rel
		}
		if maxBad < 100 && ratio*100 > maxBad {
			failed = true
		}
	}
	fmt.Printf("\n%d pairs, %d missing, worst %.2f%% (%s)\n", len(files)-missing, missing, worst, worstName)
	if failed || (maxBad < 100 && missing > 0) {
		os.Exit(1)
	}
}

func parseStyle(s string) tokens.Style {
	switch strings.ToLower(s) {
	case "blueprint":
		return tokens.Blueprint
	case "studio":
		return tokens.Studio
	}
	return tokens.Soft
}

func parseMode(m string) tokens.Mode {
	if strings.ToLower(m) == "dark" {
		return tokens.Dark
	}
	return tokens.Light
}

func load(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

// render draws the demo alone at the reference's size, on the theme page.
func render(e catalog.Entry, style tokens.Style, mode tokens.Mode, w, h int) image.Image {
	t := tokens.Resolve(style, mode)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Page))).Children(func() {
			ui.Column().Style(s.Of(s.Width(440), s.Align(s.Start))).Children(func() {
				e.Demo(t)
			})
		})
	}, float32(w), float32(h))
	tt.Frame()
	return tt.Image()
}

// diff returns the share of pixels whose channels differ by more than
// threshold, and the mean absolute channel difference.
// shifted is a render plus the translation that best matched the reference.
// bestOffset lines the two frames up by their content bounding boxes, so a diff
// measures style rather than placement. The render is copied onto a canvas the
// reference's size, filled with the render's own background.
func bestOffset(got, ref image.Image) (image.Image, int, int) {
	g := contentBox(got)
	r := contentBox(ref)
	dx, dy := r.Min.X-g.Min.X, r.Min.Y-g.Min.Y
	rb := ref.Bounds()
	canvas := image.NewRGBA(rb)
	bg := color.RGBAModel.Convert(got.At(got.Bounds().Min.X, got.Bounds().Min.Y)).(color.RGBA)
	draw.Draw(canvas, rb, &image.Uniform{bg}, image.Point{}, draw.Src)
	for y := rb.Min.Y; y < rb.Max.Y; y++ {
		for x := rb.Min.X; x < rb.Max.X; x++ {
			sx, sy := x-dx, y-dy
			if !image.Pt(sx, sy).In(got.Bounds()) {
				continue
			}
			canvas.Set(x, y, got.At(sx, sy))
		}
	}
	return canvas, dx, dy
}

// contentBox is the box of pixels that differ from the frame's corner colour.
func contentBox(img image.Image) image.Rectangle {
	b := img.Bounds()
	bg := color.RGBAModel.Convert(img.At(b.Min.X, b.Min.Y)).(color.RGBA)
	box := image.Rectangle{Min: image.Pt(b.Max.X, b.Max.Y), Max: image.Pt(b.Min.X, b.Min.Y)}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if maxChannelDelta(color.RGBAModel.Convert(img.At(x, y)).(color.RGBA), bg) > 2 {
				box.Min.X = min(box.Min.X, x)
				box.Min.Y = min(box.Min.Y, y)
				box.Max.X = max(box.Max.X, x+1)
				box.Max.Y = max(box.Max.Y, y+1)
			}
		}
	}
	if box.Max.X <= box.Min.X {
		return b
	}
	return box
}

// diff returns the share of pixels whose channels differ by more than
// threshold, and the mean absolute channel difference.
func diff(a, b image.Image, threshold uint8) (ratio, mean float64) {
	rect := b.Bounds()
	n := rect.Dx() * rect.Dy()
	if n == 0 {
		return 0, 0
	}
	var bad, total int64
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			ca, cb := color.RGBAModel.Convert(a.At(x, y)).(color.RGBA), color.RGBAModel.Convert(b.At(x, y)).(color.RGBA)
			d := maxChannelDelta(ca, cb)
			total += int64(d)
			if d > threshold {
				bad++
			}
		}
	}
	return float64(bad) / float64(n), float64(total) / float64(n*3)
}

func maxChannelDelta(a, b color.RGBA) uint8 {
	return max(abe(a.R, b.R), max(abe(a.G, b.G), abe(a.B, b.B)))
}

func abe(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

// writeDiff paints the reference grey and marks mismatched pixels in red.
func writeDiff(path string, got, ref image.Image, threshold uint8) {
	rect := ref.Bounds()
	dst := image.NewRGBA(rect)
	draw.Draw(dst, rect, ref, rect.Min, draw.Src)
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			ca := color.RGBAModel.Convert(got.At(x, y)).(color.RGBA)
			cb := color.RGBAModel.Convert(ref.At(x, y)).(color.RGBA)
			if maxChannelDelta(ca, cb) > threshold {
				dst.SetRGBA(x, y, color.RGBA{255, 0, 0, 255})
			}
		}
	}
	f, err := os.Create(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	defer f.Close()
	_ = pngEncode(f, dst)
}
