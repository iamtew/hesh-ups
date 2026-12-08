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
3. **Create / update Browser Source** in Composer Settings, or add a Browser Source by hand. Tick which scenes get it. **Match OBS** if the plot should match the OBS canvas.
4. In Composer: **+** a slot, then **Test**. Tray **Overlay preview** and the OBS source should show it.
5. Tray **Triggers**: **Streamer.bot import**, pick the pack, **Save Streamer.bot import**, drag the `.sb` onto Streamer.bot Import. See [Streamer.bot](streamerbot.md). **Copy fire URL** (the link marked **F**) is only the fallback. Leave the token in Settings empty unless you set one on purpose.

## Tray

- Composer — place the boxes. Opens at start. Click the tray item if you closed it. Bar **Triggers** / **Overlay preview** open those windows. The brand menu name opens that window; the icons **Open in browser** or copy the URL.
- Triggers — **Streamer.bot import**, Fire, Stop, and copy the links as fallback. Click the tray item. Same brand menu as Composer.
- Overlay preview — what OBS shows. Empty until something fires. Click the tray item.
- OBS connected / disconnected
- Run at login
- Open data folder
- Exit

You only add **one** Browser Source, named `hesh-ups`. Composer can create it, or you can add it by hand. Address `http://127.0.0.1:18745/overlay/`. Size matches your canvas (1920×1080 unless you changed it or used **Match OBS**). Turn on **Control audio via OBS**. That address only works on this PC.
