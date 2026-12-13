# stat-cards

Native port of upstream `StatCards.tsx` + `stat-cards.css`. Four headline
numbers with sparklines and a period switch.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
cards := statcards.New(th, statcards.Props{
    Title: "Workspace",
    Stats: []statcards.Stat{{
        Icon: "spark", Label: "Agent runs", Suffix: "",
        Values: []statcards.Value{
            {Value: 412, Change: 12, Points: []float64{3, 4, 5, 6, 8}},
            {Value: 1730, Change: 18, Points: []float64{3, 4, 4, 5, 6, 8}},
        },
    }},
    Periods: []statcards.Period{
        {Label: "7 days", Compare: "vs previous 7 days"},
        {Label: "30 days", Compare: "vs previous 30 days"},
    },
    Period: 1,
})
```

`statcards.StageProps(t)` and `statcards.Demo(t)` hold the settled upstream
demo (`Workspace`, 30 days, a shared 0–8.75 sparkline range).

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title` | `string` | On the left of the head. |
| `Stats` | `[]Stat` | Icon, label, one value per period, prefix/suffix, `LowerIsBetter`. |
| `Periods` | `[]Period` | Switch labels and their comparison text. |
| `Period` | `int` | Initial period, by index. |
| `SparkRange` | `*[2]float64` | Shared sparkline scale; nil scales each card to its own points. |
| `Live` | `*Live` | Signal for `Period`. |

Each `Value` carries the number, its change in percent, and the sparkline's
points. The change chip is green when the change is good news and red when it
is not; `LowerIsBetter` flips that for numbers like spend. The chip's
accessible name includes the period's `Compare` text, so the comparison does
not depend on pointing.

## States

The demo holds four cards: `Agent runs`, `Active editors`, `Hours saved` and
`Agent spend`, with 7 days / 30 days / Quarter values. Switching the period
updates every number and sparkline together. Soft and Blueprint show four
separate cards; Studio draws one panel split by hairlines.
