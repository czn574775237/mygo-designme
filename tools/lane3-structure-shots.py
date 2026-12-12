#!/usr/bin/env python3
"""Crop the stage-only upstream/native baselines to the component and place
them side by side. Used for structure review (badges, connectors, dividers,
backgrounds, folds and icon vectors), not as a font gate."""
import os
from PIL import Image, ImageDraw

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
STYLES = ["blueprint", "soft", "studio"]
THEMES = ["light", "dark"]
COMPONENTS = ["live-answer", "reasoning-trail", "parallel-agents"]


def component_bbox(path):
    im = Image.open(path).convert("RGB")
    bg = im.getpixel((5, 5))
    x0, y0, x1, y1 = 480, 200, 960, 720
    found = None
    for y in range(y0, y1):
        for x in range(x0, x1):
            r, g, b = im.getpixel((x, y))
            if abs(r - bg[0]) + abs(g - bg[1]) + abs(b - bg[2]) > 14:
                if found is None:
                    found = [x, y, x + 1, y + 1]
                else:
                    found[0] = min(found[0], x)
                    found[1] = min(found[1], y)
                    found[2] = max(found[2], x + 1)
                    found[3] = max(found[3], y + 1)
    if found is None:
        raise RuntimeError("no component pixels in " + path)
    pad = 18
    return im, (max(0, found[0]-pad), max(0, found[1]-pad),
                min(im.width, found[2]+pad), min(im.height, found[3]+pad))


def main():
    for component in COMPONENTS:
        for style in STYLES:
            for theme in THEMES:
                up_path = os.path.join(ROOT, "reference/upstream", component, f"{style}-{theme}.png")
                nat_path = os.path.join(ROOT, "shots", component, f"{style}-{theme}.png")
                up_im, up_box = component_bbox(up_path)
                nat_im, nat_box = component_bbox(nat_path)
                up = up_im.crop(up_box)
                nat = nat_im.crop(nat_box)
                w = max(up.width, nat.width)
                h = max(up.height, nat.height)
                gap, label_h = 24, 24
                canvas = Image.new("RGB", (w * 2 + gap, h + label_h), (255, 255, 255))
                canvas.paste(up, (0, label_h))
                canvas.paste(nat, (w + gap, label_h))
                d = ImageDraw.Draw(canvas)
                d.text((4, 6), "upstream 4af23ba", fill=(0, 0, 0))
                d.text((w + gap + 4, 6), "native mygo", fill=(0, 0, 0))
                out_dir = os.path.join(ROOT, "proof/structure", component)
                os.makedirs(out_dir, exist_ok=True)
                out = os.path.join(out_dir, f"{style}-{theme}.png")
                canvas.save(out)
                print("wrote", os.path.relpath(out, ROOT), f"up={up_box} nat={nat_box}")


if __name__ == "__main__":
    main()
