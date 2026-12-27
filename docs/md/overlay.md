# Overlay

This is the see-through page OBS shows. Tray **Overlay preview** is the same page with **Overlay preview background** so you can see the popup; OBS stays transparent. The default is a dim studio backdrop (**Studio navy**). Composer **Settings → App** also offers **Black**, **Checkerboard big**, and **Checkerboard small**. A change shows on an already-open Overlay preview without a reload. It stays empty until a slot fires. The Composer canvas is your layout, not this page. Overlay and OBS clip to the canvas. A box that hangs off the Composer plot still fires; the stream shows only the part that sits on the canvas.

Add **one** Browser Source. Width and height match that overlay’s canvas. A smaller canvas in Composer is the smaller source. Custom FPS 30. Browser Source Hardware Acceleration stays on (OBS Settings → Advanced). Composer can create it, or you can add it by hand. When you move a box and save, the stream updates. You do not reload the source.

## Sound

Video and audio play at the slot’s volume, so OBS hears them. Turn on **Control audio via OBS** on the source. Preview inside Composer is silent on purpose. **Mute preview audio** under Composer **Settings → App** keeps Overlay preview silent too. OBS stays unmuted. A change shows on an already-open Overlay preview without a reload. While that switch is on, a click does not unmute Overlay preview. In a normal browser, click Overlay preview once if you hear nothing.

## Motion and how long

Each slot can fade, slide, or scale in. **Update** (while it is already up) changes the words or file without playing that motion again.

A number in **Duration** is a timed popup. Play once: a video or sound hides when the file ends, unless a duration is holding the last frame. Loop: it repeats until Stop or the time runs out. A picture, gif, spin, or text with no duration stays until Stop. Once confetti, smoke, or hearts hide when the shot is gone; loop stays until Stop. Emote with **Linger** off and once hides when the pictures are gone; **Linger** on stays until Stop. A wash with no duration stays until Stop. A group with no duration hides when its last once clip ends, unless a member is set to loop. See [Composer](composer.md#how-long-it-stays).

Text can look plain or use a theme. **Base** is a dark broadcast plate with a light bar on the left. Font, size, color, and outline still come from the slot. How to add your own theme is in [Themes](themes.md). Reload this page and the OBS Browser Source after you add one. A wash slot paints a looping field in its box. **Drift** is a slow sliding gradient. How to add your own wash is in [Washes](washes.md). A spin slot turns the picture into a thick block and spins it in the box. A group shows its members inside the group box. `{title}` / `{ticker}` on a text slot come from Fire `playlist` / `yt` or the slot’s YouTube URL or ID.
