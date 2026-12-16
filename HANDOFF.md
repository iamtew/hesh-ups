# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

A later Clanker has no chat. Each item names files, tests, and the traps. `go test` is the check. Live tray on `http://127.0.0.1:18745` only if health is already up; do not start a second. Product copy in `docs/SPEC.md` and the matching page under `docs/md/` when it ships. Tests that already grep HTML/JS live in `cmd/hesh-ups/api_test.go` (string contains, not a browser). Same style.

Rename, Plot name, and Keys have shipped.

Side-chat dispatch. One chat per item. Start a wave when the previous wave has committed. Code files do not overlap inside a wave. `docs/SPEC.md` and `docs/md/composer.md` do: merge them.

1. **Lock** and **Last fire** — shipped
2. **Multi-select** and **Export** — shipped
3. **Opacity** and **Solo audio** — shipped
4. **Play** — shipped
5. **Paste** — shipped
6. **Time left** — shipped
7. **Find** — shipped
8. **Smoke** — shipped
9. **Hearts** — shipped

**Lock** before **Multi-select** so nudge and Trash skip a locked slot in that same pass. **Opacity** before **Play** so the plot fill already has solidity. **Last fire** before **Solo audio** so both can edit `show` in that order. **Export** and **Solo audio** before **Find** so the file menu and Settings are in `index.html` before the layer field. **Smoke** before **Hearts** so the confetti look path gained a kind before the heart list landed on that switch.

**Multi-select** is the only item that changes `sel` from one id. **Lock** is not the eye. **Last fire** does not change the Ada sample on Fire. **Play** does not Fire. **Solo audio** stops video and audio only. **Time left** is not chat, goals, or a second duration. **Export** does not switch the active collection.

---

## Last fire

Shipped.

`event_log` keeps 500 rows. `recentEvents` puts the newest 50 on `GET /api/state` as `events` (`Event`: `id`, `ts`, `action`, `slot_id`, `detail`, `result`). `logEvent("show")` and `logEvent("update")` in `slots.go` pass an empty detail. Stop stores a reason in `detail`. YouTube failures log action `yt`. Triggers never reads `events`. Fire on Composer and Triggers posts `links.fire`, which is `user=Ada` and no other samples.

**Last fire** is a list on Triggers of the newest ok `show` and `update` rows. Each row shows the time, the slot, and the vars that arrived. **Fire again** posts `/api/popup/{id}` (or `/update`) with those vars. It does not post `links.fire`.

- The list sits on Triggers, under the slot list. It does not replace a slot row. Empty stays empty. No second log table.
- `show` and `update` write the vars into `detail` on the ok row. Stop keeps using `detail` for its reason. `stop`, `stop_all`, and `yt` stay out of this list.
- **Fire again** is only on an ok `show` or `update`. A missing slot does not invent a fire.
- The Fire button on a slot row still posts `links.fire` (`user=Ada`).

**Files:** `cmd/hesh-ups/slots.go` (`logEvent` detail on show and update), `cmd/hesh-ups/web/triggers/app.js` and `index.html` (the list and **Fire again**), `docs/SPEC.md` (`event_log`, Triggers), `docs/md/triggers.md`. Not `links.fire`.

**Tests:** `go test`. `api_test.go`: a fire with a query var comes back in `events[0].detail`; Triggers HTML has **Fire again** and does not wire it to `links.fire`.

Rejected. Do not bring these back:

- Replaying through `links.fire`.
- Logging failed fires in this item.
- A Keyboard Shortcuts dialog, or changing Copy fire URL.

---

## Export collection

Shipped.

`POST /api/collections/{id}/duplicate` (`duplicateCollection` in `collections.go`) copies slots, placements, canvas, and the OBS scene collection lock into a new collection and does not activate. The file menu row is **Duplicate collection** (`file-col-dup` in `web/composer/index.html` and `web/triggers/index.html`). Media files live in `media/` next to the DB and are shared by every collection. Paths on the slot are relative.

**Export** writes one file the Meat Bag saves: that collection's rows plus the media bytes those slots reference. **Import** adds a collection from that file and does not switch.

- Both sit in the file menu with the collection rows, on Composer and Triggers. **Export** is this collection. **Import** asks for the file.
- Copy the slots the way `duplicateCollection` copies them. Include only media paths those slots use, not the rest of `media/`.
- **Import** does not call `POST /api/collections/{id}/activate`. A taken label gets the same suffix duplicate already uses (`copy`, then `copy 2`).
- Bad or truncated file: `400`, nothing written.

**Files:** `cmd/hesh-ups/collections.go`, `cmd/hesh-ups/http.go` (routes next to duplicate), both `index.html` file menus, `web/shared/menu.js` if the click is shared, `docs/SPEC.md` collections, `docs/md/composer.md` and `docs/md/triggers.md`. Not `handleActivateCollection`.

**Tests:** `go test`. `api_test.go`: export then import round-trips a slot and its media path; the active collection id is unchanged; Triggers and Composer menus both have **Export** and **Import**.

Rejected. Do not bring these back:

- Exporting the whole `media/` folder or the sqlite file.
- Switching to the imported collection.
- A cloud account or a second backup folder in AppData.

---

## Lock

Shipped.

The eye is `enabled` on the placement (`placements.enabled`). Off hides the box and fire skips it. Drag, nudge, and resize write `x,y,w,h` on that placement. `sel` is one id. Schema is `schema_version` `7`. A newer file than the exe refuses to start.

**Lock** keeps a finished box from moving. The eye still hides. Fire still fires.

- A control on the layer row, not the eye. The word is **Lock**. Locked shows on that row. One placement, this overlay. A slot that is **Also on** another overlay is not locked there.
- Pointer drag, arrow nudge, and resize handles do nothing while locked. **Trash** does not take a locked slot. **Rename**, the eye, Fire, Update, and Stop still work.
- Persist it on the placement, next to `enabled`. Default unlocked. A new column is the next schema migration.
- Group lock locks the group box. Members keep their own lock.

**Files:** placement save in `cmd/hesh-ups/db.go` (migration from schema 7), `cmd/hesh-ups/web/composer/app.js` (row, drag, nudge, resize, Trash), `docs/SPEC.md` placements and Layers, `docs/md/composer.md`. Not `enabled`. Not `look.mark`.

**Tests:** `go test`. `api_test.go`: a locked placement round-trips; composer script refuses drag, nudge, and Trash while locked; the eye attribute stays `data-eye`.

Rejected. Do not bring these back:

- Using the eye as the lock.
- A lock that blocks Fire or Hide.
- Lock as a `look` knob.

---

## Find

Shipped.

The layer list is every slot on this overlay (`web/composer/app.js`, the list of `.row`). Settings → Emotes already has **Find** for that grid. The plot draws every enabled slot. Selection is `sel`.

