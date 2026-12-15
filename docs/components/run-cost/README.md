# run-cost

Native port of upstream `RunCost.tsx` + `run-cost.css`. Credits a run has used
against its budget, a meter with the pause-cap marker, the token/tool rows, a
cap switch and a status-driven action button.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
status := ui.NewSignal(runcost.Running)
used := ui.NewSignal(1200.0)
card := runcost.New(th, runcost.Props{
    Budget: 2000,
    CapAt:  90,
    OnAction: act,
    Rows: []runcost.Row{
        {Label: "Input tokens", Value: 184000},
        {Label: "Output tokens", Value: 52000},
        {Label: "Tool calls", Value: 12},
    },
    Live: &runcost.Live{Used: used, Status: status},
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Used`, `Budget` | `float64` | Big number and meter fill, formatted with thousands separators. |
| `CapAt` | `float32` | Percent where the agent pauses; 0 means 90. |
| `CapOn`, `DefaultCapOn` | `*bool` | Cap switch; on by default, or through `Live.CapOn`. |
| `OnCapChange` | `func(bool)` | Called by the switch. |
| `Status` | `idle` / `running` / `stopped` / `paused` / `spent` | Tag colour and default words. |
| `StatusLabel`, `ActionLabel` | `string` | Override the tag and button words. |
| `Rows` | `[]Row` | Counts under the meter (not shares of the credits). |
| `OnAction` | `func()` | Start, stop, resume, raise cap or start over, by status. |
| `Title` | `string` | "Credits used" by default. |
| `Bare` | `bool` | Drops the panel surface. |
| `Live` | `*Live` | Signals for used, budget, cap, status, labels, title and rows. |

Statuses: idle (neutral chip, Start run), running (blue, Stop), stopped
(neutral, Resume), paused (amber and bar in warn orange, Raise cap) and spent
(red, Start over). The cap marker fades to 20% while the switch is off. The
track is a `role="meter"` over budget; the switch is `role="switch"` labelled
"Pause at 90 percent".

## Demo

`Demo` is the Solid 2 settled state: a run in progress at 107 of 2,000
credits, running, with the 90% cap on and 1,213 input tokens, 316 output
tokens and 0 tool calls.
