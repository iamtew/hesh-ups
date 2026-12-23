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

