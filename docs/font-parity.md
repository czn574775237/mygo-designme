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

`fonts/fonts_test.go` verifies both families register successfully on this platform.

## Explicit weights in components

Components no longer rely on MyGo's 400 fallback:

- status-pill: root label, live label, meta, file chip type/name all use
  `t.WeightRegular`.
- thinking: header title, step label, step time and step result use
  `t.WeightRegular` (Studio title keeps upstream Medium).
- composer: text area, placeholder, thread line and option labels use
  `t.WeightRegular`.

## Remaining rasterization difference

Native text is rasterized by Core Text from TTF; upstream is rasterized in
Chromium from WOFF2 over the same Inter design. Small stem-width differences at
13–14px remain and are recorded in each component's `parity.md`. They are not
font-weight mismatches: the requested weight now maps to the matching face.
