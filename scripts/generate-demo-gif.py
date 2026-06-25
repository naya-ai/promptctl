#!/usr/bin/env python3
"""Generate a terminal demo GIF for promptctl."""

import os
import shutil
import subprocess
import tempfile

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BIN = os.path.join(ROOT, "bin", "promptctl")
OUT = os.path.join(ROOT, "docs", "demo.gif")

W, H = 880, 600
MARGIN = 28
LINE_H = 22
FONT_SIZE = 15
HEADER_H = 48
VIEW_TOP = 52
VIEW_BOTTOM = H - 24
HOLD_FRAMES = 10
OUTPUT_LINE_FRAMES = 1

# Palette matched to docs/social-card.png — black + champagne gold
BG = (6, 6, 6)
TITLE = (236, 228, 208)
PROMPT = (196, 168, 124)
CMD = (218, 198, 162)
OUTPUT = (152, 136, 108)
SUCCESS = (210, 184, 138)
RED = (168, 92, 78)       # muted terracotta (−)
GREEN = (188, 172, 118)   # warm gold-green (+)
DIM = (92, 82, 68)


def load_font(size: int):
    for path in (
        "/System/Library/Fonts/Menlo.ttc",
        "/System/Library/Fonts/Supplemental/Courier New.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
    ):
        if os.path.exists(path):
            return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def run(bin_path: str, workdir: str, args, stdin: str = "") -> str:
    proc = subprocess.run(
        [bin_path, *args],
        cwd=workdir,
        input=stdin,
        capture_output=True,
        text=True,
    )
    if proc.returncode != 0:
        raise RuntimeError(f"promptctl {' '.join(args)} failed: {proc.stderr}")
    return proc.stdout.rstrip("\n")


def setup_demo_data(bin_path: str, workdir: str) -> list:
    scenes = []

    def scene(cmd_display: str, args, stdin: str = ""):
        out = run(bin_path, workdir, args, stdin)
        scenes.append({"cmd": cmd_display, "lines": out.splitlines() if out else []})

    scene("promptctl init", ["init"])
    scene(
        'echo "You are a helpful assistant." | promptctl commit system -m "initial"',
        ["commit", "system", "-m", "initial"],
        "You are a helpful assistant.\n",
    )
    scene(
        'echo "You are a helpful assistant. Cite sources." | promptctl commit system -m "added citations"',
        ["commit", "system", "-m", "added citations"],
        "You are a helpful assistant. Cite sources.\n",
    )
    scene("promptctl log system", ["log", "system"])
    scene("promptctl diff system", ["diff", "system"])
    return scenes


def line_color(text: str, is_diff: bool) -> tuple:
    if is_diff:
        if text.startswith("- "):
            return RED
        if text.startswith("+ "):
            return GREEN
        if text.startswith("---") or text.startswith("+++"):
            return DIM
    if text.startswith("✓"):
        return SUCCESS
    return OUTPUT


def layout_content(history, partial_cmd, visible_output_lines, is_diff: bool):
    """Build virtual layout rows and return (rows, content_bottom_y)."""
    rows = []
    y = VIEW_TOP

    for entry in history:
        rows.append(("cmd", y, entry["cmd"]))
        y += LINE_H
        for line in entry["lines"]:
            rows.append(("out", y, line, entry.get("diff", False)))
            y += LINE_H
        y += 8

    if partial_cmd is not None:
        rows.append(("cmd", y, partial_cmd))
        y += LINE_H
        for line in visible_output_lines:
            rows.append(("out", y, line, is_diff))
            y += LINE_H

    return rows, y


