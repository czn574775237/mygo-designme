# meeting-card parity

Upstream/Solid 2 template:
`packages/react/src/components/meeting-card/{MeetingCard.tsx,meeting-card.css}`
and `web/src/components/meeting-card/{MeetingCard.tsx,meeting-card.css,Demo.tsx}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- Card: 400px max width centred, 16px padding, 16px gap, surface,
  `--dm-r-card`, pop shadow, inherited 14px/1.5 text.
- Header: 14px medium title on the first line with the 20px 11.5px/medium
  chip (Chip fill, OKBg/OK while live), 12.5px muted subtitle under both;
  Studio uses 16px padding on the top/right/left.
- Track: 40px, `row` fill (surface in Blueprint), 50% line inset shadow,
  radius `8 * --dm-rk`; Studio's 16px margins, surface fill, `RadiusIn` and
  line inset shadow.
- Meeting block: inset 5px, `accent-bg`, 35% `accent-mark` inset hairline,
  5px radius, 11.5px medium time chips with 18px line height on opaque
  surface tiles (pills with hairline ring in Studio).
- Elapsed hatch: 1px `accent-mark` at 60% opacity, 45°, 5px gap.
- Now line: 2px `accent-mark` with a 6px dot at the top; gone once ended.
- Footer: hairline 16px above, 26px avatars with 4px gaps and never
  overlapping, then a neutral `+N`; copy is a 32px icon button (28px in
  Studio), Join is a 32px primary split with a neutral video mark on a white
  26px tile, divider and 32px chevron button (28px halves, bare 14px mark and
  ink fill in Studio); Studio uses an off-white foot strip with 16px padding.
- Motion: hatch width and now position use size/position transitions; the
  status chip fades and rises when its text changes (phase or minute) unless
  `NoMotion` is set.
- Copy: `Pricing review`, `Today, 10:30 to 11:15`, `In 10 min`,
  `Starting now`, `Live, N min left`, `Ended`, `Join`, `Copy Google Meet link`,
  `More for this meeting`, `Send invite`, `Add to calendar`,
  `Copy invitation`.

## Honest gaps

- The Google Meet logo is deliberately not copied (the porting contract
  forbids upstream brand artwork). Join carries a neutral video mark on the
  same white tile / Studio bare mark.
- The status chip does not do the per-digit minute roll; text changes fade
  and rise. The Join `Opening Meet` label swap and its 1.6s reset are not
  implemented; the gallery's `NoMotion` demo keeps all motion settled.
- Actions complete silently: the chevron shows a check but there is no tooltip
  with the action's `Done` text and no timed reset.
- The narrow-card mode (first two avatars plus a count) is replaced by a
  single `Max` threshold; both are shown side by side and never stacked.
- The copy button's tooltip (`Copy …` / `Copied`) is not drawn; its accessible
  label stays `Copy Google Meet link`.
- There is no `mark` prop for a custom service logo.
