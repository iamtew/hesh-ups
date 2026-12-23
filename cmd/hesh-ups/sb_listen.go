package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// sbStubOnStart is set from TestMain so the listener never dials :8080.
var sbStubOnStart bool

type sbClient struct {
	s       *Server
	mu      sync.Mutex
	conn    *websocket.Conn
	online  bool
	primed  bool
	stubbed bool
	gen     int
	cancel  context.CancelFunc
	kickCh  chan struct{}
	wmu     sync.Mutex
	subMu   sync.Mutex // subscribeFresh and resubscribe must not interleave
	wait    map[string]chan sbMsg
	events  map[string][]string
	sub     map[string][]string
	nextID  int64
	jobs    chan sbJob
}

// sbJob is one event for the dispatch worker. Fire can take seconds. The reader
// must stay free or a subscribe reply sits unread, times out, and the socket is kicked.
type sbJob struct {
	source, typ string
	data        map[string]any
}

type sbMsg struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Request string `json:"request"`
	Event   struct {
		Source string `json:"source"`
		Type   string `json:"type"`
	} `json:"event"`
	Data           json.RawMessage `json:"data"`
	Events         json.RawMessage `json:"events"`
	Connected      []string        `json:"connected"`
	Authentication *struct {
		Salt      string `json:"salt"`
		Challenge string `json:"challenge"`
	} `json:"authentication"`
}

func newSB(s *Server) *sbClient {
	c := &sbClient{
		s:       s,
		stubbed: sbStubOnStart,
		kickCh:  make(chan struct{}, 1),
		wait:    map[string]chan sbMsg{},
		jobs:    make(chan sbJob, 8),
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	go c.dispatchLoop(ctx)
	go c.loop(ctx)
	return c
}

func (c *sbClient) dispatchLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-c.jobs:
			c.dispatch(job.source, job.typ, job.data)
		}
	}
}

func (c *sbClient) stop() {
	if c.cancel != nil {
		c.cancel()
	}
	c.mu.Lock()
	if c.conn != nil {
		c.conn.Close(websocket.StatusNormalClosure, "")
	}
	c.online = false
	c.mu.Unlock()
}

func (c *sbClient) kick() {
	c.mu.Lock()
	if c.conn != nil {
		c.conn.Close(websocket.StatusNormalClosure, "")
		c.conn = nil
	}
	c.mu.Unlock()
	select {
	case c.kickCh <- struct{}{}:
	default:
	}
}

func (c *sbClient) connected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.online
}

func (c *sbClient) generation() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gen
}

func (c *sbClient) ready() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.online && c.primed
}

// stubLive is tests only. The reconnect loop does not dial while it is set.
func (c *sbClient) stubLive() {
	c.mu.Lock()
	c.stubbed = true
	c.online = false
	c.mu.Unlock()
}

func (c *sbClient) unstub() {
	c.mu.Lock()
	c.stubbed = false
	c.mu.Unlock()
	c.kick()
}

func (c *sbClient) loop(ctx context.Context) {
	backoff := time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		c.mu.Lock()
		stub := c.stubbed
		c.mu.Unlock()
		if stub {
			select {
			case <-ctx.Done():
				return
			case <-c.kickCh:
			case <-time.After(time.Second):
			}
			continue
		}
		err := c.session(ctx)
		c.mu.Lock()
		if c.stubbed {
			c.mu.Unlock()
			continue
		}
		c.online = false
		c.primed = false
		c.sub = nil
		if c.conn != nil {
			c.conn.Close(websocket.StatusNormalClosure, "")
			c.conn = nil
		}
		c.mu.Unlock()
		if err == nil {
			backoff = time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-c.kickCh:
			backoff = time.Second
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > 15*time.Second {
			backoff = 15 * time.Second
		}
		if backoff < time.Second {
			backoff = time.Second
		}
	}
}

