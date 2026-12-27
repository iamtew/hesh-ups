# hesh-ups — Hesh Ups, the heshest popups

Dynamic popup overlay for OBS. One operator, one Windows box, localhost.

This document **is** the product. Seed the Go repo from it and ship that. Do not invent a second app (Twitch parser, TTS, StreamElements clone). Do not leave “v1 later” holes in this file.

The operator is a **Meat Bag**. Clankers test and develop. The product is a normal Windows tray app on one box next to OBS: Start Menu, shortcut, tray, Exit, `%APPDATA%`, localhost HTTP. Use the established pattern for that class. Do not invent a Clanker-shaped lifecycle, UI, or process model (`just run`, `go run`, `HESH_UPS_*`, extra ports, a console the app needs to stay alive). Unexpected behavior for a Meat Bag who never opens a terminal is a bug.

## Goal

A systray Go app that:

- Serves a transparent overlay page for an OBS Browser Source.
- Lets the operator place **named slots** on a canvas (composer in WebView).
- Each slot is **one kind**: text, image, spin, gif, video, audio, confetti, smoke, hearts, emote, wash, or a **group** of those. Fire fills `{placeholders}` on text from the trigger query/JSON. An emote slot sprays Twitch pictures from the local cache. The fire URL does not pick which emote. A wash slot paints a looping field in its box. A spin slot turns a picture into a thick silhouette block.
- Fires and stops those slots over HTTP (Streamer.bot **Fetch URL**, Clanker tests, **Copy fire URL** fallback).
- Pushes show/stop to the overlay over **WebSocket**.
- Talks to **obs-websocket v5**: connect, status, reconnect, create/update one Browser Source per overlay on chosen scenes, Match OBS canvas. Optional — the Meat Bag can add Browser Sources by hand. A Hesh collection may lock to one OBS scene collection; the helper does not write when OBS is on a different set.

A slot stops on explicit **Stop**, on `duration_ms` (max wall-clock), or as **Slot playback and stop** describes.

## Jobs

hesh-ups is a **named, laid-out overlay**. **Streamer.bot is the brain.** HTTP is how Streamer.bot **Fetch URL** (and Clanker tests) prove Fire/Stop. **Copy fire URL** is the supported fallback (Stream Deck, Mix It Up, a handmade Fetch URL), not the first job.

| Who | Job |
| --- | --- |
| Operator | Lay out a 1080 (or custom) overlay once in the composer **plot**: drag boxes, pick a **type**, pick files or write a text template and theme, group media with text in a container, set play-once or loop, optional max duration. Boxes are outlines until selected (**preview**, sample fill) or fired (**program**, olive live mark). Each selected slot shows its label above the box. |
| Operator | Open tray **Triggers** for **Streamer.bot import** (general pack or this slot, then Copy or Save), fire/stop every top-level slot, and **Copy fire URL** as fallback. Group members are not fireable. |
| Operator | Open tray **Overlay preview** to see program (empty until fire). OBS stays transparent; the tray/browser window uses **Overlay preview background** (default **Studio navy**) so the popup is visible. |
| Operator | Fire a slot from the composer (same URL as production), including sample `{user}` text. |
| Operator | Add one transparent Browser Source per overlay, named `Hesh Ups · {overlay}` (Composer **Create / update Browser Source**, or by hand in OBS) and be done. Audio is routed into OBS (`reroute_audio`). Optional: **Match OBS** so the plot uses OBS canvas pixels; pick which scenes get the sources and **Front** / **Back** on the stack. First **Create / update** locks this collection to the live OBS scene collection. |
| Viewer | When Streamer.bot fires it, that slot (or group) **appears on stream** at its position. |
| Viewer | Play-once: the clip/sound runs **once**. Loop: it **repeats until stop or max duration**. |
| Viewer | Spam the same URL: the slot **restarts** (no stacked copies of one slot). Other slots can show at the same time. |
| Operator | **Stop** a slot or **Stop all** when the bit is over. |
| Operator | **Update** a slot that is already on air: new `{placeholders}` / `media` / `volume` in the same box, no entrance, no timer restart. Off air → 409; use Fire. |

Not a job: parse Twitch, TTS, goals, chat boxes. Those stay in the brain.

## Out of product (different apps)

- Linux / macOS.
- Twitch, Stream Deck, or Streamer.bot **plugins**. Generated Streamer.bot **Import** (string / `.sb` file) is the operator path. **Copy fire URL** is the fallback. Do not write Streamer.bot’s `data` folder. Do not emit C# sub-actions.
- Parsing chat, TTS, donations, goals, chat boxes.
- Driving OBS Media Sources (sound/video play in the HTML overlay).
- OBS hotkeys / vendor requests to fire popups.
- Switching OBS scenes (Streamer.bot already does that).
- Auto show/hide of the overlay Browser Source when a popup fires.
- Multi-user, cloud, HTML skins on disk, macros (Streamer.bot can sequence URLs).

## Surfaces

| Surface | What |
| --- | --- |
| Systray | Exit; **Composer**, **Triggers**, and **Overlay preview** each open that WebView; OBS connected/disconnected. Menu items use vendored Tabler icons (`.ico`). |
| Overlay page | `GET /overlay/` — SPA, 100% canvas, **embedded in the exe**. That URL is the active collection’s first overlay. Each other overlay is `GET /overlay/{id}/`. Transparent in OBS; **Overlay preview background** in tray/browser preview (default **Studio navy**). |
| Composer | `GET /composer/` — plot stage + OBS. Same embed. |
| Triggers | `GET /triggers/` — **Streamer.bot import** (panel: general pack or this slot), fire/stop list of top-level slots, **Copy fire URL** fallback. Same embed. `/board/` 301s here. |
| HTTP API | Fire/stop, state, health, OBS source helper. Bind `127.0.0.1` by default. **Allow other PCs on this network** listens so another PC can load the overlay. |
| Overlay WebSocket | `GET /ws` (upgrade) — server pushes events to overlay clients. `?overlay={id}` pins one overlay. No query follows `/overlay/` (the first overlay of the collection that is on). |
| obs-websocket client | JSON to local OBS. |

A tray click is **Open window** (WebView). **Open in browser** is in the Composer and Triggers file menu and uses the system browser on the same URLs. Every WebView is created with `--autoplay-policy=no-user-gesture-required` (`WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS`), the same policy OBS Browser Source uses.

## Where work runs

The Go server is the product. Composer, Triggers, and Overlay are the desk: they paint and take input. They do not own a second copy of a rule.

A rule that must match for Streamer.bot, the overlay, and both windows lives in Go. The page reads the result (`/api/state`, fire, save, Streamer.bot import). That includes slot checks, template fill, YouTube classification, durations, trigger URLs, and Import payloads.

A page keeps what only a browser can do: drag and snap, measured text fit and ticker, theme pixels, video and audio playback and ended, telling OBS Browser Source from a tray preview, clipboard.

Typing that previews a server rule may mirror it until save. The composer slug while a label is typed matches `slotSlug`; the server still rejects a bad id on save. The text modal’s sample fill (`Ada`, the key name, or `GET /api/youtube`) is a preview of an unsaved draft.

Do not add a round trip that only moves pixels.

## Defaults

| Thing | Value |
| --- | --- |
| Bind | `127.0.0.1`. **Allow other PCs on this network** writes `0.0.0.0` and applies on the next start |
| Port | `18745` |
| Canvas | `1920x1080` |
| Token | empty = off |
| DB | `%APPDATA%\hesh-ups\hesh-ups.sqlite` |
| DB override | env `HESH_UPS_DB` (tests: temp file). `just run` sets it to `%LOCALAPPDATA%\hesh-ups-dev\hesh-ups.sqlite` |
| Assets dir | next to the DB file, folder `media/` |
| Themes dir | next to the DB file, folder `themes/` (created on start) |
| Washes dir | next to the DB file, folder `washes/` (created on start) |
| Emotes dir | next to the DB file, folder `emotes/` (created on start). `manifest.json` plus `channel\` and `global\` pictures. Not in git. Overlay loads `GET /emotes/...` only |
| Overlay URL | `http://127.0.0.1:{port}/overlay/` is the first overlay. Others are `http://127.0.0.1:{port}/overlay/{id}/` |
| OBS ws | `127.0.0.1:4455`, password from settings |
| Browser source name | `Hesh Ups · {overlay label}` |
| Animations | CSS fade, slide, scale, or pop. In and Out are separate. Time is 0–2000ms (default 200). Slide From / To is an edge (default bottom, 24px) |
| Driver | `database/sql` + `modernc.org/sqlite` (no gcc) |
| SQLite | WAL on; schema version in `settings` |

### Stack (pinned)

Stdlib `net/http`, `database/sql`, `embed`. No ORM. No extra HTTP framework. No npm in `web/`.

| Job | Module |
| --- | --- |
| SQLite | `modernc.org/sqlite` |
| Overlay + OBS WebSocket | `github.com/coder/websocket` (OBS talks JSON on that conn; no obs-websocket helper lib) |
| Systray | `github.com/getlantern/systray` |
| Composer/preview window | `github.com/jchv/go-webview2` (WebView2 on Windows, no gcc) |

Just for build/test. Do not add a second WS lib or a Wails/Fyne shell.

HTTP server and OBS client run on goroutines. **`systray.Run` is `main()`.** The tray click loop must not wait on WebView `Run()` (spawn a goroutine per window, `runtime.LockOSThread`). Several surfaces may be open at once; each Open window uses its own WebView2 user-data folder under the data dir (`wv-composer`, `wv-triggers`, `wv-overlay`). A second Open window for the same surface is a no-op. If WebView2 is missing: a native error dialog, then exit. Do not hang.

The **shipped** exe (Start Menu, zip, MSI, Run at login) is a Windows GUI process (`-H windowsgui`). It MUST run from the tray with no console. Closing a terminal MUST NOT quit it. `just run` MAY attach a console for Clankers; that is not the product.

Log: append `%APPDATA%\hesh-ups\hesh-ups.log` (or next to `HESH_UPS_DB`). Rotate at 2 MiB, keep one `.log.1`. Stderr still gets bind failures when a console already exists (Clanker `just run`). Do not create a console so stderr has somewhere to go.

---

## Errors

Every error JSON is:

```json
{"error": "unknown_slot", "message": "unknown slot"}
```

| `error` | HTTP |
| --- | --- |
| `unknown_slot` | 404 |
| `unknown_collection` / `unknown_overlay` | 404 |
| `invalid_slot` / `reserved_id` / `empty_slot` / `bad_media` / `too_large` | 400 |
| `invalid_collection` / `invalid_overlay` | 400 |
| `collection_changed` | 409 |
| `obs_scene_collection` | 409 |
| `unauthorized` | 401 |
| `input_wrong_kind` | 409 |
| `not_visible` | 409 |
| `obs_disconnected` / `no_scenes` | 503 |
| `empty_attach` | 400 |
| `port_busy` | process exits 1 (no HTTP) |

---

## Persistence (SQLite)

One file. Media stays on disk; DB stores paths. Composer save is SQL upserts. Server reads SQLite; there is no “reload JSON”.

Visible slot state is process memory **and** a small `visible` table so **banners** (no duration and not waiting for `ended`) survive process restart. Overlay reconnects still get a WebSocket snapshot. Timed popups and slots that wait for `ended` are not restored.

### Schema version

`settings` key `schema_version` = `9`. Empty file: create tables and write defaults. On open: if version lower, migrate; if higher, refuse to start. Schema 2 adds `parent_id` and `theme`, and rewrites `media_kind=none` → `text`. Schema 3 adds `look` (JSON type/motion knobs). Schema 4 adds `youtube` (URL or id for text slots). Schema 5 adds `collections` and rebuilds `slots` so the primary key is `(collection_id, id)`. Existing rows become the collection **Main** (`id` `main`), which is active. Schema 6 adds `overlays` and `placements`. Each collection gains an overlay **Main** (id is the collection id). Slot boxes move onto placements. The slot row keeps the shared content. Schema 7 adds `collections.obs_scene_collection` (empty = unlocked). Schema 8 adds `placements.locked` (default unlocked). Schema 9 adds `sb_bindings`.

### `settings` (kv)

```sql
CREATE TABLE settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
```

Keys:

| key | meaning |
| --- | --- |
| `schema_version` | integer as text |
| `active_collection` | id of the collection that is on. One at a time. `PUT /api/settings` does not change it; activate does |
| `bind` | default `127.0.0.1`. `0.0.0.0` when **Allow other PCs on this network** is on. Empty token cannot turn that on |
| `port` | default `18745` |
| `token` | shared secret; empty = off |
| `canvas_w` / `canvas_h` | pixels of the active collection’s first overlay. A write with no `overlay_id` updates that overlay. `overlay_id` writes that overlay instead. Switch copies the first overlay back into these keys. Empty, not an integer, or `<= 0` does not write |
| `obs_host` / `obs_port` / `obs_password` | obs-websocket v5 |
| `sb_host` / `sb_port` / `sb_password` | Streamer.bot WebSocket. Defaults `127.0.0.1`, `8080`, empty password |
| `sb_platforms` | JSON of the six switches `twitch` `youtube` `kick` `tips` `hardware` `other`, each `"1"` or `"0"`. Empty means not saved: Twitch, YouTube, and Kick on, the other three off, and that default is not written. A `PUT` that omits the key does not write it. **OK** always sends all six |
| `obs_browser_source` | leftover; writes use `Hesh Ups · {overlay label}` |
| `obs_attach_scenes` | JSON array of scene names; empty string = all scenes |
| `obs_stack` | `front` (default) or `back` |
| `composer_grid` | comma list `thirds,fifths,center,safe` or `off` |
| `composer_snap` | `1` / `0` |
| `composer_name_size` | plot name size in px. Default `10`. Clamped to 8–24 |
| `solo_audio` | `1` / `0` — **Solo audio**. Default `0`. Composer **App** only. Triggers **OK** does not send it |
| `composer_canvas_bg` | **Canvas background**. `black` (default), `studio_navy`, `checkerboard_big`, `checkerboard_small`. Composer **App** only. Unknown writes `black` |
| `overlay_preview_bg` | **Overlay preview background**. Same four values. Default `studio_navy`. Composer **App** only. Unknown writes `studio_navy`. Overlay `config` carries it |
| `overlay_preview_mute` | `1` / `0` — **Mute preview audio**. Default `0`. Composer **App** only. Triggers **OK** does not send it. Overlay `config` carries it |
| `autostart` | `1` / `0` — HKCU Run `hesh-ups` → exe path |
| `open_composer` | `1` / `0` — tray start opens Composer; default `1` |
| `open_triggers` | `1` / `0` — tray start opens Triggers; default `0` |
| `open_overlay` | `1` / `0` — tray start opens Overlay preview; default `0` |
| `emote_channel` | Twitch login for **Sync emotes**. Empty until set. Not a hardcoded name |
| `emote_channel_on` | `1` / `0` — include that channel’s Twitch emotes. Default `1` |
| `emote_global_on` | `1` / `0` — include Twitch global emotes. Default `1` |
| `emote_animated` | `1` / `0` — include animated emotes. Default `1` |

