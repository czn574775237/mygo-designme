# segmented-control parity

Upstream/Solid 2 template:
`packages/react/src/components/segmented-control/{SegmentedControl.tsx,segmented-control.css}`
and `web/src/components/segmented-control/Demo.tsx` at
`bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- Track: 36px high, 3px padding, `--dm-chip`, pill radius (square in
  Blueprint), no shrink, laid out inline.
- Knob: absolutely placed at the picked option, same 30px height, `--dm-raised`
  fill, pill radius, `--dm-seg-k-shadow` / theme shadow, sliding over the
  theme's base duration.
- Option: 30px high, 36px wide for an icon alone, `13px`; selected text `FG`,
  rest `FG2`; arrow keys wrap and Home/End jump.
- Demo card: 400px, 16px padding, 14px gap, `--dm-r-card`, pop shadow; Studio
  uses an off-white 61px head strip with 16px padding, full-bleed margins and
  a hairline; head is the month between two 28px chevrons and the switch on
  the right.
- Calendar: 7 columns, 19px weekday row, 34px row pitch holding a 32px cell
  with a 26px day circle, 12px numbers, a 4px event dot at the bottom, the
  launch dot in `accent-mark`, today a 1px `line-strong` ring, the pick filled
  with `accent`/`on-accent`; selection line 12px under a hairline with date,
  event and time separated as upstream (12px gap, 4px text gap, launch dot
  pulled 8px closer).
- List: 32px rows, muted short date, event, quiet time, no separators.
- Copy: `October 2026`, `Previous month`, `Next month`, `View`, `List`,
  `Calendar`, the six event names and times, `Nothing planned`,
  `Nothing planned this month`.

## Honest gaps

- The panel crossfade and per-day/row stagger are not reproduced; views swap
  in place. The card does not ease to the new view's height.
- `ID` does not tie a native tab to a panel (`aria-controls` is not emitted).
- Option widths are measured from text length, not the real laid-out glyphs,
  so a translated or unusually wide label can misplace the knob by a pixel
  or two.
- The demo month has no reduced-motion switch: motion is simply off in the
  gallery (`MonthDemo.NoMotion`), while the knob uses real position/size
  transitions outside the static demo.
- Day cells do not use the upstream hover-glide circle.
