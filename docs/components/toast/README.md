# toast

Native port of upstream `Toast.tsx` + `toast.css`: one card holds a background
job from start to finish. A plain success/error card is the same shape with a
status mark instead of the hand-of-slides glyph.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
toast.New(th, toast.Props{
    Toast: &toast.Data{
        ID: "job", Status: toast.Error,
        Title: "Slide 7 doesn’t match",
        Description: "The sheet says 41k, not 14k",
        Steps: []toast.Step{{Label: "Check the numbers", Status: toast.Failed, Detail: "Slide 7"}},
        Actions: []toast.Action{{Label: "Fix slide 7", Variant: toast.Primary, OnClick: fix}},
    },
    OnDismiss: func(id string, r toast.DismissReason) { /* remove the card */ },
    ReturnFocus: func() { trigger.Focus() },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Toast` | `*Data` | `ID`, `Status`, `Title`, `Description`, `Steps`, `Actions`, `OnStop`, `Duration`, `Announce`, `Deck`. |
| `OnDismiss` | `func(string, DismissReason)` | close, timeout, swipe or Escape; the card leaves either way. |
| `StepsOpen` / `DefaultStepsOpen` | `*ui.Signal[bool]` / `bool` | chevron state; omit for internal state. |
| `ReturnFocus` | `func()` | focus the button that started the job after Escape. |
| `Disabled` | `bool` | dims the card and blocks its buttons and Escape. |
| `Countdown` | `float32` | static drained fraction 0..1 for a baseline; negative runs the timer. |
| `NoMotion` | `bool` | removes entrance/exit animation for a baseline. |
| `Live` | `*Live` | signals for `Data`, `Title`, `Description`, `Status`, `Steps`, `Actions`, `StepsOpen`, `Paused`, `Disabled`. |

## States

`working` (spinner, sweeping title, Stop), `success`, `error`, `warning`,
`stopped`, `info`. Head glyph or status mark; four step states; secondary /
primary / warn footer buttons; a visible countdown ring on Close, held by the
pointer, the focus or the host stack. `RoleStatus` announces new text; Escape
dismisses and returns focus. `RoleList` labels the steps.

## Text sizes and colors (upstream source)

| Text | Size / line | Color | Upstream source |
| --- | --- | --- | --- |
| Title | 13px / 18px, weight 500 | `--dm-fg` | `toast.css:30` |
| Description | 12px / 18px | `--dm-muted` | `toast.css:32` |
| Step label / detail | 12.5px / 18px | `--dm-fg2` / `--dm-muted` | `toast.css:61`, `toast.css:66` |
| Footer button | 12.5px, weight 500 | `--dm-fg` / `--dm-on-accent` / `--dm-warn` | `designme.css:205`, `designme.css:173`, `designme.css:175`, `designme.css:195` |

All use `tokens.Font(t, weight)` per text node; pixel audit compares ink and
mean stroke at these exact sizes and colors.

## Motion

Card height, step and footer fades, countdown, entrance and exit are tabulated
in [`parity.md`](parity.md#motion-proof).