`obs_password` and `token` are stored in this file in the clear. Localhost operator box; do not copy the DB around.

### `collections`

One saved popup set. The active collection is the only set Composer, Triggers, and fire see. Media files, themes, the token, and the OBS connection stay global. A collection holds one or more overlays. Each overlay is its own canvas and its own browser-source URL, so OBS can stack them. `/overlay/` is always the first overlay of the collection that is on. `GET /overlay/{id}/` is that overlay, and it stays blank unless its collection is the one on air.

```sql
CREATE TABLE collections (
  id                    TEXT PRIMARY KEY, -- [a-z0-9-]+, slug of the label
  label                 TEXT NOT NULL,
  canvas_w              INTEGER NOT NULL,
  canvas_h              INTEGER NOT NULL,
  obs_scene_collection  TEXT NOT NULL DEFAULT '' -- OBS scene collection name; empty = unlocked
);
```

New and duplicate do not activate. A new collection starts with an empty overlay **Main**. Activate runs Stop all, then `/overlay/` follows that collection’s first overlay. Delete is refused for the active collection and for the last one. Delete removes that collection’s overlays, placements, and slots, and leaves media files. The same slot id may exist in two collections. `/api/popup/{id}` hits the active one. A slot is shared inside one collection: text, file, theme, motion, and duration are the slot. Left, Top, size, the eye, **Lock**, and group membership are the placement on one overlay. **Lock** is that box only. **Also on** another overlay is not locked there. Stack order is the layer list (front = high `z`). Fire shows the slot on every overlay in the active collection that has an enabled top-level place for it. A slot that is only a group member still 404s. Top-level on one overlay and grouped on another: the slot fire shows the top-level place only.

### `slots`

```sql
CREATE TABLE slots (
  collection_id TEXT NOT NULL,    -- active collection is the only one reads and writes see
  id            TEXT NOT NULL,    -- URL slug, [a-z0-9-]+, unique inside the collection
  label         TEXT NOT NULL,
  x             INTEGER NOT NULL,
  y             INTEGER NOT NULL,
  w             INTEGER NOT NULL,
  h             INTEGER NOT NULL,
  z             INTEGER NOT NULL DEFAULT 0,
  media_kind    TEXT NOT NULL,    -- text | image | gif | video | audio | confetti | smoke | hearts | emote | wash | spin | group
  media_path    TEXT NOT NULL DEFAULT '', -- relative to media/; empty for text/group
  text_template TEXT NOT NULL DEFAULT '', -- `{name}` placeholders; text kind only
  playback      TEXT NOT NULL DEFAULT 'once', -- once | loop
  duration_ms   INTEGER,          -- NULL = no wall-clock cap (see playback); lives on the fireable slot (group, not children)
  volume        INTEGER NOT NULL DEFAULT 100, -- 0–100, video/audio element
  enabled       INTEGER NOT NULL DEFAULT 1, -- 0 = layer eye off; fire is 404
  css_class     TEXT,             -- leftover column; API ignores it
  parent_id     TEXT NOT NULL DEFAULT '', -- child of a group; empty = top-level
  theme         TEXT NOT NULL DEFAULT 'plain', -- text kind: plain or a discovered theme id; wash kind: a discovered wash pack id
  look          TEXT NOT NULL DEFAULT '', -- JSON Look; empty = defaults
  youtube       TEXT NOT NULL DEFAULT '', -- text kind: YouTube URL or ID; empty = off
  PRIMARY KEY (collection_id, id)
);
```

`id` is the trigger name. Must match `[a-z0-9-]+`. Reserved: `stop_all` (the stop-all route). Several top-level slots may show at once. They may overlap; higher `z` is on top.

`look` is JSON on the slot (API field `look`). Empty or omitted → defaults. Overlay and composer apply it as inline styles.