**Find** filters the layer list. Same word as Emotes.

- A text field at the top of the layer list. Rows whose label and id do not contain the text are hidden. Clear the field and the full list is back. While the field has text, a row drag does not reorder. The row being renamed stays visible.
- The plot does not hide. A hidden row can stay selected. Fire, Update, and Stop stay on the selection.
- This window only. Not a setting, not the database. Not on Triggers.

**Files:** `cmd/hesh-ups/web/composer/index.html` and `app.js`, `docs/md/composer.md`, `docs/SPEC.md` Layers. Not `web/triggers/`. Not `defaultSettings`.

**Tests:** `go test`. `api_test.go` greps the layer-list **Find** field and that the filter reads label and id. Emotes **Find** stays.

Rejected. Do not bring these back:

- Filtering the plot or the Triggers list in this item.
- A saved search.

---

## Play

Shipped.

Motion is `look.motion`, `motion_out`, `motion_ms`, `motion_from`, `motion_to`. The overlay applies them with `data-motion` and `--motion-ms` in `web/overlay/app.js` and `web/overlay/style.css`. Composer selection fills the box in canvas pixels and does not play that entrance. Fire posts `links.fire` and `broadcastLive`.

**Play** runs In, then Out, on the plot fill of the selected slot. OBS does not see it.

- The button is on the Motion section. The word is **Play**. It is not **Overlay preview** and not **Fire**.
- Reuse the overlay motion attributes on the composer fill. Do not post `links.fire`, do not call `broadcastLive`, do not start `duration_ms`.
- Confetti and emote have no In/Out. **Play** stays off for those. A group plays the group box, not each member.
- One play at a time. Starting another, or changing selection, stops the one on the plot.

**Files:** `cmd/hesh-ups/web/composer/app.js` and `style.css`, `docs/SPEC.md` Motion, `docs/md/composer.md`. Not `web/overlay/app.js` except reading the attributes it already sets. Not `slots.go` `show`.

**Tests:** `go test`. `api_test.go` greps **Play** inside the motion section and that the handler does not reference `links.fire`.

Rejected. Do not bring these back:

- Naming it Preview.
- Playing the entrance by firing the slot.
- A loop of the motion.

---

## Paste

Shipped.

`uploadPickedFile` in `web/composer/app.js` POSTs the file to `POST /api/media` (`handleUpload`) and calls `assignMedia` on `sel`. It returns without uploading when nothing is selected. Drop only hits `.file-drop`. `addSlot("image")` creates an image slot. Clipboard today is `navigator.clipboard.writeText` for copy URLs.

**Paste** takes a picture on the clipboard into Media.

- Ctrl+V. No new button. The word is **Paste**.
- An image or gif is selected: same path as a picked file (`POST /api/media`, then `assignMedia`).
- Nothing selected, or the selection is not image or gif: `addSlot("image")`, then assign the uploaded path. `uploadPickedFile` must not be the only caller, because it bails when `sel` is empty.
- A video, audio, or URL on the clipboard does nothing. Text in the clipboard stays with the field that has focus (`typingTarget`).

**Files:** `cmd/hesh-ups/web/composer/app.js`, `docs/md/composer.md` Keys, `docs/SPEC.md` Media. Not a new upload route. `handleUpload` stays.

**Tests:** `go test`. `api_test.go` greps a paste handler that posts `/api/media` and can `addSlot("image")` when the selection is not an image or gif.

Rejected. Do not bring these back:

- Paste as a new slot kind.
- A URL drop that downloads a file.
- Replacing video or audio from the clipboard.

---

## Opacity

Shipped.

`Look` in `look.go` has no opacity field. Omitted look keys use `defaultLook`. Other kinds drop knobs that are not theirs on save. Overlay fade is `opacity` in `web/overlay/style.css` on `.popup` for In and Out (`--motion-ms`). Confetti and emote pieces set their own opacity in `web/shared/confetti.js` and `web/shared/emotes.js`. Volume is the slider pattern in the inspector (`sliderRow`).

**Opacity** is how solid the slot is on stream. 0–100. Omitted means 100, so a saved slot does not change.

- Inspector slider, same row shape as Volume. The word is **Opacity**. Text, image, gif, and video only.
- The plot fill and the overlay popup use that number under the motion fade. Motion still fades to hidden. Piece sims do not read it.
- Stored on `look`. A kind that is not those four drops it on save, same as the other foreign knobs.
- Default 100. **Reset** on Font does not have to clear it. It is not a Font knob.

**Files:** `cmd/hesh-ups/look.go`, `cmd/hesh-ups/web/composer/app.js`, `cmd/hesh-ups/web/overlay/app.js` and `style.css` (the slot, not the In/Out rule), `docs/SPEC.md` look table, `docs/md/composer.md`. Not `confetti.js`. Not `emotes.js`.

**Tests:** `go test`. `api_test.go`: omitted stays fully visible; `40` round-trips on an image; a confetti save drops it; composer has an **Opacity** slider.

Rejected. Do not bring these back:

- Opacity as a second Time or a second In.
- Per-piece opacity on confetti or emote.
- A default other than fully visible.

---

## Multi-select

Shipped.

`sel` in `web/composer/app.js` is one id or null. A click sets it. Escape clears it after Rename, a menu, a dialog, the text editor, and Hints. The plot draws one name, and only for `sel`. SPEC already says a later multi-select shows each selected slot's name. Nudge, Trash, Group, Ungroup, Duplicate, and Rename assume one slot. One undo step (`dropRedo`).

**Multi-select** selects more than one slot. Ctrl-click adds or removes one. Snap lines a box up.

- Ctrl-click adds or removes a slot. A click without Ctrl is one slot. Escape clears the set when it would have cleared `sel`.
- Each selected slot shows its name. That is the rule already written for this case.
- Arrow nudge and **Trash** apply to the set. A locked slot is skipped.
- **Group** wraps every selected top-level slot that can go in. The box is their union.
- **Rename**, F2, **Ungroup**, and **Duplicate** stay disabled when more than one is selected.

**Files:** `cmd/hesh-ups/web/composer/app.js` and `style.css` (names), `docs/SPEC.md` selection and Canvas, `docs/md/composer.md`. Not a new server route. Not Triggers.

**Tests:** `go test`. `api_test.go` greps Ctrl-click adding to the selection, and that Group stays disabled when the selection is more than one. The single-select plot-name grep stays true for one slot.

Rejected. Do not bring these back:

- **Align** buttons. Snap is the way to line boxes up.
- Distribute.
- A marquee that replaces click.
- Shift-click as the multi-select gesture.

---

## Time left

Shipped.

