# run-drawer parity

Upstream: `packages/react/src/components/run-drawer/{RunDrawer.tsx,run-drawer.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Behavioural reference: `components/run-drawer.md` and its example data; markup
reference: `components/run-drawer.html`.

## Matched anchors

| Anchor | Upstream | Native |
| --- | --- | --- |
| Card | 100% wide, 472px, card radius and shadow | 440px in `StageProps` (`Width`), 472px, `CardStyle`; 160px canvas + 312px drawer |
| Canvas | stage fill, 16px dot field | `t.Stage`, with a dotted layer (1.4px dots at 16px) painted over it |
| Drawer height | 312px, min 120, max frame-64 | 312 default, 120..408 for the 472px card |
| Folded | head alone, 45px | 45px |
| Head | 16px inset, 30px fold button, meta 12.5px muted | same |
| State tag | 20px, 11.5px 500, accent/warn/ok/bad/grey | same; running has the spinner |
| Tabs | underline, 12.5px, hairline edge to edge | same; 2px accent underline |
| Panel head | 29px, 12px muted, hairline under it | same |
| Timeline | 30px rows, 42% name column, 56px time column | same proportions |
| Kind colours | trigger orange, AI/model violet, tools teal, app/output blue, branch yellow, wait pink, approval green, retry amber hatch | same measured hex pairs (`designme.css:38-39, :83-84`) |
| Studio timeline | grey tiles, grey bars (steps darker than calls), running bar accent | same |
| Failed / stopped | red bar, faint bar, "Failed"/"Stopped" right | same |
| Waiting notice | amber tint, warning sign, Reject white, Approve in warning tint | same |
| Log | 62px time, 56px level tag, bold title then message, error tint | same |
| Level menu | menu button "All levels", items with counts | popover menu with `Radio` and `Trailing` counts |
| Data | 176px step list, 2fr/3fr Field/Value rows | same |
| Strip | 34px tiles, 14px wires, status rings, tick, name while active | same |
| Follow | toggle, filled a step stronger than hover | same; Studio uses its own selected fill |
| Resize | separator with range, arrows ±24, Home/End | same, plus pointer drag |
| Settled demo | running at 1.25s: four rows, Running chip, compact head | same `StageProps` at 440px |
| Compact layout | @container 620/440: 1fr/30%/48px rows, no label/meta/Follow, icon-only Stop, chevron down while open | `Compact` prop does the same |
| Card bounds | 500..939 × 214..685 in the 1440×900 stage (440×472) | same, measured from the same stage |
| Reduced motion | no entrances, static running bar | rows are static already; `FrozenSpinner` pins the spinner |

## Honest gaps

- Follow keeps no scroll position: the body scrolls, but it does not jump to the
  newest row or centre the running tile as the run advances.
- Row entrance (6px rise + blur) and the running bar's 1.2s opacity pulse are
  not animated; bars are static.
- The timeline's axis uses evenly spaced tick labels instead of absolute
  positions measured from the track's width.
- A step's data is ordered `[]Field` rather than upstream's `unknown`; a nested
  object is rendered as the string the caller provides, not re-serialised.
- No `canvas` override: the strip of the workflow's steps is always drawn.
- Upstream's container queries are static in the port: `Compact` trims the
  head and timeline columns, but a narrow window does not flip it on by
  itself. The settled card shows no run title in its head, as the six
  reference frames do; a wide, non-compact card shows "Test run #2088".
- The drag grip's handle is invisible at rest (upstream shows it on hover);
  the 12px strip still drags and takes the arrow keys.
- The fail/retry/wait names in each row's accessible label follow upstream's
  words, but the level filter's menu items are menu items with radio marks, not
  `menuitemradio` (no such role in mygo beta.12).
- The drawer is a region named Run at the root; the content below the tabs is a
  tab panel, and each tab is a real tab role with its checked state.
