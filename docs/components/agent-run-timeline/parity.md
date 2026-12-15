# agent-run-timeline parity

Upstream: `packages/react/src/components/agent-run-timeline/{AgentRunTimeline.tsx,agent-run-timeline.css}`
and `components/agent-run-timeline.{md,html}` in `bydesignme/designme-dev`.

## Matched anchors

- 16px panel padding, 22px neutral head tile, 22px step icon tiles, 32px rows,
  14px bars at top 9, 176px label column and 44px duration column; 13px/500
  title, 12.5px status and labels, 12px durations.
- Axis label shape (`0s`, `3s`, …), quarters of the span, playhead time tag.
- Kind palette: model `#7c4dff`, tool `00a2bf` mixed with the teal text slot,
  app `f76700` mixed with the orange text slot; dark variants `#9b7bff`,
  `#22cce8`, `#ffa033`.
- Tinted Running/Done tag (a blue pill with spinner while live, green check
  when done; Blueprint uppercase), per-kind totals, footer figures
  (`total`, `cost`, `step(s)`, `retry/retries`), failed tag and retry link.
- Upstream demo copy and the full eight-step run; the settled demo follows
  the Solid 2 demo at 2.3 seconds (`Read 6 files, Search Figma`, 2.3s total,
  $0.04 cost, 3 steps, 0 retries), not the end state. Pinned upstream
  reference shots capture an earlier 0.6s frame, so bar lengths and figures
  differ intentionally.
- Accessibility: the kind key is a list labelled "Time by kind of step", each
  step's label and duration are text, and failed steps say "2 failed" in words.
- Axis labels under the playhead marker are hidden by an overlap threshold,
  and the playhead time tag is centred at its percent.

## Honest gaps

- Blueprint's running bar uses native stripes (the marching offset is still
  static); Soft/Studio bars use the kind-colour gradient plus an animated
  sheen and bright leading edge, with a 250ms width transition behind the
  playhead.
- The playhead time tag is centred at its percent, tick labels use the same
  centring and hide behind the tag; each row still carries its own lane
  playhead rather than one full-height overlay.
- Live status text carries a clipped highlight sweep, the running icon
  breathes (1.8s opacity, Blueprint/Ease), step rows enter staggered by 40ms,
  and the retry link fades in. `Frozen` (used by the static demo) and reduced
  motion pin every loop.
- Studio matches the footer strip (`strip` background, 21px vertical padding,
  bottom card radius, `tnum`), and the header tag uses the blueprint accent
  tint/text/spinner.
- Brand marks (Figma, GitHub, Slack) are replaced by a neutral app tile; no
  third-party artwork is copied.
- `color` on a step is not exposed: kind colours are used throughout, and the
  running-icon bump when a step finishes is not animated.
- Static parity after calibration: soft 1.35–1.58%, blueprint/studio
  1.6–2.2% including the 0.6s vs 2.3s playhead state and local neutral
  brand tiles; `Frozen` pins the live loops for the 1440×900 shots.
