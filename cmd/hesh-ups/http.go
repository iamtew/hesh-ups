package main

import (
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash/fnv"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed all:web
var webFS embed.FS

type Server struct {
	db       *sql.DB
	dbFile   string
	dataDir  string
	mediaDir string
	version  string
	hub      *Hub
	obs      *obsClient
	sb       *sbClient

	mu       sync.Mutex
	httpAddr string // listen host:port; link host, not the request Host
	live     map[string]liveSlot
	seq      map[string]int
	timers   map[string]*time.Timer

	yt *ytClient

	emoteMu  sync.Mutex
	emoteAPI string // tests point this at a stub; empty uses the public emotes API

	// Tests stub these; tray sets real ones. Nil = 204 and do nothing.
	onQuit      func()
	onHelp      func()
	openView    func(surface, path string)
	openBrowser func(url string)
	closeViews  func()
}

func NewServer(dbPath, version string) (*Server, error) {
	db, err := openDB(dbPath)
	if err != nil {
		return nil, err
	}
	root := filepath.Dir(dbPath)
	if err := os.MkdirAll(filepath.Join(root, "media"), 0755); err != nil {
		db.Close()
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "themes"), 0755); err != nil {
		db.Close()
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "washes"), 0755); err != nil {
		db.Close()
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "emotes"), 0755); err != nil {
		db.Close()
		return nil, err
	}
	s := &Server{
		db:       db,
		dbFile:   dbPath,
		dataDir:  filepath.Dir(dbPath),
		mediaDir: filepath.Join(filepath.Dir(dbPath), "media"),
		version:  version,
		hub:      newHub(),
		live:     map[string]liveSlot{},
		seq:      map[string]int{},
		timers:   map[string]*time.Timer{},
		yt:       defaultYT(),
	}
	s.hub.onEnded = s.ended
	s.obs = newOBS(s)
	s.sb = newSB(s)
	s.ensureActiveCollection()
	s.restoreVisible()
	return s, nil
}

func (s *Server) Close() {
	if s.sb != nil {
		s.sb.stop()
	}
	s.obs.stop()
	s.db.Close()
}

// Serve listens on addr and serves this app in the background.
// The product passes bind:port. Tests pass 127.0.0.1:0.
func (s *Server) Serve(addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.httpAddr = ln.Addr().String()
	s.mu.Unlock()
	go http.Serve(ln, s.Handler())
	return ln, nil
}

// linkOrigin is this PC. Copied fire URLs and Streamer.bot Import stay on
// 127.0.0.1 even when the listener is 0.0.0.0. They must not follow a request Host.
func (s *Server) linkOrigin() string {
	port := s.listenPort()
	if port == "" {
		return ""
	}
	return "http://127.0.0.1:" + port
}

func (s *Server) listenPort() string {
	s.mu.Lock()
	addr := s.httpAddr
	s.mu.Unlock()
	_, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		port = s.setting("port")
		if port == "" {
			port = "18745"
		}
	}
	return port
}

// overlayURL is the first overlay. Host stays loopback. The port is the
// one this process is listening on, not a port saved for the next start.
func (s *Server) overlayURL() string {
	return s.overlayListenURL("/overlay/")
}

func (s *Server) overlayListenURL(path string) string {
	if path == "" {
		path = "/overlay/"
	}
	return "http://127.0.0.1:" + s.listenPort() + path
}

// lanIPv4 is this PC's LAN address for the other PC's overlay and Triggers dock.
// Empty when the box has no usable IPv4. Never 0.0.0.0.
func lanIPv4() string {
	// Default-route NIC first. Interface order can put Hyper-V/WSL 172.x ahead of Ethernet.
	if ip := lanIPv4ViaRoute(); ip != "" && privateIPv4(ip) {
		return ip
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	fallback := ""
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			if privateIPv4(ip4.String()) {
				return ip4.String()
			}
			if fallback == "" {
				fallback = ip4.String()
			}
		}
	}
	return fallback
}

func privateIPv4(s string) bool {
	ip := net.ParseIP(s)
	if ip == nil {
		return false
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	return ip4[0] == 10 || (ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31) || (ip4[0] == 192 && ip4[1] == 168)
}

// lanIPv4ViaRoute is the local IPv4 the OS would use to leave this PC. UDP dial does not send.
func lanIPv4ViaRoute() string {
	c, err := net.DialTimeout("udp4", "1.1.1.1:53", 200*time.Millisecond)
	if err != nil {
		return ""
	}
	defer c.Close()
	host, _, err := net.SplitHostPort(c.LocalAddr().String())
	if err != nil {
		return ""
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	ip4 := ip.To4()
	if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() || ip4.IsUnspecified() {
		return ""
	}
	return ip4.String()
}

func loopbackHost(host string) bool {
	host = strings.TrimSpace(strings.ToLower(host))
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func loopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func lanPublicPath(p string) bool {
	if p == "/overlay" || strings.HasPrefix(p, "/overlay/") {
		return true
	}
	if strings.HasPrefix(p, "/shared/") || strings.HasPrefix(p, "/media/") || strings.HasPrefix(p, "/emotes/") {
		return true
	}
	if p == "/ws" || p == "/composer/icons.svg" || p == "/composer/favicon.png" {
		return true
	}
	// Dock HTML needs the token. CSS and JS load without the query string.
	if strings.HasPrefix(p, "/triggers/") && p != "/triggers/" && p != "/triggers/index.html" {
		return true
	}
	return false
}

func lanTokenPath(r *http.Request) bool {
	p := r.URL.Path
	if p == "/triggers" || p == "/triggers/" || p == "/triggers/index.html" {
		return true
	}
	// /board/ 301s to /triggers/. The token has to survive that hop.
	if p == "/board" || p == "/board/" {
		return true
	}
	if strings.HasPrefix(p, "/api/popup/") || p == "/api/popup/stop_all" {
		return true
	}
	if p == "/api/state" && r.URL.Query().Get("scope") == "fireable" {
		return true
	}
	return false
}

// lanGate keeps the desk on loopback. A LAN client may load the overlay and,
// with the fire token, the Triggers dock.
func (s *Server) lanGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if loopbackRequest(r) {
			next.ServeHTTP(w, r)
			return
		}
		if lanPublicPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		if lanTokenPath(r) && strings.TrimSpace(s.setting("token")) != "" && s.tokenOK(r) {
			next.ServeHTTP(w, r)
			return
		}
		writeErr(w, 401, "unauthorized", "unauthorized")
	})
}

