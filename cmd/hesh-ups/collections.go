package main

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Collection is one saved popup layout. Only the active one is edited, fired, and drawn.
type Collection struct {
	ID                 string `json:"id"`
	Label              string `json:"label"`
	CanvasW            int    `json:"canvas_w"`
	CanvasH            int    `json:"canvas_h"`
	OBSSceneCollection string `json:"obs_scene_collection"`
}

func (s *Server) listCollections() ([]Collection, error) {
	rows, err := s.db.Query(`SELECT id, label, canvas_w, canvas_h, obs_scene_collection FROM collections ORDER BY label COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Collection
	for rows.Next() {
		var c Collection
		if err := rows.Scan(&c.ID, &c.Label, &c.CanvasW, &c.CanvasH, &c.OBSSceneCollection); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if out == nil {
		out = []Collection{}
	}
	return out, rows.Err()
}

func (s *Server) getCollection(id string) (Collection, bool) {
	var c Collection
	err := s.db.QueryRow(`SELECT id, label, canvas_w, canvas_h, obs_scene_collection FROM collections WHERE id=?`, id).Scan(&c.ID, &c.Label, &c.CanvasW, &c.CanvasH, &c.OBSSceneCollection)
	if err != nil {
		return Collection{}, false
	}
	return c, true
}

// rejectStaleCollection stops a save from the collection that was on the screen
// from landing after a switch. Empty means an older client; those writes still apply.
func (s *Server) rejectStaleCollection(w http.ResponseWriter, id string) bool {
	if id == "" || id == s.activeCollection() {
		return false
	}
	writeErr(w, 409, "collection_changed", "collection changed")
	return true
}

// ensureActiveCollection points a dangling active id at a real collection.
// Stickies for the missing id are dropped so they cannot come back on the wrong set.
func (s *Server) ensureActiveCollection() {
	if _, ok := s.getCollection(s.activeCollection()); ok {
		return
	}
	cols, err := s.listCollections()
	if err != nil || len(cols) == 0 {
		return
	}
	_, _ = s.db.Exec(`DELETE FROM visible`)
	_ = s.setSetting("active_collection", cols[0].ID)
	s.setCanvas(cols[0].CanvasW, cols[0].CanvasH)
}

func (s *Server) labelTaken(label, exceptID string) bool {
	var id string
	err := s.db.QueryRow(`SELECT id FROM collections WHERE id<>? AND lower(label)=lower(?)`, exceptID, strings.TrimSpace(label)).Scan(&id)
	return err == nil
}

// nextCollection is the following row in the same order as the list, wrapping.
func (s *Server) nextCollection(id string) (Collection, bool) {
	cols, err := s.listCollections()
	if err != nil || len(cols) < 2 {
		return Collection{}, false
	}
	for i, c := range cols {
		if c.ID == id {
			return cols[(i+1)%len(cols)], true
		}
	}
	return cols[0], true
}

func (s *Server) collectionTaken(id string) bool {
	var n int
	return s.db.QueryRow(`SELECT 1 FROM collections WHERE id=?`, id).Scan(&n) == nil
}

// freshCollectionID slugs the label. A taken id becomes "Label 2", then "Label 3".
func (s *Server) freshCollectionID(label string) (id, out string) {
	label = strings.TrimSpace(label)
	id = slotSlug(label)
	if id == "" {
		return "", ""
	}
	out = label
	for n := 2; s.collectionTaken(id); n++ {
		out = fmt.Sprintf("%s %d", label, n)
		id = slotSlug(out)
		if id == "" || n > 1000 {
			return "", ""
		}
	}
	return id, out
}

func (s *Server) createCollection(label string) (Collection, int, string, string) {
	id, out := s.freshCollectionID(label)
	if id == "" {
		return Collection{}, 400, "invalid_collection", "invalid collection"
	}
	w, h := s.canvasSize()
	oid := s.freshOverlayID("Main")
	if oid == "" {
		return Collection{}, 500, "error", "no overlay id"
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO collections(id,label,canvas_w,canvas_h) VALUES(?,?,?,?)`, id, out, w, h); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	if _, err := tx.Exec(`INSERT INTO overlays(id,collection_id,label,canvas_w,canvas_h,sort) VALUES(?,?,?,?,?,0)`, oid, id, "Main", w, h); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	if err := tx.Commit(); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	return Collection{ID: id, Label: out, CanvasW: w, CanvasH: h}, 200, "", ""
}

