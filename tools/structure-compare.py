#!/usr/bin/env python3
"""Crop upstream/native frames to the component and place them side by side.

Reads the validated stage-only baselines and native shots, crops each to its
component bounds (including panel, badges and button shells), and writes a
labelled comparison per style/theme under proof/structure/.
"""
from pathlib import Path
from PIL import Image, ImageChops, ImageDraw

COMPONENTS = ["approval-queue", "permission-gate", "plan-review"]
STYLES = ["blueprint", "soft", "studio"]
THEMES = ["light", "dark"]
PAD = 12
TOP = 28
BORDER = 16


def component_crop(img: Image.Image) -> Image.Image:
    rgb = img.convert("RGB")
    bg = rgb.getpixel((8, 8))
    diff = ImageChops.difference(rgb, Image.new("RGB", rgb.size, bg)).convert("L")
    mask = diff.point(lambda p: 255 if p > 8 else 0)
    box = mask.getbbox()
    if box is None:
        return rgb
    x0, y0, x1, y1 = box
    x0, y0 = max(0, x0 - PAD), max(0, y0 - PAD)
    x1, y1 = min(rgb.width, x1 + PAD), min(rgb.height, y1 + PAD)
    return rgb.crop((x0, y0, x1, y1))


def compare(name: str, style: str, theme: str) -> None:
    up = component_crop(Image.open(f"reference/upstream/{name}/{style}-{theme}.png"))
    na = component_crop(Image.open(f"shots/{name}/{style}-{theme}.png"))
    w = max(up.width, na.width)
    h = max(up.height, na.height)
    canvas = Image.new("RGB", (2 * w + 3 * BORDER, h + TOP + BORDER), (245, 245, 245))
    canvas.paste(up, (BORDER + (w - up.width) // 2, TOP))
    canvas.paste(na, (2 * BORDER + w + (w - na.width) // 2, TOP))
    d = ImageDraw.Draw(canvas)
    d.text((BORDER, 6), f"{name} / {style}-{theme}   upstream", fill=(20, 20, 20))
    d.text((2 * BORDER + w, 6), "native", fill=(20, 20, 20))
    d.line((BORDER + w + BORDER // 2, TOP - 4, BORDER + w + BORDER // 2, h + TOP + 4), fill=(200, 200, 200))
    out = Path("proof/structure") / name
    out.mkdir(parents=True, exist_ok=True)
    canvas.save(out / f"{style}-{theme}.png")
    print("wrote", out / f"{style}-{theme}.png", f"{up.size}+{na.size}")


if __name__ == "__main__":
    for component in COMPONENTS:
        for style in STYLES:
            for theme in THEMES:
                compare(component, style, theme)