// overlaySourceURL is the Browser Source address. Local OBS stays on
// 127.0.0.1. OBS on another machine gets this PC's LAN IPv4.
func (s *Server) overlaySourceURL(path string) string {
	if loopbackHost(s.setting("obs_host")) {
		return s.overlayListenURL(path)
	}
	ip := lanIPv4()
	if ip == "" {
		return s.overlayListenURL(path)
	}
	if path == "" {
		path = "/overlay/"
	}
	return "http://" + ip + ":" + s.listenPort() + path
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("GET /api/slots", s.handleSlots)
	mux.HandleFunc("GET /api/themes", s.handleThemes)
	mux.HandleFunc("GET /api/washes", s.handleWashes)
	mux.HandleFunc("PUT /api/slots/{id}", s.handlePutSlot)
	mux.HandleFunc("POST /api/slots/{id}/duplicate", s.handleDuplicateSlot)
	mux.HandleFunc("POST /api/slots/{id}/place", s.handlePlaceSlot)
	mux.HandleFunc("DELETE /api/slots/{id}", s.handleDeleteSlot)
	mux.HandleFunc("POST /api/slots/{id}/sb", s.handlePostSB)
	mux.HandleFunc("PUT /api/slots/{id}/sb/{bindingId}", s.handlePutSB)
	mux.HandleFunc("DELETE /api/slots/{id}/sb/{bindingId}", s.handleDeleteSB)
	mux.HandleFunc("POST /api/overlays", s.handleCreateOverlay)
	mux.HandleFunc("PUT /api/overlays/{id}", s.handleRenameOverlay)
	mux.HandleFunc("DELETE /api/overlays/{id}", s.handleDeleteOverlay)
	mux.HandleFunc("POST /api/collections", s.handleCollections)
	mux.HandleFunc("PUT /api/collections/{id}", s.handlePutCollection)
	mux.HandleFunc("POST /api/collections/{id}/duplicate", s.handleDuplicateCollection)
	mux.HandleFunc("GET /api/collections/{id}/export", s.handleExportCollection)
	mux.HandleFunc("POST /api/collections/import", s.handleImportCollection)
	mux.HandleFunc("POST /api/collections/{id}/activate", s.handleActivateCollection)
	mux.HandleFunc("DELETE /api/collections/{id}", s.handleDeleteCollection)
	mux.HandleFunc("GET /api/youtube", s.handleYouTube)
	mux.HandleFunc("GET /api/media", s.handleListMedia)
	mux.HandleFunc("POST /api/media", s.handleUpload)
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("PUT /api/settings", s.handleSettings)
	mux.HandleFunc("POST /api/quit", s.handleQuit)
	mux.HandleFunc("POST /api/view/close", s.handleViewClose)
	mux.HandleFunc("POST /api/view/open", s.handleViewOpen)
	mux.HandleFunc("POST /api/view/browser", s.handleViewBrowser)
	mux.HandleFunc("POST /api/help", s.handleHelp)
	mux.HandleFunc("GET /api/streamerbot/import", s.handleStreamerbotImport)
	mux.HandleFunc("GET /api/streamerbot/events", s.handleSBEvents)
	mux.HandleFunc("POST /api/streamerbot/save", s.handleStreamerbotSave)
	mux.HandleFunc("GET /api/popup/stop_all", s.authed(s.handleStopAll))
	mux.HandleFunc("POST /api/popup/stop_all", s.authed(s.handleStopAll))
	mux.HandleFunc("GET /api/popup/{id}/stop", s.authed(s.handleStop))
	mux.HandleFunc("POST /api/popup/{id}/stop", s.authed(s.handleStop))
	mux.HandleFunc("GET /api/popup/{id}/update", s.authed(s.handleUpdate))
	mux.HandleFunc("POST /api/popup/{id}/update", s.authed(s.handleUpdate))
	mux.HandleFunc("GET /api/popup/{id}", s.authed(s.handleFire))
	mux.HandleFunc("POST /api/popup/{id}", s.authed(s.handleFire))
	mux.HandleFunc("POST /api/obs/browser-source", s.handleBrowserSource)
	mux.HandleFunc("GET /api/obs/scenes", s.handleScenes)
	mux.HandleFunc("GET /ws", s.handleWS)
	mux.HandleFunc("GET /overlay", redirectSlash)
	mux.HandleFunc("GET /composer", redirectSlash)
	mux.HandleFunc("GET /triggers", redirectSlash)
	mux.HandleFunc("GET /board", redirectTriggers)
	mux.HandleFunc("GET /board/", redirectTriggers)
	overlay, _ := fs.Sub(webFS, "web/overlay")
	composer, _ := fs.Sub(webFS, "web/composer")
	triggers, _ := fs.Sub(webFS, "web/triggers")
	shared, _ := fs.Sub(webFS, "web/shared")
	mux.Handle("/overlay/", s.overlayHandler(overlay))
	mux.Handle("/composer/", http.StripPrefix("/composer/", s.pageHandler(composer)))
	mux.Handle("/triggers/", http.StripPrefix("/triggers/", http.FileServer(http.FS(triggers))))
	mux.Handle("/shared/", http.StripPrefix("/shared/", http.FileServer(http.FS(userThemeFS{dataDir: s.dataDir, base: shared}))))
	mux.HandleFunc("GET /media/", s.handleMediaFile)
	mux.HandleFunc("GET /api/emotes", s.handleEmotes)
	mux.HandleFunc("PUT /api/emotes", s.handlePutEmotes)
	mux.HandleFunc("POST /api/emotes/sync", s.handleSyncEmotes)
	mux.HandleFunc("GET /emotes/", s.handleEmoteFile)
	return s.lanGate(mux)
}

