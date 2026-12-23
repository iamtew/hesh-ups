# HTTP

For Streamer.bot, use [Streamer.bot import](streamerbot.md) on [Triggers](triggers.md). These GET addresses are what that Import **Fetch URL** hits. **Copy fire URL** is the fallback if you paste a link by hand (Stream Deck, Mix It Up). You do not type them.

Fire a slot named `follow`, and fill `{user}` with Ada:

`http://127.0.0.1:18745/api/popup/follow?user=Ada`

Stop that slot: the same link with `/stop` on the end. Change the words while it is already up: that link with `/update` on the end (`?user=Bea`). **Stop all** is `http://127.0.0.1:18745/api/popup/stop_all`. There is no separate banner URL. Blank duration in Composer stays until that `/stop` when the slot is a banner. Once video, audio, particles, and emote without Linger end on their own. See [Composer](composer.md#how-long-it-stays).

A group link fires the whole group. Links for slots inside a group do not work on their own.

These addresses only work on the PC running Hesh Ups. Streamer.bot on this PC keeps using `127.0.0.1`.

## Extras on the link

Anything after `?` can fill `{curly braces}` in the text. `{user}`, `{amount}`, and `{message}` are the usual ones. They are not special — a `{name}` in the text is filled by `name=` on the link.

**Copy fire URL** and **Copy update URL** already list each `{name}` from that slot (a group includes its members), with a sample: Ada, 500, hello-there, or a stable two-word stand-in. Swap the samples for the bot’s own values. **Copy stop URL** has none of them. The Fire button on Triggers still sends only Ada.

| Add | What it does |
| --- | --- |
| `user`, `amount`, `message`, … | Fills that word in the text |
| `playlist` | Public YouTube playlist URL or id. Fills `{title}`, `{channel}`, `{playlist_title}`, `{ticker}`, `{list_id}` unless you already set those on the link |
| `yt` | YouTube watch URL or video id. Same fill via `{video_id}` |
| `duration_ms` | How long this Fire, in milliseconds. `0` means no wall-clock this time, even if the slot has a timer. A banner still stays until **Stop**. Once video, audio, particles, and emote without Linger still end on their own. Omit it to use the slot. Update leaves the timer alone |
| `media` | A different file for this time |
| `volume` | 0–100 for this time |

`{ticker}` is each `title by channel`, separated with a bullet. Composer **YouTube URL or ID** is the same thing when the link has no `playlist` or `yt`. Triggers copies that onto the fire URL. The playlist has to be public; there is no API key. If the fetch fails, the popup still shows and those words become `Could not load playlist. Is it public?` or `Could not load video`.

If you set a token in Composer **Settings**, the link Triggers copies already includes it. Leave the token empty unless you want that. **Allow other PCs on this network** needs a token.

A leftover Streamer.bot `%name%` on the query is omitted. The overlay does not paint `%user%`.

Use **Fetch URL**, not Open URL.

The overlay Browser Source is optional setup. See [OBS](obs.md).
