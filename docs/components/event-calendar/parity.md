# event-calendar parity

Upstream: `components/event-calendar.md` and
`components/event-calendar.html`, and
`packages/react/src/components/event-calendar/{EventCalendar.tsx,event-calendar.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- Card: surface, `--dm-r-card`, pop shadow.
- Header: 40px minimum, 10/12 padding, 13.5px medium title, muted status,
  soft 28px pill for the agent with a spark mark.
- Grid: 44px time column, five day columns 1px apart in `line` at 50%,
  28px hour rows in the native port (upstream 44px; see gaps), 11px muted
  time labels, `Mon 19` day headings with today in an accent circle.
- Event blocks: inset 3px, tone tint at full strength, 2px colour line on the
  left in Blueprint/Soft, 10px tint-only rounded block in Studio, 11.5px
  medium title, 10.5px time, hover deepens in its own colour.
- Suggestions: surface block, 1.5px `accent-mark` outline, tint text, Book
  filled with the accent and Other transparent; later slots at 40% outline
  and 72% opacity.
- Details card: 248px, raised surface, large radius, pop shadow, title with a
  tone dot, full date and time, people, optional Prep notes and Join.
- Now line: 2px `accent-mark` with a 6px dot, only in today's column.
- Tones and avatar colours are transcribed from `designme.css` lines 38-39,
  43-44 and 83-84 because `tokens.Theme` does not expose the `--dm-pb`
  family.
- Copy: the six demo event names, `Oct 19 – 23, 2026`, `Design review`,
  `Book`, `Other`, `Find 45 min for a design review`,
  `Everyone is free Wed 1:30`, `Prep notes`, `Join`, `Close`, `New event`.

## Honest gaps

- Hour rows are 28px, not 44px, so the demo fits a 400px gallery card. The
  compact view uses half-hour rows as upstream does; the wide week stays at
  one row per hour. A future `HourHeight` prop would restore the 44px rhythm.
- The settled demo pins `Width: 440` and `Compact: true` to match the
  single-day reference; upstream derives this from the container width.
- Dragging an event is not implemented; the 15-minute move grid and its ghost
  are absent.
- Clicking free time adds a titled `New event` and opens its card; upstream
  first shows an empty title box with Save and Discard. Rename and remove are
  not implemented.
- The narrow view is opt-in through `Compact`; there is no container-width
  measurement. `day`/`onDayChange` and `Live.Day` drive the selected day.
- The details card is positioned at the top right of the calendar rather than
  growing out of the event's side.
- Prep notes are synchronous (`func(Event) string`), so there is no Writing
  shimmer or promise.
- The finding scan line, the initial staggered event entrance and the
  breathing agent mark are not animated.
- `aria-controls` / focus return around the card, Escape to close, and the
  Enter/Space opener are absent; Close is a real button.
