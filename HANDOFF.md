# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

A later Clanker has no chat. Each item names files, tests, and the traps. `go test` is the check. Live tray on `http://127.0.0.1:18745` only if health is already up; do not start a second. Product copy in `docs/SPEC.md` and `docs/md/composer.md` when it ships. Tests that already grep composer HTML/JS live in `cmd/hesh-ups/api_test.go` (string contains, not a browser). Same style.

Items are independent except: **Rename** ships F2, then **Keys** documents it. **Plot name** must not become Rename. Escape: inline rename, then menu/dialog/editor, then Hints, then clear selection.

---

## Rename on the layer list

Decided. Not built.

The layer list shows `label`. That is the same **Label** as the inspector Slot field. The job is to edit it on the stack, the way a layer list already works (Photoshop, Figma, OBS): type on the name in place. Collection and overlay stay the `heshAsk` dialog. Those chips are not a list of names. Do not copy that dialog onto slots.

The verb is **Rename**. That is already the file-menu action for collection and overlay. The stored field stays **Label**. Id is not this job.

**How a Meat Bag starts it** (all three open the same inline editor on `.layer-name`):

- Double-click the label text on a layer row. The first click selects. The second click on `.layer-name` starts rename. A double-click on the eye, the kind icon, the chevron, or empty padding on the row does not. A double-click on a layer row still does not open the text editor. A double-click on the plot is still the text editor when the front slot is text.
- **Rename** in the slot menu (row or plot box). Same menu as Hide/Show. After Hide/Show, before Group. Never disabled when a slot is selected. Shortcut **F2** on the right. Icon `tabler-letter-t` (already in `web/composer/icons.svg`, same as Rename collection). Empty plot stays **Add slot** only.
- **F2** when a slot is selected and `typingTarget` / `deskDialogOpen` are false (those helpers already exist in `web/composer/app.js`). Select that row if needed, scroll it into view, then start the editor.

The layer header stays icon-only Group, Ungroup, Duplicate, Trash. No Rename icon there. The inspector **Label** field stays. Typing in one place is the same save as typing in the other.

**The editor**

- Replace the `.layer-name` span with a single-line input. Select all. Look like the row text, not a second inspector. Enter commits. Escape restores the saved label and closes (before Hints, before clear selection). Blur commits. A still-open slot menu closes first; this field is a text field, so a right-click on it keeps the browser menu.
- `list` `pointerdown` currently starts a layer drag on the whole `.row` except eye/chev. Pointer down on the rename input must not start `layerDrag`. A double-click on `.layer-name` that opens the editor must not leave a drag armed.
- While it is open: arrow keys do not nudge, Delete does not Trash, Ctrl+D does not Duplicate, a row drag does not start, plot drag does not start. Ctrl+Z / Ctrl+Y stay with the field (`typingTarget`).
- Live, the plot name and inspector Label follow what is typed, same as `#f-label` input. Commit uses the same path as inspector Label (`readForm` / `persist` in `app.js`). Top-level: Id is the slug of Label and updates as they type. A slug change still asks (`Changing id creates a new slot; the old URL will 404.` — existing `confirm` in `readForm`). Cancel that ask, or a bad/empty/taken slug, restores the saved label and does not save. Members keep `{parent}-{n}`; only Label changes.
- One rename at a time. Starting another, or changing selection, commits the open one (unless Escape already cancelled it).
- `runSlotMenu` grows a `"rename"` act that starts the editor. Not a composer undo step. Label and Id are already not a step.

**Files:** `cmd/hesh-ups/web/composer/app.js` (list dblclick, F2, slot menu, inline input), `style.css` if the input needs a class, `docs/SPEC.md` Layers / Canvas sentences, `docs/md/composer.md` (right-click list + F2 + double-click on the words).

**Tests:** `api_test.go` already greps `openSlotMenu` / `"Hide"` / `"Add slot"`. Assert `"Rename"`, `"F2"`, and a layer-list `dblclick` on `.layer-name` (not `list.addEventListener("dblclick"` that would open the text editor). `go test`.

Rejected. Do not bring these back:

- `heshAsk` or `prompt` for a slot. The list is the editor.
- Rename by double-clicking the whole row, the plot box, or the name tag on the plot.
- A slow second click on a selected name (click-to-rename without a double-click). Rows drag to reorder; that click would steal the drag.
- Editing Id from the list, or a second field for the slug.
- A new word (Name, Title) next to Label / Rename.
- Rename on the layer header, or Fire / Update / Stop in this flow.

---

## Keys on the desk

Decided. Not built.

Shortcuts already exist. They are scattered: a few `title`s (`Duplicate (Ctrl+D)`), the slot menu `.kbd`, and a paragraph in `docs/md/composer.md`. A Meat Bag at the composer should learn them there. The pages manual still lists them, same names, same spelling.

**Help** stays Help: file menu **Help** → `POST /api/help` → Pages `docs.html#composer`. Do not steal that word. The in-app toggle is **Hints**.