func (c *sbClient) session(ctx context.Context) error {
	host := c.s.setting("sb_host")
	port := c.s.setting("sb_port")
	pass := c.s.setting("sb_password")
	dctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	conn, _, err := websocket.Dial(dctx, "ws://"+host+":"+port+"/", nil)
	cancel()
	if err != nil {
		return err
	}
	// The library default is 32KiB and then it closes the socket. GetEvents and a
	// viewer list are larger than that.
	conn.SetReadLimit(1 << 20)
	// A socket that never speaks must not stall reconnect until the next OK.
	hctx, hcancel := context.WithTimeout(ctx, 5*time.Second)
	hello, err := sbRead(hctx, conn)
	hcancel()
	if err != nil {
		conn.Close(websocket.StatusNormalClosure, "")
		return err
	}
	if hello.Authentication != nil {
		body, _ := json.Marshal(map[string]any{
			"request":        "Authenticate",
			"id":             c.allocID(),
			"authentication": obsAuth(pass, hello.Authentication.Salt, hello.Authentication.Challenge),
		})
		if err := c.write(ctx, conn, body); err != nil {
			conn.Close(websocket.StatusNormalClosure, "")
			return err
		}
		actx, acancel := context.WithTimeout(ctx, 5*time.Second)
		auth, err := sbRead(actx, conn)
		acancel()
		if err != nil || auth.Status != "ok" {
			conn.Close(websocket.StatusNormalClosure, "")
			return errors.New("auth")
		}
	}
	c.mu.Lock()
	if ctx.Err() != nil {
		c.mu.Unlock()
		conn.Close(websocket.StatusNormalClosure, "")
		return ctx.Err()
	}
	c.conn = conn
	c.online = true
	c.gen++
	c.sub = nil
	c.mu.Unlock()
	done := make(chan struct{})
	go func() {
		c.readLoop(ctx, conn)
		close(done)
	}()
	if err := c.prime(); err != nil {
		conn.Close(websocket.StatusNormalClosure, "")
		<-done
		return err
	}
	select {
	case <-ctx.Done():
		conn.Close(websocket.StatusNormalClosure, "")
		<-done
		return ctx.Err()
	case <-done:
		return errors.New("disconnected")
	}
}

func (c *sbClient) prime() error {
	msg, err := c.request("GetEvents", nil)
	if err != nil {
		return err
	}
	var ev map[string][]string
	if json.Unmarshal(msg.Events, &ev) != nil || ev == nil {
		return errors.New("events")
	}
	c.mu.Lock()
	c.events = ev
	c.mu.Unlock()
	msg, err = c.request("GetBroadcaster", nil)
	if err != nil {
		return err
	}
	c.noteBroadcaster(msg.Connected)
	return c.subscribeFresh()
}

func (c *sbClient) noteBroadcaster(connected []string) {
	_, saved := sbPlatformsNow(c.s.setting("sb_platforms"))
	if saved {
		return
	}
	on := map[string]bool{}
	for _, name := range connected {
		on[strings.ToLower(name)] = true
	}
	m := map[string]string{"twitch": "0", "youtube": "0", "kick": "0", "tips": "0", "hardware": "0", "other": "0"}
	anyOn := false
	for _, k := range []string{"twitch", "youtube", "kick"} {
		if on[k] {
			m[k] = "1"
			anyOn = true
		}
	}
	if !anyOn {
		m["twitch"], m["youtube"], m["kick"] = "1", "1", "1"
	}
	// OK can land after the read above. Only the still-empty row is ours to fill.
	_, _ = c.s.db.Exec(`UPDATE settings SET value=? WHERE key='sb_platforms' AND (value='' OR value='{}')`, sbPlatformsJSON(m))
}

func sbPlatformsJSON(m map[string]string) string {
	buf := []byte{'{'}
	for i, k := range sbPlatformKeys {
		if i > 0 {
			buf = append(buf, ',')
		}
		val, _ := json.Marshal(m[k])
		buf = append(buf, '"')
		buf = append(buf, k...)
		buf = append(buf, '"', ':')
		buf = append(buf, val...)
	}
	buf = append(buf, '}')
	return string(buf)
}

func (c *sbClient) readLoop(ctx context.Context, conn *websocket.Conn) {
	defer c.failWait()
	for {
		_, b, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var msg sbMsg
		// One bad frame must not drop the socket. Hello still fails closed.
		if json.Unmarshal(b, &msg) != nil {
			continue
		}
		if msg.ID != "" {
			c.mu.Lock()
			ch := c.wait[msg.ID]
			delete(c.wait, msg.ID)
			c.mu.Unlock()
			if ch != nil {
				ch <- msg
			}
			continue
		}
		if msg.Event.Source != "" && msg.Event.Type != "" {
			job := sbJob{source: msg.Event.Source, typ: msg.Event.Type}
			if len(msg.Data) > 0 {
				_ = json.Unmarshal(msg.Data, &job.data)
			}
			select {
			case c.jobs <- job:
			case <-ctx.Done():
				return
			}
		}
	}
}

