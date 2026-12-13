# line-chart parity

Upstream: `components/line-chart.md`, `components/line-chart.html`, and
`packages/react/src/components/line-chart/{LineChart.tsx,line-chart.css}` in
`bydesignme/designme-dev`.

## Matched anchors

- Demo copy: title `Active editors`; projects `Website`, `Mobile app`, `Docs`;
  ranges `Day`, `Week`, `Month`; series names `Today`, `Yesterday`,
  `This week`, `Last week`, `This month`, `Last month`; `Now`,
  `Projected`, `Point`.
- Demo numbers: the same seeded wobble (`sin(seed*91.7+i*12.9898)*43758.5453`),
  the same per-range bases, scale factors and project sizes, and the month's
  own weekday shape.
- Layout: 440px panel, 16px padding, 162px plot, 360px plot width, 36px
  value column, 12px column gap, a hairline under the head, values on the
  left.
- Drawing: sharp polyline segments, the accent line, a fading area beneath it,
  an open square at `Now`, a dotted projection to the end, a dotted comparison
  in the chart palette's second colour, and dashed gridlines chosen about
  40px apart.
- Scale: a 1/2/2.5/5/10 step that gives three to four bands above zero with
  the top 4% over the highest value.
- Interaction: range switch, project menu, legend toggles with the
  one-line-always-on rule, pointer readout, and arrow-key/Home/End/Escape
  reading. The plot is a labelled focusable group.
- The projection carries the value at `Now` along the comparison's shape when
  the view does not pass its own values.

## Honest gaps

- **Line draw-in** is omitted. Upstream draws the lines from the left on
  mount and after each pick; native renders immediately so screenshots
  settle.
- **Fills** are flat translucent accents instead of the upstream vertical
  gradient (mygo's SVG parser does not paint gradients). They are kept very
  pale, 5% for the main area and 3% for the projection, so the pixels under
  the line stay near white as upstream's gradient does.
- **Picker menu** opens inline under the head rather than as a floating
  popover. It is a labelled menu of full-width options, not a positioned
  overlay.
- **Comparison colour** is a measured anchor: `#7c4dff` light and `#9b7bff`
  dark from upstream `--dm-c2`; the theme tokens do not expose the chart
  palette. The picker marks use upstream's avatar anchors: `#126fe6`,
  `#834ff5` and `#27cf86`.
- **Axis `Now`** is accent text under the latest point (or under the read
  point); neighbouring tick labels are not hidden, so they can meet on
  narrow ranges.
- **Guide line** is a solid hairline rather than upstream's dashed one.
- **Readout card placement** picks the side with room and clamps to the plot;
  it does not implement the narrow-plot "above, or below when high" variant.
- **Screen-reader table** of every point is not emitted. The plot has a
  dynamic group label and the readout is visible text; a hidden table is the
  remaining accessibility gap.
