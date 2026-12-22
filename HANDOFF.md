# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

A later Clanker has no chat. Each item names files, tests, and the traps. `go test` is the check. Live tray on `http://127.0.0.1:18745` only if health is already up; do not start a second. Product copy in `docs/SPEC.md` and the matching page under `docs/md/` when it ships. Tests that already grep HTML/JS live in `cmd/hesh-ups/api_test.go` (string contains, not a browser). Same style.

Implement in this order:

1. **Slot stay: popup, banner, Duration** — copy and docs for the stay machine that already runs. Later items edit the same spec and Composer/Overlay pages; they keep this stay language.
2. **Canvas and Overlay preview backgrounds** — settings and paint. Leaves `#stage-wrap` alone. Updates the Overlay preview fill lock in `TestOverlayPlaybackLocks`.
3. **Composer plot zoom and off-canvas slots** — plot geometry, clamp, and overlay `#canvas` clip. Moves and clips `#stage-wrap`. Canvas paint comes from the backgrounds item.

## Slot stay: popup, banner, Duration

Decided. Not built.

Runtime already has one stay machine. Operator copy still talks as if blank **Duration** always means a banner. This item writes that machine down once, then makes Composer and the pages say the same thing. Do not change when a slot stops.

A **popup** and a **banner** are the same slot. Same Fire URL `/api/popup/{id}`, same **Stop**, same **Stop all**. How long it stays is **Duration** in **Motion** (`duration_ms`), plus **Playback** (`once` / `loop`) where that kind has it, plus **Linger** on emote. There is no second kind and no banner path. `docs/md/composer.md` **How long it stays** already says that for text, image, gif, video, audio, and groups. Spec **Slot playback and stop** has the real table. `waitEnded` and `sticky := eff == nil && !wait` in `cmd/hesh-ups/slots.go` match that table. Overlay `holdClock` in `cmd/hesh-ups/web/overlay/app.js` matches it too.

Desk words: **popup** for a slot that leaves on its own (clock or natural end). **banner** for a slot that stays until **Stop** or **Stop all**. Spec, Composer Fire status, and the Duration placeholder still say **sticky**. Meat Bag surfaces use **banner**. Internal helpers may keep `sticky`. HTTP stays `/api/popup`. Overlay DOM `slot popup` and `.banner-content` stay.

Three stay modes. Name them in spec. Do not add a fourth.

| Stay | When | Restart |
| --- | --- | --- |
| Timed popup | effective `duration_ms` > 0 (saved slot, or Fire query/JSON `duration_ms`) | Dropped. Timed fires never write `visible`. |
| Until ended | Duration blank or `<= 0`, and `waitEnded` is true | Dropped. Not written to `visible`. |
| Banner until Stop | Duration blank or `<= 0`, and `waitEnded` is false | Restored from `visible` on process start. Overlay snapshot still restores whatever is live in this process. |

`duration_ms` null and `0` are the same: zero is not a timer (`TestDurationZeroIsSticky`). Fire `duration_ms=0` means no wall-clock this time. **Update** ignores `duration_ms` and does not move the timer. Fire again restarts media, text, `seq`, and the timer. It does not toggle off.

**Playback** changes what happens while the slot is up. On video, audio, confetti, smoke, hearts, and emote it also decides whether a natural end exists when Duration is blank. Image and text: Playback is a no-op for stay. Gif: the file loops itself; stay is Duration only. Wash: always `loop`, no Playback control.

Blank Duration by kind, matching `waitEnded` today:

| Kind | Duration set | Duration blank + `once` | Duration blank + `loop` |
| --- | --- | --- | --- |
| text, image | Timed popup | Banner until Stop | Same |
| gif | Timed. File still loops itself | Banner until Stop | Same as once |
| video, audio | Timed. Once: cut if the file is longer, hold last frame / silence if it ends first. Loop: repeat until the clock | Until ended when the file ends | Banner until Stop |
| wash | Timed loop, then clear | Always loop. Banner until Stop | Same |
| confetti, smoke, hearts | Timed spray for that many ms, then clear. Once vs loop does not matter while the clock is on | Until ended after one shot | Banner spray until Stop |
| emote, **Linger** off | Timed spray | Until ended when the pictures are gone | Banner spray until Stop |
| emote, **Linger** on | Timed. Pictures rest, then clear at the clock | Banner. Shot or spray, pictures rest, stays until Stop | Same stay, spray while up |
| group | Group clock stops the whole group | Until last once video/audio member ends, unless any of those members loops | If any once-media member loops, or there is no once-media: banner until Stop |

