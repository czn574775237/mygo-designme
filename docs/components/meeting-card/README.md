# meeting-card

Native port of upstream `MeetingCard.tsx` + `meeting-card.css`. One meeting
from countdown to wrap-up: a status chip, a track with the elapsed part
hatched, the people, copy and Join.

```go
th := tokens.Resolve(tokens.Studio, tokens.Dark)
meetingcard.New(th, meetingcard.Props{
    Title: "Pricing review", Start: "10:30", End: "11:15",
    Now: "10:20", From: "10:15", To: "11:30",
    People: people, Link: "meet.google.com/nax-wqkf-stu",
    OnJoin: join, OnCopy: copyLink, OnAction: send,
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title`, `Subtitle` | `string` | Subtitle defaults to `Today, 10:30 to 11:15`. |
| `Start`, `End`, `Now` | `string` | 24-hour `HH:MM`. |
| `From`, `To` | `string` | Track bounds; default 30 minutes either side. |
| `People` | `[]Person` | Monogram, avatar key and name; `Max` (4) then `+N`. |
| `Status` | `string` | Overrides the countdown text. |
| `Provider` | `string` | Defaults to `Google Meet`; used in labels. |
| `Link`, `Href` | `string` | Href defaults to the link over https. |
| `OnJoin`, `OnCopy` | callbacks | Join opens `Href` when no callback is set. |
| `Actions`, `OnAction` | `[]Action` | Chevron menu; defaults to Send invite, Add to calendar, Copy invitation. |
| `Live` | `*Live` | Signals for `Now` and `Status`. |
| `NoMotion` | `bool` | Keeps the hatch and now line still for static capture. |

## Phases

| Now | Chip |
| --- | --- |
| before `Start` | `In 10 min` with a clock |
| at `Start` | `Starting now` |
| between | `Live, 35 min left` in the OK tint |
| at/after `End` | `Ended` with a check; the whole block is hatched and Join is disabled |

The meeting block sits in `accent-bg` with an `accent-mark` hairline. The part
that has run is hatched with 45° `accent-mark` lines, and the now line (2px
plus a dot) moves through it. Join stays available while the meeting runs.
