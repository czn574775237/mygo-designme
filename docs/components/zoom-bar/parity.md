# zoom-bar parity

Upstream: `packages/react/src/components/zoom-bar/{ZoomBar.tsx,zoom-bar.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
This checkout: `components/zoom-bar.md` and `.html`.

## Matched anchors

| Anchor | Native |
| --- | --- |
| Bar | 4px padding, raised surface, pop shadow, 16px separators |
| Buttons | 32×32 icon buttons; level 55×32, 12.5px tabular figures |
| Steps | the twelve upstream levels, exact ordering |
| Bounds | 25% and 400% grey the step, keep focus and ignore its click |
| Demo | Undo starts muted, as the settled upstream shot draws it |
| Reset | pressing the level sets 100% |
| Keys | `−`, `+`/`=`, Shift 0 |
| Roles | toolbar “View”, named buttons, level label “Zoom N%, zoom to 100%” |
| Live | polite status text “Zoom N%” |
| Tooltips | name and shortcut, ink background |

## Honest gaps

- A greyed step is announced as unavailable but remains in the tab order, as
  upstream asks; MyGo's `.AccessDisabled` carries that, not `.Disabled`.
- Tooltips use MyGo's native delay (0.6s) rather than showing at once.
- The live region is a clipped status text node; native screen readers read a
  new value when it changes, without a browser `aria-live` attribute.
- Undo, redo and fit only call the caller; the bar owns no history or canvas.
- Blueprint uses squared corners, as the design notes ask, although the
  shared upstream CSS keeps `--dm-r-pill` at 999px.