def draw_frame(draw, font, history, partial_cmd, visible_output_lines, title, is_diff=False):
    draw.rectangle((0, 0, W, H), fill=BG)
    draw.rectangle((0, 0, W, VIEW_TOP), fill=BG)
    draw.text((MARGIN, 16), title, fill=TITLE, font=font)

    rows, content_bottom = layout_content(
        history, partial_cmd, visible_output_lines, is_diff
    )
    viewport_h = VIEW_BOTTOM - VIEW_TOP
    content_h = content_bottom - VIEW_TOP
    scroll = max(0, content_h - viewport_h)

    for row in rows:
        kind = row[0]
        y = row[1] - scroll
        if y + LINE_H < VIEW_TOP or y > VIEW_BOTTOM:
            continue

        if kind == "cmd":
            text = row[2]
            draw.text((MARGIN, y), "$", fill=PROMPT, font=font)
            draw.text((MARGIN + 18, y), text, fill=CMD, font=font)
        else:
            text = row[2]
            diff = row[3]
            draw.text((MARGIN + 18, y), text, fill=line_color(text, diff), font=font)

    # cursor on active command line
    if partial_cmd is not None and not visible_output_lines:
        for row in rows:
            if row[0] == "cmd" and row[2] == partial_cmd:
                y = row[1] - scroll
                if VIEW_TOP <= y <= VIEW_BOTTOM:
                    cx = MARGIN + 18 + draw.textlength(partial_cmd, font=font)
                    draw.rectangle(
                        (cx + 2, y + 3, cx + 10, y + LINE_H - 5), fill=PROMPT
                    )
                break


def trim_log_lines(lines: list) -> list:
    """Keep header + latest two versions for the demo."""
    if not lines:
        return lines
    out = []
    for line in lines:
        out.append(line)
        if line.startswith("prompt:"):
            continue
        if line.startswith("─"):
            continue
        # stop after we've shown v2 block (roughly 8 lines after header)
        if len(out) >= 10 and line.strip() == "":
            break
    return out[:14]


def build_frames(scenes: list, font) -> list:
    frames = []
    history = []
    title = "promptctl"

    for i, scene in enumerate(scenes):
        cmd = scene["cmd"]
        lines = scene["lines"]
        is_diff = i == len(scenes) - 1

        def render(partial, shown):
            img = Image.new("RGB", (W, H), BG)
            draw = ImageDraw.Draw(img)
            draw_frame(draw, font, history, partial, shown, title, is_diff=is_diff)
            return img

        for n in range(3, len(cmd) + 1, 3):
            frames.append(render(cmd[:n], []))
        if len(cmd) % 3 != 0:
            frames.append(render(cmd, []))

        for _ in range(3):
            frames.append(render(cmd, []))

        shown = []
        for line in lines:
            shown.append(line)
            for _ in range(OUTPUT_LINE_FRAMES):
                frames.append(render(cmd, shown))

        for _ in range(HOLD_FRAMES):
            frames.append(render(cmd, lines))

        history.append({"cmd": cmd, "lines": lines, "diff": is_diff})

    return frames


def main() -> None:
    if not os.path.exists(BIN):
        raise SystemExit(f"Build promptctl first: go build -o {BIN} ./cmd/promptctl/")

    font = load_font(FONT_SIZE)
    workdir = tempfile.mkdtemp(prefix="promptctl-demo-")
    try:
        scenes = setup_demo_data(BIN, workdir)
        for s in scenes:
            if s["cmd"] == "promptctl log system":
                s["lines"] = trim_log_lines(s["lines"])

        frames = build_frames(scenes, font)
        pal_ref = frames[0].quantize(colors=64, method=Image.Quantize.MEDIANCUT)
        quantized = [pal_ref]
        for fr in frames[1:]:
            quantized.append(fr.quantize(palette=pal_ref))

        quantized[0].save(
            OUT,
            save_all=True,
            append_images=quantized[1:],
            duration=100,
            loop=0,
            optimize=True,
        )
        print(f"Wrote {OUT} ({os.path.getsize(OUT) // 1024} KB, {len(frames)} frames)")
    finally:
        shutil.rmtree(workdir, ignore_errors=True)


if __name__ == "__main__":
    main()
