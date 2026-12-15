# stat-cards parity

Upstream/Solid 2 template:
`packages/react/src/components/stat-cards/{StatCards.tsx,stat-cards.css}`
and `web/src/components/stat-cards/{StatCards.tsx,stat-cards.css,Demo.tsx}`
in `bydesignme/designme-dev`.

## Matched anchors

- Demo copy and values: title `Workspace`; cards `Agent runs`,
  `Active editors`, `Hours saved`, `Agent spend`; periods `7 days`,
  `30 days`, `Quarter`; comparisons `vs previous 7 days`,
  `vs previous 30 days`, `vs last quarter`.
- Numbers and changes per period, including prefix `$`, suffix `h`, the true
  minus (`−3%`) and `LowerIsBetter` for spend turning a fall green.
- The seeded wobble that makes each period's sparkline shape a little
  different.
- Card anatomy: 16px padding, 14px icon at FG2 with a 6px gap, 12.5px/18 muted
  label wrapped to two lines (46px text column), 14px/20 medium number, 20px
  tinted change chip in OK/Bad with 0/6 padding and 12px medium text, 34px
  sparkline with a 4px top margin; four 102.5×138px cards with 10px gaps in
  a 440px block.
- Head: 14px/20 medium title on the left and the period switch (26px buttons
  in a 2px-padded chip track) on the right.
- Studio: one clipped 440px panel with radius and shadow; 48px-minimum
  off-white head strip with 16px padding and a hairline; four surface cells
  split by 1px half-strength line gaps, 16px cell padding.
- Sparklines: a thin line and a translucent area, each scaled to the shared
  `SparkRange` when given, otherwise to that card's lowest and highest point.
- Interaction: the period switch updates every card together; the switch is
  a labelled group with the active option selected.

## Honest gaps

- **Number roll-up and sparkline draw-in** are omitted; static renders show
  final values immediately, so static captures settle.
- **Sparkline fill** appears only in Studio, as upstream hides the area in
  Soft and Blueprint. It is a flat translucent colour rather than the
  upstream vertical gradient (mygo's SVG parser does not paint gradients).
- **Change tooltip** is not drawn. Upstream shows `compare` on hover; native
  exposes it in the chip's accessible name instead.
- The card height is pinned to 138px for the four two-line-label demo cards;
  unusually long translated labels or single-line labels do not reflow the
  card to its intrinsic height.
- **Card colour** comes from the measured chart palette: the accent,
  `#7c4dff` / `#9b7bff` violet, the theme's green `OKMark` and orange
  `WarnMark`. Upstream's exact `#00a23d` / `#f76700` are close but not
  identical in every theme.
- Blueprint's uppercase labels are not applied.
