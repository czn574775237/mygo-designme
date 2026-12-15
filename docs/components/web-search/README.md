# web-search

Native port of upstream `WebSearch.tsx` + `web-search.css`. The agent's web
searches as a trail: each query, the pages it read, skimmed or skipped and
why, and the answer with numbered sources.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
websearch.New(th, websearch.Props{
    Done:   true,
    Open:   true,
    Expanded: []string{"b"},
    Queries: []websearch.WebQuery{{
        Key: "b", Query: "stripe usage-based billing limits",
        Status: websearch.QueryDone, Results: 5, Time: "0.9s", Rewritten: true,
        Pages: []websearch.WebPage{
            {Title: "Meters and billing thresholds", Domain: "stripe.com", Date: "Sep 2026",
                Status: websearch.Read, Cite: 1},
            {Title: "Why SaaS pricing is moving to usage", Domain: "ft.com", Date: "Aug 2026",
                Status: websearch.Paywall},
        },
    }},
    Answer: "Stripe caps metered usage at 100 million events a month for each meter [1].",
})
```

The header says `Searching the web`, `Reading the pages` or, once done,
`3 searches, 6 pages read`, and folds the trail. Query rows show the result
count (`No results` in the warning colour) and time; a query asked again is
marked `Asked again in other words`. Page tags are `Reading`, `Read`,
`Skimmed` and `Skipped: paywall | blocked | timeout`. Citation numbers in the
answer are buttons that light their page and site initial on hover.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Queries` | `[]WebQuery` | The trail, in order. |
| `Done` | `bool` | Folds to the summary and stops the search phase. |
| `Answer` | `string` | Cites sources as `[1]`, `[2]`, matched by `WebPage.Cite`. |
| `Open` | `bool` | Initial trail state; defaults open until `Done`. |
| `Expanded` | `[]string` | Query keys whose pages start open. |
| `OnOpenChange`, `OnExpandedChange` | callbacks | Plain values. |
| `Bare` | `bool` | Leaves off the panel; Studio keeps its card. |
| `Settled` | `bool` | Draws a still ring in place of the searching spinner. |
| `NoShimmer` | `bool` | Keeps static captures free of the live highlight sweep. |
| `Live` | `*Live` | `Queries`, `Done`, `Answer`, `Open`, `Expanded` signals. |

`WebPage.Status` is `reading`, `read`, `skimmed`, `paywall`, `blocked` or
`timeout`. A query with pages starts open when one of them is reading at creation.
Build `Live.Queries` with `ui.NewSignalFunc[[]WebQuery](v, nil)`.

## States

The gallery `Demo` is the first searching second: a bare `Searching the web`
header and one open `stripe usage based billing limits 2026 enterprise tier`
query with `Searching` at its right. The finished three-search trail and answer
live in the package tests; pass them through `Props.Queries` and `Props.Answer`.

Searching shows a spinner and the shim-style labels in upstream; the port
keeps the spinner and the same words. Done shows the globe mark and the
folded summary. Skipped pages use `WarnBg` / `Warn`, read pages use a plain
chip, and `No results` is the only warning in a query row. Site initials
show four domains and count the rest (`+3`). Studio gets its own card even
when `Bare`.
