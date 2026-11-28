# OBS

Hesh Ups talks to OBS on this PC. The password goes in Composer **Settings → OBS**, or click **OBS offline** / **OBS connected**. If the connection drops, Hesh Ups tries again on its own.

1. In OBS: Tools → WebSocket Server Settings → turn it on. Copy the password.
2. Paste it into Composer **Settings → OBS**. If it still says **OBS offline**, the password is wrong.
3. **Create/update Browser Source** on that Settings page. That creates or updates the source named `hesh-ups` and puts it on every scene that does not already have it.

One source. It does not hide itself between popups. If something else is already named `hesh-ups` and it is not a Browser Source, Hesh Ups leaves it alone.

The source address is `http://127.0.0.1:18745/overlay/`. Size matches your canvas (1920×1080 unless you changed it). Turn on **Control audio via OBS**.

Switching scenes is not the same as Fire. Use the scene menu on the Composer top bar.
