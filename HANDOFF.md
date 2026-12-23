# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

A later Clanker has no chat. Each item names files, tests, and the traps. `go test` is the check. Live tray on `http://127.0.0.1:18745` only if health is already up; do not start a second. Product copy in `docs/SPEC.md` and the matching page under `docs/md/` when it ships. Tests that already grep HTML/JS live in `cmd/hesh-ups/api_test.go` (string contains, not a browser). Same style.

Stay copy already shipped: popup, banner, Duration. Spec **Slot playback and stop**, Composer Motion helpers, Fire status, and the operator pages use that language. Later items keep it.

## Gift bomb

Decided. Not built.

Streamer.bot sends both events for one Twitch bomb. [v0.2.3](https://docs.streamer.bot/changelogs/v0.2.3): a targeted gift is `Twitch.GiftSub`; one random gift is `Twitch.GiftSub`; two or more gifts fire `Twitch.GiftBomb`, and unless ignored the per-recipient `Twitch.GiftSub` events also fire. `sbClient.dispatch` in `cmd/hesh-ups/sb_listen.go` matches `source` and `type` only. Spec **Streamer.bot events** says there is no dedupe. A bomb of 10 with both events bound on Triggers therefore Fires `Twitch · GiftBomb` once and `Twitch · GiftSub` ten times.

Catalog fill is already split in `sbCatalog` / `sbFill` (`cmd/hesh-ups/sb_catalog.go`): GiftSub `{user}` is `recipient.name`, `{gifter}` is `user.name`, `{amount}` is `1`; GiftBomb `{user}` is `user.name`, `{amount}` is `total`. Picker labels stay `Twitch · GiftSub` and `Twitch · GiftBomb` (`sbLabel`). Composer has no picker.

The websocket GiftSub payload carries `fromCommunitySubGift` (same fact as the trigger `%fromGiftBomb%`) and `communitySubGiftCount`. GiftBomb carries `total` and `recipients`. Kick `GiftSubscription` / `MassGiftSubscription` and YouTube `MembershipGift` / `GiftMembershipReceived` have no from-bomb flag. This item does not touch them.

**Skip bomb GiftSubs**

- Bind `Twitch · GiftSub` on a slot. A targeted gift (`fromCommunitySubGift` false) Fires that slot. One random gift (`fromCommunitySubGift` true, `communitySubGiftCount` 1) Fires that slot.
- Same GiftSub binding. A bomb (`fromCommunitySubGift` true, `communitySubGiftCount` 2 or more) does not Fire and does not Stop. No `show` / `stop` row for those GiftSubs.
- Bind `Twitch · GiftBomb`. The bomb Fires once with `{amount}` = `total`. The GiftSub events from that bomb stay skipped.
- GiftSub bound and GiftBomb not bound: the bomb is silent on that slot. Bind GiftBomb if bombs should show.
- Missing `communitySubGiftCount` does not skip. Skip only when `fromCommunitySubGift` is true and the count is an integer `>= 2`.
- Fetch URL `/api/popup/{id}` is unchanged. A Streamer.bot action that Fetch-URLs on GiftSub still Fires. This skip is websocket dispatch only.
- Kick and YouTube gift events keep firing as they do today.

**Files:** `cmd/hesh-ups/sb_listen.go` (`dispatch`: drop a bomb GiftSub before the Stop/Fire loops). `cmd/hesh-ups/sb_catalog.go` only if a tiny helper belongs next to `sbFill`; do not change GiftSub/GiftBomb fill paths. Not `cmd/hesh-ups/web/triggers/` (picker names stay). Not Kick or YouTube catalog rows. When it ships: `docs/SPEC.md` **Streamer.bot events** (replace “There is no dedupe” with this skip), `docs/md/triggers.md`, `docs/md/streamerbot.md`.

**Tests:** `go test`. Extend `TestSBDispatch` in `cmd/hesh-ups/api_test.go` with `fakeSB` `push`, `bindSB`, and `waitShown`. Prove: GiftSub `fromCommunitySubGift` false shows; GiftSub `fromCommunitySubGift` true and `communitySubGiftCount` 1 shows; GiftSub `fromCommunitySubGift` true and `communitySubGiftCount` 10 does not show; GiftBomb `total` 10 shows. `TestSBFill` still owns Raid/Cheer/Chat/SuperChat fill; add GiftSub and GiftBomb fill there if it is not already asserted.

Rejected. Do not bring these back:

- Skip bomb GiftSubs only when a GiftBomb binding exists
- Keep firing both GiftBomb and the per-recipient GiftSubs
- Skip every `fromCommunitySubGift` GiftSub, including a single random gift
- Same skip on Kick or YouTube in this item
- Rename `Twitch · GiftSub` or `Twitch · GiftBomb`
- Dedupe Fetch URL, or drop GiftBomb itself
- Change GiftSub `{user}` from the recipient to the gifter
- Mix in `isTest`, minimum, or cooldown

## LAN overlay

Decided. Not built.

Default listen stays `127.0.0.1`. That was a conscious choice. Dual PC is the other desk: Hesh Ups on the game PC, OBS on the stream PC. The stream PC cannot load `http://127.0.0.1:{port}/overlay/`. Mix It Up documents the same split: replace localhost with the host PC LAN IP, allow the overlay port on the private network, do not port-forward to the internet.

Today `run` listens on `setting("bind")+":"+setting("port")` (`cmd/hesh-ups/main.go`). `Serve` stores `ln.Addr().String()` in `httpAddr` (`cmd/hesh-ups/http.go`). `defaultSettings` bind is `127.0.0.1` (`cmd/hesh-ups/db.go`). `PUT /api/settings` already accepts `bind` and answers `bind/port apply on next process start` (`handleSettings`). Composer and Triggers Settings → **App** never show bind (`#set-app` in `cmd/hesh-ups/web/composer/index.html` and `cmd/hesh-ups/web/triggers/index.html`). Token is `#app-token`. Empty token means localhost is open. Spec **Settings** **App** today: Run at login; Open at start; fire token; Plot name size; Solo audio; Canvas background; Overlay preview background.

Auth today: `authed` / `tokenOK` wrap only `/api/popup/...` fire, update, stop, and stop_all. Spec **HTTP API**: health, state, slot CRUD, collection CRUD, settings, overlay, `/ws`, `/media/`, `/composer`, `/triggers` do not check the token because bind is localhost. `GET /api/settings` (`handleGetSettings`) returns every `defaultSettings` key except `schema_version`, including `obs_password` and `token`.

`/api/state` builds fire links from `linkOrigin()`, which is `"http://" + s.httpAddr`. After a listen on `0.0.0.0`, that address is `0.0.0.0:{port}` (or `[::]:{port}`). Overlay URLs do not use that: `overlayListenURL` always writes `http://127.0.0.1:` plus `listenPort()`. `POST /api/obs/browser-source` feeds that into `ensureNamedBrowserSource` (`cmd/hesh-ups/obs.go`). Composer **Copy overlay URL** uses `location.origin` (`origin()` in `cmd/hesh-ups/web/composer/app.js`). File-menu copy uses `location.origin + "/" + surface + "/"` (`cmd/hesh-ups/web/shared/menu.js`). Tray **Open window** uses `httpBase` (`cmd/hesh-ups/tray.go`). **Open in browser** uses `handleViewBrowser`. Both are `"http://" + setting("bind") + ":" + setting("port")`. Spec **Systray** already names those windows `http://127.0.0.1:{port}/...`. Streamer.bot Import uses `linkOrigin()` in `buildImport` (`cmd/hesh-ups/streamerbot.go`). Fire on Composer and Triggers POSTs through `heshPopupPost`, which keeps only the path and query on the page origin. **Copy fire URL** uses `heshPopupAbs`, which keeps the absolute host from `/api/state`.

Overlay (`cmd/hesh-ups/web/overlay/`) loads `/overlay/`, `/shared/` (fonts, themes, washes, Pixi), `/ws`, then `media_url` (`/media/...`) and emote URLs (`/emotes/...`) from the websocket. Triggers (`cmd/hesh-ups/web/triggers/app.js`) boots with `GET /api/settings`, then `GET /api/state?scope=fireable`. It also calls `/api/popup/...`, `/api/slots/{id}/sb`, `/api/streamerbot/events`, and `/api/view/open`. Icons are `/composer/icons.svg`. Docs already say paste **Copy triggers URL** into OBS **Docks → Custom Browser Docks** (`docs/md/triggers.md`, `docs/md/composer.md`).

If bind becomes `0.0.0.0` with no other change, copied fire URLs and Import become `http://0.0.0.0:...`, tray windows try `http://0.0.0.0:...`, and the whole desk is on the LAN.

The product word is **Allow other PCs on this network**. The settings surface does not say Bind or `0.0.0.0`.

**Allow other PCs on this network**

- Settings → **App**, on Composer and Triggers, after **Token**. Off by default. **OK** writes `bind` `127.0.0.1` or `0.0.0.0`. No new settings key. Change still applies on next process start. The hint says to restart Hesh Ups.
- Turning it on with an empty token does not save. Token stays the existing `#app-token` field. Empty token stays allowed while the switch is off.
- While it is on, a request whose `RemoteAddr` is not loopback may reach `/overlay/`, `/shared/`, `/media/`, `/emotes/`, `/ws`, and token-gated `/api/popup/...`. Overlay, media, fonts, emotes, and `/ws` stay tokenless so the OBS Browser Source can load them. Composer HTML, settings, slot/collection CRUD, media upload, emote sync, Streamer.bot import/save, OBS helper, `/api/quit`, `/api/health`, and view open/close/browser stay loopback-only. `GET /api/settings` stays loopback-only.
- Triggers as an OBS Custom Browser Dock on the stream PC is the extra LAN page. A non-loopback `/triggers/` needs the same token as fire URLs (`?token=`). That dock also needs non-loopback `GET /api/state?scope=fireable` with the same token, token-gated `/api/popup/...`, `/shared/`, and `GET /composer/icons.svg`. Loopback Triggers stays as today. Settings **OK**, Streamer.bot binding writes, Import, and `/api/view/open` stay loopback-only, so a LAN dock can Fire and cannot open the desk. Today Triggers boot calls `GET /api/settings`; a LAN dock must boot without that secret dump. Do not invent a second Triggers page.
- Local tray **Open window**, **Open in browser**, Overlay preview, this-PC **Copy overlay URL**, and this-PC **Copy triggers URL** stay `http://127.0.0.1:{live port}/...`. The URL host is `127.0.0.1`. `setting("bind")` is the listen address only.
- When the switch is on, Settings shows the LAN overlay URL for the other PC: this PC’s LAN IPv4, live port, `/overlay/` or `/overlay/{id}/`. Also show the LAN Triggers dock URL with `?token=`. No helper for that LAN IPv4 exists yet. Do not copy `0.0.0.0`. Do not follow the request Host header (`linkOrigin` already refuses that).
- **Create / update Browser Source**: if `obs_host` is loopback, keep writing `overlayListenURL` (`127.0.0.1`). If `obs_host` is another machine, write the LAN overlay URL. OBS on this PC still uses localhost. `obs.go` `session` already dials `obs_host`.
- Streamer.bot Import and this-PC **Copy fire URL** stay `127.0.0.1`. The brain on this PC is the product path. `linkOrigin` must keep emitting `127.0.0.1` for those copies even when the listener is `0.0.0.0`.
- Hint: allow this port on a Private network. Do not forward it on the router. Do not require Run as administrator.
- Firewall allow is a Windows prompt / operator step. This item does not add a firewall helper.

**Files:** `cmd/hesh-ups/db.go` (bind default stays `127.0.0.1`). `cmd/hesh-ups/main.go` (listen address still `bind:port`). `cmd/hesh-ups/http.go` (`handleSettings` bind write; loopback gate on `Handler`; `overlayListenURL` stays loopback for local OBS; `linkOrigin` must not emit `0.0.0.0`; `handleViewBrowser` host stays `127.0.0.1`). `cmd/hesh-ups/tray.go` (`httpBase` host stays `127.0.0.1`). `cmd/hesh-ups/obs.go` (Browser Source URL: loopback OBS vs remote `obs_host`). `cmd/hesh-ups/web/composer/index.html` and `cmd/hesh-ups/web/triggers/index.html` (App checkbox). `cmd/hesh-ups/web/shared/menu.js` (`settingsPayload` / load of the switch). `cmd/hesh-ups/web/triggers/app.js` only so a LAN dock can boot without `GET /api/settings`. LAN IPv4 for the Settings URL: new helper next to `listenPort` in `http.go` only if that address cannot be read without one. When it ships: `docs/SPEC.md` Defaults Bind, HTTP API token paragraph, Settings App, OBS Browser Source `url`; `docs/md/obs.md`, `docs/md/http.md`, `docs/md/running.md`, `docs/md/composer.md`, `docs/md/triggers.md`. Leave `cmd/hesh-ups/web/overlay/` as the OBS page. Leave Streamer.bot Import URL host on `127.0.0.1`. Leave obs-websocket bind. Leave App without a port field.

**Tests:** `go test`. Keep `testSrv` / `serveTest` on `127.0.0.1:0`. Never `:18745`. Extend `TestGetSettings` in `cmd/hesh-ups/api_test.go`: default `bind` is `127.0.0.1`; PUT `bind=0.0.0.0` with empty token does not save; PUT `bind=0.0.0.0` with a token saves and returns `bind/port apply on next process start`; PUT `bind=127.0.0.1` still saves with empty token. `TestObsStatusAndOverlayURL` still expects `overlayURL()` on `127.0.0.1`. `TestR10Token` still owns fire-token. Composer and Triggers HTML contain **Allow other PCs on this network** (`mustRead` of `web/composer/index.html` and `web/triggers/index.html`, same as the other App chrome greps). A listen on `0.0.0.0:0` may prove a non-loopback `/composer/` is refused and `/overlay/` is allowed; skip that listen if the box has no LAN IPv4. Do not start tray or WebView.

Rejected. Do not bring these back:

- Default listen on `0.0.0.0`
- A raw Bind text field, or the strings `0.0.0.0` / Bind on the settings surface
- LAN with the current “token only on fire URLs” rule
- Composer, Settings, CRUD, upload, quit, or `GET /api/settings` on the LAN
- Copied URLs, tray windows, or local OBS sources using `0.0.0.0` or the request Host
- Streamer.bot Import switched to the LAN IP in this item
- Token on `/overlay/` in this item
- Run as administrator as the LAN path
- Router port-forward, UPnP, or internet exposure
- Auto-writing a Windows Firewall rule
- Mixing Gift bomb, pause/skip/mute, or 7TV into this item

## Canvas size

Decided. Not built.

Canvas size is per overlay (`overlays.canvas_w` / `canvas_h`). Composer canvas row (`.bar-canvas` in `cmd/hesh-ups/web/composer/index.html`) has **720p** (`#btn720`) and **1080p** (`#btn1080`). Those PUT `/api/settings` with `canvas_w`, `canvas_h`, and `overlay_id` (`cmd/hesh-ups/web/composer/app.js`). Settings **Match OBS** (`#obs-match` in `cmd/hesh-ups/web/shared/menu.js`) writes the same keys from OBS `baseWidth` / `baseHeight`. Bottom bar `#plot-size` already shows `state.canvas` as `1920×1080`. `handleSettings` (`cmd/hesh-ups/http.go`) parses those keys and calls `setCanvasOverlay` (`cmd/hesh-ups/db.go`). `setCanvasOverlay` turns `w <= 0` into 1920 and `h <= 0` into 1080. There is no typed size on the canvas row. Transform **Width** / **Height** (`f-w` / `f-h`) are the slot box, not the canvas. The API already accepts portrait: `TestCollections` PUTs `1080`×`1920`. A size change already returns the plot to Fit (`plotFit` when `state.canvas` changes). Slot `x,y,w,h` stay put.

The product words on the canvas row are **Width** and **Height**. Keep **720p**, **1080p**, and **Match OBS**.

**Typed canvas Width and Height**

- Canvas row shows **Width** and **Height** for this overlay’s canvas, filled from `state.canvas`. Typing a positive integer pair and committing writes that overlay through the same PUT `/api/settings` path as **720p**, including `overlay_id` from `heshOverlayID`.
- **720p** still writes `1280`×`720`. **1080p** still writes `1920`×`1080`. **Match OBS** still copies OBS canvas. After any of those, or a typed write, the fields show the new size.
- Portrait `1080`×`1920` is a typed size. No extra preset button.
- Empty, not an integer, or `<= 0` does not write. Do not let `setCanvasOverlay` turn a typed `0` into 1920×1080.
- A size change returns to Fit, same as **720p**. Slot boxes stay where they are. Overlay preview and OBS pick up the new canvas from the next `config` (`broadcastConfig` already runs after settings).
- **Create / update Browser Source** still uses that overlay’s canvas. The Meat Bag still runs it after a size change if the OBS source should match.
- **720p** is selected only when the canvas is `1280`×`720`. **1080p** only when `1920`×`1080`. Today the class is width-only (`state.canvas.w === 1280` / `1920`), so a typed `1280`×`1920` would light **720p**. Fix that with this item.
- Hints on **Width** and **Height**: Sets this overlay's canvas. Same sentence as **720p**.
- These fields are the canvas. Transform **Width** / **Height** stay the slot box.

**Files:** `cmd/hesh-ups/web/composer/index.html` (Width and Height on `.bar-canvas`). `cmd/hesh-ups/web/composer/app.js` (read, PUT, fill, 720p/1080p selected state, Hints). `cmd/hesh-ups/http.go` / `cmd/hesh-ups/db.go` only if a typed `<= 0` can still reach `setCanvasOverlay`. When it ships: `docs/SPEC.md` canvas row, Canvas size change, Settings canvas keys; `docs/md/composer.md` (canvas row copy and Hints table). Leave Transform `f-w` / `f-h`. Leave Match OBS in `menu.js` except that the new fields must show the size it wrote. Leave overlay pages. Do not add a canvas max. Match OBS already writes whatever OBS reports.

**Tests:** `go test`. Composer HTML contains canvas **Width** and **Height** (`mustRead` of `web/composer/index.html`, same as the other Composer chrome greps in `cmd/hesh-ups/api_test.go`). Keep `TestCollections` PUT `1080`×`1920`. Keep `TestOverlays` PUT with `overlay_id` writing that overlay and leaving the first overlay. Add a PUT of a typed pair that is not 720p or 1080p and assert `/api/state` canvas. PUT `0` or a non-integer does not change the stored size.

Rejected. Do not bring these back:

- A 1080×1920 preset button
- Dropping **720p**, **1080p**, or **Match OBS**
- Scaling or moving slots when the canvas changes
- Reusing Transform **Width** / **Height** as the canvas fields
- A new settings key besides `canvas_w` / `canvas_h`
- Canvas size on Triggers

## Mute preview audio

Decided. Not built.

Composer plot video is already silent (`v.muted = true` in `fillBox`, `cmd/hesh-ups/web/composer/app.js`). Overlay Fire starts video and audio unmuted so OBS captures the track (`el.muted = false` then `play()` in `cmd/hesh-ups/web/overlay/app.js`). `TestOverlayPlaybackLocks` in `cmd/hesh-ups/api_test.go` locks that: `el.muted = true` appears once, and only in the `NotAllowedError` fallback. Overlay preview is the same page with `html.is-preview` (`previewOn` after `detectOBS`). Overlay preview therefore plays desk sound today. Spec **Overlay** Sound: Composer preview is silent; Overlay preview may need a click. Settings → **App** on Composer (`#set-app`) already has **Solo audio**, **Canvas background**, and **Overlay preview background**. Those keys are Composer-only. Triggers **App** does not show them. Overlay `config` already carries `overlay_preview_bg`; an already-open Overlay preview applies it without a reload (`applyPreviewBg`).

The product word is **Mute preview audio**. Saved Settings → **App** checkbox. Composer only. Off by default.

**Mute preview audio**

- Settings → **App** on Composer, after **Overlay preview background**. Off by default. **OK** saves it. Triggers **App** does not show it, same as **Solo audio**.
- While it is on, Overlay preview (`html.is-preview`) plays video and audio muted. OBS Browser Source stays unmuted. First `play()` in OBS still starts unmuted.
- Composer plot stays muted either way. This switch does not unmute the plot.
- An already-open Overlay preview picks up a change from the next `config`, same as **Overlay preview background**. No reload.
- Overlay preview in a normal browser is also `is-preview`. Same mute.
- Click-to-unlock (`unlockAudio`) must not unmute Overlay preview while this is on.
- Settings key `overlay_preview_mute` (`1` / `0`, default `0`) sits next to `overlay_preview_bg` in `defaultSettings` (`cmd/hesh-ups/db.go`). `handleSettings` drops keys that are not in `defaultSettings`. `setting()` already falls back when the row is missing. `GET /api/settings` returns every `defaultSettings` key except `schema_version`. Overlay `config` carries `overlay_preview_mute` next to `overlay_preview_bg`. No schema bump.
- `TestOverlayPlaybackLocks` must keep proving the OBS path starts unmuted. A second `el.muted = true` is allowed only on the preview path.

**Files:** `cmd/hesh-ups/db.go` (`defaultSettings` `overlay_preview_mute`). `cmd/hesh-ups/http.go` (`handleSettings` / `handleGetSettings` pick the key up from `defaultSettings`; `config` JSON). `cmd/hesh-ups/web/composer/index.html` (App checkbox). `cmd/hesh-ups/web/shared/menu.js` (`settingsPayload` / load, Composer-only like `overlay_preview_bg`). `cmd/hesh-ups/web/overlay/app.js` (mute only when preview is on and the setting is on). When it ships: `docs/SPEC.md` Settings App, settings table, Overlay Sound; `docs/md/composer.md`, `docs/md/overlay.md`. Leave Triggers `index.html`. Leave Composer plot `v.muted = true`. Leave OBS playback unmuted. Do not start OBS playback muted.

**Tests:** `go test`. New assertions next to `TestSoloAudio` / `TestCanvasOverlayPreviewBg` in `cmd/hesh-ups/api_test.go`: default `overlay_preview_mute` is `0`; PUT `1` saves; Composer HTML contains **Mute preview audio** after **Overlay preview background**; Triggers HTML does not; `menu.js` reads the Composer checkbox. Overlay JS greps: preview path can mute; OBS path still has unmuted first `play()`. Update `TestOverlayPlaybackLocks` so the OBS lock still holds.

Rejected. Do not bring these back:

- Muting the OBS Browser Source
- Muting Composer plot as this item (already muted)
- A tray mute, a per-slot mute, or **Solo audio** as the mute
- Showing the checkbox on Triggers
- Starting OBS `play()` muted
- Session-only mute that **OK** does not save

## Image fit

Decided. Not built.

Image, gif, and video fill the slot box with `object-fit: contain`. Overlay: `.slot img, .slot video` in `cmd/hesh-ups/web/overlay/style.css`. Composer plot: `.box-fill img, .box-fill video` in `cmd/hesh-ups/web/composer/style.css`. Overlay `fillKind` creates the `<img>` / `<video>`. Composer `fillBox` does the same. Text **Fit** is `look.fit` (`shrink` / `wrap` / `ellipsis` / `ticker`) on text slots only. There is no image fit knob. Media inspector today is file, Existing, Opacity, and on video Playback and Volume (`inspSec("media")` in `cmd/hesh-ups/web/composer/app.js`). `look.opacity` already lives on image, gif, and video; other kinds drop it in the slot PUT (`stripOpacity` in `cmd/hesh-ups/http.go`).

The product words are **Contain** and **Cover**. Default **Contain**.

**Contain and Cover**

- Image, gif, and video Media inspector gets **Fit** with **Contain** and **Cover**. **Contain** is the default and matches today: the whole picture sits in the box. **Cover** fills the box and crops the overflow.
- Overlay, Composer plot, snapshot, and `show` apply the saved value. Old slots with no key stay **Contain**.
- Look key `media_fit`: `contain` (default) or `cover`. Not `look.fit`. Text **Fit** stays shrink / wrap / ellipsis / ticker. `validLook` still owns text `fit`.
- Save drops `media_fit` on kinds that are not image, gif, or video, same idea as `stripOpacity`. Omitted marshals as contain, same idea as omitted `opacity` 100.
- Emote pieces stay `object-fit: contain` (`.slot img.emote-piece`). Audio has no picture.
- No crop rectangle, no drag-to-reframe, no Stretch / Fill.

**Files:** `cmd/hesh-ups/look.go` (`Look`, `UnmarshalJSON`, `MarshalJSON`, `norm`, `empty`, `validLook`, strip on other kinds). `cmd/hesh-ups/http.go` (strip on save next to `stripOpacity`). `cmd/hesh-ups/web/overlay/style.css` and `cmd/hesh-ups/web/overlay/app.js` (apply on slot img/video). `cmd/hesh-ups/web/composer/style.css` and `cmd/hesh-ups/web/composer/app.js` (Media **Fit**, plot fill). When it ships: `docs/SPEC.md` look table; `docs/md/composer.md` image / gif / video rows. Leave text `look.fit` and `look.js` text Fit. Leave emote-piece CSS. Leave wash, confetti, smoke, hearts.

**Tests:** `go test`. PUT image `media_fit` `cover` roundtrips on `/api/state` and overlay `show`. PUT `cover` on a text or confetti slot drops the key. Unknown value is `400`. Composer JS contains **Contain** and **Cover**. Overlay and Composer apply `cover` on slot img/video. Extend `TestLookRoundtrip` or `TestOpacity` in `cmd/hesh-ups/api_test.go`; HTML/JS greps stay string contains.

Rejected. Do not bring these back:

- Reusing text `look.fit` for pictures
- Stretch, Fill, or a crop rectangle
- Cover as the default
- Fit on audio, emote, wash, or confetti
- Changing emote-piece `object-fit`

## Text shadow

Decided. Not built.

Font inspector is Fill, Stroke, Stroke w (`inspSec("font")` in `cmd/hesh-ups/web/composer/app.js`). `look.stroke_w` `0` means no stroke. `applyLook` in `cmd/hesh-ups/web/shared/look.js` writes fill and `webkitTextStroke` on `.banner-text`. It does not write `text-shadow`. `measureKey` caches shrink/ticker size from font, weight, `stroke_w`, fit, box, and text. `.banner-text` overflow is hidden in `applyLook`. Some themes already set `--theme-text-shadow` on `.banner-text` (`cmd/hesh-ups/web/shared/themes/trace/theme.css` and the same family). Composer **Primary** / **Accent** already work as: omitted uses the theme; a set value wins. Font **Reset** is `resetLookKnobs`.

The product words are **Shadow** (color) and **Shadow w** (blur). **Shadow w** `0` means no slot shadow.

**Shadow and Shadow w**

- Font section, after Stroke w: **Shadow** (same color pop as Fill and Stroke) and **Shadow w** (slider plus number, px). **Shadow w** `0` is no slot shadow.
- Overlay and Composer `applyLook` write `text-shadow` on `.banner-text` when **Shadow w** is above 0: offset 0, blur = Shadow w, color = Shadow. No X/Y offset knobs.
- **Shadow w** `0` or omitted leaves theme CSS `text-shadow` alone. **Shadow w** above 0 wins over the theme, same idea as Primary over theme CSS.
- `measureKey` includes Shadow w so shrink and ticker remeasure when blur changes.
- Font **Reset** restores Shadow default and Shadow w `0`.
- Shadow w range follows Stroke w: 0–20. Default Shadow color `#111111`, default Shadow w `0`.
- `.banner-text` overflow hidden can clip a large blur. Keep the text in the box; do not invent a second overflow mode in this item.
- Look keys `shadow` (`#rgb` / `#rrggbb`) and `shadow_w` (0–20). Other kinds drop these keys on save. Text only.

**Files:** `cmd/hesh-ups/look.go` (`Look`, marshal/unmarshal, `norm`, `validLook`). `cmd/hesh-ups/web/shared/look.js` (`applyLook`, `measureKey`). `cmd/hesh-ups/web/composer/app.js` (Font rows, `lookFromForm`, `resetLookKnobs`, slider default, persist ids). When it ships: `docs/SPEC.md` look table and Font inspector; `docs/md/composer.md` text Font row; `docs/md/themes.md` if it needs the slot-wins sentence. Leave theme CSS files. Leave Stroke and Stroke w. Leave wash and hearts Stroke.

**Tests:** `go test`. PUT text with `shadow` and `shadow_w` roundtrips; `shadow_w` `0` omits or stores no shadow; bad color is `400`; image slot drops the keys. Composer JS contains **Shadow** and **Shadow w**. `look.js` writes `text-shadow` and `measureKey` includes `shadow_w`. Extend `TestLookRoundtrip` in `cmd/hesh-ups/api_test.go`.

Rejected. Do not bring these back:

- Shadow X / Y offset knobs
- Replacing theme `--theme-text-shadow` when Shadow w is 0
- Shadow on image, video, or wash
- A second outline instead of blur
- Mixing this into Stroke w

