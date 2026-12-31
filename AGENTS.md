# Agent notes

Source of truth: [docs/SPEC.md](docs/SPEC.md) (behavior) and [docs/LAYOUT.md](docs/LAYOUT.md) (where files live). Do not invent a second product. Session notes that are not product yet go in [HANDOFF.md](HANDOFF.md).

Read `HANDOFF.md` at the start of a session. Close each unit in that file: off **Open** when that list exists, top index matches when that file has an index, **Landed**, and a live-check line when the item named one. Mark **Live-checked** only after Meat Bag says the check passed. When Meat Bag asks for the open list, and again before the next item, pause on any unconfirmed live check. Rule: [`.cursor/rules/handoff.mdc`](.cursor/rules/handoff.mdc).

The operator is a Meat Bag. Clankers test and develop. Ship a normal Windows tray app (established patterns for that class). Do not leak Clanker computers into the product. Judge the whole desk (install, start, tray, pages, OBS, URLs, quit, data), not the line you edited. `.cursor/rules/meat-bag.mdc`.

Work on `master`. Do not open a PR or a side branch unless asked.

## Ship it

When the Meat Bag says **ship it**:

- commit leftover units on `master`
- push `origin`

No force-push. No PRs for a normal ship.

## Stack

Go module `github.com/iamtew/hesh-ups`. One binary: `./cmd/hesh-ups`. Pinned deps only: `modernc.org/sqlite`, `github.com/coder/websocket`, `github.com/getlantern/systray`, `github.com/jchv/go-webview2`. Stdlib `net/http`. No ORM, no extra HTTP/WS/OBS helper, no npm in `web/`.

`systray.Run` is `main()`. `go test` starts the app `Serve` on `127.0.0.1:0` with a temp DB. No `httptest`. It MUST NOT start systray, WebView, or `Listen` on `:18745`.

A live check is only the tray already on `http://127.0.0.1:18745`. Health up → use it; never start a second. Health down → skip live check (`go test` is enough); do not `just run` to fill the desk. If the Meat Bag asked you to start it, stop that same process when you are done. Do not restart because a Clanker shell died. Do not leave it running. Do not copy AppData. Do not set `HESH_UPS_DB` or `HESH_UPS_HTTP`. Do not bind another port.

No `internal/` until a second binary exists. Overlay/composer/triggers stay embedded (`//go:embed all:web`). Text themes may also be read from the data dir `themes\` folder. Washes may also be read from the data dir `washes\` folder. Pages stay `docs/` on `master`.

Where work runs: [docs/SPEC.md](docs/SPEC.md). Product rules stay in Go. Pages paint and take input.

Streamer.bot **Import** is generated over HTTP (`/api/streamerbot/import`, `/api/streamerbot/save`). Not a plugin. Do not write Streamer.bot `data/actions.json`. Encode is `SBAE` + gzip(JSON) + Base64; Fetch URL only; stable GUIDs. Do not exec Streamer.bot in `go test`.
