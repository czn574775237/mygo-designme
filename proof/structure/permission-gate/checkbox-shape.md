# permission-gate checked-checkbox shape (rendered pixels)

Measured from `shots/permission-gate/<style>-<theme>.png` at the first
checked box. `top` is the filled-pixel count on the box's first row and
`mid` on its middle row: a circle has a narrow top row (radius ~9px on an
18px box), a rounded square has a wide one (radius ~4px), Blueprint is
square. The 5x montage is `checkbox-shapes.png`.

| Style / mode | Filled bbox | Top row | Mid row | Radius | Fill sample |
| --- | --- | --- | --- | --- | --- |
| soft / light | 20×20 | 16 | 19 | ~2px | rgb(50, 131, 249) |
| soft / dark | 20×20 | 14 | 19 | ~3px | rgb(21, 101, 219) |
| blueprint / light | 18×18 | 18 | 16 | ~0px | rgb(194, 242, 60) |
| blueprint / dark | 20×20 | 20 | 18 | ~0px | rgb(212, 248, 74) |
| studio / light | 20×20 | 12 | 16 | ~4px | rgb(59, 59, 59) |
| studio / dark | 20×20 | 10 | 15 | ~5px | rgb(213, 213, 213) |

Tick: 12px `Icon('check', xs)`; checked fill is `--dm-accent` in Soft and
Blueprint and the Studio ink button in Studio (`permission-gate.css:26,96`,
`designme.css:175,575`), with a white/ink tick in all six cases.
