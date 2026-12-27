# Composer

It opens when the app starts unless you uncheck **Composer** under Settings → App → Open at start. Click the tray **Composer** item if you closed it. Triggers and Overlay preview stay closed unless those Open at start boxes are on.

The brand menu has one row each for **Composer**, **Triggers**, and **Overlay preview**. The name is **Open window**. The icons on the right are **Open in browser** and the copy URL. The same menu is on Triggers. Paste **Copy overlay URL** into an OBS Browser Source, **Copy triggers URL** into OBS **Docks → Custom Browser Docks**. Those copies are this PC. The other PC uses the LAN URLs in Settings → **App**.

The top row **Triggers** and **Overlay preview** still open those windows. Overlay preview and **Copy overlay URL** follow the overlay you are looking at. **Copy triggers URL** is unchanged. **720p**, **1080p**, **Width**, **Height**, **Grid** (a grid icon), and **Snap** (a magnet) sit on the row under that. **Hints** is the question mark, in the same box as **720p**, at the right of that row. Hints shows the name and the sentence when you point at a control. It stays off until you turn it on, and only for this window. The list is [Keys](#keys). Arrow keys nudge the selected boxes 1px (Shift is 10). A locked box stays. Delete trashes the selected boxes and skips a locked one. Ctrl-click adds or removes a slot. Snap lines a box up with the grid and the other slots. Ctrl+D duplicates the selected top-level slot. Ctrl+Z undoes the last layout edit. Ctrl+Y redoes it. One step. A reload forgets it. Escape closes Rename, then a menu, the color pop, a dialog, or the text editor, then Hints, then the selection. An empty canvas shows **Add slot**, which opens the add dialog.

**Collection** on the top bar is the popup set that is on. One at a time. Picking another name runs **Stop all**, then Composer, Triggers, and `/overlay/` show that set. If a popup is on air, it asks first. The brand menu has **New collection**, **Duplicate collection**, **Export**, **Import**, **Rename collection**, and **Delete collection**, then **New overlay**, **Rename overlay**, and **Delete overlay**. New and Duplicate do not switch. **Export** saves this collection as one file, including the media those slots use. **Import** adds a collection from that file and does not switch. Two collections cannot share a name. Delete collection and Delete overlay ask in the app. New and Rename do too. A switch while something is on air asks. The last overlay cannot be deleted. Deleting the one that is on switches to another collection and stops what is on air. The last collection cannot be deleted. Media files stay. The same trigger name can exist in two collections; the link hits whichever is on. A save from the collection you were just looking at does not land on the new one. **Collection** and **Overlay** are icon chips on the top bar, folder then stack. **Overlay** is the canvas you are editing. Switching it does not stop what is on air. Each overlay is its own URL. **Copy overlay URL** for the first one is `/overlay/`. The others are `/overlay/{id}/`. Paste each into its own OBS Browser Source and stack them. **720p**, **1080p**, **Width**, **Height**, and **Match OBS** save the canvas of the overlay you are looking at. Type a portrait size such as `1080`×`1920` in **Width** and **Height**. **Create / update Browser Source** still updates the one named source on `/overlay/`.

Three areas: the list of slots, the canvas, and the panel on the right. The bottom bar is the canvas size, the pointer in canvas pixels, **Zoom out**, the live percent, **Zoom in**, and **Fit**. File menu → **Settings**, or click **OBS offline** / **OBS connected**, for OBS, Streamer.bot, Run at login, **Plot name size**, and **Emotes**. **Streamer.bot** is host, port, password, and the switches **Twitch**, **YouTube**, **Kick**, **Tips**, **Hardware**, and **Other**. Until you press **OK**, Twitch, YouTube, and Kick are on and the other three are off, and that is not saved yet. The line says **Connected** or **Disconnected**. The event list is on Triggers, not here. **OK** saves. **Cancel** throws the edit away. **Allow other PCs on this network** is under **App**, after **Token**, off until checked. It needs a token. **OK** saves it. Restart Hesh Ups. Allow this port on a Private network. Do not forward it on the router. While it is on, Settings shows the LAN overlay URL and the LAN Triggers dock URL for the other PC. Composer, Settings, and this-PC copy URLs stay on `127.0.0.1`. **Plot name size** is under **App**, after that switch. It is the size of the selected slot's name on the plot, in px. **Solo audio** is under **App**, off until checked. While it is on, firing a video, an audio, or a group that has one stops the other videos and audios. Text, image, gif, spin, confetti, smoke, hearts, emote, and wash stay up. **Update** does not stop them. **Canvas background** and **Overlay preview background** are under **App**, after **Solo audio**. Each is **Black**, **Studio navy**, **Checkerboard big**, or **Checkerboard small**. Canvas starts **Black**. Overlay preview starts **Studio navy**. **Mute preview audio** is under **App**, after **Overlay preview background**, off until checked. While it is on, Overlay preview plays video and audio muted. OBS still hears them. Triggers Settings does not show them. **Emotes** is the Twitch login, **Channel**, **Global**, **Animated**, **Sync emotes**, **Find**, and a preview of each picture. A tile is on or off. **Sync emotes** downloads them into the app. **OK** keeps which ones are on.

## Layout vs stream

The dashed boxes are where popups will sit. They are not what viewers see. The selected slot's name sits above its box, not inside the popup. Other boxes have no name. Hover does not show one. Click-preview type is laid out in canvas pixels, the same as Overlay.

Composer opens at **Fit**: the whole canvas sits in the pane. **Fit** on the bottom bar returns there. **720p**, **1080p**, typed **Width** and **Height**, and **Match OBS** also return to Fit. **100%** is one canvas pixel per CSS pixel. The percent on the bar is the live zoom. **Zoom out** and **Zoom in** step that percent. Hold Space and roll the wheel over the plot to zoom. Hold Space and drag to pan. The wheel without Space does not zoom. Zoom and pan change this window only. They are not saved. A box may sit fully or partly outside the canvas, including a box larger than the canvas. Overlay preview and OBS show only the part that sits on the canvas. Layers still lists the slot. Fire still runs.

Click a slot to preview it. `{user}` shows as Ada (same as **Fire**). Other placeholders show their names unless the text editor loaded real YouTube fill. Click a group to preview the whole group. Point at a box, or at its row in Layers, and a teal outline shows which box a click will pick. If another box covers it, that outline still draws on top. The selected box already has its own outline, so hover does not draw on top of it. Double-click a text box on the canvas to open the text editor. Double-click the name above the box does not open it and does not rename. Drag that name to move the slot. Right-click it for the slot menu. A group, an image, or any other kind does nothing. If another box covers the text, that front box is the click, so the editor does not open. A double-click on a layer row does not open it. Double-click the name on that row to rename the slot. F2 does the same when a slot is selected. Enter or clicking away keeps the label. Escape puts the old label back.

**Fire** puts it on stream. An olive mark means it is on. **Update** changes the words on an already-live slot without playing the entrance again. **Stop**, the timer, or the end of the clip takes it down. The box stays on the canvas.

Tray **Overlay preview** and the OBS source stay empty until you Fire or the link is opened. The grid, handles, names, and GROUP tags stay in Composer. OBS does not draw them.

## Add a slot

**+** opens **Add slot**. **New** is text (words and `{placeholders}`), image (a still), spin (a spinning block), gif (an animation), video (a clip), audio (sound only), confetti (a burst), smoke (a cloud), hearts (they rise), emote (rain or burst), and wash (a moving field). **Add existing** lists slots already made in this collection that are not on this overlay, with the other overlay names. Click one to place it here. A group brings its members and keeps their offsets. One slot sits once on an overlay. The same types sit as icon buttons under the layer list, above Save / Fire. They wrap onto a second row so every type stays in the pane. Pick **text**, **image**, **spin**, **gif**, **video**, **audio**, **confetti**, **smoke**, **hearts**, **emote**, or **wash**. The row gets a unique silly label. The fire link is that label in lowercase with dashes (`soggy-pigeon`). If a group or a member is selected, the new slot goes inside that group and the link stays the group's. **confetti**, **smoke**, **hearts**, **emote**, and **wash** stay top-level: those add buttons grey out inside a group. Image, spin, gif, video, and audio can exist with no file yet: the row dims, Media says **Pick a file**, and Fire / Update stay grey until you pick or drop a file. Rename the **Label** in **Slot** and a top-level link changes; the old one stops working. The **Id** is not typed. **Color** is in **Slot**. **Color** is eight swatches for the box outline, handles, and name — not the type fill, and not what OBS draws. Properties is collapsible sections: **Slot**, then **Text** / **Theme** / **Media** / **Spin** / **Wash** for the kind, then **Font** (text), **Motion**, and **Transform** (Left, Top, Width, Height). **Text** and **Theme** start open. **Font**, **Motion**, and **Transform** start closed. The layer list is the stack: the top row draws in front. **Find** above that list hides a row whose label and id do not contain the text. A group stays when a member matches. Clear the field and the list is back. A row does not drag while Find has text. The plot stays. A hidden row can stay selected, and Fire, Update, and Stop stay on it. This window only. Numbers are canvas pixels, or pixels inside the group for a member. Drag the box to move it. Snap locks the moving edges and the slot center, so a side handle can center the box. Snap and the grid (thirds, fifths, center, safe area) are only in Composer.

The eye turns a slot on or off. Off hides it here and it will not show when fired. A group eye hides every member. An off member is skipped when the group fires. The row stays in the list, dimmed.

**Lock** is the lock icon on the layer row, next to the eye, the same size as the eye. It is not the eye. Open until locked, then the closed lock. The word is **Lock**. The box stays where it is: drag, arrow nudge, and the resize handles do nothing, and **Trash** does not take it. **Rename**, the eye, Fire, Update, and Stop still work. A locked group holds the group box. Each member keeps its own lock. A slot that is **Also on** another overlay is not locked there.

Right-click a layer row, a box, or the name above the selected box for **Hide** or **Show**, **Rename** (F2), **Group**, **Ungroup**, **Duplicate**, and **Trash**. Those names match the header and the eye. Empty canvas is **Add slot**, the same dialog as **+**. Fire, Update, Stop, and the copy URLs stay at the bottom of Layers.

The Layers header **Group** wraps the selected top-level slots. **Ungroup** lifts its members out and removes the group from this overlay. **Duplicate** copies a top-level slot onto this overlay. **Trash** takes the slot off this overlay. If it is still on another, the status line says where. Failures use the dialog, not that line. The last place deletes it. Words, the file, and the theme are the slot, so a change shows on every overlay that uses it. The box is this overlay only. **Also on** names the others. Drag a row to change order. The top of the list is in front. A line shows where it will land. The middle of a group row puts the slot inside that group. Drag a member up to the top list to take it out. The kind icon sits in a smaller box than the eye, filled with the slot color, and leads the name. Hide and Lock sit on the right and are plain icons until hover. A chevron on the left of a group row collapses that group. Save, Fire, Update, Stop, Copy fire URL, and Copy update URL sit at the bottom of Layers and stay visible; they grey out until a slot is selected. Ctrl+S saves. A drag saves when you let go. Properties is the knobs. The **Reset** icon on **Font** and **Motion**, and on **Color** inside **Slot**, restores those defaults. Double-click a slider track to **Reset** that knob.

## Types

Each slot is one kind, chosen when you add it. The panel only shows the controls for that kind. You cannot change Type later.

| Kind | What you set |
| --- | --- |
| **text** | The words (click **Text** for the big editor) and optional **YouTube URL or ID**. **Opacity** (how solid, 0–100; full when unset). **Theme** (see [Themes](themes.md)): the plate, plus **Primary** and **Accent** when the theme is not Plain (empty uses the theme). **Font**: each name in that face, Size (pt, the max), Weight (Regular / Semibold / Bold), Fill, Stroke, and Shadow (color wheel, HEX, **Save**, and **Cancel**), Stroke w, Shadow w (`0` is no slot shadow), Align, V align, Fit (long names shrink into the box; **ticker** fills the height and scrolls). The color pop stays open until **Save** or **Cancel**. |
| **image** / **gif** | A file (pick or drop) under **Media**, **Fit** (**Contain** keeps the whole picture in the box; **Cover** fills the box and crops), and **Opacity** |
| **spin** | A picture under **Media** (png, jpg, jpeg, webp). Then **Spin**: **Thickness**, **Spin** (**Spin Y** / **Spin X** / **Tumble** / **Still**), and **Speed**. A new spin starts with **Duration** blank and stays until Stop. |
| **video** / **audio** | A file (pick or drop), Playback, and Volume under **Media**. Video also has **Fit** (**Contain** / **Cover**) and **Opacity** |
| **group** | A box made with **Group** on Layers. Members are the rows you drag into it. |
| **smoke** | **Palette**, Density, Size, Width, Turbulence, Lifetime, and Playback. Palette opens the color pop: wheel, HEX, **Save**, and **Cancel**. The half-circle is the origin. Puffs grow from that point and are not clipped to a box. |
| **hearts** | 1–6 cards. A folded card shows the heart. Open a card for **Fill** (one color, or two or three colors with **Direction** **Up**, **Down**, **Left**, or **Right**), **Stroke**, and **Stroke w**. Fill and Stroke open the color pop: wheel, HEX, **Save**, and **Cancel**. **Add heart** until six. Then Density, Speed, Size, and Playback. The box is where they rise. |
| **emote** | **Style** Rain or Burst, **Emotes** One / These / All on, **Linger**, Density, Speed, Size. Burst also has Aim and Spread. Pictures come from Settings → **Emotes**. The fire link only fires this slot. |
| **wash** | **Wash** (see [Washes](washes.md)), **Opacity**, **Primary**, and **Accent**. Primary and Accent open the same color pop. The box is the field. A new wash starts on **Drift**, loops, and stays until Stop. |

A color swatch opens the color pop: wheel, HEX, **Save**, and **Cancel**. It stays open until **Save** or **Cancel**. **Cancel** or Escape puts the old color back. That is Fill, Stroke, Shadow, Primary, Accent, confetti and smoke **Palette**, and hearts Fill and Stroke.

Slots you can fire also pick **Motion**: **In** and **Out** (fade, slide, scale, or pop), **Time** (how long those run, milliseconds), **Play**, and **Duration** (how long it stays). Slide also picks **From** and **To** (top, bottom, left, or right). **Play** runs In, then Out, on the plot. A group plays the group box. Confetti, smoke, hearts, emote, and wash have no **Play**. Wash also has no **In**, **Out**, or **Playback**. OBS does not see it, and it does not fire.

## Groups

**Group** wraps the selected top-level slots. The group box is the union of those boxes, and each slot keeps its place inside it. A group, a member, a locked slot, confetti, smoke, hearts, emote, and wash stay out, so **Group** is off unless every selected slot can go in. Drag other rows onto the group to put them inside. The box does not resize. Drag a member out to the top list to take it out. **Ungroup** puts every member back on the canvas and removes the group. While it is grouped, **Fire** uses the group link. Each wrapped slot's old link 404s until **Ungroup**.

**Fire**, **Update**, **Stop**, and copy URLs use the group. Members are not their own links. A group cannot contain a group, and a name on the group link fills every member that uses that placeholder. How long it stays is set on the group.

In Composer, a group box is dashed teal with a GROUP tag. Members are dashed olive with IN and the group name. Click the banner in the panel to select the parent. OBS does not draw those tags.

**Duplicate** on Layers copies a top-level slot. A group copies its members too.

## How long it stays

A popup and a banner are the same slot. How long it stays is **Duration** in **Motion** (milliseconds; the HTTP field is `duration_ms`), plus **Playback** where that kind has it, plus **Linger** on emote. There is no extra banner path and no separate banner URL.

A **popup** leaves on its own: the clock, or the file or shot ending. A **banner** stays until **Stop** or **Stop all**. **Fire** again while it is up restarts it; it does not toggle off. **Update** changes the words without taking it down, and does not move the timer.

A number in **Duration** is a timed popup. Leave the field **blank**, or **0**, and Save. Zero is not a timer. Then:

| Kind | Duration blank, **once** | Duration blank, **loop** |
| --- | --- | --- |
| text, image, spin | Banner until Stop | Same |
| gif | Banner until Stop. The file still loops itself | Same |
| video, audio | Until ended when the file ends | Banner until Stop |
| wash | Always loop. Banner until Stop | Same |
| confetti, smoke, hearts | Until ended after one shot | Banner spray until Stop |
| emote, **Linger** off | Until ended when the pictures are gone | Banner spray until Stop |
| emote, **Linger** on | Banner. Pictures rest, stays until Stop | Same stay, spray while up |
| group | Until last once video or audio member ends, unless any of those members loops | If any once-media member loops, or there is no once-media: banner until Stop |

A banner is a BRB, a now-playing line, a logo that should sit there. Banners come back if the app restarts. Timed popups and slots that end on their own do not. **Stop all** clears banners too.

New slots start at **5000** (five seconds) so Fire is a timed popup. Clear the field when you want a banner, or when you want once video, audio, particles, or emote to end on their own. A new wash or spin starts with **Duration** blank and stays until Stop. New confetti, smoke, hearts, and emote start as 5-second sprays. Blank **Duration** is the one-shot on those kinds.

A video, audio, or gif file fills **Duration** with the file’s length. **Reset** on **Motion** puts fade and that length back, or 5000 for other kinds.

Video and audio with a number: **once** cuts if the file is longer, and holds the last frame if it ends first. **Loop** repeats until the clock. How long a group stays is set on the group. A new member has **Duration** blank. **Group** copies the lead slot’s **Duration**.

An olive mark means the slot is on screen.

## Fire

Click **Text**, or double-click the text box on the canvas, to edit in a blur panel. Left is the stored text with `{placeholders}`. Right is a preview in this slot’s look: `{user}` is Ada; other keys show their names, or real YouTube words when **YouTube URL or ID** is set. Chips insert `{user}`, `{amount}`, `{message}`, **Time left** (`[[time left]]`), and YouTube `{title}` `{channel}` `{playlist_title}` `{ticker}` `{list_id}` `{video_id}` at the caret. **Time left** is the seconds remaining on that fire. A group member uses the group's duration. It is not a `{name}`. Custom inserts any `{name}` Streamer.bot will send. Typing `{foo}` by hand still works. **Save** keeps the text. **Cancel**, Escape, or X throw it away. Clicking the blur does not close. Ctrl+S Saves and stays in the editor.

**Fire** uses the same link Streamer.bot will use (`user=Ada`, plus `playlist` or `yt` if **YouTube URL or ID** is set). Put `{title}`, `{channel}`, `{playlist_title}`, or `{ticker}` in the template. **Update** is the `/update` link. **Stop** is next to them. Open Triggers **Streamer.bot import** for Streamer.bot. **Copy fire URL** is the fallback. See [Streamer.bot](streamerbot.md) and [Triggers](triggers.md).

**Stop all** is on the top bar. OBS password, OBS scene collection lock, **Match OBS**, which scenes get the sources, **Front** / **Back**, and **Create / update Browser Source** live in Settings, not on the slot.

## Keys

File menu **Help** still opens this page. **Hints** at the right of the canvas row shows the name and the sentence on hover. The tip, the slot menu, and this table are the same words.

| Action | Key | Where | Sentence |
| --- | --- | --- | --- |
| Save | Ctrl+S | Layers. In the text editor it saves and stays | Writes the slot. |
| Duplicate | Ctrl+D | Layers header, when that button is enabled | Copies this slot onto this overlay. |
| Paste | Ctrl+V | Not in a field | Puts a picture from the clipboard on the selected image, gif, or spin, or adds an image slot. |
| Undo | Ctrl+Z | Not in a field. One layout step. A reload forgets it | Puts the last layout edit back. |
| Redo | Ctrl+Y | Not in a field. One layout step | Applies that layout edit again. |
| Trash | Delete | Layers header. Backspace does the same | Takes this slot off this overlay. |
| Nudge | Arrows | Selected slots | Moves the slots 1px. A locked slot stays. |
| Nudge | Shift+Arrow | Selected slots | Moves the slots 10px. A locked slot stays. |
| Select more | Ctrl+click | Layer row or the plot | Adds or removes that slot. |
| Rename | F2 | Selected slot, not in a field or a dialog. The slot menu shows F2 | Edits the label on the layer row. |
| Group | | Layers header, when every selected slot can go in | Puts the selected slots in a new group. |
| Ungroup | | Layers header | Lifts members out and removes the group. |
| Add slot | | Layers header, and an empty plot | Opens New and Add existing. |
| Hide / Show | | The eye on the layer row | The eye: hides this slot on this overlay, or shows it. |
| Lock | | The lock icon on the layer row | Holds this box. Drag, nudge, resize, and Trash skip it. |
| Expand / Collapse | | The chevron on a group row | Folds or opens the group's members in the list. |
| text, image, spin, gif, video, audio, confetti, smoke, hearts, emote, wash | | Under the layer list | Adds a slot of that kind. |
| Fire | | Layers footer | Puts this slot on stream. |
| Update | | Layers footer | Changes the live slot without playing In again. |
| Stop | | Layers footer | Takes this slot off stream. |
| Copy fire URL | | Layers footer | Copies that link. |
| Copy update URL | | Layers footer | Copies that link. |
| Copy triggers URL | | Next to Triggers, and the file menu | Copies that link. |
| Copy overlay URL | | Next to Overlay preview, and the file menu | Copies that link. |
| Copy composer URL | | File menu | Copies that link. |
| 720p | | Canvas row | Sets this overlay's canvas. |
| 1080p | | Canvas row | Sets this overlay's canvas. |
| Width | | Canvas row | Sets this overlay's canvas. |
| Height | | Canvas row | Sets this overlay's canvas. |
| thirds, fifths, center, safe | | Canvas row | Grid lines on the plot only. |
| Snap | | Canvas row | Locks edges and centers to the grid and other slots. |
| Hints | | Right side of the canvas row | Shows names, keys, and what each control does. |
| Zoom out | | Bottom bar | Steps the plot out. Space and the wheel do the same. |
| Zoom in | | Bottom bar | Steps the plot in. Space and the wheel do the same. |
| Fit | | Bottom bar | Fits the canvas in the pane and recenters. |
| Zoom | Space+wheel | Over the plot | Steps the plot zoom. The wheel without Space does not zoom. |
| Pan | Space+drag | Over the plot | Moves the plot view. |
| Stop all | | Top bar | Takes every slot off stream. |
| OBS pill | | Top bar | Opens Settings on OBS. |
| Reset | | Font, Motion, Confetti, Smoke, Hearts, Emote, and Color | Restores that section's defaults. |
| Reset | | A slider track | Restores that knob's default. |
| Open window | | File menu, Composer | Opens Composer. |
| Open window | | File menu, Triggers | Opens Triggers. |
| Open window | | File menu, Overlay preview | Opens Overlay preview. |
| Open in browser | | File menu, Composer | Opens Composer in the browser. |
| Open in browser | | File menu, Triggers | Opens Triggers in the browser. |
| Open in browser | | File menu, Overlay preview | Opens Overlay preview in the browser. |
| New collection | | File menu | Asks for a name and adds a collection. |
| Duplicate collection | | File menu | Asks for a name and copies this collection. |
| Export | | File menu | Saves this collection as one file. |
| Import | | File menu | Adds a collection from a file. |
| Rename collection | | File menu | Asks for a new name. |
| Delete collection | | File menu | Asks, then deletes this collection. |
| New overlay | | File menu | Adds an empty overlay at this canvas size. |
| Rename overlay | | File menu | Asks for a new name. |
| Delete overlay | | File menu | Asks, then deletes this overlay. |
| Settings | | File menu | Opens OBS, Streamer.bot, App, and Emotes. |
| Help | | File menu | Opens Pages on Composer. |
| Close | | File menu | Closes this window. |
| Exit | | File menu | Quits the app. |
| Triggers | | Top bar | Opens that window. |
| Overlay preview | | Top bar | Opens that window. |
| Collection | | Top bar | The popup set that is on. |
| Overlay | | Top bar | The canvas you are editing. |
| Pick a file | | A layer row that still needs a file | Pick a file. |
| Slot menu | Arrows | The open slot menu | Moves the row. |
| Slot menu | Enter | The open slot menu | Runs the row. |
| Esc | Esc | Rename, then a menu, the color pop, a dialog, or the text editor, then Hints, then the selection | Closes whichever of those is in front. The color pop puts the old color back. |
