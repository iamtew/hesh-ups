package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var defaultSettings = map[string]string{
	"schema_version":       "9",
	"active_collection":    "main",
	"bind":                 "127.0.0.1",
	"port":                 "18745",
	"token":                "",
	"canvas_w":             "1920",
	"canvas_h":             "1080",
	"obs_host":             "127.0.0.1",
	"obs_port":             "4455",
	"obs_password":         "",
	"obs_browser_source":   "hesh-ups",
	"obs_attach_scenes":    "",
	"obs_stack":            "front",
	"composer_grid":        "thirds,center,safe",
	"composer_snap":        "1",
	"composer_name_size":   "10",
	"solo_audio":           "0",
	"composer_canvas_bg":   "black",
	"overlay_preview_bg":   "studio_navy",
	"overlay_preview_mute": "0",
	"autostart":            "0",
	"open_composer":        "1",
	"open_triggers":        "0",
	"open_overlay":         "0",
	"emote_channel":        "",
	"emote_channel_on":     "1",
	"emote_global_on":      "1",
	"emote_animated":       "1",
	"sb_host":              "127.0.0.1",
	"sb_port":              "8080",
	"sb_password":          "",
	"sb_platforms":         "",
}

func openDB(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		db.Close()
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// addColumn skips a column that is already there so a failed upgrade can be retried.
func addColumn(db *sql.DB, table, name, ddl string) error {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var cname, ctype string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &cname, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if cname == name {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + name + ` ` + ddl)
	return err
}

func migrate(db *sql.DB) error {
	var ver string
	err := db.QueryRow(`SELECT value FROM settings WHERE key='schema_version'`).Scan(&ver)
	if err != nil {
		return createSchema(db)
	}
	n, _ := strconv.Atoi(ver)
	if n > 9 {
		return fmt.Errorf("schema_version %d is newer than this binary", n)
	}
	if n < 2 {
		if err := addColumn(db, "slots", "parent_id", "TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
		if err := addColumn(db, "slots", "theme", "TEXT NOT NULL DEFAULT 'plain'"); err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE slots SET media_kind='text' WHERE media_kind='none'`); err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE settings SET value='2' WHERE key='schema_version'`); err != nil {
			return err
		}
	}
	if n < 3 {
		if err := addColumn(db, "slots", "look", "TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE settings SET value='3' WHERE key='schema_version'`); err != nil {
			return err
		}
	}
	if n < 4 {
		if err := addColumn(db, "slots", "youtube", "TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE settings SET value='4' WHERE key='schema_version'`); err != nil {
			return err
		}
	}
	if n < 5 {
		if err := migrateCollections(db); err != nil {
			return err
		}
	}
	if n < 6 {
		if err := migrateOverlays(db); err != nil {
			return err
		}
	}
	if n < 7 {
		if err := addColumn(db, "collections", "obs_scene_collection", "TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE settings SET value='7' WHERE key='schema_version'`); err != nil {
			return err
		}
	}
	if n < 8 {
		if err := addColumn(db, "placements", "locked", "INTEGER NOT NULL DEFAULT 0"); err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE settings SET value='8' WHERE key='schema_version'`); err != nil {
			return err
		}
	}
	if n < 9 {
		if _, err := db.Exec(sbBindingsDDL); err != nil {
			return err
		}
		for k, v := range defaultSettings {
			if _, err := db.Exec(`INSERT OR IGNORE INTO settings(key,value) VALUES(?,?)`, k, v); err != nil {
				return err
			}
		}
		if _, err := db.Exec(`UPDATE settings SET value='9' WHERE key='schema_version'`); err != nil {
			return err
		}
	}
	return nil
}

const sbBindingsDDL = `CREATE TABLE IF NOT EXISTS sb_bindings (
	id INTEGER PRIMARY KEY,
	collection_id TEXT NOT NULL,
	slot_id TEXT NOT NULL,
	source TEXT NOT NULL,
	type TEXT NOT NULL,
	action TEXT NOT NULL,
	reward_title TEXT NOT NULL DEFAULT ''
)`

// Each collection gains one overlay. Slot boxes move onto placements so a later
// overlay can reuse the same slot at a different position.
func migrateOverlays(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS overlays (
		id TEXT PRIMARY KEY,
		collection_id TEXT NOT NULL,
		label TEXT NOT NULL,
		canvas_w INTEGER NOT NULL,
		canvas_h INTEGER NOT NULL,
		sort INTEGER NOT NULL DEFAULT 0
	)`); err != nil {
		return err
	}
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS placements (
		collection_id TEXT NOT NULL,
		overlay_id TEXT NOT NULL,
		slot_id TEXT NOT NULL,
		x INTEGER NOT NULL,
		y INTEGER NOT NULL,
		w INTEGER NOT NULL,
		h INTEGER NOT NULL,
		z INTEGER NOT NULL DEFAULT 0,
		enabled INTEGER NOT NULL DEFAULT 1,
		parent_id TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (collection_id, overlay_id, slot_id)
	)`); err != nil {
		return err
	}
	rows, err := tx.Query(`SELECT id, canvas_w, canvas_h FROM collections ORDER BY id`)
	if err != nil {
		return err
	}
	type col struct {
		id   string
		w, h int
	}
	var cols []col
	for rows.Next() {
		var c col
		if err := rows.Scan(&c.id, &c.w, &c.h); err != nil {
			rows.Close()
			return err
		}
		cols = append(cols, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, c := range cols {
		if c.w <= 0 {
			c.w = 1920
		}
		if c.h <= 0 {
			c.h = 1080
		}
		if _, err := tx.Exec(`INSERT INTO overlays(id,collection_id,label,canvas_w,canvas_h,sort) VALUES(?,?,?,?,?,0)`, c.id, c.id, "Main", c.w, c.h); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO placements(collection_id,overlay_id,slot_id,x,y,w,h,z,enabled,parent_id)
			SELECT collection_id, ?, id, x, y, w, h, z, enabled, parent_id FROM slots WHERE collection_id=?`, c.id, c.id); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`CREATE TABLE slots_v6 (
		collection_id TEXT NOT NULL,
		id TEXT NOT NULL,
		label TEXT NOT NULL,
		media_kind TEXT NOT NULL,
		media_path TEXT NOT NULL DEFAULT '',
		text_template TEXT NOT NULL DEFAULT '',
		playback TEXT NOT NULL DEFAULT 'once',
		duration_ms INTEGER,
		volume INTEGER NOT NULL DEFAULT 100,
		css_class TEXT,
		theme TEXT NOT NULL DEFAULT 'plain',
		look TEXT NOT NULL DEFAULT '',
		youtube TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (collection_id, id)
	)`); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO slots_v6(collection_id,id,label,media_kind,media_path,text_template,playback,duration_ms,volume,css_class,theme,look,youtube)
		SELECT collection_id,id,label,media_kind,media_path,text_template,playback,duration_ms,volume,css_class,theme,look,youtube FROM slots`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DROP TABLE slots`); err != nil {
		return err
	}
	if _, err := tx.Exec(`ALTER TABLE slots_v6 RENAME TO slots`); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE settings SET value='6' WHERE key='schema_version'`); err != nil {
		return err
	}
	return tx.Commit()
}

// Slots move under one collection so the same trigger id can exist in two sets.
// Existing rows become Main. Canvas stays the settings values that collection owns.
func migrateCollections(db *sql.DB) error {
	cw, ch := 1920, 1080
	var ws, hs string
	if db.QueryRow(`SELECT value FROM settings WHERE key='canvas_w'`).Scan(&ws) == nil {
		if n, err := strconv.Atoi(ws); err == nil && n > 0 {
			cw = n
		}
	}
	if db.QueryRow(`SELECT value FROM settings WHERE key='canvas_h'`).Scan(&hs) == nil {
		if n, err := strconv.Atoi(hs); err == nil && n > 0 {
			ch = n
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	steps := []string{
		`CREATE TABLE IF NOT EXISTS collections (
			id TEXT PRIMARY KEY,
			label TEXT NOT NULL,
			canvas_w INTEGER NOT NULL,
			canvas_h INTEGER NOT NULL
		)`,
		`CREATE TABLE slots_v5 (
			collection_id TEXT NOT NULL,
			id TEXT NOT NULL,
			label TEXT NOT NULL,
			x INTEGER NOT NULL,
			y INTEGER NOT NULL,
			w INTEGER NOT NULL,
			h INTEGER NOT NULL,
			z INTEGER NOT NULL DEFAULT 0,
			media_kind TEXT NOT NULL,
			media_path TEXT NOT NULL DEFAULT '',
			text_template TEXT NOT NULL DEFAULT '',
			playback TEXT NOT NULL DEFAULT 'once',
			duration_ms INTEGER,
			volume INTEGER NOT NULL DEFAULT 100,
			enabled INTEGER NOT NULL DEFAULT 1,
			css_class TEXT,
			parent_id TEXT NOT NULL DEFAULT '',
			theme TEXT NOT NULL DEFAULT 'plain',
			look TEXT NOT NULL DEFAULT '',
			youtube TEXT NOT NULL DEFAULT '',
			PRIMARY KEY (collection_id, id)
		)`,
		`INSERT INTO slots_v5(collection_id,id,label,x,y,w,h,z,media_kind,media_path,text_template,playback,duration_ms,volume,enabled,css_class,parent_id,theme,look,youtube)
			SELECT 'main',id,label,x,y,w,h,z,media_kind,media_path,text_template,playback,duration_ms,volume,enabled,css_class,parent_id,theme,look,youtube FROM slots`,
		`DROP TABLE slots`,
		`ALTER TABLE slots_v5 RENAME TO slots`,
	}
	for _, q := range steps {
		if _, err := tx.Exec(q); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO collections(id,label,canvas_w,canvas_h) VALUES('main','Main',?,?)`, cw, ch); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO settings(key,value) VALUES('active_collection','main') ON CONFLICT(key) DO UPDATE SET value='main'`); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE settings SET value='5' WHERE key='schema_version'`); err != nil {
		return err
	}
	return tx.Commit()
}