func (s *Server) pageHandler(fsys fs.FS) http.Handler {
	files := http.FileServer(http.FS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			p := strings.TrimPrefix(r.URL.Path, "/")
			if p == "" || p == "index.html" {
				b, err := fs.ReadFile(fsys, "index.html")
				if err != nil {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write(s.injectWashes(s.injectThemes(b)))
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}

func (s *Server) overlayHandler(fsys fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/overlay/")
		if p == "" || p == "index.html" {
			s.writeOverlayHTML(w, fsys)
			return
		}
		if id, rest, ok := splitOverlayPath(p); ok {
			if _, exists := s.getOverlay(id); !exists {
				http.NotFound(w, r)
				return
			}
			if rest == "" {
				if strings.HasSuffix(p, "/") {
					s.writeOverlayHTML(w, fsys)
					return
				}
				http.Redirect(w, r, "/overlay/"+id+"/", http.StatusMovedPermanently)
				return
			}
			if rest == "index.html" {
				s.writeOverlayHTML(w, fsys)
				return
			}
			serveOverlayFile(w, r, fsys, rest)
			return
		}
		serveOverlayFile(w, r, fsys, p)
	})
}

func splitOverlayPath(p string) (id, rest string, ok bool) {
	head, rest, cut := strings.Cut(p, "/")
	if !slotIDRe.MatchString(head) {
		return "", "", false
	}
	if !cut {
		return head, "", true
	}
	return head, rest, true
}

func (s *Server) writeOverlayHTML(w http.ResponseWriter, fsys fs.FS) {
	b, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(s.injectWashes(s.injectThemes(b)))
}

func serveOverlayFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string) {
	if name == "" || strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		http.NotFound(w, r)
		return
	}
	f, err := fsys.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, st.Name(), st.ModTime(), rs)
}

func redirectSlash(w http.ResponseWriter, r *http.Request) {
	u := r.URL.Path + "/"
	if r.URL.RawQuery != "" {
		u += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, u, http.StatusMovedPermanently)
}

func redirectTriggers(w http.ResponseWriter, r *http.Request) {
	u := "/triggers/"
	if r.URL.RawQuery != "" {
		u += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, u, http.StatusMovedPermanently)
}

func writeErr(w http.ResponseWriter, code int, key, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": key, "message": msg})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (s *Server) tokenOK(r *http.Request) bool {
	want := s.setting("token")
	if want == "" {
		return true
	}
	got := r.URL.Query().Get("token")
	if ah := r.Header.Get("Authorization"); strings.HasPrefix(ah, "Bearer ") {
		got = strings.TrimPrefix(ah, "Bearer ")
	}
	return got == want
}

func (s *Server) authed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.tokenOK(r) {
			writeErr(w, 401, "unauthorized", "unauthorized")
			return
		}
		next(w, r)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ok := s.db.Ping() == nil
	port, _ := strconv.Atoi(s.setting("port"))
	writeJSON(w, 200, map[string]any{
		"ok": ok, "db": ok, "obs": s.obs.connected(), "streamerbot": s.sb.connected(), "port": port, "version": s.version,
	})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	ov, ok := s.resolveOverlay(r.URL.Query().Get("overlay"))
	if !ok {
		writeErr(w, 500, "error", "no overlay")
		return
	}
	var slots []Slot
	var err error
	if r.URL.Query().Get("scope") == "fireable" {
		slots, err = s.fireableSlots()
	} else {
		slots, err = s.loadPlacements(ov.ID)
	}
	if err != nil {
		writeErr(w, 500, "error", err.Error())
		return
	}
	cw, ch := ov.CanvasW, ov.CanvasH
	if cw <= 0 || ch <= 0 {
		cw, ch = 1920, 1080
	}
	s.mu.Lock()
	for i := range slots {
		if lv, ok := s.live[slots[i].ID]; ok {
			slots[i].Visible = true
			slots[i].Text = lv.Text
		}
	}
	s.mu.Unlock()
	origin := s.linkOrigin()
	token := strings.TrimSpace(s.setting("token"))
	stopAll := ""
	if origin != "" {
		stopAll = origin + "/api/popup/stop_all" + joinQuery(tokenParam(token))
		for i := range slots {
			if slots[i].ParentID != "" {
				continue
			}
			slots[i].Links = popupLinks(origin, slots[i].ID, slots[i].YouTube, token, slotTexts(slots, slots[i].ID)...)
		}
	}
	scenes, ow, oh := s.obs.info()
	if scenes == nil {
		scenes = []string{}
	}
	cols, err := s.listCollections()
	if err != nil {
		writeErr(w, 500, "error", err.Error())
		return
	}
	activeID := s.activeCollection()
	activeLabel := activeID
	activeLock := ""
	refs := make([]map[string]string, 0, len(cols))
	for _, c := range cols {
		refs = append(refs, map[string]string{"id": c.ID, "label": c.Label})
		if c.ID == activeID {
			activeLabel = c.Label
			activeLock = c.OBSSceneCollection
		}
	}
	ovs, err := s.listOverlays(activeID)
	if err != nil {
		writeErr(w, 500, "error", err.Error())
		return
	}
	firstID := ""
	if len(ovs) > 0 {
		firstID = ovs[0].ID
	}
	orefs := make([]map[string]string, 0, len(ovs))
	for _, o := range ovs {
		orefs = append(orefs, map[string]string{"id": o.ID, "label": o.Label, "url": s.overlayPath(o, firstID)})
	}
	lib := s.library(ov.ID)
	s.attachSB(slots)
	writeJSON(w, 200, map[string]any{
		"canvas":      map[string]int{"w": cw, "h": ch},
		"collection":  map[string]string{"id": activeID, "label": activeLabel, "obs_scene_collection": activeLock},
		"collections": refs,
		"overlay":     map[string]string{"id": ov.ID, "label": ov.Label, "url": s.overlayPath(ov, firstID)},
		"overlays":    orefs,
		"library":     lib,
		"obs": map[string]any{
			"connected":        s.obs.connected(),
			"scenes":           scenes,
			"canvas":           map[string]int{"w": ow, "h": oh},
			"scene_collection": s.obs.sceneCollection(),
		},
		"streamerbot": s.sbState(),
		"slots":       slots,
		"events":      s.recentEvents(50),
		"stop_all":    stopAll,
	})
}

// encodeURIComponent, so copied links match what the pages used to build.
func encQuery(s string) string {
	e := strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
	return strings.NewReplacer(
		"%21", "!", "%27", "'", "%28", "(", "%29", ")", "%2A", "*", "%7E", "~",
	).Replace(e)
}

