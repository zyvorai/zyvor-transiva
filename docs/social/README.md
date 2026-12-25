# Social assets

Transiva's social images.

| File | What it is |
|---|---|
| `transiva-social-preview.html` / `.png` | 1280×640: website social card and GitHub Social preview |
| `transiva-banner.html` / `-light.png` / `-dark.png` | README banner, light and dark |
| `transiva-hero-dark.html` / `.jpg` | 2400×1260 dark illustration |
| `transiva-social-card.html` / `.jpg` | 1600×900 (16:9) LinkedIn / X card (five-step story) |
| `zyvor-mark-blue.svg` | the Zyvor "Z" mark in blue, used by the cards (`zyvor-logo.svg` is the original orange brand file) |

## Rebuild

```bash
./docs/social/build-banner.sh           # README banner
./docs/social/build-social-preview.sh   # social preview
./docs/social/build-social-card.sh      # LinkedIn / X card
./docs/social/build-hero-dark.sh        # dark illustration
```

Needs Google Chrome; the last two also need macOS `sips` (override the browser with `CHROME=/path/to/chrome`).

## GitHub Social preview

GitHub's repository Social preview can't be set through the API. Upload
`docs/social/transiva-social-preview.png` by hand in the repository's **Settings → General → Social preview**.

Copy follows the project README (scope: two sources, full exports, no CBT).
