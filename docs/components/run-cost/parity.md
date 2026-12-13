# run-cost parity

Upstream: `packages/react/src/components/run-cost/{RunCost.tsx,run-cost.css}`
and `components/run-cost.{md,html}` in `bydesignme/designme-dev`.

## Matched anchors

- 16px inset, title plus status chip, 14px credit number with `/ budget`,
  6px rail, cap marker at `CapAt`, rows at 28px, foot line with the switch and
  action pill.
- Tag tones: running blue (`#0963da` on `#e0ecfe`; Studio uses the accent
  tint), paused `WarnBg`/`Warn` with a `WarnMark` dot, spent
  `BadBg`/`Bad`, idle/stopped neutral chip.
- Status labels and button words: Idle/Start run, Running/Stop,
  Stopped/Resume, `Paused at 90%`/Raise cap, Budget used/Start over.
- Cap marker fades to 0.2 opacity when off; paused also paints the fill in
  `WarnMark`; Studio uses an ink cap line.
- Studio: round card, 16px content, off-white foot strip with 28px pill and
  switch hover; Blueprint squares the pill and switch.
- Accessibility: the track is a labelled `role="meter"`; the cap is a
  `role="switch"` labelled `Pause at 90 percent`.
- Upstream demo copy and starting values.

## Honest gaps

- The action button does not ease to its new word width, and status/label
  changes crossfade instantly.
- Studio's primary and secondary button gradients/depth are approximated with
  flat ink/surface fills and no press depth.
- `CapOn` is copied into a local signal when no `Live.CapOn` is supplied, so a
  parent changing the static pointer after build does not move the switch.
- Tooltips use MyGo's native tooltip look rather than the site's dark tip.
