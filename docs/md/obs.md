# OBS

OBS is optional. You can add a Browser Source by hand. Composer **Settings → OBS** can do it for you.

1. In OBS: Tools → WebSocket Server Settings → turn it on. Copy the password.
2. Paste it into Composer **Settings → OBS**. If it still says **OBS offline**, the password is wrong.
3. **Match OBS** if you want the Composer plot to use the same canvas size as OBS.
4. Tick the scenes that should get the source, and **Front** or **Back** on the stack. Tick at least one scene.
5. **Create / update Browser Source**. That creates or updates the source named `hesh-ups` on the scenes you ticked. Unticked scenes lose it. With none ticked, Hesh Ups leaves OBS alone.

One source. It does not hide itself between popups. If something else is already named `hesh-ups` and it is not a Browser Source, Hesh Ups leaves it alone.

The source address is `http://127.0.0.1:18745/overlay/`. Size matches your canvas (1920×1080 unless you changed it or used **Match OBS**). Turn on **Control audio via OBS**.

Fire and Stop stay in Hesh Ups. OBS does not switch scenes from this app.
