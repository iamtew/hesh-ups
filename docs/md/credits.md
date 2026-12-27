# Credits

Third-party files checked into this repo. No CDN at runtime.

## Tabler Icons

[Tabler Icons](https://tabler.io/icons) v3.35.0, MIT. Copyright (c) 2020-2025 Paweł Kuna.

Outline subset only (not the full set). Sprite: [vendor/tabler/icons.svg](../vendor/tabler/icons.svg). License: [vendor/tabler/LICENSE](../vendor/tabler/LICENSE). Composer embeds a copy at `cmd/hesh-ups/web/composer/icons.svg`. Triggers loads that same sprite from `/composer/icons.svg`. Tray menu uses 16/32px `.ico` rasters of the same glyphs in `cmd/hesh-ups/icons/` (dark stroke on opaque white; systray draws menu icons without alpha, so transparent pixels become black blocks).

`layers` is not in this pin; overlay/layers chrome uses `stack-2`.

## PixiJS

[PixiJS](https://pixijs.com/) v8.8.1, MIT. Copyright (c) 2013-2023 Mathew Groves, Chad Engler. Vendored at `cmd/hesh-ups/web/shared/vendor/pixi/` (`pixi.min.js`, `LICENSE`) for overlay/composer text-banner effects. No CDN.

## Three.js

[Three.js](https://threejs.org/) r188, MIT. Copyright © 2010-2026 three.js authors. Vendored at `cmd/hesh-ups/web/shared/vendor/three/` (`three.module.js`, `three.core.js`, `LICENSE`) for the spin slot. Overlay and composer load it with `import()` when a spin is painted. No CDN.

## iro.js

[iro.js](https://iro.js.org/) v5.5.2, MPL-2.0. Copyright (c) 2016-2021 James Daniel. Vendored at `cmd/hesh-ups/web/shared/vendor/iro/` (`iro.min.js`, `LICENSE`) for composer Look fill/stroke. No CDN. Overlay does not load it.

## marked

[marked](https://github.com/markedjs/marked) v18.1.2, MIT. [vendor/marked.min.js](../vendor/marked.min.js) powers the Pages viewer.

## Special Elite

[Special Elite](https://github.com/google/fonts/tree/main/apache/specialelite) Regular, Apache 2.0. Copyright (c) 2010 Brian J. Bonislawsky DBA Astigmatic (AOETI). Pages display face (wordmark, landing titles, docs `h1`). Latin subset `.woff2` at [vendor/fonts/special-elite/](../vendor/fonts/special-elite/). License: [vendor/fonts/special-elite/LICENSE.txt](../vendor/fonts/special-elite/LICENSE.txt). No CDN.

## IBM Plex Sans

[IBM Plex Sans](https://github.com/IBM/plex) `@ibm/plex-sans` v2.0.0, SIL OFL 1.1. Copyright © 2017 IBM Corp., with Reserved Font Name "Plex". Pages UI face (body, nav, tables). Regular and SemiBold `.woff2` at [vendor/fonts/ibm-plex-sans/](../vendor/fonts/ibm-plex-sans/). License: [vendor/fonts/ibm-plex-sans/LICENSE.txt](../vendor/fonts/ibm-plex-sans/LICENSE.txt). No CDN.

## Overlay fonts

Vendored at `cmd/hesh-ups/web/shared/fonts/`. Latin + latin-ext `.woff2` (400 / 600 / 700). Loaded from `/shared/fonts.css`. No CDN.

| Face | License | Upstream |
| --- | --- | --- |
| [Inter](https://github.com/rsms/inter) | SIL OFL 1.1 | Copyright (c) 2016 The Inter Project Authors |
| [Oswald](https://github.com/googlefonts/OswaldFont) | SIL OFL 1.1 | Copyright 2016 The Oswald Project Authors |
| [Montserrat](https://github.com/JulietaUla/Montserrat) | SIL OFL 1.1 | Copyright 2011 The Montserrat Project Authors |
| [Rubik](https://github.com/googlefonts/rubik) | SIL OFL 1.1 | Copyright 2015 The Rubik Project Authors |
| [Playfair Display](https://github.com/clauseggers/Playfair) | SIL OFL 1.1 | Copyright 2005 The Playfair Display Project Authors |
| [JetBrains Mono](https://github.com/JetBrains/JetBrainsMono) | SIL OFL 1.1 | Copyright 2020 The JetBrains Mono Project Authors |
| [Outfit](https://github.com/Outfitio/Outfit-Fonts) | SIL OFL 1.1 | Copyright 2021 The Outfit Project Authors |

Each folder has `LICENSE.txt` (OFL). Overlay look `font` ids: `inter`, `oswald`, `montserrat`, `rubik`, `playfair`, `jetbrains`, `outfit`.

## emotes-api

[emotes-api](https://github.com/CrippledByte/emotes-api) by CrippledByte. **Sync emotes** calls `https://emotes.crippled.dev` for Twitch channel and global emotes, then stores the pictures next to the database. The overlay loads those local files. The pictures are not in this repo.

## Hesh Ups

Product code and docs: MIT (`LICENSE` at the repo root).
