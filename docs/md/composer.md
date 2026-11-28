# Composer

Open from the tray (WebView or system browser). Three panes: layers, canvas, inspector. File menu → **Settings** (or the OBS pill) for OBS and Run at login.

## Plot vs program

The stage is a **plot**: named dashed boxes for where popups live. It is not the stream picture.

Click a layer or box to **preview** that graphic (sample `{user}` → Ada, same as **Test**). Select a group to preview the whole group.

**Test** takes it to **program** (same fire URL as Streamer.bot). Olive mark = on air. **Stop**, duration, or clip end takes it down. The plot box stays unless you deselect.

Tray **Overlay preview** and the OBS Browser Source are program only: empty until fire. Grid, handles, names, and GROUP tags are composer chrome — never drawn in OBS.

## Add a slot

**+** adds a text slot. Type is the first inspector control. Drag boxes on the letterboxed canvas. Snap and grid (thirds, center, safe) are composer-only.

Eye toggles enabled. Off hides that box on the stage (group eye hides every member) and 404s fire. A disabled member is skipped when the group fires. The row stays in the list, dimmed.

Save, Test, Stop, Copy URL, Duplicate, and Trash stay pinned at the bottom of the inspector. Ctrl+S / Cmd+S saves. Position saves on pointer up, not while dragging.

## Types

Each slot is one kind. The inspector only shows knobs for that kind.

| Kind | What you set |
| --- | --- |
| **text** | Template plus theme (plain or glass), size, weight, fill, stroke, align, fit (shrink long names into the box) |
| **image** / **gif** | A file under `media/` |
| **video** / **audio** | File, playback (once or loop), volume |
| **group** | A box; members live inside it |

Fireable slots pick motion: fade, slide, or scale.

## Groups

A **group** is a box. Add members inside it (positions relative to the group). Fire / Stop / Copy URL is the group id; members are not their own triggers. Duration lives on the group.

Composer chrome only: group boxes are dashed teal with a GROUP tag; members are olive dashed with IN {group}; the inspector banner says Group or In group (click to select the parent). Overlay/OBS does not draw that chrome.

**Duplicate** copies a top-level slot (and a group’s members).

## Duration and playback

Optional max `duration_ms` on the fireable slot. Blank or 0 is sticky until **Stop** / **Stop all**. New slots default to 5000 ms so Test does not stick forever. Assigning a video, audio, or gif file sets `duration_ms` to that file’s length. **Reset** restores that length, or 5000 for other kinds.

Playback: once or loop (video/audio). An olive mark shows a slot that is on screen.

## Test and the rest of the desk

**Test** hits the same trigger URL as production. **Stop** next to it. Copy that URL into Streamer.bot, or use the all-slots list on [Triggers](triggers.md) (`/triggers/`).

Scene switch and **Stop all** are on the top bar. OBS host, password, and Browser Source live in Settings, not the slot inspector.
