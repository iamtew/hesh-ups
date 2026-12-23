# Running

## Install

Download the zip or the installer from the [latest Release](https://github.com/iamtew/hesh-ups/releases/latest). You get `hesh-ups.exe`. The first time it runs, it makes a folder for your layouts and media files.

Windows may warn you. The app is not from the Microsoft Store, so that warning is normal.

If it does:

1. In the browser (Edge or Chrome): **Keep** / **Keep anyway** on the download bar — not Discard.
2. Installer or first run: **Windows protected your PC** → **More info** → **Run anyway**.
3. Zip: unzip, then the same box on first launch if Windows still flags the file.

**Open window** needs [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) (a Microsoft piece most PCs already have). **Open in browser** works without it. If you start Hesh Ups again and it says it is already running, use the tray icon.

## First stream

1. Open **Hesh Ups** from the Start Menu. Tray icon, Composer window. No black console.
2. In OBS: Tools → WebSocket Server Settings → turn it on. Copy the password into Composer **Settings → OBS**. If it still says **OBS offline**, the password is wrong.
3. **Create / update Browser Source** in Composer Settings (it asks, and locks this collection to the live OBS scene collection), or add Browser Sources by hand and leave the lock empty. Tick which scenes get them. **Match OBS** if the plot should match the OBS canvas.
4. In Composer: **+** a slot, then **Fire**. Tray **Overlay preview** and the OBS source should show it.
5. Tray **Triggers**: **Streamer.bot import**, pick the pack, **Save Streamer.bot import**, drag the `.sb` onto Streamer.bot Import. See [Streamer.bot](streamerbot.md). **Copy fire URL** (the link marked **F**) is only the fallback. Leave the token in Settings empty unless you set one on purpose.

## Tray

- Composer — place the boxes. Opens at start. Click the tray item if you closed it. Bar **Triggers** / **Overlay preview** open those windows. The brand menu name opens that window; the icons **Open in browser** or copy the URL.
- Triggers — **Streamer.bot import**, Fire, Stop, and copy the links as fallback. Click the tray item. Same brand menu as Composer.
- Overlay preview — what OBS shows. Empty until something fires. Click the tray item.
- OBS connected / disconnected
- Run at login
- Open data folder
- Exit

Each overlay is one Browser Source, named `Hesh Ups · {overlay}` (for example **Hesh Ups · Main**). Composer can create them, or you can add them by hand. The first overlay is `http://127.0.0.1:18745/overlay/`; others are `http://127.0.0.1:18745/overlay/{id}/`. Size matches that overlay’s canvas. Turn on **Control audio via OBS**. Those addresses work on this PC. For OBS on another PC, Settings → **App** → **Allow other PCs on this network**, set a token, restart Hesh Ups, allow this port on a Private network, and do not forward it on the router. See [OBS](obs.md).
