# tool-rail parity

Upstream: `packages/react/src/components/tool-rail/{ToolRail.tsx,tool-rail.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
This checkout: `components/tool-rail.md` and `.html`.

## Matched anchors

| Anchor | Native |
| --- | --- |
| Bar | 44px wide, 352px tall; 8px top/bottom and 6px side padding; raised surface, pop shadow, pill/squared radius |
| Buttons | 32×32, centred 16px icons |
| Groups | Select/Pan; Sticky, Pen, Eraser, Shape, Connector, Text; Comment |
| Separators | 16×1 `--dm-line` hairlines, 8px top/bottom margins, 3.5px group gaps |
| Pick | accent at 12% with accent text; Studio `row-on` with `--dm-fg` |
| Hover / press | row fill then press fill, no scale |
| Tooltips | name and key, ink background |
| Roles | vertical toolbar, radiogroup, radio with checked |
| Keys | arrows wrap, V/H/S/P/E/R/A/T/C pick, no modifiers |

## Measured anchors

Studio's selected fill is `--dm-row-on`, not a `tokens.Theme` field:
`rgba(0,0,0,.065)` in light and `rgba(255,255,255,.12)` in dark. Blueprint's
pick is `--dm-accent` at 32% (dark: `--dm-accent-mark` at 12%).

## Honest gaps

- Every tool is in the tab order. Upstream puts only the picked tool there and
  reaches the rest with the arrows.
- Tooltips use MyGo's native delay (0.6s) rather than showing at once.
- Icons are locally drawn stand-ins for the upstream icon set.
- Blueprint uses squared corners, as the design notes ask, although the
  shared upstream CSS keeps `--dm-r-pill` at 999px.