func (s *Server) renameCollection(id, label string) (Collection, int, string, string) {
	c, ok := s.getCollection(id)
	if !ok {
		return Collection{}, 404, "unknown_collection", "unknown collection"
	}
	label = strings.TrimSpace(label)
	if label == "" {
		return Collection{}, 400, "invalid_collection", "invalid collection"
	}
	if s.labelTaken(label, id) {
		return Collection{}, 400, "invalid_collection", "name taken"
	}
	if _, err := s.db.Exec(`UPDATE collections SET label=? WHERE id=?`, label, id); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	c.Label = label
	return c, 200, "", ""
}

func (s *Server) duplicateCollection(id string) (Collection, int, string, string) {
	src, ok := s.getCollection(id)
	if !ok {
		return Collection{}, 404, "unknown_collection", "unknown collection"
	}
	nid, label := s.freshCollectionID(src.Label + " copy")
	if nid == "" {
		return Collection{}, 400, "invalid_collection", "invalid collection"
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO collections(id,label,canvas_w,canvas_h,obs_scene_collection) VALUES(?,?,?,?,?)`, nid, label, src.CanvasW, src.CanvasH, src.OBSSceneCollection); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	if _, err := tx.Exec(`INSERT INTO slots(collection_id,`+slotCols+`) SELECT ?,`+slotCols+` FROM slots WHERE collection_id=?`, nid, id); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	if _, err := tx.Exec(`INSERT INTO sb_bindings(collection_id,slot_id,source,type,action,reward_title)
		SELECT ?,slot_id,source,type,action,reward_title FROM sb_bindings WHERE collection_id=?`, nid, id); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	if err := s.copyOverlays(tx, id, nid); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	if err := tx.Commit(); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	return Collection{ID: nid, Label: label, CanvasW: src.CanvasW, CanvasH: src.CanvasH, OBSSceneCollection: src.OBSSceneCollection}, 200, "", ""
}

func (s *Server) setOBSSceneCollection(id, name string) (Collection, int, string, string) {
	c, ok := s.getCollection(id)
	if !ok {
		return Collection{}, 404, "unknown_collection", "unknown collection"
	}
	name = strings.TrimSpace(name)
	if _, err := s.db.Exec(`UPDATE collections SET obs_scene_collection=? WHERE id=?`, name, id); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	c.OBSSceneCollection = name
	return c, 200, "", ""
}

// activateCollection stops whatever is on air, then the overlay and trigger URLs follow this set.
// Already active is a no-op so a repeat pick does not clear the stream.
func (s *Server) activateCollection(id string) (int, string, string) {
	c, ok := s.getCollection(id)
	if !ok {
		return 404, "unknown_collection", "unknown collection"
	}
	s.mu.Lock()
	if s.activeCollection() == id {
		s.mu.Unlock()
		return 200, "", ""
	}
	// Hold the lock across the flip so an in-flight fire cannot publish
	// into the collection we just left.
	s.resetLive()
	err := s.setSetting("active_collection", id)
	s.mu.Unlock()
	if err != nil {
		return 500, "error", err.Error()
	}
	s.finishStopAll()
	s.setCanvas(c.CanvasW, c.CanvasH)
	s.broadcastConfig()
	if s.sb != nil {
		s.sb.resubscribe()
	}
	return 200, "", ""
}

func (s *Server) deleteCollection(id string) (int, string, string) {
	if _, ok := s.getCollection(id); !ok {
		return 404, "unknown_collection", "unknown collection"
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM collections`).Scan(&n); err != nil {
		return 500, "error", err.Error()
	}
	if n <= 1 {
		return 400, "invalid_collection", "last collection"
	}
	if s.activeCollection() == id {
		next, ok := s.nextCollection(id)
		if !ok {
			return 400, "invalid_collection", "last collection"
		}
		if code, key, msg := s.activateCollection(next.ID); code != 200 {
			return code, key, msg
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 500, "error", err.Error()
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM placements WHERE collection_id=?`, id); err != nil {
		return 500, "error", err.Error()
	}
	if _, err := tx.Exec(`DELETE FROM overlays WHERE collection_id=?`, id); err != nil {
		return 500, "error", err.Error()
	}
	if _, err := tx.Exec(`DELETE FROM slots WHERE collection_id=?`, id); err != nil {
		return 500, "error", err.Error()
	}
	if _, err := tx.Exec(`DELETE FROM sb_bindings WHERE collection_id=?`, id); err != nil {
		return 500, "error", err.Error()
	}
	if _, err := tx.Exec(`DELETE FROM collections WHERE id=?`, id); err != nil {
		return 500, "error", err.Error()
	}
	if err := tx.Commit(); err != nil {
		return 500, "error", err.Error()
	}
	return 200, "", ""
}

func (s *Server) handleCollections(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Label string `json:"label"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid_collection", "invalid json")
		return
	}
	c, code, key, msg := s.createCollection(body.Label)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, c)
}

