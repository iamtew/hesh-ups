# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

A later Clanker has no chat. Each item names files, tests, and the traps. `go test` is the check. Live tray on `http://127.0.0.1:18745` only if health is already up; do not start a second. Product copy in `docs/SPEC.md` and the matching page under `docs/md/` when it ships. Tests that already grep HTML/JS live in `cmd/hesh-ups/api_test.go` (string contains, not a browser). Same style.

## Canvas and Overlay preview backgrounds

Decided. Not built.

Composer **Settings → App** only. Triggers Settings does not show or send these keys. Same split as **Plot name size** and **Solo audio**.

Today the Composer plot `#stage` in `cmd/hesh-ups/web/composer/style.css` is `background: #111`. The letterbox pane `#stage-wrap` is `#1a1a1a`. The text editor `.text-preview` is `#111`. Overlay `html, body` in `cmd/hesh-ups/web/overlay/style.css` is `background: transparent`. Tray and browser add `html.is-preview` and paint `html.is-preview body` with `radial-gradient(ellipse at 50% 42%, #243044 0%, #121820 70%, #0e141c 100%)`. That rule has no `!important`, so OBS injected transparent body CSS still wins. `detectOBS()` in `cmd/hesh-ups/web/overlay/app.js` adds `is-preview` only when the UA is not OBS and the eight-signal score is under 5. Spec and tests call that fill **studio navy**. Operator overlay copy says dim studio backdrop.

Two independent saved picks, same four options. Defaults stay what the desk already paints: canvas **Black** (`#111` on `#stage`), Overlay preview **Studio navy** (that radial-gradient).

**Black** is `#111` on both surfaces. **Studio navy** is the current Overlay preview gradient on both. **Checkerboard big** and **Checkerboard small** are a classic dark grey checkerboard that reads as transparency; big cells vs smaller cells. Same paint on canvas and Overlay preview.

New keys on `defaultSettings` in `cmd/hesh-ups/db.go`: `composer_canvas_bg` default `black`, `overlay_preview_bg` default `studio_navy`. Stored values: `black`, `studio_navy`, `checkerboard_big`, `checkerboard_small`. `GET /api/settings` already walks `defaultSettings`. `setting()` already returns the default when the row is missing, so no schema bump. `PUT /api/settings` in `handleSettings` (`cmd/hesh-ups/http.go`) already skips keys that are not in `defaultSettings`. An unknown value writes the default for that key, same idea as `clampPlotNameSize` on `"nope"`.

**Settings → App**

- Composer **App** gets **Canvas background** and **Overlay preview background**, after **Solo audio**. Each is a `<select>` with **Black**, **Studio navy**, **Checkerboard big**, **Checkerboard small**. **OK** saves (`PUT /api/settings`). **Cancel**, X, Escape, and the backdrop discard.
- `fillSettings` / `settingsPayload` in `cmd/hesh-ups/web/shared/menu.js` send a key only when that control exists, same as `plot-name-size` and `solo-audio`.
- After **OK**, Composer `commitSettings` already calls `heshReload`. Paint `#stage` from `composer_canvas_bg` on load and after that reload.
- An already-open Overlay preview must pick up `overlay_preview_bg` without a reload. `handleSettings` already calls `broadcastConfig()`. Overlay `config` in `configMsgFor` today carries `type`, `canvas`, and `slots`. Put `overlay_preview_bg` on that `config` message. Overlay `app.js` already handles `msg.type === "config"`. Apply the preview fill only while `html.is-preview` is on. OBS stays transparent: keep `detectOBS`, keep the fill under `html.is-preview`, keep no `!important`.
- `#stage-wrap`, `.text-preview`, Triggers chrome, and OBS Browser Source stay as they are.

**Files:** `cmd/hesh-ups/db.go` (`defaultSettings`). `cmd/hesh-ups/http.go` (`handleSettings` clamp, `configMsgFor`). `cmd/hesh-ups/web/composer/index.html` (App selects). `cmd/hesh-ups/web/shared/menu.js` (fill and payload, gated on the element). `cmd/hesh-ups/web/composer/style.css` and `cmd/hesh-ups/web/composer/app.js` (`#stage` paint). `cmd/hesh-ups/web/overlay/style.css` and `cmd/hesh-ups/web/overlay/app.js` (preview fills, still gated by `is-preview`). When it ships: `docs/SPEC.md` (settings table, Settings App, canvas, overlay preview), `docs/md/composer.md`, `docs/md/overlay.md`. Not `cmd/hesh-ups/web/triggers/index.html`. Not `#stage-wrap`. Not `.text-preview`. Not `obs.go` Browser Source CSS.

**Tests:** `go test ./...`. New test in `cmd/hesh-ups/api_test.go` in the `TestPlotNameSize` / `TestSoloAudioParallel` style: defaults `black` and `studio_navy`; PUT each allowed value and read it back; unknown value falls back to that key’s default and does not clobber `token`; Composer HTML has both labels and the four option words; Triggers HTML has neither label nor the select ids; `menu.js` sends each key only when the element exists. Keep `TestOverlayPlaybackLocks`: overlay default still `background: transparent`; preview paint still under `html.is-preview body`; still no `!important`; `is-preview` still only after the OBS score. That test today requires `radial-gradient` under `html.is-preview body`; Studio navy stays that gradient, and the other three fills must also live under the preview gate.

Rejected. Do not bring these back:

- One shared background for canvas and Overlay preview
- A color picker or a free hex
- Triggers Settings showing or sending these keys
- Painting OBS, `#stage-wrap`, or the text editor preview
- Per-overlay or per-collection backgrounds
- A light checkerboard
- Renaming **Studio navy** to a new product word
- `!important` on the preview fill
- A schema bump just to insert the new keys
