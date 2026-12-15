# context-menu

Native port of upstream `ContextMenu.tsx` + `context-menu.css`. A reply's
actions open where it is right-clicked (or from Shift+F10 / the Menu key),
with a submenu that asks the agent.

```go
th := tokens.Resolve(tokens.Soft, tokens.Dark)
contextmenu.New(th, contextmenu.Props{
    Agent: "Agent",
    Time:  "2:14 pm",
    Text:  reply,
    Items: []contextmenu.Item{
        {Key: "copy", Label: "Copy text", Icon: "copy", Shortcut: "⌘C"},
        {Key: "ask", Label: "Ask the agent", Icon: "spark", Items: []contextmenu.Item{
            {Key: "sum", Label: "Summarise", Icon: "list"},
        }},
        {Key: "del", Label: "Delete reply", Icon: "trash", Danger: true,
            ConfirmLabel: "Press again to delete", Separator: true},
    },
    OnSelect: func(key string, it contextmenu.Item) { run(key) },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Items` | `[]Item` | Key, label, icon, shortcut, optional checked state, danger, confirm label, submenu items and separator. |
| `OnSelect` | `func(key string, Item)` | Called for every chosen item, including submenu items. |
| `Label` | `string` | The menu's name. "Actions" by default. |
| `TargetLabel` | `string` | The reply's accessible name; "Press Shift+F10 for actions" by default (the demo adds "Agent reply. "). |
| `Agent`, `Time`, `Text` | `string` | The reply card. |
| `FrozenNote` | `bool` | Keeps an action note visible in static captures. |
| `Live` | `*Live` | `Open *ui.Signal[bool]` reports the menu. |

## States

Menu closed and open; submenu open; checked Follow replies; pinned chip;
Copied / Quoted action notes; delete confirmation; deleted with Undo; the
agent's Summary / Explanation / Shorter answers. Six themes render.

## Motion

Menus and the submenu fade and scale in; the delete confirmation row takes the
danger tint; Delete/Undo enter with a rise; the agent's answer shows a busy
line for 900ms and then streams word by word every 55ms. Pinning changes the
row label to "Unpin" and shows the Pinned label. See [`parity.md`](parity.md).
