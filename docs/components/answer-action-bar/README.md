# answer-action-bar

Native port of upstream `AnswerActionBar.tsx` + `answer-action-bar.css` at
`bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Every action under an answer: copy, regenerate with versions, thumbs with a
reason, status and read aloud.

```go
bar := answeractionbar.New(th, answeractionbar.Props{
    Prompt: "How much do people save on the yearly Pro plan?",
    Versions: []answeractionbar.Version{
        {Text: "Pro is $24 a month…", Meta: "Sonnet 5.5 · 6.2s"},
        {Text: "…saves 21%, or $60 a year.", Changed: "21%, or $60 a year.", Meta: "Sonnet 5.5 · 4.8s"},
    },
    OnRate: func(i int, r answeractionbar.Rating) { save(i, r) },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Prompt` | `string` | The person's message as a bubble above the answer. |
| `Versions` | `[]Version` | `Text`, `Changed`, `Meta`, `Rating`; oldest first. `Changed` is highlighted in green. |
| `Version`, `Status`, `StatusTone`, `Reading` | `int`, `string`, `string`, `ReadingState` | Initial index, quiet line, `""`/`warn`/`ok`, and `idle`/`playing`/`paused`. |
| `SecondsPerWord` | `float32` | Reading clock pace, default 0.28s. |
| `Reasons` | `[]string` | Thumbs-down choices; default `Wrong numbers`, `Too long`, `Not our tone`, `Missed the brief`. |
| `Streaming`, `Bare` | `bool` | Streaming disables paging, regenerate and reading; `Bare=false` adds a card. |
| `OnVersionChange`, `OnRegenerate`, `OnCopy`, `OnRate`, `OnReason`, `OnReadingChange` | callbacks | Values are supplied back through `Live` signals. |
| `Live` | `*Live` | Signals for `Version`, `Versions`, `Rating`, `Asked`, `Reading`, `Position`, `Streaming`, `Status`, `StatusTone`. |

## States

Empty and answered; one and several versions; changed-phrase highlight;
copy confirmation; regenerate spin; thumbs up/down (toggles, one per version);
thumbs-down reasons fold; warn/ok status; read aloud with progress and clock;
streaming; bare or card. The gallery demo opens on the settled two-version
frame after a rated-down answer produced the corrected version.

## Interaction and accessibility

The toolbar buttons are labelled `Copy`, `Regenerate`, `Previous version`,
`Next version`, `Good answer`, `Bad answer`, `Pause reading` / `Resume reading`
/ `Read aloud`, with `aria-pressed` on thumbs and reading. Copy's label becomes
`Copied to clipboard` for 1.6s. Upstream tooltip bubbles are not drawn, but
the accessible labels carry the same text. Read aloud is a visual clock, not
speech, exactly as upstream.

## Motion

See [`parity.md`](parity.md#motion) and `proof/motion/` for hover/press, focus,
fold, version enter/exit, state loop, interruption and reduced-motion proof.
