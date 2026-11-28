# Credits

Third-party files checked into this repo. No CDN at runtime.

## Tabler Icons

[Tabler Icons](https://tabler.io/icons) v3.35.0, MIT. Copyright (c) 2020-2025 Paweł Kuna.

Outline subset only (not the full set). Sprite: [vendor/tabler/icons.svg](../vendor/tabler/icons.svg). License: [vendor/tabler/LICENSE](../vendor/tabler/LICENSE). Composer embeds a copy at `cmd/hesh-ups/web/composer/icons.svg`. Triggers loads that same sprite from `/composer/icons.svg`. Tray menu uses 16/32px `.ico` rasters of the same glyphs in `cmd/hesh-ups/icons/` (dark stroke on opaque white; systray draws menu icons without alpha, so transparent pixels become black blocks).

`layers` is not in this pin; overlay/layers chrome uses `stack-2`.

## PixiJS

[PixiJS](https://pixijs.com/) v8.8.1, MIT. Copyright (c) 2013-2023 Mathew Groves, Chad Engler. Vendored at `cmd/hesh-ups/web/shared/vendor/pixi/` (`pixi.min.js`, `LICENSE`) for overlay/composer text-banner effects. No CDN.

## marked

[marked](https://github.com/markedjs/marked) v18.1.2, MIT. [vendor/marked.min.js](../vendor/marked.min.js) powers the Pages viewer.

## Special Elite

[Special Elite](https://github.com/google/fonts/tree/main/apache/specialelite) Regular, Apache 2.0. Copyright (c) 2010 Brian J. Bonislawsky DBA Astigmatic (AOETI). Pages display face (wordmark, landing titles, docs `h1`). Latin subset `.woff2` at [vendor/fonts/special-elite/](../vendor/fonts/special-elite/). License: [vendor/fonts/special-elite/LICENSE.txt](../vendor/fonts/special-elite/LICENSE.txt). No CDN.

## IBM Plex Sans

[IBM Plex Sans](https://github.com/IBM/plex) `@ibm/plex-sans` v2.0.0, SIL OFL 1.1. Copyright © 2017 IBM Corp., with Reserved Font Name "Plex". Pages UI face (body, nav, tables). Regular and SemiBold `.woff2` at [vendor/fonts/ibm-plex-sans/](../vendor/fonts/ibm-plex-sans/). License: [vendor/fonts/ibm-plex-sans/LICENSE.txt](../vendor/fonts/ibm-plex-sans/LICENSE.txt). No CDN.

## hesh-ups

Product code and docs: MIT (`LICENSE` at the repo root).
