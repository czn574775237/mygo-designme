# command-palette

Native port of upstream `CommandPalette.tsx` + `command-palette.css`. One box
that filters grouped commands as you type, moves the highlight with the arrows,
runs a command with Enter, and hands unmatched text to the agent.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
palette := commandpalette.New(th, commandpalette.Props{
    Items: commandpalette.Commands,
    OnRun: func(it commandpalette.Item) { open(it) },
    OnAsk: func(q string) { askAgent(q) },
    OnClose: func() { hidePalette() },
    AutoFocus: true,
})
```

`Live.Query` makes the box controlled; `Live.Status` overrides the footer's
last result.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Items` | `[]Item` | Grouped commands. Each has `Group`, `Icon`, `Label`, optional `Keys`, `Hint` and `Tone`. |
| `Query` | `string` | The text the box starts with. |
| `Placeholder` | `string` | Defaults to "Search or ask the agent". |
| `Status` | `string` | Quiet footer text over what ran last. |
| `AutoFocus` | `bool` | Puts the cursor in the box as it appears. |
| `NoMotion` | `bool` | Keeps the tile spin and key dips still for static captures. |
| `OnQueryChange` | `func(string)` | Runs as the person types or clears the box. |
| `OnRun` | `func(Item)` | A command ran, by click or Enter. |
| `OnAsk` | `func(string)` | The "Ask the agent" row ran, with the trimmed text. |
| `OnClose` | `func()` | Escape on an empty box. |
| `Live` | `*Live` | Signals for `Query` and `Status`. |

`Live` fields are optional; a nil signal falls back to the static field. `New`
runs once and keeps only signals: the highlight, what ran and what spins.

## Behaviour

- Typing filters by subsequence: each letter of the query must appear in the
  label in order, anywhere. The matched run is drawn in the accent (Studio: the
  text colour, one weight heavier).
- Rows are listed under their `group` heading, with a 24px icon tile in the
  item's `tone`, a quiet `hint`, and keyboard chips. Studio draws every tile
  grey.
- ↑ and ↓ move the highlight and wrap; hovering a row moves it too; Enter runs
  the highlighted row; Escape clears the box first, then calls `OnClose`.
- With text in the box, the last row is "Ask the agent" with the text in curly
  quotes; Enter calls `OnAsk`.
- Running a command spins its tile for 650ms, then the footer says
  `Ran: <label>`; the ask row says `Sent to the agent`.
- The list is as tall as its rows, up to 236px (226px in Studio), and scrolls
  beyond that; its last row fades at the edge while more rows wait below.
- The highlight glides between rows, the box eases its height when the list
  changes, Soft's selected tile scales, key caps dip for 140ms and the Ask
  row's Enter chip fades in.

## Accessibility

The input has `Label("Command")`; rows are real buttons labelled with their
label (or "Ask the agent") and the group heading is plain text. mygo beta.12
has no listbox/option roles, so the combobox-to-row relationship is carried by
the labels alone.

The settled card matches Solid 2's Demo (`defaultQuery="tok"`): 440px wide,
auto-height (about 245px with the filtered command and Ask row), so a stage
centres it; it sets no Fill, Grow or MinHeight of its own.