`renderTemplate` fills `{identifier}` from the fire vars. A missing key becomes an empty string. Duration is `duration_ms` on the fireable slot. The overlay does not tick a clock. Text editor chips insert `{user}`, `{amount}`, `{message}`, and the YouTube names.

**Time left** paints the remaining whole seconds on a text slot while it is on screen.

- The chip in the text editor is **Time left**. The mark it inserts must survive `renderTemplate`. It is not a `{placeholder}` and not a query key.
- The overlay replaces that mark with the remaining whole seconds, once a second, starting at Fire. Blank or zero duration: the mark stays blank. Stop clears it with the slot.
- The clock is local to the overlay. Streamer.bot still decides when to fire. `duration_ms` is still the wall-clock stop.
- Groups: the mark is on a text member. The group's duration is the clock, because that is the fireable duration.

**Files:** `cmd/hesh-ups/web/composer/app.js` (text editor chip), `cmd/hesh-ups/web/overlay/app.js` (the tick), `renderTemplate` only to keep the mark, `docs/SPEC.md` text fill, `docs/md/composer.md`. Not a new slot kind. Not `yt.go`.

**Tests:** `go test`. `api_test.go`: the chip text **Time left** is in the composer; a template that contains the mark is not emptied by `renderTemplate`; overlay script ticks the mark and does not read chat.

Rejected. Do not bring these back:

- Counting up, a goals bar, or a donation total.
- A `{name}` Streamer.bot is expected to send.
- A second duration field.

---

## Solo audio

Shipped.

Several slots may be live at once. `show` in `slots.go` does not stop another slot. Video and audio use `volume`. `hide` takes one slot down. Settings keys live in `defaultSettings` (`db.go`). `handleSettings` drops a key that is not in that map. Triggers Settings must not wipe a composer-only key: `fillSettings` and the payload in `web/shared/menu.js` already gate `composer_name_size` on the field being present. Default for a new on/off app setting follows `composer_snap` (`1` / `0`).

**Solo audio** is off until the Meat Bag turns it on. While on, a successful show of a video or audio slot stops the other live video and audio slots.

- Settings → **App**. The words are **Solo audio**. Default off. **OK** writes it. **Cancel** discards. Triggers has no field, so Triggers **OK** must not send the key.
- On a successful `show` only. Update does not stop the others. Text, image, gif, confetti, and emote stay up. A group counts as sound when a member is video or audio, and the other sound slots stop. The group that just fired stays.
- Use `hide` for those other slots. Do not invent a second stop.
- Off means today's overlap, including stacked audio.

**Files:** `defaultSettings` and `handleSettings`, `slots.go` `show`, `web/shared/menu.js`, Composer settings in `web/composer/index.html`, `docs/SPEC.md` settings and playback, `docs/md/composer.md`. Not Triggers `index.html` except leaving the field out.

**Tests:** `go test`. `api_test.go`: default off; PUT round-trip; with it on, firing a second audio slot stops the first; an image stays; Triggers HTML has no **Solo audio**; a Triggers-shaped settings PUT does not clear the key.

Rejected. Do not bring these back:

- Stopping text, image, gif, confetti, or emote.
- On by default.
- One-slot-at-a-time for every kind.

---

## Streamer.bot events

Shipped.

Hesh Ups dials Streamer.bot’s WebSocket server from the tray process and dispatches matching events into the existing `fire` and `hide`. Streamer.bot stays the brain for rules (minimum viewers, queues, cooldowns). This path is the straight case: this event, this slot, Fire or Stop. The Fetch URL import is unchanged.

No `@streamerbot/client`. No npm. Same `github.com/coder/websocket` as OBS. The listener lives in the process, so it keeps running while Composer and Triggers are closed.

### Connection

Settings → **Streamer.bot**, on Composer and Triggers, same nav pattern as OBS. Both **OK** buttons send the keys. **Cancel** discards.

| key | default | meaning |
| --- | --- | --- |
| `sb_host` | `127.0.0.1` | |
| `sb_port` | `8080` | |
| `sb_password` | empty | cleartext, same as `obs_password`. Empty is valid |
| `sb_platforms` | empty | JSON object. Keys `twitch`, `youtube`, `kick`, `tips`, `hardware`, `other`. Values `"1"` / `"0"`. Empty means not saved yet |

Switches, those words: **Twitch**, **YouTube**, **Kick**, **Tips**, **Hardware**, **Other**. Tips is Streamlabs, StreamElements, Ko-fi, Tipeee, Patreon, DonorDrive, Fourthwall, Throne, Pally, Treat Stream, Shopify. Hardware is Elgato, MIDI, VTube, Voicemod, Pulsoid, HypeRate, Obsbot, Meld. Other is everything else that is not those three platforms (OBS, Stream Deck, commands, files, speech, quotes, crowd control, system).

While `sb_platforms` is empty, behave as Twitch, YouTube, and Kick on, and Tips, Hardware, and Other off. Do not persist that. On the first successful `GetBroadcaster`, if the key is still empty, persist the connected ones among Twitch, YouTube, and Kick. If none of those three are connected, persist those three on. Tips, Hardware, and Other stay off. A later `GetBroadcaster` must not overwrite a non-empty value. **OK** writes the six switches even when the Meat Bag changed nothing, and that counts as saved.

Host, port, or password on **OK** reconnects, same kick as `obs_host` / `obs_port` / `obs_password`. A platform change resubscribes. Backoff matches OBS: 1s, 2s, 5s, cap 15s.

Hello with no `authentication` object: do not send Authenticate. Hello with a challenge: `secret = base64(sha256(password + salt))`, then `authentication = base64(sha256(secret + challenge))`, UTF-8, salt and challenge as Hello sent them. Wrong password stays disconnected. Do not send `DoAction`, `SendMessage`, credits, or `GetActiveViewers`. Send `GetEvents`, `GetBroadcaster`, `Subscribe`, and `UnSubscribe` only. The path is `/`. No endpoint field.

On each connection, `GetEvents` and `GetBroadcaster` finish before the first `Subscribe`. `Subscribe` adds. A resubscribe `UnSubscribe`s the previous set, then `Subscribe`s the current set. Never `*`.

Subscribe the union of bindings on the **active collection** whose platform switch is on. No bindings, or every binding is on a platform that is off: send nothing. Resubscribe after reconnect, after **OK**, after a binding change, and after `activateCollection`. Category spelling follows the keys the last `GetEvents` returned (`twitch` vs `Twitch`). If that list has not arrived, use the Subscribe examples (`Twitch`, `YouTube`, `Kick`).

The settings section has a status hint, the same words as OBS: **Disconnected** or **Connected**. It reads `streamerbot.connected` on `/api/state`.