func (s *Server) handlePutCollection(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Label              *string `json:"label"`
		OBSSceneCollection *string `json:"obs_scene_collection"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid_collection", "invalid json")
		return
	}
	if body.Label == nil && body.OBSSceneCollection == nil {
		writeErr(w, 400, "invalid_collection", "invalid collection")
		return
	}
	id := r.PathValue("id")
	var c Collection
	var code int
	var key, msg string
	if body.Label != nil {
		c, code, key, msg = s.renameCollection(id, *body.Label)
		if code != 200 {
			writeErr(w, code, key, msg)
			return
		}
	}
	if body.OBSSceneCollection != nil {
		c, code, key, msg = s.setOBSSceneCollection(id, *body.OBSSceneCollection)
		if code != 200 {
			writeErr(w, code, key, msg)
			return
		}
	}
	writeJSON(w, 200, c)
}

func (s *Server) handleDuplicateCollection(w http.ResponseWriter, r *http.Request) {
	c, code, key, msg := s.duplicateCollection(r.PathValue("id"))
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, c)
}

func (s *Server) handleActivateCollection(w http.ResponseWriter, r *http.Request) {
	code, key, msg := s.activateCollection(r.PathValue("id"))
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	c, _ := s.getCollection(r.PathValue("id"))
	writeJSON(w, 200, c)
}

func (s *Server) handleDeleteCollection(w http.ResponseWriter, r *http.Request) {
	code, key, msg := s.deleteCollection(r.PathValue("id"))
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// A collection file is a zip: collection.json plus media/<file> for paths those slots use.
const packFileMax = 32 << 20

type colPack struct {
	Label              string     `json:"label"`
	CanvasW            int        `json:"canvas_w"`
	CanvasH            int        `json:"canvas_h"`
	OBSSceneCollection string     `json:"obs_scene_collection"`
	Slots              []packSlot `json:"slots"`
	Overlays           []packOv   `json:"overlays"`
	Bindings           []packBind `json:"bindings,omitempty"`
}

type packBind struct {
	SlotID      string `json:"slot_id"`
	Source      string `json:"source"`
	Type        string `json:"type"`
	Action      string `json:"action"`
	RewardTitle string `json:"reward_title"`
}

type packSlot struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	MediaKind    string `json:"media_kind"`
	MediaPath    string `json:"media_path"`
	TextTemplate string `json:"text_template"`
	Playback     string `json:"playback"`
	DurationMS   *int   `json:"duration_ms"`
	Volume       int    `json:"volume"`
	CSSClass     string `json:"css_class"`
	Theme        string `json:"theme"`
	Look         string `json:"look"`
	YouTube      string `json:"youtube"`
}

type packOv struct {
	Label      string      `json:"label"`
	CanvasW    int         `json:"canvas_w"`
	CanvasH    int         `json:"canvas_h"`
	Sort       int         `json:"sort"`
	Placements []packPlace `json:"placements"`
}

type packPlace struct {
	SlotID   string `json:"slot_id"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	W        int    `json:"w"`
	H        int    `json:"h"`
	Z        int    `json:"z"`
	Enabled  bool   `json:"enabled"`
	ParentID string `json:"parent_id"`
	Locked   bool   `json:"locked"`
}

