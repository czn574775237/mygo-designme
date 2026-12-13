# Everything card — parity

## Upstream source

None. This is a gallery-composed summary card, not a port of one upstream
component. Its sections borrow the visual language of existing DesignMe
components so a reviewer can see the whole system in one frame; no 1:1 original
exists to match.

## Section sources

| Section | Visual language borrowed from |
| --- | --- |
| Header title, status pill, overflow | `status-pill` (pill shape and state dot) and `run-drawer` (panel header, overflow affordance). |
| Thread summary | `live-answer` and `comments` (author tag plus one-line message), truncated to a single line. |
| Progress timeline | `agent-run-timeline` (step strip) with `status-pill`'s bar fill; the cost line follows `run-cost`'s metric row. |
| Tool calls | `agent-run-timeline` and `run-drawer` tool rows: status mark, action name, duration. |
| Chart | `line-chart`'s plot and legend language, drawn locally with `ui.Painter`; the package does not import `linechart`. |
| Sources | `knowledge-sources` and `source-stack` numbered source chips. |
| Actions | `answer-action-bar` icon row and `action-cards` primary/secondary button treatment. |

## Matched anchors

- 440px wide, 560–680 DIPs settled height, one card surface with a hairline
  between sections.
- Type follows the system: 14px/600 header, 12.5px body lines, 11–11.5px meta
  and legend, 10.5px author tags.
- Colours, radii, spacing and shadows are `tokens.Theme` values; Blueprint
  squares the rounded shapes.
- Hover and press animate through `internal/motion`'s `fast` transition.
- The active step's fill is a live signal driven by `ui.Loop`, so motion is
  observable and testable rather than painted as a still.

## Honest gaps

- The copy is the gallery's own; it does not reproduce any upstream demo.
- The sparkline is a compact decorative summary: no axes, ticks, readout,
  range switch or projected line, unlike `line-chart`.
- The thread lines are static and truncated; there is no reply field or
  expansion.
- The source chips and action icons report no actions of their own; the card is
  a visual overview, not a working run drawer.
- The progress fill loops continuously rather than following a real run; the
  step index only changes when the caller sets it.