Tray item under the OBS line, disabled, same as OBS. Titles `Streamer.bot: connected` and `Streamer.bot: disconnected`. Health gains `"streamerbot": true|false` next to `"obs"`. `/api/state` gains `streamerbot: {connected}`.

Drop does not Stop live slots.

### Bindings

A slot may have several. Each one is an event plus **Fire** or **Stop**. Sub, ReSub, and Gift Sub can share one graphic. A second slot can use the same event.

Schema 9. New table `sb_bindings` (`id` integer primary key, `collection_id`, `slot_id`, `source`, `type`, `action` `fire|stop`, `reward_title` text default `''`). Newer than 9 refuses to start. Deleting a slot or a collection deletes its rows. `duplicateCollection` copies them onto the new collection and does not activate. Export and import carry them on the collection pack. Import still does not activate, so it does not change the live subscription.

Top-level fireable slots only, groups included. A member is `404` `unknown_slot`.

Reward redemptions (`Twitch.RewardRedemption`, `Twitch.AutomaticRewardRedemption`, `Kick.RewardRedemption`) store **Reward title** on that binding. Empty title is `400`. Match is trimmed, case-insensitive, exact against `data.reward.title`. "Hydrate" does not match "Hydrate me". Two redemptions on one slot need two bindings.

Same slot, source, type, action, and reward title again is `400`. The same event may still exist once as Fire and once as Stop. A `reward_title` on an event that is not a redemption is stored as `''`.

One event can match many bindings. Run every match: all **Stop** bindings first, then all **Fire** bindings. Within that, slot id order, then binding id. A slot with both on the same event ends visible. **Fire all**, the row **Fire** / **Update** / **Stop**, and **Fire again** do not read bindings.

Routes, product rules in Go:

- `POST /api/slots/{id}/sb` JSON `source`, `type`, `action`, `reward_title` → the row.
- `PUT /api/slots/{id}/sb/{bindingId}` changes `action` and `reward_title`.
- `DELETE /api/slots/{id}/sb/{bindingId}` removes that binding, not the slot.

Unknown event (not in the shipped catalog, and not in the last `GetEvents`) is `400`. A catalog event is allowed while disconnected.

`/api/state` slots include `streamerbot`: `[{id, source, type, action, reward_title, label}]` for the active collection. `label` is the catalog label (`Twitch · Raid`). Members omit it.

Dispatch calls `fire` or `hide` in process. Do not HTTP-loopback to `/api/popup`. The URL token is not checked. `fire` already rejects a disabled slot. A failed fire does not retry and does not write a `show` row. `hide` on a slot that is not up is the no-op it already is. Stop’s `detail` is `sb:` plus source and type (`sb:Twitch.Raid`).

`isTest` Fires and Stops. `isFromSharedChatGuest` Fires and Stops. No minimum viewers, bits, months, or cost. No cooldown.

A platform switch that is off does not delete bindings and does not dispatch them. The Triggers list does not paint those lines. Ticking the platform again shows them. No dimmed row, and no extra word for the hidden ones.

A Fetch URL action on the same event still Fires too. The second show restarts the slot. Say that in `docs/md/streamerbot.md`. Do not try to dedupe.

### What an event fills

Mapped alerts use this table. Other keys are not filled. `{user}` empty when the name is missing. Amounts are base-10 integers. Run `leftoverPlaceholder` before `fire`, same as Fetch URL.

| Event | user | amount | message | also |
| --- | --- | --- | --- | --- |
| Twitch.Raid | `raider.name` | `viewers` | | |
| Twitch.Follow | `user.name` | | | |
| Twitch.Sub | `user.name` | `durationMonths` | | `tier` = `subTier` |
| Twitch.ReSub | `user.name` | `cumulativeMonths` | resub text | `tier` = `subTier` |
| Twitch.GiftSub | recipient `user.name` | `1` | | `gifter` = gifter display name, `tier` = `subTier` |
| Twitch.GiftBomb | gifter `user.name` | `total` | | `tier` = `subTier` |
| Twitch.Cheer | `user.name`, empty when `anonymous` | `bits` | `text` | |
| Twitch.RewardRedemption | `user.name` | `reward.cost` | `userInput` | title match |
| Twitch.AutomaticRewardRedemption | `user.name` | `reward.cost` | `userInput` | title match |
| YouTube.SuperChat | author display name | amount | comment | |
| YouTube.SuperSticker | author display name | amount | | |
| YouTube.NewSponsor | author display name | | | |
| YouTube.MembershipGift | gifter display name | count | | |
| YouTube.GiftMembershipReceived | recipient display name | | | `gifter` |
| YouTube.NewSubscriber | author display name | | | |
| Kick.Follow | `user.name` | | | |
| Kick.Subscription | `user.name` | months | | |
| Kick.Resubscription | `user.name` | months | text | |
| Kick.GiftSubscription | recipient | `1` | | `gifter` |
| Kick.MassGiftSubscription | gifter | count | | |
| Kick.RewardRedemption | `user.name` | cost | user input | title match |

Pin the real JSON keys from the Streamer.bot schema in `sb_catalog.go`. A wrong key is a catalog fix, not a second mapper. There is no `Kick.Raid` in that schema. Do not invent one.

Every other event, including chat messages, whispers, present viewers, and goals, is **More**. Generic fill, first hit wins:

- user: `data.user.name`, else `data.user.displayName`, else `data.raider.name`, else `data.sender.name`, else empty. Never `broadcaster`.
- amount: `viewers`, `bits`, `total`, `cumulativeMonths`, `durationMonths`, `reward.cost`, `cost`, `amount`.
- message: `userInput`, `text`, `message`, `comment`, `systemMessage`.

Generic fill does not set `tier` or `gifter`. `GoalProgress`, `HypeTrainUpdate`, and `ViewerCountUpdate` restart the slot on every tick when bound to Fire. That is what the Meat Bag picked. Do not add a cooldown.

### Picker

Triggers row only. Composer has the Settings section and no picker. Under the row’s Fire / Update / Stop, list that slot’s bindings. Each line shows the catalog label, the word **Fire** or **Stop**, and the reward title when it has one. **Trash** on the line removes the binding, not the slot. Adding defaults to **Fire**. The line can switch to **Stop** (the PUT). A redemption asks for **Reward title** before the row is saved.

The add control is a Tabler plus, `aria-label` **Add Streamer.bot event**. The picker is not a `<select>` of the whole catalog.

The binding line shows **Fire** and **Stop** together, both always visible. The chosen one is selected. It does not flip its label between those words, and it is not a second copy of the row’s Fire or Stop button. The row buttons still do that job now.