Two in-app layers, both off the same copy. Hover is everyday. Hints is the Serato-style teach-the-desk: point at a control, read what it does.

The tip has three parts, in this order: **name**, **key** (only when one exists), **one sentence**. The sentence is what the control does, in the button's own words. Not a second name. Not how it is implemented. Not a paragraph.

Composer only. Do not add Hints to Triggers. File menu rows already have words; no persistent chips there. House hover may still run on those rows if the pointer is on them.

**Copy** (same strings in the tip, the Keys table, and Hints chips). Write the rest of the desk the same way from live chrome:

- Group — Puts this slot in a new group.
- Ungroup — Lifts members out and removes the group.
- Duplicate · Ctrl+D — Copies this slot onto this overlay.
- Trash · Delete — Takes this slot off this overlay.
- Add slot — Opens New and Add existing.
- Hide / Show — The eye: hides this slot on this overlay, or shows it.
- Expand / Collapse — Folds or opens the group's members in the list.
- text / image / gif / video / audio / confetti / emote — Adds a slot of that kind (kind names stay lowercase, same as the buttons).
- Save · Ctrl+S — Writes the slot.
- Fire — Puts this slot on stream.
- Update — Changes the live slot without playing In again.
- Stop — Takes this slot off stream.
- Copy fire URL / Copy update URL / Copy triggers URL / Copy overlay URL — Copies that link.
- 720p / 1080p — Sets this overlay's canvas.
- thirds / fifths / center / safe — Grid lines on the plot only.
- Snap — Locks edges and centers to the grid and other slots.
- Hints — Shows names, keys, and what each control does.
- Stop all — Takes every slot off stream.
- OBS pill — Opens Settings on OBS.
- Reset (inspector) — Restores that section's defaults.

F2 / Rename enter this list when Rename on the layer list ships. Until then, do not document F2.

**Hover** (Hints off)

- House tooltip, not the browser `title`. One node (reuse the slot-menu look): `--panel` fill, `--line` border, `--r`. Name, muted `.kbd` on the right, sentence under that. ~400ms delay so a drag does not flash it. Follows the pointer; flips inward at the window edge. One at a time. Vanilla, in `web/composer/app.js` + `style.css`. No new dep.
- Strip native `title` from those controls so Windows does not draw a second tip. Keep `aria-label` as the name (and the key when there is one). Layer rows that today set `row.title = "Pick a file"` keep a house tip that says that, not a second native title.
- No tip while dragging a box or a layer row, or while a dialog is open.

**Hints** (toggle)

- A question-mark control on the canvas row, after Snap, in `web/composer/index.html` `#grid-toggles`. Name **Hints**, `aria-pressed`. Pressed = on. Default off. `sessionStorage` `hesh-ups-hints` for this window, not a setting, not the database. Same class of chrome as Grid / Snap: it does not change the overlay.
- `tabler-question-mark` is not in `icons.svg` yet. Add one Tabler symbol there (same stroke style as the rest). Do not reuse `tabler-book` (that is Help).
- While on, the same house tip appears **with no delay** as soon as the pointer is on a control. That is the lesson: name, key, sentence. Do not hide the tip because Hints is on.
- Icon-only controls also get a persistent chip: name + key only. The sentence stays in the tip. Chips are `pointer-events: none`. They must not eat clicks, drags, or the eye. Controls that already show their name (720p, Snap, Fire, Stop all) do not get a chip.
- The plot gets one legend, not a chip per box, parked on the letterbox chrome (not inside a slot): **Drag** to place · **Arrows** 1px (**Shift** 10) · **Double-click** opens the text editor · **Right-click** menu · **Esc** clears. Pointer-events none.
- Click Hints again, or Escape when nothing else is using Escape, turns it off. Escape still closes rename, a menu, a dialog, or the text editor first, then Hints, then the selection.
- Do not auto-open on first run. Do not walk the Meat Bag through a tour.

**Pages**

- `docs/md/composer.md` gets a **Keys** section: one table, action | key | where | sentence. Action names match the buttons (Trash, not Delete-the-verb). Key spelling matches the slot menu: `Ctrl+D`, `Ctrl+Z`, `Ctrl+Y`, `Ctrl+S`, `Delete`, `F2`, `Shift+Arrow`, `Esc`. Backspace is the same job as Delete; write **Delete** and mention Backspace in the where column. The sentence column is the same string as the tooltip body.
- File menu Help still opens `#composer`. The Keys section sits on that page, with a line that **Hints** on the canvas row shows names on the desk and the sentence on hover.
- Hover strings, Hints chips, slot-menu `.kbd`, and this table are one list. Adding a shortcut means all of them. No second cheat-sheet modal.

Keys that exist today (include these; add F2 when Rename on the layer list ships):

- **Ctrl+S** Save (text editor: save and stay)
- **Ctrl+D** Duplicate (top-level, when the button is enabled)
- **Ctrl+Z** / **Ctrl+Y** undo / redo layout
- **Delete** / Backspace Trash
- **Arrows** nudge 1px, **Shift+Arrows** 10px
- **Esc** close rename / menu / dialog / editor, then Hints, then clear selection
- Slot menu: arrows, Enter, Esc (already on that menu)
- Plot: still click selects, drag places, double-click opens the text editor, right-click opens the slot menu