| key | values | default |
| --- | --- | --- |
| `font` | `inter` / `oswald` / `montserrat` / `rubik` / `playfair` / `jetbrains` / `outfit` | `inter` |
| `font_size` | 8–400 | `24` (composer shows **pt**; overlay still applies that many CSS px. Max; ticker and shrink fill the box height up to this) |
| `font_weight` | `400` / `600` / `700` | `600` (composer: Regular / Semibold / Bold) |
| `fill` / `stroke` | `#rgb` or `#rrggbb` | `#ffffff` / `#111111` |
| `stroke_w` | 0–20 | `3` (`0` = no stroke) |
| `shadow` | `#rgb` or `#rrggbb` | `#111111` (text; omitted when `shadow_w` is 0; other kinds drop it on save) |
| `shadow_w` | 0–20 | `0` (text; `0` = no slot shadow, theme CSS `text-shadow` stays; above 0 writes blur; other kinds drop it on save) |
| `opacity` | 0–100 | `100` (text, image, gif, video, wash; omitted is fully visible; other kinds drop it on save) |
| `media_fit` | `contain` / `cover` | `contain` (image, gif, video; omitted is contain; other kinds drop it on save) |
| `thickness` | 4–55 | `18` (spin: hundredths; omitted is 18; other kinds drop it on save) |
| `spin` | `y` / `x` / `tumble` / `still` | `y` (spin only; other kinds drop it on save) |
| `spin_speed` | −240–240 | `70` (spin: hundredths; omitted is 70; `0` is still; other kinds drop it on save) |
| `align` | `left` / `center` / `right` | `center` |
| `v_align` | `top` / `middle` / `bottom` | `middle` |
| `fit` | `shrink` / `wrap` / `ellipsis` / `ticker` | `shrink` (fill height up to `font_size`, then shrink until the string fits; `ticker` fills height and scrolls a duplicate track — duration from copy width and type size, transform on that track, never `#canvas`; no scroll when the line already fits) |
| `motion` | `fade` / `slide` / `scale` / `pop` | `fade` (In; top-level slot; group box, not children) |
| `motion_out` | same as `motion` | same as `motion` (Out; empty matches In) |
| `motion_ms` | 0–2000 | `200` (Time, milliseconds; omitted is 200; `0` is a cut) |
| `motion_from` | `top` / `bottom` / `left` / `right` | `bottom` (slide In edge; 24px; empty is bottom) |
| `motion_to` | `top` / `bottom` / `left` / `right` | `bottom` (slide Out edge; 24px; empty is bottom) |
| `mark` | one of eight hexes (composer plot chrome) | omitted; composer hashes `id` until set |
| `aim` | 0–359 | `270` (confetti: degrees clockwise from the right; omitted is 12 o'clock; `0` is right) |
| `spread` | 1–180 | `50` (confetti: full cone in degrees; `0` in JSON means unset) |
| `density` | 1–400 | `80` confetti, `24` smoke (pieces or puffs in one shot, or that many per second while a duration or loop holds it; `0` means unset) |
| `speed` | 100–3000 | `900` (confetti: px/s; `0` means unset) |
| `size` | 4–32 confetti, 25–400 smoke | `10` confetti (piece length in px), `100` smoke (hundredths of 1×; `0` means unset) |
| `colors` | 1–8 of `#rgb` or `#rrggbb` | the eight mark colors on confetti; `#d8d8d8` on smoke (omitted means that palette) |
| `width` | 0–400 | `60` (smoke: horizontal spawn spread in px; omitted means 60; `0` is none) |
| `turbulence` | 0–100 | `30` (smoke: sway and drift; omitted means 30; `0` is still) |
| `lifetime` | 1–60 | `4` (smoke: puff life in seconds; `0` means unset) |
| `style` | `rain` / `burst` | `rain` (emote only) |
| `faces` | `one` / `these` / `all` | `all` (emote only). **One**, **These**, **All on** |
| `emotes` | `channel/{code}` or `global/{code}` | empty. **One** keeps one. **These** keeps the list. **All on** stores none |
| `linger` | bool | off (emote only). **Linger** |
| `hearts` | 1–6 `{fill, fills, dir, stroke, stroke_w}` | one Classic heart, fill `#ee6b6b` (hearts only). Fill is one `#rgb` or `#rrggbb`, or `fills` is 2–3 of those and `dir` is `up`, `down`, `left`, or `right` (omitted `dir` is `up`). Stroke is `#rgb` or `#rrggbb`. Stroke w is 0–20. A seventh heart, a fourth fill, or a bad dir is invalid. Not stored on the font `fill`, `stroke`, or `stroke_w`. An old `heart_on` list is read as cards (Classic `#ee6b6b`, Round `#e87ab0`, Slim `#b67ae8`) and is not written back. A leftover `style` on a card is ignored and is not written back. Read clamps a stored list to those ranges |
| `primary` / `accent` | `#rgb` or `#rrggbb`, or omitted | omitted. The theme or wash `--primary` and `--accent`. Composer **Primary** and **Accent** when the theme is not Plain, and on every wash. |

A stored smoke look from the old cannon reads as a cloud: size 4–32 becomes `100`, and the eight mark colors become `#d8d8d8`.

`opacity` is how solid a text, image, gif, video, or wash slot is. Omitted is 100. The plot fill and the overlay slot use that number under the motion fade. Motion still fades to hidden. Confetti, smoke, hearts, and emote pieces do not read it. `thickness`, `spin`, and `spin_speed` apply to `spin` only. Thickness is hundredths of the picture size (4–55, default 18). Spin is **Spin Y**, **Spin X**, **Tumble**, or **Still**. Speed is hundredths (default 70); negative reverses; `0` is still. Other kinds drop those keys on save. Do not reuse `speed` (confetti / emote px/s). `media_fit` is how an image, gif, or video sits in the slot box. `contain` is the default: the whole picture sits in the box. `cover` fills the box and crops the overflow. Omitted is contain. Overlay, Composer plot, snapshot, and `show` apply it. Other kinds drop it on save. Emote pieces stay contain. `shadow` and `shadow_w` are the text slot shadow. `shadow_w` `0` leaves theme CSS `text-shadow` alone. `shadow_w` above 0 writes `text-shadow` with offset 0, blur `shadow_w`, and color `shadow`, and wins over the theme. Other kinds drop those keys on save. Text knobs apply to `text` slots (including group members). `colors` applies to `confetti` and `smoke`. `aim`, `spread`, and `speed` apply to `confetti` and `emote`. `density` and `size` apply to `confetti`, `smoke`, and `emote`. Confetti size is 4–32 (default 10) and density default 80, speed default 900. Smoke size is 25–400 (default 100, hundredths of 1×) and density default 24. `width`, `turbulence`, and `lifetime` apply to `smoke`. Emote size is 24–256 (default 64), density default 16, speed default 480. Hearts use that same density, speed, and size. `hearts` is 1–6 cards. Each card has a fill, `stroke`, and `stroke_w`, not the font `fill`, `stroke`, or `stroke_w`. Every heart is a round-lobe Classic. Fill is one color, or `fills` of two or three colors with `dir` `up`, `down`, `left`, or `right`. An empty list is one Classic heart. An old `heart_on` list becomes cards with the old locked colors, then the custom hearts. A leftover `style` on a card is ignored. Read clamps a stored list to 1–6 cards and the ranges above. Aim, spread, and colors are dropped on hearts. `style`, `faces`, `emotes`, and `linger` apply to `emote` only. Other kinds drop the knobs that are not theirs on save. `primary` and `accent` are the theme plate colors and the wash field colors. Empty leaves the pack CSS. Overlay and composer set them as inline `--primary` and `--accent` on the `.popup` that has `data-theme` or `data-wash`. Plain has no plate, so those keys do nothing there. `motion` is In and `motion_out` is Out (empty matches In). `motion_ms` is Time (omitted is 200, `0` is a cut). `motion_from` and `motion_to` are the slide edges (empty is bottom). That is the fireable slot’s entrance and exit. **Play** runs In, then Out, on the composer plot fill. A group plays the group box, not each member. A group that contains video or audio stays flat, same as the overlay. Confetti, smoke, hearts, emote, and wash have no **Play**. It does not fire, does not start duration, and OBS does not see it. One at a time; another **Play**, or a selection change, stops the one on the plot. `mark` is the box outline in Composer only. Overlay ignores it. Not grid teal (`#008080`) or live olive (`#7f7f00`). Palette: `#ee6b6b` `#e09a4a` `#b4c84a` `#4ec99a` `#5aa8e8` `#7a8cf0` `#b67ae8` `#e87ab0`.

Kinds are **exclusive**. `text` needs a non-empty `text_template` on PUT. `image`/`gif`/`video`/`audio`/`spin` may PUT with an empty `media_path` (a draft). Fire of a fireable slot with an empty required file → `400` `empty_slot`. Group fire skips those members the same as off. `spin` uses the image library (`png`, `jpg`, `jpeg`, `webp`). A gif, video, or audio name is `400` `bad_media`. A spin may sit in a group. `confetti` needs neither; it is top-level (a parent is `invalid parent`). `x,y` is the muzzle. `w,h` stay stored and are not the cone. `smoke` is top-level the same way (a parent is `invalid parent`). `x,y` is the origin. `w,h` stay stored and are not the cloud. `emote` is top-level the same way. **Rain** uses `x,y,w,h` as the box the pictures fall through. **Burst** uses `x,y` as the muzzle; `w,h` stay stored and are not the cone. Fire of an emote slot whose **One** / **These** / **All on** list resolves to no on file is `400` `empty_slot`. The fire URL has no emote query. `hearts` is top-level the same way (a parent is `invalid parent`). `x,y,w,h` is where they rise, not a muzzle and not the full canvas. `wash` is top-level the same way (a parent is `invalid parent`). `x,y,w,h` is the field. Wash is always `loop`. Omitted `theme` on a wash is `drift`. Unknown wash id is `400`. `media_url` stays empty. `group` is a container: children have `parent_id` set to the group id; child `x,y` are relative to the group box. The group box is the axis-aligned union of its members, and those `x,y` are shifted so the union's top-left is `0,0`. An empty group keeps its box. Opening Composer refits a group that is not that union and saves it. Nested groups are rejected. Empty group may be saved; **fire** of an empty group → `400` `empty_slot`. Child fire URL → `404` `unknown_slot`. Composer copies picked files into `media/` and stores a path relative to that folder. `GET /media/...` only serves files under `media/` (reject `..` and absolute paths).

### Slot playback and stop

Two knobs, independent:

| `playback` | Media |
| --- | --- |
| `once` | Video/audio: play from the start, do not loop. Image/text/spin: shown. Animated gif: the file loops on its own; we do not restitch frames. Confetti: one shot of `density` pieces. Smoke: one shot of `density` puffs. Hearts: one shot of `density` hearts. |
| `loop` | Video/audio: HTML `loop` until the slot stops. Image/spin: no-op. Gif: same as once (file loops). Confetti: `density` pieces per second until stop. Smoke: `density` puffs per second until stop. Hearts: `density` hearts per second until stop. Wash: always loop. |

A **popup** and a **banner** are the same slot. Same Fire URL `/api/popup/{id}`, same **Stop**, same **Stop all**. How long it stays is `duration_ms`, plus `playback` where that kind has it, plus **Linger** on emote. A popup leaves on its own. A banner stays until **Stop** or **Stop all**. `duration_ms` null and `0` are the same: zero is not a timer. Fire `duration_ms=0` means no wall-clock this time. **Update** ignores `duration_ms` and does not move the timer. Fire again restarts media, text, `seq`, and the timer.

Three stay modes:

| Stay | When | Restart |
| --- | --- | --- |
| Timed popup | effective `duration_ms` > 0 (saved slot, or Fire query/JSON `duration_ms`) | Dropped. Timed fires never write `visible`. |
| Until ended | Duration blank or `<= 0`, and `waitEnded` is true | Dropped. Not written to `visible`. |
| Banner until Stop | Duration blank or `<= 0`, and `waitEnded` is false | Restored from `visible` on process start. Overlay snapshot still restores whatever is live in this process. |

Blank Duration by kind:

| Kind | Duration set | Duration blank + `once` | Duration blank + `loop` |
| --- | --- | --- | --- |
| text, image, spin | Timed popup | Banner until Stop | Same |
| gif | Timed. File still loops itself | Banner until Stop | Same as once |
| video, audio | Timed. Once: cut if the file is longer, hold last frame / silence if it ends first. Loop: repeat until the clock | Until ended when the file ends | Banner until Stop |
| wash | Timed loop, then clear | Always loop. Banner until Stop | Same |
| confetti, smoke, hearts | Timed spray for that many ms, then clear. Once vs loop does not matter while the clock is on | Until ended after one shot | Banner spray until Stop |
| emote, **Linger** off | Timed spray | Until ended when the pictures are gone | Banner spray until Stop |
| emote, **Linger** on | Timed. Pictures rest, then clear at the clock | Banner. Shot or spray, pictures rest, stays until Stop | Same stay, spray while up |
| group | Group clock stops the whole group | Until last once video/audio member ends, unless any of those members loops | If any once-media member loops, or there is no once-media: banner until Stop |

Group Duration lives on the group, not the members. A new member is `duration_ms` null. **Group** copies the lead slot’s `duration_ms`.

| Stop when | |
| --- | --- |
| `stop` / `stop_all` | Always. |
| `duration_ms` set | Wall-clock max from this fire (request may override). Loop-for-8s = `loop` + `duration_ms=8000`. Timed popup. |
| `playback=once`, video/audio, `duration_ms` null | Overlay sends `ended`; server stops. Until ended. |
| `playback=once`, confetti, `duration_ms` null | One shot. Overlay sends `ended` when the last piece dies; server stops. Until ended. |
| confetti, `duration_ms` set | Spray `density` pieces per second until the clock, then stop. Pieces clear with the slot. |
| confetti, `playback=loop`, `duration_ms` null | Spray until Stop. Banner. |
| `playback=once`, smoke, `duration_ms` null | One shot. Overlay sends `ended` when the last puff is gone; server stops. Until ended. |
| smoke, `duration_ms` set | Spawn `density` puffs per second until the clock, then stop. Puffs clear with the slot. |
| smoke, `playback=loop`, `duration_ms` null | Spawn until Stop. Banner. |
| `playback=once`, hearts, `duration_ms` null | One shot. Overlay sends `ended` when the last heart is gone; server stops. Until ended. |
| hearts, `duration_ms` set | Spawn `density` hearts per second until the clock, then stop. Hearts clear with the slot. |
| hearts, `playback=loop`, `duration_ms` null | Spawn until Stop. Banner. |
| `playback=once`, emote, **Linger** off, `duration_ms` null | One shot. Overlay sends `ended` when the last picture is gone; server stops. Until ended. |
| emote, **Linger** on, `duration_ms` null | One shot if `once`, or spray if `loop`. Pictures bounce inside the world, slow down, and rest on the floor. The slot stays until Stop. Banner. Not ended by the sim. |
| emote, `duration_ms` set | Spray `density` pictures per second until the clock, then stop. Pictures clear with the slot. A live set holds at 300. |
| emote, `playback=loop`, `duration_ms` null | Spray until Stop, holding at 300 live pictures. Banner. |
| `playback=once`, video/audio, `duration_ms` set | Stop at duration even if the file is longer (cut). If the file ends first, **hold last frame / silence** until duration (do not loop). |
| Image/gif/text/wash/spin, `duration_ms` null or `<= 0` | Banner until Stop. Zero is not a timer. |
| wash, `duration_ms` set | Loop until the clock, then stop. |
| `solo_audio` on, successful `show` of video, audio, or a group that has one | Stop the other live video, audio, and groups that have them. The one that just fired stays. Text, image, gif, spin, confetti, smoke, hearts, emote, and wash stay. **Update** does not. Off is overlap, including stacked audio. |
| Group, `duration_ms` set | Stop the whole group at that wall-clock. |
| Group, `duration_ms` null, only play-once video/audio children (no `loop`) | Overlay sends `ended` on the **group** id when the last once-media ends; server stops. Until ended. |
| Group, `duration_ms` null, no once-media or any child `loop` | Banner until Stop. |

Retrigger while visible: restart media from the start, re-render text, restart the duration timer. That is Fire. **Update** re-renders text and may swap `media` / `volume` without motion, without a new `seq`, and without touching the timer.

Text: server replaces `{identifier}` with vars from the fire (`[A-Za-z_][A-Za-z0-9_]*`). Missing key → empty string. No conditionals. Rendered string is HTML-escaped before it hits the overlay. Common names: `{user}`, `{amount}`, `{message}` — not special, just conventional query keys.

**Time left** is the mark `[[time left]]` in a text template. It is not a `{name}` and not a query key, so `renderTemplate` leaves it. The overlay replaces it with the remaining whole seconds, once a second, from Fire. A snapshot later in that fire sends the time still left, so a reloaded overlay does not start the full duration again. No duration or zero leaves the mark blank. Stop removes the slot and the clock. On a group member the clock is the group's `duration_ms`.

### `event_log`

Append-only. Feeds `/api/state` and Clanker checks. After insert, prune to last **500** rows.

```sql
CREATE TABLE event_log (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  ts         TEXT NOT NULL,           -- RFC3339 nano UTC
  action     TEXT NOT NULL,           -- show | update | stop | stop_all
  slot_id    TEXT,                    -- nullable for stop_all
  detail     TEXT NOT NULL DEFAULT '',-- show and update: JSON vars. stop: reason
  result     TEXT NOT NULL            -- ok | error:...
);
```

### `visible` (sticky restore)

```sql
CREATE TABLE visible (
  slot_id TEXT PRIMARY KEY,
  seq     INTEGER NOT NULL,
  text    TEXT NOT NULL DEFAULT '',
  media_kind TEXT NOT NULL,
  media_path TEXT NOT NULL DEFAULT ''
);
```

On **show** of a banner (no effective duration and not waiting for `ended`): upsert this row. On stop / stop_all / duration stop / `ended`: delete. On process start: load rows, put them in memory, so the first overlay snapshot restores those banners. Timed fires and slots that wait for `ended` never write here.

Media library is the `media/` directory (`GET /api/media` lists it). No extra table.

---

## Runtime

1. Open SQLite (`HESH_UPS_DB` or default path). Create/migrate. Ensure `media/` exists. If open or migrate fails: log the error (file + stderr), native error dialog, `os.Exit(1)`. A column that is already present is skipped, so a retry after a failed upgrade still opens.
2. `Serve(bind:port)`. If that listen fails (port in use or permission): log the error (file + stderr), native error dialog, `os.Exit(1)`. That is the single-instance rule — no mutex, no second listen in the product process. `go test` calls that same `Serve` on `127.0.0.1:0` with a temp DB. It does not bind `:18745`.
3. Connect obs-websocket in the background; reconnect with backoff. Tray/composer show connected or not. Tests MUST NOT start systray or WebView. Tray start opens **Open window** for each of Composer, Triggers, Overlay preview when that setting is on (`open_composer` default on; the other two default off). Closing a window does not reopen it.
4. Overlay clients subscribe to `/ws`. On connect: send `config` (canvas + all slots + `overlay_preview_bg` + `overlay_preview_mute`) then `snapshot` (currently visible).
5. Fire: reject if `enabled=0` (`404` `unknown_slot` — URL dead while the eye is off). Merge vars, render text, bump `seq`, mark visible, log, broadcast `show` (include `volume`). Duration timer if set. Retrigger restarts media, text, `seq`, timer. Persist/delete `visible` per table rules. If the active collection changed while this fire or update was filling, `409` `collection_changed`: do not write `visible` and do not broadcast. **Update**: same merge as fire except `duration_ms` is ignored; slot must already be in `live` (`409` `not_visible` otherwise); keep `seq` and the timer; rewrite sticky `visible` text/media; log `update`; broadcast `update`. Stop / stop_all / duration / matching `ended` clear memory, `visible` row, and broadcast.
6. Overlay sends `{"type":"ended","slot":"logo","seq":3}` when play-once video/audio finishes. Server stops only if that slot is visible and `seq` matches the last fire. The check and the delete are one step. A duration timer is the same rule: it stops only the take that started it. A retrigger that already bumped `seq` stays up.

Assets: files under `media/`, served at `GET /media/...`.

---

## HTTP API

All JSON responses are objects. Unknown slot → `404` `{"error":"unknown_slot","message":"unknown slot"}`.

If `token` is non-empty, fire/update/stop/stop_all require `Authorization: Bearer <token>` **or** query `?token=`. That is the URL you paste into other software. On loopback, health, state, slot CRUD, collection CRUD, settings, overlay, `/ws`, `/media/`, `/composer`, `/triggers` do not (WebView is not an auth client). Empty token = all open on localhost. **Allow other PCs on this network** needs a token. A non-loopback request may reach `/overlay/`, `/shared/`, `/media/`, `/emotes/`, `/ws`, `/composer/icons.svg`, and `/composer/favicon.png` with no token. Non-loopback `/triggers/`, `/board/`, `GET /api/state?scope=fireable`, and `/api/popup/...` need the same token. Dock CSS and JS under `/triggers/` load without the query string. Composer, settings, CRUD, upload, quit, health, and view open/close/browser stay loopback-only. `GET /api/settings` stays loopback-only.

GET and POST are both accepted on fire/update/stop/stop_all so Streamer.bot **Fetch URL** (GET) works. Do not tell operators to use Open URL (that opens a browser).

A fire/update query or JSON value that is a leftover Streamer.bot placeholder (`%name%` with no extra `%` inside) is omitted. It does not fill the overlay.

### Health and state

`GET /api/health`

```json
{"ok": true, "db": true, "obs": false, "streamerbot": false, "port": 18745, "version": "0.0.1"}
```

`"ok"` is false if the DB is not usable. OBS down does not fail health. Streamer.bot down does not fail health.

`GET /api/state`

```json
{
  "canvas": {"w": 1920, "h": 1080},
  "collection": {"id": "main", "label": "Main", "obs_scene_collection": ""},
  "collections": [{"id": "main", "label": "Main"}],
  "obs": {"connected": false, "scenes": [], "canvas": {"w": 0, "h": 0}, "scene_collection": ""},
  "streamerbot": {"connected": false, "platforms": {"twitch": "1", "youtube": "1", "kick": "1", "tips": "0", "hardware": "0", "other": "0"}},
  "slots": [
    {
      "id": "logo",
      "label": "Logo",
      "x": 100, "y": 40, "w": 320, "h": 180, "z": 1,
      "media_kind": "image",
      "media_path": "logo.png",
      "text_template": "",
      "playback": "once",
      "duration_ms": null,
      "volume": 100,
      "enabled": true,
      "parent_id": "",
      "theme": "plain",
      "visible": false,
      "text": "",
      "links": {
        "fire": "http://127.0.0.1:18745/api/popup/logo?user=Ada",
        "update": "http://127.0.0.1:18745/api/popup/logo/update?user=Ada",
        "stop": "http://127.0.0.1:18745/api/popup/logo/stop",
        "copy_fire": "http://127.0.0.1:18745/api/popup/logo",
        "copy_update": "http://127.0.0.1:18745/api/popup/logo/update",
        "copy_stop": "http://127.0.0.1:18745/api/popup/logo/stop"
      }
    }
  ],
  "stop_all": "http://127.0.0.1:18745/api/popup/stop_all",
  "events": [
    {
      "id": 1,
      "ts": "2026-11-27T01:00:00.0000000Z",
      "action": "show",
      "slot_id": "logo",
      "detail": "",
      "result": "ok"
    }
  ]
}
```

`slots` and `canvas` are the active collection only. `collection` is that collection (`obs_scene_collection` is the lock; empty = unlocked). `collections` is every saved one (`id`, `label`). `slots` from DB plus `visible`, last rendered `text`, and `links` on top-level slots. `links` and `stop_all` are not stored. Members omit `links`. The link host is `127.0.0.1` plus the live port, not the listen address and not the request Host header. Buttons POST that path on the page’s own origin. Copy uses the absolute link. Fire and update include `user=Ada`. Copy adds samples only for `{name}`s in the text, not a blanket `user=Ada`. `token` is first when a token is set, and it is query-encoded. `playlist` or `yt` is the saved YouTube string when `parseYouTube` can classify it; an unreadable string adds no YouTube query. `events` = last 50 `event_log` rows, newest first. `obs.scenes`, `obs.canvas`, and `obs.scene_collection` from the last OBS refresh; empty / zeros if disconnected. Does not call OBS. `streamerbot.connected` is the websocket. `streamerbot.platforms` is the effective switches: an empty `sb_platforms` is shown as Twitch, YouTube, and Kick on, and is not written. Top-level slots include `streamerbot`: `[{id, source, type, action, reward_title, label}]`. Members omit it.

### Popups

`GET|POST /api/popup/{id}`  
`GET|POST /api/popup/{id}/update`  
`GET|POST /api/popup/{id}/stop`  
`GET|POST /api/popup/stop_all`

Fire query (all optional):

- `duration_ms` — override slot duration for this show (`0` = no wall-clock cap this time). Ignored on **Update**.
- `media` — basename under `media/` for this show (image/gif/video/audio/spin; must exist. A spin slot takes an image file).
- `volume` — 0–100 for this show (clamped).
- `token` — if settings token is set.
- `playlist` — YouTube playlist URL or id. Fetches public titles/channels (Invidious, then RSS relays; no API key) and fills `title`, `channel`, `playlist_title`, `ticker`, `list_id` when those keys were not already in the query/JSON. Still a template var.
- `yt` — YouTube watch URL or 11-char id. Same fill via oEmbed (`video_id` instead of `list_id`).
- any other key — template vars (`user`, `amount`, `message`, …). Reserved: `duration_ms`, `token`, `media`, `volume`.

If both `playlist` and `yt` are omitted, a text slot’s saved `youtube` field is used (URL or id; list vs video is detected). Fetch failure still **200**. Those vars become one fixed line: `Could not load playlist. Is it public?` or `Could not load video`. The transport error is not shown. The fill gives up after a few seconds, and a group shares that budget with its parent. No `playlist` / `yt` / `youtube` → no outbound fetch.

`ticker` is `title by channel` items joined with ` • `.

Copied fire/update URLs are `links.copy_fire` and `links.copy_update` on `/api/state`. Query order: `token` when a token is set, then one sample for each `{name}` in that slot’s `text_template` (a group also scans member templates: parent first, then members in id order; each name once), then `playlist` or `yt` when the saved `youtube` string classifies. Samples: `user` is `Ada`, `amount` is `500`, `message` is `hello-there`, any other name is a stable hyphenated two-word stand-in (same name, same sample). Not added: reserved `token`, `duration_ms`, `media`, `volume`, `playlist`, `yt`, `vars`. When `playlist` or `yt` is already on the link, YouTube fill names `title`, `channel`, `playlist_title`, `ticker`, `list_id`, `video_id` are left off so the fetch still fills them. Composer Fire and Triggers Fire use `links.fire`, which adds `user=Ada` and no other samples. `links.copy_stop` is token only. Fetch query wins over the saved field. Query/JSON keys already present are not overwritten by the fetch.

POST JSON optional. Merge order (later wins): query string → JSON object keys → JSON `vars` object if present. Ignore reserved keys `duration_ms`, `token`, `vars` as template vars.

Fire responses: `{"ok": true, "id": "follow", "visible": true, "text": "Thanks Ada!"}` or 404.

**Update** uses the same query/JSON as fire. The slot must already be visible. Off air, unknown, disabled, or a group member → `404` `unknown_slot` (unknown/disabled/member) or `409` `not_visible` (exists, not on air). Omitted `media` / `volume` keep the values from this Take. `duration_ms` does not move the timer. Response shape matches fire.

Example: `GET /api/popup/follow?user=Ada&amount=1` with template `Thanks {user}!` → overlay text `Thanks Ada!`.  
Update that graphic: `GET /api/popup/follow/update?user=Bea`.

### Streamer.bot Import

Generated on demand. Not stored. Not on `/api/state`. **Fetch URL** GET only (type `1007`). No C#, commands, timers, websocket clients, or triggers on the imported actions. `autoRunAction` is null. Group name `Hesh Ups`. Filenames `hesh-ups.sb` and `hesh-ups-{id}.sb`.

Encode: ASCII `SBAE` + gzip of pretty JSON (`\r\n`, `"weight": 0.0`) + standard Base64. Envelope `version` 10, `exportedFrom` `0.2.4`, `minimumVersion` `0.2.4`. Action and sub-action ids are **stable** (SHA-1 UUID v5 from a fixed namespace): re-import overwrites, it does not duplicate. Per-slot ids include the slot id. Do not mint a new GUID on each Copy.

`GET /api/streamerbot/import?kind=pack|slot&id=` → `{"filename","import"}`. `kind=slot` needs `id` (top-level fireable). Member or unknown → `404` `unknown_slot`. Missing `kind` → `400`.

`POST /api/streamerbot/save` JSON `{"kind":"pack"}` or `{"kind":"slot","id":"follow"}` → Windows Save As (`*.sb`). Wrote → `{"ok":true}`. Cancel → `{"ok":false,"cancelled":true}`. Same 400/404 as GET.

**General pack** (Copy/Save with no slot):

| Action | Fetch URL |
|---|---|
| `Hesh Ups · Fire` | `{origin}/api/popup/%slot%?user=%user%&amount=%amount%&message=%message%` plus `token` when set |
| `Hesh Ups · Update` | `.../api/popup/%slot%/update` same query |
| `Hesh Ups · Stop` | `.../api/popup/%slot%/stop` token only |
| `Hesh Ups · Stop all` | `{origin}/api/popup/stop_all` token only |

**Per-slot pack:** `Hesh Ups · {id} · Fire` / `Update` / `Stop`. Path uses that id (no `%slot%`). Fire/update query lists `{placeholders}` from that slot’s text (group: parent then members by id), mapped `{user}`→`%user%`, `{amount}`→`%amount%`, `{message}`→`%message%`, other `{name}`→`%name%`. Skip YouTube fill names when `playlist`/`yt` is on the link. Token first when set.

Do not attach Twitch/Kick/Deck **triggers** to these imported actions if the operator will re-import (overwrite clears those triggers). Their Follow action: Set Argument `slot` → Run Action `Hesh Ups · Fire`.

Implementer: freeze Fetch URL field names in `cmd/hesh-ups/testdata/streamerbot/`. If a Streamer.bot major rejects Import, update that shape. **Copy fire URL** stays the fallback, not the first job. Do not exec Streamer.bot in `go test`. Do not write `data/actions.json`.

### Streamer.bot events

The tray dials `ws://{sb_host}:{sb_port}/` with the same websocket library as OBS. Hello with no `authentication` does not send Authenticate. Hello with salt and challenge authenticates with the OBS hash. A wrong password stays disconnected. Reconnect starts at 1s, doubles, and caps at 15s. Host, port, or password on **OK** reconnects. Dropping the socket does not Stop live slots.

After Hello the client sends `GetEvents`, then `GetBroadcaster`, then `Subscribe`. It never sends `*`. Subscribe is the union of bindings on the active collection whose platform switch is on. Nothing to subscribe sends nothing. A resubscribe `UnSubscribe`s the previous set, then `Subscribe`s the current set. It resubscribes after reconnect, after **OK** when the switches change, after a binding change, and after the active collection changes. Category spelling follows the last `GetEvents` (`twitch` or `Twitch`). Before that list, the names are `Twitch`, `YouTube`, and `Kick`.

The first successful `GetBroadcaster`, while `sb_platforms` is still empty, writes the connected ones among Twitch, YouTube, and Kick, or all three on if none are connected. Tips, Hardware, and Other stay off. A later `GetBroadcaster` does not replace a saved value.

An incoming `{event:{source,type}, data}` matches source and type case-insensitively. A Twitch `GiftSub` with `fromCommunitySubGift` true and `communitySubGiftCount` an integer 2 or more does not match: no **Stop**, no **Fire**, no `show` or `stop` row. A targeted gift (`fromCommunitySubGift` false) and one random gift (`fromCommunitySubGift` true, count 1) still match. Missing `communitySubGiftCount` still matches. Bind `Twitch · GiftBomb` if bombs should show. Fetch URL `/api/popup/{id}` is unchanged. Kick and YouTube gift events still match. Every match runs: all **Stop** first, then all **Fire**, slot id then binding id. It calls fire and hide in process. It does not HTTP to `/api/popup` and it does not check the token. A failed fire is not retried and does not write a `show` row. Hide of a slot that is not up stays a no-op. The stop detail is `sb:` plus the source and type as received (`sb:Twitch.Raid`). `isTest` and `isFromSharedChatGuest` still dispatch. There is no minimum and no cooldown. A platform that is off does not delete the rows and does not dispatch them.

```sql
CREATE TABLE sb_bindings (
  id INTEGER PRIMARY KEY,
  collection_id TEXT NOT NULL,
  slot_id TEXT NOT NULL,
  source TEXT NOT NULL,
  type TEXT NOT NULL,
  action TEXT NOT NULL, -- fire | stop
  reward_title TEXT NOT NULL DEFAULT ''
);
```

Top-level fireable slots only, groups included. A member is `404` `unknown_slot`. Deleting a slot or a collection deletes its rows. Duplicate copies them and does not activate. Export and import carry them on the collection pack. A pack with no `bindings` field imports as none. Import still does not activate.

`POST /api/slots/{id}/sb` JSON `source`, `type`, `action`, `reward_title`. `PUT /api/slots/{id}/sb/{bindingId}` changes `action` and `reward_title`. `DELETE` removes that binding. Reward redemptions (`Twitch.RewardRedemption`, `Twitch.AutomaticRewardRedemption`, `Kick.RewardRedemption`) require a trimmed title. Empty is `400`. Any other event stores `reward_title` as `''`. The same slot, source, type, action, and title again is `400`. Fire and Stop of the same event may both exist. An event that is not in the shipped catalog and not in the last `GetEvents` is `400`. A catalog event is allowed while disconnected.

Mapped alerts fill only their catalog columns. A leftover Streamer.bot placeholder is omitted. Chat, whispers, present viewers, goals, and any event the catalog does not map are generic fill: first hit wins, no `tier` or `gifter`. Amounts are base-10 integers. `{user}` is empty when the name is missing. GiftSub `{user}` is the recipient, `{gifter}` is the gifter, `{amount}` is `1`. GiftBomb `{user}` is the gifter, `{amount}` is `total`. A reward title matches `data.reward.title` trimmed and case-insensitive. A Fetch URL on the same event still fires. The second show restarts the slot. Websocket dispatch skips a bomb GiftSub as above. Fetch URL does not.

`GET /api/streamerbot/events` is the picker. It is not on `/api/state`. `on_slot` is the events this collection already binds whose switch is on. `groups` is one entry per switch that is on, alerts then more. While connected, `GetEvents` adds names the catalog does not know under more, and catalog names this instance did not report stay out of the picker. While disconnected, the picker is the shipped catalog filtered by the switches. A saved binding still dispatches when that event arrives.

Settings → **Streamer.bot** is on Composer and Triggers. **OK** sends host, port, password, and the six switches. **Cancel** discards. Status is **Connected** or **Disconnected**. Triggers lists each binding under the row: the catalog label, **Fire** and **Stop** (both stay; the chosen one is selected), the reward title when set, and **Trash**. **Add Streamer.bot event** opens the picker. It is not a select. **Find**, then **On a slot** when that group is non-empty, then one group per switch that is on: alerts, then **More**. Adding defaults to **Fire**. A redemption asks **Reward title** and does not add when it is empty. Composer has no picker.

### Composer CRUD

`GET /api/youtube?url=` — composer preview fill. Reuses YouTube fetch, does **not** Fire. Empty `url` → `400` `invalid_slot`. Success JSON is the filled keys (`title`, `channel`, …). Fetch failure → `{}`. No token.

`GET /api/slots` — all slots (no visible flag required; `/api/state` is the live view).

`GET /api/themes` — `[{id, name}]`. `plain` first (built in, no folder), then every discovered id. A folder counts when it has `theme.css`. `theme.json` `name` is the label; missing json uses the id. `example.html` in the Base folder is a static preview of the same markup; the app does not load it. A data-dir folder with the same id replaces the shipped theme. Unknown `theme` on `PUT /api/slots/{id}` is `400`. Omitted `theme` on a text slot is `base`. Other kinds store `plain`, except wash.

`GET /api/washes` — `[{id, name}]`. Every discovered wash id. A folder counts when it has `wash.css`. `wash.json` `name` is the label; missing json uses the id. `example.html` in the Drift folder is a static preview of the same markup; the app does not load it. A data-dir folder with the same id replaces the shipped wash. Unknown wash `theme` on `PUT /api/slots/{id}` is `400`. Omitted `theme` on a wash slot is `drift`. Wash names never enter `GET /api/themes`.

`PUT /api/slots/{id}` — upsert one slot (JSON body = columns; if body has `id` it must match the URL). Invalid slug, reserved id, `media_kind`, `playback`, `theme`, `look`, bad `parent_id`, or empty `text_template` on a text slot → `400`. Empty `media_path` on image/gif/video/audio/spin is allowed. Body `collection_id`, when set, must be the active collection; otherwise `409` `collection_changed` and nothing is written. Omitted `collection_id` still saves.

`POST /api/slots/{id}/duplicate` — copy a **top-level** slot (offset 24px). The copy's id is the slug of `{label} copy`, then `{label} copy 2`, and so on if that id is taken. Groups copy children with new ids. Member id → `404` `unknown_slot`. Response is the new slot. Query `collection`, when set and not active, is `409` `collection_changed`.

`DELETE /api/slots/{id}` — remove slot; if visible, stop first. Deleting a group also deletes its children. Both deletes stay inside the active collection. Query `collection`, when set and not active, is `409` `collection_changed`.

`POST /api/collections` — body `{"label":"Night"}`. Empty collection, not activated. Id is the slug of the label; a taken id becomes `Night 2`. Bad or empty label → `400` `invalid_collection`.

`PUT /api/collections/{id}` — body `{"label"}` and/or `{"obs_scene_collection"}`. Label renames. Id stays. A label another collection already has → `400` `invalid_collection` (`name taken`). `obs_scene_collection` is the lock to that OBS scene collection; empty string clears it. Does not write OBS. Unknown → `404` `unknown_collection`. Neither field → `400` `invalid_collection`.

`POST /api/collections/{id}/duplicate` — copy every slot (same slot ids, shared media paths), the canvas, and the OBS scene collection lock into `{label} copy`, then `{label} copy 2`. Not activated.

`GET /api/collections/{id}/export` — one `.hesh` zip of that collection: slots, overlays, placements, and the media files those slots reference. Not the rest of `media/`. Unknown → `404` `unknown_collection`.

`POST /api/collections/import` — body is that zip. Adds a collection and does not activate. A taken label uses the duplicate suffix (`copy`, then `copy 2`). Bad or truncated file → `400` `invalid_collection`, nothing written.

`POST /api/collections/{id}/activate` — Stop all, set active, copy that canvas into `canvas_w` / `canvas_h`, broadcast overlay config. Already active does not stop. Unknown → `404` `unknown_collection`.

`DELETE /api/collections/{id}` — delete that collection and its slots. Media files stay. The last collection is `400` `invalid_collection` (`last collection`). Deleting the one that is on switches to the next collection in the list first (Stop all, that canvas), then deletes. A missing `active_collection` on startup is pointed at the first collection, and its sticky rows are dropped.

`GET /api/media` — `{"files":[{"path":"logo.png","kind":"image"}]}` from the `media/` directory (no table).

`POST /api/media` — `multipart/form-data`, field name `file`. Max **32 MiB**. Save under `media/` using the basename, sanitized to `[A-Za-z0-9._-]+` (reject `..`). Extension → `kind`: `png|jpg|jpeg|webp` → `image`; `gif` → `gif`; `mp4|webm` → `video`; `mp3|wav|ogg` → `audio`; else `400` `bad_media`. Too big → `too_large`. Response `{"path":"logo.png","kind":"image"}`. Collision: if the name exists, append `-` + short random suffix before the extension. Composer file pick or drop uses this, then `PUT` the slot with that `path` and `kind`. **Paste** (Ctrl+V, not in a field) posts the same way for a picture on the clipboard. One selected image, gif, or spin gets that file. Any other selection, or none, adds an image slot and then assigns the path. A video, audio file, or URL does nothing. Inspector can also pick an existing `path` from `GET /api/media`.

`GET /api/emotes` — `{ "emotes": [{ "code", "set": "channel"|"global", "animated", "enabled", "url" }] }` from `emotes/manifest.json`. `url` is `/emotes/{set}/{file}`.

`PUT /api/emotes` — `{ "emotes": [{ "code", "set", "enabled" }] }` updates on/off for rows that exist. Unknown codes are ignored. **OK** in Settings sends this with the prefs.

`POST /api/emotes/sync` — **Sync emotes**. Body may include `emote_channel`, `emote_channel_on`, `emote_global_on`, `emote_animated`, and `emotes` (on/off applied first). Saves those four prefs. **Channel** on with an empty or illegal login → `400` `channel_missing` ("Channel is missing") and does not fetch. Otherwise GET `https://emotes.crippled.dev/v1/channel/{login}/twitch` and/or `/v1/global/twitch` (Twitch `provider` 0 only; skip `zero_width`; skip animated when **Animated** is off). Download the 2x URL, else 1x, into `emotes/{set}/{code}.{ext}`. New rows default on. A code that was already there keeps its on/off bit. A set or **Animated** that is off deletes those files. Codes that disappeared are deleted. A list that does not return 200 → `502` `emote_sync` and the previous manifest stays. Tests point the client at `127.0.0.1:0`. The product never calls that host from the overlay.

`GET /emotes/{channel|global}/{file}` — path-jailed like `/media/`. Missing file is 404.

`GET /api/settings` — kv map of the keys above except `schema_version`. Also `lan_ipv4` for the LAN URLs in Settings. Loopback only. The file menu Settings modal uses this.

`PUT /api/settings` — upsert the kv keys listed above (JSON object of key → value). Port/bind change applies on **next process start** (response says so). `bind` `0.0.0.0` with an empty token does not save. Unknown `composer_canvas_bg` writes `black`. Unknown `overlay_preview_bg` writes `studio_navy`. `canvas_w` / `canvas_h` that are empty, not an integer, or `<= 0` do not write.

`POST /api/quit` — 204; close WebView windows then tray `systray.Quit`. Tests set callbacks and MUST NOT start the tray.

`POST /api/view/close` — 204; Terminate composer/overlay/triggers WebViews if open. Browser tabs still `window.close()`.

`POST /api/view/open` — JSON `{"surface":"composer"|"triggers"|"overlay"}`. 204; tray opens that **Open window** (same sizes as the menu). Already open → no-op. Unknown surface or bad JSON → 400. Tests stub; MUST NOT start WebView.

`POST /api/view/browser` — same JSON. 204; tray opens that URL in the system browser (`explorer.exe`). Unknown surface or bad JSON → 400. Tests stub; MUST NOT `exec`.

`POST /api/help` — 204; open Pages `docs.html#composer` in the system browser. Tests stub; MUST NOT `exec`.

### OBS

OBS is optional. The overlay URL works if the Meat Bag adds a Browser Source by hand.

`POST /api/obs/browser-source` — create or update one Browser Source per overlay in the active collection, named `Hesh Ups · {overlay label}`: that overlay’s URL, width/height = that overlay’s canvas, shutdown-on-hide off, audio allowed. Attach to scenes in `obs_attach_scenes` (empty string = all), **Front** or **Back** per `obs_stack`. Unchecked scenes lose those items. An explicit empty list (`[]`, no scenes ticked) → `400` `empty_attach`; do not create and do not strip sources from every scene. If OBS disconnected → `503`. Live OBS scene collection empty → `503` `no_scenes`. If this collection is locked to a different OBS scene collection → `409` `obs_scene_collection`; do not write. Unlocked: write, then save the live OBS scene collection as the lock. If obs-websocket answers `requestStatus.result` false, HTTP 500. A scene that fails does not report success. Composer always asks before this POST.

`GET /api/obs/scenes` — refreshes OBS scene list + video settings + current scene collection: `{ "connected": true, "scenes": ["Cam", "BRB"], "canvas": {"w": 1920, "h": 1080}, "scene_collection": "Streaming" }`. Disconnected: `connected` false, empty scenes, canvas zeros, `scene_collection` `""`.

---

## Overlay WebSocket

URL: `ws://127.0.0.1:{port}/ws` on this PC. The overlay opens `/ws` on the same host that served the page, so a LAN overlay uses this PC’s LAN IPv4.

Overlay → server:

```json
{"type": "ping"}
{"type": "ended", "slot": "clip", "seq": 3}
```

`ping` → `{"type":"pong"}`. `ended` is for `playback=once` video/audio `ended` events only.

Server → overlay:

```json
{"type": "config", "canvas": {"w": 1920, "h": 1080}, "overlay_preview_bg": "studio_navy", "overlay_preview_mute": "0", "slots": [ /* slot rows without visible/text */ ]}
{"type": "snapshot", "visible": [{"id": "follow", "seq": 1, "media_kind": "text", "media_url": "", "playback": "once", "text": "Thanks Ada!", "theme": "plain", "look": {"font": "inter", "font_size": 24, "font_weight": 600, "fill": "#ffffff", "stroke": "#111111", "stroke_w": 3, "align": "center", "v_align": "middle", "fit": "shrink", "motion": "fade"}, "duration_ms": 5000}]}
{"type": "show", "slot": "follow", "seq": 1, "media_kind": "text", "media_url": "", "playback": "once", "volume": 100, "text": "Thanks Ada!", "theme": "lcd-glass", "look": {"font": "inter", "font_size": 24, "font_weight": 600, "fill": "#ffffff", "stroke": "#111111", "stroke_w": 3, "align": "center", "v_align": "middle", "fit": "shrink", "motion": "fade"}, "duration_ms": 5000}
{"type": "update", "slot": "follow", "seq": 1, "media_kind": "text", "media_url": "", "playback": "once", "volume": 100, "text": "Thanks Bea!", "theme": "lcd-glass", "look": {"font": "inter", "font_size": 24, "font_weight": 600, "fill": "#ffffff", "stroke": "#111111", "stroke_w": 3, "align": "center", "v_align": "middle", "fit": "shrink", "motion": "fade"}, "duration_ms": 5000}
{"type": "stop", "slot": "follow"}
{"type": "clear"}
```

`media_url` is `""` when `media_kind` is `text`, `group`, `confetti`, `smoke`, `hearts`, `emote`, or `wash`. A spin `show` / `update` / snapshot carries `media_url` `/media/{path}` when the path is set, and `look` (`thickness`, `spin`, `spin_speed`). Overlay and composer load Three only when a spin is painted. Fire again restarts the spin from the start pose. **Update** rebuilds the picture if `media` changed, does not play In again, and does not restart Duration. Overlay does not send `ended` for spin. Confetti `show` carries `look` (`aim`, `spread`, `density`, `speed`, `size`, `colors`). The overlay draws pieces on a full-canvas layer from the slot's `x,y` (the muzzle). The cone is not on the overlay. Pieces are small tumbling rectangles. A wider `spread` is a wider fan. `playback=once` with no duration sends `ended` when the last piece dies. A duration or `loop` emits `density` pieces per second until stop. Update does not restart the spray. Smoke `show` carries `look` (`density`, `size`, `width`, `turbulence`, `lifetime`, `colors`). The overlay draws a puff cloud on a full-canvas layer from the slot's `x,y` (the origin). Each puff starts small at the origin, grows, rises, and fades. A puff that leaves the canvas stays until its life ends. Each puff picks one palette color. `playback=once` with no duration sends `ended` when the last puff is gone. A duration or `loop` emits `density` puffs per second until stop. Update does not restart the cloud. Hearts `show` carries `look` (`hearts`, `density`, `speed`, `size`). The overlay draws them in the slot box. Each one starts along the bottom, sways, and fades out before the top. A spawn picks evenly from the hearts list. Each heart uses its fill or gradient, and stroke. `playback=once` with no duration sends `ended` when the last one is gone. A duration or `loop` spawns `density` per second until stop. Update does not restart them. Emote `show` carries `look` (`style`, `linger`, `faces`, `aim`, `spread`, `density`, `speed`, `size`) and `emotes` (local `/emotes/...` URLs resolved at fire). Pictures are `<img>` nodes so an animated GIF plays. **Rain** falls through the slot box and is removed at the bottom. **Burst** is a full-canvas layer from the muzzle, removed at the end of the flight (about 1.6s, same gravity idea as confetti). **Linger** bounces inside that world (the box for Rain, the overlay canvas for Burst) until the picture rests on the floor. Spawn holds at 300. `playback=once` with no duration and **Linger** off sends `ended` when the last picture is gone. **Linger** on does not. A duration or `loop` emits `density` pictures per second until stop. Update does not restart the spray. `text` is already rendered and HTML-escaped. `theme` is the text banner id (`plain` = stroke text, no Pixi) or the wash pack id. Shipped theme ids live in `web/shared/themes/<id>/`. Shipped wash ids live in `web/shared/washes/<id>/`. A data-dir folder with the same id replaces that pack. `look.primary` and `look.accent`, when set, are inline `--primary` and `--accent` on that popup. Empty uses the colors in `theme.css` or `wash.css`. Wash `show` stays in the slot box until Stop or duration. Group `show` / `update` includes `members` (relative `x,y,w,h`, per-child media/text/theme). `seq` is a per-slot integer. First fire is `1`; each new fire adds one. **Update does not bump `seq`.** Restart of the process starts at `1` again. Group `ended` uses the group id and group `seq`.

- `config` on connect and after slot or canvas save.
- `snapshot` on connect: enough to redraw visible slots (seq, media, rendered text, look).
- Live: `show` / `update` / `stop` / `clear` (stop_all).
- Overlay drops a slot on `stop` / `clear` only. It reports `ended`; the server decides and broadcasts `stop`.
- Overlay `update` patches the on-air node: no entrance motion; do not recreate video/audio unless `media_url` changed. Play-once `ended` pauses the element (last frame / silence). The overlay reports `ended` only when `duration_ms` is null; a duration timer is the server stop.

Overlay DOM: one node per **top-level** slot, class `slot popup`, positioned with `x,y,w,h`, `z-index`. Hidden = not shown. Background transparent. The canvas box is canvas pixels and scales with CSS `zoom` to fit the viewport (a matching OBS source stays 1:1, `zoom` unset). `#canvas` is `overflow: hidden`, so Overlay preview letterbox and OBS clip to the canvas rectangle. A slot that hangs off the Composer plot still fires; the stream shows only the on-canvas part. No CSS `transform` on the canvas — that blanks `<video>` in WebView2 and OBS. Image/gif = `<img>`. Spin = a WebGL canvas of the thick silhouette in the slot box; clear around the block is transparent. Video = `<video autoplay playsinline>` with `loop` only if `playback=loop`. Audio = `<audio autoplay>` same `loop`. The first `play()` is **unmuted** at slot `volume/100` (OBS only captures a track that is audible when playback starts). If that play is blocked (`NotAllowedError`), the element mutes and plays again so the picture continues, and the first click or key on the overlay page retries sound. Composer plot preview stays muted. While **Mute preview audio** is on, Overlay preview (`html.is-preview`) plays video and audio muted; OBS stays unmuted. Click-to-unlock does not unmute Overlay preview while that switch is on. Stop pauses media and drops the nodes — do not `load()` an empty `src` (WebView2 crash). Text = `.banner-content` (`.theme-panel` when theme ≠ `plain`) wrapping escaped `.banner-text`; `data-theme` on `.popup`; Pixi `start`/`stop` from embedded `SeshThemes`. Wash = `.wash-panel`; `data-wash` on `.popup`; `start`/`stop` from embedded `SeshWashes`. Overlay loads Pixi only when a theme or wash script is marked `data-pixi="1"`. Group = the group box with member `.popup` children at relative coords. Motion CSS on text, image, gif, and spin: `look.motion` is In and `look.motion_out` is Out (`fade` / `slide` / `scale` / `pop`); `look.motion_ms` is Time (default 200, `0` is a cut); slide uses `look.motion_from` and `look.motion_to` (`top` / `bottom` / `left` / `right`, default bottom, 24px). Video, audio, and a group that contains them are shown at full opacity with no transform before the element is created, because those CSS properties blank the media element. Shared CSS/JS at `/shared/` (banner shell, fonts.css, look.js, themes, washes, vendored Pixi, spin.js, vendored Three). Overlay loads Three with `import()` when a spin is painted. Shipped text themes are `web/shared/themes/<id>/` (`theme.css` required, `theme.js` optional, `theme.json` name). Overlay and composer inject those tags from `GET /api/themes`. The app also reads `%APPDATA%\hesh-ups\themes\<id>\` (next to the DB). Same id replaces the shipped theme. Shipped washes are `web/shared/washes/<id>/` (`wash.css` required, `wash.js` optional, `wash.json` name). Overlay and composer inject those tags from `GET /api/washes`. The app also reads `%APPDATA%\hesh-ups\washes\<id>\`. Same id replaces the shipped wash. Reload Composer, Overlay preview, and the OBS Browser Source after adding a folder. Overlay, composer, and triggers HTML stay embedded. Only these theme and wash folders are read from the data dir. `example.html` beside a theme or wash is a static preview and is not part of the overlay.

---

## Brand

Logo and house chrome. Each text theme defines `--primary` and `--accent`. A text slot can override them.

Wordmark: **hesh** is teal, **ups** is olive (same split as the HU logo). The hyphen is not a third color. Do not paint the name in running prose.

| Name | Hex | Job |
| --- | --- | --- |
| teal | `#008080` | Main. **hesh**. Selection, links, buttons, group chrome. CSS `--accent`. |
| olive | `#7f7f00` | Accent. **ups**. Live mark, connected pill, group members. CSS `--accent2`. |
| platinum | `#d4d8dc` | Details. Pages body text and hairlines. Not admin `--muted` (`#9a9a9a` stays readable on `#282828`). |

---

## Composer

Page `/composer/`. Files: `web/composer/index.html`, `style.css`, `app.js`, plus `/shared/` (banner + themes + Pixi + Iro). Vanilla. **No npm, no bundler, no interact.js.** Pointer events in `app.js`.

Look: **house designer chrome** (same as Border Studio / Show Credits), not a website. Teal selection (`#008080`), olive live/members (`#7f7f00`).

- Tokens on `body.admin`: `--shell #282828`, `--panel #222`, `--lift #3b3b3b`, `--line #4a4a4a`, `--text #e6e6e6`, `--muted #9a9a9a`, `--accent #008080`, `--accent2 #7f7f00`, `--r 3px`. Layers and Properties fill with a slight 135° grade of `--panel`. The plot well stays `#1a1a1a`.
- Segoe UI. `color-scheme: dark`. Full viewport, `overflow: hidden` on `body`. WebView opens maximized (restore size ~1280×800).

### Chrome (three panes + top bar)

```
[ top bar ]
[ layers | canvas (flex) | inspector ]
[ bottom bar ]
```

**Top bar:** brand **file menu**, same on Triggers (`web/shared/menu.js`): one row each for **Composer**, **Triggers**, and **Overlay preview**. The name is **Open window** (`POST /api/view/open`) and uses the tray icon (`tabler-layout-board`, `tabler-app-window`, `tabler-stack-2`). Right-aligned icons are **Open in browser** (`POST /api/view/browser`, `tabler-world`) and **Copy composer URL** / **Copy triggers URL** / **Copy overlay URL** (`tabler-copy`). Then Settings, Help → `POST /api/help`, Close → `POST /api/view/close`, Exit (`tabler-logout`), version. The window row is brand, Collection, Overlay, status, Triggers, Overlay preview, Stop all, and the OBS pill. Collection and Overlay are icon chips on that row (folder in teal, stack in olive). Triggers has the Collection chip only. The canvas row is 720p / 1080p (writes `canvas_w/h`), typed **Width** and **Height** for this overlay’s canvas (same write; **720p** selected only at `1280`×`720`, **1080p** only at `1920`×`1080`); Grid (`tabler-grid-3x3`) and its toggles (thirds, fifths, center, safe — composer-only, not drawn in OBS); Snap (`tabler-magnet`, default on). **Hints** (`tabler-question-mark` only, same box as 720p, right side of the canvas row, default off) is `sessionStorage` `hesh-ups-hints` for this window, not a setting, and it does not change the overlay. The house tip (`#house-tip`) is the name, the key, and one sentence: about 400ms after hover, or at once while Hints is on. One plot legend sits on the letterbox. No native `title` on those controls. No tip while a box or a layer row is dragging, or while a dialog is open. Not on Triggers. Arrow keys nudge the selection 1px (Shift 10px) and PUT on release. Delete and Backspace run Trash when the key is not in a field. Ctrl+D runs Duplicate when that button is enabled and the key is not in a field. Ctrl+V is **Paste** when the key is not in a field: a picture on the clipboard. One selected image or gif gets the file. Any other selection, or none, adds an image slot and then assigns the path. A video, audio file, or URL does nothing. Ctrl+Z undoes the last layout edit (plot drag, nudge, Transform Left/Top/Width/Height, layer reorder, Trash, Group, Ungroup, Duplicate); Ctrl+Y redoes it. One step, in the page, cleared on reload. Writes the old values through `PUT` and overlay `DELETE` (same ids; Group and Duplicate redo do not mint new ones). Undo of a move patches Left/Top/size/z/parent and cannon aim/spread; it does not rewrite the eye or the words. Add slot drops redo. A label that changes the id clears the step. Not a step: the eye, Add slot, label and id, the text editor, theme, media, font, color, motion, Aim / Spread / Density / Speed / Size sliders, 720p / 1080p, collection, Fire, Update, Stop. Ctrl+Z and Ctrl+Y in a field, textarea, or dialog stay with that field. Status can say undone or redone. No undo chrome. Escape closes inline Rename, then a menu, the color pop, a dialog, or the text editor, then Hints, then clears the selection. Bar **Triggers** and **Overlay preview** (`POST /api/view/open`); each carries a **Copy triggers URL** / **Copy overlay URL** icon; **Stop all**; OBS pill (red down / olive up). Pill click opens Settings on OBS. Status line for copy/fire/stop/errors.

**Settings** is a blur modal with left nav, not a workspace tab. **OBS:** host, port, password, live **OBS scene collection** name, lock status (**Lock to …** / **Clear lock**, each asks), OBS canvas size + **Match OBS** (writes `canvas_w/h` from `GetVideoSettings` `baseWidth`/`baseHeight`; disabled if offline), scene checkboxes, stack **Front** / **Back**, **Create / update Browser Source** (asks; names sources, scenes, and the lock; disabled on mismatch). **OK** saves (`PUT /api/settings`) and does not write OBS. **Cancel**, X, Escape, and the backdrop discard. writing `obs_host` / `obs_port` / `obs_password` kicks the websocket so a new password is used immediately. **App:** Run at login; Open at start (Composer, Triggers, Overlay preview); fire token; **Allow other PCs on this network** (off by default; **OK** writes `bind`; applies on next start; needs a token); **Plot name size** (`composer_name_size`, px, default 10, clamped 8–24); **Solo audio** (`solo_audio`, default off); **Canvas background** (`composer_canvas_bg`, default **Black**); **Overlay preview background** (`overlay_preview_bg`, default **Studio navy**); **Mute preview audio** (`overlay_preview_mute`, default off). While that switch is on, Settings shows this PC’s LAN overlay URL and the LAN Triggers dock URL with `?token=`. Each background is **Black**, **Studio navy**, **Checkerboard big**, or **Checkerboard small**. Triggers Settings does not send those keys. While **Solo audio** is on, a successful show of a video, audio, or a group that has one stops the other live video and audio. Text, image, gif, spin, confetti, smoke, hearts, emote, and wash stay. **Update** does not. **Streamer.bot:** host, port, password, and the switches **Twitch**, **YouTube**, **Kick**, **Tips**, **Hardware**, **Other**. The same section is on Triggers. **OK** sends all six. An empty `sb_platforms` paints Twitch, YouTube, and Kick on and does not write until **OK** or the first connected broadcaster. Status is **Connected** or **Disconnected**. Composer has no event picker. **Emotes:** Channel login, **Channel**, **Global**, **Animated**, **Sync emotes**, **Find**, and a preview grid. A tile is on or off. **Sync emotes** runs immediately. On or off is saved with **OK** (`PUT /api/emotes`). **Cancel** drops unsaved on/off. No Connect/Disconnect UI — background reconnect. No scene Switch. OBS pill is **OBS connected** / **OBS offline** / **OBS mismatch**. Mismatch does not block Fire.

**Layers (left ~240px):** slot list, front = high `z`. **Find** at the top of that list hides a row whose label and id do not contain the text. A group stays when a member matches. Clear the field and the full list is back. While the field has text, a row drag does not reorder. The plot does not hide. A hidden row can stay selected. Fire, Update, and Stop stay on the selection. This window only, not a setting. Groups nest members in the list. The kind icon sits in a smaller box than the eye, filled with the slot color, and leads the name. Hide and Lock sit on the right and are plain icons until hover. A chevron on the left of a group row collapses that group (`sessionStorage` `hesh-ups-layers` for the window, not a setting, not per slot). Click selects that slot. Ctrl-click adds or removes one. Drag a row to reorder siblings; a line marks insert-before or insert-after. The middle of a group row sets `parent_id` to that group (a group cannot go inside a group). Dragging a member out to the top list clears `parent_id`. Canvas position stays: `x,y` convert through the parent, then each affected group box becomes the union of its members. Only slots whose `z`, `parent_id`, or `x,y` changed, plus a group whose union changed and any member whose `x,y` moved with that origin, are `PUT`. Eye toggles `enabled`: off hides the box on this overlay (a group hides its members). Fire is 404 when no enabled top-level place remains. **Lock** (`locked` on that placement, default off) is the lock icon on the row, the same size as the eye, not the eye. Open is `tabler-lock-open`. Locked is `tabler-lock`. The word is **Lock**. Pointer drag, arrow nudge, and resize handles do nothing. **Trash** does not take a locked slot or a group with a locked member. **Rename**, the eye, Fire, Update, and Stop still work. A group lock holds the group box. Members keep their own lock. **Overlay** on the top bar, to the right of Collection, is which canvas you are editing. Switching it does not Stop all. The file menu has **New overlay**, **Rename overlay**, and **Delete overlay**. Delete is refused for the last overlay. New copies the canvas size you are looking at and starts empty. **720p** / **1080p** / typed **Width** / **Height** / **Match OBS** write that overlay. **Copy overlay URL** and Overlay preview follow it: the first overlay is `/overlay/`, the others are `/overlay/{id}/`. **+** opens **Add slot**: **New** (text, image, spin, gif, video, audio, confetti, smoke, hearts, emote, wash, one line each) and **Add existing** (slots in this collection that are not on this overlay, with the other overlay names). One slot, one place on an overlay. A group row places the group and its members and keeps their offsets. The same types sit as icon buttons under the list, above Save / Fire. Those buttons wrap onto a second row so every type stays in the pane. Each adds a slot of that type. **Trash** takes the slot off this overlay. If it still sits on another, the status line names it. The last place deletes the slot. Properties shows **Also on** when the slot is on more than this overlay. **text** uses `text_template` `New slot` and `theme` `base`. File types save with empty `media_path` until a file is picked; the row and Media say **Pick a file**, and Fire / Update stay grey. **confetti**, **smoke**, **hearts**, **emote**, and **wash** are top-level only (grey on both add surfaces when a group or member is selected). **wash** uses `theme` `drift`, `playback` `loop`, and `duration_ms` null. **spin** uses empty `media_path`, Playback `once`, and `duration_ms` null. Gif uses its own icon in the layer list (not photo). Smoke uses `cloud-fog`. Spin uses `rotate-3d`. If a group or one of its members is selected, the new slot is a child (`id` `{parent}-{n}`, `x,y` 16, `w,h` 160×80, `duration_ms` null) and the group box refits to the union. Otherwise it is top-level (`label` a unique generated name such as `Soggy Pigeon`, `id` the slug of that label, **`duration_ms` 5000** except wash and spin which are null, `x,y` 80, `w,h` 320×180). Header **Group** wraps every selected top-level slot that can go in (not a group, not a member, not locked, not confetti, smoke, hearts, emote, or wash). One or more. New group slot, generated label. The box is the union of those slots, and each child keeps its place inside it. The group takes the front slot’s `z` and the inspector slot’s `duration_ms` and motion. The group id is the fire URL; each wrapped slot's URL 404s until **Ungroup**. **Ungroup** writes each child to canvas pixels with `parent_id` cleared, then `DELETE`s the group (delete first would remove the children). **Duplicate** (top-level only; `POST /api/slots/{id}/duplicate`) and **Trash** (`DELETE`; group deletes children). Group, Ungroup, Duplicate, and Trash are disabled with no selection. Group is on when every selected slot can be wrapped. Duplicate is off on members and when more than one is selected. Ungroup only on one group. Double-click the label on a row (**Rename**) to edit Label in place. Enter commits, blur commits, Escape restores the saved label and closes. Same save as the inspector Label: a top-level id is the slug and updates as they type; a member keeps its id. A bad, empty, or taken slug, or cancelling the id ask, restores the saved label. One at a time; starting another or changing the selection commits the open one. **F2** starts it when a slot is selected and the key is not in a field or a dialog. The eye, the kind icon, the chevron, and the rest of the row do not. A double-click on a layer row does not open the text editor. A right-click on a layer row or a plot box selects that slot first (plot: the front box, same as a still click) and opens one compact menu: **Hide** or **Show** (one row; Hide while the eye is on), then **Rename** (F2, `tabler-letter-t`, never disabled), then Group, Ungroup, Duplicate, Trash. Disabled items stay in the list so the shape does not change. Duplicate shows Ctrl+D, Trash shows Delete. Empty plot: **Add slot** only (the add dialog). Not Fire / Update / Stop / copy URLs. Not the brand file menu layout. Not the browser menu on a row or the plot; a text field keeps the browser menu. Right-click does not start a drag. `--panel` fill, `--line` border, `--r`, ~28px rows, 16px icon, muted shortcut, hover `--lift`, flip inward at the window edge. Escape, a click outside, or another right-click closes it. Arrow keys move, Enter runs the row. One menu at a time; opening it closes the file menu, and the reverse. Footer strip always shown: **Save** / **Fire** / **Update** / **Stop** / **Copy fire URL** / **Copy update URL**. Stop and Stop all use a square (`tabler-player-stop`). Update and Copy update URL use a pencil (`tabler-pencil`). X is Close. Disabled (grey) with no selection; copy URLs also disabled on members. Empty canvas: **Add slot** opens the add dialog. No fake sample slot. No jb2 visualizers. Text themes are the discovered set: shipped folders plus the data dir `themes\` (same id replaces the shipped theme). Washes are the discovered set: shipped folders plus the data dir `washes\` (same id replaces the shipped wash).

**Canvas (center):** letterboxed `canvas_w`×`canvas_h` (`aspect-ratio` from those numbers, not a hardcoded 16/9). Plot `#stage` paints **Canvas background** (default **Black** `#111`). The letterbox pane `#stage-wrap` stays `#1a1a1a`. Composer opens at **Fit**: the whole canvas sits in `#stage-wrap`. **Fit** on the bottom bar returns there and recenters. A canvas size change (**720p**, **1080p**, typed **Width** / **Height**, **Match OBS**) returns to Fit. Zoom and pan are this window only, not a setting, not saved. They do not change slot pixels, canvas size, or what Fire draws. **100%** is one canvas pixel per CSS pixel. Fit percent is whatever fits. Minus steps out, plus steps in, by a constant factor. Disable minus / plus at the ends. Space + wheel over the plot zooms. Space + drag pans. Wheel without Space does not zoom. Space in a field, textarea, or dialog stays with that control. Hold Space over the plot: hand cursor. At Fit, clip the plot to the canvas. Zoomed out, `#stage` may overflow so off-canvas boxes, handles, and names show on the pasteboard. `#stage-wrap` clips to the pane. `#fx-layer` stays the canvas. Size `#stage` from the zoom. Pan by offsetting it in `#stage-wrap`. No `stage.style.transform`. No `stage.style.zoom`. Overlay preview does not get this bar. **Plot**, not program: enabled slots are dashed boxes. Each selected slot shows its label above the box. No selection means no name. Hover does not show a name. A selected member shows that member's label, not the group's. A selected group shows the group's label, not every member. Eye off hides the box, so there is no name. **GROUP** / **IN** tags stay. **Select** fills that slot (a group fills its members) with overlay content laid out in **canvas pixels** and CSS-zoomed to the letterboxed box (image/gif/video/spin + filled `text_template` + wash; composer samples `{user}` as `Ada`, other `{name}` as the name itself unless the text modal loaded real YouTube fill — Fire still only sends `user=Ada`) so type wrap/shrink matches Overlay. **Live** (`visible`, Fire or HTTP) fills the same way plus the olive live mark. Grid stays teal. Outline, handles, and the name above the box use `look.mark`. Group fill/tags (`GROUP` / `IN {group}`), and inspector group banner are composer chrome — not drawn in OBS. Tray overlay preview is program only (**Overlay preview background** outside OBS, default **Studio navy**; transparent in OBS). Pointer math in **canvas pixels**. Framing grid is SVG on the composer only. Selected box: solid `mark` outline, eight handles (n/s/e/w/nw/ne/sw/se), except a group, which has none. A **confetti** slot, and an **emote** slot whose Style is **Burst**, is a point at Left, Top. **Rain** is a box. The plot draws a dot and a cone in the mark color (fixed radius, about 72 canvas px) with a centerline through the dot along the aim, not a dashed box and not eight handles. 0° points right, clockwise. A new cannon starts at 270° (12 o'clock). Drag the dot to move (snap the point), the cone to aim, either edge knob to set spread from 1° to 180°. The cone is composer chrome and is not drawn on the overlay. Width and height stay stored on a cannon. A **smoke** slot is a point at Left, Top. The plot draws a half-circle in the mark color whose diameter follows **Width** × **Size** (at least 32 canvas px), not a dashed box and not eight handles. Drag the dot to move. Width and height stay stored. Fire of a confetti slot also runs the piece sim on the plot immediately. Fire of a smoke slot runs the cloud on the full plot from the origin. Fire of a hearts slot runs the hearts inside the box. A loop, or a duration, keeps that preview while the slot is visible. Select of a wash slot paints the wash in the box. Fire still owns OBS. Drag move; handles resize. Min size 32×32. Slots may overlap; higher `z` is in front. Pointer down inside the selected slot, on one of its handles, or on its name, belongs to that slot even when a higher box covers the point. The name is a move, including on a cannon, and not aim or spread. A handle that overlaps the name wins. Right-click on the name opens that slot's menu. Movement drags or resizes it. Pointer down outside the selection selects the front box under the cursor. A click that does not move, on a covered spot, selects the front slot. A click is not a drag until the pointer moves 4 CSS pixels; a still click must not change Left / Top. Test the selection's handles before the box underneath. Confetti, and emote Burst, hit as the dot and the cone, not the stored width and height. Smoke hits as the origin half-circle. The same rule for a group and for a member. Hovering a box, or a layer row, paints a solid `--accent` outline on that slot so the plot shows which box a still click will select. The outline sits on top of the plot so a covered slot still shows when its layer row is hovered. Hover does not select, does not save, and does not change the cursor. On an overlap that is the front box; a handle is not a different slot. Do not draw the hover mark on the selected slot. A group row marks the group box, not each member. The eye off hides the box, and a member of a hidden group has no box, so hovering that row marks nothing. Leaving the plot or the row clears the mark. One mark at a time. A double-click on the plot opens the text editor when the front slot under the pointer is text, including a text member: select it so the inspector has `#f-text`, then open that editor. If the editor is already open, leave it. Save and Cancel stay the editor’s buttons. The double-click does not save a move. A group, and any kind that is not text, does nothing. A text slot under a covering box does not open. The hit is the front slot, same as a still click. A double-click on the name does not open the editor and does not rename. A double-click on a layer row does not open the editor. Double-click the label to rename; that editor is not the plot name. Drag, resize, nudge, and Transform may put a top-level box fully or partly outside the canvas, including a box larger than the canvas. Min size stays 32×32. Cannons and smoke origins may sit outside too. A group may hang off the canvas. Members stay pixels inside the group. Overlay and OBS clip to the canvas rectangle. Composer Layers still lists the slot. Fire still runs. Stream shows only the on-canvas part. Dragging a group moves it and does not change width or height. Moving or resizing a member refits the group; pointerup PUTs the member, the group, and the other members. Snap 12px of the moving edges and the slot center to grid lines and to other slot edges/centers when Snap is on. While dragging, update the inspector numbers live; **`PUT /api/slots/{id}` on pointerup** (not per mousemove). Overlay in OBS does not need live follow during drag.

