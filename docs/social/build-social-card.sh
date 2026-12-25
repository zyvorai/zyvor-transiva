#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs · https://zyvor.dev
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

# Render the 16:9 LinkedIn / X card with Google Chrome + macOS `sips` (nothing to install).
#   ./docs/social/build-social-card.sh
# Writes docs/social/transiva-social-card.jpg (1600x900).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
[[ -x "$CHROME" ]] || { echo "Google Chrome not found (set CHROME=...)" >&2; exit 1; }

SOCIAL_OUT="${1:-$HERE/transiva-social-card.jpg}"

shot() {  # shot HTML WIDTH HEIGHT OUT FORMAT
  local html="$1" w="$2" h="$3" out="$4" fmt="$5" raw
  raw="$(mktemp "${TMPDIR:-/tmp}/transiva-card.XXXXXX.png")"
  "$CHROME" --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=1 \
    --window-size="${w},${h}" --screenshot="$raw" "file://$html" >/dev/null 2>&1
  if [[ "$fmt" == jpeg ]]; then
    sips -s format jpeg -s formatOptions 92 "$raw" --out "$out" >/dev/null
  else
    sips -s format png "$raw" --out "$out" >/dev/null
  fi
  rm -f "$raw"
  echo "wrote $out ($(sips -g pixelWidth -g pixelHeight "$out" | awk '/pixel/{printf "%s ", $2}')px, $(du -k "$out" | cut -f1) KB)"
}

shot "$HERE/transiva-social-card.html"     1600 900 "$SOCIAL_OUT" jpeg
