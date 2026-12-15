# source-stack parity

Upstream: `packages/react/src/components/source-stack/{SourceStack.tsx,source-stack.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
This checkout: `components/source-stack.md` and `.html`.

## Matched anchors

| Anchor | Native |
| --- | --- |
| Answer | 14px / 1.6, 440px column, centered |
| Pill | 30px, 4/0 padding 6 left / 10 right, pill radius, 12.5px, chip fill |
| Marks | first four, 18px circles, 9px letters; Studio neutral chip |
| Count | exact “1 source” / “8 sources” wording |
| Chips | 24px, 12px, pill radius; All, Web, Files, Figma |
| Rows | 22px mark, 13px title, 12px muted host, 7/6 padding |
| Relevance | 36×4 track with accent mark, meter role and “Relevance N%” tooltip |
| Open | 24px icon button, “Open source”, ext glyph, 50% until the row is hovered |

## Measured anchors

Avatar fills are upstream anchors tokens do not expose: blue `#126fe6`, red
`#d73341`, green `#27cf86`, purple `#834ff5`, pink `#cf3288`, cyan `#28c9d8`,
yellow `#e9ac1a`. Mark ink is chosen by luminance: white above the threshold,
near-black below, which matches those seven upstream ink pairs. Studio's
`--dm-row-on` (`rgba(0,0,0,.065)` light, `rgba(255,255,255,.12)` dark) is not
a theme field.

## Honest gaps

- Relevance bars render at their settled width and do not animate from zero.
- Rows enter together rather than staggering 40ms per row; filter reflow/glide uses the native transitions described below.
- Studio's stacked inset overlays are emulated with the equivalent composited fill.
- Marks use luminance for their ink rather than per-avatar ink tokens.

## Solid 2 calibration

Calibrated against `web/src/components/source-stack/{SourceStack.tsx,source-stack.css,Demo.tsx}`.

- Answer is 14px on the `.dm-msg` 1.65 line-height.
- Filter chips are white surface tiles with an inset `pick-line`/`pick-on`
  edge (50%): Soft/Blueprint hover shows the stronger `faint` edge; Studio adds
  the `--dm-row` / `--dm-row-on` overlay (measured 4%/7% and 6.5%/12% of FG over
  `--dm-chip`) while keeping the quiet edge. The pill uses chip-fill, switches
  its chevron over 400ms, and in Studio composites the row fill while hovered
  and the stronger row-on fill while open.
- Rows animate position/opacity/size on filter changes, enter/exit, and no
  longer use per-row hover fills: one absolute highlight at 38px glides between
  rows over 260ms (`mx-glide`). The open list folds with a height/opacity
  transition rather than appearing at once.
- The open-source button is opacity 0 until its row is hovered or the button is
  focus-visible; pill marks and buttons are square in Blueprint; Studio marks
  use the 1.4 mark radius.

Remaining gaps: the list's `0.8s` relevance-bar `scaleX(0)` entrance is not
animated (bars render at their settled width); rows enter together rather than
staggering 40ms per row; Studio's stacked inset overlays are emulated with the
equivalent composited fill. Blueprint/Studio references in `/tmp/ref-all` show
the list closed; the native `Demo` matches Solid's `defaultOpen` list.
