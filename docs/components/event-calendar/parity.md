# event-calendar parity

Upstream/Solid 2 template:
`packages/react/src/components/event-calendar/{EventCalendar.tsx,event-calendar.css}`
and `web/src/components/event-calendar/{EventCalendar.tsx,event-calendar.css,Demo.tsx}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- Card: surface, `--dm-r-card`, pop shadow, root padding 0/16.
- Header: full-bleed with 16px padding, 13.5px medium title, muted status,
  accent-tinted 28px Ask pill (`--dm-sel` 6/9% by mode; 7/10% Studio) with
  four-dot thinking mark or spark, 16px gaps, hairline at 50% line. Studio
  uses an off-white 61px strip with full-bleed margins and top card radius.
- Compact day row: 8px vertical padding, 4px gaps, 4px top/bottom button
  padding, 11.5px weekday, 24px day circle, 13px medium numeral; selected
  pill uses surface fill and inset 50% pick-on hairline; today fills accent.
- Grid: 44px time column, compact half-hour rows at 28px (56px per hour) and
  wide week at 44px per hour, 10.5px muted time labels translated 6px up,
  `9:00/9:30` in compact and `9am` in the wide week, 44px/50% day border.
- Event blocks: inset 3px, 4/7 padding (4/8 Studio), tone tint and text at
  full strength, 2px colour line on the left in Blueprint/Soft, 10px tint-only
  block in Studio, 11.5px medium title, 10.5px time, height `56*len-3`
  (compact) or `44*len-3` (wide), hover deepens in its own colour, selected
  uses the inset tint/ring treatment (Studio neutral ring).
- Suggestions: surface block, 1.5px `accent-mark` outline, tint text, Book
  filled with the accent and Other transparent; later slots at 40% outline
  and 72% opacity.
- Details card: 248px, raised surface, large radius, pop shadow, title with a
  tone dot, full date and time, people, optional Prep notes and Join.
- Now line: 2px `accent-mark` with an 8px dot at the left (1px line and 7px
  dot in Studio), only in today's column.
- Studio: 16px side padding, off-white header strip, tint-only rounded
  events, 28px day headings hidden in compact as upstream.
- Tones and avatar colours are transcribed from `designme.css` lines 38-39,
  43-44 and 83-84 because `tokens.Theme` does not expose the `--dm-pb`
  family.
- Copy: the six demo event names, `Oct 19 – 23, 2026`, `Design review`,
  `Book`, `Other`, `Find 45 min for a design review`,
  `Everyone is free Wed 1:30`, `Prep notes`, `Join`, `Close`, `New event`.

## Honest gaps

- The settled demo pins `Width: 440` and `Compact: true` to match the
  single-day template state; upstream derives this from the container width.
- Dragging an event is not implemented; the 15-minute move grid and its
  ghost are absent.
- Clicking free time adds a titled `New event` and opens its card; upstream
  first shows an empty title box with Save and Discard. Rename and remove are
  not implemented.
- The narrow view is opt-in through `Compact`; there is no container-width
  measurement. `day`/`onDayChange` and `Live.Day` drive the selected day.
- The details card is positioned at the top right of the calendar rather than
  growing out of the event's side.
- Prep notes are synchronous (`func(Event) string`), so there is no Writing
  shimmer or promise.
- Motion: the compact day switch plays the upstream enter (fade and 6px rise,
  disabled by `NoMotion`), the details card scales/fades with the out
  transition, and controls transition colours. The finding scan line, the
  initial staggered event entrance, the per-word Ask swap, the breathing
  agent mark and the shimmering Ask text are not animated.
- `aria-controls` / focus return around the card, Escape to close, and the
  Enter/Space opener are absent; Close is a real button.
