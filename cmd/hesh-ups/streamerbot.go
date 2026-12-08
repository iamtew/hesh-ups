package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

var saveSBMu sync.Mutex

// Streamer.bot Import wrapper (docs say UUEncode): ASCII SBAE + gzip(JSON) + Base64.
const sbMagic = "SBAE"

// Fetch URL sub-action. Frozen from the 2024 starter pack (type 1007).
const sbFetchType = 1007

// UUID v5 namespace so Copy always mints the same action ids (overwrite, not duplicate).
var sbNS = sha1.Sum([]byte("github.com/iamtew/hesh-ups/streamerbot"))

type sbWeight float64

func (w sbWeight) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%.1f", float64(w))), nil
}

type sbImport struct {
	Meta           sbMeta `json:"meta"`
	Data           sbData `json:"data"`
	Version        int    `json:"version"`
	ExportedFrom   string `json:"exportedFrom"`
	MinimumVersion string `json:"minimumVersion"`
}

type sbMeta struct {
	Name          string  `json:"name"`
	Author        string  `json:"author"`
	Version       string  `json:"version"`
	Description   string  `json:"description"`
	AutoRunAction *string `json:"autoRunAction"`
}

type sbData struct {
	Actions          []sbAction `json:"actions"`
	Queues           []any      `json:"queues"`
	Commands         []any      `json:"commands"`
	WebsocketServers []any      `json:"websocketServers"`
	WebsocketClients []any      `json:"websocketClients"`
	Timers           []any      `json:"timers"`
}

type sbAction struct {
	ID                 string    `json:"id"`
	Queue              *string   `json:"queue"`
	Enabled            bool      `json:"enabled"`
	ExcludeFromHistory bool      `json:"excludeFromHistory"`
	Name               string    `json:"name"`
	Group              string    `json:"group"`
	AlwaysRun          bool      `json:"alwaysRun"`
	RandomAction       bool      `json:"randomAction"`
	Concurrent         bool      `json:"concurrent"`
	Triggers           []any     `json:"triggers"`
	Actions            []sbFetch `json:"actions"`
	ActionGroups       []any     `json:"actionGroups"`
	CollapsedGroups    []any     `json:"collapsedGroups"`
}

type sbFetch struct {
	URL          string            `json:"url"`
	VariableName string            `json:"variableName"`
	Headers      map[string]string `json:"headers"`
	ParseAsJSON  bool              `json:"parseAsJson"`
	ID           string            `json:"id"`
	Weight       sbWeight          `json:"weight"`
	Type         int               `json:"type"`
	Group        string            `json:"group"`
	Enabled      bool              `json:"enabled"`
	Index        int               `json:"index"`
}

func encodeSBImport(v any) (string, error) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	pretty := strings.ReplaceAll(string(raw), "\n", "\r\n")
	var buf bytes.Buffer
	buf.WriteString(sbMagic)
	zw := gzip.NewWriter(&buf)
	if _, err := io.WriteString(zw, pretty); err != nil {
		_ = zw.Close()
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func decodeSBImport(s string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return nil, err
	}
	if len(raw) < 5 || string(raw[:4]) != sbMagic {
		return nil, fmt.Errorf("not a Streamer.bot import")
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw[4:]))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(zr)
}

