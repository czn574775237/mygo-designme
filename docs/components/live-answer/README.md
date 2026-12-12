# live-answer

Native port of upstream `LiveAnswer.tsx` + `live-answer.css`. A question bubble,
an answer that arrives word by word with numbered citations, a source list,
rating/copy/retry actions and follow-up turns.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
answer := liveanswer.New(th, liveanswer.Props{
    Turns: []liveanswer.AnswerTurn{{
        Question: "Where are people dropping off in onboarding?",
        State:    liveanswer.Done,
        Text:     "Most people leave at the workspace step [1].",
        Thoughts: []string{"Read the funnel for the last 30 days"},
        ThoughtFor: 2,
        Sources: []liveanswer.AnswerSource{{
            N: 1, Mark: "F", Color: "purple",
            Title: "Funnel data", Detail: "Amplitude, last 30 days",
        }},
    }},
    FollowUps:  []string{"Show the drop-off by device"},
    OnFollowUp: func(q string) { /* add a turn */ },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Turns` | `[]AnswerTurn` | Each turn has `Key`, `Question`, `State`, `Text`, `Thoughts`, `ThoughtFor`, `Sources`. |
| `FollowUps` | `[]string` | Suggested questions under a finished answer. |
| `OnFollowUp` | `func(string)` | Receives the chosen question. |
| `OnRetry` | `func(int)` | Try again on the turn at that index. |
| `OnRate` | `func(int, AnswerRating)` | `RatingGood`, `RatingBad` or `RatingNone`. |
| `OnCopy` | `func(int, string)` | Called with the text after `[n]` citations are stripped. |
| `OnSourceClick` | `func(AnswerSource)` | Clicking a source row, besides pinning it. |
| `Settled` | `bool` | Removes entrance animations for static baselines. |
| `Live` | `*Live` | Signals for `Turns` and `FollowUps`; a nil signal falls back to the static field. |

`New` runs once. It stores no elements; callbacks change signals only.

## States and interactions

`waiting` renders nothing, `thinking` shows the four-dot Thinking line,
`answering` streams paragraphs with citations, `done` adds the actions row,
source list and follow-ups. Hovering a citation or a source previews it
shared between both; clicking pins it and opens the list; clicking again
unpins. Copy swaps its icon to a check for 1600ms and strips citations.
Good/Bad toggle as a pair and report `RatingNone` when pressed again.
Buttons carry accessible names (`Copy`, `Good answer`, `Bad answer`,
`Try again`, `Sources`), and folded lists drop out of the accessibility
view like upstream's `inert` branches.

Studio changes only the word entrance (fade, no blur), neutral grey source
badges and the faster interaction transitions.

## Motion

Words fade in over 500ms with 3px blur (Studio: fade only), follow-ups enter
90ms apart, the shimmer band sweeps in 2200ms linear, and the icons/marks use
the style's `--dm-t-fast` transition. See
[`../../motion-parity.md`](../../motion-parity.md#live-answer) and
[`parity.md`](parity.md#motion-proof).
