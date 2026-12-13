# delegation-tree parity

Upstream: `packages/react/src/components/delegation-tree/{DelegationTree.tsx,delegation-tree.css}`
at DesignMe `4af23ba27e97c8df09dd8acde2e8dd5f71e11771`. Behaviour and copy:
`components/delegation-tree.md`; settled demo markup: `components/delegation-tree.html`.

## Matched

| Area | Upstream anchor | Native |
| --- | --- | --- |
| Header | `.atr-h`, title 14/500, status dot, run clock and total cost | same text and order, `t.AccentMark` / `OKMark` / `BadMark` dot |
| Tree semantics | `role="tree"`, rows `role="treeitem"` with level, selected, expanded | `RoleTree`, `RoleTreeItem`, `Expanded`; rows are focusable and clickable |
| Marks | 14px ring, spinner, waiting ring with dot, done tick and failed cross | native 14px boxes; `Settled` freezes the running mark |
| Rows | name, task after it, time and branch cost, chevron on a branch | name and task in a two-line column; branch cost is `sum(Node)` |
| Fold | chevron folds a branch and keeps its total | `Collapsed` signal, `Show`-style conditional rebuild |
| Cost split | footer splits own cost, children and tokens | richer text match: `its own`, `N steps`, `N tokens` |
| Cost roll-up | branch = own + everything under it | recursive `sum` / `sumTokens` |
| Fail / retry | fix button under a failed step, `rerouted` fades | `Fix` callback, `Rerouted` opacity and failure count |
| Waiting | accent task, Approve and optional Hold | `Approval` buttons in accent and line styles |
| Header copy | `Needs you`, `N running`, `1 failed`, `Wrapping up`, `Done` | computed in that order |
| Studio | larger inner padding, its card radius | `t.CardStyle` plus 16px padding |

The gallery Demo is the settled first second from the upstream preview:
`Redesign the pricing page`, `2 running · 0:01`, `$0.02`, Orchestrator
(`Splitting the work`), Research (`5 competitor pages`, `$0.01`) and
`Orchestrator · its own $0.00 · 2 agents $0.02 · 345 tokens`. The component
also carries the rest of upstream's demo copy and the richer run is in tests:
`Design`, `Copy`, `Read the pages`, `Update cards`, `Brand tokens`,
`Retry tokens`, `Post to Slack`, and the fix label `Use accent.500`.

## Honest gaps

- Upstream draws SVG connectors and a travelling accent band every animation
  frame. The port nests branches under a 1px rail and indents each level; it
  keeps the tree shape, not the per-frame path animation.
- New rows do not open their space or rise in; there is no entrance queue.
  `Settled` exists for static captures, but the port is not frame-animated.
- The run clock is the supplied `Seconds` (or its live signal); it does not
  count by itself. Running-node seconds need `Node.Seconds` or a driver.
- The hover tooltip on a branch cost (`Its own $…, N steps $…`) is replaced
  by the always-visible footer split; no tooltip is drawn.
- App logos (Figma, Slack) are not embedded. `Node.App` draws the app's
  initial on a neutral tile, and agent icons are neutral local glyphs.
- Keyboard tree navigation (arrows, Home/End, Enter/Space into buttons,
  Escape back to the row) is not ported; rows are focusable and clickable.
- Focused/selected row fills are native `t.Row`; Studio's hover glide and the
  reduced-motion line handling are not reproduced.
