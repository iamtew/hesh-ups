# HANDOFF

Session notes for work that is not product yet. Behavior that ships lives in `docs/SPEC.md`. Do not implement the items below until asked.

A later Clanker has no chat. Each item names files, tests, and the traps. `go test` is the check. Live tray on `http://127.0.0.1:18745` only if health is already up; do not start a second. Product copy in `docs/SPEC.md` and the matching page under `docs/md/` when it ships. Tests that already grep HTML/JS live in `cmd/hesh-ups/api_test.go` (string contains, not a browser). Same style.

Stay copy already shipped: popup, banner, Duration. Spec **Slot playback and stop**, Composer Motion helpers, Fire status, and the operator pages use that language. Later items keep it.

## Gift bomb

Decided. Not built.

Streamer.bot sends both events for one Twitch bomb. [v0.2.3](https://docs.streamer.bot/changelogs/v0.2.3): a targeted gift is `Twitch.GiftSub`; one random gift is `Twitch.GiftSub`; two or more gifts fire `Twitch.GiftBomb`, and unless ignored the per-recipient `Twitch.GiftSub` events also fire. `sbClient.dispatch` in `cmd/hesh-ups/sb_listen.go` matches `source` and `type` only. Spec **Streamer.bot events** says there is no dedupe. A bomb of 10 with both events bound on Triggers therefore Fires `Twitch · GiftBomb` once and `Twitch · GiftSub` ten times.

Catalog fill is already split in `sbCatalog` / `sbFill` (`cmd/hesh-ups/sb_catalog.go`): GiftSub `{user}` is `recipient.name`, `{gifter}` is `user.name`, `{amount}` is `1`; GiftBomb `{user}` is `user.name`, `{amount}` is `total`. Picker labels stay `Twitch · GiftSub` and `Twitch · GiftBomb` (`sbLabel`). Composer has no picker.

The websocket GiftSub payload carries `fromCommunitySubGift` (same fact as the trigger `%fromGiftBomb%`) and `communitySubGiftCount`. GiftBomb carries `total` and `recipients`. Kick `GiftSubscription` / `MassGiftSubscription` and YouTube `MembershipGift` / `GiftMembershipReceived` have no from-bomb flag. This item does not touch them.

**Skip bomb GiftSubs**

- Bind `Twitch · GiftSub` on a slot. A targeted gift (`fromCommunitySubGift` false) Fires that slot. One random gift (`fromCommunitySubGift` true, `communitySubGiftCount` 1) Fires that slot.
- Same GiftSub binding. A bomb (`fromCommunitySubGift` true, `communitySubGiftCount` 2 or more) does not Fire and does not Stop. No `show` / `stop` row for those GiftSubs.
- Bind `Twitch · GiftBomb`. The bomb Fires once with `{amount}` = `total`. The GiftSub events from that bomb stay skipped.
- GiftSub bound and GiftBomb not bound: the bomb is silent on that slot. Bind GiftBomb if bombs should show.
- Missing `communitySubGiftCount` does not skip. Skip only when `fromCommunitySubGift` is true and the count is an integer `>= 2`.
- Fetch URL `/api/popup/{id}` is unchanged. A Streamer.bot action that Fetch-URLs on GiftSub still Fires. This skip is websocket dispatch only.
- Kick and YouTube gift events keep firing as they do today.

**Files:** `cmd/hesh-ups/sb_listen.go` (`dispatch`: drop a bomb GiftSub before the Stop/Fire loops). `cmd/hesh-ups/sb_catalog.go` only if a tiny helper belongs next to `sbFill`; do not change GiftSub/GiftBomb fill paths. Not `cmd/hesh-ups/web/triggers/` (picker names stay). Not Kick or YouTube catalog rows. When it ships: `docs/SPEC.md` **Streamer.bot events** (replace “There is no dedupe” with this skip), `docs/md/triggers.md`, `docs/md/streamerbot.md`.

**Tests:** `go test`. Extend `TestSBDispatch` in `cmd/hesh-ups/api_test.go` with `fakeSB` `push`, `bindSB`, and `waitShown`. Prove: GiftSub `fromCommunitySubGift` false shows; GiftSub `fromCommunitySubGift` true and `communitySubGiftCount` 1 shows; GiftSub `fromCommunitySubGift` true and `communitySubGiftCount` 10 does not show; GiftBomb `total` 10 shows. `TestSBFill` still owns Raid/Cheer/Chat/SuperChat fill; add GiftSub and GiftBomb fill there if it is not already asserted.

Rejected. Do not bring these back:

- Skip bomb GiftSubs only when a GiftBomb binding exists
- Keep firing both GiftBomb and the per-recipient GiftSubs
- Skip every `fromCommunitySubGift` GiftSub, including a single random gift
- Same skip on Kick or YouTube in this item
- Rename `Twitch · GiftSub` or `Twitch · GiftBomb`
- Dedupe Fetch URL, or drop GiftBomb itself
- Change GiftSub `{user}` from the recipient to the gifter
- Mix in `isTest`, minimum, or cooldown
