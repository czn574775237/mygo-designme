# answer-action-bar parity

Upstream: `packages/react/src/components/answer-action-bar/{AnswerActionBar.tsx,answer-action-bar.css}`
and `designme.css` at `4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/answer-action-bar/`](../../../reference/upstream/answer-action-bar/),
native: [`shots/answer-action-bar/`](../../../shots/answer-action-bar/).

## Static baseline

The settled demo frame shows version `2 / 2`, the corrected phrase, the
green `Fixes the saving: 21%, not 15%` status and `Sonnet 5.5 · 4.8s`.

| State | Style | Theme | Upstream | Native |
| --- | --- | --- | --- | --- |
| corrected answer | blueprint | light | [frame](../../../reference/upstream/answer-action-bar/blueprint-light.png) | [frame](../../../shots/answer-action-bar/blueprint-light.png) |
| corrected answer | blueprint | dark | [frame](../../../reference/upstream/answer-action-bar/blueprint-dark.png) | [frame](../../../shots/answer-action-bar/blueprint-dark.png) |
| corrected answer | soft | light | [frame](../../../reference/upstream/answer-action-bar/soft-light.png) | [frame](../../../shots/answer-action-bar/soft-light.png) |
| corrected answer | soft | dark | [frame](../../../reference/upstream/answer-action-bar/soft-dark.png) | [frame](../../../shots/answer-action-bar/soft-dark.png) |
| corrected answer | studio | light | [frame](../../../reference/upstream/answer-action-bar/studio-light.png) | [frame](../../../shots/answer-action-bar/studio-light.png) |
| corrected answer | studio | dark | [frame](../../../reference/upstream/answer-action-bar/studio-dark.png) | [frame](../../../shots/answer-action-bar/studio-dark.png) |

`provenance.json` in the upstream directory records commit, URL, capture time,
sha256, expected text and validation for this component only.

## Type and color provenance

Sizes and colors are copied from upstream CSS. Weights come from computed
styles on the settled upstream page; the ±15% ink/mean-stroke tolerance is a
same-size raster check only, never a reason to alter size or color.

| Node | Size / line-height | Weight | Color | Source |
| --- | --- | --- | --- | --- |
| question bubble | 14px / 20.3px | 400 | `--dm-fg` on `--dm-hover` | `designme.css:280` |
| answer | 14px / 23.1px | 400 | `--dm-fg` | `designme.css:281` |
| changed phrase | 14px / 23.1px | 400 | `--dm-fg` on `--dm-hl-ok` (`#d3f1df` / `rgba(60,207,126,.24)`) | `designme.css:56,86`; `answer-action-bar.css:22` |
| version count | 12px / 18px | 400 | `--dm-muted` | `answer-action-bar.css:40` |
| meta | 12px / 18px | 400 | `--dm-muted` | `answer-action-bar.css:51` |
| reason question | 13px | 500 | `--dm-fg` | `answer-action-bar.css:53` |
| status | 12.5px / 18.75px | 400 | `--dm-muted`, `--dm-warn`, `--dm-ok` tick | `answer-action-bar.css:62,65,66` |
| read clock | 11.5px / 17.25px | 400 | `--dm-fg2` | `answer-action-bar.css:48` |

Native weights use `tokens.Font(t, weight)` with those measured weights.
The hard gate is **real node vs isolated Inter at the same size/weight/color**,
measured at both 190/255 and 220/255 (≤15% on ink and mean stroke), plus pinned
TTF outline hashes, layout height and settled-state text checks; see
`proof/font/lane2-audit.md`. Upstream raw ink differences from Chromium WOFF2
vs CoreText TTF are raster-only observations and are not a PASS/FAIL gate.

### Actual node audit (Soft/Light, real GalleryDemo)

