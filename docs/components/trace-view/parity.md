# trace-view parity

Upstream: `packages/react/src/components/trace-view/{TraceView.tsx,trace-view.css}`
at DesignMe `4af23ba27e97c8df09dd8acde2e8dd5f71e11771`. Behaviour and copy:
`components/trace-view.md`; settled demo markup: `components/trace-view.html`.

## Matched

| Area | Upstream anchor | Native |
| --- | --- | --- |
| Head | title 14/500, status line, total tokens, total time | same order; time shown to two decimals |
| Key | LLM call / Tool call / Retrieval counts that have started | `RoleList` with the same labels and muted zero state |
| Axis | seconds labels every other tick over the same columns | percentage-positioned `s` labels, nearest tick step |
| Spans | name, kind mark, bar, tokens and latency per row | same columns; bars positioned by `Start/Axis` and `took/Axis` |
| Nesting | a guide per parent and 16px step per level | 16px indentation; root spans align with the title column |
| Kind colours | chart palette per kind | `AccentMark` (LLM), `WarnMark` (tool), `OKMark` (retrieval), `Muted` (agent) |
| Slow | tool over 2s turns amber and gets a `slow` tag | `WarnMark` bar, `Warn` time and tag |
| Details | start bar, kind, start, latency, tokens, input, output | same fields in a `RoleRegion`; close button `Close details` |
| Streaming | `time` hides later spans and running ones reach now | `Span.Running` + `Props.Time`, playhead status line |
| Studio | clipped card, neutral marks | clipped `CardStyle`, neutral tiles |

The gallery Demo is the settled first second of each reference: `Pricing
research`, `Running · 1 span`, one `Plan the steps` row and the captured
playhead. Blueprint light/dark read 681/745 tokens at 0.38/0.41s; Soft light/dark
656/683 at 0.37/0.38s; Studio light/dark 638/692 at 0.36/0.39s. The full
upstream run (`Search saved notes`, `fetch_page`, `Summariser`,
`Write the summary`, `Final answer`) lives in the package tests; inputs and
outputs are copied verbatim.

## Honest gaps

- Upstream recomputes an SVG-ish tree guide and a playhead line on every
  track. The port draws indentation and bars but no per-frame playhead line.
- A running bar has no bright leading edge and does not animate its width;
  it is laid out from the current `Time` each render.
- The axis has labels but no faint tick-line grid inside each bar track.
- Keyboard navigation between spans and Escape-to-close are not ported.
  Rows are real buttons and the close button returns focus through the
  platform's normal flow.
- Hover/selection use the theme's row fill; Studio's gliding highlight and
  reduced-motion entrance are not reproduced.
- Details close immediately instead of folding with the last span kept
  through the exit animation.
- The total tokens and status are recomputed in Go; upstream's `aria-live`
  status line is text only here.
