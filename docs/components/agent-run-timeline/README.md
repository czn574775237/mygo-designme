# agent-run-timeline

Native port of upstream `AgentRunTimeline.tsx` + `agent-run-timeline.css`.
Every model, tool and app step of an agent run as a bar on one time axis, with
durations, time by kind, failed/retried steps and the run's totals.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
time := ui.NewSignal(float32(0))
running := ui.NewSignal(true)
timeline := agentruntimeline.New(th, agentruntimeline.Props{
    Title:   "Run 4821, update the pricing page",
    Steps:   agentruntimeline.DemoSteps(),
    Span:    12,
    Status:  "Opened a PR and posted to Slack",
    Live:    &agentruntimeline.Live{Time: time, Running: running},
})
```

`Running: false` (or the live signal) means the run is over: the playhead stops
at the end and turns green, the tag reads Done, and the footer settles on the
run's totals. While running, bars grow up to `Time`, the playhead and its time
sweep the axis, and totals count up.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title` | `string` | The run's title. |
| `Steps` | `[]Step` | Bars with `Label`, `Icon` or `Brand`, `Kind`, `Start`, `Duration`, `Cost`, `Failed`, `Tag`, `Note`, `Retry`. |
| `Time` / `Running` | `float32` / `bool` | Seconds into the run; `Running:false` is upstream's absent `time`. |
| `Span` | `float32` | Axis seconds; 0 rounds the last step's end up to a multiple of 4. |
| `Ticks` | `[]float32` | Axis labels; defaults to quarters of the span. |
| `Status` | `string` | The line under the title. |
| `Icon` | `string` | Neutral mark in the head tile; `bolt` by default. |
| `Stats` | `[]Stat` | Footer figures once done; defaults to total, cost, steps and retries. |
| `KindLabels` | `map[Kind]string` | Names in the key; Model, Tools and Apps by default. |
| `Bare` | `bool` | Drops the panel surface. |
| `Live` | `*Live` | Signals for time, running and status. |

Kinds colour their bars, icon tiles and live times: model violet, tool teal,
app orange. `Failed` hatches the bar red and adds its tag ("2 failed"); a
following `Retry` step gets a dashed amber link once it starts. App marks are
drawn as a neutral app tile, never third-party brand artwork.

## Demo

`Demo` is the upstream reference frame, 1.2 seconds into the run: Plan the
change is at work, Model reads 1.2s while Tools and Apps are 0.0s, one step
has started, and the footer reads `1.2s total`, `$0.02 cost`, `1 step` and
`0 retries`.
