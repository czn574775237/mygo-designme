# agent-run-timeline parity

Upstream: `packages/react/src/components/agent-run-timeline/{AgentRunTimeline.tsx,agent-run-timeline.css}`
and `components/agent-run-timeline.{md,html}` in `bydesignme/designme-dev`.

## Matched anchors

- 16px panel padding, 34px neutral head tile, 30px step icon tiles, 32px rows,
  14px bars at top 9, 176px label column and 44px duration column.
- Axis label shape (`0s`, `3s`, …), quarters of the span, playhead time tag.
- Kind palette: model `#7c4dff`, tool `00a2bf` mixed with the teal text slot,
  app `f76700` mixed with the orange text slot; dark variants `#9b7bff`,
  `#22cce8`, `#ffa033`.
- Tinted Running/Done tag (a blue pill with spinner while live, green check
  when done; Blueprint uppercase), per-kind totals, footer figures
  (`total`, `cost`, `step(s)`, `retry/retries`), failed tag and retry link.
- Upstream demo copy and the full eight-step run; the settled demo is the
  reference frame at 1.2 seconds (Plan the change running), not the end state.
- Accessibility: the kind key is a list labelled "Time by kind of step", each
  step's label and duration are text, and failed steps say "2 failed" in words.
- Axis labels under the playhead marker are hidden, leaving 3s/6s/9s/12s and
  the separate centred 1.2s marker.

## Honest gaps

- Blueprint's running bar is hatched with native stripes; its marching offset
  and the Studio gradient are not reproduced.
- The playhead's time tag is left-aligned at its percent rather than centred,
  and axis labels it covers are not faded. The head tile is not a separate
  column overlay; each row carries its own lane playhead.
- Shimmer on the live status line, the icon's breathing ring, the step
  entrance stagger and bar easing are not animated. Static demos settle.
- Brand marks (Figma, GitHub, Slack) are replaced by a neutral app tile; no
  third-party artwork is copied.
- `color` on a step is not exposed: kind colours are used throughout.
