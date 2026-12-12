# reasoning-trail

Native port of upstream `ReasoningTrail.tsx` + `reasoning-trail.css`. The
agent's plan, notes, sources or edits under a header that folds away; Studio
adds the mark rail and a closing foot strip.

```go
th := tokens.Resolve(tokens.Studio, tokens.Light)
reasoningtrail.New(th, reasoningtrail.Props{
    Plan: []reasoningtrail.PlanStep{
        {Label: "Open the onboarding file", Detail: "4 frames", State: reasoningtrail.StepDone},
        {Label: "Draft fixes for review", Detail: "Ready", State: reasoningtrail.StepNext},
    },
    Notes:   []string{"Mobile frames already follow the grid, desktop drifted."},
    Sources: []reasoningtrail.TrailSource{{Label: "Card.tsx", Kind: "tsx", Tip: "src/components/Card.tsx, 2 edits"}},
    Edits:   []reasoningtrail.Edit{{File: "Card.tsx", Detail: "2 lines", Removed: []string{"padding: 20px;"}, Added: []string{"padding: var(--space-6);"}}},
    DefaultView: reasoningtrail.ViewPlan,
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Running`, `Seconds`, `Title` | `bool`, `int`, `string` | While running the header says "Reasoning" and counts seconds; after it says "Reasoned for Ns". |
| `Plan`, `Notes`, `Sources`, `Edits` | slices | The four views. A view with nothing yet says "No notes yet" etc. |
| `View`, `DefaultView`, `OnViewChange` | `View` / `func(View)` | Selects `ViewPlan`, `ViewNotes`, `ViewSources` or `ViewEdits`. |
| `Open`, `DefaultOpen`, `OnOpenChange` | `bool` / `func(bool)` | Header fold. Upstream's default is open. |
| `Bare` | `bool` | Flat in a thread; Studio always draws a card. |
| `Settled` | `bool` | Removes entrance animations for static baselines. |
| `Live` | `*Live` | Signals for running, seconds, plan, notes, sources, edits, view and open. |

`New` runs once; signals drive later changes. Enter/Space toggle the header,
and `aria-expanded` follows the open signal.

## Motion

The header chevron turns 90° over 400ms. Rows enter 50ms apart; in Studio a
step that just finished draws its tick (300ms, 140ms delay), fills the rail
into the next step (440ms, 200ms delay) and turns that step's ring (300ms,
500ms delay). Switching views rebuilds the body with the same entrance.
See [`../../motion-parity.md`](../../motion-parity.md#reasoning-trail) and
[`parity.md`](parity.md#motion-proof).
