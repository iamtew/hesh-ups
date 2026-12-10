# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

## Rename on the layer list

Decided. Not built.

The layer list shows `label`. That is the same **Label** as the inspector Slot field. The job is to edit it on the stack, the way a layer list already works (Photoshop, Figma, OBS): type on the name in place. Collection and overlay stay the `heshAsk` dialog. Those chips are not a list of names. Do not copy that dialog onto slots.

The verb is **Rename**. That is already the file-menu action for collection and overlay. The stored field stays **Label**. Id is not this job.

**How a Meat Bag starts it** (all three open the same inline editor on `.layer-name`):

- Double-click the label text on a layer row. The first click selects. The second click on `.layer-name` starts rename. A double-click on the eye, the kind icon, the chevron, or empty padding on the row does not. A double-click on a layer row still does not open the text editor. A double-click on the plot is still the text editor when the front slot is text.
- **Rename** in the slot menu (row or plot box). Same menu as Hide/Show. After Hide/Show, before Group. Shortcut **F2** on the right. Empty plot stays **Add slot** only.
- **F2** when a slot is selected and focus is not in an input, textarea, or dialog. Select that row if needed, scroll it into view, then start the editor.

The layer header stays icon-only Group, Ungroup, Duplicate, Trash. No Rename icon there. The inspector **Label** field stays. Typing in one place is the same save as typing in the other.

**The editor**

- Replace the `.layer-name` span with a single-line input. Select all. Look like the row text, not a second inspector. Enter commits. Escape restores the saved label and closes. Blur commits. A still-open slot menu closes first; this field is a text field, so a right-click on it keeps the browser menu.
- While it is open: arrow keys do not nudge, Delete does not Trash, Ctrl+D does not Duplicate, a row drag does not start, plot drag does not start. Ctrl+Z / Ctrl+Y stay with the field.
- Live, the plot name and inspector Label follow what is typed, same as `#f-label` input. Commit uses the same path as inspector Label (`readForm` / persist). Top-level: Id is the slug of Label and updates as they type. A slug change still asks (`Changing id creates a new slot; the old URL will 404.`). Cancel that ask, or a bad/empty/taken slug, restores the saved label and does not save. Members keep `{parent}-{n}`; only Label changes.
- One rename at a time. Starting another, or changing selection, commits the open one (unless Escape already cancelled it).
- Not a composer undo step. Label and Id are already not a step.

Rejected. Do not bring these back:

- `heshAsk` or `prompt` for a slot. The list is the editor.
- Rename by double-clicking the whole row, the plot box, or the name tag on the plot.
- A slow second click on a selected name (click-to-rename without a double-click). Rows drag to reorder; that click would steal the drag.
- Editing Id from the list, or a second field for the slug.
- A new word (Name, Title) next to Label / Rename.
- Rename on the layer header, or Fire / Update / Stop in this flow.

## Keys on the desk

Decided. Not built.

Shortcuts already exist. They are scattered: a few `title`s (`Duplicate (Ctrl+D)`), the slot menu `.kbd`, and a paragraph in `docs/md/composer.md`. A Meat Bag at the composer should learn them there. The pages manual still lists them, same names, same spelling.

**Help** stays Help: file menu **Help** → `POST /api/help` → Pages `docs.html#composer`. Do not steal that word. The in-app toggle is **Hints**.

Two in-app layers, both off the same copy. Hover is everyday. Hints is the Serato-style “show me the whole desk.”

**Hover** (Hints off)

- House tooltip, not the browser `title`. `--panel` fill, `--line` border, `--r`, name then a muted `.kbd` on the right, same as the slot menu. ~400ms delay so a drag does not flash it. Follows the pointer; flips inward at the window edge. One at a time.
- Every control that has a shortcut includes that key. Duplicate **Ctrl+D**, Trash **Delete**, Save **Ctrl+S**. Icon-only controls that have no key still get the name (Group, Ungroup, Grid, Snap, the eye, add-kind, copy URLs).
- Strip native `title` from those controls so Windows does not draw a second tip. Keep `aria-label` as the name (and the key when there is one).
- No tip while dragging a box or a layer row, while a dialog is open, or while Hints is on.

**Hints** (toggle)

- A question-mark control on the canvas row, after Snap. Name **Hints**. Pressed = on. Default off. `sessionStorage` for this window (`hesh-ups-hints`), not a setting, not the database. Same class of chrome as Grid / Snap: it does not change the overlay.
- While on, every icon-only control (layer header, add-kind row, footer Save/Fire/Update/Stop/copy, bar icon chips that are icon-only) shows a persistent chip: name + key when there is one. Chips are `pointer-events: none`. They must not eat clicks, drags, or the eye.
- The plot gets one legend, not a chip per box, parked on the letterbox chrome (not inside a slot): **Drag** to place · **Arrows** 1px (**Shift** 10) · **Double-click** text · **Right-click** menu · **Esc** clears. Pointer-events none.
- Click Hints again, or Escape when nothing else is using Escape, turns it off. Escape still closes a menu, a dialog, or the text editor first, then Hints, then the selection.
- Do not auto-open on first run. Do not walk the Meat Bag through a tour.

**Pages**

- `docs/md/composer.md` gets a **Keys** section: one table, action | key | where. Action names match the buttons (Trash, not Delete-the-verb; Duplicate; Save; Fire). Key spelling matches the slot menu: `Ctrl+D`, `Ctrl+Z`, `Ctrl+Y`, `Ctrl+S`, `Delete`, `F2`, `Shift+Arrow`, `Esc`. Backspace is the same job as Delete; write **Delete** and mention Backspace in the where column.
- File menu Help still opens `#composer`. The Keys section sits on that page, with a line that **Hints** on the canvas row shows the same names on the desk.
- Hover strings, Hints chips, slot-menu `.kbd`, and this table are one list. Adding a shortcut means all four. No second cheat-sheet modal.

Keys that exist today (include these; add F2 when Rename on the layer list ships):

- **Ctrl+S** Save (text editor: save and stay)
- **Ctrl+D** Duplicate (top-level, when the button is enabled)
- **Ctrl+Z** / **Ctrl+Y** undo / redo layout
- **Delete** / Backspace Trash
- **Arrows** nudge 1px, **Shift+Arrows** 10px
- **Esc** close menu / dialog / editor, then Hints, then clear selection
- Slot menu: arrows, Enter, Esc (already on that menu)
- Plot: still click selects, drag places, double-click opens the text editor, right-click opens the slot menu

Rejected. Do not bring these back:

- Renaming Help, or a second Help that is not the pages.
- A Keyboard Shortcuts dialog, remapping, or `Ctrl+/`.
- Native `title` plus a house tip at the same time.
- Coach marks, first-run tours, or Hints on by default.
- Putting Hints in Settings.
- A chip on every plot box (the legend is that job).
- Documenting Triggers in this pass. Composer is where the keys are.
- Showing **Cmd** on this Windows desk. The code may still honor meta; the label is **Ctrl**.
