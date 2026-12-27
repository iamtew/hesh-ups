package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// errLocked is a placement whose box must stay put.
var errLocked = errors.New("locked")

// Overlay is one canvas and one browser-source URL inside a collection.
// The first overlay (lowest sort) is also served at /overlay/.
type Overlay struct {
	ID           string `json:"id"`
	CollectionID string `json:"collection_id,omitempty"`
	Label        string `json:"label"`
	CanvasW      int    `json:"canvas_w,omitempty"`
	CanvasH      int    `json:"canvas_h,omitempty"`
	Sort         int    `json:"-"`
	URL          string `json:"url,omitempty"`
}

// libSlot is a slot that can be added to the overlay being edited.
type libSlot struct {
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	MediaKind string   `json:"media_kind"`
	On        []string `json:"on"`
}

type place struct {
	X, Y, W, H, Z int
	Enabled       bool
	Locked        bool
	ParentID      string
	Overlay       string
}

func applyPlace(sl *Slot, p place) {
	sl.X, sl.Y, sl.W, sl.H, sl.Z = p.X, p.Y, p.W, p.H, p.Z
	sl.Enabled = p.Enabled
	sl.Locked = p.Locked
	sl.ParentID = p.ParentID
}

func (s *Server) scanOverlay(row interface{ Scan(...any) error }) (Overlay, error) {
	var o Overlay
	err := row.Scan(&o.ID, &o.CollectionID, &o.Label, &o.CanvasW, &o.CanvasH, &o.Sort)
	return o, err
}

func (s *Server) getOverlay(id string) (Overlay, bool) {
	o, err := s.scanOverlay(s.db.QueryRow(`SELECT id, collection_id, label, canvas_w, canvas_h, sort FROM overlays WHERE id=?`, id))
	if err != nil {
		return Overlay{}, false
	}
	return o, true
}

func (s *Server) firstOverlay() (Overlay, bool) {
	o, err := s.scanOverlay(s.db.QueryRow(`SELECT id, collection_id, label, canvas_w, canvas_h, sort FROM overlays WHERE collection_id=? ORDER BY sort, id LIMIT 1`, s.activeCollection()))
	if err != nil {
		return Overlay{}, false
	}
	return o, true
}

