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

**Lock** before **Multi-select** so nudge and Trash skip a locked slot in that same pass. **Opacity** before **Play** so the plot fill already has solidity. **Last fire** before **Solo audio** so both can edit `show` in that order. **Export** and **Solo audio** before **Find** so the file menu and Settings are in `index.html` before the layer field.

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

**Multi-select** selects more than one slot. **Align** moves those boxes.

- Shift-click adds or removes a slot. A click without Shift is one slot, as today. Escape clears the set when it would have cleared `sel`.
- Each selected slot shows its name. That is the rule already written for this case.
- Arrow nudge and **Trash** apply to the set. A locked slot is skipped when **Lock** has shipped; until then every selected slot moves and trashes.
- **Align** is left, right, top, bottom, and center of the selected boxes against each other, not against the canvas. One undo step for the whole align.
- **Rename**, F2, **Group**, **Ungroup**, and **Duplicate** stay disabled when more than one is selected.

**Files:** `cmd/hesh-ups/web/composer/app.js` and `style.css` (names, align), `docs/SPEC.md` selection and Canvas, `docs/md/composer.md`. Not a new server route. Not Triggers.

**Tests:** `go test`. `api_test.go` greps shift-click adding to the selection, **Align**, and that Group stays disabled when the selection is more than one. The single-select plot-name grep stays true for one slot.

Rejected. Do not bring these back:

- Distribute.
- Align to the canvas or to the safe grid.
- Grouping several slots in this item.
- A marquee that replaces click.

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
