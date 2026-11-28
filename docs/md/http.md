# HTTP

Bind `127.0.0.1:18745`. GET and POST both work on fire/stop so “open URL” clients work. Copy those URLs from [Triggers](triggers.md) (tray **Triggers**).

## Popup

| Job | Path | Example |
| --- | --- | --- |
| Fire | `/api/popup/{id}` | `http://127.0.0.1:18745/api/popup/follow?user=Ada` |
| Stop | `/api/popup/{id}/stop` | `http://127.0.0.1:18745/api/popup/follow/stop` |
| Stop all | `/api/popup/stop_all` | `http://127.0.0.1:18745/api/popup/stop_all` |

A group id fires the whole group. Member ids 404.

## Query keys

Query keys fill `{placeholders}` in the slot text. `{user}`, `{amount}`, `{message}` are conventional, not special.

| Key | Role |
| --- | --- |
| `user`, `amount`, `message`, … | Fill `{placeholders}` in text |
| `duration_ms` | Override max duration for this fire |
| `media` | File under `media/` for this fire |
| `volume` | 0–100 for this fire |

## Token

If settings `token` is set, fire / stop / stop_all / scene need `Authorization: Bearer` or `?token=`. Copied URLs from Triggers include `?token=` when a token is set.

## Status

| Job | Path |
| --- | --- |
| Health | `GET /api/health` |
| Live view | `GET /api/state` |

OBS scene switch is `GET` or `POST` `/api/obs/scene/{name}` — not tied to popup fire. See [OBS](obs.md).
