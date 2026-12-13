# set-limit parity

Upstream: `packages/react/src/components/set-limit/{SetLimit.tsx,set-limit.css}`,
the page copy in `components/set-limit.md` and the settled markup in
`components/set-limit.html`, at `bydesignme/designme-dev` (pinned commit in
`reference/upstream/provenance.json`).

## Matched anchors

| Upstream | Native |
| --- | --- |
| `.dm-slx` card: 16px padding, 14px gaps, title 14/500 and 12px subtitle | same |
| Head on one baseline, cap on the right, "Cap" 12px muted | 12px muted, row aligned at the end |
| Cap field: `$` prefix, small tabular figure, 3px × 8px padding, field corner, hairline at rest | same; `TextInputBase`, `t.RadiusField`, `FieldLine` at 50% |
| Bar: 12px high, 6px corners, `t.Chip` rail, 8px above and below | same |
| Spent fill width `spent/cap × pct(cap)`, `t.AccentMark`; forecast band then stripes 45%/18% accent at -45° | same formula; the band starts where the spent fill ends, 3px/3px stripes at 315° |
| Knob 6×26 ink pill, no amount over it | same, `t.FG` |
| Slider range 50–500, step 10, press/drag, arrows/Home/End | `ui.SliderBase` with the same options |
| Legend: 8px swatches (solid and striped), "Spent $128", "Forecast $184" | same |
| Warning notice: faint `t.WarnBg`, 12/10 padding, warning sign in `t.WarnMark`, 12.5/18 words | same; radius `t.RadiusIn` (0 in Blueprint) |
| On track: green tick and "On track. About $16 left at month end." | `glyphs` check, `t.OKMark`, `format(left)` |
| Warning words: "Forecast passes your cap around Oct 27." plus "Runs will pause." / "Runs will keep going past it." | exact |
| Foot: switch row over a hairline, 16px above; Studio foot strip | same, `lane1tokens.Strip` |
| Switch: 30×18, 14px knob, accent when on | same |
| `format` symbols stay around the typed figure | prefix/suffix split at the first and last digit |
| Studio: 16px content, bar ring | `t.Hair` spread shadow |
| `message` receives over, cap, left and pauseAtCap | `Message{Over, Cap, Left, PauseAtCap}` |

`StageProps` settles on **cap 200 / spent 128 / forecast 184**, upstream's
static demo state: the green circled check and "On track. About $16 left at
month end." The warning notice is exercised in the interaction test by
lowering the cap below the forecast.

## Honest gaps

- **Typing commit.** Upstream keeps a draft figure and holds it to min/max on
  Enter or blur, with Escape restoring the old value. The native field writes
  a valid figure straight into the cap (in range) and clamps rejected digits
  out; there is no blur or Escape handling, so an out-of-range draft stays as
  typed until corrected. Values are not snapped to `step` when typed, as
  upstream.
- **Slider value text.** The `slider` exposes its numeric value; upstream's
  `aria-valuetext` is the formatted "$200".
- **Bar fill-in.** Upstream fills the bars 200ms after the card appears; the
  native bars start filled, which is the settled state.
- **Typed cap tween.** The knob and fills animate to a typed cap through the
  base transition, not upstream's separate 450ms tween of the shown cap.
- **Warning sign.** The port draws a 16px outlined triangle with an
  exclamation in `t.WarnMark`; upstream uses a filled triangle with a
  surface-coloured cutout.
- **`message` returns text.** Upstream returns any React node; the native
  callback returns a string, styled as the line.
- **No lock.** The library is display and state only, as upstream: it does
  not stop runs.
