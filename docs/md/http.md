# HTTP

You copy these links from [Triggers](triggers.md). You do not type them.

Fire a slot named `follow`, and fill `{user}` with Ada:

`http://127.0.0.1:18745/api/popup/follow?user=Ada`

Stop that slot: the same link with `/stop` on the end. Change the words while it is already up: that link with `/update` on the end (`?user=Bea`). **Stop all** is `http://127.0.0.1:18745/api/popup/stop_all`.

A group link fires the whole group. Links for slots inside a group do not work on their own.

These addresses only work on the PC running Hesh Ups.

## Extras on the link

Anything after `?` can fill `{curly braces}` in the text. `{user}`, `{amount}`, and `{message}` are the usual ones. They are not special — a `{name}` in the text is filled by `name=` on the link.

| Add | What it does |
| --- | --- |
| `user`, `amount`, `message`, … | Fills that word in the text |
| `duration_ms` | How long this time, in milliseconds (Fire only; Update leaves the timer alone) |
| `media` | A different file for this time |
| `volume` | 0–100 for this time |

If you set a token in Composer **Settings**, the link Triggers copies already includes it. Leave the token empty unless you want that.

The overlay Browser Source is optional setup. See [OBS](obs.md).