func (s *Server) exportCollection(id string) ([]byte, string, int, string, string) {
	src, ok := s.getCollection(id)
	if !ok {
		return nil, "", 404, "unknown_collection", "unknown collection"
	}
	pack := colPack{
		Label: src.Label, CanvasW: src.CanvasW, CanvasH: src.CanvasH,
		OBSSceneCollection: src.OBSSceneCollection,
		Slots:              []packSlot{}, Overlays: []packOv{},
	}
	rows, err := s.db.Query(`SELECT `+slotCols+` FROM slots WHERE collection_id=? ORDER BY id`, id)
	if err != nil {
		return nil, "", 500, "error", err.Error()
	}
	for rows.Next() {
		var sl packSlot
		var dur sql.NullInt64
		var css sql.NullString
		if err := rows.Scan(&sl.ID, &sl.Label, &sl.MediaKind, &sl.MediaPath, &sl.TextTemplate, &sl.Playback, &dur, &sl.Volume, &css, &sl.Theme, &sl.Look, &sl.YouTube); err != nil {
			rows.Close()
			return nil, "", 500, "error", err.Error()
		}
		if dur.Valid {
			d := int(dur.Int64)
			sl.DurationMS = &d
		}
		if css.Valid {
			sl.CSSClass = css.String
		}
		pack.Slots = append(pack.Slots, sl)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, "", 500, "error", err.Error()
	}
	rows.Close()
	ovRows, err := s.db.Query(`SELECT id, label, canvas_w, canvas_h, sort FROM overlays WHERE collection_id=? ORDER BY sort, id`, id)
	if err != nil {
		return nil, "", 500, "error", err.Error()
	}
	type ovRow struct {
		id, label  string
		w, h, sort int
	}
	var ovs []ovRow
	for ovRows.Next() {
		var r ovRow
		if err := ovRows.Scan(&r.id, &r.label, &r.w, &r.h, &r.sort); err != nil {
			ovRows.Close()
			return nil, "", 500, "error", err.Error()
		}
		ovs = append(ovs, r)
	}
	ovRows.Close()
	if err := ovRows.Err(); err != nil {
		return nil, "", 500, "error", err.Error()
	}
	for _, o := range ovs {
		pov := packOv{Label: o.label, CanvasW: o.w, CanvasH: o.h, Sort: o.sort, Placements: []packPlace{}}
		pRows, err := s.db.Query(`SELECT slot_id, x, y, w, h, z, enabled, parent_id, locked FROM placements WHERE collection_id=? AND overlay_id=? ORDER BY z, slot_id`, id, o.id)
		if err != nil {
			return nil, "", 500, "error", err.Error()
		}
		for pRows.Next() {
			var p packPlace
			var en, lock int
			if err := pRows.Scan(&p.SlotID, &p.X, &p.Y, &p.W, &p.H, &p.Z, &en, &p.ParentID, &lock); err != nil {
				pRows.Close()
				return nil, "", 500, "error", err.Error()
			}
			p.Enabled = en != 0
			p.Locked = lock != 0
			pov.Placements = append(pov.Placements, p)
		}
		pRows.Close()
		if err := pRows.Err(); err != nil {
			return nil, "", 500, "error", err.Error()
		}
		pack.Overlays = append(pack.Overlays, pov)
	}
	pack.Bindings, err = s.loadPackBindings(id)
	if err != nil {
		return nil, "", 500, "error", err.Error()
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	raw, err := json.Marshal(pack)
	if err != nil {
		return nil, "", 500, "error", err.Error()
	}
	jf, err := zw.Create("collection.json")
	if err != nil {
		return nil, "", 500, "error", err.Error()
	}
	if _, err := jf.Write(raw); err != nil {
		return nil, "", 500, "error", err.Error()
	}
	seen := map[string]bool{}
	for _, sl := range pack.Slots {
		name := sl.MediaPath
		if name == "" || seen[name] || !safeName.MatchString(name) {
			continue
		}
		seen[name] = true
		body, err := os.ReadFile(filepath.Join(s.mediaDir, name))
		if err != nil {
			continue
		}
		mf, err := zw.Create("media/" + name)
		if err != nil {
			return nil, "", 500, "error", err.Error()
		}
		if _, err := mf.Write(body); err != nil {
			return nil, "", 500, "error", err.Error()
		}
	}
	if err := zw.Close(); err != nil {
		return nil, "", 500, "error", err.Error()
	}
	file := slotSlug(src.Label)
	if file == "" {
		file = "collection"
	}
	return buf.Bytes(), file + ".hesh", 200, "", ""
}

func (s *Server) handleExportCollection(w http.ResponseWriter, r *http.Request) {
	b, name, code, key, msg := s.exportCollection(r.PathValue("id"))
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.WriteHeader(200)
	_, _ = w.Write(b)
}

func (s *Server) handleImportCollection(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 256<<20)
	b, err := io.ReadAll(r.Body)
	if err != nil {
		writeErr(w, 400, "invalid_collection", "invalid collection")
		return
	}
	c, code, key, msg := s.importCollection(b)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, c)
}

