# Triggers

Open it from the tray while you are live: click **Triggers**. The brand menu is the same as Composer: **Open window**, **Open in browser**, or copy the page URL for Composer, Triggers, and Overlay preview. **Settings** is in that menu. Paste **Copy triggers URL** into OBS **Docks → Custom Browser Docks** if you want the list as a dock.

This is the list of every top-level slot. A group is one row. It is not the Composer canvas. Place the boxes in [Composer](composer.md). Fire them here, or paste the copied link into Streamer.bot or Stream Deck.

| Control | What it does |
| --- | --- |
| **Fire** | Shows that slot, with the sample name Ada (same as Composer **Test**). Fire it again while it is up and it starts over. It does not toggle off. A banner (blank duration in Composer) uses this same button. |
| **Update** | Changes the words (Ada sample) without taking it off. Does nothing useful if it is not already up (the app says it is not visible). |
| **Stop** | Takes that slot down, including a banner that would otherwise stay. The buttons stay Fire, Update, and Stop. They do not swap. |
| **Fire all** | Fires every slot that is turned on, with Ada. |
| **Stop all** | Clears everything. Two buttons, not one toggle. No Update all. |
| **Copy fire URL** / **Copy update URL** / **Copy stop URL** | The link you paste into Streamer.bot or Stream Deck. If you set a token in Settings, the link already includes it. The paste does not include the test name Ada. If the slot has a YouTube URL or ID, the paste includes `playlist` or `yt`. |

Paste **Copy fire URL** and **Copy stop URL** as two Streamer.bot (or Stream Deck) actions: Fire to show a banner, Stop to hide it. There is no extra banner path.

A green mark means that slot is on stream. Slots with the eye off stay on the list, dimmed, and will not show.

Group members are not their own rows. Fire the group.

Words in `{curly braces}` in your text are filled from the link. See [HTTP](http.md).
