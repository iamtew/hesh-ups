# Streamer.bot

Hesh Ups writes a Streamer.bot **Import** for you. You do not Export from Streamer.bot, and you do not edit `data/actions.json`. The actions are **Fetch URL** (GET). Do not use **Open URL** — that opens a browser.

**Save Streamer.bot import** is the reliable path. **Copy Streamer.bot import** is the same string for a small pack.

## Import

1. In Triggers, **Save Streamer.bot import** for the general pack, or that button on a row for one slot. Composer Layers and the brand menu use the same names.
2. In Streamer.bot: **Import**. Drag the `.sb` file onto **Import String**, or paste the copied string. Update Streamer.bot first. If drag-drop does nothing, Streamer.bot may be **Run as administrator** — then open the `.sb` in Notepad, Select All, paste. Or do not run Streamer.bot as admin.
3. Overwrite actions with the same names and ids. That **updates**. Fresh random ids would duplicate. Hesh Ups keeps the ids stable.
4. Test Trigger on `Hesh Ups · Fire` (set `slot` first) or on that slot’s Fire action.

If Import says the string is invalid, **Copy fire URL** still works. Paste that GET link into a Fetch URL you make by hand.

## Your Follow (or bits) action

Do **not** hang Follow / redeem / bits triggers on the imported Hesh Ups rows if you will **Save** again. Re-import overwrites those actions and **clears triggers** attached to them.

Keep the Twitch trigger on **your** action:

1. Set Argument `slot` to the slot id (`follow`, …).
2. **Run Action** `Hesh Ups · Fire`. Arguments copy into Run Action.

Or import that slot’s pack and Run `Hesh Ups · follow · Fire` from your action. Still keep the Twitch trigger on your row.

Bits and donate: Set Argument `amount` from `%bits%` (or the field your platform uses). Chat text: Set Argument `message` from `%rawInput%` when you need it. `{user}` on the overlay is Streamer.bot `%user%` (display name). Login is `%userName%`.

## What the pack contains

**General** (`hesh-ups.sb`): `Hesh Ups · Fire`, **Update**, **Stop**, **Stop all**. Fire and Update GET `{origin}/api/popup/%slot%` with `user`, `amount`, and `message`. Stop is token only.

**Per-slot** (`hesh-ups-{id}.sb`): Fire / Update / Stop for that id. Query keys are only the `{placeholders}` in that slot’s text (a group includes members). A leftover `%name%` that Streamer.bot did not fill is dropped by Hesh Ups so the overlay never paints `%user%`.

No C#, no commands, no auto-run. Fetch URL Variable Name is filled; parse JSON can stay off.
