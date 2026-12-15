# answer-thread

The gallery's complete turn: one card that holds a person's message and the
agent's whole answer, top to bottom. It is a composition, not an upstream
port. The visual language comes from the four upstream components it draws
from — `LiveAnswer`, `Thinking`, `TraceView` and `ReasoningTrail`; upstream has
no single card for this.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
answerthread.New(th, answerthread.Props{
    Prompt:     "Which pricing frame should we ship?",
    Attachment: "Pricing / Desktop",
    Model:      "Sonnet 5.5",
    Meta:       "1.8s · 2,140 tokens",
    Thoughts: []string{
        "Compared the two pricing frames at 1440.",
        "Checked the CTA label and the plan order.",
    },
    ThoughtFor: 4,
    Tools: []answerthread.Tool{
        {Key: "frame", Icon: "frame", Name: "Read frame", Args: "Pricing / Desktop"},
        {Key: "audit", Icon: "radar", Name: "Run contrast audit", Args: "4 pair checks", Running: true},
    },
    Decisions: []string{"Read the pricing frame", "Compared CTA variants"},
    Answer: []string{
        "Ship Pricing / Desktop. Its CTA reads clearly at a glance [1].",
        "Keep the plan order as it is.",
    },
    Citation: 1,
    Sources:  []string{"Pricing v4", "Brand review", "Figma comments"},
    Live: &answerthread.Live{
        ThinkingOpen:  ui.NewSignal(false),
        CitationHover: ui.NewSignal(0),
        Elapsed:       ui.NewSignal(2),
    },
})
```

`Demo(t)` renders the settled 440px example: the question with one attachment,
a finished answer, and one tool call still running.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Prompt`, `Attachment` | `string` | The right-aligned bubble and its one file chip. |
| `Model`, `Meta` | `string` | Agent name over the muted duration and token count. |
| `Thoughts`, `ThoughtFor` | `[]string`, `int` | Folded reasoning lines and the "Thought for Ns" label. |
| `Tools` | `[]Tool` | `Key`, `Icon`, `Name`, `Args`, `Running`; running rows carry a spinner and a live clock. |
| `Decisions` | `[]string` | The numbered reasoning trail. |
| `Answer` | `[]string` | Paragraphs; `[n]` at the citation number marks the inline chip. |
| `Citation` | `int` | Citation number, 1 by default. |
| `Sources` | `[]string` | Numbered source chips in the footer. |
| `ThinkingOpen`, `Elapsed` | `bool`, `int` | Initial folded state and initial running clock. |
| `OnCopy`, `OnRetry`, `OnRate` | callbacks | `OnCopy` receives the answer with the `[n]` marker removed; `OnRate` gets `good`, `bad` or `""`. |
| `Live` | `*Live` | Signals for `ThinkingOpen`, `CitationHover` and `Elapsed`; a nil signal falls back to the static field. |

## States and interactions

Clicking the "Thought for Ns" control folds the reasoning lines open and shut;
the chevron turns and the body eases in and out. Hovering the inline citation
lights it in the accent tints; the matching source chip lights with it. A
running tool call ticks its elapsed seconds once per second while the card is
mounted. The footer buttons copy, retry and rate the answer; copy swaps its
icon to a check for 1600ms, and the thumbs toggle as a pair.

All colors and radii come from `tokens.Theme`, so the six style/mode pairs
change only their tokens: Blueprint is square with a hairline card edge, Soft
keeps the squircle card, and Studio tightens the corner and the icon buttons.

## Motion

Hover and selected colors use `motion.Transition(t, "fast", Colors)`, the
thinking fold uses `"base"` enter/exit opacity and pose, the chevron uses
`"base"` pose, and the copied icon morphs with the style's `"in"` animation.
See [`parity.md`](parity.md#motion).