**Files:** `web/composer/index.html`, `app.js`, `style.css`, `icons.svg`, `docs/md/composer.md`, `docs/SPEC.md` canvas row (Hints next to Snap). Not `web/shared/menu.js` except leaving Help alone.

**Tests:** grep `id="hints"` / Hints / `hesh-ups-hints` / house tip, `docs/md/composer.md` has a Keys heading, no `title="Duplicate (Ctrl+D)"` left next to a house tip. `go test`.

Rejected. Do not bring these back:

- Renaming Help, or a second Help that is not the pages.
- A Keyboard Shortcuts dialog, remapping, or `Ctrl+/`.
- Native `title` plus a house tip at the same time.
- Coach marks, first-run tours, or Hints on by default.
- Putting Hints in Settings.
- A chip on every plot box (the legend is that job).
- Pinning the sentence on the persistent chip. Name + key on the chip; the sentence is the tip.
- Two sentences, “this button allows you to…”, or a synonym of the control’s name.
- Documenting Triggers in this pass. Composer is where the keys are.
- Showing **Cmd** on this Windows desk. The code may still honor meta; the label is **Ctrl**.

---

## Plot name

Decided. Not built.

The plot paints a **name** above the box (`s.label`, `.chrome-name`). That is Label, not a new word. Today every enabled slot shows one, they overlap, and `pointer-events: none` so the name is not a grab. Overlay still does not draw it.

Hit tests are canvas pixels (`slotHits`, `frontSlotAt`, `handleOn` in `app.js`), not the DOM box. The name sits outside the slot AABB (`bottom: 100%` in `style.css`). Pointer down on the name today misses the slot and can pick whatever box is under those words. The name of the selection must be part of that slot's move hit, in canvas pixels, including a cannon (name is already placed above the cone).

**Who shows a name**

- Only the selection. No selection → no names. Hover does not show a name; the hover ring is that job.
- One selection today (`sel`), so one name. Do not add multi-select in this item. If a later item selects more than one slot, each selected slot shows its name. That is the only time more than one name is on the plot.
- Eye off already hides the box. No box → no name. A selected member shows that member's name, not the group's. A selected group shows the group's name, not every member.
- **GROUP** / **IN …** tags stay as they are. They are not this name.

**Drag**

- The name of the selection is a move handle. Pointer down on it belongs to that slot even when another box sits under the name (same rule as a covered selection). Movement drags; a still click must not change Left / Top (4 CSS pixels). It is not a resize handle. Test real handles before the name if they overlap.
- Double-click on the name does not open the text editor and does not Rename. Plot double-click on the box is still the text editor when the front slot is text. Rename stays the layer list.
- Right-click on the name is the slot menu for that slot. Cannon: the name is still move, not aim or spread.

**Size**

- Settings → **App**, after **Token** (not between Open at start and Token: `api_test.go` already requires Run at login, then Open at start, then Token). **Plot name size**, a number in px, default **10**, min 8, max 24. **OK** writes `composer_name_size`. **Cancel** discards. Clamp bad values. Unknown settings keys are dropped (`handleSettings` only stores keys in `defaultSettings` — add the key to `cmd/hesh-ups/db.go` `defaultSettings`).
- The Settings blur hides the plot, so the size is judged after OK. CSS variable on the stage (for example `--plot-name-size`), not inspector Font (that is overlay type). Not a canvas-row toggle. Not per slot. GROUP tags keep 10px.
- Settings HTML exists on Composer and Triggers (`index.html` + `web/shared/menu.js` `fillSettings` / `settingsPayload`). Put the field in **composer** App only. Triggers OK does not send this key, so it must not wipe it (PUT merges listed keys only). Gate `fillSettings` / payload on `getElementById` like emote-channel. Load into the plot from `GET /api/settings` the way `heshApplyGrid` applies `composer_grid`.

**Files:** `web/composer/app.js` (paint name only if `s.id === sel`; name rect in hit test; pointerdown move), `style.css` (`.chrome-name` pointer-events, font-size var), `web/composer/index.html` App field, `web/shared/menu.js` optional payload, `db.go` default, `docs/SPEC.md` Canvas + Settings App, `docs/md/composer.md`.

**Tests:** default `composer_name_size` is `10`; PUT round-trip; composer App has **Plot name size** after Token; triggers HTML does not; `app.js` does not add `.chrome-name` unless selected; hit helper includes the name. Existing App order test must stay green. `go test`.

Rejected. Do not bring these back:

- A name on every box, or on hover.
- **Title** as a second word for Label / name.
- Building multi-select so that more than one name can show.
- Using the plot name to Rename.
- Hiding or restyling GROUP / IN tags in this item.
- Plot name size on Grid / Snap, or in the inspector Font section.
- Adding Plot name size to Triggers Settings.