**Bottom bar:** Composer only. `#bar-status` stays on the top bar. Left: canvas size from `state.canvas`, `1920×1080` form. Pointer canvas pixels while the pointer is over the plot; blank when it leaves. Right: zoom out, percent, zoom in, **Fit**. No slider. Buttons are Tabler glyphs (`tabler-minus`, `tabler-plus`, `tabler-aspect-ratio`), same size as the layer tools. Job names are `aria-label` and Hints: **Zoom out**, **Zoom in**, **Fit**.

**Inspector (right ~280px, wider with the window up to about 340px):** slot only. Native collapsible sections (`<details>`), same uppercase chrome as pane titles. Group banner (**Group** / **In group · …**) sits above them when it applies. Order: **Slot** (Label, Id, **Color** — eight `look.mark` swatches for the box outline, handles, and name; all kinds except a group) → kind content (**Text** / **Theme** / **Media** / **Spin** / **Confetti** / **Smoke** / **Hearts** / **Emote** / **Wash**) → **Font** (text only: names in their own face; Size in **pt**, same number as stored `font_size`, a slider plus the number; Weight Regular / Semibold / Bold; Fill, Stroke, and Shadow via vendored Iro pop (box + hue, HEX `#rgb` / `#rrggbb`, **Save**, **Cancel**) plus a HEX field on the row; Stroke w and Shadow w in **px**, a slider plus the number (`0` = no slot shadow); Align (`left` / `center` / `right`) and V align (`top` / `middle` / `bottom`) are segments; Fit including ticker stays a menu) → **Motion** (fireable only: **In**, **Out**, **Time**, **Play**, **Duration**; **From** when In is slide; **To** when Out is slide; not on children; confetti, smoke, hearts, and emote keep Duration and drop In, Out, and Time; wash keeps Duration and drops In, Out, Time, and Play) → **Transform** (Left / Top / Width / Height; confetti, smoke, and emote **Burst**, are Left / Top only; emote **Rain** keeps Width and Height; two-column; top-level numbers are canvas pixels, member numbers are pixels inside the group; a group's Width and Height are read-only; typing a member's Left, Top, Width, or Height refits the group so the union's top-left stays `0,0`; typing updates the box live; **`PUT` on change/blur** / pointerup). **Font**, **Motion**, **Confetti**, **Smoke**, and **Hearts** summaries have a right-aligned **Reset** (Tabler `refresh` icon; section defaults; **Font** is Inter / 24 / Semibold / fill `#ffffff` / stroke `#111111` / stroke w `3` / shadow `#111111` / shadow w `0` / center / middle / shrink, not mark or motion; **Motion** is In fade, Out fade, Time 200, From bottom, To bottom, plus duration file length or 5000; **Confetti** is the eight mark colors, density 80, spread 50, aim 270, speed 900, size 10, playback once, not duration, position, or mark). **Color** has the same **Reset** on its row inside **Slot** (clears `mark` so the id hash is used again). Slot, Text, Theme, Media, and Transform do not. **Slot**, **Text**, **Theme**, **Media**, **Spin**, **Confetti**, **Smoke**, **Hearts**, and **Wash** start open; **Font**, **Motion**, and **Transform** start closed. Open/closed is remembered in `sessionStorage` (`hesh-ups-insp`) for the window, not a setting, not per slot. Type is chosen at add, not in Properties. **Confetti** (open by default): palette of 1–8 colors (same swatch and Iro pop as Fill; HEX is in the pop; add and remove), Density, Spread, Aim, Speed, and Size as a slider plus the number, Playback `once` / `loop`. Gravity and piece life stay in the sim (about 1.6s, pieces tumble and fall). Confetti cannot be grouped. **Smoke** (open by default): Palette, Density, Size (0.25×–4.00×), Width, Turbulence, Lifetime, Playback `once` / `loop`, and **Reset** (gray `#d8d8d8`, density 24, size 100, width 60, turbulence 30, lifetime 4, playback once). The half-circle is the origin. Smoke cannot be grouped. **Hearts** (open by default): 1–6 cards. A folded card shows the drawn heart. Open: **Fill** (1–3 colors, same swatch and Iro pop as Palette; HEX is in the pop), **Direction** (**Up** / **Down** / **Left** / **Right**) when Fill has two or three colors, **Stroke**, **Stroke w**, Density, Speed, Size, Playback `once` / `loop`, and **Reset** (one Classic heart, fill `#ee6b6b`, density 16, speed 480, size 64, playback once). **Add heart** until six. The last heart stays. Hearts cannot be grouped. **Wash** (open by default): the wash list, **Opacity**, **Primary**, and **Accent**. The box is the field. Wash cannot be grouped. Wash has no Playback. **Text** has compact **Text** (click, focus, or a double-click on the plot opens a blur modal: placeholder chips for Fire `{user}` `{amount}` `{message}`, YouTube `{title}` `{channel}` `{playlist_title}` `{ticker}` `{list_id}` `{video_id}`, and a custom name; left source keeps `{placeholders}`; right preview uses the slot look; **Save** writes the template, **Cancel** / Escape / X discard; backdrop click does not close; preview `{user}` is Ada, other keys are the key name unless **YouTube URL or ID** is set and `GET /api/youtube` filled them) + **YouTube URL or ID**. **Theme** is the theme list. When Theme is not Plain, **Primary** and **Accent** sit under it (same Iro pop and HEX field as Fill). Omitted values use that theme’s `--primary` and `--accent`. **Reset** on Primary clears Primary. **Reset** on Accent clears Accent. **Media:** File (pick or drop). Empty is one dashed control, **Pick a file**. With a file, the row shows that name; click or drop replaces it. **Existing** is the menu of files already saved. image/gif/video also **Fit** (**Contain** / **Cover**, a segment). video/audio also Playback (`once` / `loop`, a segment) and Volume. Spin **Media** uses the image library. **Spin** (open by default): **Thickness**, **Spin** (**Spin Y** / **Spin X** / **Tumble** / **Still**), **Speed**. Defaults Thickness `18`, Spin Y, Speed `70`. Volume is a slider plus the number and **%**. A property row is one line: the name, then one control the height of the slider track. A slider's fill shows where the value sits between min and max; the number and its unit sit on the right. Drag the track or type the number. Double-click the track to **Reset** that knob. A menu (Theme, Wash, Weight, Fit, Existing) is a native select in that track. A segment (Align, V align, Playback, Fit, Style, Emotes, In, Out, From, To) is the fixed words in one track, the selected word in accent. Color is a swatch plus HEX on that row. The Iro pop is the same for Fill, Stroke, Shadow, Primary, Accent, confetti and smoke Palette, and hearts Fill and Stroke. It stays open while the color is adjusted. **Save** writes the slot. **Cancel** or Escape restores the hex from when the pop opened. Click outside does not close it. Linger is the word with the checkbox on the right. Text and **YouTube URL or ID** stay stacked: Text opens the editor, and the YouTube name does not fit the name column. Duration and Transform (Left, Top, Width, Height) stay plain numbers on that row, with no fill: duration can be blank, and the canvas is the control for the box. Transform pairs Left with Top and Width with Height. Assigning a video, audio, or gif file sets `duration_ms` to that file’s length. No action strip here. Ctrl+S / Cmd+S still Save. Fire / Update / Stop / copy use that top-level slot’s `links` from `/api/state` (a member uses its parent). Fire POSTs `links.fire` (`user=Ada`, plus `playlist` or `yt` when the saved YouTube string classifies). Update POSTs `links.update` and 409s if that slot is not on air. Copy uses `links.copy_fire` and `links.copy_update` (no `user=Ada`). The compact **Text** field stays short; the modal is the editor. Ctrl+S in the modal Saves without closing. Empty selection: “Select a slot”. OBS credentials and autostart live in Settings, not here. Id is read-only. On a top-level slot it is the label in lowercase with dashes, and it updates as the Label is typed. Members keep `{parent}-{n}` and are not fire links.

If `/api/state` polling fails, a full-window down banner: application not running.

Saving a label that changes the id replaces the slot (old fire URL 404s). Composer asks **Change id**, then **Continue**. Composer and Triggers use that same dialog for confirms, names, and failures. **Delete** is the danger button. Success stays on the status line. Overlay preview has no dialog.

Overlay page: vanilla `web/overlay/index.html` (+ css/js). No frameworks. Transparent in OBS; **Overlay preview background** in tray/browser (`html.is-preview`, default **Studio navy**); not this chrome. An already-open Overlay preview picks up a new `overlay_preview_bg` or `overlay_preview_mute` from the next `config` without a reload. Fill stays under `html.is-preview` with no `!important`.

---

## Triggers

Page `/triggers/`. Files: `web/triggers/index.html`, `style.css`, `app.js`, plus `web/shared/menu.js`. Vanilla. Compact list, not the composer plot. No Pixi. Same file menu as Composer, including Settings. Tabler icons from `/composer/icons.svg`. WebView ~640×760. `GET /board` and `/board/` 301 to `/triggers/`.

List **top-level** slots only (a group is one row; members are not fireable). A slot that is top-level on any overlay in the collection is one row. Disabled slots stay on the list, dimmed; Fire still 404s when no enabled top-level place remains. No rows: **Composer** opens that window (`POST /api/view/open`).

Each row: label + id, live mark from `/api/state` `visible`, **Fire**, **Update**, **Stop**, **Copy fire URL**, **Copy update URL**, **Copy stop URL**. Under those, the slot’s Streamer.bot bindings whose platform switch is on. **Fire all**, the row buttons, and **Fire again** do not read bindings. Copy fire and Copy stop are link icons marked **F** and **S**. Labels do not swap. Fire, Update, and Stop POST that row’s `links.fire`, `links.update`, and `links.stop`. Copy uses `links.copy_fire`, `links.copy_update`, and `links.copy_stop`. Header **Fire all** asks (`Fire all? Every slot that is on will show.`), then POSTs each enabled row’s `links.fire`. **Stop all** does not ask. **Stop all** POSTs state `stop_all`. Header **Streamer.bot import** is the operator path (panel, not Settings): **General pack** or **This slot** (top-level list, including dimmed), then **Copy Streamer.bot import** / **Save Streamer.bot import**. They are not a toggle. Copy fire URL is fallback. No Update all. Status line for copy/fire/update/stop/errors (`Copied Streamer.bot import` / `Saved Streamer.bot import`). Poll `/api/state` (~2s). Under the slot list, **Last fire** lists the newest ok `show` and `update` rows: time, slot, and the vars that arrived. Empty stays empty. **Fire again** POSTs `/api/popup/{id}` or `/api/popup/{id}/update` with those vars. It does not POST `links.fire`. A missing slot has no **Fire again**. The row **Fire** button still POSTs `links.fire` (`user=Ada`). `stop`, `stop_all`, and `yt` stay out of the list. Composer Layers Fire / Update / Stop / copy stays. Update’s icon is a pencil. Stop’s icon is a square. Composer and the file menu do not Copy or Save Streamer.bot import.

If polling fails, a full-window down banner: application not running.

---

## OBS (obs-websocket v5)

OBS is a JSON WebSocket at `ws://{obs_host}:{obs_port}` (default `127.0.0.1:4455`). Same `coder/websocket` as the overlay hub. **No** third-party OBS client library.

**CreateInput** is the v5 request that *creates a source and puts it on a scene*. The “field dump” is `requestData.inputSettings`: the same keys OBS shows in a Browser Source’s properties. We send a full dump so agents do not guess.

### Session

1. Connect. First message is Hello (`op: 0`) with `authentication` challenge if a password is set.
2. Identify (`op: 1`): `{ "rpcVersion": 1 }` plus `authentication` string per [obs-websocket protocol](https://github.com/obsproject/obs-websocket/blob/master/docs/generated/protocol.md#creating-an-authentication-string) when Hello included a challenge.
3. Identified (`op: 2`). Then send `op: 6` Request messages: `{ "requestType", "requestId", "requestData" }`.
4. Drop / fail Identify → mark disconnected, backoff reconnect (1s, 2s, 5s, cap 15s). Tray + composer pills follow that flag.

### Requests we use

| `requestType` | When |
| --- | --- |
| `GetSceneList` | scene checkboxes; `scenes[].sceneName` |
| `GetCurrentSceneCollection` | lock compare; `currentSceneCollectionName` |
| `GetVideoSettings` | `baseWidth` / `baseHeight` for **Match OBS** |
| `GetInputList` | find `Hesh Ups · {overlay label}` by `inputName` |
| `CreateInput` | name missing; `sceneName` is the first attached scene |
| `SetInputSettings` | name exists and `inputKind` is `browser_source` |
| `GetSceneItemList` | each scene, before attach/remove |
| `CreateSceneItem` | checked scene that does not already have the Browser Source |
| `RemoveSceneItem` | unchecked scene that still has it |
| `SetSceneItemIndex` | **Front** (top) or **Back** (bottom) |

If the name exists as a **different** kind → HTTP `409` `{"error":"input exists, not browser_source"}`. Do not overwrite a mic.

### Browser Source `inputSettings` (the dump)

Use this object for both Create and Set. `width` / `height` follow the live canvas. `url` is `http://127.0.0.1:` plus the port this process is listening on when `obs_host` is loopback. If `obs_host` is another machine, `url` is this PC’s LAN IPv4 plus that live port. A port saved in settings applies on the next start; Create / update before that still points OBS at the live port.

```json
{
  "url": "http://127.0.0.1:18745/overlay/",
  "width": 1920,
  "height": 1080,
  "css": "body { background-color: rgba(0,0,0,0) !important; margin: 0; overflow: hidden; }",
  "shutdown": false,
  "restart_when_active": false,
  "reroute_audio": true,
  "fps": 30,
  "fps_custom": false,
  "webpage_control_level": 1
}
```

| Field | Why |
| --- | --- |
| `url` | overlay (trailing slash) |
| `width` / `height` | canvas pixels — OBS source must match or layout is wrong |
| `css` | transparent page; OBS default CSS is a white body |
| `shutdown: false` | keep the WS alive when the source is not visible |
| `restart_when_active: false` | do not reload and drop popups on scene switch |
| `reroute_audio: true` | “Control audio via OBS” so video/audio is not “silent” |
| `fps` / `fps_custom` | 30; do not invent 60 unless asked |
| `webpage_control_level` | `1` = limited (no OBS remote from the page) |

`CreateInput` `requestData`:

```json
{
  "sceneName": "<first attached scene>",
  "inputName": "Hesh Ups · Main",
  "inputKind": "browser_source",
  "sceneItemEnabled": true,
  "inputSettings": { }
}
```

`sceneName`: first name in the attach list. If OBS has zero scenes → `503`. `inputName` is `Hesh Ups · {overlay label}` for each overlay. Never `SetCurrentSceneCollection`.

`SetInputSettings` `requestData`:

```json
{
  "inputName": "Hesh Ups · Main",
  "overlay": true,
  "inputSettings": { }
}
```

`overlay: true` merges; we still send the full dump.

`POST /api/obs/browser-source` refreshes scenes + video settings + current scene collection, checks the lock, then GetInputList, Create or Set per overlay, then attach/remove per `obs_attach_scenes` and `SetSceneItemIndex` per `obs_stack`. `503` if disconnected. `409` `obs_scene_collection` if locked to a different set. One input per overlay; no auto show/hide. No scene switch. Overlay rename does not delete leftover OBS inputs.

Not in product: OBS hotkeys, Media Sources, auto hide of this source, vendor requests, scene Switch.

---

## Systray

Embedded `cmd/hesh-ups/icon.ico` (from `just icon` / `assets/logo.png`) for the tray notification glyph. Exe PE icon is `rsrc_windows_amd64.syso`. WebView windows use that PE icon (`WindowOptions.IconId`, not the default app glyph). Caption and page `<title>` are `Composer | Hesh Ups`, `Triggers | Hesh Ups`, `Overlay preview | Hesh Ups`. Menu items set Tabler `.ico` from `cmd/hesh-ups/icons/` via `MenuItem.SetIcon`. Overlay page has no chrome icons.

- **Composer** — **Open window**. WebView `http://127.0.0.1:{port}/composer/` (maximized, restore ~1280×800), caption `Composer | Hesh Ups`; tray start if `open_composer`
- **Triggers** — **Open window**. WebView `http://127.0.0.1:{port}/triggers/` (~640×760), caption `Triggers | Hesh Ups`; tray start if `open_triggers`
- **Overlay preview** — **Open window**. WebView `/overlay/` (1280×720 unless canvas fits), caption `Overlay preview | Hesh Ups`; tray start if `open_overlay`

**Open in browser** for those three URLs is the file menu, not a tray submenu.
- **OBS: connected** / **OBS: disconnected** — label
- **Streamer.bot: connected** / **Streamer.bot: disconnected** — label under the OBS line, disabled, `world.ico`
- **Run at login** — checkable; same as settings `autostart`
- **Open data folder** — Explorer on `%APPDATA%\hesh-ups`
- **Exit** — stop HTTP, close DB, quit

Tooltip: `hesh-ups` + version.

Open window must not freeze the rest of the menu: `Run()` blocks that window’s goroutine only.

---

## Build

Windows. `just build` → one exe (overlay + composer + triggers compiled in). `just test` runs verification (below). First run creates the DB and `media/`. Packaging: [LAYOUT.md](LAYOUT.md).

---

## Verification (Clanker)

`just test` is `go test ./...` (and `go vet`). It starts the app `Serve` on `127.0.0.1:0` with a temp DB. No `httptest`. Use the same `embed.FS` as production.

`go test` MUST NOT `exec` `hesh-ups.exe`, start systray, open WebView, or `Listen` on `:18745`. Live OBS (R11) skips when a test builds the server **without** a real OBS connection (`obs: false`). A live check is only the tray already on `http://127.0.0.1:18745`. Health up → use it; never start a second. Health down → skip live check (`go test` is enough); do not `just run` to fill the desk. If the Meat Bag asked you to start it, stop that same process when you are done. Do not restart because a Clanker shell died. Do not leave it running. Do not copy AppData. Do not set `HESH_UPS_DB` or `HESH_UPS_HTTP`. Do not bind another port.

`just test` must fail if any required case fails.

### R1 — start

**Given** a temp DB and the app server  
**When** `GET /api/health`  
**Then** 200, `"ok": true`, `"db": true`, `"version"` set

### R2 — seed slot

**Given** health ok  
**When** `PUT /api/slots/logo` with a valid image slot (test fixture file copied into `media/`)  
**Then** `GET /api/state` lists `logo` with `visible: false`

### R3 — fire

**Given** slot `logo`  
**When** `POST /api/popup/logo`  
**Then** state has `visible: true` for `logo`; `events[0].action` is `show` and `result` is `ok`; a WebSocket client that connected before the fire received `type=show` and `slot=logo`

### R4 — stop

**Given** `logo` visible  
**When** `POST /api/popup/logo/stop`  
**Then** `visible: false`; latest event `stop`; WS received `type=stop`

### R5 — stop all

**Given** two visible slots  
**When** `POST /api/popup/stop_all`  
**Then** both `visible: false`; event `stop_all`; WS `type=clear`

### R6 — duration

**Given** slot with `duration_ms: 200` or fire `?duration_ms=200`  
**When** fired and 400ms pass  
**Then** `visible: false` and a `stop` event exists

### R7 — restart timer

**Given** visible slot with duration 500ms  
**When** fired again at t=300ms  
**Then** still visible at t=600ms from first fire; stopped after 500ms from second fire

### R8 — unknown slot

**When** `POST /api/popup/nope`  
**Then** 404 `{"error":"unknown_slot"}`; no show event with `result=ok`

### R9 — invalid slot id

**When** `PUT /api/slots/Not Valid`  
**Then** 400

### R10 — token

**Given** settings `token=secret`  
**When** fire without token  
**Then** 401  
**When** fire with `?token=secret`  
**Then** 200

### R11 — OBS optional

**Given** OBS not running  
**Then** health `"ok": true`, `"obs": false`; `GET /api/state` `obs.connected` is false and `obs.scene_collection` is `""`; `POST /api/obs/browser-source` is 503

**Given** OBS running with websocket (manual / optional job)  
**Then** health `"obs": true`; `GET /api/obs/scenes` lists scenes, `canvas` `baseWidth`/`baseHeight`, and `scene_collection`

### R12 — snapshot on WS connect

**Given** `logo` visible  
**When** a new WS client connects  
**Then** it receives `config` then `snapshot` whose `visible` list includes `id` `logo`

### R13 — DB override

**Given** two temp DB files A and B  
**When** server A is seeded with `logo`; server B opens B empty  
**Then** B has no `logo` slot — data does not leak across DB files

### R14 — text template

**Given** slot `follow` with `text_template` `Thanks {user}!`, `media_kind` `text`  
**When** `POST /api/popup/follow?user=Ada`  
**Then** response `"text": "Thanks Ada!"`; WS `show` has the same `text`; state `visible` true

**When** `POST /api/popup/follow` with no `user`  
**Then** `"text": "Thanks !"` (missing key empty)

### R15 — reject empty slot

**When** `PUT /api/slots/empty` with `media_kind=text` and empty `text_template`  
**Then** 400

**When** `PUT /api/slots/img` with `media_kind=image` and empty `media_path`  
**Then** 200

**When** `POST /api/popup/img`  
**Then** 400

### R16 — loop max duration

**Given** slot with `playback=loop`, `duration_ms=200`  
**When** fired  
**Then** WS `show` has `"playback":"loop"`; after 400ms `visible` is false and a `stop` event exists

### R17 — play-once ended

**Given** slot `clip` with `playback=once`, `duration_ms` null, `media_kind=video`, fixture file in `media/`  
**When** fired (`show` has `seq` N), then the test WS client sends `{"type":"ended","slot":"clip","seq":N}`  
**Then** `visible` is false and WS received `stop`

**When** fired (seq N), retriggered (seq N+1), then `ended` with `seq` N arrives  
**Then** still visible (stale `ended` ignored)

**When** `ended` arrives with no `seq` or a mismatched slot  
**Then** no stop

**Given** the same slot with `duration_ms` set  
**When** fired, then `ended` with matching `seq`  
**Then** still visible until the duration timer stops it

### R18 — reserved id

**When** `PUT /api/slots/stop_all`  
**Then** 400

### R19 — media upload

**Given** the handler and a tiny PNG in the test request  
**When** `POST /api/media` multipart field `file`  
**Then** 200 `path` and `kind=image`; `GET /media/{path}` returns the bytes

**When** `POST /api/media` with `file` named `../x.png` or a `.exe`  
**Then** 400 `bad_media`

### R20 — volume on show

**Given** slot with `volume` 40  
**When** fired  
**Then** WS `show` has `"volume":40`

### R21 — sticky restore

**Given** a sticky slot (`duration_ms` null) fired and still visible  
**When** a new handler opens the **same** DB  
**Then** `/api/state` has that slot `visible: true` and a WS snapshot lists it

**Given** a slot fired with `duration_ms=200`  
**When** a new handler opens the same DB after stop  
**Then** it is not visible

### R22 — disabled slot

**Given** slot `logo` with `enabled` false  
**When** `POST /api/popup/logo`  
**Then** 404 `unknown_slot`

### R23 — error envelope

**When** `POST /api/popup/nope`  
**Then** body has both `error` and `message` keys

### R24 — update

**Given** slot `follow` with `text_template` `Thanks {user}!` fired with `?user=Ada` (`seq` N)  
**When** `POST /api/popup/follow/update?user=Bea`  
**Then** 200, state `text` is `Thanks Bea!`, `visible` true; latest event `action` is `update`; WS `type=update` with `text` `Thanks Bea!` and `seq` N

**When** that slot is not visible  
**Then** `POST /api/popup/follow/update` is 409 `{"error":"not_visible"}`; no `show`

**When** `POST /api/popup/nope/update`  
**Then** 404 `unknown_slot`

### R25 — YouTube fill

**Given** a stub Invidious on `127.0.0.1:0` and slot `credits` with template `{playlist_title}: {ticker}`  
**When** `POST /api/popup/credits?playlist=PLabcdefghijklm`  
**Then** 200, `text` includes the playlist title and `title by channel` items joined with ` • `

**Given** slot `now` with `youtube` `dQw4w9WgXcQ` and template `{title} by {channel}`  
**When** `POST /api/popup/now` (no query)  
**Then** 200, text from oEmbed

**When** `POST /api/popup/now?yt=dQw4w9WgXcQ&title=Mine`  
**Then** `{title}` stays `Mine` (query wins)

**When** `POST /api/popup/follow?user=Ada` and the slot has empty `youtube`  
**Then** no outbound fetch; `{user}` still fills

**When** `GET /api/youtube?url=dQw4w9WgXcQ` against the oEmbed stub  
**Then** 200 with `title` / `channel` / `video_id`; overlay does not show

**When** `GET /api/youtube` with no `url`  
**Then** 400 `invalid_slot`
