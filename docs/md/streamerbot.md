# Streamer.bot

Streamer.bot is the brain. Hesh Ups writes a Streamer.bot **Import** for you. You do not Export from Streamer.bot, and you do not edit `data/actions.json`. The actions are **Fetch URL** (GET). Do not use **Open URL** — that opens a browser.

**Import** is only on **Triggers**. It is not in Composer. Settings → **Streamer.bot** on Composer and Triggers is the connection: host, port, password, and the switches **Twitch**, **YouTube**, **Kick**, **Tips**, **Hardware**, and **Other**. The app dials Streamer.bot and can Fire or Stop a slot when an event arrives. A Fetch URL on that same event still fires. The second show starts the slot over. The app does not drop one of them.

**Save Streamer.bot import** is the reliable path. **Copy Streamer.bot import** is the same string for a small pack.

## Import

1. Tray **Triggers**. On the bar, **Streamer.bot import**.
2. Pick **General pack** (Fire, Update, Stop, Stop all) or **This slot** (that id, from the same list as the page, including dimmed rows).
3. **Save Streamer.bot import**. Drag the `.sb` onto Streamer.bot **Import** → **Import String**. Or **Copy Streamer.bot import** and paste. Update Streamer.bot first. If drag-drop does nothing, Streamer.bot may be **Run as administrator** — then open the `.sb` in Notepad, Select All, paste. Or do not run Streamer.bot as admin.
4. Overwrite actions with the same names and ids. That **updates**. Fresh random ids would duplicate. Hesh Ups keeps the ids stable.
5. Test Trigger on `Hesh Ups · Fire` only after you Set Argument `slot` (the slot id). An empty `%slot%` in the path is a bad request. Or Test that slot’s Fire action from a **This slot** pack.

If Import says the string is invalid, **Copy fire URL** on the Triggers row is the fallback. Paste that GET link into a Fetch URL you make by hand. See [Triggers](triggers.md) and [HTTP](http.md).

## Your Follow (or bits) action

Do **not** hang Follow / redeem / bits triggers on the imported Hesh Ups rows if you will **Save** again. Re-import overwrites those actions and **clears triggers** attached to them.

Keep the Twitch trigger on **your** action:

1. Set Argument `slot` to the slot id (`follow`, …).
2. **Run Action** `Hesh Ups · Fire`. Arguments copy into Run Action.

Or import **This slot** and Run `Hesh Ups · follow · Fire` from your action. Still keep the Twitch trigger on your row.

Bits and donate: Set Argument `amount` from `%bits%` (or the field your platform uses). Chat text: Set Argument `message` from `%rawInput%` when you need it. `{user}` on the overlay is Streamer.bot `%user%` (display name). Login is `%userName%`.

## What the pack contains

**General pack** (`hesh-ups.sb`): `Hesh Ups · Fire`, **Update**, **Stop**, **Stop all**. Fire and Update GET `{origin}/api/popup/%slot%` with `user`, `amount`, and `message`. Stop is token only.

**This slot** (`hesh-ups-{id}.sb`): Fire / Update / Stop for that id. Query keys are only the `{placeholders}` in that slot’s text (a group includes members). A leftover `%name%` that Streamer.bot did not fill is dropped by Hesh Ups so the overlay never paints `%user%`.

No C#, no commands, no auto-run. Fetch URL Variable Name is filled; parse JSON can stay off.

## Events

On a Triggers row, **Add Streamer.bot event** picks an event. **Fire** shows the slot. **Stop** takes it down. Both stay on the line. A channel reward needs the reward’s name. Chat, whispers, and the rest of **More** fill `{user}`, `{amount}`, and `{message}` from the first field that has them.

**Twitch · GiftSub** is a targeted gift or one random gift. `{user}` is the recipient. A bomb of two or more also sends those GiftSub events; Hesh Ups skips them on the websocket. Bind **Twitch · GiftBomb** for the bomb. `{user}` is the gifter and `{amount}` is the total. A Fetch URL on GiftSub still fires.

The app only listens. It does not send chat, run a Streamer.bot action, or replace the Fetch URL import.