Group Duration lives on the group, not the members. A new member is `duration_ms` null. **Group** copies the lead slot’s `duration_ms`. Confetti, smoke, hearts, emote, and wash cannot be grouped.

Defaults stay: new top-level slots `DEFAULT_DURATION_MS` (`5000`) so Fire does not stick; wash `duration_ms` null and `playback` `loop`; assigning video, audio, or gif writes that file’s length into Duration (`assignMedia` / `mediaDurationMs`); **Reset** on **Motion** (`resetMotion`) puts file length or 5000. New confetti, smoke, hearts, and emote therefore start as 5-second sprays, not one-shots. Blank Duration is the one-shot on those kinds.

Copy that currently overclaims “blank Duration = banner”:

- Composer inspector placeholder `blank = sticky` on non-particle kinds, and Motion helper “Blank duration stays on until Stop” for text, image, gif, video, audio, and groups (`cmd/hesh-ups/web/composer/app.js`). Particle helpers already tell the one-shot / spray / loop story. Wash helper already says blank stays until Stop.
- Composer Fire status `Fired (sticky — Stop to end)`.
- `docs/md/overview.md` and `docs/md/http.md`: clear Duration and it stays until Stop. True for text. Incomplete for once video, particles, emote, groups.
- `docs/md/overlay.md` **Motion and how long**: video, audio, picture, text, group. Particles, emote, wash, Linger missing.
- `docs/md/triggers.md`: “A banner (blank duration in Composer)” without the kind exceptions.
- Spec Persistence: “sticky slots (no duration)”. Code is no duration **and** not waiting for `ended`.
- Spec intro stop sentence is shorter than **Slot playback and stop**. Hearts loop row omits the sticky/banner word the confetti and smoke rows already use.

**Stay rule**

- Keep `waitEnded`, fire `eff` / `sticky`, duration timers, `ended` + `seq`, overlay `holdClock` / `sendEnded`, and the `visible` table as they are. This item does not change stop behavior.
- Write the three modes and the kind matrix in `docs/SPEC.md` **Slot playback and stop**. Persistence says banners (no duration and not waiting for `ended`) survive restart. Intro stop sentence points at that table instead of listing a subset.
- Composer **Motion** Duration helper follows kind + Playback + Linger: timed, ends with the file or shot, or stays until Stop. Duration stays the number field. Placeholder on banner-capable blank kinds uses **banner**, not sticky. Particle placeholder may keep **one shot**. Fire status uses **banner**.
- Operator pages tell the same matrix. Home is `docs/md/composer.md` **How long it stays**. Then `docs/md/overlay.md`, `docs/md/overview.md`, `docs/md/http.md`, `docs/md/triggers.md`, `docs/md/washes.md`. Keep **There is no extra banner path** and **There is no separate banner URL**.

**Files:** `docs/SPEC.md` (intro stop, Persistence sticky sentence, **Slot playback and stop** matrix, hearts loop banner word). `docs/md/composer.md` (**How long it stays**). `docs/md/overlay.md`, `docs/md/overview.md`, `docs/md/http.md`, `docs/md/triggers.md`, `docs/md/washes.md` (same stay story). `cmd/hesh-ups/web/composer/app.js` (Duration placeholder, Motion helpers, Fire status). When it ships, those spec and page files are the product copy. Not `cmd/hesh-ups/slots.go` `waitEnded` / fire / `visible`. Not overlay `holdClock` / `sendEnded`. Not `/api/popup` paths. Not a new slot field, settings key, or schema bump. Not Triggers chrome beyond the page sentence. Not wash Playback. Not changing `DEFAULT_DURATION_MS` or wash’s blank default.

**Tests:** `go test ./...`. Keep `TestDurationZeroIsSticky`, `TestDurationHoldsEnded`, `TestR6Duration`, `TestR16LoopDuration`, sticky restore checks, and emote once-without-linger is not sticky. New asserts in `cmd/hesh-ups/api_test.go` in the `TestOverlayPlaybackLocks` string-contains style: Composer JS Duration placeholder and Fire status use **banner** (or **one shot** on particles), not `sticky`; Motion helper for video/audio/group no longer says blank Duration always stays until Stop; `docs/md/composer.md` **How long it stays** names the kind exceptions (once video/audio, once particles, emote Linger, group once-media); `docs/SPEC.md` **Slot playback and stop** names the three stay modes. Do not add a browser test.

