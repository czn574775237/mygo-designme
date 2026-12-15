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

The gallery Demo follows the Solid 2 calibrated demo: `Pricing research`,
`Running · 1 span`, one `Plan the steps` row at `0.37s` with `656 tokens`
(0.33s latency) in all six themes, axis 5. The pinned upstream reference
captures a slightly later animated frame (two rows), so that offset is an
intentional settled-state difference. The full upstream run (`Search saved
notes`, `fetch_page`, `Summariser`, `Write the summary`, `Final answer`) lives
in the package tests; inputs and outputs are copied verbatim.

## Honest gaps

- Upstream recomputes an SVG-ish tree guide and a playhead line on every
  track. The port draws indentation and bars but no per-frame playhead line.
- Running bars now carry a bright leading edge and ease width changes
  (160ms linear); the playhead line shows only while live at 0.75 opacity.
  Slow tool bars use the amber stripe hatch.
- The axis has tick lines in the bar tracks; tick labels are centred except
  the first, and the `Tokens`/`Time` headers no longer wrap.
- Keyboard navigation between spans and Escape-to-close are still not ported.
  Rows are real buttons and the close button returns focus through the
  platform's normal flow.
- Hover/selection use the theme's row fill; Studio's gliding highlight is not
  reproduced.
- Details now enter/exit with a fade-and-rise transition and Studio foot-strip
  styling; the last span is kept through the exit, but the height itself is
  not measured into a 0fr fold.
- The total tokens and status are recomputed in Go; upstream's `aria-live`
  status line is text only here.
- The gallery demo is calibrated to Solid 2 (`0.37s`, 656 tokens, axis 5 in
  every theme); static parity is 0.50–1.68% depending on how far the pinned
  reference frame had animated.
