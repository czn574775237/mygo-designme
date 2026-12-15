# date-picker parity

Upstream/Solid 2 template:
`packages/react/src/components/date-picker/{DatePicker.tsx,date-picker.css}`
and `web/src/components/date-picker/Demo.tsx` at
`bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- Field: 100% width of a 320px column, `--dm-field-h` (40), `--dm-r-field`,
  surface fill, inset 1px `field-line` at 50%; open uses `field-line-strong`
  and turns the chevron 180° through a pose transition. Text is 13.5px
  regular; placeholder is muted.
- Panel: 16px padding, surface, `--dm-r-lg` (card radius in Studio), the
  theme's pop shadow.
- Natural-language box: 32px, field radius, the same dimmed field edge.
- Quick picks: 24px chips (28px in Studio), 12px text, Today / Tomorrow /
  In a week exactly as upstream.
- Month header: 26px round chevrons, medium 13px month name, aria-live text.
- Weekday letters 11px/18 muted; day cells 32px, 12.5px numbers, accent fill
  on the pick, 4px dot on today, muted outside-month days.
- The settled demo matches the Solid template: an empty `Pick a launch date`
  field, the calendar open on today's month, no picked day, and `next fr`
  typed in the natural-language box.
- Copy: `Pick a date`, `Try “next friday” or “in 2 weeks”`, `Today`,
  `Tomorrow`, `In a week`, `Previous month`, `Next month`, `Choose a date`,
  `Type a date`, day labels formatted `Mon, Jan 2, 2006`.

## Honest gaps

- The calendar is an in-flow panel under the field, not a window-level
  popover: the gallery card clips overlays, so the panel stays inside it.
  `ui.Popover` is the upgrade path if the gallery stops clipping.
- Escape does not close the panel, and opening from the keyboard does not
  move focus to the picked day. The grid's arrow keys do move the pick.
- Only `en-US` formatting is implemented; `Locale` is accepted but ignored.
- Page Up / Page Down month movement and Shift-year movement are absent.
- Month changes slide the new grid 24px in from the direction of travel with
  an opacity transition when motion is on; the gallery's `NoMotion` demo keeps
  the chevron and calendar settled. The old month is not kept underneath
  during the slide.
- `format` defaults to a fixed English layout rather than
  `toLocaleDateString`.