- **Find**, same word as the layer list and Emotes.
- **On a slot** first, when this collection already has a binding whose platform switch is on. That event can be added to another slot. Hidden platforms stay out of this group too.
- Then one group per platform switch that is on. Alerts from the table above, then a **More** disclosure. Chat, whispers, present viewers, and goals are under **More**, not hidden.
- Switched-off platforms are absent here, and their lines are absent on the slot. The rows stay in `sb_bindings` and on `/api/state`.

`GET /api/streamerbot/events` builds that list. Go owns it. The page fetches this when the picker opens. It is not stuffed into `/api/state`.

The shipped catalog in `sb_catalog.go` is the alert table plus the More families below. Do not copy the rest of the public index into the repo. Do not fetch the docs at runtime.

Shipped More, generic fill, no var map of their own:

- Twitch: `ChatMessage`, `Whisper`, `BotWhisper`, `PresentViewers`, `GoalBegin`, `GoalProgress`, `GoalEnd`, `CommunityGoalContribution`, `CommunityGoalEnded`
- YouTube: `Message`, `PresentViewers`
- Kick: `ChatMessage`, `PresentViewers`

Slow mode, bans, emotes added, commands, and the hardware events are not in that file. While connected, `GetEvents` adds every name the catalog does not know, under **More**, with the generic fill. Names the catalog ships and this Streamer.bot did not report stay out of the picker. While disconnected, the picker is the shipped catalog filtered by the switches. A binding already saved still dispatches when that event arrives, even if the picker hid the name.

### Files

- `cmd/hesh-ups/sb_listen.go` — dial, auth, GetEvents, GetBroadcaster, subscribe, dispatch to `fire` / `hide`.
- `cmd/hesh-ups/sb_catalog.go` — the table and the generic fill.
- `db.go` migration 9, `defaultSettings`. `handleSettings` kicks the listener on host, port, password, and platforms.
- `http.go` — the three binding routes, `GET /api/streamerbot/events`, health and state fields.
- `collections.go` — duplicate, export, import, delete.
- `overlays.go` slot delete removes bindings.
- `activateCollection` resubscribes.
- `tray.go` — the status line.
- `web/shared/menu.js` — `fillSettings` and `settingsPayload`.
- `web/composer/index.html` and `web/triggers/index.html` — Settings nav **Streamer.bot** and the fields.
- `web/triggers/app.js` — the list and the picker. Not Composer `app.js`.
- `docs/SPEC.md` settings, health, state, Triggers, and a Streamer.bot events section. `docs/md/streamerbot.md` and `docs/md/triggers.md`.
- Do not change `streamerbot.go` import encoding. Do not write `data/actions.json`. Do not exec Streamer.bot.

### Tests

`go test`. A fake WebSocket server on `127.0.0.1:0` inside `api_test.go`. Do not dial port 8080. Do not use `httptest`. Do not start Streamer.bot.

The listener starts with the server, same as OBS. `testSrv` stubs it the way `stubLive` skips the OBS loop, so every existing test stays off port 8080 even when Streamer.bot is running on the desk. The tests below clear that stub and point `sb_port` at the fake server.

- Raid JSON for a bound slot shows it, `{user}` from `raider.name`, `{amount}` from `viewers`, and `events[0].detail` has those vars.
- `isTest` and `isFromSharedChatGuest` still show.
- A second binding on the same slot, Stop, hides it. `detail` starts with `sb:`.
- The same event bound as Stop and Fire on one slot ends visible. Two slots on one Raid both show.
- Reward title mismatch does not show. The matching title does.
- Unticking Twitch does not show, leaves the binding on `/api/state`, and the Triggers script does not paint that line. Ticking Twitch again paints it.
- A More event (a chat message fixture) shows with the generic user and message.
- `sb_platforms` empty is not overwritten by a settings PUT that omits it. A PUT that includes it sticks, and a later fake GetBroadcaster does not replace it.
- Composer and Triggers HTML both have the **Streamer.bot** settings section and the six switches. Triggers has **Add Streamer.bot event**, **Find**, **More**, **Fire**, and **Stop** on a binding. Composer `app.js` has no picker.
- Export then import round-trips a binding. The active collection id stays. Duplicate copies the binding and does not activate.

Rejected. Do not bring these back:

- Vendoring `@streamerbot/client`, or connecting from the Triggers page.
- `DoAction`, `SendMessage`, credits, `GetActiveViewers`, or subscribing to `*`.
- One event per slot.
- A minimum viewers, bits, months, or cost.
- Dropping guest events or test events.
- Hiding chat, whispers, present viewers, or goals.
- Fire without a Stop choice on the binding.
- Settings only on Triggers.
- Deleting bindings when a platform is unticked.
- Replacing the Fetch URL import, or deduping against it.
- HTTP to `/api/popup` from the listener.
- A cooldown on goal, hype train, or viewer-count ticks.
- Bindings on group members.
- A picker in Composer.
- A binding control whose label flips between Fire and Stop.
- Copying the whole public event index into the repo.

---

## Dev data dir

Shipped.

`just run` in `Justfile` sets `HESH_UPS_DB` to `%LOCALAPPDATA%\hesh-ups-dev\hesh-ups.sqlite`, then `go run ./cmd/hesh-ups`. `run()` in `cmd/hesh-ups/main.go` uses `%APPDATA%\hesh-ups\hesh-ups.sqlite` when `HESH_UPS_DB` is empty. `NewServer` sets `dataDir` to the directory of that file (`http.go`). `setupFileLog` (`log.go`) writes `hesh-ups.log` there. `openDB` (`db.go`) creates the parent. `media/`, `themes/`, and `emotes/` are created next to the DB. Tray **Open data folder** opens `s.dataDir` (`tray.go`). WebView folders are `wv-composer`, `wv-triggers`, and `wv-overlay` under that same directory. The shipped default is the SPEC Defaults table. `go test` passes a temp file into `NewServer` and never reads `HESH_UPS_DB`.

**`just run` uses `%LOCALAPPDATA%\hesh-ups-dev`. The installed app keeps `%APPDATA%\hesh-ups`.**

- The `run` recipe sets `HESH_UPS_DB` to `%LOCALAPPDATA%\hesh-ups-dev\hesh-ups.sqlite`, then `go run ./cmd/hesh-ups`. `$ErrorActionPreference` is `Stop`, so a failed assignment does not start the process. First start creates that folder and a new database. Do not copy `%APPDATA%\hesh-ups` into it.
- Leave `run()` as it is. Empty `HESH_UPS_DB` is still the production folder. Start Menu, zip, MSI, and `dist/hesh-ups.exe` must not set the env. No new flag, no new env name.
- Log, media, themes, emotes, and the WebView folders already follow the database directory. **Open data folder** already opens that directory, so under `just run` it opens the dev one. Do not hardcode AppData into that menu item.
- Port stays `18745`. One listener. Quit the installed app before `just run`, and quit `just run` before the installed app. Do not bind another port. Do not set `HESH_UPS_HTTP`.
- `AGENTS.md` still says a live check must not set `HESH_UPS_DB` and must not `just run` to fill the desk. That rule is for Clankers checking the tray already on `http://127.0.0.1:18745`. It is not a reason to strip the env out of the recipe.