func (s *Server) listOverlays(col string) ([]Overlay, error) {
	rows, err := s.db.Query(`SELECT id, collection_id, label, canvas_w, canvas_h, sort FROM overlays WHERE collection_id=? ORDER BY sort, id`, col)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Overlay
	for rows.Next() {
		o, err := s.scanOverlay(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	if out == nil {
		out = []Overlay{}
	}
	return out, rows.Err()
}

// resolveOverlay is the overlay a composer request is editing.
// A missing or foreign id falls back to the first overlay of the active collection.
func (s *Server) resolveOverlay(id string) (Overlay, bool) {
	if id != "" {
		o, ok := s.getOverlay(id)
		if ok && o.CollectionID == s.activeCollection() {
			return o, true
		}
	}
	return s.firstOverlay()
}

// overlayForWrite rejects an id that is not in the active collection.
// An empty id means the first overlay.
func (s *Server) overlayForWrite(id string) (Overlay, bool, int, string, string) {
	if id == "" {
		o, ok := s.firstOverlay()
		if !ok {
			return Overlay{}, false, 500, "error", "no overlay"
		}
		return o, true, 200, "", ""
	}
	o, ok := s.getOverlay(id)
	if !ok || o.CollectionID != s.activeCollection() {
		return Overlay{}, false, 404, "unknown_overlay", "unknown overlay"
	}
	return o, true, 200, "", ""
}

// overlayForClient is who a WebSocket belongs to.
// An empty pin follows the active collection's first overlay (/overlay/).
// A pinned id is blank unless that overlay's collection is the one on air.
func (s *Server) overlayForClient(pin string) (Overlay, bool) {
	if pin == "" {
		return s.firstOverlay()
	}
	o, ok := s.getOverlay(pin)
	if !ok || o.CollectionID != s.activeCollection() {
		return o, false
	}
	return o, true
}

func (s *Server) overlayPath(o Overlay, firstID string) string {
	if o.ID == firstID {
		return "/overlay/"
	}
	return "/overlay/" + o.ID + "/"
}

func (s *Server) overlayTaken(id string) bool {
	var n int
	return s.db.QueryRow(`SELECT 1 FROM overlays WHERE id=?`, id).Scan(&n) == nil
}

func (s *Server) freshOverlayID(label string) string {
	base := slotSlug(label)
	if base == "" || base == "stop_all" {
		base = "overlay"
	}
	id := base
	for n := 2; s.overlayTaken(id) || id == "stop_all"; n++ {
		id = base + "-" + strconv.Itoa(n)
		if n > 1000 {
			return ""
		}
	}
	return id
}

func (s *Server) overlayLabelTaken(col, label, except string) bool {
	var id string
	err := s.db.QueryRow(`SELECT id FROM overlays WHERE collection_id=? AND id<>? AND lower(label)=lower(?)`, col, except, strings.TrimSpace(label)).Scan(&id)
	return err == nil
}

func (s *Server) createOverlay(label, copyFrom string) (Overlay, int, string, string) {
	label = strings.TrimSpace(label)
	if label == "" {
		return Overlay{}, 400, "invalid_overlay", "invalid overlay"
	}
	col := s.activeCollection()
	if s.overlayLabelTaken(col, label, "") {
		return Overlay{}, 400, "invalid_overlay", "name taken"
	}
	id := s.freshOverlayID(label)
	if id == "" {
		return Overlay{}, 400, "invalid_overlay", "invalid overlay"
	}
	w, h := s.canvasSize()
	if copyFrom != "" {
		if src, ok, _, _, _ := s.overlayForWrite(copyFrom); ok {
			w, h = src.CanvasW, src.CanvasH
		}
	}
	var sort int
	_ = s.db.QueryRow(`SELECT COALESCE(MAX(sort),0)+1 FROM overlays WHERE collection_id=?`, col).Scan(&sort)
	if _, err := s.db.Exec(`INSERT INTO overlays(id,collection_id,label,canvas_w,canvas_h,sort) VALUES(?,?,?,?,?,?)`, id, col, label, w, h, sort); err != nil {
		return Overlay{}, 500, "error", err.Error()
	}
	o := Overlay{ID: id, CollectionID: col, Label: label, CanvasW: w, CanvasH: h, Sort: sort}
	if first, ok := s.firstOverlay(); ok {
		o.URL = s.overlayPath(o, first.ID)
	}
	return o, 200, "", ""
}

func (s *Server) renameOverlay(id, label string) (Overlay, int, string, string) {
	o, ok, code, key, msg := s.overlayForWrite(id)
	if !ok {
		return Overlay{}, code, key, msg
	}
	label = strings.TrimSpace(label)
	if label == "" {
		return Overlay{}, 400, "invalid_overlay", "invalid overlay"
	}
	if s.overlayLabelTaken(o.CollectionID, label, id) {
		return Overlay{}, 400, "invalid_overlay", "name taken"
	}
	if _, err := s.db.Exec(`UPDATE overlays SET label=? WHERE id=?`, label, id); err != nil {
		return Overlay{}, 500, "error", err.Error()
	}
	o.Label = label
	if first, ok := s.firstOverlay(); ok {
		o.URL = s.overlayPath(o, first.ID)
	}
	return o, 200, "", ""
}

func (s *Server) deleteOverlay(id string) (int, string, string) {
	o, ok, code, key, msg := s.overlayForWrite(id)
	if !ok {
		return code, key, msg
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM overlays WHERE collection_id=?`, o.CollectionID).Scan(&n); err != nil {
		return 500, "error", err.Error()
	}
	if n <= 1 {
		return 400, "invalid_overlay", "last overlay"
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 500, "error", err.Error()
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT slot_id FROM placements WHERE collection_id=? AND overlay_id=?`, o.CollectionID, id)
	if err != nil {
		return 500, "error", err.Error()
	}
	var ids []string
	for rows.Next() {
		var sid string
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return 500, "error", err.Error()
		}
		ids = append(ids, sid)
	}
	rows.Close()
	if _, err := tx.Exec(`DELETE FROM placements WHERE collection_id=? AND overlay_id=?`, o.CollectionID, id); err != nil {
		return 500, "error", err.Error()
	}
	for _, sid := range ids {
		var left int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM placements WHERE collection_id=? AND slot_id=?`, o.CollectionID, sid).Scan(&left); err != nil {
			return 500, "error", err.Error()
		}
		if left == 0 {
			if _, err := tx.Exec(`DELETE FROM slots WHERE collection_id=? AND id=?`, o.CollectionID, sid); err != nil {
				return 500, "error", err.Error()
			}
		}
	}
	if _, err := tx.Exec(`DELETE FROM overlays WHERE id=?`, id); err != nil {
		return 500, "error", err.Error()
	}
	if err := tx.Commit(); err != nil {
		return 500, "error", err.Error()
	}
	return 200, "", ""
}

func (s *Server) getPlacement(overlayID, slotID string) (place, bool) {
	var p place
	var en, lock int
	err := s.db.QueryRow(`SELECT x,y,w,h,z,enabled,parent_id,locked FROM placements WHERE collection_id=? AND overlay_id=? AND slot_id=?`,
		s.activeCollection(), overlayID, slotID).Scan(&p.X, &p.Y, &p.W, &p.H, &p.Z, &en, &p.ParentID, &lock)
	if err != nil {
		return place{}, false
	}
	p.Enabled = en != 0
	p.Locked = lock != 0
	p.Overlay = overlayID
	return p, true
}

func (s *Server) upsertPlacement(overlayID string, sl Slot) error {
	if old, ok := s.getPlacement(overlayID, sl.ID); ok && old.Locked {
		if sl.X != old.X || sl.Y != old.Y || sl.W != old.W || sl.H != old.H || sl.ParentID != old.ParentID {
			return errLocked
		}
	}
	en := 0
	if sl.Enabled {
		en = 1
	}
	lock := 0
	if sl.Locked {
		lock = 1
	}
	_, err := s.db.Exec(`INSERT INTO placements(collection_id,overlay_id,slot_id,x,y,w,h,z,enabled,parent_id,locked)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(collection_id, overlay_id, slot_id) DO UPDATE SET
		x=excluded.x,y=excluded.y,w=excluded.w,h=excluded.h,z=excluded.z,enabled=excluded.enabled,parent_id=excluded.parent_id,locked=excluded.locked`,
		s.activeCollection(), overlayID, sl.ID, sl.X, sl.Y, sl.W, sl.H, sl.Z, en, sl.ParentID, lock)
	return err
}

func slotSelect(prefix string) string {
	parts := strings.Split(slotCols, ",")
	for i, p := range parts {
		parts[i] = prefix + p
	}
	return strings.Join(parts, ",")
}

func scanPlaced(sc interface{ Scan(...any) error }) (Slot, error) {
	var sl Slot
	var dur sql.NullInt64
	var css sql.NullString
	var look string
	var en, lock int
	err := sc.Scan(&sl.ID, &sl.Label, &sl.MediaKind, &sl.MediaPath, &sl.TextTemplate, &sl.Playback, &dur, &sl.Volume, &css, &sl.Theme, &look, &sl.YouTube, &sl.X, &sl.Y, &sl.W, &sl.H, &sl.Z, &en, &sl.ParentID, &lock)
	if err != nil {
		return sl, err
	}
	if dur.Valid {
		d := int(dur.Int64)
		sl.DurationMS = &d
	}
	sl.Enabled = en != 0
	sl.Locked = lock != 0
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

// loadPlacements reads boxes. An empty overlayID is every placement in the active collection.
func (s *Server) loadPlacements(overlayID string) ([]Slot, error) {
	q := `SELECT ` + slotSelect("s.") + `, p.x,p.y,p.w,p.h,p.z,p.enabled,p.parent_id,p.locked
		FROM placements p JOIN slots s ON s.collection_id=p.collection_id AND s.id=p.slot_id
		WHERE p.collection_id=?`
	args := []any{s.activeCollection()}
	if overlayID != "" {
		q += ` AND p.overlay_id=?`
		args = append(args, overlayID)
	}
	q += ` ORDER BY p.z DESC, s.id`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Slot
	for rows.Next() {
		sl, err := scanPlaced(rows)
		if err != nil {
			return nil, err
		}
		if overlayID != "" {
			sl.AlsoOn = s.overlayNames(sl.ID, overlayID)
		}
		out = append(out, sl)
	}
	if out == nil {
		out = []Slot{}
	}
	return out, rows.Err()
}

func (s *Server) overlayNames(slotID, except string) []string {
	rows, err := s.db.Query(`SELECT o.label FROM placements p JOIN overlays o ON o.id=p.overlay_id
		WHERE p.collection_id=? AND p.slot_id=? AND p.overlay_id<>? ORDER BY o.sort, o.label`, s.activeCollection(), slotID, except)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var label string
		if rows.Scan(&label) == nil && label != "" {
			out = append(out, label)
		}
	}
	return out
}

func (s *Server) library(overlayID string) []libSlot {
	rows, err := s.db.Query(`SELECT id, label, media_kind FROM slots WHERE collection_id=? AND id NOT IN (
		SELECT slot_id FROM placements WHERE collection_id=? AND overlay_id=?) ORDER BY label COLLATE NOCASE, id`,
		s.activeCollection(), s.activeCollection(), overlayID)
	if err != nil {
		return []libSlot{}
	}
	defer rows.Close()
	var out []libSlot
	for rows.Next() {
		var row libSlot
		if rows.Scan(&row.ID, &row.Label, &row.MediaKind) != nil {
			continue
		}
		row.On = s.overlayNames(row.ID, "")
		if row.On == nil {
			row.On = []string{}
		}
		out = append(out, row)
	}
	if out == nil {
		out = []libSlot{}
	}
	return out
}

func (s *Server) slotFireable(id string) bool {
	var n int
	err := s.db.QueryRow(`SELECT 1 FROM placements WHERE collection_id=? AND slot_id=? AND parent_id='' AND enabled=1 LIMIT 1`, s.activeCollection(), id).Scan(&n)
	return err == nil
}

func (s *Server) topPlacements(slotID string) []place {
	rows, err := s.db.Query(`SELECT overlay_id,x,y,w,h,z,enabled,parent_id FROM placements
		WHERE collection_id=? AND slot_id=? AND parent_id='' AND enabled=1`, s.activeCollection(), slotID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []place
	for rows.Next() {
		var p place
		var en int
		if rows.Scan(&p.Overlay, &p.X, &p.Y, &p.W, &p.H, &p.Z, &en, &p.ParentID) != nil {
			continue
		}
		p.Enabled = en != 0
		out = append(out, p)
	}
	return out
}

func (s *Server) childSlotsOn(overlayID, parentID string) []Slot {
	rows, err := s.db.Query(`SELECT `+slotSelect("s.")+`, p.x,p.y,p.w,p.h,p.z,p.enabled,p.parent_id,p.locked
		FROM placements p JOIN slots s ON s.collection_id=p.collection_id AND s.id=p.slot_id
		WHERE p.collection_id=? AND p.overlay_id=? AND p.parent_id=? ORDER BY p.z ASC, s.id`,
		s.activeCollection(), overlayID, parentID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []Slot
	for rows.Next() {
		sl, err := scanPlaced(rows)
		if err != nil {
			continue
		}
		out = append(out, sl)
	}
	return out
}

func (s *Server) membersOn(overlayID, groupID string, base []showMember) []showMember {
	var out []showMember
	for _, m := range base {
		p, ok := s.getPlacement(overlayID, m.ID)
		if !ok || !p.Enabled || p.ParentID != groupID {
			continue
		}
		m.X, m.Y, m.W, m.H, m.Z = p.X, p.Y, p.W, p.H, p.Z
		out = append(out, m)
	}
	return out
}

func (s *Server) nextZ(overlayID, parentID string) int {
	var z int
	_ = s.db.QueryRow(`SELECT COALESCE(MAX(z),0)+1 FROM placements WHERE collection_id=? AND overlay_id=? AND parent_id=?`,
		s.activeCollection(), overlayID, parentID).Scan(&z)
	if z < 1 {
		return 1
	}
	return z
}

// placeSlot adds a placement of an existing slot. A group brings its members along.
func (s *Server) placeSlot(id, overlayID, parentID string) (Slot, int, string, string) {
	o, ok, code, key, msg := s.overlayForWrite(overlayID)
	if !ok {
		return Slot{}, code, key, msg
	}
	sl, ok := s.slotContent(id)
	if !ok {
		return Slot{}, 404, "unknown_slot", "unknown slot"
	}
	if _, exists := s.getPlacement(o.ID, id); exists {
		return Slot{}, 400, "invalid_slot", "already on this overlay"
	}
	if sl.MediaKind == "group" {
		if parentID != "" {
			return Slot{}, 400, "invalid_slot", "nested group"
		}
		return s.placeGroup(o, sl)
	}
	if (sl.MediaKind == "confetti" || sl.MediaKind == "smoke" || sl.MediaKind == "hearts" || sl.MediaKind == "emote" || sl.MediaKind == "wash") && parentID != "" {
		return Slot{}, 400, "invalid_slot", "invalid parent"
	}
	sl.OverlayID = o.ID
	sl.Enabled = true
	sl.ParentID = ""
	sl.Z = s.nextZ(o.ID, "")
	if parentID != "" {
		parent, pok := s.slotContent(parentID)
		if !pok || parent.MediaKind != "group" {
			return Slot{}, 400, "invalid_slot", "invalid parent"
		}
		if _, pok = s.getPlacement(o.ID, parentID); !pok {
			return Slot{}, 400, "invalid_slot", "invalid parent"
		}
		sl.ParentID = parentID
		sl.X, sl.Y, sl.W, sl.H = 16, 16, 160, 80
		sl.Z = s.nextZ(o.ID, parentID)
	} else if sl.MediaKind == "confetti" {
		sl.X, sl.Y, sl.W, sl.H = 80, 80, 320, 180
	} else {
		sl.X, sl.Y, sl.W, sl.H = 80, 80, 320, 180
	}
	if err := s.upsertPlacement(o.ID, sl); err != nil {
		return Slot{}, 500, "error", err.Error()
	}
	s.broadcastConfig()
	return sl, 200, "", ""
}

func (s *Server) placeGroup(o Overlay, sl Slot) (Slot, int, string, string) {
	var src string
	err := s.db.QueryRow(`SELECT overlay_id FROM placements WHERE collection_id=? AND slot_id=? AND parent_id='' ORDER BY overlay_id LIMIT 1`,
		s.activeCollection(), sl.ID).Scan(&src)
	if err != nil {
		return Slot{}, 400, "invalid_slot", "already on this overlay"
	}
	srcPlace, ok := s.getPlacement(src, sl.ID)
	if !ok {
		return Slot{}, 500, "error", "missing placement"
	}
	sl.OverlayID = o.ID
	sl.Enabled = true
	sl.ParentID = ""
	sl.X, sl.Y = 80, 80
	sl.W, sl.H = srcPlace.W, srcPlace.H
	if sl.W <= 0 {
		sl.W = 320
	}
	if sl.H <= 0 {
		sl.H = 180
	}
	sl.Z = s.nextZ(o.ID, "")
	if err := s.upsertPlacement(o.ID, sl); err != nil {
		return Slot{}, 500, "error", err.Error()
	}
	for _, c := range s.childSlotsOn(src, sl.ID) {
		if _, exists := s.getPlacement(o.ID, c.ID); exists {
			continue
		}
		c.OverlayID = o.ID
		c.ParentID = sl.ID
		c.Locked = false
		if err := s.upsertPlacement(o.ID, c); err != nil {
			return Slot{}, 500, "error", err.Error()
		}
	}
	s.broadcastConfig()
	return sl, 200, "", ""
}

// trashOnOverlay removes the slot from one overlay. The last place deletes the slot.
func (s *Server) trashOnOverlay(overlayID, id string) (deleted bool, also []string, code int, key, msg string) {
	o, ok, code, key, msg := s.overlayForWrite(overlayID)
	if !ok {
		return false, nil, code, key, msg
	}
	p, ok := s.getPlacement(o.ID, id)
	if !ok {
		return false, nil, 404, "unknown_slot", "unknown slot"
	}
	kids := s.childSlotsOn(o.ID, id)
	if p.Locked {
		return false, nil, 409, "locked", "Locked"
	}
	for _, c := range kids {
		if c.Locked {
			return false, nil, 409, "locked", "Locked"
		}
	}
	if _, err := s.db.Exec(`DELETE FROM placements WHERE collection_id=? AND overlay_id=? AND (slot_id=? OR parent_id=?)`,
		s.activeCollection(), o.ID, id, id); err != nil {
		return false, nil, 500, "error", err.Error()
	}
	gone := s.dropIfUnplaced(id)
	dropped := gone
	for _, c := range kids {
		if s.dropIfUnplaced(c.ID) {
			dropped = true
			s.hide(c.ID, "delete")
		}
	}
	// One resubscribe for the whole delete. A group must not dial once per member.
	if dropped {
		s.sbTouch()
	}
	if gone {
		s.hide(id, "delete")
		s.broadcastConfig()
		return true, nil, 200, "", ""
	}
	also = s.overlayNames(id, "")
	s.broadcastConfig()
	return false, also, 200, "", ""
}

func (s *Server) placementLocked(id string) bool {
	var n int
	err := s.db.QueryRow(`SELECT 1 FROM placements WHERE collection_id=? AND (slot_id=? OR parent_id=?) AND locked=1 LIMIT 1`,
		s.activeCollection(), id, id).Scan(&n)
	return err == nil
}

func (s *Server) dropIfUnplaced(id string) bool {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM placements WHERE collection_id=? AND slot_id=?`, s.activeCollection(), id).Scan(&n); err != nil {
		return false
	}
	if n > 0 {
		return false
	}
	s.deleteSBSlot(s.activeCollection(), id)
	_, _ = s.db.Exec(`DELETE FROM slots WHERE collection_id=? AND id=?`, s.activeCollection(), id)
	return true
}

func (s *Server) deleteSlotAll(id string) {
	rows, err := s.db.Query(`SELECT DISTINCT parent_id FROM placements WHERE collection_id=? AND slot_id=? AND parent_id<>''`, s.activeCollection(), id)
	if err == nil {
		for rows.Next() {
			var parent string
			if rows.Scan(&parent) == nil && parent != "" {
				s.hide(parent, "delete")
			}
		}
		rows.Close()
	}
	s.hide(id, "delete")
	kids, _ := s.db.Query(`SELECT DISTINCT slot_id FROM placements WHERE collection_id=? AND parent_id=?`, s.activeCollection(), id)
	if kids != nil {
		var ids []string
		for kids.Next() {
			var kid string
			if kids.Scan(&kid) == nil {
				ids = append(ids, kid)
			}
		}
		kids.Close()
		for _, kid := range ids {
			s.hide(kid, "delete")
			_, _ = s.db.Exec(`DELETE FROM placements WHERE collection_id=? AND slot_id=?`, s.activeCollection(), kid)
			s.deleteSBSlot(s.activeCollection(), kid)
			_, _ = s.db.Exec(`DELETE FROM slots WHERE collection_id=? AND id=?`, s.activeCollection(), kid)
		}
	}
	_, _ = s.db.Exec(`DELETE FROM placements WHERE collection_id=? AND slot_id=?`, s.activeCollection(), id)
	s.deleteSBSlot(s.activeCollection(), id)
	_, _ = s.db.Exec(`DELETE FROM slots WHERE collection_id=? AND id=?`, s.activeCollection(), id)
	s.sbTouch()
}

func (s *Server) fireableSlots() ([]Slot, error) {
	all, err := s.loadPlacements("")
	if err != nil {
		return nil, err
	}
	seen := map[string]int{}
	var out []Slot
	for _, sl := range all {
		if sl.ParentID != "" {
			continue
		}
		i, ok := seen[sl.ID]
		if !ok {
			sl.ParentID = ""
			seen[sl.ID] = len(out)
			out = append(out, sl)
			continue
		}
		if sl.Enabled {
			out[i].Enabled = true
		}
		if sl.Z > out[i].Z {
			out[i].Z = sl.Z
		}
	}
	if out == nil {
		out = []Slot{}
	}
	return out, nil
}

func (s *Server) copyOverlays(tx *sql.Tx, from, to string) error {
	rows, err := tx.Query(`SELECT id, label, canvas_w, canvas_h, sort FROM overlays WHERE collection_id=? ORDER BY sort, id`, from)
	if err != nil {
		return err
	}
	type row struct {
		id, label  string
		w, h, sort int
	}
	var list []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.label, &r.w, &r.h, &r.sort); err != nil {
			rows.Close()
			return err
		}
		list = append(list, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	used := map[string]bool{}
	for _, r := range list {
		base := slotSlug(r.label)
		if base == "" || base == "stop_all" {
			base = "overlay"
		}
		nid := base
		for n := 2; s.overlayTaken(nid) || used[nid] || nid == "stop_all"; n++ {
			nid = base + "-" + strconv.Itoa(n)
		}
		used[nid] = true
		if _, err := tx.Exec(`INSERT INTO overlays(id,collection_id,label,canvas_w,canvas_h,sort) VALUES(?,?,?,?,?,?)`, nid, to, r.label, r.w, r.h, r.sort); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO placements(collection_id,overlay_id,slot_id,x,y,w,h,z,enabled,parent_id,locked)
			SELECT ?, ?, slot_id, x, y, w, h, z, enabled, parent_id, locked FROM placements WHERE collection_id=? AND overlay_id=?`,
			to, nid, from, r.id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) handleCreateOverlay(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Label     string `json:"label"`
		OverlayID string `json:"overlay_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid_overlay", "invalid json")
		return
	}
	o, code, key, msg := s.createOverlay(body.Label, body.OverlayID)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, o)
}

func (s *Server) handleRenameOverlay(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Label string `json:"label"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid_overlay", "invalid json")
		return
	}
	o, code, key, msg := s.renameOverlay(r.PathValue("id"), body.Label)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, o)
}

func (s *Server) handleDeleteOverlay(w http.ResponseWriter, r *http.Request) {
	code, key, msg := s.deleteOverlay(r.PathValue("id"))
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	s.broadcastConfig()
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handlePlaceSlot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		OverlayID string `json:"overlay_id"`
		ParentID  string `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err.Error() != "EOF" {
		writeErr(w, 400, "invalid_slot", "invalid json")
		return
	}
	sl, code, key, msg := s.placeSlot(r.PathValue("id"), body.OverlayID, body.ParentID)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, sl)
}
