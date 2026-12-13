# event-calendar

Native port of upstream `EventCalendar.tsx` + `event-calendar.css`. A work
week of events, a details card, and an agent button that finds a free slot
and draws it as an outlined block with Book and Other.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
week := time.Date(2026, 10, 19, 0, 0, 0, 0, time.Local)
events := ui.NewSignalFunc(initial, eventcalendar.SameEvents)
eventcalendar.New(th, eventcalendar.Props{
    Week: week, Now: &now,
    AskLabel: "Find 45 min for a design review",
    OnAsk: func() { findSlot() },
    OnBook: func(s eventcalendar.Suggestion) { book(s) },
    Suggestions: slots,
    Live: &eventcalendar.Live{Events: events},
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Events`, `DefaultEvents` | `[]Event` | `ID`, `Title`, `Start`, `End`, `Tone`, `People`. |
| `OnEventsChange` | `func([]Event)` | Called after a click adds an event. |
| `Week` | `time.Time` | First day shown; its time of day is ignored. |
| `Days` | `int` | 5 by default. |
| `StartHour`, `Hours` | `int` | 9 and 8 by default (9am to 5pm). |
| `Title` | `string` | Defaults to `Oct 19 – 23, 2026`. |
| `Now` | `*time.Time` | Marks today and draws the now line. |
| `Selected`, `DefaultSelected` | `string` | Event whose details card is open (`""` for none). |
| `NewEvent` | `*NewEvent` | Tone, people and hours for a block added on free time. |
| `OnPrepNotes` | `func(Event) string` | Adds Prep notes to the details card. |
| `OnJoin` | `func(Event)` | Adds Join to the details card. |
| `AskLabel`, `OnAsk`, `Finding` | | The agent's button and its thinking state. |
| `Suggestions`, `OnBook`, `OnSkip` | | Outlined free slots and the two actions under the first. |
| `Status` | `string` | Quiet header line, e.g. `Everyone is free Wed 1:30`. |
| `Live` | `*Live` | Signals for `Events`, `Selected`, `Suggestions`, `Finding`, `Status`. |
| `Width` | `float32` | Pins the card width; zero fills the parent. |
| `Compact` | `bool` | Draws the narrow single-day view, as upstream does under 520px. |
| `NoMotion` | `bool` | Static capture flag; motion is currently limited anyway. |

## States

A day header (or, in `Compact`, a row of day tabs) with today filled in the accent; event blocks tinted by tone with
a 2px colour line (Studio uses tint-only rounded blocks); the selected event's
card floating at the top right; outlined suggestions, the first with Book and
Other; the now line in the accent mark across today's column; the agent
button reading `Checking calendars` while `Finding`.

Tones: blue, purple, green, orange, red, yellow, pink, teal. People are
22px monogram circles.
