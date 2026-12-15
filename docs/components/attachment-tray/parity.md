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
  not reproduced; the drag state does change its color and fill, and hover
  takes the accent fill/edge.
- The root restores upstream's 10px column gap (Studio 0), Studio's list uses
  6/16 padding, the card clips its rounded corners and the strip carries the
  full top hairline; Studio's Add files pill uses local inset `--dm-btn2`
  shadows. The card and empty-state art use local upstream `--dm-shadow`
  (`tokens.Theme.ShadowAttr()` is not the Blueprint/Studio-light card shadow).
- Reading shows a spinner and `Reading`; the gradient text shimmer itself is
  still not animated. The progress wash and Studio rail fill ease their width
  over 300ms linear.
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
timing files record a virtual 60Hz `ui.Tester` clock. Row enter now runs the
`--dm-t-slow` duration with 80ms batch stagger and the style's blur-in; remove
plays the style's leave fade/rise (350ms Soft, 260ms Blueprint, 180ms Studio)
and calls `OnRemove` after the 320ms timer, as upstream. Marching dashes and
the text shimmer remain the motion gaps; the reading spinner and progress
wash/rail width transitions are active.

Calibration mismatch against `/tmp/ref-all`: blue/dark 0.87→0.78,
blue/light 0.76→0.69, soft/dark 0.93→0.79, soft/light 0.84→0.73,
studio/dark 0.89→0.56, studio/light 1.17→0.50.

## Icon parity (structure gate)

Generic icons are no longer stand-in glyphs. `internal/lane2/icons.go` holds
the upstream `SHAPES` markup verbatim (14/14 compared against
`packages/react/src/lib/icons.tsx` at the pinned commit); viewBox is
`0 0 24 24`, stroke 1.7px (`designme.css:152`) and 1.5px in Studio
(`designme.css:656`). File-type badges are text, not brand artwork, and this
component uses no brand icon.

| Icon / semantics | Upstream SVG and source | Native | Size / stroke |
| --- | --- | --- | --- |
| Upload drop-zone target | `<path d="M12 16V4M6.5 9 12 3.5 17.5 9M5 20h14"/>` — `icons.tsx:88`, `AttachmentTray.tsx:147` | `lane2.Icon("upload")`, `attachmenttray.go:213` | 16px, 1.7 / Studio 1.5 |
| Remove file | `<path d="M6 6l12 12M18 6 6 18"/>` — `icons.tsx:10`, `AttachmentTray.tsx:81` | `lane2.Icon("x")`, `attachmenttray.go:387` | xs 12px, 1.7 / 1.5 |
| Read check (Soft/Blueprint) | `<circle cx="12" cy="12" r="9"/><path d="m8.2 12.3 2.6 2.6 5-5.2"/>` — `icons.tsx:39`, `AttachmentTray.tsx:73` | `lane2.Icon("ok")`, `attachmenttray.go:376` | 16px, 1.7 / 1.5 |
| Read tick (Studio disc) | `<path pathLength="1" d="M4.6 8.3l2.3 2.3 4.5-4.8"/>` — `AttachmentTray.tsx:73`, `attachment-tray.css:114-116` | `lane2.Icon("atx-okc")`, `attachmenttray.go:373` | 10px in 16px disc, stroke 2.6 |
| Sample files / Add files | `<path d="M12 5v14M5 12h14"/>` — `icons.tsx:9`, `AttachmentTray.tsx:160,168` | `lane2.Icon("plus")`, `attachmenttray.go:449,479` | xs 12px, 1.7 / 1.5 |
| Foot summary tick | `<path d="m5 12.5 4.5 4.5L19 7.5"/>` — `icons.tsx:11`, `AttachmentTray.tsx:164` | `lane2.Icon("check")`, `attachmenttray.go:463` | xs 12px, 1.7 / 1.5 |

## Structure checklist

