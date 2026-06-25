#!/usr/bin/env python3
"""Generate animated social card GIF for promptctl."""

import os
import random

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SRC = os.path.join(ROOT, "docs", "social-card.png")
OUT = os.path.join(ROOT, "docs", "social-card.gif")

W, H = 800, 400  # scaled for reasonable GIF size
FRAMES = 16
DURATION = 110

random.seed(42)


def load_font(size: int):
    for path in (
        "/System/Library/Fonts/Menlo.ttc",
        "/System/Library/Fonts/Supplemental/Courier New.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
    ):
        if os.path.exists(path):
            return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def main() -> None:
    base = Image.open(SRC).convert("RGBA").resize((W, H), Image.Resampling.LANCZOS)

    streams = []
    for _ in range(28):
        streams.append(
            {
                "x": random.randint(int(W * 0.35), W - 20),
                "y_start": random.randint(-300, H),
                "chars": [random.choice("01") for _ in range(random.randint(10, 22))],
                "speed": random.uniform(2.5, 6.0),
                "alpha": random.randint(40, 130),
            }
        )

    font = load_font(10)
    frames_rgb = []

    for f in range(FRAMES):
        overlay = Image.new("RGBA", (W, H), (0, 0, 0, 0))
        draw = ImageDraw.Draw(overlay)
        gold = (196, 168, 124)

        for s in streams:
            y0 = (s["y_start"] + f * s["speed"]) % (H + 180) - 90
            for i, ch in enumerate(s["chars"]):
                y = int(y0 + i * 13)
                if 0 <= y < H:
                    draw.text(
                        (s["x"], y),
                        ch,
                        fill=(*gold, s["alpha"]),
                        font=font,
                    )

        frame = Image.alpha_composite(base, overlay).convert("RGB")
        frames_rgb.append(frame)

    palette_ref = frames_rgb[0].quantize(colors=64, method=Image.Quantize.MEDIANCUT)
    quantized = [palette_ref]
    for frame in frames_rgb[1:]:
        quantized.append(frame.quantize(palette=palette_ref))

    quantized[0].save(
        OUT,
        save_all=True,
        append_images=quantized[1:],
        duration=DURATION,
        loop=0,
        optimize=True,
    )

    size_kb = os.path.getsize(OUT) // 1024
    print(f"Wrote {OUT} ({size_kb} KB, {FRAMES} frames)")


if __name__ == "__main__":
    main()