Rejected. Do not bring these back:

- A Banner or Popup slot kind
- A second Fire or Stop URL for banners
- A Banner checkbox that writes Duration behind the scenes
- Changing when `ended` fires, or restoring timed popups after restart
- Making once video with blank Duration stay until Stop
- Making new particle slots start as one-shots by clearing the 5000 default
- Giving wash a Playback control
- Putting Duration on group members
- Renaming `/api/popup` to a banner path
- A schema bump for stay mode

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

## Composer plot zoom and off-canvas slots

Decided. Not built.

Composer **plot** only. Overlay preview, Overlay, OBS Browser Source, and Triggers stay as they are. Zoom and pan change the desk view. They do not change slot pixels, canvas size, or what Fire draws.

Today `#stage` in `cmd/hesh-ups/web/composer/style.css` is always letterboxed to the pane: `width: min(100%, calc((100vh - 80px) * var(--canvas-w) / var(--canvas-h)))`, `max-height: 90%`, centered in `#stage-wrap`. There is no zoom control and no pan. `pointerToCanvas` in `cmd/hesh-ups/web/composer/app.js` maps the pointer through `#stage.getBoundingClientRect()`. Plot boxes are `%` of `#stage` (`placeBox`). `fitFill` lays the fill out in canvas pixels and sets `fill.style.zoom`. `TestOverlayPlaybackLocks` in `cmd/hesh-ups/api_test.go` forbids `stage.style.transform` and `stage.style.zoom`, and requires `fill.style.zoom`. Overlay `fitCanvas` in `cmd/hesh-ups/web/overlay/app.js` still fits `#canvas` with `canvas.style.zoom`. Keep that split: zoom the plot fill, not `#stage`.

Slots cannot sit outside the canvas today. `clampCanvas` keeps a box inside `0…canvas.w` / `0…canvas.h` and caps `w,h` at the canvas. `clampPoint` keeps a confetti, smoke, or emote Burst point on the canvas. Drag, resize, nudge, and Transform all go through those two. Spec **Canvas** says **Clamp to canvas**. `validSlot` in `cmd/hesh-ups/slots.go` does not clamp `x,y,w,h`. Overlay `html, body` is `overflow: hidden`. `#canvas` has no overflow rule. Overlay preview letterboxes, so a negative `x` can paint into the margin unless `#canvas` clips.

OBS preview: default **Scale to Window** fits the canvas. Sources may sit fully or partly outside. Program clips to the canvas. To see and grab the outside part, leave fit, then Space + wheel zooms and Space + drag pans. OBS 31 put a scale percent on the preview bar; 31.1 added zoom out / zoom in beside it, plus Zoom In, Zoom Out, and Reset Zoom. Fit here is the canvas fitted in the pane, the same default as that Scale to Window. The product word is **Fit**, not Scale to Window. OBS **Fit to screen** (Ctrl+F) resizes a source. That is a different job. Do not reuse that name for this canvas fit.

The backgrounds item leaves `#stage-wrap` alone. This item moves and clips that pane so the plot can zoom, pan, and show pasteboard. Canvas paint still comes from that other item when it ships.

**Fit, zoom, pan**

- Open Composer at **Fit**. The whole canvas sits in `#stage-wrap`, same picture as today. **Fit** on the bar returns there and recenters. A canvas size change (**720p**, **1080p**, **Match OBS**) returns to Fit. Zoom is this window only, not a setting, not saved.
- **100%** is one canvas pixel per CSS pixel. Fit percent is whatever fits, often not 100. Show the live percent.
- Minus steps out, plus steps in, by a constant factor. Keep the canvas reachable. Disable minus / plus at the ends.
- Space + wheel over the plot zooms, like OBS. Space + drag pans. Wheel without Space does not zoom. Space in a field, textarea, or dialog stays with that control. Hold Space over the plot: hand cursor. Leaving Fit is what lets zoom-out show pasteboard around the canvas.
- At Fit, clip the plot to the canvas, same as OBS Scale to Window. Zoomed out, `#stage` may overflow so off-canvas boxes, handles, and names show on the pasteboard. `#stage-wrap` clips to the pane. `#fx-layer` stays the canvas.
- Size `#stage` from the zoom. Pan by offsetting it in `#stage-wrap`. No `stage.style.transform`. No `stage.style.zoom`. `pointerToCanvas`, handles, snap, and drag stay in canvas pixels through the live `#stage` rect. `fitFill` still zooms the fill to the box. `window` `resize` already calls `fitFills`; Fit must follow the pane too.
- Overlay `fitCanvas` stays. Overlay preview does not get this bar.

