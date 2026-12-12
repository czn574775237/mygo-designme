# attachment-tray parity

Upstream: `packages/react/src/components/attachment-tray/{AttachmentTray.tsx,attachment-tray.css}`
and `packages/react/src/designme.css` at `4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/attachment-tray/`](../../../reference/upstream/attachment-tray/),
native: [`shots/attachment-tray/`](../../../shots/attachment-tray/).

## Static baseline

| State | Style | Theme | Upstream | Native |
| --- | --- | --- | --- | --- |
| three files read | blueprint | light | [frame](../../../reference/upstream/attachment-tray/blueprint-light.png) | [frame](../../../shots/attachment-tray/blueprint-light.png) |
| three files read | blueprint | dark | [frame](../../../reference/upstream/attachment-tray/blueprint-dark.png) | [frame](../../../shots/attachment-tray/blueprint-dark.png) |
| three files read | soft | light | [frame](../../../reference/upstream/attachment-tray/soft-light.png) | [frame](../../../shots/attachment-tray/soft-light.png) |
| three files read | soft | dark | [frame](../../../reference/upstream/attachment-tray/soft-dark.png) | [frame](../../../shots/attachment-tray/soft-dark.png) |
| three files read | studio | light | [frame](../../../reference/upstream/attachment-tray/studio-light.png) | [frame](../../../shots/attachment-tray/studio-light.png) |
| three files read | studio | dark | [frame](../../../reference/upstream/attachment-tray/studio-dark.png) | [frame](../../../shots/attachment-tray/studio-dark.png) |

`provenance.json` in each baseline directory records the commit, URL, capture
time, sha256, expected text and validation result for that component only.

## Type and color provenance

Font size and color are taken verbatim from upstream CSS; no value below was
adjusted to make a pixel comparison pass. The weight column is the computed
weight measured on the settled upstream page at the same commit (Inter face
from `fonts/`); ±15% ink/mixed-stroke tolerance is only a raster check at that
same size and weight, never a reason to change size or color.

| Node | Size / line-height | Weight | Color | Source |
| --- | --- | --- | --- | --- |
| Drop-zone title `b` | 13.5px / 20.25px | 500 | `--dm-fg` | `attachment-tray.css:8` + computed style; `designme.css:16,34,443,555` |
| `or` | 13.5px / 20.25px | 400 | `--dm-muted` | `attachment-tray.css:8`; `designme.css:16,34,443,555` |
| sample link | 13.5px / 20.25px | 500 | `--dm-accent-fg` (Blueprint `--dm-fg`) | `attachment-tray.css:34`; `designme.css:38,443,446` |
| file badge | 9.5px / 14.25px | 500 | `--dm-pr/--dm-pl/--dm-pm/--dm-pb` on matching bg | `attachment-tray.css:39`; `designme.css:38-39,83-84` |
| file name | 13px / 19.5px | 400 | `--dm-fg` | `attachment-tray.css:40` |
| file meta | 12px / 18px | 400 | `--dm-muted`; `--dm-fg2` while uploading | `attachment-tray.css:42,45` |
| summary | 12.5px / 18.75px | 400 | `--dm-muted` | `attachment-tray.css:55` |
| Studio empty title | 13.5px / 18px | 500 | `--dm-fg` | `attachment-tray.css:77` |
| Studio empty line | 12.5px / 1.5 | 400 | `--dm-muted` | `attachment-tray.css:78` |
| Studio foot count | 12.5px / 18px | 400 | `--dm-fg2` | `attachment-tray.css:124` |

Native glyphs use `tokens.Font(t, weight)` with the same weight as the table.
The hard gate is **real node vs isolated Inter at the same size/weight/color**,
measured at both 190/255 and 220/255 (≤15% on ink and mean stroke), plus pinned
TTF outline hashes, layout height and settled-state text checks; see
`proof/font/lane2-audit.md`. Upstream raw ink differences from Chromium WOFF2
vs CoreText TTF are raster-only observations and are not a PASS/FAIL gate.

### Actual node audit (Soft/Light, real GalleryDemo)

| Node | Size / weight | 190 real / isolated | Δink / Δavg | 220 real / isolated | Δink / Δavg |
| --- | --- | --- | --- | --- | --- |
| Drop files here | 13.5 / 500 | 453 / 439 | +3.2% / +3.2% | 499 / 487 | +2.5% / +2.5% |
| add sample files | 13.5 / 500 | 538 / 537 | +0.2% / +0.2% | 617 / 599 | +3.0% / +3.0% |
| brief.pdf | 13.0 / 400 | 250 / 247 | +1.2% / +1.2% | 287 / 278 | +3.2% / +3.2% |
| 2.4 MB · 12 pages | 12.0 / 400 | 334 / 323 | +3.4% / +3.4% | 421 / 402 | +4.7% / +4.7% |
| The agent can read 3 files now | 12.5 / 400 | 612 / 586 | +4.4% / +4.4% | 724 / 698 | +3.7% / +3.7% |

