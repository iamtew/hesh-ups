# Hesh Ups

<img src="docs/img/logo-128.png" alt="hesh-ups" width="96" height="96">

Place your popups once. Streamer.bot fires them on stream in OBS.

Windows tray app. One operator, one box. Streamer.bot is the brain.

[Download](https://github.com/iamtew/hesh-ups/releases/latest) · [Website](https://iamtew.github.io/hesh-ups/) · Documentation: [site](https://iamtew.github.io/hesh-ups/docs.html) · [files](docs/md/overview.md)

## Jobs

- **Place** boxes in Composer. Text, image, spin, gif, video, audio, or a group.
- **Fire** and **Stop** from Streamer.bot. **Streamer.bot import** on Triggers. **Copy fire URL** is the fallback.
- **One** see-through Browser Source per overlay in OBS, named `Hesh Ups · {overlay}`. Sound is included.

## First stream

1. Open **Hesh Ups** from the Start Menu. You get a tray icon, no black window.
2. In OBS: Tools → WebSocket Server Settings → turn it on. Paste the password into Composer **Settings → OBS**.
3. **Create / update Browser Source** in Composer Settings, or add Browser Sources by hand. Tick which scenes get them.
4. In Composer: **+** a slot, then **Fire**. Overlay preview and OBS should show it.
5. Tray **Triggers**: **Streamer.bot import**, then **Save Streamer.bot import**. **Copy fire URL** is the fallback.

Running (Windows warning, tray menu): [site](https://iamtew.github.io/hesh-ups/docs.html#running) · [file](docs/md/running.md)

Twitch chat, TTS, donations, goals, and chat boxes stay in Streamer.bot. Windows only.

## Build

```
just run
just test
just build-dist
```

`just run` uses `%LOCALAPPDATA%\hesh-ups-dev` and does not touch the installed app's data.

MIT — see [LICENSE](LICENSE).
