# Model picker parity

- Upstream page: `components/model-picker.md`
- Upstream demo markup: `components/model-picker.html`
- Upstream source: `packages/react/src/components/model-picker/ModelPicker.tsx`
  and `model-picker.css` at commit `4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- Root is 420 wide with an 8px gap. The trigger is 32 high, pill-shaped, with
  the 20px model tile, the name, the muted effort and the chevron.
- The open list is a `role="radiogroup"` named "Model"; rows are radios with
  their checked state, arrow keys move and pick with wrapping, and Escape closes
  the list and focuses the trigger.
- The panel is `tokens.Theme.CardStyle` with 6px padding in Soft and
  Blueprint and Studio's 0 panel padding, 16px header inset and 8px list
  inset. Its columns are the 20px tile, the growing name column and three
  meters, 34px wide or Studio's 40px, as upstream's grid with a 10px gap.
- Column heads are 11px muted and centered; rows use 8/10 padding and the inner
  radius. The picked row is the accent tint, or Studio's row fill.
- Each meter is 8 high with five 5.2px bars and a 2px gap; the picked row's
  filled bars take the accent mark (Studio: ink) and Studio's empty bars take
  the faint fill.
- Checking spins a 10px spinner; busy paints the tile with `WarnMark` and the
  status line with `Warn`, and replaces the note with `StatusText`.
- The suggestion notice uses a 45% warning tint, the 20px icon column, 12.5/18
  text and 28px pills; its last action is the warning pill.
- The thinking strip has the 50% hairline, 16/10/10 padding, the brain mark,
  "Thinking" in 500 and the effort detail in 12px muted, with a 28px pill menu.
  In Studio it is the full-width strip fill with its hairline and the card's
  bottom corners.
- The note is a 12.5px muted line with the green check, a live status; in Studio
  it sits inside the panel as the last strip. Outside Studio the empty note
  still keeps its 20px line, as upstream's `.dm-mpk-note` does.
- Text line heights follow the stylesheet's inherited 1.5 line height (the
  trigger, 11px heads, 13px names, 12px notes and thinking detail); Studio's
  heads use their 13px line height and its thinking label/detail share one
  baseline in a row.
- Trigger content morphs through `ContentTransition` and the chevron rotates
  through `Pose` instead of swapping paths; the panel enters/exits with the
  in/out duration tokens, rows stagger (40ms + index × 14/24/30ms), the check
  springs in, and Studio meter bars fill with the 140ms + row/meter/pip
  delays. The panel and menu use local copies of upstream `--dm-shadow` /
  `--dm-shadow-pop`; `tokens.Theme.ShadowAttr()` is not the card shadow for
  Blueprint or Studio light.
- Demo copy is upstream's exactly: Opus 5.5 / Sonnet 5.5 / Haiku 5.5, their
  notes and figures, the four effort details, the confirmation, and the status
  lines. The settled stage is upstream's neutral open list: Sonnet on Medium,
  Opus with its normal violet tile, and no confirmation or suggestion.

## Calibration pass (Solid 2, beta.13)

The fold/crossfade, check spring, row stagger and Studio meter fill are now
real transitions (in/out tokens, pop easing for the check, stagger delays above).
Mismatch against `/tmp/ref-all` (threshold 16): blue/dark 3.28→0.62,
blue/light 2.77→0.80, soft/dark 3.22→0.90, soft/light 2.15→0.62,
studio/dark 2.01→0.63, studio/light 2.23→0.90.

## Honest gaps

- The trigger box does not animate its width to the new words (its content
  morphs, but the box reflows immediately); Studio's single gliding hover
  highlight is a per-row hover background transition rather than one shared
  highlight; the two are the remaining motion differences.
- Studio's first-row meter tooltip does not move below the heads; tooltips keep
  the platform placement.
- The roving tab stop is approximated with `FocusBind` on every row rather than
  only the picked row.
- `Props.Open` is the initial fold state; the native port does not expose both
  controlled and uncontrolled open defaults.
- Busy/checking is presentation only. `OnValueChange` fires for every pick and
  the caller runs any availability check, as upstream.
- The three model tile colours are measured upstream anchors (`#7314fa`,
  `#c0b6fd`, `#0c7a38`, `#6ad485`) because `tokens.Theme` exposes no model
  palette; they are the only hard-coded colours in the package.
- The 480px phone layout (wrapping notes, tighter meters) is not implemented.
- Soft's squircle corners are rendered as round corners at the squircle radius;
  MyGo has no corner-shape squircle, which leaves corner arcs different in the
  Soft diff.