// failWait wakes every request still waiting. A dropped socket must not sit until the timeout.
func (c *sbClient) failWait() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, ch := range c.wait {
		delete(c.wait, id)
		select {
		case ch <- sbMsg{Status: "error"}:
		default:
		}
	}
}

func sbRead(ctx context.Context, conn *websocket.Conn) (sbMsg, error) {
	_, b, err := conn.Read(ctx)
	if err != nil {
		return sbMsg{}, err
	}
	var msg sbMsg
	if json.Unmarshal(b, &msg) != nil {
		return sbMsg{}, errors.New("sb")
	}
	return msg, nil
}

func (c *sbClient) allocID() string {
	c.mu.Lock()
	c.nextID++
	id := strconv.FormatInt(c.nextID, 10)
	c.mu.Unlock()
	return id
}

func (c *sbClient) request(kind string, extra map[string]any) (sbMsg, error) {
	return c.requestGen(kind, extra, -1)
}

// requestGen writes to the socket that was current for gen.
// gen < 0 means the socket that is current now. A replaced socket is not written.
func (c *sbClient) requestGen(kind string, extra map[string]any, gen int) (sbMsg, error) {
	id := c.allocID()
	body := map[string]any{"request": kind, "id": id}
	for k, v := range extra {
		body[k] = v
	}
	ch := make(chan sbMsg, 1)
	c.mu.Lock()
	conn := c.conn
	if conn == nil || !c.online || (gen >= 0 && c.gen != gen) {
		c.mu.Unlock()
		return sbMsg{}, errors.New("disconnected")
	}
	c.wait[id] = ch
	c.mu.Unlock()
	b, _ := json.Marshal(body)
	if err := c.write(context.Background(), conn, b); err != nil {
		c.mu.Lock()
		pending := c.wait[id] == ch
		if pending {
			delete(c.wait, id)
		}
		c.mu.Unlock()
		if pending {
			return sbMsg{}, err
		}
		// readLoop already took this waiter. A write error must not drop that reply.
		return sbStatus(<-ch)
	}
	select {
	case msg := <-ch:
		return sbStatus(msg)
	case <-time.After(5 * time.Second):
		c.mu.Lock()
		pending := c.wait[id] == ch
		if pending {
			delete(c.wait, id)
		}
		c.mu.Unlock()
		if pending {
			return sbMsg{}, errors.New("timeout")
		}
		// readLoop already took this waiter and will send.
		return sbStatus(<-ch)
	}
}

func sbStatus(msg sbMsg) (sbMsg, error) {
	if msg.Status != "ok" {
		return msg, errors.New("sb")
	}
	return msg, nil
}

func (c *sbClient) liveGen(gen int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gen == gen && c.online && c.conn != nil && !c.stubbed
}

func (c *sbClient) write(ctx context.Context, conn *websocket.Conn, b []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	return conn.Write(ctx, websocket.MessageText, b)
}

func (c *sbClient) hasEvent(source, typ string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for cat, names := range c.events {
		if !strings.EqualFold(cat, source) {
			continue
		}
		for _, n := range names {
			if strings.EqualFold(n, typ) {
				return true
			}
		}
	}
	return false
}

func (c *sbClient) spell(source, typ string) (string, string) {
	c.mu.Lock()
	events := c.events
	c.mu.Unlock()
	for cat, names := range events {
		if !strings.EqualFold(cat, source) {
			continue
		}
		for _, n := range names {
			if strings.EqualFold(n, typ) {
				return cat, n
			}
		}
		return cat, typ
	}
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "twitch":
		return "Twitch", typ
	case "youtube":
		return "YouTube", typ
	case "kick":
		return "Kick", typ
	default:
		return strings.TrimSpace(source), typ
	}
}