func (s *Server) importCollection(b []byte) (Collection, int, string, string) {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil || len(zr.File) == 0 || len(zr.File) > 2000 {
		return Collection{}, 400, "invalid_collection", "invalid collection"
	}
	var raw []byte
	var unpacked int
	media := map[string][]byte{}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := path.Clean(f.Name)
		if name == "collection.json" {
			raw, err = readPackEntry(f)
			if err != nil || unpacked+len(raw) > 256<<20 {
				return Collection{}, 400, "invalid_collection", "invalid collection"
			}
			unpacked += len(raw)
			continue
		}
		if !strings.HasPrefix(name, "media/") {
			continue
		}
		base := path.Base(name)
		if base != strings.TrimPrefix(name, "media/") || !safeName.MatchString(base) {
			return Collection{}, 400, "invalid_collection", "invalid collection"
		}
		if _, ok := media[base]; ok {
			return Collection{}, 400, "invalid_collection", "invalid collection"
		}
		body, err := readPackEntry(f)
		if err != nil || unpacked+len(body) > 256<<20 {
			return Collection{}, 400, "invalid_collection", "invalid collection"
		}
		unpacked += len(body)
		media[base] = body
	}
	if len(raw) == 0 {
		return Collection{}, 400, "invalid_collection", "invalid collection"
	}
	var pack colPack
	if json.Unmarshal(raw, &pack) != nil || strings.TrimSpace(pack.Label) == "" || len(pack.Overlays) == 0 {
		return Collection{}, 400, "invalid_collection", "invalid collection"
	}
	ids := map[string]bool{}
	for _, sl := range pack.Slots {
		if sl.ID == "" || sl.Label == "" || sl.MediaKind == "" || ids[sl.ID] {
			return Collection{}, 400, "invalid_collection", "invalid collection"
		}
		if sl.MediaPath != "" && !safeName.MatchString(sl.MediaPath) {
			return Collection{}, 400, "invalid_collection", "invalid collection"
		}
		ids[sl.ID] = true
	}
	for _, o := range pack.Overlays {
		if strings.TrimSpace(o.Label) == "" {
			return Collection{}, 400, "invalid_collection", "invalid collection"
		}
		onOverlay := map[string]bool{}
		for _, p := range o.Placements {
			if !ids[p.SlotID] || onOverlay[p.SlotID] || (p.ParentID != "" && !ids[p.ParentID]) {
				return Collection{}, 400, "invalid_collection", "invalid collection"
			}
			onOverlay[p.SlotID] = true
		}
	}
	for _, b := range pack.Bindings {
		if !ids[b.SlotID] || b.Source == "" || b.Type == "" || (b.Action != "fire" && b.Action != "stop") {
			return Collection{}, 400, "invalid_collection", "invalid collection"
		}
	}
	label := strings.TrimSpace(pack.Label)
	var nid, out string
	if s.labelTaken(label, "") {
		nid, out = s.freshCollectionID(label + " copy")
	} else {
		nid, out = s.freshCollectionID(label)
	}
	if nid == "" {
		return Collection{}, 400, "invalid_collection", "invalid collection"
	}
	if pack.CanvasW <= 0 {
		pack.CanvasW = 1920
	}
	if pack.CanvasH <= 0 {
		pack.CanvasH = 1080
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO collections(id,label,canvas_w,canvas_h,obs_scene_collection) VALUES(?,?,?,?,?)`, nid, out, pack.CanvasW, pack.CanvasH, pack.OBSSceneCollection); err != nil {
		return Collection{}, 500, "error", err.Error()
	}
	for _, sl := range pack.Slots {
		theme := sl.Theme
		if theme == "" {
			theme = "plain"
			if sl.MediaKind == "wash" {
				theme = "drift"
			}
		}
		playback := sl.Playback
		if playback == "" {
			playback = "once"
		}
		if sl.MediaKind == "wash" {
			playback = "loop"
		}
		var dur any
		if sl.DurationMS != nil {
			dur = *sl.DurationMS
		}
		if _, err := tx.Exec(`INSERT INTO slots(collection_id,id,label,media_kind,media_path,text_template,playback,duration_ms,volume,css_class,theme,look,youtube)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			nid, sl.ID, sl.Label, sl.MediaKind, sl.MediaPath, sl.TextTemplate, playback, dur, sl.Volume, sl.CSSClass, theme, sl.Look, sl.YouTube); err != nil {
			return Collection{}, 500, "error", err.Error()
		}
	}
	used := map[string]bool{}
	for _, o := range pack.Overlays {
		base := slotSlug(o.Label)
		if base == "" || base == "stop_all" {
			base = "overlay"
		}
		oid := base
		for n := 2; s.overlayTaken(oid) || used[oid] || oid == "stop_all"; n++ {
			oid = base + "-" + strconv.Itoa(n)
			if n > 1000 {
				return Collection{}, 400, "invalid_collection", "invalid collection"
			}
		}
		used[oid] = true
		w, h := o.CanvasW, o.CanvasH
		if w <= 0 {
			w = pack.CanvasW
		}
		if h <= 0 {
			h = pack.CanvasH
		}
		if _, err := tx.Exec(`INSERT INTO overlays(id,collection_id,label,canvas_w,canvas_h,sort) VALUES(?,?,?,?,?,?)`, oid, nid, strings.TrimSpace(o.Label), w, h, o.Sort); err != nil {
			return Collection{}, 500, "error", err.Error()
		}
		for _, p := range o.Placements {
			en, lock := 0, 0
			if p.Enabled {
				en = 1
			}
			if p.Locked {
				lock = 1
			}
			if _, err := tx.Exec(`INSERT INTO placements(collection_id,overlay_id,slot_id,x,y,w,h,z,enabled,parent_id,locked) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
				nid, oid, p.SlotID, p.X, p.Y, p.W, p.H, p.Z, en, p.ParentID, lock); err != nil {
				return Collection{}, 500, "error", err.Error()
			}
		}
	}
	for _, b := range pack.Bindings {
		if _, err := tx.Exec(`INSERT INTO sb_bindings(collection_id,slot_id,source,type,action,reward_title) VALUES(?,?,?,?,?,?)`,
			nid, b.SlotID, b.Source, b.Type, b.Action, b.RewardTitle); err != nil {
			return Collection{}, 500, "error", err.Error()
		}
	}
	var created []string
	for _, sl := range pack.Slots {
		if sl.MediaPath == "" {
			continue
		}
		body, ok := media[sl.MediaPath]
		if !ok {
			continue
		}
		dst := filepath.Join(s.mediaDir, sl.MediaPath)
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		if err := os.MkdirAll(s.mediaDir, 0o755); err != nil {
			removeFiles(created)
			return Collection{}, 500, "error", err.Error()
		}
		if err := os.WriteFile(dst, body, 0o644); err != nil {
			removeFiles(created)
			return Collection{}, 500, "error", err.Error()
		}
		created = append(created, dst)
	}
	if err := tx.Commit(); err != nil {
		removeFiles(created)
		return Collection{}, 500, "error", err.Error()
	}
	return Collection{ID: nid, Label: out, CanvasW: pack.CanvasW, CanvasH: pack.CanvasH, OBSSceneCollection: pack.OBSSceneCollection}, 200, "", ""
}

func readPackEntry(f *zip.File) ([]byte, error) {
	if f.UncompressedSize64 > packFileMax {
		return nil, fmt.Errorf("too large")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, packFileMax+1))
	if err != nil || int64(len(b)) > packFileMax {
		return nil, fmt.Errorf("too large")
	}
	return b, nil
}

func removeFiles(paths []string) {
	for _, p := range paths {
		_ = os.Remove(p)
	}
}
