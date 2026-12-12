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

## Per-node pixel audit at upstream CSS values (final)

Product rule for E0: font-size and color come from upstream CSS, never from
the pixel audit. Only the weight/face may be chosen from evidence; raster
differences between Chromium's WOFF2 and MyGo's CoreText TTF are tolerated.
`fonts/font_weight_pixels_test.go` hard-asserts the exact upstream size,
color and weight per node, then compares ink and mean stroke on the same
size/weight against the matching upstream crop (soft/light, 1440×900,
`bydesignme/designme-dev @ 4af23ba27e97c8df09dd8acde2e8dd5f71e11771`,
threshold 220/255). Four nodes use the 15% raster gate; the 13px chip keeps
a documented 40–52% raster gate because no size/color tuning is allowed.

| Node | Upstream CSS source | size / color / weight | Upstream crop ink / avg | Rendered ink / avg | Δink / Δavg |
| --- | --- | --- | --- | --- | --- |
| composer `Pricing v4` chip | `composer.css:49`, `designme.css:168` | 13px / `--dm-fg2` / 400 | 200 / 15.38 | 281 / 23.42 | +40.5% / +52.2% (raster) |
| composer user bubble | `designme.css:281`, `composer.css:39` | 14px / `--dm-fg` / 400 | 1192 / 85.14 | 1192 / 91.69 | 0.0% / +7.7% |
| composer attachment chip | `designme.css:212` | 12.5px / `--dm-fg` / 400 | — | restored, not tuned | — |
| thinking header | `thinking.css:8,21` | 14px / `--dm-fg` / 400 | 958 / 68.43 | 1011 / 77.77 | +5.5% / +13.7% |
| thinking step label | `thinking.css:8,48,49` | 14px / `--dm-fg` (done: `--dm-fg2`) / 400 | 720 / 51.43 | 752 / 57.85 | +4.4% / +12.5% |
| thinking step time | `thinking.css:51` | 12px / `--dm-muted` / 400 | 75 / 8.33 | 85 / 9.44 | +13.3% / +13.3% |

The previous 11px/`t.Faint` chip, 12px/13px composer text and 13.5px thinking
text were pixel-tuned deviations and are reverted. The chip remains the one
documented raster outlier: its CSS values are exact, and the larger ink gap
is left visible rather than hidden by shrinking or greying the text.

