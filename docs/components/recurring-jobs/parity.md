# recurring-jobs parity

Upstream: `packages/react/src/components/recurring-jobs/{RecurringJobs.tsx,recurring-jobs.css}`,
the page copy in `components/recurring-jobs.md` and the settled markup in
`components/recurring-jobs.html`, at `bydesignme/designme-dev` (pinned commit
in `reference/upstream/provenance.json`).

## Matched anchors

| Upstream | Native |
| --- | --- |
| `.dm-shx` card: 16px padding, rows in a column | `t.Space4` padding, `Column` |
| Head: 28px chip tile, 14px/500 title, 12px status | 28px tile, `t.Chip`, title 14/500, `t.Muted` status |
| Row: 28px mark, three 13/12px lines, controls at the right | 28px avatar tile, name 13/20, detail and result 12/18, controls `Space2` apart |
| Mark: avatar colour with its ink | `lane1tokens.AvatarInk` (`--dm-av-*`, designme.css:43-44) |
| Brand mark on a white tile with a hairline | white `t.Surface` tile, `Spread: 1` hairline (logo replaced) |
| Passed tick, failed sign, running ring | `glyphs` check / alert, spinner or frozen ring |
| Failed line `t.Bad`; detail and paused lines `t.Muted` | same tokens |
| Switch 30×18, 14px knob at 2px, on `t.Accent` | same; `t.OnAccent` knob |
| Run now ghost pill, 28px, `0 8px` | same, radius 0 in Blueprint |
| Fix pill: accent, 28px, spinner while fixing | same, `Disabled` while fixing |
| New schedule form: 272px, 12px padding, 32px field, segmented Repeat, 28px day chips | same measurements; form in flow (see gaps) |
| Studio: `--dm-strip` head and foot, 16px strip padding, neutral mark, 10px corners | `lane1tokens.Strip`, 16px padding, 10px tiles and rows |
| Card, head, footer hairlines in Soft/Blueprint | `alpha(t.Line, .5)` and `t.Line` |
| Copy: title, "New schedule", "What should the agent do?", "Every day", "Every Monday", "Custom", "First run in …", "Create" | exact |

`Demo` and `StageProps` reproduce the three run demo exactly, including
"Mondays at 9:00 · Next in 2 days", "Failed: Figma token expired" and
"Reconnect Figma".

## Honest gaps

- **Brand logos.** The demo's Figma mark is not copied (the porting contract
  forbids upstream brand artwork). `Run.Brand` selects a white tile with a
  locally drawn neutral layers glyph; the wordmark colours are gone.
- **New schedule is in flow.** Upstream opens a 272px popover anchored to the
  button, above it when there is no room, and grows the card around it. The
  native form opens under the foot in the card itself, so it never covers the
  rows; there is no scale/fade from the button, and the task field is not
  focused when it opens.
- **No shimmer.** Upstream shimmers "Running now"; the port shows the ring
  and the words in `t.FG` without the sweep.
- **No width ease on Reconnecting.** The fix button changes width with its
  words at once; upstream animates the width.
- **No Pause/Resume tooltip.** The switch keeps its accessible name (the run
  name); the library has no tooltip on the thumb.
- **First run uses the machine's clock.** As upstream, it is computed from
  now in hours under a day, else in days; a test does not pin the wording
  because it depends on the day.
- **Entrance stagger.** Rows appear without upstream's 50ms stagger.
- **Static ring.** `StageProps` freezes the ring at phase zero so screenshots
  are reproducible; the live card keeps MyGo's spinner.
