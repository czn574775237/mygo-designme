# composer

Native port of upstream `Composer.tsx` + `composer.css`. A message box with
attachments, context and mode menus, dictation and send/stop.

```go
draft := ui.NewSignal("")
trace := composer.New(th, composer.Props{
    Contexts: []composer.Option{{Value: "v4", Label: "Pricing v4", Icon: "folder"}},
    Context:  "v4",
    Mode:     "edit",
    Live:     &composer.Live{Value: draft},
    OnSubmit: func(m composer.Message) { send(m.Text, m.Attachments) },
})
```

The text field is a native `ui.TextArea` with the accessible label
`Message`. Enter sends, Shift+Enter inserts a newline.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Value`, `Placeholder` | `string` | Placeholder defaults to `Ask the design agent, or attach a frame`. |
| `Attachments` | `[]Attachment` | Chips with `ready`/`loading`/`error`; error offers Try again, every chip offers Remove. |
| `Thread` | `[]string` | Plain conversation lines above the box. |
| `Bubbles` | `[]Bubble` | Structured conversation: `Role` (`user`/`agent`), `Text`, `Attachments`. User messages are right-aligned cards with chips above the words; agent messages are quiet lines. |
| `Contexts`, `Context` | `[]Option`, `string` | "Working on" menu; chip hidden when empty. |
| `AddOptions`, `Modes`, `Mode` | `[]Option`, `string` | Defaults are upstream's ADD/MODES lists (file, Figma frame, screenshot; Ask, Edit, Plan). |
| `Busy`, `Dictating`, `DictationSeconds` | `bool`, `int` | Busy swaps Send for Stop; dictating swaps the toolbar for Listening / Cancel / Done. |
| `ShowDictate` | `bool` | Shows the mic button; upstream shows it when `onDictate` is set. |
| `Disabled` | `bool` | Dims the whole composer. |
| `OnSubmit`, `OnStop`, `OnAdd`, `OnRetry`, `OnContextChange`, `OnModeChange`, `OnDictate`, `OnDictationEnd` | callbacks | Sent from handlers; values arrive through `Live` signals. |
| `Live` | `*Live` | Signals for `Value`, `Attachments`, `Context`, `Mode`, `Busy`, `Dictating`, `DictationSeconds`, `Disabled`. |

`Option` carries `Value`, `Label`, `Detail`, `Icon`. Menus use `ui.MenuBase`,
so keyboard open (Enter/Space/Down/Up), arrows, Home/End, Escape, Tab and
focus return are native behavior.

## States

Empty draft (Send disabled), typed draft (Send enabled), busy (Stop),
attachment loading/error/ready, context and mode menus, dictation with clock,
disabled. Send requires text or an attachment and no loading/error chip.

## Motion

Mode label morph, send hover/press, menu enter/exit, attachment enter/exit.
See [`../../motion-parity.md`](../../motion-parity.md#composer).
