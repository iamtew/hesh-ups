package main

import (
	"encoding/json"
	"strconv"
	"strings"
)

// sbBinding is one Streamer.bot event on a top-level slot. Label is the catalog name.
type sbBinding struct {
	ID          int64  `json:"id"`
	Source      string `json:"source"`
	Type        string `json:"type"`
	Action      string `json:"action"`
	RewardTitle string `json:"reward_title"`
	Label       string `json:"label"`
}

// Paths are Streamer.bot schema keys (docs.streamer.bot websocket events).
// A wrong key is a catalog fix. More events have no paths and use the generic fill.
type sbEvent struct {
	source, typ            string
	alert, reward          bool
	user, amount, message  string
	tier, gifter           string
	amountLit              string // GiftSub and Kick gift are one sub
	amountLen              string // schema has no count; length of this array
	blankUser, blankGifter string // bool path that clears that name
}

func (e sbEvent) label() string { return e.source + " · " + e.typ }

var sbCatalog = []sbEvent{
	{source: "Twitch", typ: "Raid", alert: true, user: "raider.name", amount: "viewers"},
	{source: "Twitch", typ: "Follow", alert: true, user: "user.name"},
	{source: "Twitch", typ: "Sub", alert: true, user: "user.name", amount: "durationMonths", tier: "subTier"},
	{source: "Twitch", typ: "ReSub", alert: true, user: "user.name", amount: "cumulativeMonths", message: "text", tier: "subTier"},
	{source: "Twitch", typ: "GiftSub", alert: true, user: "recipient.name", amountLit: "1", gifter: "user.name", tier: "subTier"},
	{source: "Twitch", typ: "GiftBomb", alert: true, user: "user.name", amount: "total", tier: "subTier"},
	{source: "Twitch", typ: "Cheer", alert: true, user: "user.name", amount: "bits", message: "text", blankUser: "anonymous"},
	{source: "Twitch", typ: "RewardRedemption", alert: true, reward: true, user: "user.name", amount: "reward.cost", message: "userInput"},
	{source: "Twitch", typ: "AutomaticRewardRedemption", alert: true, reward: true, user: "user.name", amount: "reward.cost", message: "userInput"},
	{source: "YouTube", typ: "SuperChat", alert: true, user: "user.name", amount: "amount", message: "message"},
	{source: "YouTube", typ: "SuperSticker", alert: true, user: "user.name", amount: "amount"},
	{source: "YouTube", typ: "NewSponsor", alert: true, user: "user.name"},
	{source: "YouTube", typ: "MembershipGift", alert: true, user: "user.name", amount: "count"},
	{source: "YouTube", typ: "GiftMembershipReceived", alert: true, user: "user.name", gifter: "gifter.name"},
	{source: "YouTube", typ: "NewSubscriber", alert: true, user: "user.name"},
	{source: "Kick", typ: "Follow", alert: true, user: "user.name"},
	{source: "Kick", typ: "Subscription", alert: true, user: "user.name", amount: "duration"},
	{source: "Kick", typ: "Resubscription", alert: true, user: "user.name", amount: "duration"},
	{source: "Kick", typ: "GiftSubscription", alert: true, user: "recipient.name", amountLit: "1", gifter: "user.name", blankGifter: "isAnonymous"},
	{source: "Kick", typ: "MassGiftSubscription", alert: true, user: "user.name", amountLen: "recipients", blankUser: "isAnonymous"},
	{source: "Kick", typ: "RewardRedemption", alert: true, reward: true, user: "user.name", amount: "cost", message: "userInput"},

	{source: "Twitch", typ: "ChatMessage"},
	{source: "Twitch", typ: "Whisper"},
	{source: "Twitch", typ: "BotWhisper"},
	{source: "Twitch", typ: "PresentViewers"},
	{source: "Twitch", typ: "GoalBegin"},
	{source: "Twitch", typ: "GoalProgress"},
	{source: "Twitch", typ: "GoalEnd"},
	{source: "Twitch", typ: "CommunityGoalContribution"},
	{source: "Twitch", typ: "CommunityGoalEnded"},
	{source: "YouTube", typ: "Message"},
	{source: "YouTube", typ: "PresentViewers"},
	{source: "Kick", typ: "ChatMessage"},
	{source: "Kick", typ: "PresentViewers"},
}

var sbByKey map[string]*sbEvent

