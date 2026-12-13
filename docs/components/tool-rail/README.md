# tool-rail

Native port of upstream `ToolRail.tsx` + `tool-rail.css`. A board's tools in
one vertical raised rail, one picked at a time, with its name and key on hover.

```go
th := tokens.Resolve(tokens.Studio, tokens.Dark)
rail := toolrail.New(th, toolrail.Props{
    Value: "select",
    OnChange: func(tool toolrail.Tool) { /* wire the board */ },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Value` | `Tool` | Picked tool, when you keep it. |
| `DefaultValue` | `Tool` | First pick; defaults to `select`. |
| `OnChange` | `func(Tool)` | Called by a click, an arrow or a tool's letter. |
| `Live` | `*Live` | Optional `Value *ui.Signal[Tool]`. |

Tools: `select` V, `hand` H, `sticky` S, `pen` P, `eraser` E, `shape` R,
`arrow` A, `text` T, `comment` C, in three groups split by hairlines.

## States

The picked tool sits on the accent's 12% tint (Studio: its neutral selected
fill); the others take the quiet row hover. While the focus is in the rail,
the arrows move the pick up and down and wrap, and a tool's letter picks it.
Each tool's tooltip shows its name and key.

## Motion

Colour eases over the theme's fast transition; the rail does not scale on a
press. Icons are drawn locally.
