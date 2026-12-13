# line-chart

Native port of upstream `LineChart.tsx` + `line-chart.css`. One metric over a
period against the period before, with a projection to the period's end, a
range switch, an optional source picker, line toggles and a readout.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
chart := linechart.New(th, linechart.Props{
    Title:  "Active editors",
    Source: "web",
    Sources: []linechart.Option{
        {Key: "web", Label: "Website", Mark: "W"},
    },
    Range:  "day",
    Ranges: []linechart.Range{{Key: "day", Label: "Day"}},
    Data: func(source, rangeKey string) linechart.View {
        return linechart.View{
            Points: []string{"12am", "1am", "2am"},
            Now:    1,
            Main:   linechart.Series{Label: "Today", Values: []float32{120, 260}},
            Compare: &linechart.Series{Label: "Yesterday", Values: []float32{110, 240, 300}},
        }
    },
})
```

`linechart.StageProps(t)` and `linechart.Demo(t)` hold the settled upstream
demo (active editors on the website, today against yesterday).

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title` | `string` | Quiet title at the head's start. |
| `Sources`, `Source` | `[]Option`, `string` | Project picker; leave `Sources` empty for none. |
| `Ranges`, `Range` | `[]Range`, `string` | Range switch; leave `Ranges` empty for none. |
| `Data` | `func(source, range string) View` | The view for the current pick. `Static` is the fallback. |
| `NowLabel` | `string` | Under the latest point, default `Now`. |
| `ProjectedLabel` | `string` | Legend and readout name, default `Projected`. |
| `PointName` | `string` | Names a point for assistive technology. |
| `Visible` | `[]Line` | Initial lines (`Main`, `Projected`, `Compare`); defaults to all three. |
| `Format`, `FormatAxis` | `func(float32) string` | Readout and axis numbers. |
| `Live` | `*Live` | Signals for `Source`, `Range`, `Visible`, `Point`. |

`View.Now` defaults to the last point. `View.Projected` has one value per point
from `Now` to the end; left empty the value at `Now` follows the comparison's
shape, and `NoProjection` stops the line at `Now`.

## States

The range switch changes `Live.Range`, the picker changes `Live.Source`, and
the legend toggles each line, never turning the last one off. Pointing at the
plot, or focusing it and using the arrow keys, Home, End and Escape, moves the
readout: a guide, a ring on each line, and a card with the point's name
and values. The plot is a labelled focusable group; the drawing itself is
`aria-hidden` by nature.

The opener (`Demo`) plays the settled demo. Static renders show the chart
fully drawn; there is no entrance animation.
