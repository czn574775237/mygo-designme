# line-chart parity

Upstream/Solid 2 template:
`packages/react/src/components/line-chart/{LineChart.tsx,line-chart.css}`
and `web/src/components/line-chart/{LineChart.tsx,line-chart.css,Demo.tsx}`
in `bydesignme/designme-dev`.

## Matched anchors

- Demo copy: title `Active editors`; projects `Website`, `Mobile app`, `Docs`;
  ranges `Day`, `Week`, `Month`; series names `Today`, `Yesterday`,
  `This week`, `Last week`, `This month`, `Last month`; `Now`,
  `Projected`, `Point`.
- Demo numbers: the same seeded wobble (`sin(seed*91.7+i*12.9898)*43758.5453`),
  the same per-range bases, scale factors and project sizes, and the month's
  own weekday shape.
- Layout: 440px panel, 16px padding and gap, 168px plot, 360px plot width,
  36px value column with -8px overflow margins, 12px column gap, a hairline
  under the head, values on the left; Studio draws the head and legend on
  off-white 16px strips that follow the card's corners (legend cells 28px
  pills, pressed uses the row fill).
- Drawing: sharp polyline segments, the accent line, vertical-gradient fills
  under the main and projected areas (SVG `linearGradient`, 20/10% light,
  30/15% dark, Studio dark 16/8%), a 12px open ring at `Now` with a centre dot
  (square in Blueprint), a dotted projection to the end, a dotted comparison
  in the chart palette's second colour, and dashed gridlines chosen about
  40px apart.
- Legend: 26px toggles on the content edge, pressed text FG and unpressed
  muted, dotted swatches for projected/compare, 4px gaps.
- Scale: a 1/2/2.5/5/10 step that gives three to four bands above zero with
  the top 4% over the highest value.
- Interaction: range switch, project menu, legend toggles with the
  one-line-always-on rule, pointer readout, and arrow-key/Home/End/Escape
  reading. The plot is a labelled focusable group; the readout and project
  menu animate their pose/opacity.
- Studio's project mark uses the ink tile with on-ink letter; other styles use
  the measured chart avatar anchors (`#126fe6`, `#834ff5`, `#27cf86`).

## Honest gaps

- **Line draw-in** is omitted. Upstream draws the lines from the left on
  mount and after each pick; native renders immediately so static captures
  settle.
- **Picker menu** opens inline under the head rather than as a floating
  popover. It is a labelled menu of full-width options, not a positioned
  overlay.
- **Comparison colour** is a measured anchor: `#7c4dff` light and `#9b7bff`
  dark from upstream `--dm-c2`; the theme tokens do not expose the chart
  palette.
- **Axis `Now`** is accent text under the latest point (or under the read
  point); neighbouring tick labels are not hidden, so they can meet on
  narrow ranges.
- **Guide line** is a solid hairline rather than upstream's dashed one.
- **Readout card placement** picks the side with room and clamps to the plot;
  it does not implement the narrow-plot "above, or below when high" variant.
- **Screen-reader table** of every point is not emitted. The plot has a
  dynamic group label and the readout is visible text; a hidden table is the
  remaining accessibility gap.