func createSchema(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS collections (
			id TEXT PRIMARY KEY,
			label TEXT NOT NULL,
			canvas_w INTEGER NOT NULL,
			canvas_h INTEGER NOT NULL,
			obs_scene_collection TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS overlays (
			id TEXT PRIMARY KEY,
			collection_id TEXT NOT NULL,
			label TEXT NOT NULL,
			canvas_w INTEGER NOT NULL,
			canvas_h INTEGER NOT NULL,
			sort INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS placements (
			collection_id TEXT NOT NULL,
			overlay_id TEXT NOT NULL,
			slot_id TEXT NOT NULL,
			x INTEGER NOT NULL,
			y INTEGER NOT NULL,
			w INTEGER NOT NULL,
			h INTEGER NOT NULL,
			z INTEGER NOT NULL DEFAULT 0,
			enabled INTEGER NOT NULL DEFAULT 1,
			parent_id TEXT NOT NULL DEFAULT '',
			locked INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (collection_id, overlay_id, slot_id)
		)`,
		`CREATE TABLE IF NOT EXISTS slots (
			collection_id TEXT NOT NULL,
			id TEXT NOT NULL,
			label TEXT NOT NULL,
			media_kind TEXT NOT NULL,
			media_path TEXT NOT NULL DEFAULT '',
			text_template TEXT NOT NULL DEFAULT '',
			playback TEXT NOT NULL DEFAULT 'once',
			duration_ms INTEGER,
			volume INTEGER NOT NULL DEFAULT 100,
			css_class TEXT,
			theme TEXT NOT NULL DEFAULT 'plain',
			look TEXT NOT NULL DEFAULT '',
			youtube TEXT NOT NULL DEFAULT '',
			PRIMARY KEY (collection_id, id)
		)`,
		`CREATE TABLE IF NOT EXISTS event_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ts TEXT NOT NULL,
			action TEXT NOT NULL,
			slot_id TEXT,
			detail TEXT NOT NULL DEFAULT '',
			result TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS visible (
			slot_id TEXT PRIMARY KEY,
			seq INTEGER NOT NULL,
			text TEXT NOT NULL DEFAULT '',
			media_kind TEXT NOT NULL,
			media_path TEXT NOT NULL DEFAULT ''
		)`,
		sbBindingsDDL,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	for k, v := range defaultSettings {
		if _, err := db.Exec(`INSERT OR IGNORE INTO settings(key,value) VALUES(?,?)`, k, v); err != nil {
			return err
		}
	}
	if _, err := db.Exec(`INSERT INTO collections(id,label,canvas_w,canvas_h) VALUES('main','Main',1920,1080)`); err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT INTO overlays(id,collection_id,label,canvas_w,canvas_h,sort) VALUES('main','main','Main',1920,1080,0)`); err != nil {
		return err
	}
	return nil
}

func (s *Server) setting(key string) string {
	var v string
	if err := s.db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v); err != nil {
		return defaultSettings[key]
	}
	return v
}

