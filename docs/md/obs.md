# OBS

obs-websocket v5 on `127.0.0.1:4455`. Password in Composer **Settings → OBS**, or click the OBS pill. The app reconnects in the background.

1. In OBS: Tools → WebSocket Server Settings → enable. Copy the password.
2. Paste it into Composer **Settings → OBS**. If the OBS pill stays disconnected, the password or host is wrong.
3. **Create/update Browser Source** on that Settings page (or `POST /api/obs/browser-source`). That creates or updates the named source and puts it on **every scene** in the collection that does not already have it.

One input; no auto show/hide. If the named source already exists as a different kind, hesh-ups will not overwrite it.

URL for that source: `http://127.0.0.1:18745/overlay/`, size = canvas (default 1920×1080), Control audio via OBS on.

Scene switch is separate from fire: Composer top-bar picker or `GET` / `POST` `/api/obs/scene/{name}`.
