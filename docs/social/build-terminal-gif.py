#!/usr/bin/env python3
"""Draw the README's animated terminal (and its still last frame) with Pillow.

The transcript is copied from the CI job that runs the README's Quickstart;
long lines are cut with an ellipsis, nothing is added. Needs Pillow and the
macOS Menlo font (set FONT to use another monospace font).
"""
import os
import pathlib

from PIL import Image, ImageDraw, ImageFont

HERE = pathlib.Path(__file__).resolve().parent
FONT = os.environ.get("FONT", "/System/Library/Fonts/Menlo.ttc")
W, LINE, ROWS, TOP = 1200, 27, 20, 62
H = TOP + ROWS * LINE + 18
BG, BAR, FG, DIM = "#0b0f19", "#151b2b", "#e6e9f0", "#7d879c"
GREEN, BLUE, CYAN, AMBER, VIOLET = "#30d158", "#2997ff", "#64d2ff", "#ff9f0a", "#bf5af2"
NAME, TITLE = "transiva-quickstart", "transiva: the README quickstart, against a simulated vCenter"


def out(text, colour=FG):
    return ("out", text, colour)


def cmd(text):
    return ("cmd", text, FG)


def pause(ms):
    return ("pause", str(ms), None)


SCRIPT = [
    cmd("make build            # binaries land in build/"),
    out("🔨 Building transivad and compat hypervisord...".replace("🔨 ", ""), DIM),
    out("✅ Build complete: build/transivad and build/hypervisord".replace("✅", "✔"), GREEN),
    out("Building transivaexport and compat hyperexport...", DIM),
    out("✔ Build complete: build/transivaexport and build/hyperexport", GREEN),
    cmd("export GOVC_URL=… GOVC_USERNAME=… GOVC_PASSWORD=…"),
    cmd("./build/transivaexport   # pick a VM"),
    out(" SUCCESS  Connected to vsphere successfully!", GREEN),
    out(" SUCCESS  ✓ Found 4 virtual machine(s)", GREEN),
    out("Select a VM to export [type to search]:", DIM),
    out("❯ DC0_C0_RP0_VM0", CYAN),
    out("  DC0_C0_RP0_VM1"),
    out("  DC0_H0_VM0"),
    out("  DC0_H0_VM1"),
    pause(900),
    out(" SELECTED  DC0_C0_RP0_VM0", BLUE),
    out("» Pre-Export Validation", VIOLET),
    out("  Disk Space Check       ✓ PASS   Sufficient disk space: 82.0 GiB available, 10.0 GiB needed", GREEN),
    out("  Permissions Check      ✓ PASS   Output directory is writable", GREEN),
    out("  VM State Check         ⚠ WARN   VM is powered on - export will be crash-consistent …", AMBER),
    out("  Existing Export Check  ✓ PASS   No existing export found", GREEN),
    out("  INFO    Starting OVF export to: ./export-DC0_C0_RP0_VM0", CYAN),
    out("# The simulator cannot export disks, so this recording stops here.", DIM),
    pause(1600),
    cmd('export TRANSIVA_API_KEY="$(openssl rand -hex 24)"'),
    cmd("./build/transivad &"),
    cmd('curl -H "X-API-Key: $TRANSIVA_API_KEY" http://localhost:8080/status'),
    out('{"version":"674363a","uptime":"1.014077155s","total_jobs":0,"running_jobs":0,', FG),
    out(' "completed_jobs":0,"failed_jobs":0,"cancelled_jobs":0,"timestamp":"2026-12-25T15:20:43…"}', FG),
]


def main():
    font = ImageFont.truetype(FONT, 18)
    bold = ImageFont.truetype(FONT, 18, index=1)

    def draw(lines, cursor=False):
        im = Image.new("RGB", (W, H), BG)
        d = ImageDraw.Draw(im)
        d.rectangle([0, 0, W, 44], fill=BAR)
        for i, c in enumerate(("#ff5f57", "#febc2e", "#28c840")):
            d.ellipse([20 + i * 24, 15, 34 + i * 24, 29], fill=c)
        d.text((W / 2, 22), TITLE, font=font, fill=DIM, anchor="mm")
        visible = lines[-ROWS:]
        for i, (text, colour) in enumerate(visible):
            y = TOP + i * LINE
            if text.startswith("$ "):
                d.text((24, y), "$", font=bold, fill=GREEN)
                d.text((46, y), text[2:], font=bold, fill=FG)
            else:
                d.text((24, y), text, font=font, fill=colour)
        if cursor and visible:
            x = 24 + d.textlength(visible[-1][0], font=bold) + 3
            y = TOP + (len(visible) - 1) * LINE
            d.rectangle([x, y + 1, x + 10, y + 21], fill=FG)
        return im

    frames, times, done = [], [], []

    def add(image, ms):
        frames.append(image)
        times.append(ms)

    for kind, text, colour in SCRIPT:
        if kind == "cmd":  # typed
            prefix = "  " if text.startswith("  ") else "$ "
            body = text[2:] if prefix == "  " else text
            for n in range(0, len(body) + 1, 4):
                add(draw(done + [(prefix + body[:n], FG)], cursor=True), 55)
            done.append((prefix + body, FG))
            add(draw(done, cursor=True), 350)
        elif kind == "out":
            done.append((text, colour))
            add(draw(done), 140)
        else:  # pause
            add(draw(done), int(text))
    times[-1] = 5000
    palette = frames[-1].quantize(colors=64)
    small = [f.quantize(palette=palette, dither=Image.Dither.NONE) for f in frames]
    small[0].save(HERE / f"{NAME}.gif", save_all=True, append_images=small[1:], duration=times, loop=0, optimize=True)
    frames[-1].save(HERE / f"{NAME}-still.png", optimize=True)
    for suffix in (".gif", "-still.png"):
        print(NAME + suffix, f"{(HERE / (NAME + suffix)).stat().st_size / 1e6:.2f} MB")


if __name__ == "__main__":
    main()
