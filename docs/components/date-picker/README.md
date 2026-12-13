# date-picker

Native port of upstream `DatePicker.tsx` + `date-picker.css`. A field that
opens a small calendar, with quick picks and a box that reads plain English.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
picker := datepicker.New(th, datepicker.Props{
    Placeholder: "Pick a launch date",
    Today:       &today,          // keeps the demo and tests repeatable
    DefaultOpen: true,
    OnValueChange: func(d *time.Time) { due.Set(d) },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Value`, `DefaultValue` | `*time.Time` | Picked day at local midnight. |
| `Month`, `DefaultMonth` | `*time.Time` | Month on show, as its first day. |
| `Open`, `DefaultOpen` | `bool` | The panel is open; the field toggles it. |
| `Query`, `DefaultQuery` | `string` | Text in the natural-language box. |
| `Parse` | `func(string, time.Time) *time.Time` | Defaults to `parseRelativeDay`. |
| `Today` | `*time.Time` | The day marked with a dot; defaults to the real today. |
| `Placeholder` | `string` | `"Pick a date"` by default. |
| `QueryPlaceholder` | `string` | `Try “next friday” or “in 2 weeks”`. |
| `Presets` | `[]Preset` | Today, Tomorrow and In a week by default. |
| `Format` | `func(time.Time) string` | `"Mon, Jan 2, 2006"` by default. |
| `WeekStartsOn` | `*int` | nil (Monday), 1 (Monday) or 0 (Sunday). |
| `Live` | `*Live` | Signals for `Value`, `Month`, `Open`, `Query`. |
| `NoMotion` | `bool` | Keeps the chevron still for static capture. |

`Live` fields are optional; a nil signal falls back to the static field. New
runs once; the field, quick picks, month chevrons and day buttons write the
signals and call the callbacks.

## Parser

`parseRelativeDay` understands `today`, `tomorrow`, weekday names, and
`in N days`, `in N weeks` or `in N months`. A weekday always means the
coming one: “friday” on a Friday is a week later, as upstream.

## States

Closed (chevron down), open (stronger field edge, chevron turned, calendar
under the field), picked (field shows the formatted day, the day is filled
with the accent), today (dot), outside month (muted). Typing a date picks it
at once and keeps the calendar open; Enter closes it; picking a day closes
it. Arrow keys move a day or a week, Home and End go to the ends of the week.
