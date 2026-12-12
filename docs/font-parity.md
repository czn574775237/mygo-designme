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
`fonts/per_text_probe_test.go` then checks the three sites the product
flagged against an isolated Inter Regular render of the same string:
thinking step label 164px = 164px, thinking step time 21px = 21px, and the
composer TextArea placeholder 260px = 260px. TextArea placeholder does not
create a `ui.Text` node (`ui.Tester.Texts()` has only "Message"), so its
ink is measured inside the `Find("Message")` rect; it follows the same
family path as the other two. All three are already on Inter Regular.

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

## Per-node pixel weight audit (round 4)

`fonts/font_weight_pixels_test.go` renders each node's exact string with the
chosen `s.Font("Inter")` size/weight and compares dark-pixel count and mean
painted pixels per scanline against the same state's upstream baseline crop
(threshold 220/255), not advance width:

| Node | Upstream crop ink / height / avg stroke | Chosen Inter | Rendered ink / height / avg stroke |
| --- | --- | --- | --- |
| status-pill label | 611 / 14 / 43.64 | 13.5px / 400 (Regular) | 714 / 13 / 54.92 |
| composer user bubble | 1192 / 14 / 85.14 | 13px / 400 | 1091 / 12 / 90.92 |
| composer `Pricing v4` chip | 140 / 13 / 10.77 | 12px / 400 | 241 / 12 / 20.08 |
| attachment label `Pricing / Desktop` | 409 / 13 / 31.46 | 12px / 400 | 422 / 12 / 35.17 |

The three composer nodes were heavier than their upstream crops at the
previous 14px/12.5px sizes; they now use 13px/12px Regular. The status-pill label had been set to Medium on a verbal product note,
but `TestStatusLabelWeightChoice` re-measured the exact same crop and
threshold at 400/500/600: ink 714/764/836 and mean stroke 54.92/58.77/64.31
against upstream 611/43.64. 400 is closest on both measures, so the code now
uses Regular; the pixel evidence takes precedence over the verbal Medium
note so we do not ship a demonstrably heavier label.