| Node | Size / weight | 190 real / isolated | Δink / Δavg | 220 real / isolated | Δink / Δavg |
| --- | --- | --- | --- | --- | --- |
| How much do people save on the yearly Pro plan? | 14.0 / 400 | 1454 / 1383 | +5.1% / +5.1% | 1639 / 1533 | +6.9% / +6.9% |
| Pro (answer) | 14.0 / 400 | 99 / 96 | +3.1% / +3.1% | 113 / 107 | +5.6% / +5.6% |
| 2 / 2 | 12.0 / 400 | 65 / 65 | +0.0% / +0.0% | 76 / 76 | +0.0% / +0.0% |
| Sonnet 5.5 · 4.8s | 12.0 / 400 | 302 / 289 | +4.5% / +4.5% | 369 / 356 | +3.7% / +3.7% |
| Fixes the saving: 21%, not 15% | 12.5 / 400 | 582 / 556 | +4.7% / +4.7% | 720 / 695 | +3.6% / +3.6% |

All deltas ≤15%; no size, weight or color was changed to pass. Reproduce with
`go test -run TestLane2NodeFontWeights -v ./proof/font`.

## Differences (not hidden)

- Native buttons carry upstream's accessible labels, but no `data-tip` hover
  bubble; `Tip` is a site-level overlay with its own transition and is not
  part of the component contract.
- The toolbar is a native `ui.Row` with labelled buttons; upstream's
  left/right key handler wraps over enabled buttons, while native tab and
  arrow focus follow MyGo's own focus order. Disabled buttons are skipped by
  tab order.
- The reason fold uses `ui.Show`; upstream animates its grid height over
  `--dm-t` and the reason chips rise in with a 60ms stagger. Native shows the
  same rows without the height tween or chip stagger; see the motion proof.
- The changed phrase is computed from its character range in the answer and
  rendered as contiguous highlighted words and spaces, matching upstream's
  `.dm-nw` spans; the answer row has 4px word spacing and the bar/meta row
  uses 12px horizontal, 8px vertical gap. Pager arrows are the 16px default
  icons; the toolbar pill uses a local upstream `--dm-shadow`, and Studio's
  pressed thumb uses the 6.5%/12% row-on fill. Without `Settled`, words enter
  over 420ms with a 10ms stagger and rated thumbs tilt over the spring duration;
  the gallery baseline passes `Settled: true`.
- Calibration mismatch against `/tmp/ref-all`: blue/dark 1.90→0.72,
  blue/light 1.03→0.66, soft/dark 1.91→0.94, soft/light 1.09→0.66,
  studio/dark 1.17→0.73, studio/light 1.09→0.82.
- Read-aloud lights each word on the same 0.28s cadence, but the native clock
  starts on the tester's main thread (`ui.Current().After`) rather than a
  browser interval; drift is bounded by the frame scheduler.
- In Studio a rated thumb fills in `--dm-row-on` ink; in Soft/Blueprint it uses
  `--dm-ok-bg`/`--dm-bad-bg`, matching `answer-action-bar.css:31-32,80-82`.
- Thumb and speaker/copy icons are locally drawn neutral paths of the same
  size; no third-party icon set or DesignMe artwork is embedded.

## Motion

