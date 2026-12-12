# Motion parity (E0 gate)

This is the motion evidence for the three E0 components. Static screenshots
are **not** used as motion proof. Each scenario has an upstream recording, a
native recording, an eight-frame strip and a timing JSON.

- Upstream source: `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`,
  served locally as a static site, no build step required. Captured with
  Chromium via CDP `Page.startScreencast` (`everyNthFrame: 1`) at a
  1440×900 viewport, Soft/light, with the site chrome hidden.
- Native source: `github.com/czn574775237/mygo-designme` at this commit, MyGo
  `v1.0.0-beta.12`. Captured with `ui.NewTester`'s virtual 60fps clock; each
  frame is painted by MyGo's own renderer and encoded with `image/png`.
- Videos are encoded with ffmpeg at 60fps from the captured frames. The native
  clock is exactly 60fps. The upstream screencast emitted frames at the
  measured rates below; they are resampled to 60fps for playback and the
  measured rate is kept in each `timing.json`. No 60fps claim is made for the
  upstream capture where the browser did not emit 60fps.
- Regenerate: `go run ./cmd/motionproof`; upstream script is recorded in the
  coordinator task artifacts (temporary capture harness, not a repo dependency).

## DesignMe motion tokens and their MyGo mapping

| Token | CSS value | MyGo mapping |
| --- | --- | --- |
| `--dm-t-fast` | `.22s` | `motion.Animation(t,"fast")` → 220ms Soft/Studio, 140ms Blueprint |
| `--dm-t` | `.45s` | 450ms Soft, 340ms Studio, 300ms Blueprint |
| `--dm-t-slow` | `.7s` | 700ms Soft, 560ms Studio, 440ms Blueprint |
| `--dm-t-in` | `.36s` | 360ms Soft, 340ms Studio, 220ms Blueprint |
| `--dm-t-out` | `.16s` | 160ms Soft, 220ms Studio, 120ms Blueprint |
| `--dm-t-press` | `.06s` | 60ms |
| `--dm-t-glide` | `.26s` | 260ms Soft, 220ms Studio, 160ms Blueprint |
| `--dm-ease` | `cubic-bezier(.22,1,.36,1)` | `ui.CubicBezier(.22,1,.36,1)` (Soft) |
| Studio ease | `cubic-bezier(.23,1,.32,1)` | `ui.CubicBezier(.23,1,.32,1)` |
| Blueprint ease | `cubic-bezier(.65,0,.25,1)` | `ui.CubicBezier(.65,0,.25,1)` |

Transitions use `ui.Animate(&ui.Transition{...})`; never a per-frame redraw
loop. Shimmer, halo and spinner loops use `ui.Keyframes`/`ui.LiveOpacity`,
or `ui.Spinner`, which repaint only the widget. Less-motion behavior is
delegated to MyGo's `Preferences.ReduceMotion`: transitions and spinners
stop moving while fades remain, as the toolkit specifies.

## Scenario table

| Component / scenario | Upstream frames (measured fps) | Native frames (60fps) | Verdict |
| --- | --- | --- | --- |
| status-pill / pill-bar | 24 (18.3) | 90 | shape morph present both sides; upstream emits few frames in headless screencast |
| status-pill / state-loop | 367 (45.2) | 120 | all six states exercised natively; upstream demo cycles during the capture |
| status-pill / hover-press | 29 (34.4) | 90 | hover/press captured both sides |
| thinking / fold-unfold | 136 (41.9) | 120 | collapse present both sides |
| thinking / step-loop | 522 (51.9) | 120 | step enter, running halo and completion captured |
| thinking / hover-press | 48 (50.4) | 90 | hover/press captured both sides |
| composer / mode-switch | 78 (35.0) | 90 | menu open + pick captured both sides |
| composer / send-hover-press | 23 (37.9) | 90 | hover/press captured; upstream screencast span was short (0.61s) |
| composer / attachment-appear | 79 (35.5) | 90 | chip enter/exit captured both sides |

Paths: `proof/motion/{upstream,native}/<component>/<scenario>/{video.mp4,strip.png,timing.json}`.

## Interruptions, redirection, reduced motion

- Native interruptions are covered by the state-loop and fold-unfold runs:
  `Open.Set` and `State.Set` are called while earlier transitions are still
  running; MyGo's `ui.Transition` retargets from the currently shown pose.
- Native reduced-motion behavior comes from MyGo's own preference handling;
  it is not faked by a flag in this repo. Captures above use normal motion.
- Upstream reduced-motion CSS (`prefers-reduced-motion`) was not exercised in
  the Playwright capture; this is a known gap, listed here rather than hidden.
- Upstream `prefers-color-scheme` and `data-theme` are pinned to light in the
  motion capture; dark styling is covered by the 18 static baselines.

## Known motion gaps (recorded, not silently omitted)

1. Upstream's shimmer is a sweeping gradient; the port pulses opacity.
2. Upstream's state change fades the old line out with blur before the new
   line arrives; the port morphs text in place and crossfades the glyph.
3. Upstream's word-by-word result reveal (45ms/word) and Studio menu row
   stagger (30ms) are not reproduced.
4. Upstream Blueprint motion uses steps/wipes and a hatched disabled fill;
   the port uses continuous easing and MyGo's disabled dimming.
5. Upstream's `dm-t*` values are CSS transitions on properties the native
   engine groups differently (e.g. `ContentTransition` for text), so exact
   interpolation paths differ even where duration and easing match.
