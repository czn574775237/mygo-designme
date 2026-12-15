# citation-hover-card

Native port of upstream `CitationHoverCard.tsx` + `citation-hover-card.css`.
An answer with numbered citations; hovering, focusing or tapping one shows
the source's site, title, exact passage and foot.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
first := 0
card := citationhovercard.New(th, citationhovercard.Props{
    Text: "Teams that show the annual price first see higher paid conversion[1].",
    Open: &first,
    Sources: []citationhovercard.Source{{
        Mark: "B", Color: s.Hex("#126fe6"),
        Site: "baymard.com", Title: "Pricing page UX benchmark",
        Meta: "Read 4 days ago",
        Quote: "Of 64 SaaS sites tested, those leading with the annual plan saw a 12 to 20% higher trial to paid rate than monthly first layouts.",
        Highlight: "a 12 to 20% higher trial to paid rate",
    }},
    OnOpenSource: func(src citationhovercard.Source, i int) { /* open it */ },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Text` | `string` | `[n]` cites source n; a blank line starts a paragraph. |
| `Sources` | `[]Source` | Mark, colour, site, title, quote, highlight, meta, href. |
| `OpenLabel` | `string` | Card link text; defaults to “Open source”. |
| `OnOpenSource` | `func(Source, int)` | Called by the card's link. |
| `Open` | `*int` | External open index, or -1. Nil leaves it to hover/focus/tap. |
| `OnOpenChange` | `func(int)` | Called with the open index, or -1. |
| `Live` | `*Live` | Optional `Open *ui.Signal[int]`. |

`Highlight` is the part of `Quote` the answer relies on; it is drawn in the
accent's tint. A marker with no matching source stays plain text.

## States

Closed; open on hover, keyboard focus, a tap or externally. Leaving waits 140ms
so the pointer can reach the card; the card's hover cancels it, and Escape or an
outside press dismisses. The open citation takes the accent tint; Studio draws
source marks in its neutral chip grey and its foot as the off-white strip.
`StageProps` opens the first source for the settled gallery demo.

## Motion

Citation colour eases over the theme's fast transition. Upstream's pop,
glide between citations and card placement above/below are not reproduced.
