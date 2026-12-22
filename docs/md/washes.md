# Washes

A wash slot picks a **Wash** in Composer. A new wash slot starts on **Drift**. **Drift** is a slow sliding gradient that fills the box.

**Primary** and **Accent** sit under Wash. They set `--primary` and `--accent` on the popup. Leave them and the wash’s own colors show. **Reset** on Primary clears Primary. **Reset** on Accent clears Accent. Drift uses Primary and Accent on the sliding field. A wash you copy should define both variables and use them.

**Opacity** is how solid the field is. Full when unset.

The wash loops until **Stop**. Blank **Duration** is a banner and stays until Stop. A number keeps it that many milliseconds, then clears. See [Composer](composer.md#how-long-it-stays).

Composer paints the wash when you select the slot. Overlay preview and OBS stay empty until **Fire**.

## Your own wash

The app keeps a `washes` folder next to its data. Tray **Open data folder**, then open `washes`.

1. Copy the Drift folder from GitHub: <https://github.com/iamtew/hesh-ups/tree/master/cmd/hesh-ups/web/shared/washes/drift>
2. Put that folder in `washes` and rename it to a slug, such as `night-field` (lowercase letters, numbers, and dashes).
3. Search the folder for `drift` and change it to that slug. `wash.json` `"name"` is the label in the **Wash** list (spaces are fine).
   - `wash.css` is the field. Comments at the top name each piece.
   - `wash.js` is optional motion. The app calls `start` when the popup is shown and `stop` when it is hidden. Leave them empty if you only want the field. Delete the file if you do not want motion.
   - `example.html` is a preview. Open it in a browser. The app does not load it.
4. Reload Composer and pick the new name under **Wash**. Refresh Overlay preview and the OBS Browser Source so they load the new files.

A folder named `drift` replaces the shipped Drift. Pick a new slug to add a wash instead.

The folder needs `wash.css`. Without `wash.json` the list shows the folder name. Without `wash.js` the field still shows. `example.html` is only for checking the field while you edit.
