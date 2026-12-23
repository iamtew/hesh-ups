# OBS

OBS is optional. Overlay URLs work if you add Browser Sources by hand. Composer **Settings → OBS** can do it for you.

## By hand

Leave the collection **Not locked**. In OBS, add one Browser Source per overlay:

- Name `Hesh Ups · {overlay}` (the overlay name in Composer, such as **Hesh Ups · Main**).
- Address `http://127.0.0.1:18745/overlay/` for the first overlay, or `http://127.0.0.1:18745/overlay/{id}/` for the others. Copy overlay URL from Composer. If OBS is on another PC, turn on **Allow other PCs on this network** in Settings → **App**, restart Hesh Ups, and paste the LAN overlay URL from that same App page.
- Width and height match that overlay’s canvas. A smaller canvas in Composer is the smaller source. Custom FPS 30. Turn on **Control audio via OBS**. Browser Source Hardware Acceleration stays on (OBS Settings → Advanced).

Fire and Stop stay in Hesh Ups. OBS does not need a websocket password for this path.

## Helper (websocket)

1. In OBS: Tools → WebSocket Server Settings → turn it on. Copy the password.
2. Paste it into Composer **Settings → OBS**. If it still says **OBS offline**, the password is wrong.
3. Confirm the **OBS scene collection** name is the set you want sources on. Hesh Ups never creates or switches OBS scene collections.
4. **Match OBS** if you want the Composer plot to use the same canvas size as OBS.
5. Tick the scenes that should get the sources, and **Front** or **Back** on the stack. Tick at least one scene.
6. **Create / update Browser Source**. It asks first. That creates or updates `Hesh Ups · {overlay}` on the scenes you ticked and **locks** this collection to that OBS scene collection. Unticked scenes lose those sources. With none ticked, Hesh Ups leaves OBS alone. OBS on this PC gets `http://127.0.0.1:…/overlay/`. OBS on another PC gets the LAN overlay URL.

If OBS later opens a different scene collection, the pill says **OBS mismatch**. Fire still works. Create / update stays off until you switch OBS back, or **Lock to** the live name (asks; does not write sources). **Clear lock** if you want the by-hand path again.

Sources do not hide themselves between popups. If something else already uses a `Hesh Ups · …` name and it is not a Browser Source, Hesh Ups leaves it alone. Renaming an overlay does not delete the old OBS input.

Fire and Stop stay in Hesh Ups. OBS does not switch scenes from this app.
