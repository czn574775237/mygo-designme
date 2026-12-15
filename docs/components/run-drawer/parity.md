# run-drawer parity

Upstream: `packages/react/src/components/run-drawer/{RunDrawer.tsx,run-drawer.css}`
and Solid 2 `web/src/components/run-drawer/{RunDrawer.tsx,run-drawer.css,Demo.tsx}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

| Anchor | Upstream | Native |
| --- | --- | --- |
| Card | 100% wide, 472px, card radius and `--dm-shadow` | 440px in `StageProps`, 472px, local card shadow fix for Blueprint ring / Studio card shadow |
| Canvas | stage fill, 16px dot field (1px solid radius, 2px tile) | `t.Stage`, dots 2×2 at `7 + 16n` in `t.FG` 9% (matches the rendered 2px dot) |
| Drawer height | 312px, min 120, max 408; folded 45px (Studio 63px) | same; Studio folded 63px and open head 50px |
| Head | 16px inset, 30px fold button, meta 12.5px muted; Studio 50px open head on `--dm-strip`, 16px from top, 4px above tabs | same; Studio padding-top 12 while open (content 16 from strip top), 0 folded |
| Tabs | underline, 12.5/13px, hairline edge to edge; Studio tabs continue the strip with a `--dm-line` bottom | 32px tabs, 16px inset, 2px underline, Colors transition; Studio strip background + full line |
| Panel head | 29px, 12px muted, hairline under it | same |
| Timeline | 30px rows, 42% name column (compact 30%/48px), 56px time column | same proportions |
| Kind colours | trigger orange, AI/model violet, tools teal, app/output blue, branch yellow, wait pink, approval green, retry amber hatch | same measured hex pairs; Studio grey tiles with hairline, grey bars, running bar accent |
| Failed / stopped | red bar, faint bar, "Failed"/"Stopped" right | same |
| Waiting notice | amber tint, warning sign, Reject white, Approve in warning tint | same |
| Log | 62px time, 56px level tag, bold title then message, error tint | same |
| Level menu | menu button "All levels", items with counts | popover menu with `Radio` and `Trailing` counts |
| Data | 176px step list, 2fr/3fr Field/Value rows | same |
| Strip | 34px tiles, 14px wires, status rings, tick, name while active | same |
| Follow | toggle, filled a step stronger than hover; Studio selected fill | same |
| Resize | separator with range, arrows ±24, Home/End | same, plus pointer drag |
| Radii | Blueprint square, Soft rk-m, Studio rows 14px/tiles 10px/nodes 10px | local radius helpers match; pills square in Blueprint |
| Settled demo | Solid 2 `Demo.tsx`: 440px compact, running at 1.25s, four rows, Running chip | same `StageProps` at 440px, Compact |
| Compact layout | 620/440 container rules: single-row head, no label/meta/Follow, icon-only Stop | `Compact` prop does the same |
| Reduced motion | no entrances, static running bar | rows are static already; `FrozenSpinner` pins the spinner; MyGo transitions skip motion under ReduceMotion |

## Motion

- Drawer fold/resize animates height with `Transition{Height}` on `--dm-t`; the chevron rotates 180° with a Pose transition; tab text colors transition on `--dm-t-fast`.
- Colors on rows, nodes, pick fills and the follow button transition on the theme durations.

## Honest gaps

- Row entrance (6px rise + blur), the notice's entrance, and the running bar's 1.2s opacity pulse (or Blueprint stepped pattern) are not animated; rows and bars are static (static captures stay settled).
- Follow keeps no scroll position: the body scrolls, but it does not jump to the newest row or centre the running tile as the run advances.
- The timeline's axis uses evenly spaced tick labels instead of absolute positions measured from the track's width.
- A step's data is ordered `[]Field` rather than upstream's `unknown`; nested objects are rendered from the caller's string.
- No `canvas` override: the strip of the workflow's steps is always drawn.
- Upstream's container queries are static in the port: `Compact` trims the head and timeline columns, but a narrow window does not flip it on by itself. The settled card shows no run title in its head, as the six reference frames do; a wide, non-compact card shows "Test run #2088".
- The drag grip's handle is invisible at rest (upstream shows it on hover); the 12px strip still drags and takes the arrow keys.
- The level filter's menu items are menu items with radio marks, not `menuitemradio` (no such role in MyGo).
- `/tmp/ref-all/run-drawer` captures the run earlier than the Solid 2 settled state (about 0.85s with three timeline rows); the settled Solid 2 `Demo.tsx` is 1.25s with four rows, which the native shots follow.
- Soft radii use circular `tokens.Theme` values; the upstream reference browser draws squircles.