func tokenParam(token string) string {
	if token == "" {
		return ""
	}
	return "token=" + encQuery(token)
}

func youtubeParam(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	kind, id := parseYouTube(raw)
	if kind == "" || id == "" {
		return ""
	}
	key := "yt"
	if kind == "playlist" {
		key = "playlist"
	}
	return key + "=" + encQuery(raw)
}

func joinQuery(parts ...string) string {
	var q []string
	for _, p := range parts {
		if p != "" {
			q = append(q, p)
		}
	}
	if len(q) == 0 {
		return ""
	}
	return "?" + strings.Join(q, "&")
}

// Parent text first, then members by id. Scan order is not stable; the copied
// URL must not change between polls.
func slotTexts(slots []Slot, id string) []string {
	var texts []string
	var kids []Slot
	for i := range slots {
		if slots[i].ID == id {
			texts = append(texts, slots[i].TextTemplate)
		} else if slots[i].ParentID == id && slots[i].TextTemplate != "" {
			kids = append(kids, slots[i])
		}
	}
	sort.Slice(kids, func(a, b int) bool { return kids[a].ID < kids[b].ID })
	for _, k := range kids {
		texts = append(texts, k.TextTemplate)
	}
	return texts
}

// Copied fire/update query. Not the Fire button (that stays user=Ada).
// YouTube fill keys are omitted when playlist or yt is already on the link.
func placeholderQuery(texts []string, skipYT bool) string {
	return placeholderPairs(texts, skipYT, func(k string) string {
		return k + "=" + encQuery(sampleVar(k))
	})
}

// Streamer.bot Fetch URL query. Values stay %name% (do not encode the percents).
func placeholderSBQuery(texts []string, skipYT bool) string {
	return placeholderPairs(texts, skipYT, func(k string) string {
		return k + "=%" + k + "%"
	})
}

func placeholderPairs(texts []string, skipYT bool, pair func(string) string) string {
	seen := map[string]bool{}
	var parts []string
	for _, t := range texts {
		for _, m := range phRe.FindAllStringSubmatch(t, -1) {
			k := m[1]
			if seen[k] || reservedVar[k] || (skipYT && ytFillVar[k]) {
				continue
			}
			seen[k] = true
			parts = append(parts, pair(k))
		}
	}
	return strings.Join(parts, "&")
}

// Leftover Streamer.bot placeholder: %user% with no extra % inside.
func leftoverPlaceholder(v string) bool {
	if len(v) < 3 || v[0] != '%' || v[len(v)-1] != '%' {
		return false
	}
	inner := v[1 : len(v)-1]
	return inner != "" && !strings.Contains(inner, "%")
}

var reservedVar = map[string]bool{
	"token": true, "duration_ms": true, "media": true, "volume": true,
	"playlist": true, "yt": true, "vars": true,
}

var ytFillVar = map[string]bool{
	"title": true, "channel": true, "playlist_title": true,
	"ticker": true, "list_id": true, "video_id": true,
}

// House samples for the three conventional names. Anything else is a stable
// two-word stand-in, not the Composer slot-name bag (those are Title Case labels).
func sampleVar(key string) string {
	switch key {
	case "user":
		return "Ada"
	case "amount":
		return "500"
	case "message":
		return "hello-there"
	default:
		return samplePhrase(key)
	}
}

var sampleAdj = []string{"brisk", "amber", "plucky", "mellow", "nimble", "rosy", "swift", "bold"}
var sampleNoun = []string{"ripple", "spark", "pebble", "glint", "hum", "drift", "flare", "glow"}

func samplePhrase(key string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	n := h.Sum32()
	return sampleAdj[n%uint32(len(sampleAdj))] + "-" + sampleNoun[(n>>16)%uint32(len(sampleNoun))]
}

func popupLinks(origin, id, youtube, token string, texts ...string) *slotLinks {
	base := origin + "/api/popup/" + url.PathEscape(id)
	tok := tokenParam(token)
	yt := youtubeParam(youtube)
	samples := placeholderQuery(texts, yt != "")
	fireQ := joinQuery(tok, "user=Ada", yt)
	copyQ := joinQuery(tok, samples, yt)
	stopQ := joinQuery(tok)
	return &slotLinks{
		Fire: base + fireQ, Update: base + "/update" + fireQ, Stop: base + "/stop" + stopQ,
		CopyFire: base + copyQ, CopyUpdate: base + "/update" + copyQ, CopyStop: base + "/stop" + stopQ,
	}
}

func (s *Server) handleSlots(w http.ResponseWriter, r *http.Request) {
	slots, err := s.loadSlots()
	if err != nil {
		writeErr(w, 500, "error", err.Error())
		return
	}
	writeJSON(w, 200, slots)
}

