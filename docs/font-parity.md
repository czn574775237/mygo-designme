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