func (s *Server) setSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

func (s *Server) activeCollection() string {
	id := s.setting("active_collection")
	if id == "" {
		return "main"
	}
	return id
}

// Canvas of the active collection's first overlay. That overlay is /overlay/.
// Settings keys stay a copy so 720p and Match OBS keep one write path.
func (s *Server) canvasSize() (int, int) {
	if o, ok := s.firstOverlay(); ok && o.CanvasW > 0 && o.CanvasH > 0 {
		return o.CanvasW, o.CanvasH
	}
	return 1920, 1080
}

func (s *Server) setCanvas(w, h int) {
	s.setCanvasOverlay("", w, h)
}

func (s *Server) setCanvasOverlay(id string, w, h int) {
	if w <= 0 {
		w = 1920
	}
	if h <= 0 {
		h = 1080
	}
	o, ok, _, _, _ := s.overlayForWrite(id)
	if !ok {
		return
	}
	_, _ = s.db.Exec(`UPDATE overlays SET canvas_w=?, canvas_h=? WHERE id=?`, w, h, o.ID)
	first, fok := s.firstOverlay()
	if fok && first.ID == o.ID {
		_, _ = s.db.Exec(`UPDATE collections SET canvas_w=?, canvas_h=? WHERE id=?`, w, h, s.activeCollection())
		_ = s.setSetting("canvas_w", strconv.Itoa(w))
		_ = s.setSetting("canvas_h", strconv.Itoa(h))
	}
}

