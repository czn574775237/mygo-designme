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

- The card's measured grow/shrink and the question's leave/enter pieces are not
  reproduced; `ui.Dynamic` swaps the question and summary directly. The root
  has a height/colour transition only.
- The shimmer on the starting line is a static thinking-dots mark; there is no
  moving highlight band.
- Double-clicking an option to continue is not ported. Keyboard picking,
  Enter to continue and `Skipped` are.
- The hidden `All questions answered` announcement is omitted; the summary
  rows are ordinary text.
- `Skipped` is `-1` in Go rather than upstream's `null`.
