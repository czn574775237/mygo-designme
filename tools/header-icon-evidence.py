#!/usr/bin/env python3
"""Evidence for the license-driven permission-gate header glyph substitution.

Finds the 32px header tile in the frozen upstream frame and in the native shot
for each style/mode, pairs 44px crops, and counts glyph ink inside a 16px box
so size and visual weight can be checked against the excluded brand mark.
"""
from pathlib import Path
from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent.parent
DIR = ROOT / "proof" / "structure" / "permission-gate"
CHIP = {
    ("soft", "light"): (243, 243, 243),
    ("soft", "dark"): (48, 48, 48),
    ("blueprint", "light"): (241, 241, 237),
    ("blueprint", "dark"): (48, 48, 48),
    ("studio", "light"): (243, 243, 243),
    ("studio", "dark"): (31, 31, 31),
}
WIN = 32


def tile_center(px, expected):
    best, bx, by = -1, 0, 0
    for y in range(270, 470):
        for x in range(490, 590):
            n = 0
            for yy in range(y, y + WIN, 2):
                for xx in range(x, x + WIN, 2):
                    if px[xx, yy] == expected:
                        n += 1
            if n > best:
                best, bx, by = n, x, y
    return bx + WIN // 2, by + WIN // 2


def ink(px, cx, cy, expected, dark_tile):
    n = 0
    for y in range(cy - 8, cy + 8):
        for x in range(cx - 8, cx + 8):
            p = px[x, y]
            if dark_tile and p[0] > expected[0] + 30:
                n += 1
            elif not dark_tile and p[0] < expected[0] - 30:
                n += 1
    return n


def main():
    panels, rows = [], []
    for style in ("soft", "blueprint", "studio"):
        for theme in ("light", "dark"):
            expected = CHIP[(style, theme)]
            dark = expected[0] < 100
            imgs = []
            for label, base in (("upstream", "reference/upstream/permission-gate"),
                                ("native", "shots/permission-gate")):
                im = Image.open(ROOT / base / f"{style}-{theme}.png").convert("RGB")
                cx, cy = tile_center(im.load(), expected)
                imgs.append((label, im, (cx, cy)))
            iu = ink(imgs[0][1].load(), *imgs[0][2], expected, dark)
            inn = ink(imgs[1][1].load(), *imgs[1][2], expected, dark)
            rows.append(f"| {style} / {theme} | 14px filled brand mark | 14px neutral frame | {iu} px | {inn} px |")
            for label, im, (cx, cy) in imgs:
                box = (cx - 22, cy - 22, cx + 22, cy + 22)
                panels.append((f"{style}-{theme} · {label}", im.crop(box).resize((176, 176), Image.NEAREST)))
    w, h = 196, 206
    out = Image.new("RGB", (w * 4, h * 3), "white")
    draw = ImageDraw.Draw(out)
    for i, (label, panel) in enumerate(panels):
        x, y = (i % 4) * w, (i // 4) * h
        draw.text((x + 5, y + 4), label, fill="black")
        out.paste(panel, (x + 10, y + 22))
    out.save(DIR / "header-icon-evidence.png")
    md = [
        "# permission-gate header icon — license-driven deviation",
        "",
        "Upstream's demo passes `Icon name=\"figma\"` at its default 14px size",
        "(`components/permission-gate.html:319`, `icons.tsx:91,131`). MIT covers",
        "the source code, not the trademark, so the native header uses a neutral",
        "14px frame glyph in the same 32px tile; its 0.8px stroke was chosen to",
        "match the filled mark's ~70px ink inside a 16px box, not to copy its",
        "shape. Ink is counted inside that box around each glyph centre; the",
        "Figma word in the title/subtitle is unchanged.",
        "",
        "| Style / mode | Upstream | Native | Upstream ink | Native ink |",
        "| --- | --- | --- | --- | --- |",
        *rows,
        "",
        "Crops are paired upstream/native from the frozen reference and native",
        "shots; see `header-icon-evidence.png`.",
        "",
    ]
    (DIR / "header-icon-evidence.md").write_text("\n".join(md))
    print("\n".join(rows))


if __name__ == "__main__":
    main()
