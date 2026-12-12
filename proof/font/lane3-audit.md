# Lane 3 font audit

Sizes and colors are transcribed from upstream CSS; they are not tuning
inputs. The pixel check below is only evidence for the weight/face choice at
the **same** size and color.

## Method

`Pillow`, 1440×900 stage-only PNGs, x-band 498–945, grayscale threshold <128,
ink = dark pixels in the first contiguous text-row group of the answer
paragraph. Upstream: `reference/upstream/live-answer/soft-light.png`. Native:
`shots/live-answer/soft-light.png`.

| Line | Upstream ink | Native ink | Delta |
| --- | --- | --- | --- |
| 1 (`Most people leave at the workspace step 1.`) | 1053 | 1233 | +17.1% |
| 2 (`name before anyone has made anything…`) | 1216 | 1391 | +14.4% |

Size is 14px from `live-answer.css:24`, color is `--dm-fg #171717` from
`designme.css:16`, weight is the CSS default regular 400. Native uses the
same three values via `tokens.Font(t, t.WeightRegular)`. The excess ink comes
from MyGo's rasterizer, not from a heavier face: no size, color or weight was
changed to reduce it. Line 1 sits just outside the 15% band; it is recorded
as a rasterization difference for review rather than tuned away.

Other text weights are CSS-declared: 500 for citation chips
(`live-answer.css:27`), badges (`:44`) and row numbers (`:56`); 500 for the
Studio reasoning title (`reasoning-trail.css:36`) and all status tags
(`designme.css:206`); 500 for agent names (`parallel-agents.css:60`) and
titles (`:20`). Component docs carry the full `file:line` table.

Reasoning-trail and parallel-agents text rows do not align one-for-one
between the two renderers, so no numeric ink claim is made for them; their
weight evidence is the CSS declarations above.
