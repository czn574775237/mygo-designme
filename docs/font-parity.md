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
Per-node weight and size are now decided by the hard pixel assertions in
`fonts/font_weight_pixels_test.go` below (dark-pixel count and mean stroke,
not advance width). Every text/input node sets `tokens.Font(t, weight)`;
the TextArea placeholder has no `ui.Text` node but receives the same family
through the `ui.TextArea` style.

## Explicit weights in components

Every text-bearing element in all three components now sets
`tokens.Font(t, weight)` (`s.Font(t.Sans)` plus an explicit `s.FontWeight`):
status-pill label/meta/file chip/action, thinking header/step/time/result/words,
composer text area/placeholder/thread/options/buttons. The earlier bold look
came from these nodes inheriting MyGo's system font because only the gallery
toolbar set `s.Font("Inter")`; it was not a weight-selection failure.
Studio's header title keeps upstream Medium (500); all other component text
is explicitly Regular (400).

## Remaining rasterization difference

Native text is rasterized by Core Text from TTF; upstream is rasterized in
Chromium from WOFF2 over the same Inter design. Small stem-width differences at
13–14px remain and are recorded in each component's `parity.md`. They are not
font-weight mismatches: the requested weight now maps to the matching face.

## Per-node pixel weight audit (final)

`fonts/font_weight_pixels_test.go` hard-asserts five nodes: for each, both
dark-pixel count and mean painted pixels per scanline must be within ±15% of
the same-region upstream crop. Upstream baselines come from
`bydesignme/designme-dev @ 4af23ba27e97c8df09dd8acde2e8dd5f71e11771`,
soft/light, 1440×900 stage-only PNGs; the threshold is 220/255. Crops are
recorded in the test and reproduced here.

| Node | Upstream crop (x0,y0,x1,y1) | Upstream ink / avg | Chosen Inter | Rendered ink / avg | Δink / Δavg |
| --- | --- | --- | --- | --- | --- |
| composer `Pricing v4` chip | 610,528,650,548 | 140 / 10.77 | 11px / 400 / `t.Faint` | 122 / 12.20 | -12.9% / +13.3% |
| composer user bubble | 670,378,940,400 | 1192 / 85.14 | 13px / 400 / `t.FG` | 1091 / 90.92 | -8.5% / +6.8% |
| thinking header | 530,306,760,328 | 958 / 68.43 | 13.5px / 400 / `t.FG` | 961 / 73.92 | +0.3% / +8.0% |
| thinking step label | 530,342,710,365 | 720 / 51.43 | 13.5px / 400 / `t.FG2` (done) | 702 / 54.00 | -2.5% / +5.0% |
| thinking step time | 900,346,940,364 | 75 / 8.33 | 12px / 400 / `t.Muted` | 85 / 9.44 | +13.3% / +13.3% |

The chip's previous 12px/400 `t.FG2` render was 241/20.08, +72% on ink and
+86% on mean stroke; 11px/400 `t.Faint` brings both inside the tolerance.
The header and step label dropped from 14px to 13.5px. Step time and the
user bubble already met the tolerance and keep their upstream sizes; the
test now enforces it rather than printing values.

