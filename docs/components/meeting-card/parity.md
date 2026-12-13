# meeting-card parity

Upstream: `components/meeting-card.md` and `components/meeting-card.html`, and
`packages/react/src/components/meeting-card/{MeetingCard.tsx,meeting-card.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- Card: 400px, 16px padding, 16px gap, surface, `--dm-r-card`, pop shadow.
- Header: 14px medium title, 12.5px muted subtitle, 20px tag at 11.5px/500;
  live uses `ok-bg` / `ok`; ended is neutral with a check.
- Track: 40px, `row` fill, hairline inset, radius `8 * --dm-rk`.
- Meeting block: inset 5px, `accent-bg`, 35% `accent-mark` hairline, 5px
  radius (`--dm-rk-s`), 11px monospace time chips on the surface.
- Elapsed hatch: 1px `accent-mark` at 34% opacity, 45°, 3px gap.
- Now line: 2px `accent-mark` with a 6px dot at the top; gone once ended.
- Footer: 26px avatars with 4px gaps and never overlapping, then a neutral
  `+N`; copy is a 32px icon button (28px in Studio), Join is a 32px primary
  split with a chevron; Studio uses the ink button and a foot strip.
- Copy: `Pricing review`, `Today, 10:30 to 11:15`, `In 10 min`,
  `Starting now`, `Live, N min left`, `Ended`, `Join`, `Copy Google Meet link`,
  `More for this meeting`, `Send invite`, `Add to calendar`,
  `Copy invitation`.

## Honest gaps

- The Google Meet logo is deliberately not copied (the porting contract
  forbids upstream brand artwork). Join carries a neutral video mark.
- The status chip does not roll its minutes; a new phase just fades in place.
- Join is one accent pill holding the camera tile, the label, a hairline
  divider and the chevron; only the two halves are separate buttons, as
  upstream's split button is.
- Actions complete silently: the chevron shows a check but there is no tooltip
  with the action's `Done` text, and there is no timed reset.
- The narrow-card mode (first two avatars plus a count) is replaced by a
  single `Max` threshold; both are shown side by side and never stacked.
- The copy button's tooltip (`Copy …` / `Copied`) is not drawn; its accessible
  label stays `Copy Google Meet link`.
- There is no `mark` prop for a custom service logo.