**Files:** `Justfile` (`run`), `docs/SPEC.md` (Defaults: `just run` sets the override; shipped DB row stays), `README.md` (Build, one line on `just run`). Not `cmd/hesh-ups/main.go`. Not `docs/md/running.md`. Not `AGENTS.md`.

**Tests:** `just test` (`go vet ./...`, `go test ./...`). No new assertion. `api_test.go` keeps building `NewServer` with a temp file. Do not call `run()`, do not exec the exe, and do not open `%LOCALAPPDATA%\hesh-ups-dev` from a test.

Rejected. Do not bring these back:

- A `dev-data` folder in the repo. This tree is under OneDrive, and SQLite there locks and corrupts.
- `%APPDATA%\hesh-ups-dev`.
- Copying or migrating the production database, media, or themes into the dev directory.
- A second recipe that leaves plain `just run` on production data.
- A second port for development.

---

## Overlay performance

Shipped.

Motion is CSS on `.slot` in `web/overlay/style.css` (`opacity` and `transform`, `--motion-ms`). `applyMotion` in `web/overlay/app.js` sets `data-motion`, `data-from`, and `--motion-ms`. `show` sets `data-flat="1"` when `flatMedia` is true (video, audio, confetti, emote, or a group with video or audio), forces layout with `void n.offsetWidth`, then calls `fillKind`. `.slot[data-flat="1"]` is `transition: none`. Opacity or transform on a video ancestor blanks the picture. The first `play()` stays unmuted. `el.muted = true` exists once, on `NotAllowedError`. `hide` pauses media, then after `wait` calls `stopThemes`, `removeAttribute("src")`, and clears `innerHTML`. The slot node stays in `nodes`. `TestOverlayPlaybackLocks` forbids any `.load(` in that file.

`paintTimeLeft` rewrites `.ticker-copy` when `relayout` is false, so `armClock`'s one-second `tick(false)` does not call `applyLook`. Shrink text has no copies, so that tick still writes `.banner-text` innerHTML and does not call `applyLook`. `fillHeight` and the shrink loop in `web/shared/look.js` set `fontSize` and read `scrollHeight` until the text fits. `paceTicker` reads `offsetWidth`. The composer plot calls the same `applyLook`. `refitWhenFontsReady` calls it again while `document.fonts.status !== "loaded"`.

`web/overlay/index.html` loads `/shared/vendor/pixi/pixi.min.js` before `<!--theme-js-->`. `injectThemes` in `themes.go` turns that comment into a script tag per theme that has `theme.js`. Confetti is canvas (`heshConfetti.start` in `web/shared/confetti.js`). Emotes are images and `requestAnimationFrame` (`heshEmotes.start` in `web/shared/emotes.js`). Neither reads `PIXI`. These themes do, and `start` returns without drawing when `global.PIXI` is missing: `trace`, `orbit`, `rain`, `tide`, `aurora`, `lcd-glass`, `sesh-glass`. `base`, `3026-d3c0`, and `sesh-glass-old` do not. Each of those Pixi themes' `stop` disconnects `run.ro` (a `ResizeObserver`). Composer `index.html` loads the same file for the plot. `startTheme` calls `fx[id].start` immediately.

`fillKind` builds video and audio with `src` from `mediaSrc`: `media_url` plus `?s=` plus `seq`. `seq` increments on every show (`s.seq[id]++` in `slots.go`). `patchKind` keeps the element only when `getAttribute("src")` equals that string. There is no pool. `preload` is never set.

`obsBrowserSettings` in `obs.go` already sends that overlay's canvas as `width` and `height`, `fps` 30, and `fps_custom` false. The source has to match the canvas or `zoom` scales the page. `docs/md/obs.md` and `docs/md/overlay.md` say the size matches the canvas and to turn on **Control audio via OBS**. They do not mention hardware acceleration, or a custom FPS for a source added by hand.

Nothing is showing: the only standing timer is the 15s ping. `armClock` puts a 1s interval on `clocks[id]`; `clearClock` at the start of `hide` clears it. A `clear` message hides every node. `hide`'s timeout is the out motion, then `stopThemes`. Confetti and emote `finish` cancel their frame. The overlay script has no `MutationObserver`. `ws.onclose` schedules one reconnect. `resize` calls `fitCanvas`.

**A moving slot is cheap on a weak GPU, and an idle overlay does nothing extra.**

- In or out on a slot that is not `data-flat="1"`: set `style.willChange` to `transform, opacity` before `is-on` flips, and clear it when that transition ends. `hide`'s `wait` timeout is the backstop. A slot that has finished moving has it cleared. Flat slots never get it. Clearing `innerHTML` does not clear it, because the node stays. An older `hideGen` timeout must not clear a value the newer show just set. No CSS rule that leaves it on.
- Shrink and ticker measure once on show or update. Cache the font size on the text node. Measure again only when the text, `font_size`, or the box size changed. Do not cache a pass from before `document.fonts` has loaded. The plot uses this cache too: a resize must miss. A `[[time left]]` tick keeps the `.ticker-copy` rewrite and does not call `applyLook`, `fillHeight`, or `paceTicker`, and does not write `--ticker-ms`.
- Remove the Pixi script tag from `web/overlay/index.html` only. The first `startTheme` for a theme whose `theme.js` contains `PIXI` loads that file once, waits, then calls `start`. `injectThemes` marks those script tags so a data-dir theme is included and `base` is not. A theme `start` that runs before `PIXI` exists returns and never retries, so the wait is before `start`. Confetti and emotes do not load it. Composer keeps its script tag.
- Video only: at most two elements per `media_url`, without the `?s=` seq. Replay goes through the unmuted `start` already in `fillKind`. `preload` is `auto` when the element is appended for a show, and `none` while it waits in the pool. Hide pauses it and puts it back with `src` still set. When the pool is full, and for audio: pause and `removeAttribute("src")`, as now. `patchKind` still keeps the same file instead of building a new element. A file replaced at the same `media_url` while this page is open can play the pooled decode until that element is dropped.
- Words for a source the Meat Bag adds by hand, in `docs/md/obs.md` and `docs/md/overlay.md`. Width and height match that overlay's canvas. A smaller canvas in Composer is the smaller source. Custom FPS 30. Browser Source Hardware Acceleration stays on (OBS Settings → Advanced). `obsBrowserSettings` does not change. No new control in Settings.
- After **Stop all** and after each hide timeout, the only interval left is the 15s ping. `stopThemes` still runs. Theme `stop` still disconnects `run.ro`. Confetti and emote `finish` still cancel their frame. Do not add a timer or a `MutationObserver`.

