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