func init() {
	sbByKey = make(map[string]*sbEvent, len(sbCatalog))
	for i := range sbCatalog {
		ev := &sbCatalog[i]
		sbByKey[sbKey(ev.source, ev.typ)] = ev
	}
}

func sbKey(source, typ string) string {
	return strings.ToLower(strings.TrimSpace(source)) + "." + strings.ToLower(strings.TrimSpace(typ))
}

func sbLookup(source, typ string) *sbEvent {
	return sbByKey[sbKey(source, typ)]
}

func sbCanon(source, typ string) (string, string) {
	if ev := sbLookup(source, typ); ev != nil {
		return ev.source, ev.typ
	}
	return strings.TrimSpace(source), strings.TrimSpace(typ)
}

func sbLabel(source, typ string) string {
	if ev := sbLookup(source, typ); ev != nil {
		return ev.label()
	}
	name := strings.TrimSpace(source)
	switch strings.ToLower(name) {
	case "twitch":
		name = "Twitch"
	case "youtube":
		name = "YouTube"
	case "kick":
		name = "Kick"
	}
	return name + " · " + strings.TrimSpace(typ)
}

func sbReward(source, typ string) bool {
	ev := sbLookup(source, typ)
	return ev != nil && ev.reward
}

// sbBucket is the settings switch for a GetEvents category. Unknown categories are Other.
func sbBucket(source string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "twitch":
		return "twitch"
	case "youtube":
		return "youtube"
	case "kick":
		return "kick"
	case "streamlabs", "streamelements", "kofi", "tipeeestream", "patreon", "donordrive", "fourthwall", "throne", "pally", "pallygg", "treatstream", "shopify":
		return "tips"
	case "elgato", "midi", "vtubestudio", "voicemod", "pulsoid", "hyperate", "obsbot", "meldstudio", "meld":
		return "hardware"
	default:
		return "other"
	}
}

var sbPlatformKeys = []string{"twitch", "youtube", "kick", "tips", "hardware", "other"}

// sbPlatformsNow resolves an empty setting to Twitch, YouTube, and Kick on.
// saved is false when nothing has been written yet.
func sbPlatformsNow(raw string) (map[string]string, bool) {
	out := map[string]string{"twitch": "1", "youtube": "1", "kick": "1", "tips": "0", "hardware": "0", "other": "0"}
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" {
		return out, false
	}
	var got map[string]string
	if json.Unmarshal([]byte(raw), &got) != nil {
		return out, false
	}
	saved := false
	for _, k := range sbPlatformKeys {
		v := got[k]
		if v == "0" || v == "1" {
			out[k] = v
			saved = true
		}
	}
	if !saved {
		return out, false
	}
	return out, true
}

func sbAt(data map[string]any, path string) any {
	if data == nil || path == "" {
		return nil
	}
	var cur any = data
	for _, p := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[p]
	}
	return cur
}

func sbStr(v any) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	s = strings.TrimSpace(s)
	if s == "" || leftoverPlaceholder(s) {
		return ""
	}
	return s
}

func sbInt(v any) (string, bool) {
	switch n := v.(type) {
	case float64:
		return strconv.FormatInt(int64(n), 10), true
	case string:
		s := strings.TrimSpace(n)
		if s == "" || leftoverPlaceholder(s) {
			return "", false
		}
		i, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return "", false
		}
		return strconv.FormatInt(i, 10), true
	default:
		return "", false
	}
}

// sbAmountValue keeps a display string such as YouTube's "$1.00" when it is not an integer.
func sbAmountValue(v any) string {
	if s, ok := sbInt(v); ok {
		return s
	}
	return sbStr(v)
}

func sbPut(vars map[string]string, key, val string) {
	if key == "" || val == "" || leftoverPlaceholder(val) {
		return
	}
	vars[key] = val
}

