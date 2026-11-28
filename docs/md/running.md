# Running

## Install

Download the zip or MSI from the [latest Release](https://github.com/iamtew/hesh-ups/releases/latest). Payload is `hesh-ups.exe` only. First run creates `%APPDATA%\hesh-ups\` (SQLite, log, `media/`).

The build is **not code-signed**. Windows treats it as uncommon. That is expected.

Work-around, in this order:

1. Browser (Edge/Chrome): **Keep** / **Keep anyway** on the download bar — not Discard.
2. MSI or first run of the exe: **Windows protected your PC** → **More info** → **Run anyway**.
3. Zip: extract, then the same SmartScreen box on first launch if Windows still marked the file.

**Open window** needs [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/). **Open in browser** still works without it. A second start shows a dialog (port `18745` already in use) — use the tray icon that is already there.

## First stream

1. Launch **hesh-ups** from the Start Menu. Tray icon, no console.
2. In OBS: Tools → WebSocket Server Settings → enable. Copy the password into Composer **Settings → OBS**. If the OBS pill stays disconnected, the password or host is wrong.
3. **Create/update Browser Source**. That puts `hesh-ups` on every scene in the current collection.
4. Composer: **+** a slot, **Test**. Tray **Overlay preview** and the OBS source should show it.
5. Tray **Triggers**: **Copy fire URL** into Streamer.bot or Stream Deck. Leave the fire token empty unless you set one.

Systray:

- Composer — plot of named boxes (`/composer/`); Open window (WebView) or Open in browser
- Triggers — fire/stop every top-level slot and copy trigger URLs (`/triggers/`); Open window (WebView) or Open in browser
- Overlay preview — program (same page OBS loads, empty until fire); Open window or Open in browser
- OBS connected / disconnected
- Run at login
- Open data folder
- Exit

Add **one** Browser Source named `hesh-ups` (Composer can create it): URL `http://127.0.0.1:18745/overlay/`, size = canvas (default 1920×1080), Control audio via OBS on. Bind is localhost. Port `18745`.