func (s *Server) handlePutSlot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var sl Slot
	if err := json.NewDecoder(r.Body).Decode(&sl); err != nil {
		writeErr(w, 400, "invalid_slot", "invalid json")
		return
	}
	if sl.ID == "" {
		sl.ID = id
	}
	if sl.ID != id {
		writeErr(w, 400, "invalid_slot", "id mismatch")
		return
	}
	if s.rejectStaleCollection(w, sl.CollectionID) {
		return
	}
	if sl.Playback == "" {
		sl.Playback = "once"
	}
	if sl.MediaKind == "wash" {
		sl.Playback = "loop"
		if sl.Theme == "" {
			sl.Theme = "drift"
		}
		sl.TextTemplate = ""
	} else {
		if sl.Theme == "" {
			sl.Theme = "base"
		}
		if sl.MediaKind != "text" {
			sl.Theme = "plain"
			if sl.MediaKind != "group" {
				sl.TextTemplate = ""
			}
		}
	}
	if sl.MediaKind == "text" || sl.MediaKind == "group" || sl.MediaKind == "confetti" || sl.MediaKind == "smoke" || sl.MediaKind == "hearts" || sl.MediaKind == "emote" || sl.MediaKind == "wash" {
		sl.MediaPath = ""
	}
	if sl.MediaKind == "group" {
		sl.TextTemplate = ""
	}
	if sl.MediaKind != "text" {
		sl.YouTube = ""
	}
	ov, ok, code, key, msg := s.overlayForWrite(sl.OverlayID)
	if !ok {
		writeErr(w, code, key, msg)
		return
	}
	sl.OverlayID = ov.ID
	if sl.ParentID != "" {
		p, ok := s.slotContent(sl.ParentID)
		if !ok || p.MediaKind != "group" || p.ID == sl.ID {
			writeErr(w, 400, "invalid_slot", "invalid parent")
			return
		}
		if _, ok := s.getPlacement(ov.ID, sl.ParentID); !ok {
			writeErr(w, 400, "invalid_slot", "invalid parent")
			return
		}
	}
	if sl.Look.empty() {
		sl.Look = defaultLook()
	} else {
		sl.Look = sl.Look.norm()
	}
	switch sl.MediaKind {
	case "confetti":
		sl.Look = confettiLook(sl.Look.stripEmote().stripHearts())
	case "smoke":
		sl.Look = smokeLook(sl.Look)
	case "emote":
		sl.Look = emoteLook(sl.Look.stripHearts().stripSmoke())
		sl.Look.Colors = nil
	case "hearts":
		sl.Look = heartsLook(sl.Look)
	case "spin":
		sl.Look = spinLook(sl.Look)
	default:
		sl.Look = sl.Look.stripConfetti().stripEmote().stripHearts().stripSpin()
	}
	if sl.MediaKind != "text" && sl.MediaKind != "image" && sl.MediaKind != "gif" && sl.MediaKind != "video" && sl.MediaKind != "wash" {
		sl.Look = sl.Look.stripOpacity()
	}
	if sl.MediaKind != "image" && sl.MediaKind != "gif" && sl.MediaKind != "video" {
		sl.Look = sl.Look.stripMediaFit()
	}
	if sl.MediaKind != "text" {
		sl.Look = sl.Look.stripShadow()
	}
	if sl.MediaKind != "spin" {
		sl.Look = sl.Look.stripSpin()
	}
	if key, msg := s.validSlot(sl); key != "" {
		writeErr(w, 400, key, msg)
		return
	}
	old, had := s.slotContent(id)
	if had && old.MediaKind == "group" && sl.MediaKind != "group" && s.placementLocked(id) {
		writeErr(w, 409, "locked", "Locked")
		return
	}
	if err := s.upsertSlot(sl); err != nil {
		if errors.Is(err, errLocked) {
			writeErr(w, 409, "locked", "Locked")
			return
		}
		writeErr(w, 500, "error", err.Error())
		return
	}
	if had && old.MediaKind == "group" && sl.MediaKind != "group" {
		s.deleteSlotAll(id)
		if err := s.upsertSlot(sl); err != nil {
			if errors.Is(err, errLocked) {
				writeErr(w, 409, "locked", "Locked")
				return
			}
			writeErr(w, 500, "error", err.Error())
			return
		}
	}
	s.broadcastConfig()
	sl.Links = nil
	writeJSON(w, 200, sl)
}

func (s *Server) handlePostSB(w http.ResponseWriter, r *http.Request) {
	col, ok := s.collectionForWrite(r.URL.Query().Get("collection"))
	if !ok {
		writeErr(w, 409, "collection_changed", "collection changed")
		return
	}
	var body struct {
		Source      string `json:"source"`
		Type        string `json:"type"`
		Action      string `json:"action"`
		RewardTitle string `json:"reward_title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid_binding", "invalid json")
		return
	}
	b, code, key, msg := s.addSBBinding(col, r.PathValue("id"), body.Source, body.Type, body.Action, body.RewardTitle)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, b)
}

func (s *Server) handlePutSB(w http.ResponseWriter, r *http.Request) {
	col, ok := s.collectionForWrite(r.URL.Query().Get("collection"))
	if !ok {
		writeErr(w, 409, "collection_changed", "collection changed")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("bindingId"), 10, 64)
	if err != nil {
		writeErr(w, 404, "unknown_slot", "unknown binding")
		return
	}
	var body struct {
		Action      string `json:"action"`
		RewardTitle string `json:"reward_title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid_binding", "invalid json")
		return
	}
	b, code, key, msg := s.updateSBBinding(col, r.PathValue("id"), id, body.Action, body.RewardTitle)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, b)
}

func (s *Server) handleDeleteSB(w http.ResponseWriter, r *http.Request) {
	col, ok := s.collectionForWrite(r.URL.Query().Get("collection"))
	if !ok {
		writeErr(w, 409, "collection_changed", "collection changed")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("bindingId"), 10, 64)
	if err != nil {
		writeErr(w, 404, "unknown_slot", "unknown binding")
		return
	}
	code, key, msg := s.deleteSBBinding(col, r.PathValue("id"), id)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteSlot(w http.ResponseWriter, r *http.Request) {
	if s.rejectStaleCollection(w, r.URL.Query().Get("collection")) {
		return
	}
	id := r.PathValue("id")
	if ov := r.URL.Query().Get("overlay"); ov != "" {
		deleted, also, code, key, msg := s.trashOnOverlay(ov, id)
		if code != 200 {
			writeErr(w, code, key, msg)
			return
		}
		if also == nil {
			also = []string{}
		}
		writeJSON(w, 200, map[string]any{"ok": true, "deleted": deleted, "also_on": also})
		return
	}
	if s.placementLocked(id) {
		writeErr(w, 409, "locked", "Locked")
		return
	}
	s.deleteSlotAll(id)
	s.broadcastConfig()
	writeJSON(w, 200, map[string]any{"ok": true, "deleted": true})
}

func (s *Server) handleDuplicateSlot(w http.ResponseWriter, r *http.Request) {
	if s.rejectStaleCollection(w, r.URL.Query().Get("collection")) {
		return
	}
	sl, code, key, msg := s.duplicateSlot(r.PathValue("id"), r.URL.Query().Get("overlay"))
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, sl)
}

func popupPathID(r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if leftoverPlaceholder(id) {
		return "", false
	}
	return id, true
}

