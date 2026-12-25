#!/usr/bin/env python3
# Copyright 2026 Zyvor AI Labs · https://zyvor.dev
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
"""Render transiva-hero-motion.html to the looping README banner and its still.

Needs Google Chrome or Chromium (set CHROME) and ffmpeg.
"""
import concurrent.futures as cf
import os
import pathlib
import subprocess
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
PAGE = HERE / "transiva-hero-motion.html"
CHROME = os.environ.get("CHROME", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
FRAMES, FPS = 72, 12


def shot(work, name, p, scale=1):
    subprocess.run([CHROME, "--headless=new", "--disable-gpu", "--hide-scrollbars",
                    f"--force-device-scale-factor={scale}", f"--user-data-dir={work}/profile-{name}",
                    "--window-size=1200,630", "--virtual-time-budget=800",
                    f"--screenshot={work}/{name}.png", f"{PAGE.as_uri()}#{p:.6f}"],
                   capture_output=True, timeout=120, check=True)


def ffmpeg(*args):
    subprocess.run(["ffmpeg", "-y", "-loglevel", "error", *args], check=True)


with tempfile.TemporaryDirectory() as work:
    with cf.ThreadPoolExecutor(4) as pool:
        list(pool.map(lambda i: shot(work, f"f{i:03d}", i / FRAMES), range(FRAMES)))
    shot(work, "still", 0.86, scale=2)
    ffmpeg("-framerate", str(FPS), "-i", f"{work}/f%03d.png", "-vf",
           "scale=960:-1:flags=lanczos,split[a][b];[a]palettegen=max_colors=160:stats_mode=full[p];"
           "[b][p]paletteuse=dither=bayer:bayer_scale=5:diff_mode=rectangle",
           "-loop", "0", str(HERE / "transiva-hero.gif"))
    ffmpeg("-i", f"{work}/still.png", "-q:v", "3", str(HERE / "transiva-hero-still.jpg"))
for name in ("transiva-hero.gif", "transiva-hero-still.jpg"):
    print(name, f"{(HERE / name).stat().st_size / 1e6:.2f} MB")
