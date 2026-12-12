# permission-gate

Native port of upstream `PermissionGate.tsx` + `permission-gate.css`. The card
an agent shows before touching something new: tick scopes, pick a duration,
then allow or decline, with revoke / undo afterwards.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
permissiongate.New(th, permissiongate.Props{
    Title:    "Allow the agent to edit Figma?",
    Subtitle: "It needs this to apply the pricing fixes",
    Scopes: []permissiongate.Scope{
        {Key: "read", Label: "Read frames", Detail: "Pricing, Checkout"},
        {Key: "edit", Label: "Edit frames", Detail: "Only on a new page"},
        {Key: "publish", Label: "Publish library", Risk: "Risky"},
    },
    Value: []string{"read", "edit"},
    OnAllow: func(keys []string, duration string) { /* grant */ },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title`, `Subtitle` | `string` | Question and why it asks. |
| `Scopes` | `[]Scope` | `Key`, `Label`, `Detail`, `Risk`, `RiskDetail`. |
| `Value`, `DefaultValue` | `[]string` | Ticked keys; `OnValueChange` reports toggles. |
| `Durations`, `DurationDetails`, `Duration` | `[]string`, `map[string]string`, `string` | Footer dropdown; defaults `This task`, `Today`, `Always`. |
| `Status`, `DefaultStatus` | `Asking`/`Allowed`/`Declined` | `OnStatusChange` reports transitions. |
| `OnAllow`, `OnDecline`, `OnRevoke`, `OnUndo` | callbacks | `OnAllow(keys, duration)`; use `Live.Waiting` for an async spinner. |
| `AllowedTitle`, `AllowedDetail`, `Working` | `string`, `string`, `bool` | Answered row; `Working` swaps the green tick for a spinner. |
| `FollowUp`, `DeclineLabel` | `bool`, `string` | Single-scope mid-run ask with no checkbox. |
| `DeclinedTitle`, `DeclinedDetail`, `DeclinedSummary` | `string` | Declined row and Studio foot strip. |
| `Bare` | `bool` | Draw flat in a chat thread instead of a panel. |
| `Live` | `*Live` | `Value` (`SameKeys`), `Duration`, `Status`, `Waiting`, `Working`. |

## States / interactions

- **Asking** — native checkboxes in a 32px column; the Risky tag shows its
  `riskDetail` tooltip. `Allow N scopes` stays disabled until at least one
  scope is ticked. `How long` opens a three-row menu.
- **Allowed** — neutral green-marked row with the granted summary and
  `Revoke`; `Working` shows a spinner instead of the tick.
- **Declined** — info row with `Undo` and the declined summary.
- Studio puts the answer into an off-white foot strip and uses ink ticks and
  an ink Allow button; Soft/Blueprint use the accent.

## Motion

Checkbox fill/tick, count morph, menu open/close, answer crossfade, card grow,
press, focus and reduced motion are recorded in `parity.md` and
[`../../motion-parity.md`](../../motion-parity.md#permission-gate).