func (s *Server) handleFire(w http.ResponseWriter, r *http.Request) {
	id, ok := popupPathID(r)
	if !ok {
		writeErr(w, 404, "unknown_slot", "unknown slot")
		return
	}
	opt := parseFire(r)
	text, code, key, msg := s.fire(id, opt.Vars, opt)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "id": id, "visible": true, "text": text})
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := popupPathID(r)
	if !ok {
		writeErr(w, 404, "unknown_slot", "unknown slot")
		return
	}
	opt := parseFire(r)
	text, code, key, msg := s.update(id, opt.Vars, opt)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "id": id, "visible": true, "text": text})
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	id, ok := popupPathID(r)
	if !ok {
		writeErr(w, 404, "unknown_slot", "unknown slot")
		return
	}
	s.hide(id, "")
	writeJSON(w, 200, map[string]any{"ok": true, "id": id, "visible": false})
}

func (s *Server) handleStopAll(w http.ResponseWriter, r *http.Request) {
	s.stopAll()
	writeJSON(w, 200, map[string]any{"ok": true})
}

func parseFire(r *http.Request) fireOpts {
	opt := fireOpts{Vars: map[string]string{}}
	q := r.URL.Query()
	for k, vs := range q {
		if k == "token" || k == "vars" || len(vs) == 0 || leftoverPlaceholder(vs[0]) {
			continue
		}
		if k == "duration_ms" {
			opt.Dur = atoiPtr(vs[0])
			continue
		}
		if k == "media" {
			opt.Media = vs[0]
			continue
		}
		if k == "volume" {
			opt.Volume = atoiPtr(vs[0])
			continue
		}
		opt.Vars[k] = vs[0]
	}
	if r.Method == http.MethodPost && r.Header.Get("Content-Type") == "application/json" {
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) == nil {
			for k, v := range body {
				if k == "token" || k == "vars" || k == "duration_ms" || k == "media" || k == "volume" {
					continue
				}
				s := stringify(v)
				if leftoverPlaceholder(s) {
					continue
				}
				opt.Vars[k] = s
			}
			if raw, ok := body["vars"].(map[string]any); ok {
				for k, v := range raw {
					s := stringify(v)
					if leftoverPlaceholder(s) {
						continue
					}
					opt.Vars[k] = s
				}
			}
			if v, ok := body["duration_ms"]; ok {
				switch n := v.(type) {
				case float64:
					i := int(n)
					opt.Dur = &i
				}
			}
			if v, ok := body["media"].(string); ok && !leftoverPlaceholder(v) {
				opt.Media = v
			}
			if v, ok := body["volume"]; ok {
				switch n := v.(type) {
				case float64:
					i := int(n)
					opt.Volume = &i
				}
			}
		}
	}
	for k, v := range opt.Vars {
		if leftoverPlaceholder(v) {
			delete(opt.Vars, k)
		}
	}
	return opt
}

func stringify(v any) string {
	switch t := v.(type) {
	case string:
		return t
	default:
		b, _ := json.Marshal(t)
		return strings.Trim(string(b), `"`)
	}
}

func (s *Server) handleListMedia(w http.ResponseWriter, r *http.Request) {
	ents, _ := os.ReadDir(s.mediaDir)
	type file struct {
		Path string `json:"path"`
		Kind string `json:"kind"`
	}
	var files []file
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		kind, ok := mediaKindFromExt(e.Name())
		if !ok {
			continue
		}
		files = append(files, file{e.Name(), kind})
	}
	if files == nil {
		files = []file{}
	}
	writeJSON(w, 200, map[string]any{"files": files})
}

var safeName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeErr(w, 400, "too_large", "too large")
		return
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, 400, "bad_media", "bad media")
		return
	}
	defer f.Close()
	name := hdr.Filename
	disp := hdr.Header.Get("Content-Disposition")
	if strings.Contains(name, "..") || strings.Contains(disp, "..") || !safeName.MatchString(filepath.Base(name)) {
		writeErr(w, 400, "bad_media", "bad media")
		return
	}
	base := filepath.Base(name)
	kind, ok := mediaKindFromExt(base)
	if !ok {
		writeErr(w, 400, "bad_media", "bad media")
		return
	}
	outName := base
	if _, err := os.Stat(filepath.Join(s.mediaDir, outName)); err == nil {
		ext := filepath.Ext(base)
		stem := strings.TrimSuffix(base, ext)
		var b [3]byte
		rand.Read(b[:])
		outName = stem + "-" + hex.EncodeToString(b[:]) + ext
	}
	dst, err := os.Create(filepath.Join(s.mediaDir, outName))
	if err != nil {
		writeErr(w, 500, "error", err.Error())
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, f); err != nil {
		writeErr(w, 400, "too_large", "too large")
		return
	}
	writeJSON(w, 200, map[string]string{"path": outName, "kind": kind})
}

func (s *Server) handleMediaFile(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/media/")
	if rel == "" || strings.Contains(rel, "..") || filepath.IsAbs(rel) {
		http.NotFound(w, r)
		return
	}
	clean := filepath.Join(s.mediaDir, filepath.FromSlash(rel))
	if !strings.HasPrefix(clean, s.mediaDir) {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, clean)
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	out := map[string]string{}
	for k := range defaultSettings {
		if k == "schema_version" {
			continue
		}
		v := s.setting(k)
		if k == "composer_canvas_bg" || k == "overlay_preview_bg" {
			v = clampBg(k, v)
		}
		out[k] = v
	}
	out["lan_ipv4"] = lanIPv4()
	writeJSON(w, 200, out)
}

func (s *Server) handleQuit(w http.ResponseWriter, r *http.Request) {
	if s.closeViews != nil {
		s.closeViews()
	}
	if s.onQuit != nil {
		s.onQuit()
	}
	w.WriteHeader(204)
}

func (s *Server) handleViewClose(w http.ResponseWriter, r *http.Request) {
	if s.closeViews != nil {
		s.closeViews()
	}
	w.WriteHeader(204)
}

func surfacePath(surface string) string {
	switch surface {
	case "composer", "triggers", "overlay":
		return "/" + surface + "/"
	default:
		return ""
	}
}

func (s *Server) handleViewOpen(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Surface string `json:"surface"`
		Path    string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid_slot", "invalid json")
		return
	}
	if surfacePath(body.Surface) == "" {
		writeErr(w, 400, "invalid_slot", "unknown surface")
		return
	}
	path := ""
	if body.Surface == "overlay" {
		path = overlayOpenPath(body.Path)
	}
	if s.openView != nil {
		s.openView(body.Surface, path)
	}
	w.WriteHeader(204)
}

func overlayOpenPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "/overlay/" {
		return "/overlay/"
	}
	if !strings.HasPrefix(p, "/overlay/") || strings.Contains(p, "..") {
		return "/overlay/"
	}
	id := strings.Trim(strings.TrimPrefix(p, "/overlay/"), "/")
	if strings.Contains(id, "/") || !slotIDRe.MatchString(id) {
		return "/overlay/"
	}
	return "/overlay/" + id + "/"
}

func (s *Server) handleViewBrowser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Surface string `json:"surface"`
		Path    string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid_slot", "invalid json")
		return
	}
	p := surfacePath(body.Surface)
	if body.Surface == "overlay" && body.Path != "" {
		p = overlayOpenPath(body.Path)
	}
	if p == "" {
		writeErr(w, 400, "invalid_slot", "unknown surface")
		return
	}
	if s.openBrowser != nil {
		s.openBrowser("http://127.0.0.1:" + s.listenPort() + p)
	}
	w.WriteHeader(204)
}

func (s *Server) handleHelp(w http.ResponseWriter, r *http.Request) {
	if s.onHelp != nil {
		s.onHelp()
	}
	w.WriteHeader(204)
}

// Same cut as parseInt: leading integer, ignore the rest. "12.5" is 12, not a reject.
func clampPlotNameSize(v string) string {
	v = strings.TrimSpace(v)
	i := 0
	if i < len(v) && (v[i] == '+' || v[i] == '-') {
		i++
	}
	j := i
	for j < len(v) && v[j] >= '0' && v[j] <= '9' {
		j++
	}
	if j == i {
		return "10"
	}
	n, err := strconv.ParseInt(v[:j], 10, 64)
	if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
		if v[0] == '-' {
			return "8"
		}
		return "24"
	}
	if err != nil {
		return "10"
	}
	if n < 8 {
		return "8"
	}
	if n > 24 {
		return "24"
	}
	return strconv.FormatInt(n, 10)
}

// Unknown canvas / Overlay preview fills write that key's default, same idea as clampPlotNameSize on "nope".
func clampBg(key, v string) string {
	switch strings.TrimSpace(v) {
	case "black", "studio_navy", "checkerboard_big", "checkerboard_small":
		return strings.TrimSpace(v)
	}
	return defaultSettings[key]
}

func (s *Server) bgSetting(key string) string {
	return clampBg(key, s.setting(key))
}

func (s *Server) previewMute() string {
	if s.setting("overlay_preview_mute") == "1" {
		return "1"
	}
	return "0"
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	var kv map[string]string
	if err := json.NewDecoder(r.Body).Decode(&kv); err != nil {
		writeErr(w, 400, "invalid_slot", "invalid json")
		return
	}
	restart := false
	obsKick := false
	sbKick := false
	sbSub := false
	canvas := false
	nextToken := strings.TrimSpace(s.setting("token"))
	if v, ok := kv["token"]; ok {
		nextToken = strings.TrimSpace(v)
	}
	nextBind := s.setting("bind")
	if v, ok := kv["bind"]; ok {
		nextBind = v
	}
	if nextBind == "0.0.0.0" && nextToken == "" {
		writeErr(w, 400, "invalid_slot", "token required")
		return
	}
	for k, v := range kv {
		if _, ok := defaultSettings[k]; !ok {
			continue
		}
		if k == "schema_version" || k == "active_collection" {
			continue
		}
		if k == "bind" {
			if v != "127.0.0.1" && v != "0.0.0.0" {
				continue
			}
			restart = true
		}
		if k == "port" {
			restart = true
		}
		if k == "canvas_w" || k == "canvas_h" {
			canvas = true
			continue
		}
		if k == "obs_host" || k == "obs_port" || k == "obs_password" {
			obsKick = true
		}
		if k == "sb_host" || k == "sb_port" || k == "sb_password" {
			sbKick = true
		}
		if k == "sb_platforms" {
			sbSub = true
		}
		if k == "composer_name_size" {
			v = clampPlotNameSize(v)
		}
		if k == "composer_canvas_bg" || k == "overlay_preview_bg" {
			v = clampBg(k, v)
		}
		_ = s.setSetting(k, v)
		if k == "autostart" {
			setAutostart(v == "1")
		}
	}
	if canvas {
		o, _, _, _, _ := s.overlayForWrite(kv["overlay_id"])
		w, h := o.CanvasW, o.CanvasH
		ok := true
		if v, has := kv["canvas_w"]; has {
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 {
				ok = false
			} else {
				w = n
			}
		}
		if v, has := kv["canvas_h"]; has {
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 {
				ok = false
			} else {
				h = n
			}
		}
		// A typed 0 or a non-integer must not reach setCanvasOverlay, which turns <= 0 into 1920×1080.
		if ok {
			s.setCanvasOverlay(kv["overlay_id"], w, h)
		}
	}
	if obsKick {
		s.obs.kick()
	}
	if sbKick {
		s.sb.kick()
	} else if sbSub {
		s.sb.resubscribe()
	}
	s.broadcastConfig()
	msg := map[string]any{"ok": true}
	if restart {
		msg["message"] = "bind/port apply on next process start"
	}
	writeJSON(w, 200, msg)
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	pin := r.URL.Query().Get("overlay")
	s.hub.serve(w, r, pin, func(c *hubClient) {
		s.hub.send(c, s.configFor(c.pin))
		s.hub.send(c, s.snapshotFor(c.pin))
	})
}

func (s *Server) configMsg() map[string]any {
	ov, ok := s.firstOverlay()
	if !ok {
		return map[string]any{"type": "config", "canvas": map[string]int{"w": 1920, "h": 1080}, "slots": []any{}, "overlay_preview_bg": s.bgSetting("overlay_preview_bg"), "overlay_preview_mute": s.previewMute()}
	}
	return s.configMsgFor(ov)
}

