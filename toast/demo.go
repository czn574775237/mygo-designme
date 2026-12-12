package toast

import (
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GalleryDemo is the settled baseline moment: the check stopped on slide 7,
// so the card is the problem with its fix. The copy is the upstream demo's.
func GalleryDemo(t tokens.Theme) {
	New(t, Props{
		DefaultStepsOpen: false,
		NoMotion:         true,
		Countdown:        0,
		Toast: &Data{
			ID:          "job",
			Status:      Error,
			Title:       "Slide 7 doesn’t match",
			Description: "The sheet says 41k, not 14k",
			Steps: []Step{
				{Label: "Read the notes", Status: Done},
				{Label: "Outline 12 slides", Status: Done},
				{Label: "Draft the slides", Status: Done, Detail: "12 of 12"},
				{Label: "Check the numbers", Status: Failed, Detail: "Slide 7"},
			},
			Actions: []Action{
				{Label: "Skip", Variant: Secondary},
				{Label: "Fix slide 7", Variant: Primary},
			},
			Announce: "Slide 7 doesn’t match the sheet. Fix slide 7 or skip it.",
			Deck:     &Deck{Phase: DeckChecking, Slides: 12, Made: 12, Active: 6, Flagged: 6},
		},
	})
}

// StageDemo is the 440px centred stage used by the native shot exporter.
// The coordinator registers GalleryDemo in the shared gallery after merge.
func StageDemo(t tokens.Theme) func() {
	return func() {
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Page),
			s.Font(t.Sans), s.FontSize(14), s.TextColor(t.FG),
			s.Align(s.Center), s.Justify(s.Center),
		)).Children(func() {
			ui.Box().Style(s.Of(s.Width(440), s.Align(s.Center))).Children(func() {
				GalleryDemo(t)
			})
		})
	}
}