const slotCols = `id,label,media_kind,media_path,text_template,playback,duration_ms,volume,css_class,theme,look,youtube`

func (s *Server) loadSlots() ([]Slot, error) {
	o, ok := s.firstOverlay()
	if !ok {
		return []Slot{}, nil
	}
	return s.loadPlacements(o.ID)
}

func scanSlot(rows interface {
	Scan(dest ...any) error
}) (Slot, error) {
	var sl Slot
	var dur sql.NullInt64
	var css sql.NullString
	var look string
	err := rows.Scan(&sl.ID, &sl.Label, &sl.MediaKind, &sl.MediaPath, &sl.TextTemplate, &sl.Playback, &dur, &sl.Volume, &css, &sl.Theme, &look, &sl.YouTube)
	if err != nil {
		return sl, err
	}
	if dur.Valid {
		d := int(dur.Int64)
		sl.DurationMS = &d
	}
	sl.Enabled = true
	if css.Valid {
		sl.CSSClass = css.String
	}
	if sl.Theme == "" {
		sl.Theme = "plain"
		if sl.MediaKind == "wash" {
			sl.Theme = "drift"
		}
	}
	sl.Look = decodeLook(look)
	if sl.MediaKind == "smoke" {
		sl.Look = smokeLook(sl.Look)
	}
	if sl.MediaKind == "hearts" {
		sl.Look = heartsRead(sl.Look)
	}
	if sl.MediaKind == "spin" {
		sl.Look = spinLook(sl.Look)
	}
	return sl, nil
}

func (s *Server) slotContent(id string) (Slot, bool) {
	row := s.db.QueryRow(`SELECT `+slotCols+` FROM slots WHERE collection_id=? AND id=?`, s.activeCollection(), id)
	sl, err := scanSlot(row)
	if err != nil {
		return Slot{}, false
	}
	return sl, true
}

