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

- Interruption and redirection have dedicated `interrupt` scenarios on both
  sides: variant toggled mid-morph (status-pill), header folded then
  immediately unfolded (thinking), and menu closed mid-open (composer).
  MyGo's `ui.Transition` retargets from the currently shown pose.
- Native reduced-motion behavior comes from MyGo's own preference handling;
  it is not faked by a flag in this repo. Captures above use normal motion.
- Reduced motion is now exercised as two families per component:
  `reduced-no-preference` and `reduced-reduce`. Upstream uses Playwright's
  `reducedMotion` context option; native uses
  `ui.TesterOptions{ReduceMotion: true}`. Each family has its own video,
  strip and timing JSON on both sides.
- Upstream `prefers-color-scheme` and `data-theme` are pinned to light in the
  motion capture; dark styling is covered by the 18 static baselines.

## Timing fixes applied in this round

| Effect | Upstream CSS | Native implementation |
| --- | --- | --- |
| status-pill state label out/in | 180ms exit with 4px blur, then 320ms enter | `statuspill.go`: `ui.Transition{ExitDuration:180ms, ExitDelay:-180ms, Delay:180ms, Duration:320ms}`, `s.Enter(s.Opacity(0), s.Blur(4))`, `s.Exit(s.Opacity(0), s.Blur(4))` |
| status-pill ↔ bar | 170ms/430ms | `motion.ExactDuration("status-morph"/"status-morph-total")` |
| status-pill progress | 800ms | `motion.ExactDuration("status-progress")` on the track transition |
| thinking step enter | 460ms Soft / 560ms Studio / 220ms Blueprint | `motion.ExactDuration("step-enter")` |
| thinking result words | 45ms/word, 420ms each | `thinking.go:words()` — split into words, NBSP separator, per-word `Delay: i*45ms` and blur entry outside Studio |
| thinking running halo | 1800ms | `Keyframes` at 1.8s, `RepeatForever`, `NonMotion:true` |
| Studio menu rows | 30ms stagger | `composer.go:menuItem()` gets `Delay: i*30ms` |
| status-pill shimmer | 2200ms linear, 260% sweep | `statuspill.go` clipped band with `ui.Keyframes` + `ui.LivePose(X)` |
| Blueprint step entry | wipe + steps easing | `s.Enter(s.ClipInset(s.Inset{Top:100,Percent:true}))` with `Transition.ClipInset` |
| Blueprint connector | dashed 1.5px | `s.BorderStyle(s.Dashed)` on the vertical line |
| Blueprint disabled fill | `--dm-dis-hatch` | `ui.GradientFill(ui.Stripes{Color:tokens.HatchColor(t),Width:1,Gap:4,Angle:135})` on disabled pill and Send |

## Remaining differences with technical evidence

1. **Shimmer sweep — implemented.** Upstream `.dm-shim` is a 90deg linear
   gradient with FG stops at 0/38/62/100% and a faint band at 50%, sized
   260% of the text, clipped to text, moving from `background-position:100%`
   to `-160%` in 2.2s linear, repeating forever. The port renders a 24px
   narrow gradient band (transparent → `--dm-faint` at 55% alpha →
   transparent) on an absolutely positioned overlay, clipped to the label
   box with `s.ClipInset`, and moves it with `ui.Keyframes` over an
   `ui.AnimatedPose.X` from -24 to 260 in 2200ms with `ui.Linear` and
   `RepeatForever`; the label text is `t.FG`. Static shots set
   `Props.NoShimmer`, motion proofs keep the sweep.
   The Web Animations sample shows upstream's shim background-position
   moving 100% → 92.9091% in the first 60ms, i.e. the same 2.2s linear
   sweep. Under reduced motion MyGo jumps the band to its end (off the
   clipped label), matching upstream's `.dm-shim{color:var(--dm-fg);
   background:none}`.

2. **Exact interpolation path.** CSS transitions interpolate each property
   independently; MyGo's `ui.Transition` groups properties into
   `Opacity/Colors/Pose/...` flags (`ui/transition.go:46-72`). Duration,
   easing, delay, order, start/end states, interruption retargeting and loops
   are aligned; the rasterized midpoint of a composite change can differ.
3. **Brand glyphs.** Figma/Folder icons are replaced by neutral frame shapes
   for licensing. Stroke weight and 14px box match upstream; only the glyph
   artwork differs.
4. **Upstream frame rate.** The CDP screencast emitted 18–52fps, not 60fps.
   The `timing.json` files record measured rates; all videos are encoded at
   a nominal 60fps for playback only. Short effects are sampled at fixed
   animation times through the Web Animations API on the actual element,
   not through a screencast: `proof/motion/upstream/60hz/press-webanimations.json`
   (regenerate with `node tools/sample-press-webanimations.mjs`). It pauses
   `element.getAnimations({subtree:true})`, sets `currentTime` to 0/16/32/
   48/60ms and reads `getComputedStyle` on the pressed button. The composer
   Send shows a 160ms `background-color` transition changing at every 16ms
   point; the status-pill shim shows a 2200ms linear sweep advancing
   100% → 92.9091% over 60ms. The earlier parent-node rAF samples remain in
   the same directory for the 180ms width change.
5. **Native render path.** `ui.NewTester` and a real window both use MyGo's
   `internal/engine` and `raster.Render`: `ui.Tester.Frame` calls
   `newEngine(...).Frame`, and `ui.Tester.Image` calls
   `raster.Render(e.last(...))`. The proof frames therefore exercise the
   same layout, style resolution and painter as the window, differing only in
   the absence of a display compositor and real-time scheduling.

## Failure frames

Every one of the 48 groups (24 scenarios × upstream/native) also contains
`frames/failure-before.png` and `frames/failure-after.png`, extracted from
the recording on either side of the first action boundary (32% and 62% of
the clip). They are the before/after evidence for the failure branch of each
scenario, not substitutes for the full video or strip.

## Additional scenarios (focus, enter/exit, interruption, reduced motion)

Each path below is `proof/motion/{upstream,native}/<component>/<scenario>/`
and contains `video.mp4`, `strip.png` and `timing.json`.

| Component | Scenarios added |
| --- | --- |
| status-pill | `focus` (Review button), `enter-exit` (bar appears/disappears), `interrupt` (variant redirected mid-morph), `reduced-no-preference`, `reduced-reduce` |
| thinking | `focus` (header), `enter-exit` (steps fold/unfold), `interrupt` (fold redirected mid-collapse), `reduced-no-preference`, `reduced-reduce` |
| composer | `focus` (Message field), `enter-exit` (chip appears/disappears), `interrupt` (menu closed mid-open), `reduced-no-preference`, `reduced-reduce` |

The native reduced-motion runs use MyGo's own preference handling: positions,
sizes and poses jump to their targets while fades remain. Upstream's
`prefers-reduced-motion: reduce` CSS disables or shortens its transitions;
the exact property sets differ, which is recorded here rather than presented
as pixel parity. Upstream frame rates remain the measured values in each
`timing.json` (`measuredFps`); all videos are encoded at a nominal 60fps
(`playbackFps`) for playback only.