**Files:** `cmd/hesh-ups/web/overlay/app.js` (`applyMotion`, `show`, `hide`, `fillKind`, `patchKind`, `startTheme`, `paintTimeLeft`), `cmd/hesh-ups/web/overlay/index.html` (drop the Pixi tag), `cmd/hesh-ups/web/shared/look.js` (`fillHeight`, the shrink loop, `paceTicker`), `cmd/hesh-ups/themes.go` (`injectThemes` mark), `docs/md/obs.md`, `docs/md/overlay.md`. Not `cmd/hesh-ups/web/composer/index.html`. Not `obs.go`. Not `confetti.js`. Not `emotes.js`. Not `docs/SPEC.md`.

**Tests:** `go test`. In `api_test.go`, beside `TestOverlayPlaybackLocks` and `TestTimeLeft`: overlay `index.html` has no Pixi script tag; composer `index.html` still has it; `startTheme` waits on the marked theme script; `will-change` is set only when the slot is not flat and cleared in the hide timeout; the non-relayout path in `paintTimeLeft` still writes `.ticker-copy` and does not call `applyLook`; `look.js` caches the shrink size. `TestOverlayPlaybackLocks` stays: one `el.muted = true`, no `.load(`, `data-flat` and `void n.offsetWidth` still before `fillKind(`. `fps_custom` in `obs.go` stays false.

Rejected. Do not bring these back:

- `will-change` left on a slot that is sitting still, or set on `data-flat`.
- A stylesheet rule that keeps `will-change` on every `.slot`.
- Loading Pixi from `mountConfetti` or `mountEmotes`.
- Removing the Composer Pixi tag.
- A pool keyed by `mediaSrc` (that string includes `seq`), or any `.load(`.
- A second `el.muted = true`.
- `fps_custom` true, or an OBS source whose size is not the canvas.
- A Settings control that rewrites sources already in OBS.
- Another interval while nothing is showing.
- A second browser source, npm, or product rules moved out of Go.

---

## Smoke

Shipped.

Confetti is `media_kind` `confetti`. `confettiLook` and `validConfetti` in `look.go` own `aim`, `spread`, `density`, `speed`, `size`, and `colors`. The save switch in `http.go` runs `confettiLook` for confetti and `stripConfetti` for every other kind. `validSlot` in `slots.go` allows the kind and rejects a parent (`invalid parent`). `mediaURLKind` returns `""` for confetti. `waitEnded` is true for confetti when playback is not `loop` and there is no duration. `mountConfetti` in `web/overlay/app.js` calls `heshConfetti.start` (`web/shared/confetti.js`). Play once with no duration passes `onDone` → `sendEnded`. A duration or `loop` passes `rate` of `density` per second. `update` returns without restarting confetti or emote. `hide` clears `_confettiStop`. `flatMedia` includes both, so they get no In/Out. `place` stretches confetti, and emote burst, to the canvas. Emote rain keeps `x,y,w,h`. Composer `burstSlot` draws confetti as a point (`w` and `h` of 0). `topFx` keeps confetti and emote out of groups. The inspector section is **Confetti**. **Play** is absent there. Add buttons are `data-add-kind="confetti"` in `web/composer/index.html`. `kindIconName` and Triggers `kindIcon` map the kind to a Tabler name.

**Smoke** is a top-level slot. The word is **smoke**. The box (`x,y,w,h`) is the plume.

- Streaks spawn in the box and are thrown along **Aim** (default 270, up). **Spread** is how wide that throw opens. A curl-noise flow then carries them, eddies included, so the cloud folds. Each streak stretches along its velocity, longer when it is faster, and fades from a hot core through **Palette** (`colors`) to nothing. One sim, drawn three times: a fine fast filament layer, a mid layer, and a slow fat layer at low opacity. A streak that leaves the box is gone. Canvas 2d, same lane as `heshConfetti.start`.
- **Density**, **Speed**, **Size**, and **Playback** reuse the confetti knobs, ranges, and defaults (`confettiLook`, `validConfetti`). No new look key. The hot core is the young end of the palette ramp, not a second color.
- Play once and a blank duration is one shot. The overlay sends `ended` when the last streak is gone, and `waitEnded` stops the slot. A duration sprays `density` per second until the clock, then the streaks clear with the slot. Loop sprays until Stop. **Update** does not restart the plume. `media_url` stays `""` (`mediaURLKind`).
- Top-level only. A parent is `invalid parent`. Add it to `topFx`. Leave it out of `burstSlot`, so the plot box keeps `w` and `h`. Overlay `place` keeps the box. `flatMedia` includes it, so no In/Out and no **Play**. The motion section uses the confetti duration copy. Opacity is dropped on save, same as confetti (`stripOpacity`). Solo audio already stops video and audio only. Leave that.
- Inspector section **Smoke**, same rows as **Confetti**: Palette, Density, Spread, Aim, Speed, Size, Playback. Add control `data-add-kind="smoke"`, `aria-label` **smoke**, on the layer bar and under **Add slot**. Copy the Tabler v3.35.0 outline `smoke` into `cmd/hesh-ups/web/composer/icons.svg` as `tabler-smoke`. The vendored subset has no `smoke` symbol. `kindIconName` and Triggers `kindIcon` use it. Plot Fire preview follows `startConfettiPreview`, drawn in the box.

**Files:** `cmd/hesh-ups/look.go` and `cmd/hesh-ups/http.go` (the kind switch must `confettiLook` smoke, or `stripConfetti` wipes the knobs), `cmd/hesh-ups/slots.go` (`validSlot`, `waitEnded`, `mediaURLKind`), `cmd/hesh-ups/overlays.go` (`placeSlot` parent check), `cmd/hesh-ups/web/shared/smoke.js` (new, beside `confetti.js`), `cmd/hesh-ups/web/overlay/app.js` (`place`, `flatMedia`, `show`, `update`, `hide`) and `web/overlay/index.html` (script tag next to `confetti.js`), `cmd/hesh-ups/web/composer/app.js` (`topFx`, `kindIconName`, inspector, motion, the preview) and `web/composer/index.html`, `web/composer/icons.svg`, `cmd/hesh-ups/web/triggers/app.js` (`kindIcon`), `docs/SPEC.md`, `docs/md/composer.md`. Not `confetti.js`. Not `emotes.js`. Not Pixi. Not a schema migration.

