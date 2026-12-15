# comments

Native port of upstream `Comments.tsx` + `comments.css`. A design thread:
the first comment starts it, replies sit indented on a thin line, and typing
`@` mentions a person or the agent.

```go
th := tokens.Resolve(tokens.Studio, tokens.Dark)
comments.New(th, comments.Props{
    Title:    "Pricing, frame 2",
    Pin:      "1",
    Comments: thread,
    People:   []comments.Person{comments.Agent, comments.Maya, comments.Jon},
    OnSend:   func(text string) { appendReply(text) },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title`, `Pin` | `string` | Thread title; `Pin` is the number in the accent teardrop pin badge (defaults to "1"). |
| `Comments` | `[]Comment` | First starts the thread; later ones are replies. |
| `People` | `[]Person` | Handles offered after `@` and highlighted in plain comments. |
| `Value`, `Placeholder` | `string` | The reply being written; placeholder defaults to "Reply, or @agent to ask". |
| `Chip` | `string` | A settled mention shown at the left of the field, like "@agent"; it is included in `OnSend`. |
| `Resolved` | `bool` | Turns the pin green, shows the Resolved chip and folds the reply field away. |
| `Agreed` | `[]string` | Ids you already agreed with. |
| `OnSend` | `func(string)` | Called with the trimmed reply; the caller adds it to the thread. |
| `OnResolvedChange`, `OnAgreedChange` | callbacks | Reported after the local state changes. |
| `Live` | `*Live` | `Comments`, `Value` and `Resolved` signals. |

`Comment` has an author, text, time, `Agent`/`Thinking` flags, `Actions`
(label, primary, resolution) and an `Agrees` count. `Person` carries initials,
an avatar colour key and an optional handle.

## States

Resolved and open; agent thinking and agent answer with action buttons that
turn into a green confirmation line; mention menu open and closed; agree
toggled on the button and the count chip; empty reply (Send disabled). Six
themes render.

## Motion

Replies and agent text enter with a fade/rise, resolutions enter after an
action, the mention menu opens with a scale/rise, and resolving folds the
reply field away with a height/opacity transition. Mention navigation handles
Up/Down/Enter/Escape. Agent words fade in as one block rather than word by
word; see [`parity.md`](parity.md).
