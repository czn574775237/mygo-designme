# decision-prompt parity

Upstream: `packages/react/src/components/decision-prompt/{DecisionPrompt.tsx,decision-prompt.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Demo copy: `components/decision-prompt.md` and `components/decision-prompt.html`.

## Matched anchors

| Element | Upstream | Native |
| --- | --- | --- |
| Panel | 16px padding, `--dm-r-card`, card shadow (`decision-prompt.css` `.dm-dpx.dm-panel`) | `t.CardStyle()` + 16px padding; 440px wide |
| Counter | 12px / 16px line, muted | `t.Muted`, 12px, fixed 16px line |
| Dots | 6px, current 16px, accent mark; done at 40% opacity | same widths/colours, `t.RadiusTiny` |
| Question | 14px / 500 / 20px | `tokens.Font(t, 500)`, 14px, fixed 20px |
| Option row | min-height 40, padding 6px 10px, 10px gap, `--dm-r-in`, 1px 50% rail inset, selected faint inset | same box; `t.Rail`/`t.Faint` at 50% |
| Number chip | 20px wide, 11px; picked fills accent / on-accent | same; Studio fills `t.FG` / `t.Surface` |
| Detail | pushed right, 12px muted | `Grow(1)` spacer, 12px muted |
| Footer | right-aligned 28px pills, 16px above a 50% line | same; Studio 16px off-white strip with ink primary |
| Summary | rows 13px / 20px, `Label` 92px muted, 50% dividers | same; first row flush, last row no border |
| Run line | check in the mark green, or the thinking dots | `glyphs` check / three-dot mark, 13px / 20px |

Copy is upstream's exactly: the three question texts, option labels and
details, `Agent decides`, and the demo's `Starting the redesign`.

## Honest gaps

- The card grows/shrinks through its height transition; the question body and
  summary enter/leave with the x±12 slide, but the per-piece stagger is omitted.
- The shimmer on the starting line is still a static thinking-dots mark; there is
  no moving highlight band.
- Double-clicking an option to continue is not ported. Keyboard picking,
  Enter to continue and `Skipped` are.
- The hidden `All questions answered` announcement is omitted; the summary
  rows are ordinary text.
- `Skipped` is `-1` in Go rather than upstream's `null`.

## Solid 2 calibration

Calibrated against `web/src/components/decision-prompt/{DecisionPrompt.tsx,decision-prompt.css,Demo.tsx}`.
Question/option body now enters from x=12 and exits to x=-12 over the in/out
transitions (exit 120ms, matching the fast leave); summary rises in the same
way at completion; progress dots animate width (16px current vs 6px) and
colour/opacity over the base transition. The card keeps its height transition
for grow/shrink.

Remaining gaps: the shimmer band on the “Starting the redesign” line is still
the static three-dot think mark; the per-piece 20ms staggered question/option
entrance, the 50ms summary-row stagger, double-click-to-continue, and the
hidden all-questions-answered announcement are not ported. `Skipped` remains
`-1` rather than `null`.
