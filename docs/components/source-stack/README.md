# source-stack

Native port of upstream `SourceStack.tsx` + `source-stack.css`. An answer with
everything the agent read folded into one quiet pill; open it for filters and
each source's relevance.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
stack := sourcestack.New(th, sourcestack.Props{
    Answer: "Annual plans convert about 18% better when the monthly price is shown crossed out next to them.",
    Open:   true,
    Sources: []sourcestack.Source{
        {Kind: "web", Title: "Baymard: pricing page UX", Host: "baymard.com", Relevance: .92, Mark: "B", Color: s.Hex("#126fe6"), OnOpen: open},
        {Kind: "file", Title: "Q3 conversion export.csv", Host: "Drive", Relevance: .84, Mark: "CSV", Color: s.Hex("#27cf86")},
    },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Answer` | `string` | Shown above the pill. |
| `Sources` | `[]Source` | Kind, title, host, relevance 0–1, mark, colour, optional `OnOpen`. |
| `Filters` | `[]Filter` | Defaults to All, Web, Files, Figma. |
| `Filter`, `DefaultFilter` | `string` | Chosen chip; defaults to `all`. |
| `OnFilterChange` | `func(string)` | Called when a chip is picked. |
| `Open`, `DefaultOpen` | `bool` | Whether the list starts open. |
| `OnOpenChange` | `func(bool)` | Called when the pill folds or opens. |
| `Live` | `*Live` | Optional `Open`, `Filter` and `Sources` signals. |

## States

The pill shows the first four marks and the count (“1 source” / “8 sources”),
and the chevron turns while open. Open, the filter chips pick by `Kind`; each
row shows its mark, title · host, a 36×4 relevance meter with its percentage
in a tooltip, and an Open button when the source has `OnOpen`. Studio draws
every mark in its neutral chip grey.

## Motion

Colour and chevron transitions use the theme's fast curve. Upstream's list
reflow, stagger and hover glide are not reproduced.
