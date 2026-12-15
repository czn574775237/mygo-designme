# banner

Native port of upstream `Banner.tsx` + `banner.css`. An announcement on a
tint of its tone, with an eyebrow, a title, a line of text, a primary button,
a quieter link, an optional dismiss and one of four line drawings.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
banner.New(th, banner.Props{
    Tone:        banner.Accent,
    Art:         banner.Layers,
    Eyebrow:     "New",
    Title:       "Memory that carries across threads",
    Description: "Agents keep what they learn about your project, so you only explain things once.",
    Action:      &banner.Action{Label: "Turn on memory", OnClick: turnOn},
    Secondary:   &banner.Action{Label: "What it keeps", OnClick: explain},
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Tone` | `Accent`, `Neutral`, `Blue`, `Violet`, `Green`, `Amber`, `Warning` | Fills the card, colours the eyebrow and the drawing. Accent by default. |
| `Art` | `Layers`, `Steps`, `Tools`, `Path` | A local simplified isometric line drawing. Layers by default. |
| `Eyebrow`, `Title`, `Description` | `string` | Upstream demo copy. The warning tone adds a warning sign before the eyebrow. |
| `Action` | `*Action` | 28px primary button. On a coloured banner it is white in light mode and the accent in dark mode; neutral keeps the accent; warning uses the warning tint. |
| `Secondary` | `*Action` | A 28px underlined link. |
| `Dismissible` | `bool` | Shows the close button. Off by default (the settled upstream card shows none). |
| `Dismissed` | `bool` | Starts closed when no live signal is given. |
| `NoUndo` | `bool` | Hides the quiet "Banner dismissed" line with Undo. |
| `OnDismiss` | `func()` | Called before the banner closes. |
| `Label` | `string` | Region name. Announcement by default. |
| `Width` | `float32` | Fixes the card's width in DIPs; 0 fills the column. The demo uses 440. |
| `Stacked` | `bool` | Puts the drawing above the words, as upstream's narrow layout. Off keeps the wide layout with the drawing on the right. |
| `Live` | `*Live` | `Open *ui.Signal[bool]` drives the showing state. |

`New` runs once. Without a live signal the banner keeps its own open state.
The dismiss button is a real `ui.ButtonBase` labelled "Dismiss", and the undo
line is a real button labelled "Undo".

## States

All seven tones, four drawings, dismissible and closed (with Undo), in
Blueprint, Soft and Studio, light and dark. The banner is a `RoleRegion` named
by `Label`; the drawing is hidden from assistive technology by being an icon
only.

## Motion

Dismissing fades and lifts the card over 320ms before the Undo line enters;
the drawing eases a small scale/rise under the pointer; colours animate with
the theme's tokens. The drawing does not draw itself in line by line; see
[`parity.md`](parity.md).