**Tests:** `go test`. In `api_test.go`, beside `TestConfettiSlot`: a smoke slot round-trips `aim`, `spread`, `density`, `speed`, `size`, and `colors`; a parent is `invalid parent`; opacity is dropped; `media_url` is `""`; composer HTML has `data-add-kind="smoke"` and a **Smoke** section; that kind's motion markup has no **Play**; the overlay script does not load Pixi from the smoke path. `TestOverlayPlaybackLocks` stays green.

Rejected. Do not bring these back:

- A spotsmoke port: radial-gradient puffs, pixelation, glitch fringe, a crosshair, URL knobs.
- `burstSlot`, or a full-canvas layer the way confetti ignores `w,h`.
- A new look key (lifetime, turbulence, intensity, a second color).
- In/Out, **Play**, or a group member.
- Pixi, a shader, or loading Pixi from this slot.
- Arc, sparks, drain, ring, or any other new kind.
- Opacity on the streaks.
- A schema migration.

---

## Hearts

Shipped.

Emote rain keeps `x,y,w,h` as the box the pictures fall through. `emoteLook` defaults `density` 16, `speed` 480, `size` 64. `validEmote` clamps density 1–400, speed 100–3000, size 24–256. Confetti and emote are top-level (`topFx`, `invalid parent`), `flatMedia`, no In/Out, no **Play**. `burstSlot` is the cannon point and is the wrong box. `inspSec` folds a section with `<details>`. Confetti's **Add color** is `f-palette-add`, a Tabler plus, and it is left out of the markup at the cap. Font colors are `colorRow` **Fill** and **Stroke** (`fill`, `stroke`) and **Stroke w** (`stroke_w`, 0–20). `hexColorRe` is `#rgb` or `#rrggbb`. Those three fields are the text face. `lookMarks` includes `#ee6b6b`, `#e87ab0`, and `#b67ae8`. Slot **Color** swatches use `aria-pressed`.

**Hearts** is a top-level slot. The word is **hearts**. The box is where they rise. Each one spawns along the bottom, sways a little, and fades out before the top. The sway is fixed. There is no knob for it.

- Three built-in styles, more than one on at a time: **Classic** (`#ee6b6b`, the symmetrical heart), **Round** (`#e87ab0`, wider than it is tall, rounder lobes), **Slim** (`#b67ae8`, taller than it is wide). Toggle buttons, `aria-pressed`, same press as slot **Color**. A new slot has **Classic** on and the other two off. Turning off the last built-in while no custom heart exists leaves **Classic** on.
- **Custom** is not a fourth toggle. **Add heart** is the Tabler plus, same pattern as **Add color**. Each one is a custom heart, up to 3. At 3 the plus is absent. A fourth on save is `400`. Each custom heart folds and unfolds. Open, it shows **Fill**, **Stroke**, and **Stroke w**, the Font controls (`colorRow`, the same 0–20 slider). Folded, those rows are gone. A new one starts open: Fill `#ee6b6b`, Stroke `#111111`, Stroke w `0`. **Remove heart** sits on that row. Zero custom hearts is fine.
- A spawn picks evenly from the built-ins that are on and the custom hearts. Built-in colors stay the three above. Custom uses that heart's fill and stroke. Do not store this list on `fill`, `stroke`, or `stroke_w`.
- **Density**, **Speed**, and **Size** reuse the emote rain ranges and defaults. Not **Aim**, **Spread**, or **Palette**. Play once and a blank duration is one shot of `density` hearts. The overlay sends `ended` when the last one is gone, and `waitEnded` stops the slot. A duration spawns `density` per second until the clock, then they clear with the slot. Loop spawns until Stop. **Update** does not restart them. `media_url` stays `""`.
- Top-level only. A parent is `invalid parent`. Add it to `topFx`. Leave it out of `burstSlot`. Overlay `place` keeps the box. `flatMedia` includes it, so no In/Out and no **Play**. Opacity is dropped on save. Solo audio is unchanged.
- Inspector section **Hearts** (`inspSec`, and **Reset** the way **Confetti** has it). Order: the three toggles, the custom hearts, **Add heart**, then Density, Speed, Size, Playback. **Reset** is one **Classic**, no custom hearts, and the rain defaults. Add control `data-add-kind="hearts"`, `aria-label` **hearts**, hint **They rise**, on the layer bar and under **Add slot**. Copy the Tabler v3.35.0 outline `heart` into `icons.svg` as `tabler-heart`. The vendored subset has no `heart` symbol. `kindIconName` and Triggers `kindIcon` use it. Plot Fire preview follows `startConfettiPreview`, drawn in the box.

**Files:** `cmd/hesh-ups/look.go` and `cmd/hesh-ups/http.go` (the kind switch must keep the heart list and the rain density, speed, and size; `stripConfetti` and `emoteLook` wipe the wrong fields), `cmd/hesh-ups/slots.go` (`validSlot`, `waitEnded`, `mediaURLKind`), `cmd/hesh-ups/overlays.go` (`placeSlot` parent check), `cmd/hesh-ups/web/shared/hearts.js` (new, beside `confetti.js`), `cmd/hesh-ups/web/overlay/app.js` (`place`, `flatMedia`, `show`, `update`, `hide`) and `web/overlay/index.html`, `cmd/hesh-ups/web/composer/app.js` (`topFx`, `kindIconName`, `inspSec`, the section, the preview) and `web/composer/index.html`, `web/composer/icons.svg`, `cmd/hesh-ups/web/triggers/app.js` (`kindIcon`), `docs/SPEC.md`, `docs/md/composer.md`. Not `confetti.js`. Not `emotes.js`. Not `fill` / `stroke` / `stroke_w` as the heart store. Not Pixi. Not a schema migration.

**Tests:** `go test`. In `api_test.go`, beside `TestConfettiSlot`: omitted look saves one **Classic**; three custom hearts round-trip their fill, stroke, and stroke width; a fourth is `400`; a parent is `invalid parent`; opacity is dropped; `media_url` is `""`; composer script has **Classic**, **Round**, **Slim**, **Add heart**, **Remove heart**, and the Fill rows only on a custom heart; that kind's motion markup has no **Play**; the overlay script does not load Pixi from the hearts path. `TestOverlayPlaybackLocks` stays green.

Rejected. Do not bring these back:

- **Aim**, **Spread**, **Palette**, or **Linger**.
- `burstSlot`, or a full-canvas layer.
- Storing the hearts on Font **Fill**, **Stroke**, and **Stroke w**.
- A single-select style, so the three built-ins cannot be on together.
- More than three custom hearts, or a custom heart with knobs past Fill, Stroke, and Stroke w.
- An uploaded picture as a heart.
- In/Out, **Play**, or a group member.
- Pixi, or loading Pixi from this slot.
- Fireworks, coins, or any other new kind in this item.
- A schema migration.
