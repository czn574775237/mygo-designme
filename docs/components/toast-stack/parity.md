# toast-stack parity

Upstream: `packages/react/src/components/toast-stack/{ToastStack.tsx,toast-stack.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/toast-stack/`](../../../reference/upstream/toast-stack/)
with [`provenance.json`](../../../reference/upstream/toast-stack/provenance.json).
Native: [`shots/toast-stack/`](../../../shots/toast-stack/).

The validated state is the auto-demo's settled fan: “12 slides ready”,
“Frames synced”, “42 tests passed” (front), with Undo/Open and View diff.
Playwright's pointer sits over the stage, so upstream fans out; the gallery
demo sets `Expanded` to reproduce that state.

## Static comparison

| State | Blueprint L/D | Soft L/D | Studio L/D | Native |
| --- | --- | --- | --- | --- |
| fanned list | reference images | reference images | reference images | three cards, 8px apart, own heights |
| collapsed deck | motion proof | motion proof | motion proof | two behind peek 8px, 5% narrower, content hidden |
| card content | reference images | reference images | reference images | same as [`toast`](../toast/parity.md) |
| card width | reference images | reference images | reference images | `max-width:380px` (`toast-stack.css:9`) |

## Geometry

| Measure | Upstream | Native |
| --- | --- | --- |
| Peek / gap / fan count | 8 / 8 / 4 px — `ToastStack.tsx:25` | same constants |
| Back scale | `1 - j*.05` — `ToastStack.tsx:36` | `s.Scale(1-j*.05)` |
| Stack height | `--dm-tsk-h` — `toast-stack.css:9` | `s.Height(func() s.Length)` over estimated card heights |
| Card placement | absolute, bottom-anchored — `toast-stack.css:10` | same |
| Focus fan | `onFocus` — `ToastStack.tsx:51-52` | `OnFocus` publishes a tracked fan signal |

Text sizes and colors are inherited from the card; see
[`toast/parity.md`](../toast/parity.md#text-size--color-audit). The stack adds
no text of its own.

## Differences (not hidden)

- Native card heights are estimated from head/steps/footer rows rather than
  measured with a `ResizeObserver`; when a card changes height the stack uses
  the estimate. This is the largest visible deviation from upstream.
- Upstream hides the back card's words at once (`toast-stack.css:16`); native
  keeps them in the tree but paints them under the front card.
- Upstream returns focus to the next card's Close on dismissal
  (`ToastStack.tsx:105-109`); native hands focus to the caller's `ReturnFocus`.
- Reduced motion: native supplies a `fan-deck-reduce` capture; upstream's
  media query keeps only opacity (`toast-stack.css:19`).

## Motion proof

Upstream's strip captures the auto-play story while the pointer fans the
stack; its timing.json holds the 60Hz WAAPI samples. Native shows scripted
fan/deck frames.

| Scenario | Upstream | Native |
| --- | --- | --- |
| fan ↔ deck | [`strip`](../../../proof/motion/upstream/toast-stack/fan-deck/strip.png) · [`timing`](../../../proof/motion/upstream/toast-stack/fan-deck/timing.json) | [`strip`](../../../proof/motion/native/toast-stack/fan-deck/strip.png) · [`timing`](../../../proof/motion/native/toast-stack/fan-deck/timing.json) |
| reduced motion | — | [`strip`](../../../proof/motion/native/toast-stack/fan-deck-reduce/strip.png) |

## License / brand

Copy is upstream MIT demo text. No brand artwork is embedded.

## Per-node font audit (product gate)

`ui.NewTester` renders the real `toaststack.StageDemo`, `tt.Find` locates
each node, and the node is compared with an isolated Inter render at the
same size/weight/color at 190 and 220 (±15% ink and mean stroke). Full table
and outline hashes: [`proof/font/lane4-audit.md`](../../../proof/font/lane4-audit.md).

| Node | Real 190 | Isolated 190 | Δ190 | Real 220 | Isolated 220 | Δ220 | Upstream raw 190/220 | Gate |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| top title 13px/500 | 226/18.83 | 226/18.83 | +0.0% | 226/18.83 | 226/18.83 | +0.0% | 141/12.82 / 141/12.82 | PASS |
| top description 12px/400 | 264/24.00 | 264/24.00 | +0.0% | 264/24.00 | 264/24.00 | +0.0% | 169/15.36 / 169/15.36 | PASS |
| Undo 12.5px/500 | 76/8.44 | 73/8.11 | +4.1% | 76/8.44 | 73/8.11 | +4.1% | 46/5.75 / 46/5.75 | PASS |
| middle title 13px/500 | 247/22.45 | 247/22.45 | +0.0% | 247/22.45 | 247/22.45 | +0.0% | 150/13.64 / 150/13.64 | PASS |
| middle description 12px/400 | 370/33.64 | 370/33.64 | +0.0% | 370/33.64 | 370/33.64 | +0.0% | 202/18.36 / 202/18.36 | PASS |
| View diff 12.5px/500 | 135/15.00 | 127/14.11 | +6.3% | 135/15.00 | 127/14.11 | +6.3% | 114/12.67 / 114/12.67 | PASS |

Upstream raw ink gaps are raster-only and not judged; the bundled face is
the upstream outline (hash match). No size, weight, color or threshold was
tuned.
