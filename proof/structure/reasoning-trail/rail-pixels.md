# reasoning-trail rail: pixel evidence

Method: same as the `attachment-tray` divider proof. Load the component-level
crop with PIL, find vertical columns containing a long run of the upstream rail
color (`--dm-rail`), and list the contiguous runs.

```python
from PIL import Image
im = Image.open("proof/structure/reasoning-trail/soft-light.png").convert("RGB")
# panel columns: upstream x 1..462, native x 463..922
# rail color: light (212,212,212), dark (65,65,65)
```

## Before the fix

Native rows had no vertical padding: row pitch was 41px. The CSS `top:25px`
and `bottom:-6px` therefore produced a 22px rail:

- native `soft-light.png`, x=497: y=94–115, 135–156, 176–197 (22px each)
- upstream `soft-light.png`, x=25: y=98–129, 149–180, 200–231 (32px each)

The rail was never clipped or covered: it was present at the correct x with the
correct `--dm-rail` color. The 1px line was short and low-contrast, so it read
as absent at 1:1 review.

## After the fix

`plan()` now gives Soft/Blueprint rows 5px vertical padding, compensating for
mygo's 1px taller text metrics versus upstream's 6px (`.dm-rtr-li`, css:10).
Row pitch becomes 51px and the CSS geometry yields exactly 32px. No token,
color, renderer, or shared file changed; size/color/text/state are untouched.

| Crop | Panel | Rail x | Contiguous rail y-runs | Length | Background |
| --- | --- | --- | --- | --- | --- |
| `soft-light.png` | upstream | 25 | 98–129, 149–180, 200–231 | 32px | (247,247,247) |
| `soft-light.png` | native | 497 | 94–125, 145–176, 196–227 | 32px | (247,247,247) |
| `soft-dark.png` | upstream | 25 | 98–129, 149–180, 200–231 | 32px | (17,17,17) |
| `soft-dark.png` | native | 497 | 94–125, 145–176, 196–227 | 32px | (17,17,17) |

Sample values at the middle of the first rail segment:

- `soft-light.png` upstream (25,113) and native (497,109): `(212,212,212)`
- `soft-dark.png` upstream (25,113) and native (497,109): `(65,65,65)`

The 4px y offset is the crop's component bounding-box padding, not a layout
difference: the native check centers are at y=84/135/186/237 and the upstream
tick centers at y≈89/140/191/242, both on a 51px pitch, and in both panels the
rail starts 9–10px below a check and ends 11–12px before the next one.

Blueprint uses the same geometry with a striped dash (`designme.css:98`); see
`blueprint-light.png` and `blueprint-dark.png`.
