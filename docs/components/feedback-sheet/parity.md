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
- The sheet is a `CardStyle` panel with 16px padding and a 12px gap in Studio,
  the question in 13.5/14px 500, 24px reason chips with a 6px gap and 9px inline
  padding, the 13.5/1.5 comment field with the 50% field-line ring, and a footer
  above the 50% hairline.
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
  settled stage is the neutral answer and its two thumbs, as upstream.

## Honest gaps

- The growing box, the staggered question/reasons/box entrance, the Send width
  spring and the thumb tilt transition are not animated; only the shared colour
  and rotate attributes are applied.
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
