package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	slotIDRe = regexp.MustCompile(`^[a-z0-9-]+$`)
	phRe     = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)
)

type showMember struct {
	ID        string `json:"id"`
	MediaKind string `json:"media_kind"`
	MediaURL  string `json:"media_url"`
	Playback  string `json:"playback"`
	Volume    int    `json:"volume"`
	Text      string `json:"text"`
	Theme     string `json:"theme"`
	Look      Look   `json:"look"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	W         int    `json:"w"`
	H         int    `json:"h"`
	Z         int    `json:"z"`
}

type liveSlot struct {
	Seq       int
	Text      string
	MediaKind string
	MediaPath string
	Playback  string
	Volume    int
	Theme     string
	Look      Look
	Duration  *int
	Until     time.Time // wall-clock end; zero when this fire has no duration
	Members   []showMember
	WaitEnded bool
	Emotes    []string
}

type Slot struct {
	ID           string      `json:"id"`
	Label        string      `json:"label"`
	X            int         `json:"x"`
	Y            int         `json:"y"`
	W            int         `json:"w"`
	H            int         `json:"h"`
	Z            int         `json:"z"`
	MediaKind    string      `json:"media_kind"`
	MediaPath    string      `json:"media_path"`
	TextTemplate string      `json:"text_template"`
	Playback     string      `json:"playback"`
	DurationMS   *int        `json:"duration_ms"`
	Volume       int         `json:"volume"`
	Enabled      bool        `json:"enabled"`
	Locked       bool        `json:"locked"`
	CSSClass     string      `json:"css_class,omitempty"`
	ParentID     string      `json:"parent_id"`
	Theme        string      `json:"theme"`
	Look         Look        `json:"look"`
	YouTube      string      `json:"youtube"`
	CollectionID string      `json:"collection_id,omitempty"`
	OverlayID    string      `json:"overlay_id,omitempty"`
	AlsoOn       []string    `json:"also_on,omitempty"`
	Visible      bool        `json:"visible,omitempty"`
	Text         string      `json:"text,omitempty"`
	Links        *slotLinks  `json:"links,omitempty"`
	Streamerbot  []sbBinding `json:"streamerbot,omitempty"`
}

// Trigger URLs for one top-level slot. Built for /api/state. Not stored.
type slotLinks struct {
	Fire       string `json:"fire"`
	Update     string `json:"update"`
	Stop       string `json:"stop"`
	CopyFire   string `json:"copy_fire"`
	CopyUpdate string `json:"copy_update"`
	CopyStop   string `json:"copy_stop"`
}

type fireOpts struct {
	Vars       map[string]string
	Dur        *int
	Media      string
	Volume     *int
	Collection string // set by a binding; empty means the active collection
}

type Event struct {
	ID     int64  `json:"id"`
	TS     string `json:"ts"`
	Action string `json:"action"`
	SlotID string `json:"slot_id"`
	Detail string `json:"detail"`
	Result string `json:"result"`
}

func varsDetail(vars map[string]string) string {
	if vars == nil {
		vars = map[string]string{}
	}
	b, err := json.Marshal(vars)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func clampVolume(n int) int {
	if n < 0 {
		return 0
	}
	if n > 100 {
		return 100
	}
	return n
}

func (s *Server) fireMedia(sl Slot, opt fireOpts, cur string) (string, int, string, string) {
	path := cur
	if opt.Media == "" {
		return path, 200, "", ""
	}
	switch sl.MediaKind {
	case "image", "gif", "video", "audio", "spin":
		if !safeName.MatchString(opt.Media) || strings.Contains(opt.Media, "..") {
			return "", 400, "bad_media", "bad media"
		}
		kind, ok := mediaKindFromExt(opt.Media)
		want := sl.MediaKind
		if sl.MediaKind == "spin" {
			want = "image"
		}
		if !ok || kind != want {
			return "", 400, "bad_media", "bad media"
		}
		if _, err := os.Stat(filepath.Join(s.mediaDir, opt.Media)); err != nil {
			return "", 400, "bad_media", "bad media"
		}
		return opt.Media, 200, "", ""
	}
	return path, 200, "", ""
}

func fileKind(kind string) bool {
	switch kind {
	case "image", "gif", "video", "audio", "spin":
		return true
	}
	return false
}

// Spin takes a still from the image library. Empty is a draft.
func spinPathOK(path string) bool {
	if path == "" {
		return true
	}
	kind, ok := mediaKindFromExt(path)
	return ok && kind == "image"
}

func (s *Server) groupUnion(ctx context.Context, id string, vars map[string]string) ([]showMember, int, string, string) {
	seen := map[string]bool{}
	var members []showMember
	for _, p := range s.topPlacements(id) {
		for _, c := range s.childSlotsOn(p.Overlay, id) {
			if !c.Enabled || seen[c.ID] {
				continue
			}
			if fileKind(c.MediaKind) && c.MediaPath == "" {
				continue
			}
			if c.MediaKind == "spin" && !spinPathOK(c.MediaPath) {
				continue
			}
			seen[c.ID] = true
			members = append(members, s.memberPayload(ctx, c, vars))
		}
	}
	if len(members) == 0 {
		return nil, 400, "empty_slot", "empty slot"
	}
	return members, 200, "", ""
}

func (s *Server) fire(id string, vars map[string]string, opt fireOpts) (text string, code int, errKey, errMsg string) {
	col := opt.Collection
	if col == "" {
		col = s.activeCollection()
	}
	sl, ok := s.slotContent(id)
	if !ok || !s.slotFireable(id) {
		return "", 404, "unknown_slot", "unknown slot"
	}
	path, code, errKey, errMsg := s.fireMedia(sl, opt, sl.MediaPath)
	if code != 200 {
		return "", code, errKey, errMsg
	}
	if sl.MediaKind == "spin" && !spinPathOK(path) {
		return "", 400, "bad_media", "bad media"
	}
	if fileKind(sl.MediaKind) && path == "" {
		return "", 400, "empty_slot", "empty slot"
	}
	var emoteURLs []string
	if sl.MediaKind == "emote" {
		emoteURLs = s.resolveEmotes(sl.Look)
		if len(emoteURLs) == 0 {
			return "", 400, "empty_slot", "empty slot"
		}
	}
	vol := sl.Volume
	if opt.Volume != nil {
		vol = clampVolume(*opt.Volume)
	}
	ctx, cancel := context.WithTimeout(context.Background(), ytBudget)
	defer cancel()
	s.fillYouTube(ctx, sl, vars)
	var members []showMember
	if sl.MediaKind == "group" {
		members, code, errKey, errMsg = s.groupUnion(ctx, id, vars)
		if code != 200 {
			return "", code, errKey, errMsg
		}
	}
	text = renderTemplate(sl.TextTemplate, vars)
	s.mu.Lock()
	if !s.stillThisCollection(col, id) {
		s.mu.Unlock()
		return "", 409, "collection_changed", "collection changed"
	}
	s.seq[id]++
	seq := s.seq[id]
	eff := sl.DurationMS
	if opt.Dur != nil {
		if *opt.Dur <= 0 {
			eff = nil
		} else {
			eff = opt.Dur
		}
	}
	if eff != nil && *eff <= 0 {
		eff = nil
	}
	wait := waitEnded(sl, members, eff)
	sticky := eff == nil && !wait
	lv := liveSlot{
		Seq: seq, Text: text, MediaKind: sl.MediaKind, MediaPath: path,
		Playback: sl.Playback, Volume: vol, Theme: sl.Theme, Look: sl.Look.norm(), Duration: eff,
		Members: members, WaitEnded: wait, Emotes: emoteURLs,
	}
	if eff != nil {
		lv.Until = time.Now().Add(time.Duration(*eff) * time.Millisecond)
	}
	s.live[id] = lv
	if t, ok := s.timers[id]; ok {
		t.Stop()
		delete(s.timers, id)
	}
	visText := text
	if sl.MediaKind == "group" {
		b, _ := json.Marshal(members)
		visText = string(b)
	}
	if sticky {
		_, _ = s.db.Exec(`INSERT INTO visible(slot_id,seq,text,media_kind,media_path) VALUES(?,?,?,?,?)
			ON CONFLICT(slot_id) DO UPDATE SET seq=excluded.seq,text=excluded.text,media_kind=excluded.media_kind,media_path=excluded.media_path`,
			id, seq, visText, sl.MediaKind, path)
	} else {
		_, _ = s.db.Exec(`DELETE FROM visible WHERE slot_id=?`, id)
		if eff != nil {
			ms := *eff
			armed := seq
			s.timers[id] = time.AfterFunc(time.Duration(ms)*time.Millisecond, func() {
				s.hideSeq(id, "duration", armed)
			})
		}
	}
	// Drop other sound while this show still holds the lock. A later fire
	// then cannot publish and be deleted by this one in the same breath.
	stopped := s.soloDrop(id, sl.MediaKind, members)
	s.mu.Unlock()
	for _, hit := range stopped {
		s.announceStop(hit.id, hit.seq, "solo")
	}
	s.logEvent("show", id, varsDetail(vars), "ok")
	s.broadcastLive("show", id, sl, lv)
	return text, 200, "", ""
}

func (s *Server) update(id string, vars map[string]string, opt fireOpts) (text string, code int, errKey, errMsg string) {
	col := s.activeCollection()
	sl, ok := s.slotContent(id)
	if !ok || !s.slotFireable(id) {
		return "", 404, "unknown_slot", "unknown slot"
	}
	s.mu.Lock()
	lv, on := s.live[id]
	s.mu.Unlock()
	if !on {
		return "", 409, "not_visible", "not visible"
	}
	path, code, errKey, errMsg := s.fireMedia(sl, opt, lv.MediaPath)
	if code != 200 {
		return "", code, errKey, errMsg
	}
	if sl.MediaKind == "spin" && path != "" && !spinPathOK(path) {
		return "", 400, "bad_media", "bad media"
	}
	vol := lv.Volume
	if opt.Volume != nil {
		vol = clampVolume(*opt.Volume)
	}
	var members []showMember
	ctx, cancel := context.WithTimeout(context.Background(), ytBudget)
	defer cancel()
	s.fillYouTube(ctx, sl, vars)
	if sl.MediaKind == "group" {
		members, code, errKey, errMsg = s.groupUnion(ctx, id, vars)
		if code != 200 {
			return "", code, errKey, errMsg
		}
	}
	text = renderTemplate(sl.TextTemplate, vars)
	s.mu.Lock()
	if !s.stillThisCollection(col, id) {
		s.mu.Unlock()
		return "", 409, "collection_changed", "collection changed"
	}
	lv, on = s.live[id]
	if !on {
		s.mu.Unlock()
		return "", 409, "not_visible", "not visible"
	}
	lv.Text = text
	lv.MediaPath = path
	lv.Volume = vol
	lv.Members = members
	lv.Theme = sl.Theme
	lv.Look = sl.Look.norm()
	if sl.MediaKind == "emote" {
		lv.Emotes = s.resolveEmotes(sl.Look)
	}
	s.live[id] = lv
	visText := text
	if sl.MediaKind == "group" {
		b, _ := json.Marshal(members)
		visText = string(b)
	}
	_, _ = s.db.Exec(`UPDATE visible SET text=?, media_kind=?, media_path=? WHERE slot_id=?`,
		visText, sl.MediaKind, path, id)
	s.mu.Unlock()
	s.logEvent("update", id, varsDetail(vars), "ok")
	s.broadcastLive("update", id, sl, lv)
	return text, 200, "", ""
}

func (s *Server) memberPayload(ctx context.Context, c Slot, vars map[string]string) showMember {
	th := c.Theme
	if th == "" {
		th = "plain"
	}
	local := cloneVars(vars)
	s.fillYouTube(ctx, c, local)
	return showMember{
		ID: c.ID, MediaKind: c.MediaKind, MediaURL: mediaURLKind(c.MediaKind, c.MediaPath),
		Playback: c.Playback, Volume: c.Volume, Text: renderTemplate(c.TextTemplate, local),
		Theme: th, Look: c.Look.norm(), X: c.X, Y: c.Y, W: c.W, H: c.H, Z: c.Z,
	}
}

func (s *Server) broadcastLive(typ, id string, sl Slot, lv liveSlot) {
	s.hub.each(func(cl *hubClient) {
		ov, ok := s.overlayForClient(cl.pin)
		if !ok {
			return
		}
		p, ok := s.getPlacement(ov.ID, id)
		if !ok || !p.Enabled || p.ParentID != "" {
			return
		}
		msg := showMap(typ, id, sl, lv)
		if sl.MediaKind == "group" {
			mem := s.membersOn(ov.ID, id, lv.Members)
			if len(mem) == 0 {
				return
			}
			msg["members"] = mem
		}
		s.hub.send(cl, msg)
	})
}

func showMap(typ, id string, sl Slot, lv liveSlot) map[string]any {
	m := map[string]any{
		"type": typ, "slot": id, "seq": lv.Seq,
		"media_kind": sl.MediaKind, "media_url": mediaURLKind(sl.MediaKind, lv.MediaPath),
		"playback": sl.Playback, "volume": lv.Volume, "text": lv.Text,
		"theme": sl.Theme, "look": lv.Look, "duration_ms": jsonDur(lv.Duration),
	}
	if sl.MediaKind == "group" {
		m["members"] = lv.Members
		m["media_url"] = ""
		m["text"] = ""
	}
	if sl.MediaKind == "emote" || lv.MediaKind == "emote" {
		urls := lv.Emotes
		if urls == nil {
			urls = []string{}
		}
		m["emotes"] = urls
		m["media_url"] = ""
	}
	return m
}

func waitEnded(sl Slot, members []showMember, eff *int) bool {
	if eff != nil {
		return false
	}
	if sl.MediaKind == "video" || sl.MediaKind == "audio" || sl.MediaKind == "confetti" || sl.MediaKind == "smoke" || sl.MediaKind == "hearts" {
		return sl.Playback != "loop"
	}
	if sl.MediaKind == "emote" {
		if sl.Look.Linger {
			return false
		}
		return sl.Playback != "loop"
	}
	if sl.MediaKind != "group" {
		return false
	}
	hasOnce, hasLoop := false, false
	for _, c := range members {
		if c.MediaKind != "video" && c.MediaKind != "audio" {
			continue
		}
		if c.Playback == "loop" {
			hasLoop = true
		} else {
			hasOnce = true
		}
	}
	return hasOnce && !hasLoop
}

func sounds(kind string, members []showMember) bool {
	if kind == "video" || kind == "audio" {
		return true
	}
	if kind != "group" {
		return false
	}
	for _, m := range members {
		if m.MediaKind == "video" || m.MediaKind == "audio" {
			return true
		}
	}
	return false
}

type soloHit struct {
	id  string
	seq int
}

// soloDrop removes other live video and audio. Caller holds s.mu.
// The slot that just showed stays. Update does not call this.
func (s *Server) soloDrop(id, kind string, members []showMember) []soloHit {
	if s.setting("solo_audio") != "1" || !sounds(kind, members) {
		return nil
	}
	var hits []soloHit
	for other, lv := range s.live {
		if other == id || !sounds(lv.MediaKind, lv.Members) {
			continue
		}
		hits = append(hits, soloHit{other, lv.Seq})
	}
	for _, hit := range hits {
		delete(s.live, hit.id)
		if t, ok := s.timers[hit.id]; ok {
			t.Stop()
			delete(s.timers, hit.id)
		}
		// Same lock as the next show's visible write, so this delete cannot
		// remove a take that has already replaced the one we dropped.
		_, _ = s.db.Exec(`DELETE FROM visible WHERE slot_id=?`, hit.id)
	}
	return hits
}

func (s *Server) announceStop(id string, seq int, reason string) {
	s.logEvent("stop", id, reason, "ok")
	s.hub.broadcast(map[string]any{"type": "stop", "slot": id, "seq": seq})
}

func (s *Server) finishStop(id string, seq int, reason string) {
	_, _ = s.db.Exec(`DELETE FROM visible WHERE slot_id=?`, id)
	s.announceStop(id, seq, reason)
}

// hide is Stop: whatever take is up comes down.
func (s *Server) hide(id string, reason string) {
	s.hideIf(id, reason, 0, false, "")
}

// hideOn is a binding stop. The collection is the one the binding was read from,
// checked under the same lock as the take, so a switch cannot drop the new set.
func (s *Server) hideOn(col, id, reason string) {
	s.hideIf(id, reason, 0, false, col)
}

// hideSeq is a duration timer or play-once ended. A retrigger that already
// bumped seq stays up; Stop does not wait for an AfterFunc that has started.
func (s *Server) hideSeq(id, reason string, seq int) {
	s.hideIf(id, reason, seq, true, "")
}

func (s *Server) hideIf(id, reason string, seq int, match bool, col string) {
	s.mu.Lock()
	if col != "" && s.activeCollection() != col {
		s.mu.Unlock()
		return
	}
	lv, ok := s.live[id]
	if !ok || (match && lv.Seq != seq) {
		s.mu.Unlock()
		return
	}
	seqNow := lv.Seq
	delete(s.live, id)
	if t, ok := s.timers[id]; ok {
		t.Stop()
		delete(s.timers, id)
	}
	s.mu.Unlock()
	s.finishStop(id, seqNow, reason)
}

// stillThisCollection is the publish check. Caller holds s.mu so activate
// cannot flip the collection between this and the visible write.
func (s *Server) stillThisCollection(col, id string) bool {
	if s.activeCollection() != col {
		return false
	}
	_, ok := s.slotContent(id)
	return ok && s.slotFireable(id)
}

func (s *Server) resetLive() {
	s.live = map[string]liveSlot{}
	for id, t := range s.timers {
		t.Stop()
		delete(s.timers, id)
	}
}

func (s *Server) finishStopAll() {
	_, _ = s.db.Exec(`DELETE FROM visible`)
	s.logEvent("stop_all", "", "", "ok")
	s.hub.broadcast(map[string]any{"type": "clear"})
}

func (s *Server) stopAll() {
	s.mu.Lock()
	s.resetLive()
	s.mu.Unlock()
	s.finishStopAll()
}

func (s *Server) ended(slot string, seq int) {
	s.mu.Lock()
	lv, ok := s.live[slot]
	wait := ok && lv.WaitEnded && lv.Seq == seq
	s.mu.Unlock()
	if !wait {
		return
	}
	s.hideSeq(slot, "ended", seq)
}

func mediaURL(sl Slot) string {
	return mediaURLKind(sl.MediaKind, sl.MediaPath)
}

func mediaURLKind(kind, path string) string {
	if kind == "text" || kind == "group" || kind == "confetti" || kind == "smoke" || kind == "hearts" || kind == "emote" || kind == "wash" || path == "" {
		return ""
	}
	return "/media/" + path
}

func jsonDur(d *int) any {
	if d == nil {
		return nil
	}
	return *d
}

// leftMS is the duration still left on this fire. A snapshot uses it so a
// reloaded overlay does not restart the countdown from the full duration.
func (lv liveSlot) leftMS() any {
	if lv.Until.IsZero() {
		return jsonDur(lv.Duration)
	}
	ms := time.Until(lv.Until).Milliseconds()
	if ms < 0 {
		ms = 0
	}
	return ms
}

func renderTemplate(tmpl string, vars map[string]string) string {
	out := phRe.ReplaceAllStringFunc(tmpl, func(m string) string {
		name := phRe.FindStringSubmatch(m)[1]
		return vars[name]
	})
	return html.EscapeString(out)
}

func (s *Server) validSlot(sl Slot) (errKey, msg string) {
	if !slotIDRe.MatchString(sl.ID) {
		return "invalid_slot", "invalid slot id"
	}
	if sl.ID == "stop_all" {
		return "reserved_id", "reserved id"
	}
	switch sl.MediaKind {
	case "text", "image", "gif", "video", "audio", "group", "confetti", "smoke", "hearts", "emote", "wash", "spin":
	default:
		return "invalid_slot", "invalid media_kind"
	}
	if sl.Playback == "" {
		sl.Playback = "once"
	}
	if sl.Playback != "once" && sl.Playback != "loop" {
		return "invalid_slot", "invalid playback"
	}
	if sl.Theme == "" {
		if sl.MediaKind == "wash" {
			sl.Theme = "drift"
		} else {
			sl.Theme = "plain"
		}
	}
	if sl.MediaKind == "wash" {
		if !s.washOK(sl.Theme) {
			return "invalid_slot", "invalid wash"
		}
	} else if !s.themeOK(sl.Theme) {
		return "invalid_slot", "invalid theme"
	}
	if sl.Look.empty() {
		sl.Look = defaultLook()
	}
	if key, msg := validLook(sl.Look); key != "" {
		return key, msg
	}
	if sl.MediaKind == "group" && sl.ParentID != "" {
		return "invalid_slot", "nested group"
	}
	if (sl.MediaKind == "confetti" || sl.MediaKind == "smoke" || sl.MediaKind == "hearts" || sl.MediaKind == "emote" || sl.MediaKind == "wash") && sl.ParentID != "" {
		return "invalid_slot", "invalid parent"
	}
	if sl.MediaKind == "confetti" {
		if key, msg := validConfetti(sl.Look); key != "" {
			return key, msg
		}
	}
	if sl.MediaKind == "smoke" {
		if key, msg := validSmoke(sl.Look); key != "" {
			return key, msg
		}
	}
	if sl.MediaKind == "hearts" {
		if key, msg := validHearts(sl.Look); key != "" {
			return key, msg
		}
	}
	if sl.MediaKind == "emote" {
		if key, msg := validEmote(sl.Look); key != "" {
			return key, msg
		}
	}
	if sl.MediaKind == "spin" {
		if !spinPathOK(sl.MediaPath) {
			return "bad_media", "bad media"
		}
		sl.Look = spinLook(sl.Look)
		if key, msg := validSpin(sl.Look); key != "" {
			return key, msg
		}
	}
	if sl.MediaKind == "text" && sl.TextTemplate == "" {
		return "empty_slot", "empty slot"
	}
	return "", ""
}

func atoiPtr(s string) *int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &n
}

func (s *Server) duplicateSlot(id, overlayID string) (Slot, int, string, string) {
	o, ok, code, key, msg := s.overlayForWrite(overlayID)
	if !ok {
		return Slot{}, code, key, msg
	}
	base, ok := s.slotContent(id)
	if !ok {
		return Slot{}, 404, "unknown_slot", "unknown slot"
	}
	p, ok := s.getPlacement(o.ID, id)
	if !ok || p.ParentID != "" {
		return Slot{}, 404, "unknown_slot", "unknown slot"
	}
	sl := base
	applyPlace(&sl, p)
	cp := sl
	if cp.Label != "" {
		base := cp.Label + " copy"
		cp.Label = base
		cp.ID = slotSlug(base)
		for n := 2; cp.ID == "" || cp.ID == "stop_all" || idTaken(s, cp.ID); n++ {
			cp.Label = fmt.Sprintf("%s %d", base, n)
			cp.ID = slotSlug(cp.Label)
		}
	} else {
		cp.ID = s.uniqueSlotID(sl.ID)
	}
	nid := cp.ID
	cp.OverlayID = o.ID
	cp.Locked = false
	cp.X += 24
	cp.Y += 24
	if err := s.upsertSlot(cp); err != nil {
		return Slot{}, 500, "error", err.Error()
	}
	if sl.MediaKind == "group" {
		for i, c := range s.childSlotsOn(o.ID, id) {
			cc := c
			cc.OverlayID = o.ID
			cc.ParentID = nid
			cc.Locked = false
			cc.ID = s.uniqueSlotID(fmt.Sprintf("%s-%d", nid, i+1))
			_ = s.upsertSlot(cc)
		}
	}
	s.broadcastConfig()
	return cp, 200, "", ""
}

// Fire id from a label. Lowercase, runs outside a-z0-9 become one dash. Same rule as slotSlug in composer/app.js.
func slotSlug(label string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(label) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

func idTaken(s *Server, id string) bool {
	_, ok := s.getSlot(id)
	return ok
}

func (s *Server) uniqueSlotID(base string) string {
	if base != "" && base != "stop_all" {
		if _, ok := s.getSlot(base); !ok {
			return base
		}
	}
	n := 2
	for {
		id := fmt.Sprintf("%s-%d", base, n)
		if id != "stop_all" {
			if _, ok := s.getSlot(id); !ok {
				return id
			}
		}
		n++
	}
}
