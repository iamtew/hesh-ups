# Meat Bag review

Desk checklist for what landed from **9 Dec 2026 ~21:11** through **11 Dec 2026 17:33**. Behavior that ships still lives in `docs/SPEC.md`. This file is the walk.

Quit the tray and start the current build before you look. Composer, Triggers, and the overlay are inside the exe. An old tray will not show this.

Mark **one** box. Leave the other two empty. All three empty means you have not looked yet.

- **Good** — matches what you wanted
- **Adjust** — wrong; write the fix on the notes line
- **Todo** — later work, not a miss on this pass

Walk the sections in order. The last section is things to glance at while you are already on that screen.

---

## Composer plot

### Drag a box that sits under another

Look at: select a slot that is covered, then drag it from inside its box. A still click (under about 4px) picks the front slot instead.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Still click picks the front slot

Look at: two overlapping boxes. Press on the overlap and release without moving. The front slot becomes the selection. Resize handles only count on the slot that is already selected.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Hover ring

Look at: move over a plot box that is not selected. A teal outline marks the slot a click will take. The selected slot does not get that ring. Hovering a layer row of a covered box still shows the ring. A cannon recolors the cone. Hidden boxes and a drag stay unmarked.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Double-click text

Look at: double-click a text box on the plot. The text editor opens for the front slot. A layer row, a group, and a covered text slot do not open it. A drag that you just saved does not open it either.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Plot name

Look at: only the selected slot shows its name above the box. No selection means no name. Hover does not show a name. The name is a drag handle, including past the stage and on a cannon. A selected member shows that member's label. A selected group shows the group's label.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Plot name size

Look at: Settings → App → **Plot name size**, after Token. Default 10. Try 8 and 24. The name on the plot follows. Cancel throws the edit away.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Undo and Redo

Look at: Ctrl+Z and Ctrl+Y, not while typing in a field. One layout step: plot drag, nudge, transform, reorder, Trash, Group, Duplicate. A reload forgets the step. The eye and Add slot are outside that step. Ctrl+Z during a drag does nothing.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Layer list

### Rename

Look at: double-click the label, press F2, or choose Rename on the slot menu. Same save as the inspector Label. Escape restores the old label. Changing the selection commits. A cleared label stays cleared.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Find

Look at: the text field at the top of the layer list. Rows whose label and id do not contain the text hide. A group stays when a member matches. Clear the field and the full list is back. The plot does not hide. While the field has text, a row drag does not reorder. The row you are renaming stays visible. Triggers has no Find.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Lock

Look at: the lock icon on the layer row, not the eye. Locked holds that box on this overlay. Drag, nudge, resize, and Trash skip it. Hide, Rename, Fire, Update, and Stop still work. **Also on** another overlay is not locked there. A group lock holds the group box. Members keep their own lock.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Row chrome

Look at: the kind icon is smaller than the eye, filled with the slot color, and leads the name. Hide and Lock sit at the right end and stay plain until hover. The group chevron is on the left and folds the members. The color dot is gone.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Stack

Look at: the layer list is the only stack control. **On top** is gone from the inspector. Front is the top of the list. Drag a row to reorder.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Slot menu and dialogs

### Right-click menu

Look at: right-click a layer row or a plot box. Hide/Show, Group, Ungroup, Duplicate, Trash. An empty plot opens Add slot. Another right-click closes the first menu. The file menu and this menu close each other. Left and Right do not nudge the box while the menu is open. A press outside the menu closes it.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### One dialog

Look at: asks and failures share the existing panel. Delete uses the danger button. Changing a slot id asks in that dialog. Failures leave the status line.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Themes

Look at: Settings → themes. The names are the real themes, as a working select. (A slot-menu name clash had painted them as a dead option list.)

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Inspector and motion

### Field rows

Look at: the inspector. The name sits beside each control, same height as the sliders. Short choices are segments. Long lists stay menus. Media is **Pick a file**, then the current name. A slider is one row: name, track, number, unit. The pane grows with the window, about 260 to 340.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Opacity

Look at: **Opacity** on text, image, gif, and video. 0–100. Left alone, a saved slot stays fully visible. The plot fill and the overlay use that number under the motion fade. Motion still fades out. Confetti and emote have no slider, and a save drops the number. Clear the field and save: it stays fully visible, not invisible.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Play

Look at: **Play** on the Motion section. It runs In, then Out, on the plot fill of the selected slot. The overlay stays as it was. Duration does not start. Confetti and emote keep Play off. A group plays the group box. Starting another play, or changing the selection, stops the one on the plot.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Fifths

Look at: the canvas row, next to thirds, center, and safe. **fifths** draws and snaps on the plot only. OBS does not draw it.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Hints and keys

