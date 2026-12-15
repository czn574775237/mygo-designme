# Everything card

The gallery's single "everything at once" example: one 440px card that gathers
every kind of content the library renders. A reviewer sees a running run's
header, a short thread, progress, tool calls, a chart, its sources and its
actions in one frame.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
everythingcard.Demo(th)
```

`Demo` is the settled example: a design review of Pricing v4 in its Review
step.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title` | `string` | Defaults to "Design review · Pricing v4". |
| `Status` | `string` | Defaults to "Running". |
| `Step` | `int` | Zero-based active step before `Live.Step` moves it. |
| `Live` | `*Live` | `Step` (`*ui.Signal[int]`) and `Fill` (`*ui.Signal[float32]`, percent). |

`New` creates private signals when a live one is absent. The settled demo
passes step 2 and fill 0 (as Solid's Demo does); there is no unconditional
loop. A caller drives `Step` and `Fill` through `Live`, and the active bar
width eases over the theme's slow duration with a linear curve, matching the
template's width transition.

## Sections

1. **Header** — title, a green Running status pill and an overflow button.
2. **Thread** — one truncated user line and one truncated agent answer line.
3. **Progress** — a four-step timeline with a moving fill on the active step,
   then "$0.04 · 2,140 tokens · 6 steps".
4. **Tool calls** — two compact rows with green status ticks and durations.
5. **Chart** — a two-series sparkline drawn with `ui.Painter`, with a
   two-entry legend.
6. **Sources** — three numbered source chips.
7. **Actions** — Review diff and Accept, plus Copy, Regenerate and Preview
   icon buttons.

## Themes and motion

All surfaces, text, lines and chart colours come from `tokens.Theme`; nothing
is hardcoded. Hover and pressed states animate through `internal/motion`
(`fast` colour transitions, with opacity for the primary action). Blueprint
squares the radii, Soft and Studio use their pill and small radii.

## Tests

`everythingcard_test.go` renders all six style/mode combinations, checks that
the card lays out between 560 and 680 DIPs high, verifies the component
follows rather than overwrites `Live.Fill`, and hovers every action button.
Run `go test ./everythingcard/...`.
