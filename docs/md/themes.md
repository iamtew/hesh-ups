# Themes

A text slot picks a **Theme** in Composer. **Plain** is the stroked type with no plate. **Base** is a broadcast lower-third: a dark plate and a light bar on the left. The other names shipped with the app.

Font, size, fill, and stroke stay on **Look**. The theme is the plate around the words.

## Your own theme

The app keeps a `themes` folder next to its data. Tray **Open data folder**, then open `themes`.

1. Copy the Base folder from GitHub: <https://github.com/iamtew/hesh-ups/tree/master/cmd/hesh-ups/web/shared/themes/base>
2. Put that folder in `themes` and rename it to a slug, such as `my-lower-third` (lowercase letters, numbers, and dashes).
3. In the three files, change `base` and `Base` to that slug and the name you want in the list.
   - `theme.json` is the name in the **Theme** list.
   - `theme.css` is the look. Every `data-theme="base"` becomes your slug.
   - `theme.js` is optional motion. Set `THEME_ID` to the same slug. Leave `start` and `stop` empty if you only want the plate.
4. Reload Composer and pick the new name under **Theme**. Refresh Overlay preview and the OBS Browser Source so they load the new files.

A folder named `base` replaces the shipped Base. Pick a new slug to add a theme instead.

The folder needs `theme.css`. Without `theme.json` the list shows the folder name. Without `theme.js` the plate still shows.
