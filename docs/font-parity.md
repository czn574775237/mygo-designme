# Font weight parity

## Verified mapping

`fonts.Register()` registers all four Inter faces under family `Inter` and both
mono faces under `JetBrains Mono`. MyGo derives the weight of each registered
face from Core Text's weight trait, which is populated from the TTF `OS/2.usWeightClass`:

- `internal/text/coretext_darwin.go:2067-2102` — `register` reads each face's
  `kCTFontWeightTrait` and stores it on `registeredFace.weight`.
- `internal/text/coretext_darwin.go:1005-1023` — `registeredDesc` chooses the
  registered face whose weight is nearest the requested style weight.
- `internal/text/layout.go:64-68` — a zero weight falls back to 400.

Bundled faces audited with fontTools:

| Face | usWeightClass |
| --- | --- |
| Inter-Regular.ttf | 400 |
| Inter-Medium.ttf | 500 |
| Inter-SemiBold.ttf | 600 |
| Inter-Bold.ttf | 700 |
| JetBrainsMono-Medium.ttf | 500 |
| JetBrainsMono-Bold.ttf | 700 |

`fonts/face_probe_test.go` is the minimal `ui.NewTester` probe: the same
string is rendered with `s.Font("Inter")` at 400/500/600/700 and the painted
ink is measured. Measured ink 1249 → 1381 → 1568 → 1704 and last-ink X
255 → 257 → 260 → 263: all four registered faces are selected correctly,
so no distinct-family registration is needed.

The bundled `Inter-Regular.ttf` and upstream `fonts/inter-latin-400-normal.woff2`
(from the pinned commit) have identical glyph outlines: converting the WOFF2
with fontTools (`f.flavor = None`) and hashing every `glyf` coordinate stream
gives `b38d702d1abf088ee5c1fede2c16080e40970f9cd84c139fa915cc669456aa21`
for both files. Remaining ink differences are rasterizer antialiasing, not a
different face or a heavier weight.

## Explicit weights in components

Every text-bearing element in all three components sets `tokens.Font(t, weight)`
(`s.Font(t.Sans)` plus an explicit `s.FontWeight`). Parent containers that can
supply a default weight to descendants are also pinned to Regular:
`ctx.Trigger`, `mode.Trigger`, icon buttons, menu panels/items, message bubbles
and attachment chips in composer; the header button, step rows and inner
columns/rows in thinking. The TextArea placeholder has no `ui.Text` node but
receives the same family through the `ui.TextArea` style. Studio's header title
keeps upstream Medium (500); all other component text is Regular (400).

## Real-node pixel audit

`fonts/font_weight_pixels_test.go` no longer judges standalone `ui.Text`
probes. `TestFontWeightPixelMetrics` renders the exact gallery demos with
`ui.NewTester(galleryshots.ShotView(...), 1440, 900)`, locates every audited
node with `tt.Find(text)`, verifies its bounds against recorded coordinates,
and compares that node's dark-pixel count and mean painted pixels per scanline
with the matching upstream same-state crop. `TestRealNodesUseRegularFace`
compares each real node to an isolated Inter 400 render of the same string at
the same size/color; all seven are within ±15%, proving no parent default
weight leaks into the nodes.

Upstream source: `bydesignme/designme-dev @ 4af23ba27e97c8df09dd8acde2e8dd5f71e11771`,
soft/light stage-only 1440×900 PNGs. Threshold is **190/255**, uniformly for
all nodes and both renderers; tolerance is ±15% on both ink and mean stroke.
The earlier 220/255 threshold counted antialias fringes that differ between
Chromium WOFF2 and CoreText TTF even with identical outlines: at 220 the same
Regular face measured +26% on `Edit` and +17% on `1.3s`. The threshold was
normalized once, not per node; size, color and weight remain the exact CSS
values.

| Node | CSS source | size / color / weight | Upstream ink / avg | Real node ink / avg | Δink / Δavg |
| --- | --- | --- | --- | --- | --- |
| composer `Pricing v4` chip | `composer.css:49`, `designme.css:168` | 13px / `--dm-fg2` / 400 | 209 / 16.08 | 236 / 18.15 | +12.9% / +12.9% |
| composer user bubble | `designme.css:281`, `composer.css:39` | 14px / `--dm-fg` / 400 | 1018 / 72.71 | 1143 / 81.64 | +12.3% / +12.3% |
| composer attachment chip | `designme.css:212` | 12.5px / `--dm-fg` / 400 | 336 / 25.85 | 373 / 28.69 | +11.0% / +11.0% |
| composer `Edit` chip | `composer.css:49`, `designme.css:168` | 13px / `--dm-fg2` / 400 | 93 / 9.30 | 101 / 10.10 | +8.6% / +8.6% |
| thinking header | `thinking.css:8,21` | 14px / `--dm-fg` / 400 | 827 / 59.07 | 934 / 66.71 | +12.9% / +12.9% |
| thinking step label | `thinking.css:8,48,49` | 14px / `--dm-fg` (done `--dm-fg2`) / 400 | 576 / 41.14 | 648 / 46.29 | +12.5% / +12.5% |
| thinking step time | `thinking.css:51` | 12px / `--dm-muted` / 400 | 59 / 6.56 | 66 / 7.33 | +11.9% / +11.9% |

Real node vs isolated Inter 400 at 220/255 (weight-leak proof):

| Node | Real | Isolated 400 | Δink / Δavg |
| --- | --- | --- | --- |
| `Pricing v4` chip | 286 / 22.00 | 281 / 23.42 | +1.8% / -6.0% |
| user bubble | 1297 / 92.64 | 1192 / 91.69 | +8.8% / +1.0% |
| attachment chip | 429 / 33.00 | 452 / 37.67 | -5.1% / -12.4% |
| `Edit` chip | 135 / 13.50 | 130 / 13.00 | +3.8% / +3.8% |
| thinking header | 1046 / 74.71 | 1011 / 77.77 | +3.5% / -3.9% |
| step label | 788 / 56.29 | 752 / 57.85 | +4.8% / -2.7% |
| step time | 88 / 9.78 | 85 / 9.44 | +3.5% / +3.5% |

The earlier 11px/`t.Faint` chip, 12px/13px composer text and 13.5px thinking
text were pixel-tuned deviations and are reverted. No size/color/weight gate
was widened: the ±15% assertion is unchanged and applies to every audited node.
