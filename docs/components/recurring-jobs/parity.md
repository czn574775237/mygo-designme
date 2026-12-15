# recurring-jobs parity

Upstream: `packages/react/src/components/recurring-jobs/{RecurringJobs.tsx,recurring-jobs.css}`,
Solid 2 `web/src/components/recurring-jobs/{RecurringJobs.tsx,recurring-jobs.css,Demo.tsx}`, page copy in `components/recurring-jobs.md` and markup in `components/recurring-jobs.html` at `bydesignme/designme-dev` (pinned commit in `reference/upstream/provenance.json`).

## Matched anchors

| Upstream | Native |
| --- | --- |
| `.dm-shx` card: 16px padding, rows in a column, `--dm-shadow` | local `cardStyle` (Blueprint ring, Studio card shadow); `t.Space4` padding |
| Head: 28px chip tile (12px clock), 14/20 title, 12/18 status | same; Studio 61px strip with 16px padding, surface tile with hair and 10px corners |
| Row: 28px mark, three 13/12px lines, controls at the right | same; 12px row icon, 15px brand glyph; Blueprint square tiles, Studio 10px tiles with hair |
| Mark: avatar colour with its ink | `lane1tokens.AvatarInk` (`--dm-av-*`, designme.css:43-44) |
| Brand mark on a white tile with a hairline | white `t.Surface` tile, 50% line hairline (neutral glyph replaces artwork) |
| Passed tick, failed sign, running ring | 12px local glyphs / spinner or frozen ring; Studio ok mark mixed 80/20 with ok |
| Failed line `t.Bad`; detail and paused lines `t.Muted` | same tokens; failed line aligns top with 3px icon offset |
| Switch 30×18, 14px knob at 2px, on `t.Accent` | same, square in Blueprint; Studio on uses ink/white (`btn-2` light #0a0a0a / dark #e0e0e0 with 1px ring + inset shade, knob `OnButton`) |
| Run now ghost pill 28px padding 0 8; Fix accent pill 28px padding 0 11 | same; Studio Fix uses the ink primary; Blueprint squares both |
| Head/foot hairlines: 8px top margin on foot, -6px bottom, 10px top padding | matches the rendered 2px net growth and list/foot spacing in Soft/Blueprint; Studio 61px strip with 16px padding |
| New schedule form: 272px, 12px padding, 32px field, segmented Repeat, 28px day chips | same measurements in flow (see gaps); Studio 288px/16px corners/card |
| Studio: `--dm-strip` head and foot, 16px strip padding, neutral marks, 10px tiles and rows | same |
| Copy: title, "New schedule", "What should the agent do?", "Every day", "Every Monday", "Custom", "First run in …", "Create" | exact |

`Demo` and `StageProps` reproduce the three-run demo: "Mondays at 9:00 · Next in 2 days", "Failed: Figma token expired", "Reconnect Figma", with live edits through `Live`.

## Motion

- Switch knob slides on `--dm-t` with color/position transitions; the detail and result lines morph on change (`ContentTransition`); status line morphs; fix/run buttons and colors transition on `--dm-t-fast`.
- New schedule rises and fades in with an Enter/Exit transition; live runs still use MyGo's spinner (static captures pin the ring with `FrozenSpinner`).

## Honest gaps

- **Brand logos.** The Figma mark is not copied; `Run.Brand` selects a white tile with a locally drawn neutral layers glyph.
- **New schedule is in flow.** Upstream opens a 272× popover anchored to the button, flips above when there is no room, grows the card around it, focuses the task field and scales/fades from the button. The native form opens under the foot in the card, does not focus the field on open, and only rises/fades in place (no grow-from-button or card resize).
- **No shimmer.** Upstream shimmers "Running now"; the port shows the ring and words in `t.FG` without the sweep.
- **No width ease on Reconnecting.** The fix button changes width with its words at once.
- **No Pause/Resume tooltip.** The switch keeps its accessible name (the run name); the library has no tooltip on the thumb.
- **First run uses the machine's clock.** As upstream it computes in hours under a day else days; a test does not pin the wording.
- **Entrance stagger.** Rows appear without upstream's 50ms stagger; the failed row's fix area is not a folded height transition.
- **Soft radii** use circular `tokens.Theme` values; the upstream reference browser draws squircles.