func (c *sbClient) wanted() (map[string][]string, error) {
	plats, _ := sbPlatformsNow(c.s.setting("sb_platforms"))
	rows, err := c.s.db.Query(`SELECT source, type FROM sb_bindings WHERE collection_id=?`, c.s.activeCollection())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	seen := map[string]bool{}
	for rows.Next() {
		var source, typ string
		if rows.Scan(&source, &typ) != nil {
			continue
		}
		if plats[sbBucket(source)] != "1" {
			continue
		}
		cat, name := c.spell(source, typ)
		key := strings.ToLower(cat) + "." + strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out[cat] = append(out[cat], name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func (c *sbClient) subCopy() map[string][]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return sbCloneSub(c.sub)
}

func sbCloneSub(in map[string][]string) map[string][]string {
	if len(in) == 0 {
		return nil
	}
	out := map[string][]string{}
	for k, v := range in {
		out[k] = append([]string(nil), v...)
	}
	return out
}

func sbSameSub(a, b map[string][]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, av := range a {
		bv := b[k]
		if len(av) != len(bv) {
			return false
		}
		n := map[string]int{}
		for _, name := range av {
			n[strings.ToLower(name)]++
		}
		for _, name := range bv {
			n[strings.ToLower(name)]--
		}
		for _, d := range n {
			if d != 0 {
				return false
			}
		}
	}
	return true
}

func (c *sbClient) subscribeFresh() error {
	c.subMu.Lock()
	defer c.subMu.Unlock()
	next, err := c.wanted()
	if err != nil {
		return err
	}
	if len(next) == 0 {
		c.mu.Lock()
		c.sub = nil
		c.primed = true
		c.mu.Unlock()
		return nil
	}
	if _, err := c.request("Subscribe", map[string]any{"events": next}); err != nil {
		return err
	}
	c.mu.Lock()
	c.sub = sbCloneSub(next)
	c.primed = true
	c.mu.Unlock()
	return nil
}

func (c *sbClient) resubscribe() {
	c.subMu.Lock()
	defer c.subMu.Unlock()
	c.mu.Lock()
	if c.stubbed || !c.online || c.conn == nil {
		c.mu.Unlock()
		return
	}
	gen := c.gen
	c.mu.Unlock()
	next, err := c.wanted()
	if err != nil {
		// The row is already saved. Keeping the old set would never hear it.
		if c.liveGen(gen) {
			c.kick()
		}
		return
	}
	prev := c.subCopy()
	if sbSameSub(prev, next) || !c.liveGen(gen) {
		return
	}
	if len(prev) > 0 {
		if _, err := c.requestGen("UnSubscribe", map[string]any{"events": prev}, gen); err != nil {
			// The old set may already be gone. Reconnect and subscribe what is wanted now.
			if c.liveGen(gen) {
				c.kick()
			}
			return
		}
	}
	if !c.liveGen(gen) {
		return
	}
	if len(next) > 0 {
		if _, err := c.requestGen("Subscribe", map[string]any{"events": next}, gen); err != nil {
			// UnSubscribe already landed. Reconnect and subscribe the current set.
			if c.liveGen(gen) {
				c.mu.Lock()
				if c.gen == gen {
					c.sub = nil
				}
				c.mu.Unlock()
				c.kick()
			}
			return
		}
	}
	c.mu.Lock()
	if c.gen == gen {
		c.sub = sbCloneSub(next)
	}
	c.mu.Unlock()
}

type sbHit struct {
	id    int64
	slot  string
	title string
}

func (c *sbClient) dispatch(source, typ string, data map[string]any) {
	plats, _ := sbPlatformsNow(c.s.setting("sb_platforms"))
	if plats[sbBucket(source)] != "1" {
		return
	}
	// A bomb of 2+ also emits per-recipient GiftSub. Those must not Fire or Stop.
	if sbSkipBombGiftSub(source, typ, data) {
		return
	}
	col := c.s.activeCollection()
	rows, err := c.s.db.Query(`SELECT id, slot_id, action, reward_title FROM sb_bindings
		WHERE collection_id=? AND lower(source)=lower(?) AND lower(type)=lower(?)
		ORDER BY slot_id, id`, col, source, typ)
	if err != nil {
		return
	}
	defer rows.Close()
	var stops, fires []sbHit
	reward := sbReward(source, typ)
	got := ""
	if reward {
		got = sbRewardTitle(data)
	}
	for rows.Next() {
		var h sbHit
		var action string
		if rows.Scan(&h.id, &h.slot, &action, &h.title) != nil {
			continue
		}
		if reward && !strings.EqualFold(strings.TrimSpace(h.title), got) {
			continue
		}
		if action == "stop" {
			stops = append(stops, h)
		} else {
			fires = append(fires, h)
		}
	}
	// A short read would stop some slots and leave the rest up.
	if rows.Err() != nil {
		return
	}
	rows.Close()
	reason := "sb:" + source + "." + typ
	for _, h := range stops {
		c.s.hideOn(col, h.slot, reason)
	}
	vars := sbFill(source, typ, data)
	for _, h := range fires {
		_, _, _, _ = c.s.fire(h.slot, vars, fireOpts{Collection: col})
	}
}

type sbPick struct {
	Source string `json:"source"`
	Type   string `json:"type"`
	Label  string `json:"label"`
	Reward bool   `json:"reward,omitempty"`
}

type sbPickGroup struct {
	Key    string   `json:"key"`
	Label  string   `json:"label"`
	Alerts []sbPick `json:"alerts"`
	More   []sbPick `json:"more"`
}

var sbGroupLabel = map[string]string{
	"twitch": "Twitch", "youtube": "YouTube", "kick": "Kick",
	"tips": "Tips", "hardware": "Hardware", "other": "Other",
}

func (c *sbClient) eventsCopy() map[string][]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.events == nil {
		return nil
	}
	// Empty and nil are different. Nil means not connected. Empty means this instance reported nothing.
	out := sbCloneSub(c.events)
	if out == nil {
		out = map[string][]string{}
	}
	return out
}

func (s *Server) sbPicker() map[string]any {
	plats, _ := sbPlatformsNow(s.setting("sb_platforms"))
	var live map[string][]string
	if s.sb != nil && s.sb.connected() {
		live = s.sb.eventsCopy()
	}
	listed := func(source, typ string) bool {
		if live == nil {
			return true
		}
		for cat, names := range live {
			if !strings.EqualFold(cat, source) {
				continue
			}
			for _, n := range names {
				if strings.EqualFold(n, typ) {
					return true
				}
			}
		}
		return false
	}
	onSlot := []sbPick{}
	rows, err := s.db.Query(`SELECT DISTINCT source, type FROM sb_bindings WHERE collection_id=? ORDER BY source, type`, s.activeCollection())
	if err == nil {
		for rows.Next() {
			var source, typ string
			if rows.Scan(&source, &typ) != nil {
				continue
			}
			if plats[sbBucket(source)] != "1" {
				continue
			}
			onSlot = append(onSlot, sbPick{Source: source, Type: typ, Label: sbLabel(source, typ), Reward: sbReward(source, typ)})
		}
		rows.Close()
	}
	var groups []sbPickGroup
	for _, key := range sbPlatformKeys {
		if plats[key] != "1" {
			continue
		}
		g := sbPickGroup{Key: key, Label: sbGroupLabel[key], Alerts: []sbPick{}, More: []sbPick{}}
		for i := range sbCatalog {
			ev := &sbCatalog[i]
			if sbBucket(ev.source) != key || !listed(ev.source, ev.typ) {
				continue
			}
			item := sbPick{Source: ev.source, Type: ev.typ, Label: ev.label(), Reward: ev.reward}
			if ev.alert {
				g.Alerts = append(g.Alerts, item)
			} else {
				g.More = append(g.More, item)
			}
		}
		if live != nil {
			var extra []sbPick
			for cat, names := range live {
				if sbBucket(cat) != key {
					continue
				}
				for _, name := range names {
					if sbLookup(cat, name) != nil {
						continue
					}
					extra = append(extra, sbPick{Source: cat, Type: name, Label: sbLabel(cat, name)})
				}
			}
			sort.Slice(extra, func(i, j int) bool {
				if extra[i].Source != extra[j].Source {
					return extra[i].Source < extra[j].Source
				}
				return extra[i].Type < extra[j].Type
			})
			g.More = append(g.More, extra...)
		}
		groups = append(groups, g)
	}
	if groups == nil {
		groups = []sbPickGroup{}
	}
	return map[string]any{"on_slot": onSlot, "groups": groups}
}

func (s *Server) handleSBEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.sbPicker())
}

func (s *Server) sbState() map[string]any {
	plats, _ := sbPlatformsNow(s.setting("sb_platforms"))
	on := s.sb != nil && s.sb.connected()
	return map[string]any{"connected": on, "platforms": plats}
}
