# response-versions

Native port of upstream `ResponseVersions.tsx` + `response-versions.css` at
`bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
An answer with earlier versions a click away, plus regenerate and copy.

```go
versions := ui.NewSignalFunc([]string{first, second}, sameStrings)
rv := responseversions.New(th, responseversions.Props{
    Prompt:       "Write a headline for the pricing page",
    Versions:     versions.Peek(),
    Version:      1,
    OnRegenerate: regenerate,
    OnCopy:       copyText,
    Live:         &responseversions.Live{Versions: versions},
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Prompt` | `string` | Person's message as a bubble above the answer. |
| `Versions` | `[]string` | Every version, oldest first. |
| `Version` | `int` | Shown index; clamped to the available versions. |
| `Streaming`, `Status` | `bool`, `string` | New words are arriving; quiet line beside the pager. |
| `Bare` | `bool` | Flat in the thread by default; `false` adds a card. |
| `OnVersionChange`, `OnRegenerate`, `OnCopy` | callbacks | Values arrive through `Live` signals. |
| `Live` | `*Live` | Signals for `Version`, `Versions`, `Streaming`, `Status`. |

## States

First answer, regenerated second answer, paging back and forward, streaming,
status text, copy confirmation, bare and Studio card. The gallery demo opens
on the settled `2 / 2` frame; Regenerate streams the next upstream sample.

## Interaction and accessibility

Previous/Next, Regenerate and Copy are labelled native buttons. Copy's label
becomes `Copied to clipboard` for 1.6s. Upstream tooltip bubbles are not drawn
but the same text is the accessible label. The answer text is rebuilt when the
shown version changes; upstream's `aria-live="polite"` is not exposed by
MyGo's text node, which is noted in the parity doc.

## Motion

See [`parity.md`](parity.md#motion) and `proof/motion/` for hover/press, focus,
version enter/exit, state loop, interruption and reduced-motion proof.
