#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: warm dark premium dashboard, light-orange accent,
storyboard frame grid as the hero component.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#fdba74"
ACCENT2 = "#fb923c"
INK = (67, 20, 7)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


SHOTS = [
    ("#1 ESTABLISHING", "24mm · static"),
    ("#2 WIDE", "32mm · dolly-in"),
    ("#3 INSERT", "50mm · static"),
    ("#4 TWO-SHOT", "40mm · static"),
    ("#5 OVER-SHOULDER", "50mm · breath"),
    ("#6 MEDIUM", "40mm · slow push"),
    ("#7 TRACKING", "32mm · tracking"),
    ("#8 CLOSE-UP", "85mm · static"),
]


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (23, 17, 11))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(23 + int(14 * y / H), 17 + int(8 * y / H), 11 + int(4 * y / H)))
    d.ellipse([-200, -240, 420, 320], fill=hx(ACCENT2) + (52,))
    d.ellipse([840, 430, 1380, 920], fill=hx(ACCENT) + (40,))
    # top bar
    d.rounded_rectangle([48, 34, 620, 92], 28, fill=(255, 255, 255, 16), outline=hx(ACCENT) + (110,), width=2)
    d.text((74, 49), "ARA 1344 · Classic Cinema Atelier", font=font(25, True), fill=(255, 247, 237))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 928 + i * 74
        d.rounded_rectangle([x, 34, x + 62, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 15, 50), lab, font=font(20, True), fill=INK if i == 0 else (255, 237, 213))
    d.text((52, 116), "Storyboard · noir · golden age · 15 shots", font=font(30, True), fill=(255, 247, 237))
    d.text((52, 156), "Title ideas · schedule · props · risks — feasibility 82/100", font=font(22), fill=hx(ACCENT))
    # storyboard hero grid 4x2
    active = int(t * len(SHOTS)) % len(SHOTS)
    fills = [(255, 237, 213), (253, 186, 116), (251, 146, 60), (255, 247, 237)]
    for i, (title, meta) in enumerate(SHOTS):
        x = 48 + (i % 4) * 282
        y = 205 + (i // 4) * 262
        lift = -8 if i == active else 0
        y += lift
        d.rounded_rectangle([x, y, x + 262, y + 238], 16, fill=(255, 247, 237),
                            outline=hx(ACCENT2) if i == active else (255, 255, 255, 60), width=5 if i == active else 2)
        # sketch area
        d.rounded_rectangle([x + 12, y + 12, x + 250, y + 140], 8, fill=fills[i % 4], outline=INK, width=3)
        # hatch ground
        for k in range(7):
            hx0 = x + 18 + k * 34
            d.line([(hx0, y + 134), (hx0 + 26, y + 104)], fill=INK + (150,), width=3)
        # hero circle / sun, drifts with t on active frame
        cx = x + 131 + (int(18 * math.sin(t * 6.28)) if i == active else 0)
        d.ellipse([cx - 30, y + 38, cx + 30, y + 98], outline=INK, width=4, fill=(255, 247, 237, 190))
        # horizon strokes
        d.line([(x + 18, y + 108), (x + 90, y + 78), (x + 150, y + 100), (x + 244, y + 70)], fill=(154, 52, 18), width=4)
        d.text((x + 14, y + 152), title, font=font(19, True), fill=INK)
        d.text((x + 14, y + 182), meta, font=font(17), fill=(154, 52, 18))
        d.text((x + 14, y + 206), "day %d · %ds" % (1 + i // 3, 35 + i * 6), font=font(16), fill=(120, 70, 40))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.3).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
