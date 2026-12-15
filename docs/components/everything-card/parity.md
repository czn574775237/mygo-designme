# Everything card — parity

## Template

Solid 2 template: `web/src/components/everything-card/{EverythingCard.tsx,everything-card.css,Demo.tsx}`.
It is a gallery-composed summary card rather than an upstream DesignMe
component; its sections borrow the visual language of other DesignMe
components so a reviewer sees the whole system in one frame.

## Section sources

| Section | Visual language borrowed from |
| --- | --- |
| Header title, status pill, overflow | `status-pill` and `run-drawer`. |
| Thread summary | `live-answer` and `comments` (author tag plus one-line message), truncated to a single line. |
| Progress timeline | `agent-run-timeline` with `status-pill`'s bar fill; the cost line follows `run-cost`. |
| Tool calls | `agent-run-timeline` / `run-drawer` tool rows: status mark, action name, duration. |
| Chart | `line-chart`'s plot and legend language, drawn locally with `ui.Painter`. |
| Sources | `knowledge-sources` / `source-stack` numbered source chips. |
| Actions | `answer-action-bar` icon row and `action-cards` button treatment. |

## Matched anchors

- 440px wide, 560–680 DIPs settled height, one card surface with a hairline
  between sections; Blueprint squares rounded shapes; 16px section padding
  and 8px section gaps; chart sparkline is 120px high (1px top margin in
  Blueprint).
- Type and colour follow the template: 14/600 header, 12.5px body lines,
  11–11.5px meta/legend, 10.5px author tags, 30px secondary/primary buttons
  and 28px icon buttons with 14px glyphs.
- Settled demo matches `EverythingCardDemo`: step 2 (Review) and fill 0, so
  there is no unconditional loop. `Live.Fill` drives the active bar's width
  with a slow linear width transition, as `.ev-track i` does; `Live.Step`
  moves the active step.
- Hover and press on actions animate through `internal/motion`'s fast
  transition; source chips and icon buttons transition colours.

## Honest gaps

- The copy is the gallery's own; it does not reproduce any upstream demo.
- The sparkline is a compact decorative summary: no axes, ticks, readout,
  range switch or projected line, unlike `line-chart`.
- The thread lines are static and truncated; there is no reply field or
  expansion.
- The source chips and action icons report no actions of their own; the card is
  a visual overview, not a working run drawer.
- Step names and the tool/thread lines do not animate colour; only the active
  bar width and button/chip states transition.
