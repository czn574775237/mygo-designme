# form parity

Upstream: `packages/react/src/components/form/{Form.tsx,form.css}` and
`components/form.{md,html}` at
`bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- 380px `Surface` card with `RadiusCard`, the theme shadow and `Space4`
  padding, fields `Space3` apart.
- 14px medium title, 28px pill "Draft with agent" with the spark, 12.5px
  medium labels, 5px label-to-field gap.
- `FieldH` text fields and a 60px two-row Goal area (`Rows*20+20`), at
  `RadiusField`, `Surface`, 50% `FieldLine` edge, stronger focused edge, `Bad`
  edge while invalid; 13.5px text over a 1.45 line, so the empty area shows no
  scroll bar and one appears only when the text overflows
- Counter `n/40` in muted 11px inside the field at its right edge, as in the
  settled reference.
- Choice tones from `designme.css`: b/l/m/p/r/y/k/t light and dark pairs.
- Footer: hairline top, `Space4` over the button; Studio's off-white foot
  strip edge-to-edge with the card's bottom radii.
- Every submit runs `Validate(value, values)`; messages are 11.5px `Bad`;
  `InvalidMessage` joins the footer. Success shows the 28px `OKMark` tick,
  "<first value> created" and "The agent is gathering references now".
- Demo copy and order: Project name / Goal / Type (Website, App, Brand) /
  Due, "Draft with agent", "Drafting", "Drafted by the agent",
  "Review what the agent drafted", "Create brief".

## Honest gaps

- `OnDraft` is synchronous. Upstream accepts a promise, shows "Drafting" with
  shimmer while it runs, then eases the button to the new width. Native
  callers animate a draft by passing `Live.Drafting` and updating
  `Live.Values` over time; the button's words do not morph.
- `SubmittingLabel` is kept for API parity but unused: `OnSubmit` returns an
  error rather than a promise, so there is no spinner state between press and
  result.
- The card does not animate its height with new field messages or ease into
  the done screen; both swap in place.
- The done screen has no enter animation, and the drafted spark fades in
  without the upstream `translateX(-3px)` easing.
- Upstream checks `validate` again on every keystroke once submitted; native
  messages clear on change and re-check on the next submit.
- Choice chips use local tone values because `tokens.Theme` does not expose
  the tag palette, named here as a measured upstream anchor.
