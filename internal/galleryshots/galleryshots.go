// Package galleryshots holds the native gallery view and its offscreen
// 1440×900 screenshot exporter. No WebView or display capture is involved:
// ui.Render paints a frame in memory with MyGo's own text and raster stack.
package galleryshots

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/czn574775237/mygo-designme/answer-action-bar"
	"github.com/czn574775237/mygo-designme/approvalqueue"
	"github.com/czn574775237/mygo-designme/attachment-tray"
	"github.com/czn574775237/mygo-designme/composer"
	"github.com/czn574775237/mygo-designme/liveanswer"
	"github.com/czn574775237/mygo-designme/parallelagents"
	"github.com/czn574775237/mygo-designme/permissiongate"
	"github.com/czn574775237/mygo-designme/planreview"
	"github.com/czn574775237/mygo-designme/reasoningtrail"
	"github.com/czn574775237/mygo-designme/response-versions"
	"github.com/czn574775237/mygo-designme/statuspill"
	"github.com/czn574775237/mygo-designme/terminal-stream"
	"github.com/czn574775237/mygo-designme/thinking"
	"github.com/czn574775237/mygo-designme/toast"
	"github.com/czn574775237/mygo-designme/toast-stack"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Selection identifies one of the exported combinations.
type Selection struct {
	Component string
	Style     tokens.Style
	Mode      tokens.Mode
}

// Components are the gallery components, in gallery order.
var Components = []string{
	"status-pill", "thinking", "composer",
	"approval-queue", "permission-gate", "plan-review",
	"attachment-tray", "answer-action-bar", "response-versions",
	"live-answer", "reasoning-trail", "parallel-agents",
	"toast", "toast-stack", "terminal-stream",
}

// Key is suitable for ui.DynamicOn: changing any field rebuilds the stage.
type Key struct {
	Component string
	Style     tokens.Style
	Mode      tokens.Mode
}

func (sel Selection) Key() Key {
	return Key{sel.Component, sel.Style, sel.Mode}
}

// Demo makes the settled state of one component. The copy matches the
// upstream demo pages at the moments used for the Playwright baselines.
func Demo(t tokens.Theme, component string) {
	switch component {
	case "status-pill":
		statuspill.New(t, statuspill.Props{
			Variant:   statuspill.Pill,
			State:     statuspill.Reading,
			Label:     "Reading Figma frames",
			Meta:      "1 of 4",
			NoShimmer: true,
		})
	case "thinking":
		thinking.New(t, thinking.Props{
			Steps: []thinking.Step{
				{Key: "1", Label: "Open Pricing v4 in Figma", State: thinking.Done, Result: "6 frames", Time: "1.3s"},
				{Key: "2", Label: "Read the spacing tokens", State: thinking.Done, Result: "tokens.css, 9 spacing values", Time: "1.2s"},
				{Key: "3", Label: "Measure the plan cards", State: thinking.Done, Result: "Off the 8px grid", Time: "4.3s"},
				{Key: "4", Label: "Check text contrast", State: thinking.Done, Result: "All 14 text pairs pass AA", Time: "1.1s"},
				{Key: "5", Label: "Plan the fix", State: thinking.Done, Result: "About 3 minutes of work", Time: "1.2s"},
			},
			Running: false,
			Summary: "3 cards to fix, 2 changes planned",
		})
	case "composer":
		bubbles := []composer.Bubble{
			{
				Role:        "user",
				Text:        "Tighten the spacing on the plan cards",
				Attachments: []composer.Attachment{{Key: "frame", Label: "Pricing / Desktop", Icon: "clip", Status: composer.StatusReady}},
			},
		}
		// At the validated baseline moment Blueprint has not reached the
		// agent reply; Soft and Studio have.
		if t.Style != tokens.Blueprint {
			bubbles = append(bubbles, composer.Bubble{Role: "agent", Text: "On it. I'll make the changes on a new page in Pricing v4."})
		}
		composer.New(t, composer.Props{
			Contexts:    []composer.Option{{Value: "v4", Label: "Pricing v4", Icon: "frame"}},
			Context:     "v4",
			Mode:        "edit",
			ShowDictate: true,
			Bubbles:     bubbles,
		})
	case "approval-queue":
		approvalqueue.New(t, approvalqueue.StageProps(t))
	case "permission-gate":
		permissiongate.New(t, permissiongate.StageProps(t))
	case "plan-review":
		planreview.New(t, planreview.StageProps(t))
	case "attachment-tray":
		attachmenttray.New(t, attachmenttray.StageProps(t))
	case "answer-action-bar":
		answeractionbar.New(t, answeractionbar.StageProps(t))
	case "response-versions":
		responseversions.New(t, responseversions.StageProps(t))
	case "live-answer":
		liveanswer.New(t, liveanswer.StageProps(t))
	case "reasoning-trail":
		reasoningtrail.New(t, reasoningtrail.StageProps(t))
	case "parallel-agents":
		parallelagents.New(t, parallelagents.StageProps(t))
	case "toast":
		toast.New(t, toast.StageProps(t))
	case "toast-stack":
		toaststack.New(t, toaststack.StageProps(t))
	case "terminal-stream":
		terminalstream.New(t, terminalstream.StageProps(t))
	default:
		panic("galleryshots: unknown component " + component)
	}
}

// ShotView is the exact view rasterized for both the gallery stage and the
// exported PNGs: a 1440×900 page with the component centred in a 440px stage.
func ShotView(sel Selection) func() {
	t := tokens.Resolve(sel.Style, sel.Mode)
	return func() {
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Page),
			s.Font(t.Sans), s.FontSize(14), s.TextColor(t.FG),
			s.Align(s.Center), s.Justify(s.Center),
		)).Children(func() {
			ui.Box().Style(s.Of(s.Width(440), s.Align(s.Center))).Children(func() {
				Demo(t, sel.Component)
			})
		})
	}
}

// Render paints one 1440×900 frame offscreen.
func Render(sel Selection) *image.RGBA {
	return ui.Render(ShotView(sel), 1440, 900, 1)
}

// WriteShots exports all combinations under outDir, in
// <component>/<style>-<mode>.png form.
func WriteShots(outDir string) error {
	for _, name := range Components {
		if err := os.MkdirAll(filepath.Join(outDir, name), 0o755); err != nil {
			return err
		}
	}
	for _, style := range []tokens.Style{tokens.Blueprint, tokens.Soft, tokens.Studio} {
		for _, mode := range []tokens.Mode{tokens.Light, tokens.Dark} {
			for _, name := range Components {
				sel := Selection{Component: name, Style: style, Mode: mode}
				img := Render(sel)
				path := filepath.Join(outDir, name, fmt.Sprintf("%s-%s.png", style, mode))
				f, err := os.Create(path)
				if err != nil {
					return err
				}
				err = png.Encode(f, img)
				if cerr := f.Close(); err == nil {
					err = cerr
				}
				if err != nil {
					return fmt.Errorf("%s: %w", path, err)
				}
				fmt.Println("wrote", path)
			}
		}
	}
	return nil
}
