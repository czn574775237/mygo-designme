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
  same rows without the height tween; see the motion proof.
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
