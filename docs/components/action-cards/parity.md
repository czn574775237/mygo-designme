# action-cards parity

Upstream: `packages/react/src/components/action-cards/{ActionCards.tsx,action-cards.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Demo copy: `components/action-cards.md` and `components/action-cards.html`.

## Matched anchors

| Element | Upstream | Native |
| --- | --- | --- |
| Card | `min-height: 156px`, 440px wide, words / picture split, panel radius, 1px inset hair | 440×165px row, 200px picture column, `t.RadiusCard`, inset `Mix(line, fg 9%) @ 50%` |
| Title | 14px / 500 / 1.35 | `tokens.Font(t, 500)`, 14px, 19px line |
| Detail | 13px / 1.45 muted | 13px, 19px line, `t.Muted` |
| Button | 28px `.dm-pill.dm-line.dm-sm`, capsule, 1px 50% line | same box; Blueprint square, Studio hairline ring |
| Picture window | surface, radius `card − 10`, hairline + Soft shadow | same radii/shadow (Blueprint: square + 18% fg ring) |
| Grey slip | `color-mix(fg 4%, surface)`, 70% opacity, cut by the card's top and bottom edges | `t.Row`, 70% opacity; a 22px-cropped slip above and the next below |
| Commit item | team, two 6px bars, 14px ring / grey disc with tick | same; check glyph at 9px |
| Dates item | calendar tile on `--dm-av-r` (#d73341), name, struck old date, right arrow, date tag, 72% bar | same; date tag turns green when handled |
| Follow item | mail tile on `--dm-av-b` (#126fe6), account, 88% bar, `Drafted` accent tag | same; reads `Sent` on the green tint when handled |

Copy is upstream's exactly: the three titles, details and button labels, the
team and account names, and the old/new close dates.

## Honest gaps

- The looping picture is not animated: the first item is the focused window
  and one grey slip follows it. There is no gliding pointer, no item change,
  no scrolling track, and no per-card pace; reduced motion is trivially met.
- Only the first item of each picture is drawn; the scroll wraps and the
  neighbouring slip above the window are omitted.
- Every card is stacked at 440px, matching upstream's under-900px container
  layout rather than its three-across desktop row. The 165px card height and
  12px gap centre the stack at the same place as the 1440×900 baseline.
- The calendar and mail tiles use the measured `--dm-av-r`/`--dm-av-b` values
  from `designme.css:43`; the other tile colours are theme tokens.
- `Handled` / `Undo` is a port addition requested for this gallery; upstream
  only exposes `onAction` and the pictures keep their own loop.
- Card shadows are token shadows with one inset hairline; the four-layer Soft
  window shadow is approximated by two token steps.
