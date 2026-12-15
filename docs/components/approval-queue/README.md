# approval-queue

Native port of upstream `ApprovalQueue.tsx` + `approval-queue.css`. Every run
that needs you, is running or is done, in one list with live clocks and
Approve / Retry buttons.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
approvalqueue.New(th, approvalqueue.Props{
    Runs: []approvalqueue.Run{
        {ID: "pub", Title: "Publish the pricing page", Agent: "Design agent", Color: "l",
         Group: approvalqueue.Needs, Detail: "Waiting for your approval"},
        {ID: "cards", Title: "Rework the plan cards", Agent: "Design agent", Group: approvalqueue.Running,
         Detail: "Editing frame 3 of 6", Seconds: 102},
    },
    OnApprove: func(id string) { /* move the run to running */ },
    OnRetry:   func(id string) { /* try the failed run again */ },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Runs` | `[]Run` | Rows; an empty group is hidden. |
| `Run.ID/Title/Agent` | `string` | Stable key, row title, agent name. |
| `Run.Color` | `string` | Avatar key `l`/`m`/`t`/`p`/`b` (Design/Build/Research/Copy/QA). |
| `Run.Group` | `Needs`/`Running`/`Done` | Section the row sits in. |
| `Run.Detail`, `Failed`, `Why` | `string`, `bool`, `string` | Detail line, red failure state, tooltip. |
| `Run.Seconds`, `Ended` | `int`, `string` | Clock base for running rows; end label for done rows. |
| `OnApprove`, `OnRetry` | `func(string)` | When absent upstream draws no button. |
| `Title` | `string` | Defaults to `Inbox`. |
| `Live` | `*Live` | `Runs *ui.Signal[[]Run]`; use `SameRuns` as equality. |

## States / interactions

- **Needs you** — filled Approve pill; a `failed` run turns its detail red and
  offers Retry instead. Buttons are named `Approve <title>` / `Retry <title>`.
- **Running** — 11px ring spinner (a 270° arc turning 0.8s linear) and a
  `m:ss` clock that counts on from `Seconds` every second; the timer is
  cancelled with the view.
- **Done** — green circle-check (Studio uses the vivid `--dm-ok-mark`) and `Ended`.
- A run that changes group moves to the top of its new group in `Runs`; the
  rows and group headers animate to the new heights.
- Soft and Blueprint rows are not buttons and have no hover fill; Studio
  shows its hover fill. Blueprint uses square corners and hairline shadows;
  Studio uses the gradient ink primary button, gradient white secondary Retry
  and the vivid done mark. The demo's running clocks start at Solid 2's
  `1:43` and `0:39`.

## Motion

Row/group height easing, hover fill, button press, row move, clock ticks and
reduced motion are recorded in
[`../../motion-parity.md`](../../motion-parity.md#approval-queue) and in
`parity.md` below.