func sbUUID(parts ...string) string {
	h := sha1.New()
	_, _ = h.Write(sbNS[:])
	_, _ = h.Write([]byte(strings.Join(parts, "/")))
	sum := h.Sum(nil)
	sum[6] = (sum[6] & 0x0f) | 0x50
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

func fetchAction(name, key, fetchURL string) sbAction {
	return sbAction{
		ID:       sbUUID(key),
		Enabled:  true,
		Name:     name,
		Group:    "Hesh Ups",
		Triggers: []any{},
		Actions: []sbFetch{{
			URL:          fetchURL,
			VariableName: "heshUps",
			Headers:      map[string]string{},
			ID:           sbUUID(key, "fetch"),
			Weight:       0,
			Type:         sbFetchType,
			Group:        "",
			Enabled:      true,
			Index:        0,
		}},
		ActionGroups:    []any{},
		CollapsedGroups: []any{},
	}
}

func packEnvelope(name, desc string, actions []sbAction) sbImport {
	return sbImport{
		Meta: sbMeta{
			Name:        name,
			Author:      "Hesh Ups",
			Version:     "1.0.0",
			Description: desc,
		},
		Data: sbData{
			Actions:          actions,
			Queues:           []any{},
			Commands:         []any{},
			WebsocketServers: []any{},
			WebsocketClients: []any{},
			Timers:           []any{},
		},
		Version:        10,
		ExportedFrom:   "0.2.4",
		MinimumVersion: "0.2.4",
	}
}

func popupQ(origin, path, extra, token string) string {
	return origin + path + joinQuery(tokenParam(token), extra)
}

func generalPack(origin, token string) (filename, body string, err error) {
	// Path is %slot% so Streamer.bot can substitute. Unfilled, Go's HTTP parser 400s
	// (invalid percent-encoding). Set Argument slot before Test Trigger.
	common := "user=%user%&amount=%amount%&message=%message%"
	fire := popupQ(origin, "/api/popup/%slot%", common, token)
	upd := popupQ(origin, "/api/popup/%slot%/update", common, token)
	stop := popupQ(origin, "/api/popup/%slot%/stop", "", token)
	all := popupQ(origin, "/api/popup/stop_all", "", token)
	imp := packEnvelope("Hesh Ups",
		"Fetch URL actions for Hesh Ups. Set Argument slot, then Run Hesh Ups · Fire. Do not hang Twitch triggers on these rows if you will re-import.",
		[]sbAction{
			fetchAction("Hesh Ups · Fire", "pack/fire", fire),
			fetchAction("Hesh Ups · Update", "pack/update", upd),
			fetchAction("Hesh Ups · Stop", "pack/stop", stop),
			fetchAction("Hesh Ups · Stop all", "pack/stop-all", all),
		})
	s, err := encodeSBImport(imp)
	return "hesh-ups.sb", s, err
}

func slotPack(origin, token, id, youtube string, texts []string) (filename, body string, err error) {
	yt := youtubeParam(youtube)
	ph := placeholderSBQuery(texts, yt != "")
	q := joinQuery(tokenParam(token), ph, yt)
	base := origin + "/api/popup/" + url.PathEscape(id)
	imp := packEnvelope("Hesh Ups · "+id,
		"Fetch URL for slot "+id+". Keep Twitch triggers on your own action if you will re-import.",
		[]sbAction{
			fetchAction("Hesh Ups · "+id+" · Fire", "slot/"+id+"/fire", base+q),
			fetchAction("Hesh Ups · "+id+" · Update", "slot/"+id+"/update", base+"/update"+q),
			fetchAction("Hesh Ups · "+id+" · Stop", "slot/"+id+"/stop", popupQ(origin, "/api/popup/"+url.PathEscape(id)+"/stop", "", token)),
		})
	s, err := encodeSBImport(imp)
	return "hesh-ups-" + id + ".sb", s, err
}

func (s *Server) buildImport(kind, id string) (filename, body string, code int, key, msg string) {
	origin := s.linkOrigin()
	if origin == "" {
		return "", "", 503, "error", "not listening"
	}
	token := s.setting("token")
	var err error
	switch kind {
	case "pack":
		filename, body, err = generalPack(origin, token)
	case "slot":
		if id == "" {
			return "", "", 400, "invalid_slot", "id required"
		}
		sl, ok := s.slotContent(id)
		if !ok || !s.slotFireable(id) {
			return "", "", 404, "unknown_slot", "unknown slot"
		}
		slots, loadErr := s.loadPlacements("")
		if loadErr != nil {
			return "", "", 500, "error", loadErr.Error()
		}
		filename, body, err = slotPack(origin, token, id, sl.YouTube, slotTexts(slots, id))
	default:
		return "", "", 400, "invalid_slot", "kind must be pack or slot"
	}
	if err != nil {
		return "", "", 500, "error", err.Error()
	}
	return filename, body, 200, "", ""
}

func (s *Server) handleStreamerbotImport(w http.ResponseWriter, r *http.Request) {
	fn, body, code, key, msg := s.buildImport(r.URL.Query().Get("kind"), r.URL.Query().Get("id"))
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, map[string]string{"filename": fn, "import": body})
}

func (s *Server) handleStreamerbotSave(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeErr(w, 400, "invalid_slot", "invalid json")
		return
	}
	fn, body, code, key, msg := s.buildImport(req.Kind, req.ID)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	if !saveSBMu.TryLock() {
		writeErr(w, 409, "busy", "Save As is already open")
		return
	}
	defer saveSBMu.Unlock()
	ok, cancelled, err := saveSBFile(fn, body)
	if err != nil {
		writeErr(w, 500, "error", err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": ok, "cancelled": cancelled})
}