func sbFill(source, typ string, data map[string]any) map[string]string {
	ev := sbLookup(source, typ)
	if ev == nil || !ev.alert {
		return sbGeneric(data)
	}
	vars := map[string]string{}
	if ev.blankUser == "" || !sbBool(sbAt(data, ev.blankUser)) {
		sbPut(vars, "user", sbStr(sbAt(data, ev.user)))
	}
	if ev.amountLit != "" {
		sbPut(vars, "amount", ev.amountLit)
	} else if ev.amountLen != "" {
		if a, ok := sbAt(data, ev.amountLen).([]any); ok && len(a) > 0 {
			sbPut(vars, "amount", strconv.Itoa(len(a)))
		}
	} else {
		sbPut(vars, "amount", sbAmountValue(sbAt(data, ev.amount)))
	}
	sbPut(vars, "message", sbStr(sbAt(data, ev.message)))
	sbPut(vars, "tier", sbStr(sbAt(data, ev.tier)))
	if ev.blankGifter == "" || !sbBool(sbAt(data, ev.blankGifter)) {
		sbPut(vars, "gifter", sbStr(sbAt(data, ev.gifter)))
	}
	return vars
}

func sbBool(v any) bool {
	b, ok := v.(bool)
	return ok && b
}

// sbSkipBombGiftSub is a Twitch GiftSub that Streamer.bot also sent as GiftBomb.
// A targeted gift and one random gift still dispatch. Missing count does not skip.
func sbSkipBombGiftSub(source, typ string, data map[string]any) bool {
	if sbKey(source, typ) != "twitch.giftsub" {
		return false
	}
	if !sbBool(sbAt(data, "fromCommunitySubGift")) {
		return false
	}
	s, ok := sbInt(sbAt(data, "communitySubGiftCount"))
	if !ok {
		return false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	return err == nil && n >= 2
}

// sbGeneric is More, and any event the shipped catalog does not map.
// First hit wins. It does not set tier or gifter, and it never reads broadcaster.
func sbGeneric(data map[string]any) map[string]string {
	vars := map[string]string{}
	for _, p := range []string{"user.name", "user.displayName", "raider.name", "sender.name"} {
		if s := sbStr(sbAt(data, p)); s != "" {
			vars["user"] = s
			break
		}
	}
	for _, p := range []string{"viewers", "bits", "total", "cumulativeMonths", "durationMonths", "reward.cost", "cost", "amount"} {
		if s, ok := sbInt(sbAt(data, p)); ok {
			vars["amount"] = s
			break
		}
	}
	for _, p := range []string{"userInput", "text", "message", "comment", "systemMessage"} {
		if s := sbStr(sbAt(data, p)); s != "" {
			vars["message"] = s
			break
		}
	}
	return vars
}

func sbRewardTitle(data map[string]any) string {
	return sbStr(sbAt(data, "reward.title"))
}

func (s *Server) sbEventAllowed(source, typ string) bool {
	if sbLookup(source, typ) != nil {
		return true
	}
	return s.sb != nil && s.sb.hasEvent(source, typ)
}

func (s *Server) sbTouch() {
	if s.sb != nil {
		s.sb.resubscribe()
	}
}

// collectionForWrite is the set a binding write may touch. One read, shared by
// the check and the insert, so a switch in between cannot land the row on the
// set that just became active. An empty query is that active set.
func (s *Server) collectionForWrite(q string) (string, bool) {
	active := s.activeCollection()
	if q != "" && q != active {
		return "", false
	}
	return active, true
}

func (s *Server) slotBindable(col, id string) bool {
	var n int
	err := s.db.QueryRow(`SELECT 1 FROM slots WHERE collection_id=? AND id=? AND EXISTS (
		SELECT 1 FROM placements WHERE collection_id=slots.collection_id AND slot_id=slots.id AND parent_id='')`,
		col, id).Scan(&n)
	return err == nil
}

func (s *Server) sbDup(col, slotID, source, typ, action, title string, except int64) bool {
	var n int
	err := s.db.QueryRow(`SELECT 1 FROM sb_bindings WHERE collection_id=? AND slot_id=? AND id<>?
		AND lower(source)=lower(?) AND lower(type)=lower(?) AND action=? AND lower(reward_title)=lower(?)`,
		col, slotID, except, source, typ, action, title).Scan(&n)
	return err == nil
}

func (s *Server) addSBBinding(col, slotID, source, typ, action, title string) (sbBinding, int, string, string) {
	if !s.slotBindable(col, slotID) {
		return sbBinding{}, 404, "unknown_slot", "unknown slot"
	}
	source, typ = sbCanon(source, typ)
	if source == "" || typ == "" || !s.sbEventAllowed(source, typ) {
		return sbBinding{}, 400, "invalid_binding", "unknown event"
	}
	action = strings.TrimSpace(action)
	if action != "fire" && action != "stop" {
		return sbBinding{}, 400, "invalid_binding", "invalid action"
	}
	title = strings.TrimSpace(title)
	if sbReward(source, typ) {
		if title == "" {
			return sbBinding{}, 400, "invalid_binding", "reward title"
		}
	} else {
		title = ""
	}
	if s.sbDup(col, slotID, source, typ, action, title, 0) {
		return sbBinding{}, 400, "invalid_binding", "duplicate binding"
	}
	res, err := s.db.Exec(`INSERT INTO sb_bindings(collection_id,slot_id,source,type,action,reward_title) VALUES(?,?,?,?,?,?)`,
		col, slotID, source, typ, action, title)
	if err != nil {
		return sbBinding{}, 500, "error", err.Error()
	}
	id, _ := res.LastInsertId()
	s.sbTouch()
	return sbBinding{ID: id, Source: source, Type: typ, Action: action, RewardTitle: title, Label: sbLabel(source, typ)}, 200, "", ""
}

func (s *Server) updateSBBinding(col, slotID string, id int64, action, title string) (sbBinding, int, string, string) {
	var source, typ string
	err := s.db.QueryRow(`SELECT source, type FROM sb_bindings WHERE collection_id=? AND slot_id=? AND id=?`,
		col, slotID, id).Scan(&source, &typ)
	if err != nil {
		return sbBinding{}, 404, "unknown_slot", "unknown binding"
	}
	action = strings.TrimSpace(action)
	if action != "fire" && action != "stop" {
		return sbBinding{}, 400, "invalid_binding", "invalid action"
	}
	title = strings.TrimSpace(title)
	if sbReward(source, typ) {
		if title == "" {
			return sbBinding{}, 400, "invalid_binding", "reward title"
		}
	} else {
		title = ""
	}
	if s.sbDup(col, slotID, source, typ, action, title, id) {
		return sbBinding{}, 400, "invalid_binding", "duplicate binding"
	}
	if _, err := s.db.Exec(`UPDATE sb_bindings SET action=?, reward_title=? WHERE id=? AND collection_id=? AND slot_id=?`, action, title, id, col, slotID); err != nil {
		return sbBinding{}, 500, "error", err.Error()
	}
	s.sbTouch()
	return sbBinding{ID: id, Source: source, Type: typ, Action: action, RewardTitle: title, Label: sbLabel(source, typ)}, 200, "", ""
}

func (s *Server) deleteSBBinding(col, slotID string, id int64) (int, string, string) {
	res, err := s.db.Exec(`DELETE FROM sb_bindings WHERE collection_id=? AND slot_id=? AND id=?`, col, slotID, id)
	if err != nil {
		return 500, "error", err.Error()
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return 404, "unknown_slot", "unknown binding"
	}
	s.sbTouch()
	return 200, "", ""
}

func (s *Server) deleteSBSlot(collectionID, slotID string) {
	_, _ = s.db.Exec(`DELETE FROM sb_bindings WHERE collection_id=? AND slot_id=?`, collectionID, slotID)
}

func (s *Server) attachSB(slots []Slot) {
	rows, err := s.db.Query(`SELECT id, slot_id, source, type, action, reward_title FROM sb_bindings WHERE collection_id=? ORDER BY slot_id, id`, s.activeCollection())
	if err != nil {
		return
	}
	defer rows.Close()
	by := map[string][]sbBinding{}
	for rows.Next() {
		var b sbBinding
		var slotID string
		if rows.Scan(&b.ID, &slotID, &b.Source, &b.Type, &b.Action, &b.RewardTitle) != nil {
			continue
		}
		b.Label = sbLabel(b.Source, b.Type)
		by[slotID] = append(by[slotID], b)
	}
	for i := range slots {
		if slots[i].ParentID != "" {
			continue
		}
		b := by[slots[i].ID]
		if b == nil {
			b = []sbBinding{}
		}
		slots[i].Streamerbot = b
	}
}

func (s *Server) loadPackBindings(collectionID string) ([]packBind, error) {
	rows, err := s.db.Query(`SELECT slot_id, source, type, action, reward_title FROM sb_bindings WHERE collection_id=? ORDER BY id`, collectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []packBind
	for rows.Next() {
		var b packBind
		if err := rows.Scan(&b.SlotID, &b.Source, &b.Type, &b.Action, &b.RewardTitle); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
