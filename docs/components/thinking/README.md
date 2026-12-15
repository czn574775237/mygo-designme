# thinking

Native port of upstream `Thinking.tsx` + `thinking.css`. A header that says
what the work came to, over a list of steps that turn green as they finish.

```go
th := tokens.Resolve(tokens.Studio, tokens.Dark)
trace := thinking.New(th, thinking.Props{
    Steps: []thinking.Step{
        {Key: "1", Label: "Measure the plan cards", State: thinking.Running, Result: "Off the 8px grid"},
        {Key: "2", Label: "Check text contrast", State: thinking.Retry, Result: "Figma didn't answer. Trying again in 2s"},
        {Key: "3", Label: "Plan the fix", State: thinking.Done, Result: "About 3 minutes of work", Time: "1.2s"},
    },
    Running: true,
    Title:   "Checking the pricing page",
    Summary: "3 cards to fix, 2 changes planned",
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Steps` | `[]Step` | `Key`, `Label`, `State` (`running`/`retry`/`done`), `Result`, `ResultTip`, `Time`. |
| `Running` | `bool` | Spins the header, counts seconds and keeps the trace open. |
| `Seconds`, `Title`, `Summary` | `int`, `string` | Header copy; summary replaces the title when done. |
| `CollapseWhenDone` | `bool` | Folds 2500ms after the last step (upstream timing), via `ui.Current().After` + `ui.OnCleanup`. |
| `Open`, `DefaultOpen` | `bool`, `*bool` | `Open` forces the open state; `DefaultOpen` nil means upstream's true. |
| `OnOpenChange` | `func(bool)` | Called by the header click. |
| `Live` | `*Live` | Signals for `Running`, `Seconds`, `Open`, `Steps`. |

## States

Header running / finished (green "ok" circle-check mark, clock hidden).
Steps running (accent ring + spinner), retry (amber clock), done (green check
+ duration + result). Empty trace, folded trace, keyboard focus on the
header, disabled through a parent. The header is a `ButtonBase` with
`Expanded`, and the step list is `aria-live` in the upstream DOM; MyGo exposes
both through the accessibility tree. The header's hover/press halo sits round
the chevron, not the whole row; in Studio the card has a top hairline under
the header and the card's tight shadow.

## Motion

Fold/unfold with collapse, step enter, mark pop, running halo pulse, morphing
header title. See [`../../motion-parity.md`](../../motion-parity.md#thinking).