| Element | Upstream | Native | Evidence |
| --- | --- | --- | --- |
| File-type badge | `.dm-atx-ti` 30x30, radius `9*RK`, 9.5px/500 letters in per-type colors (`attachment-tray.css:39`) | 30x30 (Studio 32 pill), 9.5px/500, same per-type colors | `attachmenttray.go:302-318` |
| Connector / progress rail | `.dm-atx-ln` absolute `left:44px;right:0;bottom:0`, 1px hairline / 2px rail while uploading, progress fill, transparent on last row (`attachment-tray.css:102-106`) | row-level absolute box at `Left(44)/Right(0)/Bottom(0)`, same 1px/2px colors, last row transparent; card surface restored to `t.Surface` so the hairline keeps upstream contrast | `attachmenttray.go:145-153,391-409`; Blueprint 2px rail `attachmenttray.go:297-301` |
| Divider | Studio foot strip top 1px `--dm-line` (`attachment-tray.css:91`) | strip with same 1px top border | `attachmenttray.go:456-460`, `internal/lane2/common.go:62` |
| Background block | Card surface + shadow in Studio (`attachment-tray.css:72`), dashed drop zone, file-color wash (`attachment-tray.css:36`), empty-state art card | Same card, dashed 1.5px border, wash overlay, 136x70 art card | `attachmenttray.go:145-150,193-198,288-301,415` |
| Chevron / fold | none in this component | none | upstream TSX has no chevron/fold call |
| Icon vectors | upload, x, ok, Studio tick, plus, check (table above) | six local SVG nodes | `attachmenttray.go:213,373,376,387,449,463,479` |
| Summary alignment | `.dm-atx-sum` centered (`attachment-tray.css:55`) | `s.TextAlign(s.Center)` | `attachmenttray.go:171` |

Component-level side-by-side crops (upstream left, native right, 640x420 of the 1440x900 frame, icons and structure included): [blueprint light](../../../proof/structure/attachment-tray/blueprint-light.png), [blueprint dark](../../../proof/structure/attachment-tray/blueprint-dark.png), [soft light](../../../proof/structure/attachment-tray/soft-light.png), [soft dark](../../../proof/structure/attachment-tray/soft-dark.png), [studio light](../../../proof/structure/attachment-tray/studio-light.png), [studio dark](../../../proof/structure/attachment-tray/studio-dark.png).

## Divider pixel proof

Root cause of the invisible line: the Studio card's `Dynamic` style returned
`s.Background(s.Transparent)`, so the card showed page `#f7f7f7` instead of
upstream `--dm-surface` `#ffffff`; the 1px `#e5e5e5` hairline had only 18
levels of contrast. `attachmenttray.go:147-152` now returns `t.Surface` (or
`t.Row` while dragging), matching `designme.css:555,599` and
`attachment-tray.css:72`.

| State | Upstream pixels (1440x900) | Native pixels (1440x900) | Result |
| --- | --- | --- | --- |
| Studio light | line x=561-922, y=390 `#e5e5e5`, y=447 `#dfdfdf`; row 3 none | line x=561-922, y=390 and y=448 `#e5e5e5`; row 3 none | same extent/color; second line 1px lower from raster rounding |
| Studio dark | line x=561-922, y=390 `#2a2a2a`, y=447 `#343434`; row 3 none | line x=561-922, y=390 and y=448 `#2a2a2a`; row 3 none | same extent/color; second line 1px lower |
| Studio light uploading | CSS rail 2px `--dm-rail` with ink clipped to 42% | rail x=561-922, y=389-390 `#d4d4d4`; ink x=561-710 `#0a0a0a`; hairline y=448; row 3 none | rail, progress and last-row transparency visible |
| Studio dark uploading | CSS rail 2px `--dm-rail` with ink clipped to 42% | rail x=561-922, y=389-390 `#2e2e2e`; ink x=561-710; hairline y=448; row 3 none | same |
| Soft / Blueprint, light / dark | no `.dm-atx-ln` (`AttachmentTray.tsx:85` renders it only when Studio) | no divider node | match by construction |

Crop coordinates are full-frame minus `(400,240)`: x=161-522, y=150/208
(native). Zoom proofs: [studio light](../../../proof/structure/attachment-tray/divider-zoom-studio-light.png), [studio dark](../../../proof/structure/attachment-tray/divider-zoom-studio-dark.png), [uploading light](../../../proof/structure/attachment-tray/divider-zoom-uploading-studio-light.png), [uploading dark](../../../proof/structure/attachment-tray/divider-zoom-uploading-studio-dark.png). Upload-state frames: [studio light](../../../proof/structure/attachment-tray/uploading-studio-light.png), [studio dark](../../../proof/structure/attachment-tray/uploading-studio-dark.png), plus soft/blueprint variants in the same directory. All 18 component-level crops now carry the divider coordinates in their caption strip.