### Hints

Look at: the question-mark at the right of the canvas row. Same box as 720p, icon only. On uses the selected border. Hover shows the name and one sentence. File menu **Help** still opens the manual.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Keys match the tips

Look at: the Keys table on the Composer page (Help). The sentences match the hover tips and the slot menu, including F2, Paste, Undo, and Select more.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Multi-select

### Ctrl-click

Look at: Ctrl-click a layer row or a plot box to add or remove that slot. A click without Ctrl is one slot. Escape clears the set. Each selected slot shows its name.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Nudge and Trash

Look at: arrows and Shift+arrows move every selected slot 1px or 10px. Trash takes the set. A locked slot stays.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Group

Look at: select two or more top-level slots that can go in. **Group** wraps them. The box is their union and each keeps its place. A group, a member, a locked slot, confetti, or emote stays out, and Group stays off unless every selected slot can go in.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### One slot only

Look at: with more than one selected, Rename, F2, Ungroup, and Duplicate stay off. Align buttons are gone. Snap is how a box lines up with the grid and with other slots.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Paste and text

### Paste

Look at: copy a picture, click the plot (not a text field), Ctrl+V. A selected image or gif gets that file. Any other selection, or none, adds an image slot and assigns the picture. A video, an audio file, or a URL does nothing. Text in a field still pastes into that field.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Time left

Look at: the text editor chip **Time left**. It inserts `[[time left]]`. Fire the slot with a duration and watch Overlay preview: the mark becomes the remaining whole seconds, once a second. Blank or zero duration stays blank. Stop clears it with the slot. On a group member the clock is the group's duration.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Settings → App

### Solo audio

Look at: Settings → App → **Solo audio**. Off until you check it. With it on, fire a second video or audio: the first sound goes down. Text, image, gif, confetti, and emote stay up. A group with a video or audio member counts as sound. Update does not stop the others. Triggers Settings has no checkbox, and OK there leaves yours on.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Emotes

### Emote slot

Look at: add an **emote**. Style is Rain or Burst. Emotes is One, These, or All on. **Linger** is optional. Density, Speed, and Size are on the slot. Burst also has Aim and Spread. Pictures come from Settings → **Emotes**. Pieces do not use slot Opacity. The slot stays top-level.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Emote settings

Look at: Settings → **Emotes**. Twitch login, Channel, Global, Animated, **Sync emotes**, **Find**, and a tile for each picture. A tile is on or off. **Sync emotes** downloads them into the app. OK keeps which ones are on. Fire a slot whose list resolves to nothing: it does not go on stream.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Linger

Look at: play-once, Linger off, duration blank: the shot ends when the pictures are gone. Linger on: they bounce until they rest, and the slot stays until Stop.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Triggers

### Last fire

Look at: under the slot list. Newest ok show and update: time, slot, and the vars that arrived. Empty stays empty. Stop, Stop all, and a YouTube failure are not in this list.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Fire again

Look at: **Fire again** on a last-fire row sends those same vars. The **Fire** button on a slot row still uses the Ada sample. A missing slot does not invent a fire.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## File menu

### Export and Import

Look at: file menu on Composer and on Triggers. **Export** saves this collection and the media its slots use, not the whole media folder and not the database. **Import** asks for the file, adds a collection, and leaves the active one. A taken name becomes `copy`, then `copy 2`. A bad or cut-off file does nothing.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Duplicate collection

Look at: **Duplicate collection** next to Export. It copies slots, placements, canvas, and the OBS scene collection lock into a new collection and does not switch. Media files stay shared. It does not pack the bytes into a file.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Collection and Overlay chips

Look at: the top bar. Collection is a folder chip. Overlay is a stack chip beside it on Composer. Triggers has the Collection chip only. Same height as the other chips on that row.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

---

## Glance while you are there

These are fixes on top of the items above. Check them in the same pass.

### Rename keeps the typed label

Look at: rename a slot in a way that asks about the id. The label you typed is the one that saves, on the row and in the inspector.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Video opacity

Look at: set Opacity on a video below 100 and Fire. The picture itself is that solid. The box transform does not blank the frame.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Solo audio keeps the new take

Look at: Solo audio on, two audio slots. Fire the second. The first goes down. The one you just fired stays up.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Export file name

Look at: export a collection whose name has spaces or odd characters. The download name keeps letters, numbers, dots, and dashes.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Trash a group

Look at: trash a group that has members. The group and the members go. No error about a member that is already gone.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:

### Locked group kind

Look at: lock a group. It cannot become another kind. Refit and Ungroup skip a locked member.

- [ ] Good
- [ ] Adjust
- [ ] Todo

Notes:
