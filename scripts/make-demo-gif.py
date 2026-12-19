#!/usr/bin/env python3
"""Render a short jf9s browse demo GIF."""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

W, H = 960, 420
BG = (8, 12, 20)
FG = (220, 230, 240)
ACCENT = (80, 220, 220)
HINT = (230, 200, 80)
SEL = (20, 70, 80)
MUTED = (120, 140, 160)

frames_spec = [
    ("repos", ["KEY                  TYPE    PKG", "> example-repo-local  LOCAL   Generic", "  artifactory-build-info LOCAL BuildInfo"], "Enter"),
    ("tree", ["NAME         KIND    SIZE", "> readme.txt   file    11 B", "  team         folder  0 B"], "Enter"),
    ("describe", ["KEY            VALUE", "  repo           example-repo-local", "  path           /readme.txt", "  size           11"], "d"),
    ("filter", ["NAME         KIND    SIZE", "> readme.txt   file    11 B", "/readme"], "/"),
]


def font(size):
    for name in ("/System/Library/Fonts/Menlo.ttc", "/Library/Fonts/Courier New.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"):
        p = Path(name)
        if p.exists():
            return ImageFont.truetype(str(p), size)
    return ImageFont.load_default()


def render(title, rows, key):
    img = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(img)
    f = font(18)
    small = font(16)
    d.rectangle((0, 0, W, 36), fill=(12, 24, 36))
    d.text((16, 8), f"jf9s  ctx: local (http://localhost:8082)  user: admin  Artifactory 7.161.26", fill=ACCENT, font=small)
    d.text((16, 48), f"<{key}>  view:{title}", fill=HINT, font=small)
    d.rectangle((12, 80, W - 12, H - 40), outline=(40, 80, 120))
    y = 96
    for i, row in enumerate(rows):
        if i == 1:
            d.rectangle((16, y - 4, W - 16, y + 22), fill=SEL)
        d.text((24, y), row, fill=FG, font=f)
        y += 28
    d.text((16, H - 28), f"<repos> > {title}     ↻ 30s", fill=MUTED, font=small)
    return img


def main():
    out = Path("docs/demo.gif")
    out.parent.mkdir(parents=True, exist_ok=True)
    frames = []
    for title, rows, key in frames_spec:
        img = render(title, rows, key)
        frames.extend([img] * 8)
    frames[0].save(out, save_all=True, append_images=frames[1:], duration=120, loop=0)
    print(out)


if __name__ == "__main__":
    main()
