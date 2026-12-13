# inline-text-diff

Native port of upstream `InlineTextDiff.tsx` + `inline-text-diff.css`. The
agent's edits to a piece of copy, struck and added where they sit in the
sentence, accepted or rejected one at a time.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
inlinetextdiff.New(th, inlinetextdiff.Props{
    Title:     "Pricing intro",
    Parts:     inlinetextdiff.Parts,
    DoneLabel: "Saved to Pricing v4",
    OnDecisionsChange: func(d map[string]inlinetextdiff.Decision) {
        // "accepted" or "rejected" per edit key
    },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title` | `string` | What the copy is, like `Pricing intro`. |
| `Parts` | `[]Part` | Plain runs and edits; `Plain(text)`, `Change(Edit)`. |
| `Edit` | `Edit` | `Key`, `From`, `To`, optional `Note`. |
| `Decisions`, `DefaultDecisions` | `map[string]Decision` | `Accepted` / `Rejected` per key; absent while waiting. |
| `OnDecisionsChange` | `func(map[string]Decision)` | Reports accept, reject, all and undo-free decisions. |
| `DoneLabel` | `string` | Footer line once every edit is decided; default `Every edit reviewed`. |
| `Labels` | `Labels` | `Accept`, `Reject`, `AcceptAll`, `RejectAll`. |
| `Live` | `*Live` | `Decisions` (`SameDecisions`). |

## States / interactions

- **Waiting** — the header counts `N edits to review`, later `N of M left`.
  Each edit is a focusable button: old words struck on the red tint, new words
  on the green tint. Clicking or pressing Enter/Space opens its toolbar.
- **Toolbar** — `Accept` and `Reject`; an edit with a `Note` is marked in
  amber and its toolbar shows the filled warning sign and the note, with
  Reject in the warning's colours. Escape closes it.
- **Decided** — accepted edits keep only the new words, rejected edits only
  the old, both as plain text. The header counts `A accepted, R rejected`.
- **Accept all / Reject all** decide every edit still waiting; once none are,
  the buttons give way to a green tick and `DoneLabel`.
- Studio runs a hairline under the header and puts the end line in its
  off-white foot strip.
