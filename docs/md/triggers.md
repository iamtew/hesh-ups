# Triggers

Open from the tray (WebView or system browser): `http://127.0.0.1:18745/triggers/`.

This is the operate list: every **top-level** slot (a group is one row). It is not the Composer plot. Lay out boxes in [Composer](composer.md); fire them here or from Streamer.bot / Stream Deck using the copied URLs.

| Control | What it does |
| --- | --- |
| **Fire** | Same popup URL as production, sample `{user}` → Ada (same as Composer **Test**). Retrigger while live restarts the slot. |
| **Stop** | Takes that slot down (`/api/popup/{id}/stop`). Labels stay Fire and Stop; they do not swap. |
| **Fire all** | Every enabled top-level slot with Ada. |
| **Stop all** | Panic clear (`/api/popup/stop_all`). Two buttons, not a toggle. |
| **Copy fire URL** / **Copy stop URL** | Paste into Streamer.bot or Stream Deck HTTP. Token, if set, is `?token=` on the paste. The paste does not include `user=Ada` — that is Test only. |

Green live mark = that slot is on air. Disabled slots stay on the list, dimmed; fire 404s until the Composer eye is on.

Group members are not rows. Fire the group id.

Query keys (`user`, `amount`, `duration_ms`, …) are on [HTTP](http.md).
