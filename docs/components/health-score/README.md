# health-score

Native port of upstream `HealthScore.tsx` + `health-score.css`. An account's
health: a score ring, four factors that open, and the agent's next move.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
block := healthscore.New(th, healthscore.Props{
    Account: healthscore.Account{
        Name: "Fernway Travel", Segment: "Mid-market, Asia Pacific", Previous: 71,
        Factors: []healthscore.Factor{
            {Key: "contact", Label: "Contact", Status: healthscore.Warn,
                Value: "11d", Unit: "ago", Summary: "quiet for 11 days",
                Points: 18, Max: 30,
                Detail: []string{"Last touch Oct 29, an email to Sam Patel."}},
        },
        Suggestion: &healthscore.Suggestion{
            Text: "Book a check-in with Sam this week.",
            Action: "Book check-in", Icon: "cal", DoneLabel: "Booked",
        },
    },
    OnAction: func(a healthscore.Account) { /* pass the changed account back */ },
})
```

`healthscore.StageProps(t)` holds the settled watch account; `Demo(t)` is the
same settled card with the agent action wired up. Account switching is a
caller concern through `Live.Account`.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Account` | `Account` | Name, segment, factors, previous score, suggestion. |
| `Score` | `int` | 0 sums the factors' points. |
| `Previous` | `int` | 0 leaves out the change line. |
| `Label`, `Period` | `string` | `Account health`, `30 days` by default. |
| `Bands` | `[2]int` | Healthy and Watch lower bounds, default `{70, 50}`. |
| `Verdicts` | `map[Status]string` | Renames Healthy / Watch / At risk. |
| `Open` | `string` | Initially open factor key. |
| `OnOpen` | `func(key string)` | Called with the new key, or `""` when closed. |
| `OnAction` | `func(Account)` | Suggestion button; pass the updated account through `Live.Account`. |
| `Live` | `*Live` | Signals for `Account`, `Open`, `Busy`. |

The ring fills to the score and takes the verdict's colour (green from 70,
orange from 50, red below). The weakest off-track factor gets the grey
`Weakest` tag. Clicking a row opens its detail lines and its points out of its
maximum; one row is open at a time. The agent's button runs `OnAction`, then
the account passed back shows the done text, the done chip and the factor it
changed.

## States

Three settled accounts: Granite Peak Systems (healthy, 89), Fernway Travel
(watch, 58) and Tidewell Energy (at risk, 17). The demo starts on watch;
pressing `Book check-in` moves Next step to `Wed in 2 days` and the score to
78, and switching accounts keeps each account's own change.