All deltas ≤15%; no size, weight or color was changed to pass. Reproduce with
`go test -run TestLane2NodeFontWeights -v ./proof/font`.

## Layout and behavior differences

- The dashed edge is MyGo's native dashed border at 1.5px instead of the
  upstream SVG marching-ants path. Dash spacing and the marching animation are
  not reproduced; the drag state does change its color and fill.
- The upload wash is a native gradient overlay clipped to the progress width;
  upstream's three stops at `p−24px`, `p−1px`, `p` are approximated by a two-stop
  gradient. Blueprint's 2px type-colored rail is drawn separately.
- The progress ring is a locally parsed SVG with upstream's `r=8`, `stroke=2`,
  `dasharray=50.3` and `rotate(-90 11 11)`; the native port cannot expose the
  upstream `role="progressbar"` on that SVG, so the state is carried by the
  file model.
- Studio's empty-state sketch uses neutral grey boxes of the upstream 136×70
  geometry; no DesignMe artwork is bundled. The green tick, file badges and
  ring use neutral locally drawn paths of the same size and visual weight.
- Native file dialogs are owned by the host through `OnFiles`; upstream's
  `onFiles(File[])` receives browser `File` objects.
- Copy of `bytes()` (`AttachmentTray.tsx:51`) and the `kind()` colors
  (`AttachmentTray.tsx:44`, `designme.css:38-39,83-84`) is exact: 2.4 MB,
  8.1 MB, 320 KB, PDF/FIG/CSV.

## Motion

| Scenario | Upstream | Native |
| --- | --- | --- |
| hover / press | [video](../../../proof/motion/upstream/attachment-tray/hover-press/video.mp4) · [strip](../../../proof/motion/upstream/attachment-tray/hover-press/strip.png) · [timing](../../../proof/motion/upstream/attachment-tray/hover-press/timing.json) | [video](../../../proof/motion/native/attachment-tray/hover-press/video.mp4) · [strip](../../../proof/motion/native/attachment-tray/hover-press/strip.png) · [timing](../../../proof/motion/native/attachment-tray/hover-press/timing.json) |
| focus | [video](../../../proof/motion/upstream/attachment-tray/focus/video.mp4) · [strip](../../../proof/motion/upstream/attachment-tray/focus/strip.png) | [video](../../../proof/motion/native/attachment-tray/focus/video.mp4) · [strip](../../../proof/motion/native/attachment-tray/focus/strip.png) |
| enter / exit | [video](../../../proof/motion/upstream/attachment-tray/enter-exit/video.mp4) · [strip](../../../proof/motion/upstream/attachment-tray/enter-exit/strip.png) | [video](../../../proof/motion/native/attachment-tray/enter-exit/video.mp4) · [strip](../../../proof/motion/native/attachment-tray/enter-exit/strip.png) |
| state loop | [video](../../../proof/motion/upstream/attachment-tray/state-loop/video.mp4) · [strip](../../../proof/motion/upstream/attachment-tray/state-loop/strip.png) | [video](../../../proof/motion/native/attachment-tray/state-loop/video.mp4) · [strip](../../../proof/motion/native/attachment-tray/state-loop/strip.png) |
| interrupt | [video](../../../proof/motion/upstream/attachment-tray/interrupt/video.mp4) · [strip](../../../proof/motion/upstream/attachment-tray/interrupt/strip.png) | [video](../../../proof/motion/native/attachment-tray/interrupt/video.mp4) · [strip](../../../proof/motion/native/attachment-tray/interrupt/strip.png) |
| reduced, no preference | [strip](../../../proof/motion/upstream/attachment-tray/reduced-no-preference/strip.png) | [strip](../../../proof/motion/native/attachment-tray/reduced-no-preference/strip.png) |
| reduced motion | [strip](../../../proof/motion/upstream/attachment-tray/reduced-reduce/strip.png) | [strip](../../../proof/motion/native/attachment-tray/reduced-reduce/strip.png) |

Upstream timing files record their actual CDP frame rate and span; native
timing files record a virtual 60Hz `ui.Tester` clock. Marching dashes and the
shimmer are not animated natively; row enter uses the same duration/easing
token (`--dm-t-slow`) from `designme.css:71`.
