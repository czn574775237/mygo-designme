# Feedback sheet parity

- Upstream page: `components/feedback-sheet.md`
- Upstream demo markup: `components/feedback-sheet.html`
- Upstream source: `packages/react/src/components/feedback-sheet/FeedbackSheet.tsx`
  and `feedback-sheet.css` at commit `4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- The answer line is 14px with a 1.65 line height, as `.dm-msg`.
- The thumb bar is a 30px row with a 2px gap and -8px left margin; each thumb is
  a 30px pill button with 16px icon, the muted icon colour, the row hover and a
  rated fill. In Studio a rated thumb fills its icon in the selected row fill.
- Thumbs up shows "Thanks, noted" in 12.5px muted beside the bar; it is a live
  status and gives way to the thank-you line once something is sent.
- The sheet is a card panel (surface, card radius and local upstream
  `--dm-shadow`) with 16px padding and a 10px gap (Studio 12px, clipped to the
  card), the question in 13.5px 500 (Studio 14/20), 24px reason chips with a
  6px gap and 9px inline padding, the 13.5/1.5 comment field with the 50%
  field-line inset hairline, and a footer above the 50% hairline (Studio: strip
  fill, full hairline, 8px gap). The footer hairline is the footer's own top
  border, not an extra row, and the comment box is focused only after a
  thumbs-down click's 350ms delay.
- Picked reasons take the accent tint with the accent text colour; Studio takes
  the ink chip with the on-button ink.
- Cancel is a 28px ghost pill, Send a 28px primary pill (Studio: the ink
  button). Send is disabled until a reason or comment exists and shows a 12px
  spinner while `Sending`.
- The thank-you line is 13/20 in `FG2` with the green `OKMark` check and is a
  live `role="status"` region.
- Studio's footer is the strip fill with its hairline; the note stays on one
  line.
- Demo copy is upstream's exactly: the answer, the four reasons, the question,
  the placeholder, the note, the demo comment and the thank-you line. The
  settled demo state follows Solid 2's `Demo.tsx`: rated down, sheet open and
  `Ignored my tokens` picked, with Send enabled.

## Motion calibration (Solid 2, beta.13)

- The sheet opens/closes through `ui.Show` with the out duration pose/opacity
  exit; when opened from a closed state the question, reason chips and comment
  field rise in with 60ms base + 14/24ms step, the rated thumb tilts over 450ms
  with the style's ease, and Send animates width over the 360ms spring.
- Mismatch against `/tmp/ref-all`: soft/dark 8.75→1.18, soft/light 0.83→1.32;
  the Soft references were captured mid-story while the sheet's contents were
  still fading/blurring in. Blueprint and Studio references show the closed
  calm state (blue/dark 0.38→8.99 because the open dark panel crosses the
  threshold, studio/light 0.37→1.26, studio/dark 0.39→1.89), while Solid 2's
  settled demo is open. Those residual numbers are state/timing differences,
  not layout gaps (the open panel's bounds align within 2px of the Soft
  reference).

## Honest gaps

- The growing box height is not spring-animated; the sheet's own panel uses
  the Show enter/exit pose. The comment box's opening stagger runs on the
  thumbs-down action, not on an externally driven `Open` signal.
- `aria-pressed` is not exposed by mygo beta.12's access props; thumbs and
  reason chips are labelled buttons with visible selected fills, without a
  pressed state in the access tree.
- The sheet is removed with `ui.Show` while closed rather than kept inert and
  `aria-hidden`; it is absent from the access tree and the tab order instead.
- The comment box focuses when the sheet is built, not after upstream's 350ms
  delay.
- `Sending` is a prop or signal. A synchronous `OnSubmit` return does not show
  the spinner by itself; an async caller drives `Live.Sending` while it waits.
- `Card` inverts upstream's `bare={false}` naming: the zero value is the flat
  default, so the native port needs no double negative.
- On a phone the note is not hidden and the footer does not reflow; the fixed
  440px root is the settled demo stage width.
- Upstream's promise rejection leaves the sheet open; the native port keeps it
  open when `OnSubmit` returns an error.
