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

## Per-node font audit (E0 basis)

`ui.NewTester` renders the real `toaststack.StageDemo`; `tt.Find` locates the
node and ink/mean-stroke are compared with the upstream soft/light crop at
190 and 220. Full table and outline hashes:
[`proof/font/lane4-audit.md`](../../../proof/font/lane4-audit.md).

| Node | Up 190 / real | Δ190 | Up 220 / real | Δ220 | Result |
| --- | --- | --- | --- | --- | --- |
| top title 13px/500 | 441/36.75 vs 441/33.92 | +0.0%/-7.7% | 526/43.83 vs 480/36.92 | -8.7%/-15.8% | FAIL avg 220 |
| top description 12px/400 | 280/25.45 vs 329/27.42 | +17.5%/+7.7% | 423/38.45 vs 406/33.83 | -4.0%/-12.0% | FAIL ink 190 |
| Undo 12.5px/500 | 136/13.60 vs 137/15.22 | +0.7%/+11.9% | 161/16.10 vs 164/16.40 | +1.9%/+1.9% | PASS |
| middle title 13px/500 | 459/38.25 vs 450/34.62 | -2.0%/-9.5% | 536/44.67 vs 491/37.77 | -8.4%/-15.4% | FAIL avg 220 |
| middle description 12px/400 | 387/32.25 vs 458/38.17 | +18.3%/+18.3% | 596/49.67 vs 584/44.92 | -2.0%/-9.6% | FAIL ink 190 |
| View diff 12.5px/500 | 213/21.30 vs 235/23.50 | +10.3%/+10.3% | 237/23.70 vs 270/27.00 | +13.9%/+13.9% | PASS |

Real nodes match isolated Inter renders at the same size/weight/color within
1.2% ink. The remaining upstream gaps are Core-Text-vs-Chromium rasterization;
no size, weight, color or threshold was tuned.
