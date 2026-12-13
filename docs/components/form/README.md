# form

Native port of upstream `Form.tsx` + `form.css`. A short project brief the
agent can draft, with inline validation and a confirmation once it submits.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
form.New(th, form.Props{
    Fields: fields,
    OnDraft: func() { /* fill Props.Live.Values while Live.Drafting is true */ },
    OnSubmit: func(values map[string]string) error { return nil },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Title` | `string` | Defaults to "New project brief". |
| `Fields` | `[]Field` | `Key`, `Label`, `Type` (`""`/`text`, `textarea`, `choice`), `Placeholder`, `MaxLength`, `Rows`, `Options`, `Validate`. |
| `Values`, `DefaultValues` | `map[string]string` | Initial values by key. |
| `OnValuesChange` | `func(map[string]string)` | Called when the person edits a field. |
| `OnDraft` | `func()` | Adds "Draft with agent". Fill `Live.Values` while the draft runs. |
| `DraftLabel`, `DraftingLabel`, `DraftedLabel`, `DraftedMessage` | `string` | Upstream defaults. |
| `OnSubmit` | `func(map[string]string) error` | Called once every field passes; a non-nil error is shown by the footer. |
| `SubmitLabel`, `SubmittingLabel`, `InvalidMessage`, `ErrorMessage` | `string` | Upstream defaults. |
| `DoneTitle`, `DoneDetail` | `string` / `func` | Confirmation copy; defaults to "<first value> created". |
| `Live` | `*Live` | `Values`, `Drafting`, `Done` signals. A caller-supplied `Drafting` owns its own lifetime. |

## States

- Submit checks every `Validate`; messages appear under their fields with
  `RoleAlert` and clear as soon as the value changes.
- Text fields changed through `Live.Values` while `Drafting` is true get a
  sparkle after their label until the person edits them. Its tooltip and
  accessible name are `DraftedLabel`.
- `MaxLength` caps typing and shows `n/40` beside the label.
- Choice chips are `RoleToggleButton` with `Checked`; the tone is the
  upstream tag colour: a dot at rest, the tint and ink once picked.
- A successful submit replaces the card with the green tick, title and
  `DoneDetail`, with `RoleStatus`.

## Accessibility

Inputs and text areas carry the field label and set `Invalid` while their
message shows. Choice chips sit in the form and report checked state. The
sparkle is an image named "Drafted by the agent" and leaves the tree once the
field is edited.