| Scenario | Upstream | Native |
| --- | --- | --- |
| hover / press | [video](../../../proof/motion/upstream/answer-action-bar/hover-press/video.mp4) · [strip](../../../proof/motion/upstream/answer-action-bar/hover-press/strip.png) · [timing](../../../proof/motion/upstream/answer-action-bar/hover-press/timing.json) | [video](../../../proof/motion/native/answer-action-bar/hover-press/video.mp4) · [strip](../../../proof/motion/native/answer-action-bar/hover-press/strip.png) · [timing](../../../proof/motion/native/answer-action-bar/hover-press/timing.json) |
| focus | [video](../../../proof/motion/upstream/answer-action-bar/focus/video.mp4) · [strip](../../../proof/motion/upstream/answer-action-bar/focus/strip.png) | [video](../../../proof/motion/native/answer-action-bar/focus/video.mp4) · [strip](../../../proof/motion/native/answer-action-bar/focus/strip.png) |
| fold / unfold | [video](../../../proof/motion/upstream/answer-action-bar/collapse/video.mp4) · [strip](../../../proof/motion/upstream/answer-action-bar/collapse/strip.png) | [video](../../../proof/motion/native/answer-action-bar/collapse/video.mp4) · [strip](../../../proof/motion/native/answer-action-bar/collapse/strip.png) |
| enter / exit | [video](../../../proof/motion/upstream/answer-action-bar/enter-exit/video.mp4) · [strip](../../../proof/motion/upstream/answer-action-bar/enter-exit/strip.png) | [video](../../../proof/motion/native/answer-action-bar/enter-exit/video.mp4) · [strip](../../../proof/motion/native/answer-action-bar/enter-exit/strip.png) |
| state loop | [video](../../../proof/motion/upstream/answer-action-bar/state-loop/video.mp4) · [strip](../../../proof/motion/upstream/answer-action-bar/state-loop/strip.png) | [video](../../../proof/motion/native/answer-action-bar/state-loop/video.mp4) · [strip](../../../proof/motion/native/answer-action-bar/state-loop/strip.png) |
| interrupt | [video](../../../proof/motion/upstream/answer-action-bar/interrupt/video.mp4) · [strip](../../../proof/motion/upstream/answer-action-bar/interrupt/strip.png) | [video](../../../proof/motion/native/answer-action-bar/interrupt/video.mp4) · [strip](../../../proof/motion/native/answer-action-bar/interrupt/strip.png) |
| reduced, no preference | [strip](../../../proof/motion/upstream/answer-action-bar/reduced-no-preference/strip.png) | [strip](../../../proof/motion/native/answer-action-bar/reduced-no-preference/strip.png) |
| reduced motion | [strip](../../../proof/motion/upstream/answer-action-bar/reduced-reduce/strip.png) | [strip](../../../proof/motion/native/answer-action-bar/reduced-reduce/strip.png) |

Upstream videos are CDP screencasts; their actual fps is in each timing file.
Native videos use a virtual 60Hz clock. Word fade uses 0.42s (Studio 0.44s,
no blur) and the regenerate spin 0.7s, from `answer-action-bar.css:18,30,75`.

## Icon parity (structure gate)

All generic icons are upstream `SHAPES` markup verbatim from
`packages/react/src/lib/icons.tsx` at the pinned commit (14/14 compared against
`internal/lane2/icons.go`); 24x24 viewBox, stroke 1.7px (`designme.css:152`),
1.5px in Studio (`designme.css:656`). No brand mark is used.

