# step-loader parity

Upstream: `packages/react/src/components/step-loader/{StepLoader.tsx,step-loader.css}`,
page `components/step-loader.md`, settled demo markup `components/step-loader.html`.

## Matched anchors

- Copy: Reading Figma frames / Read 4 frames, Matching tokens / Matched 18
  tokens, Writing components / Wrote 3 components, Checking contrast /
  Contrast passes, `Ready for review`, `1/4`…`4/4`.
- Row: 40px pill (36px in Studio), 250px minimum, Surface fill, theme shadow,
  pill radius (square in Blueprint), loader 16px, count 12.5px Muted.
- Track: 250px, four equal 3px segments with the theme rail and accent fill;
  done and running segments fill, the current one holds 45%.
- Fold: Surface card, `14 × RK` radius, `6/10/18px` margins in Soft and
  Blueprint, Studio's round card with 8px padding and 20px rows.
- Row states: done `FG2` with the vivid OK check, running `FG`, upcoming
  `Muted` with the faint dot. The Done text replaces the label.
- Loaders: radar, dots, ring and bars; the row and list marks share them.
- Accessibility: the row is a `ButtonBase` with `Expanded`; the track is
  `RoleProgress` with `Range(0, n, current)` and the matching count value. A closed
  list is not mounted, so its rows leave the keyboard and accessibility tree.
- Four loaders, all six themes.

## Differences (not hidden)

- The list folds with a fade-and-rise enter/exit (not a measured 0fr/auto
  height); its rows settle one after another (40ms + 24ms × index) while the
  list is live.
- Track fills animate width rather than upstream's `transform: scaleX`; the
  running segment's 2.2s transition is shortened to the shared 900ms so a
  static capture settles.
- The radar's open arc and the dots' turn are native boxes and poses, not
  upstream's pseudo-element CSS; `Frozen` and reduced motion pin them.
- The label carries a clipped shimmer sweep while running and the loader /
  done mark crossfades through a scale+opacity `ui.Animate`; `Frozen` and
  reduced motion disable both.
