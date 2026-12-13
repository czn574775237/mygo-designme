# segmented-control

Native port of upstream `SegmentedControl.tsx` + `segmented-control.css`. Two
to five choices with a raised knob that slides to the pick, plus the upstream
pricing-launch month card for its demo.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
view := ui.NewSignal("cal")
segmentedcontrol.New(th, segmentedcontrol.Props{
    Label: "View", As: segmentedcontrol.Tabs,
    Options: []segmentedcontrol.Option{
        {Value: "list", Title: "List", Icon: "list"},
        {Value: "cal", Title: "Calendar", Icon: "cal"},
    },
    Live: &segmentedcontrol.Live{Value: view},
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Options` | `[]Option` | `Value`, plus `Label` text or `Title` + `Icon` for an icon-only choice. |
| `Value`, `DefaultValue` | `string` | The pick; defaults to the first option. |
| `OnValueChange` | `func(string)` | Called on click and on arrow keys. |
| `Label` | `string` | Names the tab list or radio group. |
| `As` | `Tabs` / `Radio` | Tabs expose `aria-selected`; radio exposes `aria-checked`. |
| `ID` | `string` | Kept for API parity; no panel is tied to it natively. |
| `Live` | `*Live` | Signals for `Value`, `Day`, `Month` (the demo month). |
| `Demo` | `*MonthDemo` | When set, renders the upstream month card around the control. |

## Demo card

October 2026, with the launch on the 28th. The calendar shows a neutral dot
per event, the launch dot in the accent, today (the 23rd) a grey ring and the
picked day an accent circle; a hairline line beneath names the picked day,
e.g. `Oct 28 · Pricing goes live · 10:00`. The list shows the month's events
as rows; a row opens its day in the calendar. Chevrons step the month.

## States

Tabs and radio groups; icon-only options named through `Title`; selected
text uses `FG`, others `FG2` and darken on hover. The knob is decoration and
is hidden from assistive technology; the option's own selected state is the
source of truth. Left/Right wrap, Home/End jump to the ends.
