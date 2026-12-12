# plan-review

Native port of upstream `PlanReview.tsx` + `plan-review.css`. A plan the agent
proposes before work starts, as a numbered list a person can edit, skip and
approve.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
planreview.New(th, planreview.Props{
    Title: "Plan: redesign the pricing page",
    Steps: []planreview.Step{
        {ID: "s0", Text: "Read the pricing frames and the brand tokens"},
        {ID: "s1", Text: "Compare against the three competitor pages"},
    },
    Phase:     planreview.Review,
    OnApprove: func() { /* start the run */ },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title` | `string` | Header like `Plan: redesign the pricing page`. |
| `Steps` | `[]Step` | `ID`, `Text`, `Skipped`, `Edited`, `State`, `Detail`. |
| `State` | `Run`/`Retry`/`Done` | Spinner, amber clock or green tick marker. |
| `Phase` | `Review`/`Running`/`DoneP` | Editable list, Stop footer, See changes footer. |
| `Status`, `Note`, `Meta` | `string` | Header status, footer hint, header clock. |
| `OnApprove`, `OnRequestChanges`, `OnStop`, `OnSeeChanges` | callbacks | Footer actions. |
| `OnStepsChange` | `func([]Step)` | Called after an edit, skip or add. |
| `Bare` | `bool` | Draw flat in a chat thread instead of a panel. |
| `Live` | `*Live` | `Steps` (`SameSteps`), `Phase`, `Status`. |

## States / interactions

- **Review** — each step is a one-line text field labelled `Step N`; Enter
  saves and marks it `edited` only when the words changed. `Skip step` /
  `Include step` strikes a row through and renumbers the rest. `Add a step`
  appends `New step`.
- **Running** — step markers crossfade between number, spinner, clock and
  tick; `Detail` lines open under the step; the footer shows only `Stop`.
- **Done** — footer shows `See changes`, header shows the elapsed summary.
- Studio uses a 32px neutral title tile, hairline step circles and an
  off-white foot strip; Soft/Blueprint use chip circles.

## Motion

Step entrance stagger, skip fade, detail open, marker crossfade, phase change,
press, focus and reduced motion are recorded in `parity.md` and
[`../../motion-parity.md`](../../motion-parity.md#plan-review).
