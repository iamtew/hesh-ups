# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

A later Clanker has no chat. Each item names files, tests, and the traps. `go test` is the check. Live tray on `http://127.0.0.1:18745` only if health is already up; do not start a second. Product copy in `docs/SPEC.md` and the matching page under `docs/md/` when it ships. Tests that already grep HTML/JS live in `cmd/hesh-ups/api_test.go` (string contains, not a browser). Same style.

## Wash slot

New slot kind **wash**. Same word on Add slot, inspector, layers, Triggers, and docs. A wash is a procedural looping picture in the slot box. Free-sized. Fire / Stop / Stop all stay. Overlay stays empty until Fire.

No dedicated background URL. A separate OBS source is a second overlay plus Copy overlay URL.

Packs follow text themes, in a sibling tree so wash names never enter the text **Theme** list. Ship **one** pack now: **Drift**, the commented skeleton. Discovery lists every folder that has `wash.css`, so later washes are new folders only.

Top-level only, like smoke. Default box `80,80` `320×180`. Operator resizes, including to the full canvas.

New wash: pack `drift`, `playback` `loop`, Duration blank (sticky until Stop). Duration still caps if set. Wash is always loop. No Playback row.

Inspector **Wash**: native dropdown of pack names, **Opacity**, **Primary**, **Accent**. No In / Out / Play. Duration stays.

Composer select paints the wash. Fire still owns OBS.

Icon: copy one Tabler Icons v3.35.0 outline glyph into `cmd/hesh-ups/web/composer/icons.svg` (and `docs/vendor/tabler/icons.svg` if Pages uses it). Prefer `ripple` if that pin has it. Do not draw a new icon.

### Pack contract

Shipped: `cmd/hesh-ups/web/shared/washes/<id>/`

Operator: `%APPDATA%\hesh-ups\washes\<id>\` (create on start, same id replaces shipped)

Each folder:

- `wash.css` required. Paints `.popup[data-wash="<id>"]`. Define and use `--primary` and `--accent`.
- `wash.js` optional. `start(panel)` / `stop(panel)`. Register on a wash global, not `SeshThemes`.
- `wash.json` `"name"` is the dropdown label.
- `example.html` is a browser preview. The app does not load it.

Drift: slow sliding gradient, CSS-first, comments like `cmd/hesh-ups/web/shared/themes/base/theme.css`. Fills whatever box it is given. Optional `wash.js` may be empty `start`/`stop` like Base.

Store the pack id in the existing `theme` column. Other kinds keep `plain`. Wash omitted theme becomes `drift`. Unknown wash id is `400`. Do not reuse `GET /api/themes`. No schema bump. `theme` already exists.

### Serve and discover

Copy the theme path. Do not merge folders.

- `cmd/hesh-ups/themes.go`: scan `wash.css`, inject `<!--wash-css-->` / `<!--wash-js-->`, data-dir override for `washes/<id>/wash.css|js|json` only. A new file next to `themes.go` is fine if that file should stay text-theme only.
- `cmd/hesh-ups/http.go`: `MkdirAll` `washes/`, `GET /api/washes`, inject on overlay and composer HTML, extend the `/shared/` data-dir FS.
- Overlay and composer HTML: wash placeholders next to the theme ones. Composer already loads Pixi. Overlay loads Pixi only when a pack needs it, same as themes.

### Slot rules

- `cmd/hesh-ups/slots.go`: allow `media_kind` `wash`; top-level only; `media_url` empty; `waitEnded` false (always loop).
- `cmd/hesh-ups/http.go` PUT: keep wash `theme` as the pack id; empty `media_path`; keep opacity; strip confetti/emote/hearts knobs; keep primary/accent. Today non-text kinds force `theme` to `plain`. Wash must not.
- `cmd/hesh-ups/overlays.go`: reject wash as a group child.
- `cmd/hesh-ups/look.go`: opacity allowed on wash. Today opacity is stripped unless the kind is text, image, gif, or video.

### Pages

- `cmd/hesh-ups/web/composer/index.html`: Add slot row, layer-add icon, hint `A moving field`.
- `cmd/hesh-ups/web/composer/app.js`: `topFx`, kind icon, add defaults (`theme: "drift"`, `playback: "loop"`, `duration_ms: null`), inspector **Wash**, select preview `start`/`stop`, save body. `addSlot` currently sets non-text `theme` to `plain` and duration `5000`. Wash must not inherit that.
- `cmd/hesh-ups/web/overlay/app.js` and `cmd/hesh-ups/web/overlay/index.html`: mount wash panel, `data-wash`, start/stop, Pixi wait if `wash.js` mentions `PIXI`.
- `cmd/hesh-ups/web/triggers/app.js`: kind icon.

### Docs when it ships

`docs/SPEC.md`, `docs/LAYOUT.md`, `docs/md/composer.md`, `docs/md/overlay.md`, new `docs/md/washes.md` plus `docs/docs.js` nav. Copy-your-own steps match `docs/md/themes.md`. LAYOUT currently names only the text-theme data-dir exception; add `washes\`.

### Tests

`go test`, app `Serve` on `127.0.0.1:0`, temp DB, no `httptest`.

- PUT wash, fire, `media_url` empty, show carries pack id.
- Unknown pack `400`. Group child `invalid parent`.
- Drop-in data-dir wash appears on `/api/washes`, CSS served, overlay HTML injects the tags. Mirror `cmd/hesh-ups/themes_test.go`.
- Composer HTML/JS string checks in `cmd/hesh-ups/api_test.go`, same style as smoke.
- Drift CSS contains `--primary` and `--accent`.

### Traps

- Do not put wash folders under `themes/` or inject them as text themes.
- Do not add `/background/` or a second overlay page.
- `userThemeFS` today only allows `theme.css|js|json`. Wash files need their own allow list.
- Kind lists are scattered (`validSlot`, PUT, `mediaURLKind`, overlay `flatMedia`, composer `topFx`, Triggers icons). Grep `emote` and add `wash` in the same pass.
- Live check only if `http://127.0.0.1:18745` health is already up.