// getSlot is the slot plus its box on the first overlay, when it has one.
func (s *Server) getSlot(id string) (Slot, bool) {
	sl, ok := s.slotContent(id)
	if !ok {
		return Slot{}, false
	}
	if o, ok := s.firstOverlay(); ok {
		if p, ok := s.getPlacement(o.ID, id); ok {
			applyPlace(&sl, p)
		}
	}
	return sl, true
}

func (s *Server) upsertSlot(sl Slot) error {
	var dur any
	if sl.DurationMS != nil {
		dur = *sl.DurationMS
	}
	_, err := s.db.Exec(`INSERT INTO slots(collection_id,id,label,media_kind,media_path,text_template,playback,duration_ms,volume,css_class,theme,look,youtube)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(collection_id, id) DO UPDATE SET label=excluded.label,
		media_kind=excluded.media_kind,media_path=excluded.media_path,text_template=excluded.text_template,playback=excluded.playback,
		duration_ms=excluded.duration_ms,volume=excluded.volume,css_class=excluded.css_class,
		theme=excluded.theme,look=excluded.look,youtube=excluded.youtube`,
		s.activeCollection(), sl.ID, sl.Label, sl.MediaKind, sl.MediaPath, sl.TextTemplate, sl.Playback, dur, sl.Volume, sl.CSSClass, sl.Theme, encodeLook(sl.Look), sl.YouTube)
	if err != nil {
		return err
	}
	o, ok, _, _, _ := s.overlayForWrite(sl.OverlayID)
	if !ok {
		return fmt.Errorf("no overlay")
	}
	return s.upsertPlacement(o.ID, sl)
}

func (s *Server) logEvent(action, slotID, detail, result string) {
	_, _ = s.db.Exec(`INSERT INTO event_log(ts,action,slot_id,detail,result) VALUES(?,?,?,?,?)`, time.Now().UTC().Format(time.RFC3339Nano), action, nullStr(slotID), detail, result)
	_, _ = s.db.Exec(`DELETE FROM event_log WHERE id NOT IN (SELECT id FROM event_log ORDER BY id DESC LIMIT 500)`)
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (s *Server) recentEvents(n int) []Event {
	rows, err := s.db.Query(`SELECT id,ts,action,slot_id,detail,result FROM event_log ORDER BY id DESC LIMIT ?`, n)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		var sid sql.NullString
		if rows.Scan(&e.ID, &e.TS, &e.Action, &sid, &e.Detail, &e.Result) == nil {
			if sid.Valid {
				e.SlotID = sid.String
			}
			out = append(out, e)
		}
	}
	if out == nil {
		out = []Event{}
	}
	return out
}

func (s *Server) restoreVisible() {
	rows, err := s.db.Query(`SELECT slot_id,seq,text,media_kind,media_path FROM visible`)
	if err != nil {
		return
	}
	defer rows.Close()
	s.mu.Lock()
	defer s.mu.Unlock()
	for rows.Next() {
		var id, text, kind, path string
		var seq int
		if rows.Scan(&id, &seq, &text, &kind, &path) != nil {
			continue
		}
		lv := liveSlot{Seq: seq, Text: text, MediaKind: kind, MediaPath: path}
		if sl, ok := s.getSlot(id); ok {
			lv.Look = sl.Look.norm()
			lv.Theme = sl.Theme
			lv.Playback = sl.Playback
			lv.Volume = sl.Volume
			if sl.MediaKind == "emote" {
				lv.Emotes = s.resolveEmotes(sl.Look)
			}
		}
		if kind == "group" && text != "" {
			var mar []showMember
			if json.Unmarshal([]byte(text), &mar) == nil {
				lv.Members = mar
				lv.Text = ""
			}
		}
		s.live[id] = lv
		if seq > s.seq[id] {
			s.seq[id] = seq
		}
	}
}

func mediaKindFromExt(name string) (string, bool) {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp":
		return "image", true
	case ".gif":
		return "gif", true
	case ".mp4", ".webm":
		return "video", true
	case ".mp3", ".wav", ".ogg":
		return "audio", true
	default:
		return "", false
	}
}
