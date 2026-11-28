# Overview

hesh-ups is a named, laid-out overlay for OBS. One operator, one Windows box, localhost.

Lay out named boxes on the Composer plot. Each slot is media and/or a text template. Hit a URL and that slot appears on stream. [Triggers](triggers.md) fires those URLs and copies them into Streamer.bot or Stream Deck. Composer outlines are not the stream picture.

## Jobs

| Who | Job |
| --- | --- |
| You | Plot slots in Composer. Fire and Stop from Triggers or HTTP. One Browser Source. |
| Streamer.bot (or anything that can open a URL) | The brain: chat, bits, decks. This app does not parse Twitch. |
| Viewer | The slot appears at its position. Spam the same URL: that slot restarts, it does not stack. |

## Not this app

Twitch, TTS, donations, goals, chat boxes. Those stay in Streamer.bot. No Linux/macOS. HTTP URLs are the integration — not a Streamer.bot or Stream Deck plugin.

Next: [Running](running.md). Then [Composer](composer.md), [Triggers](triggers.md), [Overlay](overlay.md). Wiring: [HTTP](http.md), [OBS](obs.md).