**Off-canvas slots**

- Drag, resize, nudge, and Transform may put a top-level box fully or partly outside the canvas, including a box larger than the canvas. Min size stays 32×32. Drop the canvas max on `w,h` and the `0…canvas` position clamp in `clampCanvas` and `clampPoint`. Cannons and smoke origins may sit outside too.
- A group may hang off the canvas. Members stay pixels inside the group. Drop the canvas clamp on the member abs box as well.
- Overlay and OBS clip to the canvas rectangle. Put `overflow: hidden` on overlay `#canvas` so Overlay preview letterbox does not show the off-canvas part. Composer Layers still lists the slot. Fire still runs. Stream shows only the on-canvas part.
- Snap still locks to canvas edges, grid, and other slots. `PUT /api/slots/{id}` on pointerup stays. No schema bump.

**Bottom bar**

Composer only, under `[ top bar ] [ layers | canvas | inspector ]`. `#bar-status` stays on the top bar for copy / fire / stop / undo.

Left: canvas size from `state.canvas`, `1920×1080` form. Pointer canvas pixels while the pointer is over the plot (`pointerToCanvas`); blank when it leaves. Right: zoom out, percent, zoom in, **Fit**. No slider. Buttons are Tabler glyphs, same size as the layer tools. Job names are `aria-label` and Hints: **Zoom out**, **Zoom in**, **Fit**. `tabler-plus` is already in `cmd/hesh-ups/web/composer/icons.svg`. `tabler-minus` and a Fit glyph are not. Copy those outline symbols from Tabler Icons v3.35.0 into that sprite and into `docs/vendor/tabler/icons.svg`. Do not draw a new icon. Do not load a CDN. Add the Keys rows and Hints sentences. Space + wheel and Space + drag belong on that list.

**Files:** `cmd/hesh-ups/web/composer/index.html` (bottom bar). `cmd/hesh-ups/web/composer/style.css` (`#stage`, `#stage-wrap`, bottom bar). `cmd/hesh-ups/web/composer/app.js` (`clampCanvas`, `clampPoint`, `pointerToCanvas`, `fitFill`, Hints `HOUSE`, keys). `cmd/hesh-ups/web/composer/icons.svg` and `docs/vendor/tabler/icons.svg` (missing glyphs). `cmd/hesh-ups/web/overlay/style.css` (`#canvas` clip). When it ships: `docs/SPEC.md` (chrome diagram, Canvas clamp, overlay clip), `docs/md/composer.md`, `docs/md/overlay.md`. Not `cmd/hesh-ups/web/triggers/`. Not overlay `fitCanvas`. Not `obs.go` Browser Source size. Not `#bar-status`. Not a settings key.

**Tests:** `go test ./...`. New asserts in `cmd/hesh-ups/api_test.go` in the `TestOverlayPlaybackLocks` string-contains style: Composer HTML has the bottom bar, Zoom out, Zoom in, Fit, canvas size, and pointer readout; no zoom slider; composer JS still has `fill.style.zoom` and still has no `stage.style.transform` or `stage.style.zoom`; `clampCanvas` / `clampPoint` no longer pin to `0…canvas`; overlay `#canvas` is `overflow: hidden`; overlay JS still has `canvas.style.zoom`. PUT a slot at negative `x,y` and read it back. Keep the existing fill-zoom and video locks.

Rejected. Do not bring these back:

- Zoom or pan on Overlay preview, Overlay, or OBS
- A zoom slider
- Wheel zoom without Space
- **Scale to Window** or **Fit to screen** as the button word
- Saving zoom, or a settings key for it
- Moving `#bar-status` onto the bottom bar
- On-air count, or selection Left / Top / Width / Height, on that bar
- CSS `transform` or `zoom` on `#stage`
- Keeping the canvas clamp so a slot cannot hang off
- Hiding an off-canvas slot from Layers or from Fire
- OBS Ctrl+F source Fit to screen
- Triggers getting this bar
- A schema bump for zoom or for negative `x,y`
