# Triggers

Open it from the tray while you are live: click **Triggers**. The brand menu is the same as Composer: the name opens that window, and the icons are **Open in browser** and copy URL. **Settings** is in that menu. Paste **Copy triggers URL** into OBS **Docks → Custom Browser Docks** if you want the list as a dock. If OBS is on another PC, use the LAN Triggers dock URL from Settings → **App** after **Allow other PCs on this network**. That dock can Fire. Settings, Import, and opening Composer stay on this PC.

This is the list of every top-level slot in the collection that is on. A group is one row. It is not the Composer canvas. Place the boxes in [Composer](composer.md). Fire them here. When the list is empty, **Composer** opens that window. Open **Streamer.bot import** on this bar so Streamer.bot can Fire and Stop. See [Streamer.bot](streamerbot.md). **Copy fire URL** is the fallback.

**Collection** on the bar is that set. Picking another name runs **Stop all**, then this list is the other set. If a popup is on air, it asks in the app first. Delete collection asks too. The same trigger name can exist in two collections; Fire hits the one that is on. The brand menu matches Composer: **New collection**, **Duplicate collection**, **Export**, **Import**, **Rename collection**, **Delete collection**. **Export** saves this collection as one file. **Import** adds a collection from that file and does not switch. New and Duplicate do not switch. Delete of the one that is on switches to another collection. The last one stays.

| Control | What it does |
| --- | --- |
| **Fire** | Shows that slot, with the sample name Ada (same as Composer **Fire**). Fire it again while it is up and it starts over. It does not toggle off. A banner uses this same button. Blank duration in Composer is a banner on text, pictures, spin, gifs, wash, loop clips, and loop particles. Once video, audio, particles, and emote without Linger end on their own. See [Composer](composer.md#how-long-it-stays). |
| **Update** | Changes the words (Ada sample) without taking it off. Does nothing useful if it is not already up (the app says it is not visible). |
| **Stop** | Takes that slot down, including a banner that would otherwise stay. The buttons stay Fire, Update, and Stop. They do not swap. |
| **Fire all** | Asks first, then fires every slot that is turned on, with Ada. |
| **Stop all** | Clears everything. Two buttons, not one toggle. No Update all. |
| **Streamer.bot import** | The operator path. Opens a panel. **General pack** is Fire, Update, Stop, and Stop all. **This slot** bakes in that id (the same list as this page). Then **Copy Streamer.bot import** or **Save Streamer.bot import**. Save writes a `.sb` to drag onto Streamer.bot Import. See [Streamer.bot](streamerbot.md). |
| **Add Streamer.bot event** | Under the row. Opens a list: **Find**, then **On a slot** when this collection already uses that event, then one group per switch that is on. Alerts first, then **More**. Adding starts on **Fire**. A channel reward asks **Reward title** and does not add when the title is empty. |
| **Copy fire URL** / **Copy update URL** / **Copy stop URL** | Fallback for Stream Deck, Mix It Up, or if Import fails. Fire is the link icon marked **F**. Stop is the same icon marked **S**. If you set a token in Settings, the link already includes it. Fire and update include a sample for each `{name}` in the text (a group includes its members): `user` is Ada, `amount` is 500, `message` is hello-there, and any other name is a stable two-word sample. Replace those with what the bot should send. Stop does not include them. The Fire button still uses Ada only. If the slot has a YouTube URL or ID, the paste includes `playlist` or `yt`, and does not also fill the words that fetch provides. |

Paste **Copy fire URL** and **Copy stop URL** as two Stream Deck actions, or if Import fails. There is no extra banner path.

A green mark means that slot is on stream. Slots with the eye off stay on the list, dimmed, and will not show.

Under **Fire**, **Update**, and **Stop**, each Streamer.bot event on that slot is one line when its switch is on. The line shows the name, **Fire** and **Stop** (both stay; the one in use is marked), the reward title when there is one, and **Trash**. **Fire all**, the row buttons, and **Fire again** do not use these lines. Settings → **Streamer.bot** is the same host, port, password, and six switches as Composer. Unticking a platform hides those lines and stops new ones. The saved lines stay.

**Twitch · GiftSub** fires a targeted gift and one random gift. A bomb of two or more does not fire or stop that line. Bind **Twitch · GiftBomb** if bombs should show. **Copy fire URL** on GiftSub still fires.

Group members are not their own rows. Fire the group.

**Last fire** sits under the list. Each row is a successful Fire or Update: the time, the slot, and the values that came in with it. **Fire again** sends those values back to that slot. It is not the Ada sample on **Fire**. If the slot is gone, the row stays and **Fire again** does not. An empty log stays empty.

Words in `{curly braces}` in your text are filled from Streamer.bot arguments on Fetch URL. See [Streamer.bot](streamerbot.md) and [HTTP](http.md).
