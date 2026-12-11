# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

A later Clanker has no chat. Each item names files, tests, and the traps. `go test` is the check. Live tray on `http://127.0.0.1:18745` only if health is already up; do not start a second. Product copy in `docs/SPEC.md` and `docs/md/composer.md` when it ships. Tests that already grep composer HTML/JS live in `cmd/hesh-ups/api_test.go` (string contains, not a browser). Same style.

**Rename** has shipped (inline label, F2). **Keys** documents that F2. **Plot name** has shipped (selection label, move hit, `composer_name_size`). Escape: inline rename, then menu/dialog/editor, then Hints, then clear selection.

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

F2 / Rename have shipped. Document F2 in this list.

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

Keys that exist today (include these, and F2 for Rename):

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
