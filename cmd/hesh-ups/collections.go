package main

import (
	"encoding/json"
	"fmt"
	"net/http"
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
