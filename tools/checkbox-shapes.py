#!/usr/bin/env python3
"""Prove the rendered permission-gate checkbox shape from real shots.

Crops the first checked box from the six committed component shots, measures
its top-row width against its middle-row width (a circle has a narrow top row;
a rounded square has a wide one), and writes a labelled 5x montage plus a
markdown measurement table.
"""
from pathlib import Path
from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent.parent
DIR = ROOT / "proof" / "structure" / "permission-gate"
BOX = (548, 385, 572, 409)  # fixed first-checkbox crop in shots/permission-gate
SCALE = 5


def fill(style, theme, px, x, y):
    r, g, b = px[x, y]
    if style == "soft":
        return b > 150 and b - r > 70
    if style == "blueprint":
        return g > 140 and r > 110 and b < 140
    return (r < 70 and g < 70 and b < 70) if theme == "light" else (r > 220 and g > 220 and b > 220)


def measure(style, theme):
    im = Image.open(ROOT / "shots" / "permission-gate" / f"{style}-{theme}.png").convert("RGB")
    px = im.load()
    pts = [(x, y) for y in range(BOX[1], BOX[3]) for x in range(BOX[0], BOX[2])
           if fill(style, theme, px, x, y)]
    xs = [p[0] for p in pts]
    ys = [p[1] for p in pts]
    x0, x1, y0, y1 = min(xs), max(xs), min(ys), max(ys)
    rows = {}
    for x, y in pts:
        rows.setdefault(y, []).append(x)
    top = len(rows[y0])
    mid = len(rows[(y0 + y1) // 2])
    radius = max(0, round((x1 - x0 + 1 - top) / 2))
    return {"bbox": (x1 - x0 + 1, y1 - y0 + 1), "top": top, "mid": mid,
            "radius": radius, "ink": px[x0 + 2, y0 + 2],
            "crop": im.crop((x0 - 3, y0 - 3, x1 + 4, y1 + 4))}


def main():
    rows = []
    panels = []
    for style in ("soft", "blueprint", "studio"):
        for theme in ("light", "dark"):
            m = measure(style, theme)
            rows.append(f"| {style} / {theme} | {m['bbox'][0]}×{m['bbox'][1]} | {m['top']} | {m['mid']} | ~{m['radius']}px | rgb{m['ink']} |")
            panel = m["crop"].resize((m["crop"].width * SCALE, m["crop"].height * SCALE), Image.NEAREST)
            panels.append((f"{style}-{theme}", panel))
    w = max(p.width for _, p in panels) + 20
    h = max(p.height for _, p in panels) + 34
    out = Image.new("RGB", (w * 3, h * 2), "white")
    draw = ImageDraw.Draw(out)
    for i, (label, panel) in enumerate(panels):
        x, y = (i % 3) * w, (i // 3) * h
        draw.text((x + 6, y + 4), label, fill="black")
        out.paste(panel, (x + (w - panel.width) // 2, y + 22))
    out.save(DIR / "checkbox-shapes.png")
    md = [
        "# permission-gate checked-checkbox shape (rendered pixels)",
        "",
        "Measured from `shots/permission-gate/<style>-<theme>.png` at the first",
        "checked box. `top` is the filled-pixel count on the box's first row and",
        "`mid` on its middle row: a circle has a narrow top row (radius ~9px on an",
        "18px box), a rounded square has a wide one (radius ~4px), Blueprint is",
        "square. The 5x montage is `checkbox-shapes.png`.",
        "",
        "| Style / mode | Filled bbox | Top row | Mid row | Radius | Fill sample |",
        "| --- | --- | --- | --- | --- | --- |",
        *rows,
        "",
        "Tick: 12px `Icon('check', xs)`; checked fill is `--dm-accent` in Soft and",
        "Blueprint and the Studio ink button in Studio (`permission-gate.css:26,96`,",
        "`designme.css:175,575`), with a white/ink tick in all six cases.",
        "",
    ]
    (DIR / "checkbox-shape.md").write_text("\n".join(md))
    print("\n".join(rows))


if __name__ == "__main__":
    main()
