# action-cards

Native port of upstream `ActionCards.tsx` + `action-cards.css`. What is
waiting on a person, each card with its button and a small picture of what
that button opens, from the Sales CRM forecast demo.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
actioncards.New(th, actioncards.Props{
    Cards:    actioncards.Cards,
    OnAction: func(id string) { /* open the review */ },
    OnUndo:   func(id string) { /* back to waiting */ },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Cards` | `[]Card` | `ID`, `Title`, `Detail`, `Action`, `Picture`, `Handled`. |
| `Picture` | `Picture` | `Kind` is `Commit` (`Teams`), `Dates` (`Moves`), or `Follow` (`Accounts`). |
| `OnAction` | `func(string)` | Called with the card ID when its button handles the card. |
| `OnUndo` | `func(string)` | Called when a handled card is reopened. |
| `Live` | `*Live` | `Cards` (`SameCards`); clicks write the handled flag back. |

## States / interactions

- **Waiting** — title, muted line, outlined button, and a small looping preview:
  the focused item is a window with grey slips above and below. Each card runs
  at its own pace; rest the pointer on the cards to hold the pictures, and reduced
  motion leaves them still.
- **Handled** — the port's addition: the card shows `Handled` with a green
  tick and the button becomes `Undo`. The preview settles its first item
  (commit ticks, date turns green, draft reads `Sent`).
- Clicking writes `Handled` and calls `OnAction`; Undo writes it back and
  calls `OnUndo`. A caller can also drive `Live.Cards` directly.
- The gallery stage is 440px wide, so the cards stack one under another with
  the picture beside the words, as upstream's under-900px container query.
