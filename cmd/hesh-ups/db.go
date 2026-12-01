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
	"schema_version":     "5",
	"active_collection":  "main",
	"bind":               "127.0.0.1",
	"port":               "18745",
	"token":              "",
	"canvas_w":           "1920",
	"canvas_h":           "1080",
	"obs_host":           "127.0.0.1",
	"obs_port":           "4455",
	"obs_password":       "",
	"obs_browser_source": "hesh-ups",
	"obs_attach_scenes":  "",
	"obs_stack":          "front",
	"composer_grid":      "thirds,center,safe",
	"composer_snap":      "1",
	"autostart":          "0",
	"open_composer":      "1",
	"open_triggers":      "0",
	"open_overlay":       "0",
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
	if n > 5 {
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
	return nil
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
			canvas_h INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS slots (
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

// Canvas lives on the active collection. Settings keys stay a copy so 720p and Match OBS keep one write path.
func (s *Server) canvasSize() (int, int) {
	var w, h int
	err := s.db.QueryRow(`SELECT canvas_w, canvas_h FROM collections WHERE id=?`, s.activeCollection()).Scan(&w, &h)
	if err != nil || w <= 0 || h <= 0 {
		return 1920, 1080
	}
	return w, h
}

func (s *Server) setCanvas(w, h int) {
	if w <= 0 {
		w = 1920
	}
	if h <= 0 {
		h = 1080
	}
	_, _ = s.db.Exec(`UPDATE collections SET canvas_w=?, canvas_h=? WHERE id=?`, w, h, s.activeCollection())
	_ = s.setSetting("canvas_w", strconv.Itoa(w))
	_ = s.setSetting("canvas_h", strconv.Itoa(h))
}

const slotCols = `id,label,x,y,w,h,z,media_kind,media_path,text_template,playback,duration_ms,volume,enabled,css_class,parent_id,theme,look,youtube`

func (s *Server) loadSlots() ([]Slot, error) {
	rows, err := s.db.Query(`SELECT `+slotCols+` FROM slots WHERE collection_id=?`, s.activeCollection())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Slot
	for rows.Next() {
		sl, err := scanSlot(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sl)
	}
	if out == nil {
		out = []Slot{}
	}
	return out, rows.Err()
}

func scanSlot(rows interface {
	Scan(dest ...any) error
}) (Slot, error) {
	var sl Slot
	var dur sql.NullInt64
	var css sql.NullString
	var look string
	var en int
	err := rows.Scan(&sl.ID, &sl.Label, &sl.X, &sl.Y, &sl.W, &sl.H, &sl.Z, &sl.MediaKind, &sl.MediaPath, &sl.TextTemplate, &sl.Playback, &dur, &sl.Volume, &en, &css, &sl.ParentID, &sl.Theme, &look, &sl.YouTube)
	if err != nil {
		return sl, err
	}
	if dur.Valid {
		d := int(dur.Int64)
		sl.DurationMS = &d
	}
	sl.Enabled = en != 0
	if css.Valid {
		sl.CSSClass = css.String
	}
	if sl.Theme == "" {
		sl.Theme = "plain"
	}
	sl.Look = decodeLook(look)
	return sl, nil
}

func (s *Server) getSlot(id string) (Slot, bool) {
	row := s.db.QueryRow(`SELECT `+slotCols+` FROM slots WHERE collection_id=? AND id=?`, s.activeCollection(), id)
	sl, err := scanSlot(row)
	if err != nil {
		return Slot{}, false
	}
	return sl, true
}

func (s *Server) upsertSlot(sl Slot) error {
	var dur any
	if sl.DurationMS != nil {
		dur = *sl.DurationMS
	}
	en := 0
	if sl.Enabled {
		en = 1
	}
	_, err := s.db.Exec(`INSERT INTO slots(collection_id,id,label,x,y,w,h,z,media_kind,media_path,text_template,playback,duration_ms,volume,enabled,css_class,parent_id,theme,look,youtube)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(collection_id, id) DO UPDATE SET label=excluded.label,x=excluded.x,y=excluded.y,w=excluded.w,h=excluded.h,z=excluded.z,
		media_kind=excluded.media_kind,media_path=excluded.media_path,text_template=excluded.text_template,playback=excluded.playback,
		duration_ms=excluded.duration_ms,volume=excluded.volume,enabled=excluded.enabled,css_class=excluded.css_class,
		parent_id=excluded.parent_id,theme=excluded.theme,look=excluded.look,youtube=excluded.youtube`,
		s.activeCollection(), sl.ID, sl.Label, sl.X, sl.Y, sl.W, sl.H, sl.Z, sl.MediaKind, sl.MediaPath, sl.TextTemplate, sl.Playback, dur, sl.Volume, en, sl.CSSClass, sl.ParentID, sl.Theme, encodeLook(sl.Look), sl.YouTube)
	return err
}

func (s *Server) childSlots(parentID string) []Slot {
	rows, err := s.db.Query(`SELECT `+slotCols+` FROM slots WHERE collection_id=? AND parent_id=? ORDER BY z ASC`, s.activeCollection(), parentID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []Slot
	for rows.Next() {
		sl, err := scanSlot(rows)
		if err != nil {
			continue
		}
		out = append(out, sl)
	}
	return out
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
