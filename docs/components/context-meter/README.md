# context-meter

Native port of upstream `ContextMeter.tsx` + `context-meter.css`. A pill with a
ring and the share of the context used opens a panel with one bar split by
kind, a legend whose rows list what fills them, and Compact.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
meter := contextmeter.New(th, contextmeter.Props{
    Parts: contextmeter.DemoParts(),   // 88k of 200k tokens
    Limit: 200000,
    DefaultOpen: true,
    OnCompact: compact,
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Parts` | `[]Part` | `Key`, `Label`, `Tokens`, optional `Color`, `Items` for the hover tip. |
| `Limit` | `float64` | Size of the context window. |
| `WarnAt` | `float32` | Share (0–1) where the ring turns orange; 0 means 0.85. |
| `Message`, `MessageTone` | `string`, `ok`/`warn` | Result line with a green tick, or a warning notice. |
| `Busy`, `BusyHint` | `bool`, `string` | While compacting, the button gives way to a spinner and "Compacting…". |
| `Compacted` | `bool` | The button reads Undo. |
| `Hint` | `string` | Quiet line beside the button; "Summarises older turns" by default. |
| `Open`, `DefaultOpen`, `OnOpenChange` | | Controlled or self-managed panel, opened by the pill. |
| `OnCompact`, `OnUndo` | `func()` | Called by the foot button. |
| `Placement` | `"top"` / `"bottom"` | Panel side; top by default. |
| `Live` | `*Live` | Signals for parts, limit, message, tone, busy, compacted and open. |

The ring and percentage warn from `WarnAt`; the bar and legend break the used
tokens down by source, with each row's items on its tooltip. Compact calls
`OnCompact`; setting `Compacted` (or its signal) swaps the button to Undo and
calls `OnUndo`. The pill is a button with `aria-expanded`, the panel is a
region labelled "What fills the context", and the message is a status region.

## Demo

`Demo` is the settled upstream starting state: the panel is open at 44%
(88.0k of 200k tokens) with Files, Tool output, Chat and Instructions.
