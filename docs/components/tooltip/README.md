# tooltip

Native port of upstream `Tooltip.tsx` + `tooltip.css`. A toolbar of icon
buttons whose names and shortcuts appear on hover or keyboard focus, with
avatars at its end that open a richer card about a person or the agent.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
tooltip.New(th, tooltip.Props{
    Groups: tooltip.DefaultGroups(),
    People: tooltip.DefaultPeople(),
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Groups` | `[][]Tool` | Buttons in groups with a 1px divider between them. Defaults to upstream's `DEFAULT_GROUPS`. |
| `Tools` fields | `Tool` | `Key`, `Icon`, `Label` (accessible name), `Tip` (visible text, defaults to `Label`), `Kbd`, `OnClick`. |
| `People` | `[]Person` | Avatars after a divider. `Color` accepts `"l"`/`"b"`/… or `"var(--dm-av-l)"`. |
| `CardDelay` | `int` | Kept for API parity; the native card opens at once. |
| `OpenTip`, `OpenCard` | `string` | Show a tool's tip or a person's card by key, as a guided tour would. |
| `Live` | `*Live` | `OpenTip`, `OpenCard` signals that override pointer state. |

`New` runs once; changes arrive through `Props.Live`. Hover and focus are
internal signals and need no wiring.

## States

- Hover or focus a tool: its tip, plus the `Kbd` chip when it has one.
- Hover or focus an avatar: the person card with initials, name, role and
  status. `Working` draws the agent's four-dot mark in `AccentMark`; others
  get the green dot.
- Studio draws the card's status as an edge-to-edge off-white foot strip.
- Blueprint uses square corners; Soft and Studio use the pill bar.

## Accessibility

Icon buttons carry `Label` as their accessible name; avatar buttons carry the
person's name. Tips have `RoleTooltip`. Tips and cards also open on keyboard
focus and close on blur, not only on hover.
