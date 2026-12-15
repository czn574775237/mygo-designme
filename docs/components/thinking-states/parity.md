# thinking-states parity

Upstream: `packages/react/src/components/thinking-states/{ThinkingStates.tsx,thinking-states.css}`,
page `components/thinking-states.md`, settled demo markup `components/thinking-states.html`.

## Matched anchors

- Copy: Thinking / Reading 3 files / Searching the docs / Comparing 2 options
  / Drafting the answer, and the `Ns` count.
- Six variants: orbit, morph, scan, stream, matrix and stack, drawn at
  upstream's grid densities (5×5, 7×7, 6×6, 4×3, 4×4) and 3px/2px dots.
- Root: 264px wide, 84px minimum, centered, 12px gap; the row is 10px gaps
  and the mark is a 20px box.
- Blueprint: a 28px square tile with a hairline edge. Soft and Studio have no
  tile; Studio marks and the caret are ink (`t.FG`), and the seconds use
  tabular figures.
- The status line is a polite `RoleStatus`; the mark is labeled for
  assistive technology because its motion carries the state.
- Automatic step turns (`Interval`, 2600ms) and an automatic seconds count;
  an explicit `Current` or `Seconds` wins, and `HideSeconds` hides the count.

## Differences (not hidden)

- Live marks now loop: Orbit runs the ring with a fading tail and centre
  breath, Morph cycles rectangle → circle → triangle with eased opacity
  phases, Scan sweeps columns, Stream lights dots one by one, Matrix keeps
  per-cell durations/delays, and Stack shuffles pages with translate/opacity.
  `Frozen` and reduced motion hold the legible static poses.
- A variant change crossfades the mark through a scale+opacity swap, and the
  caret blinks in Stream.
- Morph uses simplified phase frames instead of upstream's eight exact dot
  keyframes; Stream still shows the whole line rather than typing it out.
- The highlight band is a single native gradient sweep over a clipped label,
  not upstream's per-style `.shim` keyframes.
- The visible line and the seconds are not separately hidden from assistive
  technology as upstream's `aria-hidden` spans are; the root status label
  carries the line, and the mark has its own label.
- No demo switcher is rendered inside the component; pick `Variant` through
  props or `Live.Variant` (the gallery shows the settled Matrix state).
