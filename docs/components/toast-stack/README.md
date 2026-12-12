# toast-stack

Native port of upstream `ToastStack.tsx` + `toast-stack.css`. Toasts sit in a
deck and fan out under the pointer, keyboard focus or a tap; each card is the
full `toast.Toast` card with its steps, footer, countdown, Escape and focus.

```go
toaststack.New(th, toaststack.Props{
    Toasts: []*toast.Data{
        {ID: "a", Status: toast.Success, Title: "12 slides ready", Description: "Q3 planning deck"},
        {ID: "b", Status: toast.Success, Title: "Frames synced", Description: "6 frames from Pricing.fig"},
        {ID: "c", Status: toast.Success, Title: "42 tests passed", Description: "Fixed in cart.ts · 1 line"},
    },
    OnDismiss: func(id string, r toast.DismissReason) { /* drop it */ },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Toasts` | `[]*toast.Data` | oldest first; the last one sits in front. |
| `OnDismiss` | `func(string, DismissReason)` | forwards each card's dismissal. |
| `Expanded` | `*ui.Signal[bool]` | overrides hover/focus/tap fanning. |
| `StepsOpen` | `*ui.Signal[bool]` | shared chevron state for every card. |
| `Max` | `int` | mounted cards; default 6. |
| `ReturnFocus` | `func()` | focus to hand back after Escape. |
| `Disabled` / `Live` | `bool` / `*Live` | disabled fill; signals for `Toasts`, `Expanded`, `Disabled`. |

## States

Collapsed deck (two cards behind peek 8px, each 5% narrower) and fanned list
(four cards, 8px apart, each at its own height). Hover, focus and tap fan it;
a card's countdown holds while fanned. Close, timeout, swipe and Escape remove
a card and the stack closes the gap. `RoleRegion` labels it “Notifications”.

## Text

Each card sets its own title, description, steps and buttons with the exact
sizes and colors from `toast.css:30`, `toast.css:32`, `toast.css:61`,
`toast.css:66` and `designme.css:205` (see
[`../toast/parity.md`](../toast/parity.md#text-size--color-audit)). The stack
itself adds no text.

## Motion

See [`parity.md`](parity.md#motion-proof).
