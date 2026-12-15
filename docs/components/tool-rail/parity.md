# tool-rail parity

Upstream: `packages/react/src/components/tool-rail/{ToolRail.tsx,tool-rail.css}`
and Solid 2 `web/src/components/tool-rail/`.
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

| Anchor | Native |
| --- | --- |
| Bar | 40px wide, 314px tall (9×32 + 2 separators + 8 padding), 4px padding all round, raised surface, pop shadow, pill radius (square in Blueprint) |
| Buttons | 32×32, 16px icons, local stand-ins; hover gives `--dm-row` + FG, press deepens |
| Groups | Select/Pan; Sticky, Pen, Eraser, Shape, Connector, Text; Comment |
| Separators | 16×1 `--dm-line` hairlines, 4px top/bottom margins, no extra group gap |
| Pick | Soft accent 12% + accent text; Blueprint `--dm-bp-pick` (accent 32% light / mark 12% dark); Studio `--dm-row-on` + FG |
| Hover / press | Colors transition on `--dm-t-fast`; picked tool keeps its pick fill on hover |
| Tooltips | name and key, ink background |
| Roles | vertical toolbar, radiogroup, radio with checked |
| Keys | arrows wrap, V/H/S/P/E/R/A/T/C pick, no modifiers |

## Motion / honest gaps

- Hover, pick and press color changes ease on `--dm-t-fast`; nothing scales or translates on press (Blueprint global square rule respected).
- Every tool is in the tab order; upstream puts only the picked tool there and reaches the rest with the arrows.
- Tooltips use MyGo's native delay (0.6s) rather than showing at once.
- Icons are locally drawn stand-ins for the upstream icon set.
- Soft corners use circular radii from `tokens.Theme`; the upstream browser draws squircles.