func (s *Server) configMsgFor(ov Overlay) map[string]any {
	slots, _ := s.loadPlacements(ov.ID)
	cw, ch := ov.CanvasW, ov.CanvasH
	if cw <= 0 || ch <= 0 {
		cw, ch = 1920, 1080
	}
	type row struct {
		ID           string `json:"id"`
		Label        string `json:"label"`
		X            int    `json:"x"`
		Y            int    `json:"y"`
		W            int    `json:"w"`
		H            int    `json:"h"`
		Z            int    `json:"z"`
		MediaKind    string `json:"media_kind"`
		MediaPath    string `json:"media_path"`
		TextTemplate string `json:"text_template"`
		Playback     string `json:"playback"`
		DurationMS   *int   `json:"duration_ms"`
		Volume       int    `json:"volume"`
		Enabled      bool   `json:"enabled"`
		ParentID     string `json:"parent_id"`
		Theme        string `json:"theme"`
		Look         Look   `json:"look"`
		YouTube      string `json:"youtube"`
	}
	rows := make([]row, 0, len(slots))
	for _, sl := range slots {
		rows = append(rows, row{
			sl.ID, sl.Label, sl.X, sl.Y, sl.W, sl.H, sl.Z, sl.MediaKind, sl.MediaPath,
			sl.TextTemplate, sl.Playback, sl.DurationMS, sl.Volume, sl.Enabled, sl.ParentID, sl.Theme, sl.Look.norm(), sl.YouTube,
		})
	}
	return map[string]any{"type": "config", "canvas": map[string]int{"w": cw, "h": ch}, "slots": rows, "overlay_preview_bg": s.bgSetting("overlay_preview_bg"), "overlay_preview_mute": s.previewMute()}
}

func (s *Server) handleBrowserSource(w http.ResponseWriter, r *http.Request) {
	if !s.obs.connected() {
		writeErr(w, 503, "obs_disconnected", "obs disconnected")
		return
	}
	if err := s.obs.refresh(); err != nil {
		writeErr(w, 500, "error", err.Error())
		return
	}
	live := strings.TrimSpace(s.obs.sceneCollection())
	if live == "" {
		writeErr(w, 503, "no_scenes", "no OBS scene collection")
		return
	}
	c, ok := s.getCollection(s.activeCollection())
	if !ok {
		writeErr(w, 500, "error", "no collection")
		return
	}
	lock := strings.TrimSpace(c.OBSSceneCollection)
	if lock != "" && lock != live {
		writeErr(w, 409, "obs_scene_collection", "OBS scene collection mismatch")
		return
	}
	if err := s.obs.ensureBrowserSource(); err != nil {
		if err.Error() == "input_wrong_kind" {
			writeErr(w, 409, "input_wrong_kind", "input exists, not browser_source")
			return
		}
		if err.Error() == "no_scenes" {
			writeErr(w, 503, "no_scenes", "no scenes")
			return
		}
		if err.Error() == "empty_attach" {
			writeErr(w, 400, "empty_attach", "tick at least one scene")
			return
		}
		writeErr(w, 500, "error", err.Error())
		return
	}
	if lock == "" {
		if _, code, key, msg := s.setOBSSceneCollection(c.ID, live); code != 200 {
			writeErr(w, code, key, msg)
			return
		}
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleScenes(w http.ResponseWriter, r *http.Request) {
	if s.obs.connected() {
		_ = s.obs.refresh()
	}
	scenes, ow, oh := s.obs.info()
	if scenes == nil {
		scenes = []string{}
	}
	writeJSON(w, 200, map[string]any{
		"connected":        s.obs.connected(),
		"scenes":           scenes,
		"canvas":           map[string]int{"w": ow, "h": oh},
		"scene_collection": s.obs.sceneCollection(),
	})
}

func (s *Server) broadcastConfig() {
	s.hub.each(func(cl *hubClient) {
		s.hub.send(cl, s.configFor(cl.pin))
	})
}

func (s *Server) configFor(pin string) map[string]any {
	if pin != "" {
		if o, ok := s.getOverlay(pin); ok && o.CollectionID != s.activeCollection() {
			w, h := o.CanvasW, o.CanvasH
			if w <= 0 || h <= 0 {
				w, h = 1920, 1080
			}
			return map[string]any{"type": "config", "canvas": map[string]int{"w": w, "h": h}, "slots": []any{}, "overlay_preview_bg": s.bgSetting("overlay_preview_bg"), "overlay_preview_mute": s.previewMute()}
		}
	}
	ov, ok := s.overlayForClient(pin)
	if !ok {
		return map[string]any{"type": "config", "canvas": map[string]int{"w": 1920, "h": 1080}, "slots": []any{}, "overlay_preview_bg": s.bgSetting("overlay_preview_bg"), "overlay_preview_mute": s.previewMute()}
	}
	return s.configMsgFor(ov)
}

func (s *Server) snapshotFor(pin string) map[string]any {
	ov, on := s.overlayForClient(pin)
	s.mu.Lock()
	defer s.mu.Unlock()
	var vis []map[string]any
	for id, lv := range s.live {
		if !on {
			break
		}
		p, placed := s.getPlacement(ov.ID, id)
		if !placed || !p.Enabled || p.ParentID != "" {
			continue
		}
		sl, ok := s.slotContent(id)
		media := ""
		play := lv.Playback
		if ok {
			if lv.MediaPath != "" {
				media = mediaURLKind(sl.MediaKind, lv.MediaPath)
			} else {
				media = mediaURL(sl)
			}
			play = sl.Playback
		} else if lv.MediaPath != "" {
			media = "/media/" + lv.MediaPath
		}
		look := lv.Look
		if look.empty() && ok {
			look = sl.Look
		}
		row := map[string]any{
			"id": id, "seq": lv.Seq, "media_kind": lv.MediaKind, "media_url": media,
			"playback": play, "volume": lv.Volume, "text": lv.Text, "theme": lv.Theme,
			"look": look.norm(), "duration_ms": lv.leftMS(),
		}
		if ok && sl.Theme != "" {
			row["theme"] = sl.Theme
		}
		if lv.MediaKind == "group" {
			row["members"] = s.membersOn(ov.ID, id, lv.Members)
			row["media_url"] = ""
			row["text"] = ""
		}
		if lv.MediaKind == "emote" {
			urls := lv.Emotes
			if urls == nil {
				urls = []string{}
			}
			row["emotes"] = urls
			row["media_url"] = ""
		}
		vis = append(vis, row)
	}
	if vis == nil {
		vis = []map[string]any{}
	}
	return map[string]any{"type": "snapshot", "visible": vis}
}
