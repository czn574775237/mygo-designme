# set-limit parity

Upstream / Solid 2 template: `web/src/components/set-limit/{SetLimit.tsx,set-limit.css,Demo.tsx}`
(the calibrated template), validated against `/tmp/ref-all/set-limit`.

## Matched anchors

- **Settled demo is Solid's `SetLimitDemo`: cap $170, spent $128, forecast $184,
  Pause runs at the cap on**, so the line is the warning "Forecast passes your
  cap around Oct 27. Runs will pause." The soft reference screenshots show this
  state; the blueprint and studio reference screenshots still capture the older
  200/on-track upstream state (an upstream capture difference, not a layout
  difference).
- Card: 16px padding, 14px gaps, title 14/500 on 21px, subtitle 12/18 muted,
  header aligned on the first baseline; title and cap group on one baseline.
- Cap field: "Cap" 12px muted, `$` and a 3ch right-aligned tabular figure in a
  surface field with 3px × 8px padding, field radius, inset 50% field-line that
  strengthens to 50% field-line-strong on focus, 500 weight, -0.02em tracking;
  symbols stay put while the figure is typed.
- Bar: 12px high, 6px × --dm-rk-s corners (square in Blueprint), chip rail,
  8px above and below, Studio inset hairline. Spent width
  `spent/cap × pct(cap)` in `AccentMark`; forecast band from the spent edge
  with 45%/18% accent stripes at -45°, 3px/3px; legend uses the same 3px hatch
  at 8px swatches. 6×26 ink knob, no amount label.
- Warning line: faint warning tint (WarnBg at 45%; 9% in dark), 8px × 10px
  padding, filled warning triangle in `WarnMark` with a surface-coloured
  exclamation cutout (two monochrome icon layers), 12.5px/18px text in FG,
  no radius in Blueprint. On track: green circled check in `OKMark` and
  "On track. About $16 left at month end."
- Footer: hairline top with 16px top padding, label 13/20, 30×18 switch with a
  14px knob and base-duration position transition; checked track is accent
  with an inset accent-mark ring, and the knob takes `OnAccent` (dark in
  Blueprint). Studio's foot is a strip with negative side/bottom padding and
  card-bottom radius.
- Motion: bar fills and forecast transition width over 800ms with the theme
  ease; the knob's left eases over 450ms on an ease-out cubic; colours and the
  switch use the base/fast tokens.
- Verified against `/tmp/ref-all`: soft-light 1.80% → 0.76%, soft-dark 2.46%
  → 0.80%.

## Honest gaps

- **Typing commit.** The native field writes a valid figure straight into the
  cap and clamps rejected digits out; there is no blur/Escape draft commit, so
  an out-of-range draft stays as typed until corrected. Values are not snapped
  to `step` when typed.
- **Slider value text.** The `slider` exposes its numeric value rather than
  `aria-valuetext` "$170".
- **Bar fill-in.** Upstream fills from 0 200ms after mount; native starts at
  the settled fill so static shots stay settled.
- **`message` returns text.** Upstream returns any node; native returns a
  string styled as the line.
- **No lock.** As upstream, the library only displays and edits the cap.
