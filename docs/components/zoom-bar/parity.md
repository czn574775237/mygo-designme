# zoom-bar parity

Upstream: `packages/react/src/components/zoom-bar/{ZoomBar.tsx,zoom-bar.css}`
and Solid 2 `web/src/components/zoom-bar/`.
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

| Anchor | Native |
| --- | --- |
| Bar | 4px padding, raised surface, pop shadow, 16px separators with 4px side margins, ~234px wide |
| Buttons | 32×32 icon buttons; level 48×32 (upstream `min-width: 48px`), 12.5px tabular figures |
| Steps | the twelve upstream levels, exact ordering |
| Bounds | 25% and 400% grey the step, keep focus and ignore its click |
| Demo | 100%, with Undo unavailable, matching Solid 2 `Demo.tsx` |
| Reset | pressing the level sets 100% |
| Keys | `−`, `+`/`=`, Shift 0 |
| Roles | toolbar “View”, named buttons, level label “Zoom N%, zoom to 100%” |
| Live | polite status text “Zoom N%” |
| Tooltips | name and shortcut, ink background |

## Motion / honest gaps

- Hover, press and disabled color changes ease on `--dm-t-fast` (colors only); the level text swaps instantly (upstream has no text animation either).
- A greyed step is announced as unavailable but remains in the tab order, as upstream asks; MyGo's `.AccessDisabled` carries that, not `.Disabled`.
- Tooltips use MyGo's native delay (0.6s) rather than showing at once.
- The live region is a clipped status text node; native screen readers read a new value when it changes, without a browser `aria-live` attribute.
- Undo, redo and fit only call the caller; the bar owns no history or canvas.
- Blueprint squares corners through `round()`, matching the global Blueprint rule.
- `/tmp/ref-all/zoom-bar` captures 125% mid-step in some themes; Solid 2's settled Demo is 100%.
