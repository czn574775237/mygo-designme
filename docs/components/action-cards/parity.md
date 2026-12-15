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

- The looping pointer cursor is not drawn; the picture states, marks, pace and wrap are animated.
- Every card is stacked at 440px, matching the under-480px container query; `Handled` / `Undo` remains the gallery's port addition.
- The calendar and mail tiles use the measured `--dm-av-r`/`--dm-av-b` values; the other tile colours are theme tokens.

## Solid 2 calibration

Calibrated against `web/src/components/action-cards/{ActionCards.tsx,action-cards.css,Demo.tsx}`.
The stage is 440px wide, so the Solid container query below 480px applies: the
cards stack in one column, each 168px tall with a 46% picture column and the
track inset 8px from the picture's left. The card edge is the single inset
hairline (no outer panel shadow). Items are full-height windows/slips, with the
slip above and below centred around the focused window.

Blueprint now squares every corner (card, picture window, slips, tiles, marks,
buttons, tags), uses the uppercase 10.5px/19px tag (padding 0 6, letter-spacing
.03em) and the 40% lime draft tint (14% in dark); Soft/Studio use the 11px tag
and 10% accent tint. The button is 28px with 11px side padding; the picture
markers, calendar/mail tiles, long right arrow and sparkle are local glyphs
sized to the upstream 24px icon set.

Motion: each picture runs upstream's pace table (dwell, glide, start offset),
marks its control (commit tick, date tag, Drafted→Sent crossfade), scrolls to
the next item with the Soft base transition, wraps unseen to the duplicate first
item, holds while the pointer rests on the cards, and stays still under
`Preferences().ReduceMotion`.

Remaining gap: the looping pointer cursor glyph (the blue arrow that glides to
the control and presses it) is not drawn. Snapshots from `/tmp/ref-all` capture
different loop moments (the reference has a pointer and both commit ticks
filled); the native demo starts at the resting first item, like Solid's settled
Demo.
