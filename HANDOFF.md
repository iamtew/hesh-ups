# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

## Undo

Decided. Not built.

Ctrl+Z undoes the last edit. Ctrl+Y redoes it. One step, not a history panel. A new edit drops the redo. The step lives in the page, and a reload clears it. Do not store it in the database.

Undo writes the old values back through the same routes the edit used (`PUT`, `DELETE`, `POST .../place`, `POST .../duplicate`). A local-only revert is wrong: the next load puts the saved slots back. Do not undo by pressing the opposite button. Group mints a new id, and Duplicate mints new ids. Redo must put those same ids back, not call Group or Duplicate again.

One gesture is one step, including every slot that gesture writes. Dragging a member saves the member, the group, and the other members together (`putChain`). A layer-list reorder saves every sibling whose `z`, `parent_id`, or `x,y` changed. Arrow keys are one step on keyup, not one step per repeat.

The step is one of these:

- A plot gesture on pointerup: move, resize, or a cannon drag. A cannon drag restores Left, Top, aim, and spread together.
- An arrow-key nudge.
- Left, Top, Width, or Height committed from the inspector (`change` on `f-x` / `f-y` / `f-w` / `f-h`). One committed field is one step.
- A layer-list reorder.
- Trash. Snapshot the slot before the `DELETE`, and snapshot a group's members too. `also_on` means it left this overlay and the slot still exists: undo places that snapshot back on this overlay. A real delete removes the slot: undo writes the snapshot back with the same id.
- Group, Ungroup, or Duplicate. Snapshot what was created, what was deleted, and what was rewritten.

Not a step: the eye, Add slot, label and id, the text editor, theme, media, font, color, motion, the Aim / Spread / Density / Speed / Size sliders, 720p / 1080p, collection, Fire, Update, Stop. Ctrl+Z and Ctrl+Y inside an input, a textarea, or an open dialog stay with that field. The status line can say undone or redone. No new chrome.
