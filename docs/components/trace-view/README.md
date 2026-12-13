# trace-view

Native port of upstream `TraceView.tsx` + `trace-view.css`. One agent run as
an observability waterfall: every span on a shared time axis, nested under the
span that started it, with latency and tokens.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
traceview.New(th, traceview.Props{
    Title: "Pricing research",
    Axis:  5,
    Spans: []traceview.Span{
        {ID: "plan", Kind: traceview.LLM, Name: "Plan the steps", Start: .04, Duration: .62, Tokens: 1240},
        {ID: "fetch", Kind: traceview.Tool, Name: "fetch_page", Start: 1.12, Duration: 2.46,
            Tokens: 3120, Input: "GET northwind.app/pricing", Output: "200 OK, 48 KB, 3 plans"},
    },
    Selected:         "fetch",
    OnSelectedChange: func(id string) { /* "" closes the details */ },
})
```

Pressing a row opens its details under the waterfall: where it sat in the run,
kind, start, latency, tokens, input and output. A tool call longer than
`SlowAfter` (2s by default) turns amber and gets a `slow` tag. `Time` streams a
run in: spans that start later stay hidden and a running span grows to the
playhead.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title`, `Spans` | `string`, `[]Span` | The run and its top-level spans. |
| `Time` | `*float64` | Seconds into a live run; `nil` once it is over. |
| `Axis` | `float64` | Axis seconds; defaults to the run length rounded up. |
| `SlowAfter` | `float64` | Tool-call budget, default 2. |
| `Status` | `string` | Overrides `Running · N spans` / `Done · N spans, M slow`. |
| `Selected`, `DefaultSelected` | `string` | Open span id; `""` closes. |
| `OnSelectedChange` | `func(string)` | Receives the id or `""`. |
| `Live` | `*Live` | `Spans`, `Time`, `Selected` signals. |

`Span.Kind` is `agent`, `llm`, `tool` or `retrieval`. Leave `Span.Running`
true while a span has no duration. An agent span without `Tokens` sums every
span under it. Build `Live.Spans` with `ui.NewSignalFunc[[]Span](v, nil)`.

## States

The gallery `Demo` is the run in its first second: `Running · 1 span` and one
`Plan the steps` row. Each theme captures its reference moment (0.36–0.41s,
638–745 tokens, 0.32–0.37s latency), so the header, total and row agree. The
six-span finished run is exercised in tests and can be passed through
`Props.Spans`.

The head shows the run mark, title, status line, total tokens and total time.
The key counts LLM calls, tool calls and retrievals that have started. Each
row shows its kind mark, name, bar, tokens and latency; agent bars are a thin
bracket. A running span shows the playhead's status, a slow tool call is
amber with a `slow` tag, and the open row keeps a quiet fill. Studio uses a
card with clipped corners and the same neutral marks.
