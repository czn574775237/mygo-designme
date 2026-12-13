# stat-cards parity

Upstream: `components/stat-cards.md`, `components/stat-cards.html`, and
`packages/react/src/components/stat-cards/{StatCards.tsx,stat-cards.css}` in
`bydesignme/designme-dev`.

## Matched anchors

- Demo copy and values: title `Workspace`; cards `Agent runs`,
  `Active editors`, `Hours saved`, `Agent spend`; periods `7 days`,
  `30 days`, `Quarter`; comparisons `vs previous 7 days`,
  `vs previous 30 days`, `vs last quarter`.
- Numbers and changes per period, including prefix `$`, suffix `h`, the true
  minus (`−3%`) and `LowerIsBetter` for spend turning a fall green.
- The seeded wobble that makes each period's sparkline shape a little
  different.
- Card anatomy: icon and label, 19px number, tinted change chip in the OK or
  Bad hue, 30px sparkline below; four 102.5×155px cards with 10px gaps in a
  440px block, titles wrapping to two lines, with a head holding the title
  and the period switch at the top right.
- Sparklines: a thin line and a translucent area, each scaled to the shared
  `SparkRange` when given, otherwise to that card's lowest and highest point.
- Interaction: the period switch updates every card together; the switch is
  a labelled group with the active option selected.

## Honest gaps

- **Number roll-up and sparkline draw-in** are omitted; static renders show
  final values immediately, so screenshots settle.
- **Sparkline fill** appears only in Studio, as upstream hides the area in
  Soft and Blueprint. It is a flat translucent colour rather than the
  upstream vertical gradient (mygo's SVG parser does not paint gradients).
- **Change tooltip** is not drawn. Upstream shows `compare` on hover; native
  exposes it in the chip's accessible name instead.
- **Studio head strip** is approximated: the period switch and title sit on
  the panel background rather than an off-white strip, and the four cells use
  fixed 14px padding without the strip's full-bleed edges.
- **Card colour** comes from the measured chart palette: the accent,
  `#7c4dff` / `#9b7bff` violet, the theme's green `OKMark` and orange
  `WarnMark`. Upstream's exact `#00a23d` / `#f76700` are close but not
  identical in every theme.
- Blueprint's uppercase labels are not applied.
