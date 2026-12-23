# Themes

A text slot picks a **Theme** in Composer. A new text slot starts on **Base**. **Plain** is the stroked type with no plate. **Base** is a broadcast lower-third: a dark plate and a light bar on the left. The other names shipped with the app include **Aurora**, **Tide**, **Rain**, **Orbit**, and **Trace**.

Font, size, fill, stroke, and shadow stay on **Font**. The theme is the plate around the words. **Shadow w** `0` leaves the theme `text-shadow`. **Shadow w** above 0 wins over the theme.

**Primary** and **Accent** sit under Theme when the theme is not Plain. They set `--primary` and `--accent` on the popup. Leave them and the theme’s own colors show. **Reset** on Primary clears Primary. **Reset** on Accent clears Accent. Base uses Primary for the plate and Accent for the left rail. Aurora, Tide, Rain, Orbit, and Trace use those two colors on the plate and on the motion. A theme you copy should define both variables and use them.

## Your own theme

The app keeps a `themes` folder next to its data. Tray **Open data folder**, then open `themes`.

1. Copy the Base folder from GitHub: <https://github.com/iamtew/hesh-ups/tree/master/cmd/hesh-ups/web/shared/themes/base>
2. Put that folder in `themes` and rename it to a slug, such as `my-lower-third` (lowercase letters, numbers, and dashes).
3. Search the folder for `base` and change it to that slug. `theme.json` `"name"` is the label in the **Theme** list (spaces are fine).
   - `theme.css` is the plate. Comments at the top name each piece.
   - `theme.js` is optional motion. The app calls `start` when the popup is shown and `stop` when it is hidden. Leave them empty if you only want the plate. Delete the file if you do not want motion.
   - `example.html` is a preview. Open it in a browser. The app does not load it.
4. Reload Composer and pick the new name under **Theme**. Refresh Overlay preview and the OBS Browser Source so they load the new files.

A folder named `base` replaces the shipped Base. Pick a new slug to add a theme instead.

The folder needs `theme.css`. Without `theme.json` the list shows the folder name. Without `theme.js` the plate still shows. `example.html` is only for checking the plate while you edit.
