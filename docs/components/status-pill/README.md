# status-pill

Native port of upstream `StatusPill.tsx` + `status-pill.css`. One live line for
what the agent is doing now, as a pill or a bar with a progress track.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
pill := statuspill.New(th, statuspill.Props{
    Variant: statuspill.Bar,
    State:   statuspill.Working,
    Label:   "Editing PricingCard.tsx",
    Meta:    "64%",
    Progress: 64,
    File:    &statuspill.File{Name: "PricingCard.tsx", Type: "tsx"},
    Action:  &statuspill.Action{Label: "Review", OnClick: approve},
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Variant` | `Pill` / `Bar` | Bar adds the 3px bottom track and 16px inset content. |
| `State` | `idle`…`done` | Picks glyph and label color. |
| `Label`, `Meta` | `string` | Meta is the quiet trailing detail. |
| `File` | `*File` | 24px file chip after the label. |
| `Action` | `*Action` | 28px button; Studio uses the ink style. |
| `Progress` | `float32` | 0–100, clamped. |
| `Disabled` | `bool` | Dims the line and its button. |
| `Live` | `*Live` | Signals for `Variant`, `State`, `Label`, `Meta`, `Progress`, `Disabled`. |

`Live` fields are optional; a nil signal falls back to the static field.
`New` runs once: it stores no element, and callbacks change signals only.

## States

`idle` (pale dot), `thinking` (four dots + shimmer), `reading` (radar +
shimmer), `working` (spinner + shimmer), `waiting` (amber dot), `done` (green
check). Pill and bar variants; file chip and action button; empty/dangling
meta; disabled. `RoleStatus` gives assistive technology the live status.

## Motion

Width/height/radius morph between variants, glyph enter/exit, morphing label,
shimmer, and animated progress width. See
[`../../motion-parity.md`](../../motion-parity.md#status-pill).
