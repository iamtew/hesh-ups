# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

A later Clanker has no chat. Each item names files, tests, and the traps. `go test` is the check. Live tray on `http://127.0.0.1:18745` only if health is already up; do not start a second. Product copy in `docs/SPEC.md` and the matching page under `docs/md/` when it ships. Tests that already grep HTML/JS live in `cmd/hesh-ups/api_test.go` (string contains, not a browser). Same style.

Stay copy already shipped: popup, banner, Duration. Spec **Slot playback and stop**, Composer Motion helpers, Fire status, and the operator pages use that language. Later items keep it.

## spin motion

`just test` is green. Live tray on `http://127.0.0.1:18745` was down, so In / Out on a spin popup was not checked in WebView2 or OBS. If `slide` / `scale` / `pop` blanks the WebGL canvas, keep Duration and fade, and skip transform on the spin popup the same way video does. Do not put `transform` on `#canvas`.
