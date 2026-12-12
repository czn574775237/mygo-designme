// Package motion maps DesignMe's CSS easing and duration tokens onto
// MyGo's native transitions.
package motion

import (
	"time"

	"github.com/czn574775237/mygo-designme/tokens"
	"github.com/egoist/mygo/ui"
)

// Ease returns the native easing for a theme's --dm-ease token.
func Ease(t tokens.Theme) ui.Easing {
	switch t.Style {
	case tokens.Blueprint:
		return ui.CubicBezier(0.65, 0, 0.25, 1)
	case tokens.Studio:
		return ui.CubicBezier(0.23, 1, 0.32, 1)
	}
	return ui.CubicBezier(0.22, 1, 0.36, 1)
}

func ms(v string) time.Duration {
	switch v {
	case ".14s":
		return 140 * time.Millisecond
	case ".3s":
		return 300 * time.Millisecond
	case ".44s":
		return 440 * time.Millisecond
	case ".22s":
		return 220 * time.Millisecond
	case ".34s":
		return 340 * time.Millisecond
	case ".45s":
		return 450 * time.Millisecond
	case ".56s":
		return 560 * time.Millisecond
	case ".7s":
		return 700 * time.Millisecond
	case ".16s":
		return 160 * time.Millisecond
	case ".06s":
		return 60 * time.Millisecond
	case ".26s":
		return 260 * time.Millisecond
	case ".36s":
		return 360 * time.Millisecond
	case ".12s":
		return 120 * time.Millisecond
	}
	return 220 * time.Millisecond
}

// Animation resolves one of the CSS duration tokens.
func Animation(t tokens.Theme, which string) ui.Animation {
	var d string
	switch which {
	case "fast":
		d = t.DurationFast
	case "in":
		d = t.DurationIn
	case "out":
		d = t.DurationOut
	case "press":
		d = t.DurationPress
	case "glide":
		d = t.DurationGlide
	case "slow":
		d = t.DurationSlow
	default:
		d = t.Duration
	}
	return ui.Animation{Duration: ms(d), Ease: Ease(t)}
}

// Transition returns a native transition with the flags the caller needs.
func Transition(t tokens.Theme, which string, flags ui.Transition) *ui.Transition {
	flags.Animation = Animation(t, which)
	return &flags
}

// ExactDesign returns the upstream CSS duration in ms for a named effect.
func ExactDuration(t tokens.Theme, name string) time.Duration {
	switch name {
	case "status-state-out":
		return 180 * time.Millisecond
	case "status-state-in":
		return 320 * time.Millisecond
	case "status-morph":
		return 170 * time.Millisecond
	case "status-morph-total":
		return 430 * time.Millisecond
	case "status-progress":
		return 800 * time.Millisecond
	case "step-enter":
		if t.Style == tokens.Studio {
			return 560 * time.Millisecond
		}
		if t.Style == tokens.Blueprint {
			return 220 * time.Millisecond
		}
		return 460 * time.Millisecond
	case "halo":
		return 1800 * time.Millisecond
	case "word":
		return 420 * time.Millisecond
	case "menu-row":
		return 30 * time.Millisecond
	}
	return Animation(t, "base").Duration
}
