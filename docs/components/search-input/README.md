# search-input

Native port of upstream `SearchInput.tsx` + `search-input.css`. A search field
that opens to recent searches, `@`-source filters, matching results and an
answer from the agent above them.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
searchinput.New(th, searchinput.Props{
    Items:  items,   // { Icon, Label, Source }
    Sources: sources, // { Key, Label, Icon }
    Recent: recent,
    Answer: answer,
    OnSelect: func(it searchinput.Item) {},
    OnSubmit: func(query, scope string) {},
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Items` | `[]Item` | Results; `Source` is the trailing label and the scope match. |
| `Sources` | `[]Source` | Typing `@` lists these by `Key`; picking one sets the scope chip. |
| `Recent` | `[]string` | Shown while the box is empty and unscoped. |
| `Value`, `DefaultValue` | `string` | Initial query. |
| `Scope` | `string` | Initial source filter (empty is none). |
| `Open`, `DefaultOpen` | `bool` | Whether the list shows. Focus opens it and blur closes it. |
| `Answer` | `string` | Agent answer above the results. |
| `Filter` | `func(Item, string) bool` | Replaces the default whole-search / long-word match. |
| `OnSelect`, `OnSubmit` | callbacks | Row picked, or Enter with no highlighted row. |
| `OnValueChange`, `OnScopeChange`, `OnOpenChange` | callbacks | Controlled changes. |
| `Placeholder`, `Shortcut`, `ResultsLabel`, `EmptyLabel` | `string` | Upstream copy defaults. |
| `Live` | `*Live` | `Value`, `Scope`, `Open`, `Answer`, `Highlight` signals. |

## States

- Empty and unscoped: `Recent`, picking one fills the box.
- `@` tail: "Filter by source" with the matching sources; picking one trims
  the query and shows a removable accent chip.
- Query: "Results" or the empty label, each row with its icon, marked match
  and source. The agent answer heads the list.
- Arrow Up/Down move the highlight, Enter picks it or submits, Escape closes
  then clears, Backspace removes the scope in an empty box.
- Studio draws the answer as the list's off-white head strip and mutes its
  spark.

## Accessibility

The input is a `RoleComboBox` with `Expanded`; the list is a `RoleListBox` of
`RoleOption` rows whose `Selected` follows the pointer-less highlight. Clear
and remove-filter are real buttons with labels.