| Icon / semantics | Upstream SVG and source | Native | Size / stroke |
| --- | --- | --- | --- |
| Copy ↔ copied | `<rect x="8.5" y="8.5" width="11" height="11" rx="2"/><path d="M15.5 8.5V6a2 2 0 0 0-2-2h-7a2 2 0 0 0-2 2v7a2 2 0 0 0 2 2h2"/>` ↔ `<path d="m5 12.5 4.5 4.5L19 7.5"/>` — `icons.tsx:45,11`, `AnswerActionBar.tsx:164` | `lane2.Icon("copy"/"check")`, `answeractionbar.go:291-293` | 16px |
| Regenerate | `<path d="M20 12a8 8 0 1 1-2.4-5.7M20 4v4.5h-4.5"/>` — `icons.tsx:44`, `AnswerActionBar.tsx:165` | `lane2.Icon("refresh")`, `answeractionbar.go:298` | 16px |
| Previous / next version | `<path d="m15 6-6 6 6 6"/>` / `<path d="m9 6 6 6-6 6"/>` — `icons.tsx:13,12`, `AnswerActionBar.tsx:167,169` | `lane2.Icon("chev-l"/"chev-r")`, `answeractionbar.go:319,327` | xs 12px |
| Good / bad answer | `<path d="M7.5 10.5V20H5a1.5 1.5 0 0 1-1.5-1.5V12A1.5 1.5 0 0 1 5 10.5zM7.5 10.5 11 3.5a2.2 2.2 0 0 1 2.4 2.6L13 9.5h5.3a2 2 0 0 1 2 2.4l-1.3 6.3a2.2 2.2 0 0 1-2.2 1.8H7.5"/>` / `<path d="M16.5 13.5V4H19a1.5 1.5 0 0 1 1.5 1.5V12a1.5 1.5 0 0 1-1.5 1.5zM16.5 13.5 13 20.5a2.2 2.2 0 0 1-2.4-2.6l.4-3.4H5.7a2 2 0 0 1-2-2.4L5 5.8A2.2 2.2 0 0 1 7.2 4h9.3"/>` — `icons.tsx:60-61`, `AnswerActionBar.tsx:172-173` | `lane2.Icon("up-thumb"/"down-thumb")`, `answeractionbar.go:335-336,408` | 16px |
| Read idle / playing / paused | `<path d="M5 9.5h3.5L13 5v14l-4.5-4.5H5zM16.5 9a4 4 0 0 1 0 6M19 6.5a7.5 7.5 0 0 1 0 11"/>` / `<path d="M8 5v14M16 5v14"/>` / `<path d="M7 5v14l12-7z"/>` — `icons.tsx:120,42,41`, `AnswerActionBar.tsx:179` | `lane2.Icon("vol"/"pause"/"play")`, `answeractionbar.go:467-472` | xs 12px in 14px slot |
| Status ok | `<circle cx="12" cy="12" r="9"/><path d="m8.2 12.3 2.6 2.6 5-5.2"/>` — `icons.tsx:39`, `AnswerActionBar.tsx:196` | `lane2.Icon("ok")`, `answeractionbar.go:555` | xs 12px |

## Structure checklist

| Element | Upstream | Native | Evidence |
| --- | --- | --- | --- |
| Badge | none (rating buttons carry `aria-pressed`, not a badge) | none; same pressed state | `answeractionbar.go:335-336` |
| Connector / separator | `.dm-aab-sep` 1x16px `--dm-line` with 4px side margins (`answer-action-bar.css:34`) | 1x16px t.Line box, 4px margins | `answeractionbar.go:333,338,351-352` |
| Divider | pager + rating separated by the same divider; read slot is a separate pill | same order and slots | `answeractionbar.go:317-340,463-474` |
| Background block | toolbar `dm-aab-bar` pill: surface, shadow, 28px icon buttons (`answer-action-bar.css:26-28`) | surface pill + shadow, 28px buttons | `answeractionbar.go:263-268` |
| Chevron / fold | pager chevrons; "What was off?" reveal folds open (`AnswerActionBar.tsx:167-169,180-190`) | chevrons; reveal via `ui.Show` (fold motion parity in Motion section) | `answeractionbar.go:319-328,515-536` |
| Icon vectors | copy/check, refresh, chevrons, thumbs, vol/pause/play, ok (table above) | local SVG nodes | `answeractionbar.go:291-293,298,319,327,335-336,408,467-472,555` |
| Progress / meta | 56x3px read progress, 12px meta (`answer-action-bar.css:49,51`) | 56x3px progress, 12px meta | `answeractionbar.go:475-483`, `statusLine` |

Component-level side-by-side crops (upstream left, native right): [blueprint light](../../../proof/structure/answer-action-bar/blueprint-light.png), [blueprint dark](../../../proof/structure/answer-action-bar/blueprint-dark.png), [soft light](../../../proof/structure/answer-action-bar/soft-light.png), [soft dark](../../../proof/structure/answer-action-bar/soft-dark.png), [studio light](../../../proof/structure/answer-action-bar/studio-light.png), [studio dark](../../../proof/structure/answer-action-bar/studio-dark.png).
