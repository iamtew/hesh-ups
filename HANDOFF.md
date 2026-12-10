# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

## Composer overlap

Decided. Not built.

Slots may overlap. Higher `z` is in front. Selecting a lower slot in the layer list does not let you drag it on the canvas: `pointerdown` on the plot takes the `.box` under the cursor, and that is the front slot. The only way to grab the lower one today is the eye on whatever covers it. Arrow keys and the inspector Left / Top already move the selection without that hit test.

**Drag keeps the selection. A click that does not move selects the front slot.**

The layer list is how a lower slot gets selected. The plot is where that slot is placed. Stack order does not change when you select.

- Pointer down inside the selected slot, or on one of its handles, belongs to that slot even when a higher box covers the point. Movement drags or resizes it.
- Pointer down outside the selection selects the front box under the cursor. That is what the plot does now.
- A click that does not move, on a covered spot, selects the front slot. That is how you take the small slot while a large one behind it is still selected: click once, then drag. Or click its row.
- Test the selection's handles before the box underneath, or a covered corner still resizes the front slot.
- Confetti, and emote Burst, are a dot and a cone. That is the hit target, not the stored width and height.
- The same rule for a group and for a member.
- A click is not a drag until the pointer moves a few pixels. A still click must not change Left / Top.

Rejected. Do not bring these back:

- Lock. The eye stays the hide control.
- Click-to-cycle the stack. A cycling click would change the selection when you touch the plot. The list already names the lower slot.
- Pick list, and a modifier that drags the selection from outside its box. The list is that job. Add one of these only if dragging the selection feels sticky in real layouts.
- Bring the selection to the front. Selecting must not change `z`.
- Isolation or solo. That is the eye on everyone else.
- Hit-testing only opaque pixels. Slots are boxes.

## Right-click menu

Not built. The rows are decided. The chrome below is the leading idea.

A right-click on a layer row or a plot box opens a small menu for that slot. Nothing like this exists. `#file-menu` is the brand menu (full-width buttons, 8px gaps). Do not reuse that layout. Do not use the browser's native menu on a layer row or the plot. A right-click in a text field keeps the browser menu (copy, paste, spelling).

The layer header is icon-only: **Group**, **Ungroup**, **Duplicate** (Ctrl+D), **Trash** (Delete). The eye on a row hides or shows that slot on this overlay. **Fire**, **Update**, **Stop**, **Copy fire URL**, and **Copy update URL** stay on the footer. They are not in this menu.

- One compact menu for a layer row and for a plot box. Same items, same names as the buttons.
- Right-click selects that slot first. On the plot that is the front box, same as a click that does not move. Then the menu is for that slot. Right-click does not start a drag.
- Rows on a slot: **Hide** or **Show** (one row; **Hide** while the eye is on, **Show** while it is off), then Group, Ungroup, Duplicate, Trash. Show a row disabled when that button is disabled, so the menu does not change shape. Shortcut on the right, in muted text, only when one exists.
- Right-click on empty plot: **Add slot** only. That opens the existing Add slot dialog. It does not list text, image, gif, video, audio, confetti, and emote in the menu.
- A hairline above **Trash**.
- Look: `--panel` fill, `--line` border, `--r` 3px, row about 28px, 16px icon, label, shortcut. Hover fills `--lift`. Flip inward at the window edge. Escape, a click outside, or another right-click closes it. Arrow keys move, Enter runs the row. One menu at a time. Opening this closes the file menu, and the reverse.
- Flat list. No submenu until the list is too long to scan.

Rejected until this list stops being enough: a native Windows menu, a second copy of the file menu, Fire / Update / Stop / copy URLs in this menu, and new commands that are not already a button (Bring forward, lock, paste). Stack order stays a drag in the layer list.

## Undo

Decided. Not built.

Ctrl+Z undoes the last edit. Ctrl+Y redoes it. One step, not a history panel.

The last edit is one of: a geometry change (drag, resize, arrow nudge, or Left / Top / Width / Height), Trash, Group, Ungroup, or Duplicate. Inspector text, theme, media, and motion are not this step.

## Plot hover

Decided. Not built.

The plot shows which slot a click will take before the click.

- Hovering a box on the plot draws a quiet outline on that box. It is not the selection outline.
- Hovering a row in the layer list lights that same box on the plot.
- On an overlap, the outline is the front box, the one a still click selects.
- Confetti and emote Burst use the dot and the cone.

## Double-click text

Decided. Not built.

Double-click a text slot on the plot opens the existing text editor. The same editor the Text field opens. Other kinds do nothing on double-click. A double-click does not start a drag.
