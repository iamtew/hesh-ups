package main

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

var png1x1 = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
	0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
	0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0xf8, 0xcf, 0xc0, 0xf0,
	0x1f, 0x00, 0x05, 0x00, 0x01, 0xff, 0x24, 0xf0, 0x5a, 0xdd, 0x00, 0x00,
	0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
}

// serveTest is Server.Serve, the same call main makes. Port 0 stays off :18745.
func serveTest(t *testing.T, s *Server) (string, func()) {
	t.Helper()
	ln, err := s.Serve("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil || host != "127.0.0.1" || port == "18745" {
		ln.Close()
		t.Fatalf("listen %s", ln.Addr())
	}
	stop := func() { ln.Close() }
	t.Cleanup(stop)
	return "http://" + ln.Addr().String(), stop
}

func TestMain(m *testing.M) {
	sbStubOnStart = true
	os.Exit(m.Run())
}

func testSrv(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := NewServer(filepath.Join(dir, "t.sqlite"), "0.0.1")
	if err == nil && s.sb != nil {
		s.sb.stubLive()
	}
	if err != nil {
		t.Fatal(err)
	}
	url, stop := serveTest(t, s)
	t.Cleanup(func() { stop(); s.Close() })
	return s, url
}

func getJSON(t *testing.T, base, path string, dest any) *http.Response {
	t.Helper()
	res, err := http.Get(base + path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if dest != nil {
		if err := json.Unmarshal(body, dest); err != nil {
			t.Fatalf("json %s: %s", err, body)
		}
	}
	res.Body = io.NopCloser(bytes.NewReader(body))
	return res
}

func doJSON(t *testing.T, method, url string, body any) (*http.Response, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, b
}

func putLogo(t *testing.T, s *Server, base string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.mediaDir, "logo.png"), png1x1, 0644); err != nil {
		t.Fatal(err)
	}
	res, b := doJSON(t, "PUT", base+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "Logo", "x": 100, "y": 40, "w": 320, "h": 180, "z": 1,
		"media_kind": "image", "media_path": "logo.png", "text_template": "",
		"playback": "once", "duration_ms": nil, "volume": 100, "enabled": true, "css_class": "",
	})
	if res.StatusCode != 200 {
		t.Fatalf("put logo %d %s", res.StatusCode, b)
	}
}

func wsDial(t *testing.T, base string) *websocket.Conn {
	t.Helper()
	u := "ws" + strings.TrimPrefix(base, "http") + "/ws"
	c, _, err := websocket.Dial(context.Background(), u, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close(websocket.StatusNormalClosure, "") })
	return c
}

func readType(t *testing.T, c *websocket.Conn, want string, timeout time.Duration) map[string]any {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		_, data, err := c.Read(ctx)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		if m["type"] == want {
			return m
		}
	}
	t.Fatalf("no ws type %s", want)
	return nil
}

func TestR1Health(t *testing.T) {
	_, ts := testSrv(t)
	var h map[string]any
	res := getJSON(t, ts, "/api/health", &h)
	if res.StatusCode != 200 || h["ok"] != true || h["db"] != true || h["version"] == nil || h["version"] == "" {
		t.Fatalf("%v", h)
	}
}

func TestR2SeedSlot(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	slots := st["slots"].([]any)
	found := false
	for _, raw := range slots {
		m := raw.(map[string]any)
		if m["id"] == "logo" {
			found = true
			if m["visible"] == true {
				t.Fatal("visible")
			}
		}
	}
	if !found {
		t.Fatal("no logo")
	}
}

func TestR3Fire(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, _ := doJSON(t, "POST", ts+"/api/popup/logo", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	show := readType(t, c, "show", 2*time.Second)
	if show["slot"] != "logo" {
		t.Fatalf("%v", show)
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	ev := st["events"].([]any)[0].(map[string]any)
	if ev["action"] != "show" || ev["result"] != "ok" {
		t.Fatalf("%v", ev)
	}
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "logo" && m["visible"] != true {
			t.Fatal("not visible")
		}
	}
}

func TestR4Stop(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	readType(t, c, "show", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/logo/stop", nil)
	stop := readType(t, c, "stop", 2*time.Second)
	if stop["slot"] != "logo" {
		t.Fatal(stop)
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	if st["events"].([]any)[0].(map[string]any)["action"] != "stop" {
		t.Fatal(st["events"])
	}
}

func TestHubConcurrentWrites(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	done := make(chan struct{})
	go func() {
		post := func(path string) {
			res, err := http.Post(ts+path, "application/json", strings.NewReader("{}"))
			if err != nil {
				return
			}
			io.Copy(io.Discard, res.Body)
			res.Body.Close()
		}
		for i := 0; i < 30; i++ {
			post("/api/popup/logo")
			post("/api/popup/logo/stop")
		}
		close(done)
	}()
	go func() {
		for i := 0; i < 30; i++ {
			_ = c.Write(context.Background(), websocket.MessageText, []byte(`{"type":"ping"}`))
		}
	}()
	<-done
	sawShow, sawStop, sawPong := false, false, false
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && (!sawShow || !sawStop) {
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		_, data, err := c.Read(ctx)
		cancel()
		if err != nil {
			break
		}
		var m map[string]any
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		switch m["type"] {
		case "show":
			sawShow = true
		case "stop":
			sawStop = true
		case "pong":
			sawPong = true
		}
	}
	if !sawShow || !sawStop {
		t.Fatalf("show=%v stop=%v pong=%v", sawShow, sawStop, sawPong)
	}
}

func TestR5StopAll(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	doJSON(t, "PUT", ts+"/api/slots/a", map[string]any{
		"id": "a", "label": "A", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "A", "playback": "once", "volume": 100, "enabled": true,
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	doJSON(t, "POST", ts+"/api/popup/a", nil)
	readType(t, c, "show", 2*time.Second)
	readType(t, c, "show", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/stop_all", nil)
	readType(t, c, "clear", 2*time.Second)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	if st["events"].([]any)[0].(map[string]any)["action"] != "stop_all" {
		t.Fatal(st["events"])
	}
}

func TestR6Duration(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	doJSON(t, "POST", ts+"/api/popup/logo?duration_ms=200", nil)
	time.Sleep(400 * time.Millisecond)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "logo" && m["visible"] == true {
			t.Fatal("still visible")
		}
	}
}

func TestR7RestartTimer(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	doJSON(t, "POST", ts+"/api/popup/logo?duration_ms=500", nil)
	time.Sleep(300 * time.Millisecond)
	doJSON(t, "POST", ts+"/api/popup/logo?duration_ms=500", nil)
	time.Sleep(300 * time.Millisecond)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	vis := false
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "logo" {
			vis = m["visible"] == true
		}
	}
	if !vis {
		t.Fatal("should still be visible at t=600")
	}
	time.Sleep(300 * time.Millisecond)
	getJSON(t, ts, "/api/state", &st)
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "logo" && m["visible"] == true {
			t.Fatal("should hide after second duration")
		}
	}
}

func TestR8Unknown(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "POST", ts+"/api/popup/nope", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode, string(b))
	}
	var e map[string]any
	json.Unmarshal(b, &e)
	if e["error"] != "unknown_slot" {
		t.Fatal(e)
	}
}

func TestR9InvalidID(t *testing.T) {
	_, ts := testSrv(t)
	res, _ := doJSON(t, "PUT", ts+"/api/slots/Not%20Valid", map[string]any{
		"id": "Not Valid", "label": "x", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode)
	}
}

func TestR10Token(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"token": "secret"})
	doJSON(t, "PUT", ts+"/api/slots/t", map[string]any{
		"id": "t", "label": "t", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "hi", "playback": "once", "volume": 100, "enabled": true,
	})
	res, _ := doJSON(t, "POST", ts+"/api/popup/t", nil)
	if res.StatusCode != 401 {
		t.Fatal(res.StatusCode)
	}
	res, _ = doJSON(t, "POST", ts+"/api/popup/t?token=secret", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
}

func TestR11OBSOptional(t *testing.T) {
	_, ts := testSrv(t)
	var h map[string]any
	getJSON(t, ts, "/api/health", &h)
	if h["ok"] != true {
		t.Fatal(h)
	}
	if h["obs"] == true {
		t.Skip("live OBS")
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	if st["obs"].(map[string]any)["connected"] != false {
		t.Fatal(st["obs"])
	}
	res, _ := doJSON(t, "POST", ts+"/api/obs/browser-source", nil)
	if res.StatusCode != 503 {
		t.Fatal(res.StatusCode)
	}
	var sc map[string]any
	getJSON(t, ts, "/api/obs/scenes", &sc)
	if sc["connected"] != false {
		t.Fatal(sc)
	}
	can, _ := sc["canvas"].(map[string]any)
	if can["w"] != float64(0) || can["h"] != float64(0) {
		t.Fatal(sc)
	}
	if sc["scene_collection"] != "" {
		t.Fatal(sc["scene_collection"])
	}
	if st["obs"].(map[string]any)["scene_collection"] != "" {
		t.Fatal(st["obs"])
	}
	if st["collection"].(map[string]any)["obs_scene_collection"] != "" {
		t.Fatal(st["collection"])
	}
	res, _ = doJSON(t, "POST", ts+"/api/obs/scene/Cam", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode)
	}
}

func TestObsSourceName(t *testing.T) {
	if obsSourceName("Main") != "Hesh Ups · Main" {
		t.Fatal(obsSourceName("Main"))
	}
	if obsSourceName("  ") != "Hesh Ups · Main" {
		t.Fatal(obsSourceName("  "))
	}
}

func TestObsSceneCollectionLock(t *testing.T) {
	s, ts := testSrv(t)
	s.obs.stubLive("Streaming", []string{"Cam"})
	res, b := doJSON(t, "POST", ts+"/api/obs/browser-source", nil)
	if res.StatusCode != 200 {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	c, ok := s.getCollection("main")
	if !ok || c.OBSSceneCollection != "Streaming" {
		t.Fatalf("%v %#v", ok, c)
	}
	res, b = doJSON(t, "PUT", ts+"/api/collections/main", map[string]string{"obs_scene_collection": "BRB"})
	if res.StatusCode != 200 {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	res, b = doJSON(t, "POST", ts+"/api/obs/browser-source", nil)
	if res.StatusCode != 409 || !strings.Contains(string(b), "obs_scene_collection") {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	doJSON(t, "PUT", ts+"/api/slots/hi", map[string]any{
		"id": "hi", "label": "Hi", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi", "playback": "once", "volume": 100, "enabled": true,
	})
	res, _ = doJSON(t, "POST", ts+"/api/popup/hi", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	res, b = doJSON(t, "PUT", ts+"/api/collections/main", map[string]string{"obs_scene_collection": ""})
	if res.StatusCode != 200 {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	c, _ = s.getCollection("main")
	if c.OBSSceneCollection != "" {
		t.Fatal(c.OBSSceneCollection)
	}
}

func TestParseAttachScenes(t *testing.T) {
	all := []string{"Cam", "BRB", "Starting"}
	got := parseAttachScenes("", all)
	if len(got) != 3 || got[0] != "Cam" {
		t.Fatal(got)
	}
	got = parseAttachScenes("[]", all)
	if len(got) != 0 {
		t.Fatal(got)
	}
	got = parseAttachScenes(`["BRB","Nope"]`, all)
	if len(got) != 1 || got[0] != "BRB" {
		t.Fatal(got)
	}
	got = parseAttachScenes("not-json", all)
	if len(got) != 3 {
		t.Fatal(got)
	}
}

func TestObsStatusAndOverlayURL(t *testing.T) {
	if obsFailed([]byte(`{"result":true,"code":100}`)) != nil {
		t.Fatal("ok status")
	}
	err := obsFailed([]byte(`{"result":false,"comment":"nope"}`))
	if err == nil || err.Error() != "nope" {
		t.Fatal(err)
	}
	if obsFailed([]byte(`{}`)) == nil {
		t.Fatal("missing result")
	}
	s, ts := testSrv(t)
	if s.overlayURL() != ts+"/overlay/" {
		t.Fatalf("overlay %s listen %s settings port %s", s.overlayURL(), ts, s.setting("port"))
	}
}

func TestEmptyAttachError(t *testing.T) {
	if len(parseAttachScenes("[]", []string{"Cam"})) != 0 {
		t.Fatal("[]")
	}
	menu := mustRead(t, "web/shared/menu.js")
	if !strings.Contains(menu, `attachScenesJSON() === "[]"`) || !strings.Contains(menu, "Tick at least one scene.") {
		t.Fatal("settings must refuse Create with no scenes ticked")
	}
	httpSrc := mustRead(t, "http.go")
	if !strings.Contains(httpSrc, `"empty_attach"`) {
		t.Fatal("API must return empty_attach")
	}
	obs := mustRead(t, "obs.go")
	if !strings.Contains(obs, `errors.New("empty_attach")`) {
		t.Fatal("ensureBrowserSource must refuse an empty attach list")
	}
}

func TestR12Snapshot(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	c := wsDial(t, ts)
	cfg := readType(t, c, "config", 2*time.Second)
	if cfg["type"] != "config" {
		t.Fatal(cfg)
	}
	snap := readType(t, c, "snapshot", 2*time.Second)
	found := false
	for _, raw := range snap["visible"].([]any) {
		if raw.(map[string]any)["id"] == "logo" {
			found = true
		}
	}
	if !found {
		t.Fatal(snap)
	}
}

func TestR13DBOverride(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	s2, err := NewServer(filepath.Join(t.TempDir(), "b.sqlite"), "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	ts2, stop2 := serveTest(t, s2)
	defer func() { stop2(); s2.Close() }()
	var st map[string]any
	getJSON(t, ts2, "/api/state", &st)
	if len(st["slots"].([]any)) != 0 {
		t.Fatal(st["slots"])
	}
}

func TestR14Text(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "f", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Thanks {user}!", "playback": "once", "volume": 100, "enabled": true,
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b := doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	if res.StatusCode != 200 {
		t.Fatal(string(b))
	}
	var body map[string]any
	json.Unmarshal(b, &body)
	if body["text"] != "Thanks Ada!" {
		t.Fatal(body)
	}
	show := readType(t, c, "show", 2*time.Second)
	if show["text"] != "Thanks Ada!" {
		t.Fatal(show)
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/follow", nil)
	json.Unmarshal(b, &body)
	if body["text"] != "Thanks !" {
		t.Fatal(body)
	}
}

func TestDurationZeroIsSticky(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "f", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi", "playback": "once", "duration_ms": 0, "volume": 100, "enabled": true,
	})
	doJSON(t, "POST", ts+"/api/popup/follow", nil)
	time.Sleep(80 * time.Millisecond)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	found := false
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] != "follow" {
			continue
		}
		found = true
		if m["visible"] != true {
			t.Fatal("duration 0 hid the slot")
		}
	}
	if !found {
		t.Fatal("missing slot")
	}
}

func TestR15Empty(t *testing.T) {
	_, ts := testSrv(t)
	res, _ := doJSON(t, "PUT", ts+"/api/slots/empty", map[string]any{
		"id": "empty", "label": "e", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "", "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode)
	}
}

func TestR16LoopDuration(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/loop", map[string]any{
		"id": "loop", "label": "l", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "x", "playback": "loop", "duration_ms": 200, "volume": 100, "enabled": true,
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/loop", nil)
	show := readType(t, c, "show", 2*time.Second)
	if show["playback"] != "loop" {
		t.Fatal(show)
	}
	time.Sleep(400 * time.Millisecond)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "loop" && m["visible"] == true {
			t.Fatal("visible")
		}
	}
}

func TestR17Ended(t *testing.T) {
	s, ts := testSrv(t)
	os.WriteFile(filepath.Join(s.mediaDir, "clip.webm"), []byte("x"), 0644)
	doJSON(t, "PUT", ts+"/api/slots/clip", map[string]any{
		"id": "clip", "label": "c", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "video", "media_path": "clip.webm", "text_template": "",
		"playback": "once", "duration_ms": nil, "volume": 100, "enabled": true,
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/clip", nil)
	show := readType(t, c, "show", 2*time.Second)
	seq := int(show["seq"].(float64))
	_ = c.Write(context.Background(), websocket.MessageText, []byte(`{"type":"ended","slot":"clip","seq":`+itoa(seq)+`}`))
	readType(t, c, "stop", 2*time.Second)

	doJSON(t, "POST", ts+"/api/popup/clip", nil)
	show = readType(t, c, "show", 2*time.Second)
	n := int(show["seq"].(float64))
	doJSON(t, "POST", ts+"/api/popup/clip", nil)
	show = readType(t, c, "show", 2*time.Second)
	_ = show
	_ = c.Write(context.Background(), websocket.MessageText, []byte(`{"type":"ended","slot":"clip","seq":`+itoa(n)+`}`))
	time.Sleep(50 * time.Millisecond)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "clip" && m["visible"] != true {
			t.Fatal("stale ended hid")
		}
	}
	_ = c.Write(context.Background(), websocket.MessageText, []byte(`{"type":"ended","slot":"nope"}`))
}

func TestStaleTimerDoesNotHideNewTake(t *testing.T) {
	s, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "Logo", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi", "playback": "once",
		"duration_ms": 5000, "volume": 100, "enabled": true,
	})
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	s.mu.Lock()
	cur := s.seq["logo"]
	s.mu.Unlock()
	s.hideSeq("logo", "duration", cur-1)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	if !slotVisible(st, "logo") {
		t.Fatal("stale duration hid the new take")
	}
	s.hideSeq("logo", "duration", cur)
	getJSON(t, ts, "/api/state", &st)
	if slotVisible(st, "logo") {
		t.Fatal("matching duration left it up")
	}
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	s.hide("logo", "")
	getJSON(t, ts, "/api/state", &st)
	if slotVisible(st, "logo") {
		t.Fatal("stop left it up")
	}
}

// ytHold blocks the first YouTube hop until release, so a test can switch
// collections while fire is still filling.
type ytHold struct {
	once    sync.Once
	started chan struct{}
	release chan struct{}
}

func (h *ytHold) RoundTrip(r *http.Request) (*http.Response, error) {
	h.once.Do(func() { close(h.started) })
	select {
	case <-h.release:
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	return nil, io.EOF
}

func TestFireDropsWhenCollectionChanges(t *testing.T) {
	s, ts := testSrv(t)
	hold := &ytHold{started: make(chan struct{}), release: make(chan struct{})}
	s.yt.HTTP = &http.Client{Transport: hold}
	s.yt.Invidious = []string{"http://127.0.0.1:9"}
	s.yt.Relays = nil
	res, b := doJSON(t, "PUT", ts+"/api/slots/credits", map[string]any{
		"id": "credits", "label": "Credits", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "{title}",
		"playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	type outcome struct {
		code int
		body []byte
		err  error
	}
	got := make(chan outcome, 1)
	go func() {
		res, err := http.Post(ts+"/api/popup/credits?playlist=PLabcdefghijklm", "application/json", nil)
		if err != nil {
			got <- outcome{err: err}
			return
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		got <- outcome{code: res.StatusCode, body: body}
	}()
	<-hold.started
	res, b = doJSON(t, "POST", ts+"/api/collections", map[string]any{"label": "Night"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var created Collection
	if json.Unmarshal(b, &created) != nil || created.ID == "" {
		t.Fatal(string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/collections/"+created.ID+"/activate", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	close(hold.release)
	out := <-got
	if out.err != nil {
		t.Fatal(out.err)
	}
	if out.code != 409 || !strings.Contains(string(out.body), "collection_changed") {
		t.Fatal(out.code, string(out.body))
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM visible`).Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
}

func TestDurationHoldsEnded(t *testing.T) {
	s, ts := testSrv(t)
	os.WriteFile(filepath.Join(s.mediaDir, "clip.webm"), []byte("x"), 0644)
	doJSON(t, "PUT", ts+"/api/slots/clip", map[string]any{
		"id": "clip", "label": "c", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "video", "media_path": "clip.webm", "text_template": "",
		"playback": "once", "duration_ms": 400, "volume": 100, "enabled": true,
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/clip", nil)
	show := readType(t, c, "show", 2*time.Second)
	seq := int(show["seq"].(float64))
	_ = c.Write(context.Background(), websocket.MessageText, []byte(`{"type":"ended","slot":"clip","seq":`+itoa(seq)+`}`))
	time.Sleep(80 * time.Millisecond)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	if !slotVisible(st, "clip") {
		t.Fatal("ended hid a duration hold")
	}
	readType(t, c, "stop", 2*time.Second)
	getJSON(t, ts, "/api/state", &st)
	if slotVisible(st, "clip") {
		t.Fatal("duration did not stop")
	}
}

func slotVisible(st map[string]any, id string) bool {
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == id {
			return m["visible"] == true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func TestR18Reserved(t *testing.T) {
	_, ts := testSrv(t)
	res, _ := doJSON(t, "PUT", ts+"/api/slots/stop_all", map[string]any{
		"id": "stop_all", "label": "x", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode)
	}
}

func TestR19Media(t *testing.T) {
	_, ts := testSrv(t)
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, _ := w.CreateFormFile("file", "logo.png")
	fw.Write(png1x1)
	w.Close()
	req, _ := http.NewRequest("POST", ts+"/api/media", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var m map[string]any
	json.Unmarshal(b, &m)
	if m["kind"] != "image" {
		t.Fatal(m)
	}
	gr, err := http.Get(ts + "/media/" + m["path"].(string))
	if err != nil || gr.StatusCode != 200 {
		t.Fatal(gr)
	}
	gr.Body.Close()

	buf.Reset()
	w = multipart.NewWriter(&buf)
	fw, _ = w.CreateFormFile("file", "../x.png")
	fw.Write(png1x1)
	w.Close()
	req, _ = http.NewRequest("POST", ts+"/api/media", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, _ = http.DefaultClient.Do(req)
	b, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode, string(b))
	}
	buf.Reset()
	w = multipart.NewWriter(&buf)
	fw, _ = w.CreateFormFile("file", "x.exe")
	fw.Write([]byte("MZ"))
	w.Close()
	req, _ = http.NewRequest("POST", ts+"/api/media", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, _ = http.DefaultClient.Do(req)
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode)
	}
}

func TestR20Volume(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	doJSON(t, "PUT", ts+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "Logo", "x": 100, "y": 40, "w": 320, "h": 180, "z": 1,
		"media_kind": "image", "media_path": "logo.png", "text_template": "",
		"playback": "once", "volume": 40, "enabled": true,
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	show := readType(t, c, "show", 2*time.Second)
	if show["volume"] != float64(40) {
		t.Fatal(show)
	}
}

func TestR21Sticky(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "t.sqlite")
	s, err := NewServer(db, "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	ts, stop := serveTest(t, s)
	putLogo(t, s, ts)
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	stop()
	s.Close()

	s2, err := NewServer(db, "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	ts2, stop2 := serveTest(t, s2)
	defer func() { stop2(); s2.Close() }()
	var st map[string]any
	getJSON(t, ts2, "/api/state", &st)
	ok := false
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "logo" && m["visible"] == true {
			ok = true
		}
	}
	if !ok {
		t.Fatal("sticky not restored")
	}
	c := wsDial(t, ts2)
	readType(t, c, "config", 2*time.Second)
	snap := readType(t, c, "snapshot", 2*time.Second)
	found := false
	for _, raw := range snap["visible"].([]any) {
		if raw.(map[string]any)["id"] == "logo" {
			found = true
		}
	}
	if !found {
		t.Fatal(snap)
	}

	db3 := filepath.Join(t.TempDir(), "x.sqlite")
	s3, err := NewServer(db3, "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	ts3, stop3 := serveTest(t, s3)
	os.WriteFile(filepath.Join(s3.mediaDir, "logo.png"), png1x1, 0644)
	doJSON(t, "PUT", ts3+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "Logo", "x": 1, "y": 1, "w": 40, "h": 40, "z": 0,
		"media_kind": "image", "media_path": "logo.png", "playback": "once", "duration_ms": 200, "volume": 100, "enabled": true,
	})
	doJSON(t, "POST", ts3+"/api/popup/logo", nil)
	time.Sleep(400 * time.Millisecond)
	stop3()
	s3.Close()
	s4, err := NewServer(db3, "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	ts4, stop4 := serveTest(t, s4)
	defer func() { stop4(); s4.Close() }()
	getJSON(t, ts4, "/api/state", &st)
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "logo" && m["visible"] == true {
			t.Fatal("timed should not restore")
		}
	}
}

func TestR22Disabled(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	doJSON(t, "PUT", ts+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "Logo", "x": 100, "y": 40, "w": 320, "h": 180, "z": 1,
		"media_kind": "image", "media_path": "logo.png", "playback": "once", "volume": 100, "enabled": false,
	})
	res, b := doJSON(t, "POST", ts+"/api/popup/logo", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode, string(b))
	}
}

func TestR23Envelope(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "POST", ts+"/api/popup/nope", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode)
	}
	var e map[string]any
	json.Unmarshal(b, &e)
	if e["error"] == nil || e["message"] == nil {
		t.Fatal(e)
	}
}

func TestR24Update(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "f", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Thanks {user}!", "playback": "once", "volume": 100, "enabled": true,
	})
	res, b := doJSON(t, "POST", ts+"/api/popup/follow/update?user=Bea", nil)
	if res.StatusCode != 409 {
		t.Fatal(res.StatusCode, string(b))
	}
	var errBody map[string]any
	json.Unmarshal(b, &errBody)
	if errBody["error"] != "not_visible" {
		t.Fatal(errBody)
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	show := readType(t, c, "show", 2*time.Second)
	seq := show["seq"]
	if show["text"] != "Thanks Ada!" {
		t.Fatal(show)
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/follow/update?user=Bea", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var body map[string]any
	json.Unmarshal(b, &body)
	if body["text"] != "Thanks Bea!" {
		t.Fatal(body)
	}
	up := readType(t, c, "update", 2*time.Second)
	if up["text"] != "Thanks Bea!" || up["seq"] != seq || up["type"] != "update" {
		t.Fatalf("update %v seq %v", up, seq)
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	ev := st["events"].([]any)[0].(map[string]any)
	if ev["action"] != "update" {
		t.Fatal(ev)
	}
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "follow" && m["text"] != "Thanks Bea!" {
			t.Fatal(m)
		}
	}
	c2 := wsDial(t, ts)
	readType(t, c2, "config", 2*time.Second)
	snap := readType(t, c2, "snapshot", 2*time.Second)
	found := false
	for _, raw := range snap["visible"].([]any) {
		v := raw.(map[string]any)
		if v["id"] == "follow" {
			found = true
			if v["text"] != "Thanks Bea!" || v["seq"] != seq {
				t.Fatal(v)
			}
		}
	}
	if !found {
		t.Fatal(snap)
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/nope/update", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode, string(b))
	}
}

func TestGetSettings(t *testing.T) {
	_, ts := testSrv(t)
	var kv map[string]string
	res := getJSON(t, ts, "/api/settings", &kv)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	if kv["bind"] != "127.0.0.1" {
		t.Fatal(kv["bind"])
	}
	res, _ = doJSON(t, "PUT", ts+"/api/settings", map[string]string{"bind": "0.0.0.0"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["bind"] != "127.0.0.1" {
		t.Fatal("empty token must not save LAN bind", kv["bind"], res.StatusCode)
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"token": "secret"})
	res = getJSON(t, ts, "/api/settings", &kv)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	if _, ok := kv["schema_version"]; ok {
		t.Fatal("schema_version should be omitted")
	}
	if kv["token"] != "secret" {
		t.Fatal(kv["token"])
	}
	if kv["obs_host"] != "127.0.0.1" {
		t.Fatal(kv["obs_host"])
	}
	if kv["obs_stack"] != "front" {
		t.Fatal(kv["obs_stack"])
	}
	if kv["obs_attach_scenes"] != "" {
		t.Fatal(kv["obs_attach_scenes"])
	}
	if _, ok := kv["last_scene"]; ok {
		t.Fatal("last_scene dropped")
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"token": "secret", "bind": "0.0.0.0"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["bind"] != "0.0.0.0" {
		t.Fatal(kv["bind"])
	}
	res, body := doJSON(t, "PUT", ts+"/api/settings", map[string]string{"bind": "0.0.0.0"})
	if res.StatusCode != 200 || !strings.Contains(string(body), "bind/port apply on next process start") {
		t.Fatal(res.StatusCode, string(body))
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"bind": "127.0.0.1", "token": ""})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["bind"] != "127.0.0.1" {
		t.Fatal(kv["bind"])
	}
	comp := mustRead(t, "web/composer/index.html")
	trig := mustRead(t, "web/triggers/index.html")
	if !strings.Contains(comp, "Allow other PCs on this network") || !strings.Contains(trig, "Allow other PCs on this network") {
		t.Fatal("App switch")
	}
	if strings.Contains(comp, "0.0.0.0") || strings.Contains(trig, "0.0.0.0") || strings.Contains(comp, ">Bind") || strings.Contains(trig, ">Bind") {
		t.Fatal("settings surface must not say Bind or 0.0.0.0")
	}
	menu := mustRead(t, "web/shared/menu.js")
	if !strings.Contains(menu, `getElementById("allow-lan")`) || !strings.Contains(menu, `bind:`) {
		t.Fatal("settings payload bind")
	}
	if !strings.Contains(menu, `surface === "triggers"`) || !strings.Contains(menu, `"?token="`) {
		t.Fatal("Copy triggers URL must keep the LAN dock token")
	}
	if !strings.Contains(menu, "Allow other PCs on this network needs a token") {
		t.Fatal("LAN switch without a token must say so")
	}
	tray := mustRead(t, "tray.go")
	if !strings.Contains(tray, `http://127.0.0.1:`) {
		t.Fatal("tray windows stay on 127.0.0.1")
	}
	js := mustRead(t, "web/triggers/app.js")
	if !strings.Contains(js, `scope=fireable`) || !strings.Contains(js, "pageToken") {
		t.Fatal("LAN dock must boot with the page token")
	}
}

func TestLANGate(t *testing.T) {
	ip := lanIPv4()
	if ip == "" {
		t.Skip("no LAN IPv4")
	}
	dir := t.TempDir()
	s, err := NewServer(filepath.Join(dir, "t.sqlite"), "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if s.sb != nil {
		s.sb.stubLive()
	}
	t.Cleanup(s.Close)
	if err := s.setSetting("token", "secret"); err != nil {
		t.Fatal(err)
	}
	ln, err := s.Serve("0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil || port == "18745" {
		t.Fatalf("listen %s", ln.Addr())
	}
	c, err := net.DialTimeout("tcp", net.JoinHostPort(ip, port), time.Second)
	if err != nil {
		t.Skip("LAN IPv4 not reachable")
	}
	c.Close()
	lan := "http://" + net.JoinHostPort(ip, port)
	loop := "http://127.0.0.1:" + port
	res, err := http.Get(loop + "/composer/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("loopback composer", res.StatusCode)
	}
	res, err = http.Get(lan + "/composer/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatal("LAN composer", res.StatusCode)
	}
	res, err = http.Get(lan + "/overlay/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("LAN overlay", res.StatusCode)
	}
	res, err = http.Get(lan + "/api/settings")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatal("LAN settings", res.StatusCode)
	}
	res, err = http.Get(lan + "/triggers/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatal("LAN triggers without token", res.StatusCode)
	}
	res, err = http.Get(lan + "/triggers/?token=secret")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("LAN triggers", res.StatusCode)
	}
	res, err = http.Get(lan + "/composer/favicon.png")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("LAN triggers brand", res.StatusCode)
	}
	res, err = http.Get(lan + "/board/?token=secret")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("LAN board redirect", res.StatusCode)
	}
	res, err = http.Get(lan + "/api/state?scope=fireable&token=secret")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("LAN fireable state", res.StatusCode)
	}
	if s.linkOrigin() != loop {
		t.Fatal(s.linkOrigin(), loop)
	}
	if s.overlayURL() != loop+"/overlay/" {
		t.Fatal(s.overlayURL())
	}
}

func TestAppOpenAtStart(t *testing.T) {
	_, ts := testSrv(t)
	var kv map[string]string
	res := getJSON(t, ts, "/api/settings", &kv)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	if kv["open_composer"] != "1" || kv["open_triggers"] != "0" || kv["open_overlay"] != "0" {
		t.Fatal(kv)
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{
		"open_composer": "0",
		"open_triggers": "1",
		"open_overlay":  "1",
	})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["open_composer"] != "0" || kv["open_triggers"] != "1" || kv["open_overlay"] != "1" {
		t.Fatal(kv)
	}
	html := mustRead(t, "web/composer/index.html")
	menu := mustRead(t, "web/shared/menu.js")
	tray := mustRead(t, "tray.go")
	login := strings.Index(html, "Run at login")
	openHint := strings.Index(html, "Open at start")
	token := strings.Index(html, ">Token ")
	if login < 0 || openHint < login || token < openHint {
		t.Fatal("App settings order: Run at login, Open at start, Token")
	}
	if !strings.Contains(html, `id="open-composer"`) || !strings.Contains(html, `id="open-triggers"`) || !strings.Contains(html, `id="open-overlay"`) {
		t.Fatal("Open at start checkboxes")
	}
	if strings.Count(html, `id="open-triggers"`) != 1 || strings.Count(html, `id="open-overlay"`) != 1 {
		t.Fatal("open-triggers/open-overlay must be Settings ids only")
	}
	if !strings.Contains(menu, "open_composer") || !strings.Contains(menu, "open_triggers") || !strings.Contains(menu, "open_overlay") {
		t.Fatal("settings payload must send open_*")
	}
	if !strings.Contains(tray, `setting("open_composer")`) || !strings.Contains(tray, `setting("open_triggers")`) || !strings.Contains(tray, `setting("open_overlay")`) {
		t.Fatal("tray start must gate Open window")
	}
}

func TestPlotNameSize(t *testing.T) {
	_, ts := testSrv(t)
	var kv map[string]string
	res := getJSON(t, ts, "/api/settings", &kv)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	if kv["composer_name_size"] != "10" {
		t.Fatal(kv["composer_name_size"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"composer_name_size": "18"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_name_size"] != "18" {
		t.Fatal(kv["composer_name_size"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"composer_name_size": "99"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_name_size"] != "24" {
		t.Fatal(kv["composer_name_size"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"composer_name_size": "3"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_name_size"] != "8" {
		t.Fatal(kv["composer_name_size"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"composer_name_size": "99999999999999999999"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_name_size"] != "24" {
		t.Fatal(kv["composer_name_size"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"composer_name_size": "-99999999999999999999"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_name_size"] != "8" {
		t.Fatal(kv["composer_name_size"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"composer_name_size": "12.9"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_name_size"] != "12" {
		t.Fatal(kv["composer_name_size"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"token": "keep", "composer_name_size": "nope"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_name_size"] != "10" || kv["token"] != "keep" {
		t.Fatal(kv["composer_name_size"], kv["token"])
	}
	html := mustRead(t, "web/composer/index.html")
	token := strings.Index(html, ">Token ")
	name := strings.Index(html, "Plot name size")
	if token < 0 || name < token {
		t.Fatal("Plot name size must follow Token")
	}
	trig := mustRead(t, "web/triggers/index.html")
	if strings.Contains(trig, "Plot name size") || strings.Contains(trig, "plot-name-size") {
		t.Fatal("triggers settings must not have Plot name size")
	}
	menu := mustRead(t, "web/shared/menu.js")
	if !strings.Contains(menu, `getElementById("plot-name-size")`) || !strings.Contains(menu, "composer_name_size") {
		t.Fatal("plot name size payload is composer-only")
	}
	js := mustRead(t, "web/composer/app.js")
	paint := strings.Index(js, `name.className = "chrome-name"`)
	if paint < 0 {
		t.Fatal("missing plot name")
	}
	gate := js[paint-160 : paint]
	if !strings.Contains(gate, "s.id === sel") {
		t.Fatal("plot name only on the selection")
	}
	hits := js[strings.Index(js, "function slotHits"):strings.Index(js, "function frontSlotAt")]
	if !strings.Contains(js, "function nameHit") || !strings.Contains(hits, "nameHit") {
		t.Fatal("hit helper includes the name")
	}
	handles := js[strings.Index(js, "function handleOn"):strings.Index(js, "function slotHits")]
	if !strings.Contains(handles, "nameHit") || !strings.Contains(handles, `return "move"`) {
		t.Fatal("the name is a move, after real handles")
	}
	dbl := js[strings.Index(js, `boxes.addEventListener("dblclick"`):]
	if !strings.Contains(dbl[:800], "nameHit") {
		t.Fatal("double-click on the name does not open the text editor")
	}
	css := mustRead(t, "web/composer/style.css")
	nameRule := css[strings.Index(css, ".chrome-name {"):]
	nameRule = nameRule[:strings.Index(nameRule, "}")]
	if !strings.Contains(nameRule, "--plot-name-size") || !strings.Contains(nameRule, "pointer-events: auto") {
		t.Fatal("plot name takes the pointer and uses the stage size")
	}
	if !strings.Contains(css, "font: 700 10px/1") {
		t.Fatal("GROUP tags stay 10px")
	}
}

func TestCanvasOverlayPreviewBg(t *testing.T) {
	s, ts := testSrv(t)
	var kv map[string]string
	res := getJSON(t, ts, "/api/settings", &kv)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	if kv["composer_canvas_bg"] != "black" || kv["overlay_preview_bg"] != "studio_navy" {
		t.Fatal(kv["composer_canvas_bg"], kv["overlay_preview_bg"])
	}
	if _, err := s.db.Exec(`DELETE FROM settings WHERE key IN ('composer_canvas_bg','overlay_preview_bg')`); err != nil {
		t.Fatal(err)
	}
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_canvas_bg"] != "black" || kv["overlay_preview_bg"] != "studio_navy" {
		t.Fatal("missing rows", kv["composer_canvas_bg"], kv["overlay_preview_bg"])
	}
	if err := s.setSetting("composer_canvas_bg", "nope"); err != nil {
		t.Fatal(err)
	}
	if err := s.setSetting("overlay_preview_bg", "nope"); err != nil {
		t.Fatal(err)
	}
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_canvas_bg"] != "black" || kv["overlay_preview_bg"] != "studio_navy" {
		t.Fatal("stored junk", kv["composer_canvas_bg"], kv["overlay_preview_bg"])
	}
	for _, v := range []string{"black", "studio_navy", "checkerboard_big", "checkerboard_small"} {
		doJSON(t, "PUT", ts+"/api/settings", map[string]string{"composer_canvas_bg": v, "overlay_preview_bg": v})
		getJSON(t, ts, "/api/settings", &kv)
		if kv["composer_canvas_bg"] != v || kv["overlay_preview_bg"] != v {
			t.Fatal(v, kv["composer_canvas_bg"], kv["overlay_preview_bg"])
		}
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"token": "keep", "composer_canvas_bg": "nope", "overlay_preview_bg": "nope"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["composer_canvas_bg"] != "black" || kv["overlay_preview_bg"] != "studio_navy" || kv["token"] != "keep" {
		t.Fatal(kv["composer_canvas_bg"], kv["overlay_preview_bg"], kv["token"])
	}
	html := mustRead(t, "web/composer/index.html")
	solo := strings.Index(html, "Solo audio")
	canvas := strings.Index(html, "Canvas background")
	preview := strings.Index(html, "Overlay preview background")
	if solo < 0 || canvas < solo || preview < canvas {
		t.Fatal("Canvas background and Overlay preview background must follow Solo audio")
	}
	for _, word := range []string{"Black", "Studio navy", "Checkerboard big", "Checkerboard small"} {
		if !strings.Contains(html, ">"+word+"<") {
			t.Fatal(word)
		}
	}
	if !strings.Contains(html, `id="composer-canvas-bg"`) || !strings.Contains(html, `id="overlay-preview-bg"`) {
		t.Fatal("composer background selects")
	}
	if !strings.Contains(html, `value="studio_navy" selected`) {
		t.Fatal("Overlay preview background defaults to Studio navy")
	}
	trig := mustRead(t, "web/triggers/index.html")
	if strings.Contains(trig, "Canvas background") || strings.Contains(trig, "Overlay preview background") || strings.Contains(trig, "composer-canvas-bg") || strings.Contains(trig, "overlay-preview-bg") {
		t.Fatal("triggers settings must not have canvas or Overlay preview background")
	}
	menu := mustRead(t, "web/shared/menu.js")
	if !strings.Contains(menu, `getElementById("composer-canvas-bg")`) || !strings.Contains(menu, "composer_canvas_bg") {
		t.Fatal("canvas background payload is composer-only")
	}
	if !strings.Contains(menu, `getElementById("overlay-preview-bg")`) || !strings.Contains(menu, "overlay_preview_bg") {
		t.Fatal("overlay preview background payload is composer-only")
	}
	if !strings.Contains(menu, "Could not save settings") {
		t.Fatal("failed settings save must not paint or close")
	}
	css := mustRead(t, "web/composer/style.css")
	if !strings.Contains(css, `#stage[data-bg="studio_navy"]`) || !strings.Contains(css, `#stage[data-bg="checkerboard_big"]`) || !strings.Contains(css, `#stage[data-bg="checkerboard_small"]`) {
		t.Fatal("composer stage paints the saved canvas background")
	}
	wrap := css[strings.Index(css, "#stage-wrap"):]
	wrap = wrap[:strings.Index(wrap, "}")]
	if !strings.Contains(wrap, "background: #1a1a1a") || strings.Contains(wrap, "data-bg") {
		t.Fatal("stage-wrap stays the letterbox")
	}
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, "heshApplyCanvasBg") || !strings.Contains(js, `setAttribute("data-bg"`) {
		t.Fatal("composer paints #stage from composer_canvas_bg")
	}
	c := wsDial(t, ts)
	cfg := readType(t, c, "config", 2*time.Second)
	if cfg["overlay_preview_bg"] != "studio_navy" {
		t.Fatal(cfg["overlay_preview_bg"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"overlay_preview_bg": "checkerboard_big"})
	cfg = readType(t, c, "config", 2*time.Second)
	if cfg["overlay_preview_bg"] != "checkerboard_big" {
		t.Fatal(cfg["overlay_preview_bg"])
	}
}

func TestQuitHook(t *testing.T) {
	s, ts := testSrv(t)
	n := 0
	closed := 0
	s.closeViews = func() { closed++ }
	s.onQuit = func() { n++ }
	res, _ := doJSON(t, "POST", ts+"/api/quit", nil)
	if res.StatusCode != 204 {
		t.Fatal(res.StatusCode)
	}
	if n != 1 || closed != 1 {
		t.Fatal(n, closed)
	}
}

func TestViewCloseAndHelp(t *testing.T) {
	s, ts := testSrv(t)
	closed, helped := 0, 0
	s.closeViews = func() { closed++ }
	s.onHelp = func() { helped++ }
	res, _ := doJSON(t, "POST", ts+"/api/view/close", nil)
	if res.StatusCode != 204 {
		t.Fatal(res.StatusCode)
	}
	res, _ = doJSON(t, "POST", ts+"/api/help", nil)
	if res.StatusCode != 204 {
		t.Fatal(res.StatusCode)
	}
	if closed != 1 || helped != 1 {
		t.Fatal(closed, helped)
	}
}

func TestViewOpen(t *testing.T) {
	s, ts := testSrv(t)
	var got []string
	s.openView = func(surface, path string) { got = append(got, surface) }
	res, _ := doJSON(t, "POST", ts+"/api/view/open", map[string]any{"surface": "triggers"})
	if res.StatusCode != 204 {
		t.Fatal(res.StatusCode)
	}
	res, _ = doJSON(t, "POST", ts+"/api/view/open", map[string]any{"surface": "overlay"})
	if res.StatusCode != 204 {
		t.Fatal(res.StatusCode)
	}
	res, b := doJSON(t, "POST", ts+"/api/view/open", map[string]any{"surface": "nope"})
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode, string(b))
	}
	if len(got) != 2 || got[0] != "triggers" || got[1] != "overlay" {
		t.Fatal(got)
	}
}

func TestViewBrowser(t *testing.T) {
	s, ts := testSrv(t)
	var got []string
	s.openBrowser = func(url string) { got = append(got, url) }
	res, _ := doJSON(t, "POST", ts+"/api/view/browser", map[string]any{"surface": "composer"})
	if res.StatusCode != 204 {
		t.Fatal(res.StatusCode)
	}
	res, b := doJSON(t, "POST", ts+"/api/view/browser", map[string]any{"surface": "nope"})
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode, string(b))
	}
	if len(got) != 1 || !strings.HasSuffix(got[0], "/composer/") {
		t.Fatal(got)
	}
}

func TestEnabledPut(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	doJSON(t, "PUT", ts+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "Logo", "x": 100, "y": 40, "w": 320, "h": 180, "z": 1,
		"media_kind": "image", "media_path": "logo.png", "playback": "once", "volume": 100, "enabled": false,
	})
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "logo" && m["enabled"] != false {
			t.Fatal(m["enabled"])
		}
	}
	res, _ := doJSON(t, "POST", ts+"/api/popup/logo", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode)
	}
}

func TestSharedBanner(t *testing.T) {
	_, ts := testSrv(t)
	res, err := http.Get(ts + "/shared/banner.css")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
}

func TestTriggersPage(t *testing.T) {
	_, ts := testSrv(t)
	res, err := http.Get(ts + "/triggers/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	b, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(b), "Triggers | Hesh Ups") {
		t.Fatal("missing triggers html")
	}
	jsRes, err := http.Get(ts + "/triggers/app.js")
	if err != nil {
		t.Fatal(err)
	}
	defer jsRes.Body.Close()
	js, _ := io.ReadAll(jsRes.Body)
	if !strings.Contains(string(js), "copy_update") || !strings.Contains(string(js), "Copy update URL") || !strings.Contains(string(js), "heshPopupPost") {
		t.Fatal("triggers must copy and POST update")
	}
	if !strings.Contains(string(js), "link-f") || !strings.Contains(string(js), "link-s") {
		t.Fatal("copy fire and stop icons")
	}
	menuRes, err := http.Get(ts + "/shared/menu.js")
	if err != nil {
		t.Fatal(err)
	}
	defer menuRes.Body.Close()
	menu, _ := io.ReadAll(menuRes.Body)
	if !strings.Contains(string(menu), "heshPopupPost") || !strings.Contains(string(menu), "heshPopupAbs") {
		t.Fatal("popup posts must stay on this origin")
	}
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	for _, path := range []string{"/triggers", "/board", "/board/"} {
		redir, err := c.Get(ts + path)
		if err != nil {
			t.Fatal(path, err)
		}
		if redir.StatusCode != http.StatusMovedPermanently {
			t.Fatal(path, redir.StatusCode)
		}
		redir.Body.Close()
	}
}

func TestSlotOffCanvas(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/hang", map[string]any{
		"id": "hang", "label": "Hang", "x": -40, "y": -20, "w": 2400, "h": 1400, "z": 1,
		"media_kind": "text", "text_template": "Hang", "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatalf("put off-canvas %d %s", res.StatusCode, b)
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	found := false
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] != "hang" {
			continue
		}
		found = true
		if m["x"] != float64(-40) || m["y"] != float64(-20) || m["w"] != float64(2400) || m["h"] != float64(1400) {
			t.Fatalf("off-canvas box %+v", m)
		}
	}
	if !found {
		t.Fatal("hang missing")
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/hang/duplicate", nil)
	if res.StatusCode != 200 {
		t.Fatalf("duplicate off-canvas %d %s", res.StatusCode, b)
	}
	var cp Slot
	if json.Unmarshal(b, &cp) != nil || cp.X != -16 || cp.Y != 4 || cp.W != 2400 || cp.H != 1400 {
		t.Fatalf("duplicate kept canvas clamp %+v", cp)
	}
}

func TestExclusiveKinds(t *testing.T) {
	_, ts := testSrv(t)
	res, _ := doJSON(t, "PUT", ts+"/api/slots/bad", map[string]any{
		"id": "bad", "label": "b", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "none", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 400 {
		t.Fatal("none should 400", res.StatusCode)
	}
	res, b := doJSON(t, "PUT", ts+"/api/slots/img", map[string]any{
		"id": "img", "label": "i", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "image", "media_path": "", "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal("image draft", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/img", nil)
	if res.StatusCode != 400 {
		t.Fatal("fire empty image", res.StatusCode, string(b))
	}
}

func TestGroupSkipsEmptyMedia(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/box", map[string]any{
		"id": "box", "label": "Box", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true,
	})
	doJSON(t, "PUT", ts+"/api/slots/box-1", map[string]any{
		"id": "box-1", "label": "pic", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "image", "media_path": "", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "box",
	})
	res, b := doJSON(t, "POST", ts+"/api/popup/box", nil)
	if res.StatusCode != 400 {
		t.Fatal("only empty media", res.StatusCode, string(b))
	}
	doJSON(t, "PUT", ts+"/api/slots/box-2", map[string]any{
		"id": "box-2", "label": "t", "x": 10, "y": 10, "w": 80, "h": 40, "z": 1,
		"media_kind": "text", "text_template": "Hi", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "box",
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/box", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	mem, _ := show["members"].([]any)
	if len(mem) != 1 {
		t.Fatalf("members %v", show["members"])
	}
}

func TestGroupFire(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/raid", map[string]any{
		"id": "raid", "label": "Raid", "x": 10, "y": 10, "w": 400, "h": 200, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/raid", nil)
	if res.StatusCode != 400 {
		t.Fatal("empty group", res.StatusCode, string(b))
	}
	doJSON(t, "PUT", ts+"/api/slots/raid-t", map[string]any{
		"id": "raid-t", "label": "t", "x": 0, "y": 0, "w": 100, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi {user}", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "raid", "theme": "lcd-glass",
	})
	res, b = doJSON(t, "POST", ts+"/api/popup/raid-t?user=Ada", nil)
	if res.StatusCode != 404 {
		t.Fatal("child fire", res.StatusCode, string(b))
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/raid?user=Ada", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	if show["media_kind"] != "group" {
		t.Fatal(show)
	}
	mem, _ := show["members"].([]any)
	if len(mem) != 1 {
		t.Fatalf("members %v", show["members"])
	}
	m0 := mem[0].(map[string]any)
	if m0["text"] != "Hi Ada" || m0["theme"] != "lcd-glass" {
		t.Fatal(m0)
	}
	doJSON(t, "POST", ts+"/api/popup/raid/stop", nil)
	stop := readType(t, c, "stop", 2*time.Second)
	if stop["slot"] != "raid" {
		t.Fatal(stop)
	}
}

func TestGroupRules(t *testing.T) {
	_, ts := testSrv(t)
	put := func(body map[string]any) {
		t.Helper()
		id := body["id"].(string)
		res, b := doJSON(t, "PUT", ts+"/api/slots/"+id, body)
		if res.StatusCode != 200 {
			t.Fatalf("put %s %d %s", id, res.StatusCode, b)
		}
	}
	put(map[string]any{
		"id": "raid", "label": "Raid", "x": 0, "y": 0, "w": 400, "h": 200, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true,
	})
	res, b := doJSON(t, "PUT", ts+"/api/slots/inner", map[string]any{
		"id": "inner", "label": "Inner", "x": 0, "y": 0, "w": 80, "h": 40, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true,
		"parent_id": "raid",
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "nested group") {
		t.Fatalf("nested %d %s", res.StatusCode, b)
	}
	put(map[string]any{
		"id": "raid-a", "label": "a", "x": 0, "y": 0, "w": 80, "h": 40, "z": 2,
		"media_kind": "text", "text_template": "Hi {user}", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "raid",
	})
	put(map[string]any{
		"id": "raid-b", "label": "b", "x": 0, "y": 40, "w": 80, "h": 40, "z": 1,
		"media_kind": "text", "text_template": "{user} tipped {amount}", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "raid",
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/raid?user=Ada&amount=500", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	mem, _ := show["members"].([]any)
	got := map[string]string{}
	for _, raw := range mem {
		m := raw.(map[string]any)
		got[m["id"].(string)] = m["text"].(string)
	}
	if got["raid-a"] != "Hi Ada" || got["raid-b"] != "Ada tipped 500" {
		t.Fatalf("members %v", got)
	}
}

func TestGroupEnded(t *testing.T) {
	s, ts := testSrv(t)
	os.WriteFile(filepath.Join(s.mediaDir, "clip.webm"), []byte("x"), 0644)
	doJSON(t, "PUT", ts+"/api/slots/raid", map[string]any{
		"id": "raid", "label": "Raid", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true,
	})
	doJSON(t, "PUT", ts+"/api/slots/raid-v", map[string]any{
		"id": "raid-v", "label": "v", "x": 0, "y": 0, "w": 80, "h": 40, "z": 1,
		"media_kind": "video", "media_path": "clip.webm", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "raid",
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/raid", nil)
	show := readType(t, c, "show", 2*time.Second)
	seq := int(show["seq"].(float64))
	_ = c.Write(context.Background(), websocket.MessageText, []byte(`{"type":"ended","slot":"raid","seq":`+itoa(seq)+`}`))
	readType(t, c, "stop", 2*time.Second)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	if slotVisible(st, "raid") {
		t.Fatal("group ended did not stop")
	}
}

func TestUpdateMediaVolume(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	if err := os.WriteFile(filepath.Join(s.mediaDir, "alt.png"), png1x1, 0644); err != nil {
		t.Fatal(err)
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	show := readType(t, c, "show", 2*time.Second)
	seq := show["seq"]
	res, b := doJSON(t, "POST", ts+"/api/popup/logo/update?media=alt.png&volume=40", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	up := readType(t, c, "update", 2*time.Second)
	if up["media_url"] != "/media/alt.png" {
		t.Fatal(up)
	}
	if vol, _ := up["volume"].(float64); vol != 40 || up["seq"] != seq {
		t.Fatal(up)
	}
}

func TestGroupUpdate(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/raid", map[string]any{
		"id": "raid", "label": "Raid", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true,
	})
	doJSON(t, "PUT", ts+"/api/slots/raid-t", map[string]any{
		"id": "raid-t", "label": "t", "x": 0, "y": 0, "w": 80, "h": 40, "z": 1,
		"media_kind": "text", "text_template": "Hi {user}", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "raid",
	})
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/raid?user=Ada", nil)
	show := readType(t, c, "show", 2*time.Second)
	seq := show["seq"]
	res, b := doJSON(t, "POST", ts+"/api/popup/raid/update?user=Bea", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	up := readType(t, c, "update", 2*time.Second)
	if up["seq"] != seq {
		t.Fatal(up)
	}
	mem, _ := up["members"].([]any)
	if len(mem) != 1 || mem[0].(map[string]any)["text"] != "Hi Bea" {
		t.Fatal(up)
	}
}

func TestGroupSticky(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "t.sqlite")
	s, err := NewServer(db, "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	ts, stop := serveTest(t, s)
	doJSON(t, "PUT", ts+"/api/slots/raid", map[string]any{
		"id": "raid", "label": "Raid", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true,
	})
	doJSON(t, "PUT", ts+"/api/slots/raid-t", map[string]any{
		"id": "raid-t", "label": "t", "x": 0, "y": 0, "w": 80, "h": 40, "z": 1,
		"media_kind": "text", "text_template": "Hi {user}", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "raid",
	})
	doJSON(t, "POST", ts+"/api/popup/raid?user=Ada", nil)
	stop()
	s.Close()

	s2, err := NewServer(db, "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	ts2, stop2 := serveTest(t, s2)
	defer func() { stop2(); s2.Close() }()
	var st map[string]any
	getJSON(t, ts2, "/api/state", &st)
	if !slotVisible(st, "raid") {
		t.Fatal("sticky group not restored")
	}
	c := wsDial(t, ts2)
	readType(t, c, "config", 2*time.Second)
	snap := readType(t, c, "snapshot", 2*time.Second)
	found := false
	for _, raw := range snap["visible"].([]any) {
		v := raw.(map[string]any)
		if v["id"] != "raid" {
			continue
		}
		found = true
		mem, _ := v["members"].([]any)
		if len(mem) != 1 || mem[0].(map[string]any)["text"] != "Hi Ada" {
			t.Fatal(v)
		}
	}
	if !found {
		t.Fatal(snap)
	}
}

func TestSchemaV1Migrate(t *testing.T) {
	dir := t.TempDir()
	dbp := filepath.Join(dir, "old.sqlite")
	db, err := sql.Open("sqlite", dbp+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
		`CREATE TABLE slots (
			id TEXT PRIMARY KEY, label TEXT NOT NULL, x INTEGER NOT NULL, y INTEGER NOT NULL,
			w INTEGER NOT NULL, h INTEGER NOT NULL, z INTEGER NOT NULL DEFAULT 0,
			media_kind TEXT NOT NULL, media_path TEXT NOT NULL DEFAULT '',
			text_template TEXT NOT NULL DEFAULT '', playback TEXT NOT NULL DEFAULT 'once',
			duration_ms INTEGER, volume INTEGER NOT NULL DEFAULT 100,
			enabled INTEGER NOT NULL DEFAULT 1, css_class TEXT)`,
		`CREATE TABLE event_log (id INTEGER PRIMARY KEY AUTOINCREMENT, ts TEXT NOT NULL, action TEXT NOT NULL, slot_id TEXT, detail TEXT NOT NULL DEFAULT '', result TEXT NOT NULL)`,
		`CREATE TABLE visible (slot_id TEXT PRIMARY KEY, seq INTEGER NOT NULL, text TEXT NOT NULL DEFAULT '', media_kind TEXT NOT NULL, media_path TEXT NOT NULL DEFAULT '')`,
		`INSERT INTO settings(key,value) VALUES('schema_version','1')`,
		`INSERT INTO slots(id,label,x,y,w,h,z,media_kind,media_path,text_template,playback,volume,enabled) VALUES('old','Old',0,0,40,40,0,'none','','Hi','once',100,1)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	db.Close()
	s, err := NewServer(dbp, "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	sl, ok := s.getSlot("old")
	if !ok || sl.MediaKind != "text" || sl.Theme != "plain" {
		t.Fatalf("%v %v", ok, sl)
	}
	if s.setting("schema_version") != "9" {
		t.Fatal(s.setting("schema_version"))
	}
	if s.setting("active_collection") != "main" {
		t.Fatal(s.setting("active_collection"))
	}
	if sl.Look.Fit != "shrink" || sl.Look.Motion != "fade" {
		t.Fatalf("look %#v", sl.Look)
	}
}

func TestSchemaPartialMigrate(t *testing.T) {
	dir := t.TempDir()
	dbp := filepath.Join(dir, "old.sqlite")
	db, err := sql.Open("sqlite", dbp+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
		`CREATE TABLE slots (
			id TEXT PRIMARY KEY, label TEXT NOT NULL, x INTEGER NOT NULL, y INTEGER NOT NULL,
			w INTEGER NOT NULL, h INTEGER NOT NULL, z INTEGER NOT NULL DEFAULT 0,
			media_kind TEXT NOT NULL, media_path TEXT NOT NULL DEFAULT '',
			text_template TEXT NOT NULL DEFAULT '', playback TEXT NOT NULL DEFAULT 'once',
			duration_ms INTEGER, volume INTEGER NOT NULL DEFAULT 100,
			enabled INTEGER NOT NULL DEFAULT 1, css_class TEXT,
			parent_id TEXT NOT NULL DEFAULT '')`,
		`CREATE TABLE event_log (id INTEGER PRIMARY KEY AUTOINCREMENT, ts TEXT NOT NULL, action TEXT NOT NULL, slot_id TEXT, detail TEXT NOT NULL DEFAULT '', result TEXT NOT NULL)`,
		`CREATE TABLE visible (slot_id TEXT PRIMARY KEY, seq INTEGER NOT NULL, text TEXT NOT NULL DEFAULT '', media_kind TEXT NOT NULL, media_path TEXT NOT NULL DEFAULT '')`,
		`INSERT INTO settings(key,value) VALUES('schema_version','1')`,
		`INSERT INTO slots(id,label,x,y,w,h,z,media_kind,text_template,playback,volume,enabled,parent_id) VALUES('old','Old',0,0,40,40,0,'text','Hi','once',100,1,'')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	db.Close()
	s, err := NewServer(dbp, "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.setting("schema_version") != "9" {
		t.Fatal(s.setting("schema_version"))
	}
	if _, ok := s.getSlot("old"); !ok {
		t.Fatal("slot lost")
	}
}

func TestObsKickOnSettings(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/settings", map[string]string{"obs_password": "x"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
}

func TestLookRoundtrip(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "Thanks {user}!", "playback": "once",
		"volume": 100, "enabled": true,
		"look": map[string]any{"font": "oswald", "font_size": 40, "font_weight": 700, "fill": "#ff0", "stroke": "#000", "stroke_w": 0, "align": "left", "v_align": "bottom", "fit": "ellipsis", "motion": "slide"},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var st struct {
		Slots []Slot `json:"slots"`
	}
	getJSON(t, ts, "/api/state", &st)
	if len(st.Slots) != 1 || st.Slots[0].Look.Font != "oswald" || st.Slots[0].Look.FontSize != 40 || st.Slots[0].Look.StrokeW != 0 || st.Slots[0].Look.VAlign != "bottom" || st.Slots[0].Look.Motion != "slide" ||
		st.Slots[0].Look.MotionOut != "slide" || st.Slots[0].Look.MotionMS != 200 || st.Slots[0].Look.MotionFrom != "bottom" || st.Slots[0].Look.MotionTo != "bottom" {
		t.Fatalf("%+v", st.Slots)
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	show := readType(t, c, "show", 2*time.Second)
	lk, _ := show["look"].(map[string]any)
	if lk["align"] != "left" || lk["v_align"] != "bottom" || lk["fit"] != "ellipsis" || lk["font"] != "oswald" ||
		lk["motion_out"] != "slide" || lk["motion_ms"] != float64(200) || lk["motion_from"] != "bottom" || lk["motion_to"] != "bottom" {
		t.Fatal(show)
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"font": "comic-sans"},
	})
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"v_align": "center"},
	})
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"motion": "zoom"},
	})
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"motion": "pop", "motion_out": "slide", "motion_ms": 0, "motion_from": "left", "motion_to": "top"},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	if st.Slots[0].Look.Motion != "pop" || st.Slots[0].Look.MotionOut != "slide" || st.Slots[0].Look.MotionMS != 0 || st.Slots[0].Look.MotionFrom != "left" || st.Slots[0].Look.MotionTo != "top" {
		t.Fatalf("motion knobs %+v", st.Slots[0].Look)
	}
	for _, bad := range []map[string]any{
		{"motion_out": "zoom"},
		{"motion_ms": 2001},
		{"motion_from": "up"},
		{"motion_to": "down"},
	} {
		res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
			"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
			"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
			"look": bad,
		})
		if res.StatusCode != 400 {
			t.Fatal(bad, res.StatusCode, string(b))
		}
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"mark": "#ee6b6b"},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	if st.Slots[0].Look.Mark != "#ee6b6b" {
		t.Fatalf("mark %+v", st.Slots[0].Look)
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"mark": "#008080"},
	})
	if res.StatusCode != 400 {
		t.Fatal("grid teal is not a plot mark", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"shadow": "#abc", "shadow_w": 8},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	if st.Slots[0].Look.Shadow != "#abc" || st.Slots[0].Look.ShadowW != 8 || !strings.Contains(string(b), `"shadow":"#abc"`) || !strings.Contains(string(b), `"shadow_w":8`) {
		t.Fatal("shadow roundtrip", string(b), st.Slots[0].Look)
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"shadow": "#abc", "shadow_w": 0},
	})
	if res.StatusCode != 200 || strings.Contains(string(b), `"shadow"`) || strings.Contains(string(b), `"shadow_w"`) {
		t.Fatal("shadow_w 0 stores no shadow", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "x", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"shadow": "red", "shadow_w": 4},
	})
	if res.StatusCode != 400 {
		t.Fatal("bad shadow color", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "Logo", "x": 100, "y": 40, "w": 320, "h": 180, "z": 1,
		"media_kind": "image", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"shadow": "#abc", "shadow_w": 8},
	})
	if res.StatusCode != 200 || strings.Contains(string(b), `"shadow"`) || strings.Contains(string(b), `"shadow_w"`) {
		t.Fatal("image drops shadow", res.StatusCode, string(b))
	}
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, `"Shadow"`) || !strings.Contains(js, `"Shadow w"`) {
		t.Fatal("composer Shadow")
	}
	lookJS := mustRead(t, "web/shared/look.js")
	wrapAt := strings.Index(lookJS, "      wrapTicker(t);")
	painted := wrapAt >= 0 && strings.HasPrefix(strings.TrimLeft(lookJS[wrapAt+len("      wrapTicker(t);"):], " \t\r\n"), "paintTextShadow(t, look)")
	if !strings.Contains(lookJS, "text-shadow") || !strings.Contains(lookJS, "shadow_w") || !strings.Contains(lookJS, `querySelectorAll(".ticker-copy")`) || !painted {
		t.Fatal("look.js shadow")
	}
}

func TestConfettiSlot(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/pop", map[string]any{
		"id": "pop", "label": "Pop", "x": 400, "y": 800, "w": 320, "h": 180, "z": 1,
		"media_kind": "confetti", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"spread": 180, "colors": []string{"#EE6B6B", "#5aa8e8"}},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var saved Slot
	if json.Unmarshal(b, &saved) != nil || saved.MediaKind != "confetti" || saved.Look.Spread != 180 ||
		saved.Look.Aim != 270 || saved.Look.Density != 80 || saved.Look.Speed != 900 || saved.Look.Size != 10 ||
		len(saved.Look.Colors) != 2 || saved.Look.Colors[0] != "#ee6b6b" {
		t.Fatalf("%s", b)
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/pop", map[string]any{
		"id": "pop", "label": "Pop", "x": 400, "y": 800, "w": 320, "h": 180, "z": 1,
		"media_kind": "confetti", "playback": "once", "enabled": true,
		"look": map[string]any{"aim": 0, "spread": 180, "colors": []string{"#ee6b6b", "#5aa8e8"}},
	})
	if res.StatusCode != 200 || json.Unmarshal(b, &saved) != nil || saved.Look.Aim != 0 {
		t.Fatal("aim 0 is right", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/pop", map[string]any{
		"id": "pop", "label": "Pop", "x": 400, "y": 800, "w": 320, "h": 180, "z": 1,
		"media_kind": "confetti", "playback": "once", "enabled": true,
		"look": map[string]any{"spread": 181},
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "spread") {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/pop", map[string]any{
		"id": "pop", "label": "Pop", "x": 400, "y": 800, "w": 320, "h": 180, "z": 1,
		"media_kind": "confetti", "playback": "once", "enabled": true,
		"look": map[string]any{"colors": []string{"red"}},
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "color") {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/box", map[string]any{
		"id": "box", "label": "Box", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/pop", map[string]any{
		"id": "pop", "label": "Pop", "x": 0, "y": 0, "w": 10, "h": 10, "z": 1,
		"media_kind": "confetti", "playback": "once", "enabled": true, "parent_id": "box",
	})
	if res.StatusCode != 400 {
		t.Fatal("confetti in a group", res.StatusCode, string(b))
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/pop", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	lk, _ := show["look"].(map[string]any)
	if show["media_kind"] != "confetti" || show["media_url"] != "" || lk["spread"] != float64(180) {
		t.Fatal(show)
	}
}

func TestSmokeSlot(t *testing.T) {
	s, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/plume", map[string]any{
		"id": "plume", "label": "Plume", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "smoke", "playback": "once", "enabled": true,
		"look": map[string]any{
			"aim": 0, "spread": 90, "density": 12, "speed": 400, "size": 8,
			"width": 0, "turbulence": 0, "lifetime": 6,
			"colors": []string{"#EE6B6B", "#5aa8e8"}, "opacity": 40,
		},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var saved Slot
	if json.Unmarshal(b, &saved) != nil || saved.MediaKind != "smoke" || saved.MediaPath != "" ||
		saved.Look.Aim != 0 || saved.Look.Spread != 0 || saved.Look.Density != 12 ||
		saved.Look.Speed != 0 || saved.Look.Size != 100 ||
		saved.Look.Width != 0 || saved.Look.Turbulence != 0 || saved.Look.Lifetime != 6 ||
		len(saved.Look.Colors) != 2 || saved.Look.Colors[0] != "#ee6b6b" ||
		saved.Look.Opacity != 100 || strings.Contains(string(b), `"opacity"`) ||
		strings.Contains(string(b), `"aim"`) || strings.Contains(string(b), `"spread"`) {
		t.Fatal("smoke look", string(b))
	}
	oldLook := `{"aim":270,"spread":50,"density":80,"speed":900,"size":10,"colors":["#ee6b6b","#e09a4a","#b4c84a","#4ec99a","#5aa8e8","#7a8cf0","#b67ae8","#e87ab0"]}`
	if _, err := s.db.Exec(`UPDATE slots SET look=? WHERE id=?`, oldLook, "plume"); err != nil {
		t.Fatal(err)
	}
	var st struct {
		Slots []Slot `json:"slots"`
	}
	getJSON(t, ts, "/api/state", &st)
	var plume Slot
	for _, sl := range st.Slots {
		if sl.ID == "plume" {
			plume = sl
		}
	}
	if plume.Look.Size != 100 || plume.Look.Width != 60 || plume.Look.Turbulence != 30 || plume.Look.Lifetime != 4 ||
		len(plume.Look.Colors) != 1 || plume.Look.Colors[0] != "#d8d8d8" || plume.Look.Aim != 0 || plume.Look.Speed != 0 {
		t.Fatalf("old smoke look %+v", plume.Look)
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/box", map[string]any{
		"id": "box", "label": "Box", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/plume", map[string]any{
		"id": "plume", "label": "Plume", "x": 0, "y": 0, "w": 10, "h": 10, "z": 1,
		"media_kind": "smoke", "playback": "once", "enabled": true, "parent_id": "box",
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "invalid parent") {
		t.Fatal("smoke in a group", res.StatusCode, string(b))
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/plume", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	lk, _ := show["look"].(map[string]any)
	cols, _ := lk["colors"].([]any)
	if show["media_kind"] != "smoke" || show["media_url"] != "" || lk["size"] != float64(100) ||
		lk["width"] != float64(60) || lk["turbulence"] != float64(30) || len(cols) != 1 || cols[0] != "#d8d8d8" {
		t.Fatal(show)
	}
	html := mustRead(t, "web/composer/index.html")
	if !strings.Contains(html, `data-add-kind="smoke"`) || !strings.Contains(html, `aria-label="smoke"`) {
		t.Fatal("add smoke")
	}
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, `inspSec("smoke", "Smoke"`) {
		t.Fatal("Smoke section")
	}
	smk := js[strings.Index(js, "function smokeLook("):strings.Index(js, "function clampPoint(")]
	if !strings.Contains(smk, "MARKS") || !strings.Contains(smk, `#d8d8d8`) {
		t.Fatal("old smoke palette")
	}
	if strings.Contains(js, "placeSmokeHost") {
		t.Fatal("smoke preview still boxes the cloud")
	}
	prev := js[strings.Index(js, "function startSmokePreview("):strings.Index(js, "var heartsRun")]
	if !strings.Contains(prev, "fxLayer()") || !strings.Contains(prev, "state.canvas.w") || !strings.Contains(prev, "x: s.x") {
		t.Fatal("smoke preview misses the canvas")
	}
	if strings.Contains(js, "smokeSpent") {
		t.Fatal("smoke preview timer fights the slot")
	}
	if !strings.Contains(js, "stopOrphanSmoke") || !strings.Contains(js, "stopSmokePreview(sl.id)") {
		t.Fatal("composer leaves a smoke cloud after trash or Stop all")
	}
	if !strings.Contains(js, `sliderRow("f-width", "Width"`) || !strings.Contains(js, `sliderRow("f-turbulence", "Turbulence"`) ||
		!strings.Contains(js, `sliderRow("f-lifetime", "Lifetime"`) || strings.Contains(js[strings.Index(js, `inspSec("smoke"`):strings.Index(js, `inspSec("hearts"`)], `f-aim`) {
		t.Fatal("smoke inspector")
	}
	spot := js[strings.Index(js, "function smokeSpotD("):strings.Index(js, "function cannonNode(")]
	if !strings.Contains(spot, "lk.width * lk.size / 100") || !strings.Contains(spot, `M 4 50 A 46 46 0 0 1 96 50 Z`) ||
		strings.Contains(spot, `M 4 50 A 46 46 0 0 0 96 50 Z`) || strings.Contains(spot, `<circle class="spot-ring"`) {
		t.Fatal("smoke mark is not a half-circle sized by Width and Size")
	}
	if !strings.Contains(js, `name.style.bottom = "calc(" + (smokeSpotD(s) / 2 + 6)`) {
		t.Fatal("smoke name sits on the confetti offset")
	}
	mot := strings.Index(js, "var motionInner")
	play := strings.Index(js, `id="motion-play">Play<`)
	if mot < 0 || play < mot || !strings.Contains(js[mot:play], `kind === "smoke"`) {
		t.Fatal("smoke motion has Play")
	}
	ov := mustRead(t, "web/overlay/app.js")
	sm := strings.Index(ov, "function mountSmoke(")
	flat := strings.Index(ov, "function flatMedia(")
	if sm < 0 || flat < sm || strings.Contains(strings.ToLower(ov[sm:flat]), "pixi") {
		t.Fatal("smoke loads pixi")
	}
	if strings.Contains(strings.ToLower(mustRead(t, "web/shared/smoke.js")), "pixi") {
		t.Fatal("smoke loads pixi")
	}
	cfg := ov[strings.Index(ov, `msg.type === "config"`):strings.Index(ov, `msg.type === "snapshot"`)]
	if !strings.Contains(cfg, "_smokeStop") {
		t.Fatal("dropping a smoke slot leaves the cloud running")
	}
	if !strings.Contains(mustRead(t, "web/triggers/app.js"), `media_kind === "smoke"`) || !strings.Contains(mustRead(t, "web/triggers/app.js"), `return "cloud-fog"`) {
		t.Fatal("triggers smoke icon")
	}
	if !strings.Contains(html, `icons.svg#tabler-cloud-fog`) || !strings.Contains(js, `return "cloud-fog"`) || !strings.Contains(mustRead(t, "web/composer/icons.svg"), `id="tabler-cloud-fog"`) {
		t.Fatal("smoke icon")
	}
}

func TestWashSlot(t *testing.T) {
	s, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/field", map[string]any{
		"id": "field", "label": "Field", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "wash", "enabled": true,
		"look": map[string]any{"opacity": 40, "primary": "#112233", "accent": "#aabbcc"},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var saved Slot
	if json.Unmarshal(b, &saved) != nil || saved.MediaKind != "wash" || saved.MediaPath != "" ||
		saved.Theme != "drift" || saved.Playback != "loop" ||
		saved.Look.Opacity != 40 || saved.Look.Primary != "#112233" || saved.Look.Accent != "#aabbcc" {
		t.Fatal("wash save", string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/field", map[string]any{
		"id": "field", "label": "Field", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "wash", "theme": "no-such", "enabled": true,
	})
	if res.StatusCode != 400 {
		t.Fatal("unknown wash", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/box", map[string]any{
		"id": "box", "label": "Box", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/field", map[string]any{
		"id": "field", "label": "Field", "x": 0, "y": 0, "w": 10, "h": 10, "z": 1,
		"media_kind": "wash", "enabled": true, "parent_id": "box",
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "invalid parent") {
		t.Fatal("wash in a group", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/field", map[string]any{
		"id": "field", "label": "Field", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "wash", "theme": "drift", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/field", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	if show["media_kind"] != "wash" || show["media_url"] != "" || show["theme"] != "drift" {
		t.Fatal(show)
	}
	html := mustRead(t, "web/composer/index.html")
	if !strings.Contains(html, `data-add-kind="wash"`) || !strings.Contains(html, `aria-label="wash"`) || !strings.Contains(html, "A moving field") {
		t.Fatal("add wash")
	}
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, `inspSec("wash", "Wash"`) || !strings.Contains(js, `menuRow("f-wash", "Wash"`) {
		t.Fatal("Wash section")
	}
	if !strings.Contains(js, `kind === "wash" ? "drift"`) || !strings.Contains(js, `duration_ms: kind === "wash" || kind === "spin" ? null`) {
		t.Fatal("wash add defaults")
	}
	wipe := strings.Index(js, `boxes.innerHTML = ""`)
	if wipe < 0 || !strings.Contains(js[wipe-120:wipe], "stopWashes(el)") {
		t.Fatal("composer wash stop before wipe")
	}
	washBlock := js[strings.Index(js, `el.setAttribute("data-wash"`):]
	if strings.Index(washBlock, "applyLook(fill, s.look)") < 0 || strings.Index(washBlock, "startWash(el)") < strings.Index(washBlock, "applyLook(fill, s.look)") {
		t.Fatal("wash colors before start")
	}
	mot := strings.Index(js, "var motionInner")
	play := strings.Index(js, `id="motion-play">Play<`)
	if mot < 0 || play < mot || !strings.Contains(js[mot:play], `kind === "wash"`) {
		t.Fatal("wash motion has Play")
	}
	ov := mustRead(t, "web/overlay/app.js")
	if !strings.Contains(ov, "function mountWash(") || !strings.Contains(ov, `data-wash`) {
		t.Fatal("overlay wash")
	}
	mount := ov[strings.Index(ov, "function mountWash("):]
	if strings.Index(mount, "applyLook(n, msg.look)") < 0 || strings.Index(mount, "startWash(n)") < strings.Index(mount, "applyLook(n, msg.look)") {
		t.Fatal("overlay wash colors before start")
	}
	if !strings.Contains(ov, `popup.classList.contains("is-on")`) || !strings.Contains(ov, `popup.getAttribute("data-wash") !== id`) {
		t.Fatal("wash pixi start after stop")
	}
	if !strings.Contains(mustRead(t, "web/triggers/app.js"), `media_kind === "wash"`) {
		t.Fatal("triggers wash icon")
	}
	if !strings.Contains(mustRead(t, "web/composer/icons.svg"), `id="tabler-ripple"`) {
		t.Fatal("wash icon")
	}
	raw, err := json.Marshal(colPack{
		Label: "Wash pack",
		Slots: []packSlot{{ID: "field", Label: "Field", MediaKind: "wash"}},
		Overlays: []packOv{{
			Label: "Main", CanvasW: 1920, CanvasH: 1080,
			Placements: []packPlace{{SlotID: "field", W: 320, H: 180, Enabled: true}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("collection.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodPost, ts+"/api/collections/import", &buf)
	imp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	impBody, _ := io.ReadAll(imp.Body)
	imp.Body.Close()
	if imp.StatusCode != 200 {
		t.Fatal("import wash", imp.StatusCode, string(impBody))
	}
	var imported Collection
	if json.Unmarshal(impBody, &imported) != nil || imported.ID == "" {
		t.Fatal(string(impBody))
	}
	var theme, playback string
	if err := s.db.QueryRow(`SELECT theme, playback FROM slots WHERE collection_id=? AND id=?`, imported.ID, "field").Scan(&theme, &playback); err != nil {
		t.Fatal(err)
	}
	if theme != "drift" || playback != "loop" {
		t.Fatal("import wash defaults", theme, playback)
	}
}

func TestSpinSlot(t *testing.T) {
	s, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/block", map[string]any{
		"id": "block", "label": "Block", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "spin", "media_path": "", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var saved Slot
	if json.Unmarshal(b, &saved) != nil || saved.MediaKind != "spin" || saved.MediaPath != "" ||
		saved.Look.Thickness != 18 || saved.Look.Spin != "y" || saved.Look.SpinSpeed != 70 {
		t.Fatal("spin save", string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/block", nil)
	if res.StatusCode != 400 || !strings.Contains(string(b), "empty_slot") {
		t.Fatal("empty spin fire", res.StatusCode, string(b))
	}
	if err := os.WriteFile(filepath.Join(s.mediaDir, "logo.png"), png1x1, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.mediaDir, "swap.png"), png1x1, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.mediaDir, "anim.gif"), []byte("GIF89a"), 0644); err != nil {
		t.Fatal(err)
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/block", map[string]any{
		"id": "block", "label": "Block", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "spin", "media_path": "logo.png", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	if json.Unmarshal(b, &saved) != nil || saved.MediaPath != "logo.png" {
		t.Fatal("spin path", string(b))
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/block", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	if show["media_kind"] != "spin" || show["media_url"] != "/media/logo.png" {
		t.Fatal(show)
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/block?media=swap.png", nil)
	if res.StatusCode != 200 {
		t.Fatal("swap", res.StatusCode, string(b))
	}
	show = readType(t, c, "show", 2*time.Second)
	if show["media_url"] != "/media/swap.png" {
		t.Fatal(show)
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/block?media=anim.gif", nil)
	if res.StatusCode != 400 || !strings.Contains(string(b), "bad_media") {
		t.Fatal("gif on spin", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/block", map[string]any{
		"id": "block", "label": "Block", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "spin", "media_path": "anim.gif", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "bad_media") {
		t.Fatal("put gif on spin", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/block", map[string]any{
		"id": "block", "label": "Block", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "spin", "media_path": "logo.png", "playback": "once", "enabled": true,
		"look": map[string]any{"thickness": 18, "spin": "still", "spin_speed": 0},
	})
	if res.StatusCode != 200 {
		t.Fatal("spin still", res.StatusCode, string(b))
	}
	if json.Unmarshal(b, &saved) != nil || saved.Look.Spin != "still" || saved.Look.SpinSpeed != 0 {
		t.Fatal("spin_speed 0 save", string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/block", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show = readType(t, c, "show", 2*time.Second)
	look, _ := show["look"].(map[string]any)
	if look == nil || look["spin"] != "still" {
		t.Fatal("show still", show)
	}
	if sp, ok := look["spin_speed"].(float64); !ok || sp != 0 {
		t.Fatal("show spin_speed 0", show["look"])
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/box", map[string]any{
		"id": "box", "label": "Box", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/block", map[string]any{
		"id": "block", "label": "Block", "x": 0, "y": 0, "w": 80, "h": 40, "z": 1,
		"media_kind": "spin", "media_path": "logo.png", "playback": "once", "enabled": true, "parent_id": "box",
	})
	if res.StatusCode != 200 {
		t.Fatal("spin in a group", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/block", map[string]any{
		"id": "block", "label": "Block", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "spin", "media_path": "logo.png", "playback": "once", "enabled": true,
		"look": map[string]any{"spin": "sideways"},
	})
	if res.StatusCode != 400 {
		t.Fatal("unknown look spin", res.StatusCode, string(b))
	}
	html := mustRead(t, "web/composer/index.html")
	if !strings.Contains(html, `data-add-kind="spin"`) || !strings.Contains(html, `aria-label="spin"`) || !strings.Contains(html, "A spinning block") {
		t.Fatal("add spin")
	}
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, `inspSec("spin", "Spin"`) || !strings.Contains(js, `sliderRow("f-thickness", "Thickness"`) {
		t.Fatal("Spin section")
	}
	if !strings.Contains(js, `A new spin starts with Duration blank.`) {
		t.Fatal("spin duration help")
	}
	if !strings.Contains(mustRead(t, "web/triggers/app.js"), `media_kind === "spin"`) || !strings.Contains(mustRead(t, "web/triggers/app.js"), `return "rotate-3d"`) {
		t.Fatal("triggers spin icon")
	}
	if !strings.Contains(mustRead(t, "web/composer/icons.svg"), `id="tabler-rotate-3d"`) {
		t.Fatal("spin icon")
	}
	if _, err := os.Stat("web/shared/vendor/three/LICENSE"); err != nil {
		t.Fatal("three LICENSE", err)
	}
	ovHTML := mustRead(t, "web/overlay/index.html")
	ovJS := mustRead(t, "web/overlay/app.js")
	spinJS := mustRead(t, "web/shared/spin.js")
	for _, src := range []string{ovHTML, ovJS, spinJS, html, js} {
		if strings.Contains(src, "cdn.") || strings.Contains(src, "unpkg.com") || strings.Contains(src, "jsdelivr") || strings.Contains(src, "cdnjs") {
			t.Fatal("CDN")
		}
	}
	if !strings.Contains(ovHTML, `/shared/spin.js`) || strings.Contains(ovHTML, "three.module.js") {
		t.Fatal("overlay loads spin.js, not Three up front")
	}
	if !strings.Contains(spinJS, "m.dispose") {
		t.Fatal("spin dispose materials")
	}
	gr, err := http.Get(ts + "/shared/vendor/three/three.module.js")
	if err != nil || gr.StatusCode != 200 {
		t.Fatal("three module", gr)
	}
	if ct := gr.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
		gr.Body.Close()
		t.Fatal("three module type", ct)
	}
	gr.Body.Close()
	gr, err = http.Get(ts + "/shared/vendor/three/three.core.js")
	if err != nil || gr.StatusCode != 200 {
		t.Fatal("three core", gr)
	}
	if ct := gr.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
		gr.Body.Close()
		t.Fatal("three core type", ct)
	}
	gr.Body.Close()
	gr, err = http.Get(ts + "/shared/spin.js")
	if err != nil || gr.StatusCode != 200 {
		t.Fatal("spin.js", gr)
	}
	gr.Body.Close()
}

func TestHeartsSlot(t *testing.T) {
	s, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/rise", map[string]any{
		"id": "rise", "label": "Rise", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "hearts", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var saved Slot
	if json.Unmarshal(b, &saved) != nil || saved.MediaKind != "hearts" || saved.MediaPath != "" ||
		len(saved.Look.HeartOn) != 0 || len(saved.Look.Hearts) != 1 ||
		saved.Look.Hearts[0].Fill != "#ee6b6b" ||
		saved.Look.Density != 16 || saved.Look.Speed != 480 || saved.Look.Size != 64 ||
		saved.Look.Opacity != 100 || strings.Contains(string(b), `"opacity"`) || strings.Contains(string(b), `"heart_on"`) ||
		strings.Contains(string(b), `"style"`) {
		t.Fatal("omitted hearts", string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/rise", map[string]any{
		"id": "rise", "label": "Rise", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "hearts", "playback": "once", "enabled": true,
		"look": map[string]any{
			"heart_on": []string{"slim", "round"},
			"opacity":  40,
			"aim":      90,
			"hearts": []map[string]any{
				{"fill": "#EE6B6B", "stroke": "#111111", "stroke_w": 0},
				{"fill": "#e87ab0", "stroke": "#ffffff", "stroke_w": 4},
				{"fill": "#b67ae8", "stroke": "#111111", "stroke_w": 20},
			},
		},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	if json.Unmarshal(b, &saved) != nil || len(saved.Look.HeartOn) != 0 ||
		len(saved.Look.Hearts) != 5 ||
		saved.Look.Hearts[0].Fill != "#e87ab0" ||
		saved.Look.Hearts[1].Fill != "#b67ae8" ||
		saved.Look.Hearts[2].Fill != "#ee6b6b" || saved.Look.Hearts[2].Stroke != "#111111" || saved.Look.Hearts[2].StrokeW != 0 ||
		saved.Look.Hearts[3].Fill != "#e87ab0" || saved.Look.Hearts[3].Stroke != "#ffffff" || saved.Look.Hearts[3].StrokeW != 4 ||
		saved.Look.Hearts[4].Fill != "#b67ae8" || saved.Look.Hearts[4].StrokeW != 20 ||
		saved.Look.Fill == "#ee6b6b" || saved.Look.StrokeW != 3 || saved.Look.Aim != 0 ||
		strings.Contains(string(b), `"opacity"`) || strings.Contains(string(b), `"aim"`) || strings.Contains(string(b), `"heart_on"`) ||
		strings.Contains(string(b), `"style"`) {
		t.Fatal("custom hearts", string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/rise", map[string]any{
		"id": "rise", "label": "Rise", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "hearts", "playback": "once", "enabled": true,
		"look": map[string]any{
			"hearts": []map[string]any{
				{"style": "classic", "fill": "#ee6b6b", "stroke": "#111111", "stroke_w": 0},
				{"style": "round", "fill": "#e87ab0", "stroke": "#111111", "stroke_w": 0},
				{"style": "slim", "fill": "#b67ae8", "stroke": "#111111", "stroke_w": 0},
				{"style": "classic", "fill": "#ee6b6b", "stroke": "#111111", "stroke_w": 0},
				{"style": "classic", "fill": "#ee6b6b", "stroke": "#111111", "stroke_w": 0},
				{"style": "classic", "fill": "#ee6b6b", "stroke": "#111111", "stroke_w": 0},
				{"style": "classic", "fill": "#ee6b6b", "stroke": "#111111", "stroke_w": 0},
			},
		},
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "heart") {
		t.Fatal("seventh heart", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/rise", map[string]any{
		"id": "rise", "label": "Rise", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "hearts", "playback": "once", "enabled": true,
		"look": map[string]any{
			"hearts": []map[string]any{
				{"style": "round", "fills": []string{"#EE6B6B", "#e87ab0", "#b67ae8"}, "dir": "left", "stroke": "#111111", "stroke_w": 2},
			},
		},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	if json.Unmarshal(b, &saved) != nil || len(saved.Look.Hearts) != 1 ||
		saved.Look.Hearts[0].Fill != "" ||
		len(saved.Look.Hearts[0].Fills) != 3 || saved.Look.Hearts[0].Fills[0] != "#ee6b6b" ||
		saved.Look.Hearts[0].Fills[2] != "#b67ae8" || saved.Look.Hearts[0].Dir != "left" ||
		saved.Look.Hearts[0].StrokeW != 2 || strings.Contains(string(b), `"fill":"#ee6b6b"`) ||
		strings.Contains(string(b), `"style"`) {
		t.Fatal("gradient heart", string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/rise", map[string]any{
		"id": "rise", "label": "Rise", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "hearts", "playback": "once", "enabled": true,
		"look": map[string]any{
			"hearts": []map[string]any{
				{"style": "classic", "fills": []string{"#ee6b6b", "#e87ab0", "#b67ae8", "#ffffff"}, "stroke": "#111111", "stroke_w": 0},
			},
		},
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "heart") {
		t.Fatal("fourth fill", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/rise", map[string]any{
		"id": "rise", "label": "Rise", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "hearts", "playback": "once", "enabled": true,
		"look": map[string]any{
			"hearts": []map[string]any{
				{"style": "blob", "fill": "#ee6b6b", "stroke": "#111111", "stroke_w": 0},
			},
		},
	})
	if res.StatusCode != 200 {
		t.Fatal("leftover heart style", res.StatusCode, string(b))
	}
	if json.Unmarshal(b, &saved) != nil || len(saved.Look.Hearts) != 1 ||
		saved.Look.Hearts[0].Fill != "#ee6b6b" || strings.Contains(string(b), `"style"`) {
		t.Fatal("leftover heart style", string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/rise", map[string]any{
		"id": "rise", "label": "Rise", "x": 40, "y": 50, "w": 300, "h": 160, "z": 1,
		"media_kind": "hearts", "playback": "once", "enabled": true,
		"look": map[string]any{
			"hearts": []map[string]any{
				{"style": "classic", "fills": []string{"#ee6b6b", "#e87ab0"}, "dir": "diagonal", "stroke": "#111111", "stroke_w": 0},
			},
		},
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "heart") {
		t.Fatal("bad heart dir", res.StatusCode, string(b))
	}
	oldLook := `{"heart_on":["slim","round"],"hearts":[{"fill":"#ee6b6b","stroke":"#111111","stroke_w":0}],"density":16,"speed":480,"size":64}`
	if _, err := s.db.Exec(`UPDATE slots SET look=? WHERE id=?`, oldLook, "rise"); err != nil {
		t.Fatal(err)
	}
	var st struct {
		Slots []Slot `json:"slots"`
	}
	getJSON(t, ts, "/api/state", &st)
	var rise Slot
	for _, sl := range st.Slots {
		if sl.ID == "rise" {
			rise = sl
		}
	}
	if len(rise.Look.HeartOn) != 0 || len(rise.Look.Hearts) != 3 ||
		rise.Look.Hearts[0].Fill != "#e87ab0" ||
		rise.Look.Hearts[1].Fill != "#b67ae8" ||
		rise.Look.Hearts[2].Fill != "#ee6b6b" {
		t.Fatal("old hearts on read", rise.Look)
	}
	wideLook := `{"hearts":[{"style":"classic","fill":"#ee6b6b","stroke":"#111111","stroke_w":99},{"style":"classic","fill":"#ee6b6b","stroke":"#111111","stroke_w":0},{"style":"classic","fill":"#ee6b6b","stroke":"#111111","stroke_w":0},{"style":"classic","fill":"#ee6b6b","stroke":"#111111","stroke_w":0},{"style":"classic","fill":"#ee6b6b","stroke":"#111111","stroke_w":0},{"style":"classic","fill":"#ee6b6b","stroke":"#111111","stroke_w":0},{"style":"classic","fill":"#ee6b6b","stroke":"#111111","stroke_w":0}],"density":999,"speed":480,"size":64}`
	if _, err := s.db.Exec(`UPDATE slots SET look=? WHERE id=?`, wideLook, "rise"); err != nil {
		t.Fatal(err)
	}
	getJSON(t, ts, "/api/state", &st)
	rise = Slot{}
	for _, sl := range st.Slots {
		if sl.ID == "rise" {
			rise = sl
		}
	}
	if len(rise.Look.Hearts) != 6 || rise.Look.Hearts[0].StrokeW != 20 || rise.Look.Density != 16 {
		t.Fatal("wide hearts on read", rise.Look)
	}
	fillLook := `{"hearts":[{"style":"classic","fills":["#ee6b6b","#e87ab0","#b67ae8","#ffffff"],"dir":"up","stroke":"#111111","stroke_w":0}],"density":16,"speed":480,"size":64}`
	if _, err := s.db.Exec(`UPDATE slots SET look=? WHERE id=?`, fillLook, "rise"); err != nil {
		t.Fatal(err)
	}
	getJSON(t, ts, "/api/state", &st)
	rise = Slot{}
	for _, sl := range st.Slots {
		if sl.ID == "rise" {
			rise = sl
		}
	}
	if len(rise.Look.Hearts) != 1 || len(rise.Look.Hearts[0].Fills) != 3 || rise.Look.Hearts[0].Fills[2] != "#b67ae8" {
		t.Fatal("fourth fill on read", rise.Look)
	}
	oddLook := `{"hearts":[{"style":"blob","fills":["#ee6b6b","#e87ab0"],"dir":"diagonal","stroke":"#111111","stroke_w":0}],"density":16,"speed":480,"size":64}`
	if _, err := s.db.Exec(`UPDATE slots SET look=? WHERE id=?`, oddLook, "rise"); err != nil {
		t.Fatal(err)
	}
	getJSON(t, ts, "/api/state", &st)
	rise = Slot{}
	for _, sl := range st.Slots {
		if sl.ID == "rise" {
			rise = sl
		}
	}
	if len(rise.Look.Hearts) != 1 || rise.Look.Hearts[0].Dir != "up" {
		t.Fatal("odd heart on read", rise.Look)
	}
	if _, err := s.db.Exec(`UPDATE slots SET look=? WHERE id=?`, oldLook, "rise"); err != nil {
		t.Fatal(err)
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/box", map[string]any{
		"id": "box", "label": "Box", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/rise", map[string]any{
		"id": "rise", "label": "Rise", "x": 0, "y": 0, "w": 10, "h": 10, "z": 1,
		"media_kind": "hearts", "playback": "once", "enabled": true, "parent_id": "box",
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "invalid parent") {
		t.Fatal("hearts in a group", res.StatusCode, string(b))
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/rise", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	lk, _ := show["look"].(map[string]any)
	fired, _ := lk["hearts"].([]any)
	if show["media_kind"] != "hearts" || show["media_url"] != "" || len(fired) != 3 || lk["heart_on"] != nil {
		t.Fatal("old hearts on fire", show)
	}
	h0, _ := fired[0].(map[string]any)
	h1, _ := fired[1].(map[string]any)
	h2, _ := fired[2].(map[string]any)
	if h0["style"] != nil || h0["fill"] != "#e87ab0" || h1["fill"] != "#b67ae8" || h2["fill"] != "#ee6b6b" {
		t.Fatal("old hearts on fire", show)
	}
	html := mustRead(t, "web/composer/index.html")
	if !strings.Contains(html, `data-add-kind="hearts"`) || !strings.Contains(html, `aria-label="hearts"`) || !strings.Contains(html, "They rise") {
		t.Fatal("add hearts")
	}
	js := mustRead(t, "web/composer/app.js")
	block := js[strings.Index(js, `if (kind === "hearts") {`):strings.Index(js, `if (kind === "emote") {`)]
	if strings.Contains(block, "data-heart-style") || strings.Contains(block, "heart-name") ||
		strings.Contains(block, `fieldRow("Shape"`) ||
		!strings.Contains(block, "Add heart") || !strings.Contains(block, "Remove heart") ||
		!strings.Contains(block, "heart-preview") ||
		!strings.Contains(block, `fieldRow("Fill"`) || !strings.Contains(block, "Direction") ||
		!strings.Contains(block, "data-heart-fill-add") {
		t.Fatal("hearts chrome")
	}
	fold := strings.Index(block, "data-heart-i")
	if fold < 0 || !strings.Contains(block[fold:], `colorRow("f-heart-`) || !strings.Contains(block[fold:], "-stroke") || strings.Contains(block, "heart-styles") {
		t.Fatal("heart card fill")
	}
	mot := strings.Index(js, "var motionInner")
	play := strings.Index(js, `id="motion-play">Play<`)
	if mot < 0 || play < mot || !strings.Contains(js[mot:play], `kind === "hearts"`) {
		t.Fatal("hearts motion has Play")
	}
	if !strings.Contains(js[mot:play], "when the hearts are gone") {
		t.Fatal("hearts motion copy")
	}
	ov := mustRead(t, "web/overlay/app.js")
	hm := strings.Index(ov, "function mountHearts(")
	flat := strings.Index(ov, "function flatMedia(")
	if hm < 0 || flat < hm || strings.Contains(strings.ToLower(ov[hm:flat]), "pixi") {
		t.Fatal("hearts loads pixi")
	}
	heartsJS := mustRead(t, "web/shared/hearts.js")
	if strings.Contains(strings.ToLower(heartsJS), "pixi") {
		t.Fatal("hearts loads pixi")
	}
	if !strings.Contains(heartsJS, "round-lobe") || !strings.Contains(heartsJS, "arcCubics") ||
		strings.Contains(heartsJS, "plump") || strings.Contains(heartsJS, "long tip") {
		t.Fatal("heart path")
	}
	if !strings.Contains(mustRead(t, "web/triggers/app.js"), `media_kind === "hearts"`) {
		t.Fatal("triggers hearts icon")
	}
	if !strings.Contains(mustRead(t, "web/composer/icons.svg"), `id="tabler-heart"`) {
		t.Fatal("heart icon")
	}
}

func TestLookThemeColors(t *testing.T) {
	_, ts := testSrv(t)
	put := func(look map[string]any) (*http.Response, []byte) {
		return doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
			"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
			"media_kind": "text", "text_template": "Hi", "playback": "once",
			"volume": 100, "enabled": true, "theme": "base", "look": look,
		})
	}
	res, b := put(map[string]any{"primary": "#aBc"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var st struct {
		Slots []Slot `json:"slots"`
	}
	getJSON(t, ts, "/api/state", &st)
	if len(st.Slots) != 1 || st.Slots[0].Look.Primary != "#abc" || st.Slots[0].Look.Accent != "" || st.Slots[0].Look.Font != "inter" {
		t.Fatalf("%+v", st.Slots)
	}
	raw, err := json.Marshal(st.Slots[0].Look)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "accent") || !strings.Contains(string(raw), `"primary":"#abc"`) {
		t.Fatal(string(raw))
	}
	res, b = put(map[string]any{"primary": "#abc", "accent": "#0f0"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	if st.Slots[0].Look.Primary != "#abc" || st.Slots[0].Look.Accent != "#0f0" {
		t.Fatalf("%+v", st.Slots[0].Look)
	}
	res, b = put(map[string]any{"primary": "red"})
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = put(map[string]any{"font": "oswald"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	raw, _ = json.Marshal(st.Slots[0].Look)
	if strings.Contains(string(raw), "primary") || strings.Contains(string(raw), "accent") || st.Slots[0].Look.Font != "oswald" {
		t.Fatal(string(raw))
	}
}

func TestSlotSlug(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Soggy Pigeon", "soggy-pigeon"},
		{"  Hello---World  ", "hello-world"},
		{"!!!", ""},
		{"stop all", "stop-all"},
		{"A  B", "a-b"},
	}
	for _, c := range cases {
		if got := slotSlug(c.in); got != c.want {
			t.Fatalf("%q -> %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDuplicateGroup(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/raid", map[string]any{
		"id": "raid", "label": "Raid", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true,
	})
	doJSON(t, "PUT", ts+"/api/slots/raid-t", map[string]any{
		"id": "raid-t", "label": "t", "x": 0, "y": 0, "w": 80, "h": 40, "z": 1,
		"media_kind": "text", "text_template": "Hi", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "raid",
	})
	res, b := doJSON(t, "POST", ts+"/api/slots/raid/duplicate", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var cp Slot
	if json.Unmarshal(b, &cp) != nil || cp.ID != "raid-copy" || cp.Label != "Raid copy" {
		t.Fatal(string(b))
	}
	var st struct {
		Slots []Slot `json:"slots"`
	}
	getJSON(t, ts, "/api/state", &st)
	kids := 0
	var kidID string
	for _, sl := range st.Slots {
		if sl.ParentID == "raid-copy" {
			kids++
			kidID = sl.ID
		}
	}
	if kids != 1 || kidID != "raid-copy-1" {
		t.Fatalf("kids %d id %q %+v", kids, kidID, st.Slots)
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/raid/duplicate", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	if json.Unmarshal(b, &cp) != nil || cp.ID != "raid-copy-2" || cp.Label != "Raid copy 2" {
		t.Fatal(string(b))
	}
	res, _ = doJSON(t, "POST", ts+"/api/slots/raid-t/duplicate", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode)
	}
}

func TestPutRestoresTrashedSlot(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/hello", map[string]any{
		"id": "hello", "label": "Hello", "x": 40, "y": 50, "w": 200, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "Hi {user}", "playback": "once", "volume": 100, "enabled": true,
	})
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	ov := st["overlay"].(map[string]any)["id"].(string)
	res, b := doJSON(t, "DELETE", ts+"/api/slots/hello?overlay="+ov, nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	if len(st["slots"].([]any)) != 0 {
		t.Fatal(st["slots"])
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/hello", map[string]any{
		"id": "hello", "label": "Hello", "x": 40, "y": 50, "w": 200, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "Hi {user}", "playback": "once", "volume": 100, "enabled": true,
		"overlay_id": ov,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	got := st["slots"].([]any)[0].(map[string]any)
	if got["id"] != "hello" || got["x"].(float64) != 40 || got["text_template"] != "Hi {user}" {
		t.Fatal(got)
	}
}

func TestFireMediaVolume(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	if err := os.WriteFile(filepath.Join(s.mediaDir, "alt.png"), png1x1, 0644); err != nil {
		t.Fatal(err)
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b := doJSON(t, "POST", ts+"/api/popup/logo?media=alt.png&volume=40", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	if show["media_url"] != "/media/alt.png" {
		t.Fatal(show)
	}
	if vol, _ := show["volume"].(float64); vol != 40 {
		t.Fatal(show)
	}
	res, _ = doJSON(t, "POST", ts+"/api/popup/logo?media=nope.png", nil)
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode)
	}
}

func TestSceneHasSource(t *testing.T) {
	if sceneHasSource([]string{"cam", "hesh-ups"}, "hesh-ups") == false {
		t.Fatal("miss")
	}
	if sceneHasSource([]string{"cam"}, "hesh-ups") {
		t.Fatal("false positive")
	}
}

func putShowSlot(t *testing.T, base, id, kind, path, text, parent string) {
	t.Helper()
	res, b := doJSON(t, "PUT", base+"/api/slots/"+id, map[string]any{
		"id": id, "label": id, "x": 0, "y": 0, "w": 80, "h": 40, "z": 1,
		"media_kind": kind, "media_path": path, "text_template": text,
		"playback": "once", "volume": 100, "enabled": true, "parent_id": parent,
	})
	if res.StatusCode != 200 {
		t.Fatalf("put %s %d %s", id, res.StatusCode, b)
	}
}

func TestShowKinds(t *testing.T) {
	s, ts := testSrv(t)
	files := map[string][]byte{
		"logo.png":  png1x1,
		"anim.gif":  []byte("GIF89a"),
		"clip.webm": []byte("x"),
		"tone.mp3":  []byte("x"),
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(s.mediaDir, name), body, 0644); err != nil {
			t.Fatal(err)
		}
	}
	type row struct {
		id, kind, path, text string
	}
	rows := []row{
		{"banner", "text", "", "Hi {user}"},
		{"pic", "image", "logo.png", ""},
		{"anim", "gif", "anim.gif", ""},
		{"clip", "video", "clip.webm", ""},
		{"tone", "audio", "tone.mp3", ""},
	}
	for _, r := range rows {
		putShowSlot(t, ts, r.id, r.kind, r.path, r.text, "")
	}
	putShowSlot(t, ts, "pack", "group", "", "", "")
	putShowSlot(t, ts, "pack-t", "text", "", "Hi", "pack")
	putShowSlot(t, ts, "pack-v", "video", "clip.webm", "", "pack")

	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)

	for _, r := range rows {
		url := ts + "/api/popup/" + r.id
		if r.kind == "text" {
			url += "?user=Ada"
		}
		res, b := doJSON(t, "POST", url, nil)
		if res.StatusCode != 200 {
			t.Fatalf("%s %d %s", r.id, res.StatusCode, b)
		}
		show := readType(t, c, "show", 2*time.Second)
		if show["slot"] != r.id || show["media_kind"] != r.kind || show["playback"] != "once" {
			t.Fatalf("%s %v", r.id, show)
		}
		wantURL := ""
		if r.path != "" {
			wantURL = "/media/" + r.path
		}
		if show["media_url"] != wantURL {
			t.Fatalf("%s url %v", r.id, show["media_url"])
		}
		if r.kind == "text" && show["text"] != "Hi Ada" {
			t.Fatalf("text %v", show["text"])
		}
	}

	res, b := doJSON(t, "POST", ts+"/api/popup/pack", nil)
	if res.StatusCode != 200 {
		t.Fatalf("pack %d %s", res.StatusCode, b)
	}
	show := readType(t, c, "show", 2*time.Second)
	if show["media_kind"] != "group" || show["media_url"] != "" || show["playback"] != "once" {
		t.Fatalf("%v", show)
	}
	members, ok := show["members"].([]any)
	if !ok || len(members) != 2 {
		t.Fatalf("members %v", show["members"])
	}
	got := map[string]string{}
	for _, raw := range members {
		m := raw.(map[string]any)
		kind, _ := m["media_kind"].(string)
		url, _ := m["media_url"].(string)
		got[kind] = url
		if kind == "text" && m["text"] != "Hi" {
			t.Fatalf("member text %v", m["text"])
		}
	}
	if got["text"] != "" || got["video"] != "/media/clip.webm" {
		t.Fatalf("members %v", got)
	}
}

func TestDistIsGUI(t *testing.T) {
	just := mustRead(t, filepath.Join("..", "..", "Justfile"))
	if !strings.Contains(just, `-H windowsgui`) {
		t.Fatal("just build must be windowsgui")
	}
	src := mustRead(t, "main.go")
	if strings.Count(src, `messageBox("hesh-ups"`) < 2 {
		t.Fatal("open and listen failures must show a dialog")
	}
}

// These strings are the bugs that already shipped once: a transformed canvas
// blanks video, a muted first play() is silent in OBS, and WebView2 blocks
// sound unless the autoplay switch is set before the window exists.
func TestOverlayPlaybackLocks(t *testing.T) {
	js := mustRead(t, "web/overlay/app.js")
	css := mustRead(t, "web/overlay/style.css")
	tray := mustRead(t, "tray.go")
	obs := mustRead(t, "obs.go")

	if strings.Contains(js, "scale(") {
		t.Fatal("canvas transform scale blanks video")
	}
	if !strings.Contains(js, "canvas.style.zoom") {
		t.Fatal("canvas must scale with zoom")
	}
	if !strings.Contains(js, `n.style.overflow = meta.media_kind === "emote" ? "visible"`) {
		t.Fatal("emote burst must paint pieces from an off-canvas origin")
	}
	if strings.Contains(js, "el.volume = 0") || strings.Contains(js, `setAttribute("muted"`) {
		t.Fatal("playback must not start silent")
	}
	if strings.Count(js, "el.muted = true") != 1 {
		t.Fatal("mute only in the NotAllowedError fallback")
	}
	if !strings.Contains(js, "el.muted = previewMuted()") || !strings.Contains(js, "overlay_preview_mute") {
		t.Fatal("preview path can mute; OBS first play stays previewMuted false")
	}
	if !strings.Contains(js, "if (previewMuted()) return;") {
		t.Fatal("click-to-unlock must not unmute Overlay preview while mute is on")
	}
	if !strings.Contains(js, "waitingPlay") || !strings.Contains(js, "obsDetectDone") || !strings.Contains(js, "previewMuteReady") {
		t.Fatal("mute preview must wait for detectOBS and config before the first play")
	}
	if !strings.Contains(js, "if (filled && !el.isConnected) return;") || !strings.Contains(js, "filled = true") {
		t.Fatal("later start must not play a parked element")
	}
	if !strings.Contains(js, "fillKind(child, m, ended)") || !strings.Contains(js, "n.appendChild(child)") {
		t.Fatal("group member start runs before the child is in the slot")
	}
	if !strings.Contains(js, "detectOBS().then(onOBSDetect).catch") {
		t.Fatal("failed OBS detect must still flush waiting preview play")
	}
	if !strings.Contains(js, "el.volume = vol") || !strings.Contains(js, `err.name === "NotAllowedError"`) {
		t.Fatal("play at slot volume, mute only when blocked")
	}
	if strings.Contains(js, ".load(") {
		t.Fatal("load() of an empty src crashes WebView2")
	}
	show := js[strings.Index(js, "function show"):]
	flat := strings.Index(show, `n.setAttribute("data-flat", "1")`)
	paint := strings.Index(show, "void n.offsetWidth")
	fill := strings.Index(show, "fillKind(")
	if flat < 0 || paint < flat || fill < paint {
		t.Fatal("video must be created after the slot is already visible")
	}
	if !strings.Contains(css, `[data-flat="1"]`) || !strings.Contains(css, "transition: none") {
		t.Fatal("video slot must not fade or transform")
	}
	if !strings.Contains(css, "--motion-ms") || !strings.Contains(css, `data-motion="pop"`) || !strings.Contains(css, `data-from="left"`) {
		t.Fatal("overlay motion needs Time, pop, and a slide edge")
	}
	hide := js[strings.Index(js, "function hide"):]
	if strings.Index(hide, `"out"`) < 0 || strings.Index(hide, `"out"`) > strings.Index(hide, `classList.remove("is-on")`) {
		t.Fatal("hide must set Out before dropping is-on")
	}
	if !strings.Contains(css, "background: transparent") {
		t.Fatal("overlay default must stay transparent")
	}
	canvasCSS := css[strings.Index(css, "#canvas {"):]
	if i := strings.Index(canvasCSS, "}"); i >= 0 {
		canvasCSS = canvasCSS[:i]
	}
	if !strings.Contains(canvasCSS, "overflow: hidden") {
		t.Fatal("overlay #canvas must clip to the canvas rectangle")
	}
	idxPrev := strings.Index(css, "html.is-preview body")
	if idxPrev < 0 || !strings.Contains(css[idxPrev:], "radial-gradient") {
		t.Fatal("studio navy only under html.is-preview body")
	}
	prev := css[idxPrev:]
	if !strings.Contains(prev, `data-preview-bg="black"`) || !strings.Contains(prev, "background: #111") {
		t.Fatal("black preview fill under html.is-preview")
	}
	if !strings.Contains(prev, `data-preview-bg="checkerboard_big"`) || !strings.Contains(prev, `data-preview-bg="checkerboard_small"`) || !strings.Contains(prev, "repeating-conic-gradient") {
		t.Fatal("checkerboard preview fills under html.is-preview")
	}
	if strings.Contains(prev, "!important") {
		t.Fatal("preview paint must not beat OBS transparent CSS")
	}
	if !strings.Contains(js, "overlay_preview_bg") || !strings.Contains(js, "data-preview-bg") {
		t.Fatal("overlay applies overlay_preview_bg on config")
	}
	if !strings.Contains(js, "previewBgReady") {
		t.Fatal("preview waits for the saved fill")
	}
	if strings.Contains(js, `/api/settings`) {
		t.Fatal("overlay must not read /api/settings")
	}
	if !strings.Contains(js, "function detectOBS") || !strings.Contains(js, "score >= 5") {
		t.Fatal("overlay must detect OBS with the eight-signal gate")
	}
	addPreview := strings.Index(js, `classList.add("is-preview")`)
	scoreGate := strings.Index(js, "score >= 5")
	if addPreview < 0 || scoreGate < 0 || addPreview < scoreGate {
		t.Fatal("is-preview only after the OBS score")
	}
	call := strings.LastIndex(tray, "allowAutoplay()")
	nw := strings.Index(tray, "webview2.NewWithOptions")
	if call < 0 || nw < 0 || call > nw || !strings.Contains(tray, "no-user-gesture-required") {
		t.Fatal("autoplay policy must be set before any WebView")
	}
	if !strings.Contains(tray, "LockOSThread") || !strings.Contains(tray, "DataPath") {
		t.Fatal("each WebView needs its own OS thread and user-data folder")
	}
	icon := strings.Index(tray, "IconId:")
	if icon < 0 || icon < nw || !strings.Contains(tray, `"Composer | Hesh Ups"`) {
		t.Fatal("WebView must set PE icon and Surface | Hesh Ups caption")
	}
	if !strings.Contains(tray, `surface == "composer"`) || !strings.Contains(tray, "ShowWindow") || !strings.Contains(tray, "swMaximize") {
		t.Fatal("composer Open window must ShowWindow maximize")
	}
	if strings.Contains(tray, "AddSubMenuItem") {
		t.Fatal("tray surfaces are buttons, not submenus")
	}
	for _, item := range []string{
		`AddMenuItem("Composer", "Open window")`,
		`AddMenuItem("Triggers", "Open window")`,
		`AddMenuItem("Overlay preview", "Open window")`,
	} {
		if !strings.Contains(tray, item) {
			t.Fatal(item)
		}
	}
	if strings.Contains(obs, "SetCurrentProgramScene") {
		t.Fatal("OBS must not switch scenes")
	}
	if !strings.Contains(obs, "GetVideoSettings") || !strings.Contains(obs, "SetSceneItemIndex") {
		t.Fatal("Match OBS canvas and stack")
	}
	comp := mustRead(t, "web/composer/app.js")
	html := mustRead(t, "web/composer/index.html")
	composerCSS := mustRead(t, "web/composer/style.css")
	if strings.Contains(comp, "stage.style.transform") || strings.Contains(comp, "stage.style.zoom") {
		t.Fatal("zoom the plot fill, not the stage")
	}
	if !strings.Contains(html, `id="plot-bar"`) || !strings.Contains(html, `aria-label="Zoom out"`) || !strings.Contains(html, `aria-label="Zoom in"`) || !strings.Contains(html, `aria-label="Fit"`) || !strings.Contains(html, `id="plot-size"`) || !strings.Contains(html, `id="plot-ptr"`) {
		t.Fatal("composer bottom bar needs Zoom out, Zoom in, Fit, canvas size, and pointer readout")
	}
	barAt := strings.Index(html, `id="plot-bar"`)
	if barAt < 0 || strings.Contains(html[barAt:], `type="range"`) {
		t.Fatal("plot zoom has no slider")
	}
	if !strings.Contains(html, `icons.svg#tabler-minus`) || !strings.Contains(html, `icons.svg#tabler-aspect-ratio`) {
		t.Fatal("Zoom out and Fit use Tabler glyphs")
	}
	if !strings.Contains(mustRead(t, "web/composer/icons.svg"), `id="tabler-minus"`) || !strings.Contains(mustRead(t, "web/composer/icons.svg"), `id="tabler-aspect-ratio"`) {
		t.Fatal("composer sprite needs minus and Fit")
	}
	wrapCSS := composerCSS[strings.Index(composerCSS, "#stage-wrap {"):]
	if i := strings.Index(wrapCSS, "}"); i >= 0 {
		wrapCSS = wrapCSS[:i]
	}
	if !strings.Contains(wrapCSS, "overflow: hidden") {
		t.Fatal("stage-wrap clips the plot pane")
	}
	if strings.Contains(comp, "fill.style.transform") {
		t.Fatal("canvas transform scale blanks video")
	}
	if !strings.Contains(comp, "fill.style.zoom") {
		t.Fatal("composer plot fill must layout in canvas pixels then zoom")
	}
	clampFn := comp[strings.Index(comp, "function clampCanvas("):strings.Index(comp, "function normDeg(")]
	if strings.Contains(clampFn, "state.canvas") {
		t.Fatal("clampCanvas must not pin a box to 0…canvas")
	}
	ptFn := comp[strings.Index(comp, "function clampPoint("):strings.Index(comp, "function wedgePath(")]
	if strings.Contains(ptFn, "state.canvas") {
		t.Fatal("clampPoint must not pin a point to 0…canvas")
	}
	if !strings.Contains(comp, "pickFront") || !strings.Contains(comp, "drag.armed") || !strings.Contains(comp, "frontSlotAt") || !strings.Contains(comp, "frontId") {
		t.Fatal("plot drag keeps the selection; a still click selects the front slot")
	}
	if !strings.Contains(comp, "s.id !== sel") {
		t.Fatal("plot handles belong to the selection, not an unselected corner")
	}
	if !strings.Contains(html, `id="hover-ring"`) || !strings.Contains(comp, "function paintHover") || !strings.Contains(comp, `list.addEventListener("pointerover"`) || !strings.Contains(composerCSS, "#hover-ring") {
		t.Fatal("plot hover marks the still-click slot in accent on top of the stack")
	}
	dbl := strings.Index(comp, `boxes.addEventListener("dblclick"`)
	if dbl < 0 || !strings.Contains(comp[dbl:], `s.media_kind !== "text"`) || !strings.Contains(comp[dbl:], "openTextEditor()") || !strings.Contains(comp[dbl:], "plotDblMoved") || strings.Contains(comp, `list.addEventListener("dblclick"`) {
		t.Fatal("plot double-click opens the text editor for the front text slot")
	}
	openAt := strings.Index(comp, "function openSlotMenu")
	runAt := strings.Index(comp, "function runSlotMenu")
	if openAt < 0 || runAt < openAt || !strings.Contains(comp, `nameEl.addEventListener("dblclick"`) || !strings.Contains(comp, `querySelector(".layer-name")`) || !strings.Contains(comp, `act === "rename"`) || !strings.Contains(comp, `e.key === "F2"`) {
		t.Fatal("double-click the layer name, F2, or Rename starts inline rename")
	}
	menuFn := comp[openAt:runAt]
	hideAt := strings.Index(menuFn, `"Hide"`)
	renameAt := strings.Index(menuFn, `"Rename"`)
	groupAt := strings.Index(menuFn, `"Group"`)
	if hideAt < 0 || renameAt < 0 || groupAt < 0 || hideAt > renameAt || renameAt > groupAt || !strings.Contains(menuFn, `"F2"`) {
		t.Fatal("Rename is after Hide and before Group, with F2")
	}
	if !strings.Contains(comp, "activeElement !== sp") || !strings.Contains(comp, "e.detail > 1") || !strings.Contains(comp, "eatRowClick") {
		t.Fatal("rename keeps a cleared label, does not arm a drag on the second click, and does not toggle the eye twice")
	}
	finishRename := comp[strings.Index(comp, "function finishLayerRename"):strings.Index(comp, "function endLayerRename")]
	typedAt := strings.Index(finishRename, "s.label = job.typed")
	formAt := strings.Index(finishRename, "withForm")
	if typedAt < 0 || formAt < 0 || typedAt > formAt {
		t.Fatal("layer rename must store the typed label before the id ask repaints")
	}
	if !strings.Contains(html, `id="slot-menu"`) || !strings.Contains(composerCSS, "#slot-menu") || !strings.Contains(comp, `openSlotMenu`) || !strings.Contains(comp, `"Hide"`) || !strings.Contains(comp, `"Add slot"`) {
		t.Fatal("layer row and plot open a compact slot menu")
	}
	if !strings.Contains(comp, `list.addEventListener("contextmenu"`) || !strings.Contains(comp, `stage.addEventListener("contextmenu"`) || !strings.Contains(comp, `document.addEventListener("contextmenu"`) {
		t.Fatal("slot menu is a contextmenu on the layer list and the plot")
	}
	press := strings.Index(comp, `document.addEventListener("pointerdown", function (e) {`)
	if press < 0 || !strings.Contains(comp[press:press+180], "closeSlotMenu()") || !strings.Contains(comp[press:press+180], "slotMenu.contains(e.target)") {
		t.Fatal("a press outside the slot menu closes it before the plot rebuilds")
	}
	if !strings.Contains(html, `id="hints"`) || !strings.Contains(html, `aria-label="Hints"`) || !strings.Contains(html, `icons.svg#tabler-question-mark`) || strings.Contains(html, `</svg> Hints`) || !strings.Contains(html, `id="plot-legend"`) || !strings.Contains(comp, "hesh-ups-hints") || !strings.Contains(comp, `b.classList.toggle("sel", hintsOn)`) || !strings.Contains(comp, "house-tip") || !strings.Contains(composerCSS, "#house-tip") {
		t.Fatal("composer Hints and house tip")
	}
	gridAt := strings.Index(html, `id="grid-toggles"`)
	hintsAt := strings.Index(html, `id="hints"`)
	gridEnd := -1
	if gridAt >= 0 {
		gridEnd = strings.Index(html[gridAt:], "</div>")
	}
	if gridAt < 0 || hintsAt < 0 || gridEnd < 0 || hintsAt < gridAt+gridEnd || !strings.Contains(composerCSS, "#bar #hints") || !strings.Contains(composerCSS, "margin-left: auto") {
		t.Fatal("Hints sits at the right of the canvas row")
	}
	if !strings.Contains(comp, "if (e.repeat) return;") {
		t.Fatal("held Escape must not walk Hints and the selection")
	}
	if !strings.Contains(comp, "button:disabled") || !strings.Contains(comp, "function disabledHostAt") || !strings.Contains(comp, "function hitSkippedButton") {
		t.Fatal("house tip must find a disabled button by its box, not through a menu")
	}
	if !strings.Contains(comp, "pointerleave") || !strings.Contains(comp, "!e.relatedTarget") || !strings.Contains(comp, "!tipTarget.isConnected") {
		t.Fatal("house tip must close when the pointer leaves or the row is rebuilt")
	}
	if strings.Contains(html, `title="Duplicate (Ctrl+D)"`) || strings.Contains(comp, `title="Reset"`) {
		t.Fatal("native title must not sit next to the house tip")
	}
	if !strings.Contains(mustRead(t, "web/composer/icons.svg"), `id="tabler-question-mark"`) {
		t.Fatal("hints uses a question mark")
	}
	if !strings.Contains(mustRead(t, "../../docs/md/composer.md"), "## Keys") {
		t.Fatal("composer page needs a Keys section")
	}
	if !strings.Contains(comp, `e.key === "ArrowLeft"`) || !strings.Contains(comp, `slotMenu.addEventListener("pointerover"`) {
		t.Fatal("slot menu arrows must not nudge, and hover moves the row")
	}
	if !strings.Contains(comp, "function runUndo") || !strings.Contains(comp, "function runRedo") || !strings.Contains(comp, `chord === "z"`) || !strings.Contains(comp, `chord === "y"`) {
		t.Fatal("composer Ctrl+Z undoes the last layout edit; Ctrl+Y redoes it")
	}
	if !strings.Contains(comp, `setStatus("undone")`) || !strings.Contains(comp, `setStatus("redone")`) {
		t.Fatal("undo status is undone / redone")
	}
	if !strings.Contains(comp, "function remember") || !strings.Contains(comp, "function applyMaps") || !strings.Contains(comp, "function putForWant") || !strings.Contains(comp, "undoBusy") {
		t.Fatal("undo writes old values through PUT/DELETE, one step in the page")
	}
	if !strings.Contains(comp, "geomBefore") || !strings.Contains(comp, "nudgeBefore") || !strings.Contains(comp, "drag.before") {
		t.Fatal("plot drag, nudge, and Transform Left/Top/Width/Height are undo steps")
	}
	if !strings.Contains(comp, "function historyBusy") || !strings.Contains(comp, "!e.shiftKey") || !strings.Contains(comp, "function dropRedo") || !strings.Contains(comp, `addEventListener("focusin"`) {
		t.Fatal("undo waits for in-flight writes, skips a live drag, and does not clobber later edits")
	}
	if strings.Contains(comp, "slot-menu") && strings.Contains(comp, "Copy fire URL") && strings.Index(comp, "function openSlotMenu") >= 0 {
		openFn := comp[strings.Index(comp, "function openSlotMenu"):]
		end := strings.Index(openFn, "function runSlotMenu")
		if end > 0 {
			openFn = openFn[:end]
		}
		if strings.Contains(openFn, "Fire") || strings.Contains(openFn, "Copy fire") {
			t.Fatal("Fire and copy URLs stay off the slot menu")
		}
	}
	if strings.Contains(html, "obs-switch") || strings.Contains(comp, "/api/obs/scene/") {
		t.Fatal("no scene Switch")
	}
	if !strings.Contains(html, "Match OBS") || !strings.Contains(html, "Front") {
		t.Fatal("Match OBS and Front/Back")
	}
	if !strings.Contains(mustRead(t, "web/shared/menu.js"), "heshPutCanvas") || !strings.Contains(comp, "window.heshPutCanvas = putCanvas") {
		t.Fatal("Match OBS uses the same canvas write queue as Width and Height")
	}
	if !strings.Contains(html, "> Triggers") || !strings.Contains(html, "> Overlay preview") {
		t.Fatal("composer bar must name Triggers and Overlay preview")
	}
	if !strings.Contains(html, `id="btn-triggers"`) || !strings.Contains(html, `id="btn-overlay"`) {
		t.Fatal("composer bar must use btn-triggers and btn-overlay")
	}
	if !strings.Contains(comp, `getElementById("btn-triggers")`) || !strings.Contains(comp, `getElementById("btn-overlay")`) {
		t.Fatal("composer bar must open surfaces from btn-triggers/btn-overlay")
	}
	if !strings.Contains(html, `aria-label="Copy overlay URL"`) || strings.Contains(html, "> Copy overlay URL") {
		t.Fatal("Copy overlay URL is an icon on Overlay preview")
	}
	if !strings.Contains(html, `aria-label="Copy triggers URL"`) || strings.Contains(html, "> Copy triggers URL") {
		t.Fatal("Copy triggers URL is an icon on Triggers")
	}
	if !strings.Contains(comp, `origin() + "/triggers/"`) {
		t.Fatal("Copy triggers URL copies /triggers/")
	}
	menu := mustRead(t, "web/shared/menu.js")
	if !strings.Contains(menu, "/api/view/browser") || !strings.Contains(menu, `location.origin + "/" + surface + "/"`) {
		t.Fatal("file menu must open in browser and copy the surface URL")
	}
	if !strings.Contains(menu, "heshHideFileMenu") || !strings.Contains(menu, "heshHideSlotMenu") {
		t.Fatal("slot menu and file menu close each other")
	}
	for _, page := range []string{"web/composer/index.html", "web/triggers/index.html"} {
		pageHTML := mustRead(t, page)
		if !strings.Contains(pageHTML, "/shared/menu.js") || !strings.Contains(pageHTML, "Open in browser") || !strings.Contains(pageHTML, "Copy composer URL") {
			t.Fatal(page + " must share the file menu")
		}
	}
	if !strings.Contains(html, "Copy update URL") || !strings.Contains(comp, `"f-update"`) {
		t.Fatal("Layers strip must Update and copy the update URL")
	}
	if strings.Contains(html, "Copy Streamer.bot import") || strings.Contains(html, "Save Streamer.bot import") || strings.Contains(html, `id="f-sb-copy"`) {
		t.Fatal("Composer must not Copy or Save Streamer.bot import")
	}
	trig := mustRead(t, "web/triggers/index.html")
	trigJS := mustRead(t, "web/triggers/app.js")
	if !strings.Contains(trig, `id="btn-sb"`) || !strings.Contains(trig, `id="sb-overlay"`) {
		t.Fatal("Triggers bar opens Streamer.bot import")
	}
	if !strings.Contains(trig, "Copy Streamer.bot import") || !strings.Contains(trig, "Save Streamer.bot import") || !strings.Contains(trig, "General pack") || !strings.Contains(trig, "This slot") {
		t.Fatal("Triggers panel must Copy and Save Streamer.bot import")
	}
	if strings.Contains(trigJS, `data-act="sb-copy"`) || strings.Contains(menu, "file-sb-copy") {
		t.Fatal("Streamer.bot import is not on rows or the file menu")
	}
	if !strings.Contains(menu, "heshCopySBImport") {
		t.Fatal("desk must GET Streamer.bot import")
	}
	if strings.Contains(menu, "window.confirm") || strings.Contains(menu, "window.prompt") || !strings.Contains(menu, "heshAsk") {
		t.Fatal("name and delete use the in-app dialog")
	}
	if strings.Contains(comp, "confirm(") {
		t.Fatal("composer must not use the browser confirm")
	}
	if !strings.Contains(menu, "heshFail") || !strings.Contains(comp, "heshFail") || !strings.Contains(trigJS, "heshFail") {
		t.Fatal("failures use the in-app dialog")
	}
	if !strings.Contains(menu, `okBtn.textContent === "Delete"`) || !strings.Contains(mustRead(t, "web/shared/menu.css"), "#ask-ok.danger") {
		t.Fatal("Delete uses the danger button")
	}
	if !strings.Contains(html, `id="settings-ok"`) || !strings.Contains(html, `id="settings-cancel"`) || !strings.Contains(trig, `id="settings-ok"`) {
		t.Fatal("settings OK commits and Cancel discards")
	}
	if !strings.Contains(menu, "discardSettings") || strings.Contains(menu, "function closeSettings") {
		t.Fatal("settings Cancel must not save")
	}
	if !strings.Contains(trigJS, "Fire all? Every slot that is on will show.") {
		t.Fatal("Fire all asks first")
	}
	if !strings.Contains(html, `id="dup-slot"`) || !strings.Contains(html, `id="del-slot"`) {
		t.Fatal("Duplicate and Trash live on Layers")
	}
	if strings.Contains(html, `id="f-dup"`) || strings.Contains(html, `id="f-del"`) || strings.Contains(comp, `"f-dup"`) || strings.Contains(comp, `"f-del"`) {
		t.Fatal("Duplicate and Trash must not sit on Properties")
	}
	if !strings.Contains(html, `id="layer-actions"`) || strings.Contains(html, `id="inspector-actions"`) {
		t.Fatal("Save Fire Update Stop copy sit on Layers")
	}
	if !strings.Contains(html, `class="bar-row bar-canvas"`) || !strings.Contains(comp, "function nudgeSelected") {
		t.Fatal("canvas tools sit on their own row and arrows nudge")
	}
	if !strings.Contains(html, `id="canvas-w"`) || !strings.Contains(html, `id="canvas-h"`) || !strings.Contains(html, ">Width ") || !strings.Contains(html, ">Height ") {
		t.Fatal("canvas row has Width and Height")
	}
	if !strings.Contains(comp, `state.canvas.w === 1280 && state.canvas.h === 720`) || !strings.Contains(comp, `state.canvas.w === 1920 && state.canvas.h === 1080`) {
		t.Fatal("720p and 1080p select on both canvas dimensions")
	}
	if !strings.Contains(comp, "canvasPut = canvasPut.catch") || !strings.Contains(comp, "oid !== canvasFillOverlay") || !strings.Contains(comp, "overlay_id: oid") {
		t.Fatal("canvas writes stay in order and overlay switch refills Width and Height")
	}
	if !strings.Contains(html, "> Fire") || strings.Contains(html, "> Test") {
		t.Fatal("composer on-air button is Fire")
	}
	if !strings.Contains(html, "> Exit") || strings.Contains(html, "> Quit") || !strings.Contains(trig, "> Exit") {
		t.Fatal("file menu Exit matches the tray")
	}
	if strings.Contains(html, `id="layer-actions" hidden`) || strings.Contains(comp, "layerActions.hidden") {
		t.Fatal("Layers action strip stays visible")
	}
	if !strings.Contains(js, `msg.type === "update"`) {
		t.Fatal("overlay must handle update")
	}
	if !strings.Contains(js, "function holdClock") || !strings.Contains(js, "el.pause()") {
		t.Fatal("once media with duration_ms must pause and hold")
	}
	if !strings.Contains(js, "&& !holdClock(msg)") {
		t.Fatal("duration hold must not report ended")
	}
	if !strings.Contains(comp, "/api/view/open") {
		t.Fatal("composer bar must POST /api/view/open")
	}
	if !strings.Contains(comp, "uploadPickedFile") || !strings.Contains(comp, "dragover") {
		t.Fatal("composer file row must pick or drop")
	}
	pasteAt := strings.Index(comp, "function pastePicture(")
	pasteEnd := strings.Index(comp, "function resetLookKnobs(")
	if pasteAt < 0 || pasteEnd < pasteAt {
		t.Fatal("Paste")
	}
	pasteFn := comp[pasteAt:pasteEnd]
	if !strings.Contains(pasteFn, `"/api/media"`) || !strings.Contains(pasteFn, `addSlot("image"`) || !strings.Contains(pasteFn, `media_kind === "image"`) || !strings.Contains(pasteFn, `media_kind === "gif"`) {
		t.Fatal("Paste posts /api/media and adds an image slot when the selection is not an image or gif")
	}
	if !strings.Contains(comp, "clipboardPicture") || !strings.Contains(comp, `typingTarget(e) || deskDialogOpen() || rename`) {
		t.Fatal("Paste reads a picture and leaves a focused field alone")
	}
	slotSec := strings.Index(comp, `inspSec("slot", "Slot"`)
	nextSec := strings.Index(comp[slotSec+1:], `inspSec(`)
	slotBody := ""
	if slotSec >= 0 && nextSec > 0 {
		slotBody = comp[slotSec : slotSec+1+nextSec]
	}
	if slotBody == "" || !strings.Contains(slotBody, `class="swatches"`) || !strings.Contains(slotBody, `data-reset="color"`) || strings.Contains(comp, `inspSec("color"`) || !strings.Contains(comp, `data-mark="`) || !strings.Contains(comp, "--mark") {
		t.Fatal("composer Color swatches sit in Slot and paint plot chrome")
	}
	if !strings.Contains(comp, "insp-sec") || !strings.Contains(comp, `"Slot"`) || !strings.Contains(comp, `"Transform"`) || !strings.Contains(comp, `"Font"`) || !strings.Contains(comp, `"Motion"`) || !strings.Contains(comp, `"Confetti"`) {
		t.Fatal("Properties must be Slot Transform Font Motion Confetti sections")
	}
	tr := strings.Index(comp, `inspSec("transform", "Transform"`)
	mo := strings.Index(comp, `inspSec("motion", "Motion"`)
	if tr < 0 || mo < 0 || tr < mo {
		t.Fatal("Transform sits after Motion")
	}
	if !strings.Contains(comp, `choiceRow("f-motion", "In"`) || !strings.Contains(comp, `choiceRow("f-motion-out", "Out"`) ||
		!strings.Contains(comp, `choiceRow("f-motion-from", "From"`) || !strings.Contains(comp, `choiceRow("f-motion-to", "To"`) ||
		!strings.Contains(comp, `sliderRow("f-motion-ms", "Time"`) || !strings.Contains(comp, `"pop"`) {
		t.Fatal("Motion is In, Out, Time, and slide From / To")
	}
	inBtn := strings.Index(comp, `choiceRow("f-motion", "In"`)
	playAt := strings.Index(comp, `id="motion-play">Play<`)
	if inBtn < 0 || playAt < inBtn || playAt > tr {
		t.Fatal("Play sits in Motion with In and Out")
	}
	fn := strings.Index(comp, "function playMotion(")
	fnEnd := strings.Index(comp, "function applyInspectorPreview(")
	if fn < 0 || fnEnd < fn {
		t.Fatal("playMotion")
	}
	if strings.Contains(comp[fn:fnEnd], "links.fire") || strings.Contains(comp[fn:fnEnd], "broadcastLive") {
		t.Fatal("Play does not fire")
	}
	chunk := comp[tr:]
	if end := strings.Index(chunk, "inspector.innerHTML"); end > 0 {
		chunk = chunk[:end]
	}
	for _, label := range []string{`numRow("f-x", "Left"`, `numRow("f-y", "Top"`, `numRow("f-w", "Width"`, `numRow("f-h", "Height"`} {
		if !strings.Contains(chunk, label) {
			t.Fatal("Transform fields must be Left Top Width Height")
		}
	}
	if strings.Contains(chunk, "On top") {
		t.Fatal("Transform must not show On top; the layer list is the stack")
	}
	if !strings.Contains(chunk, ", false);") || strings.Contains(chunk, ", true);") {
		t.Fatal("Transform starts closed")
	}
	if strings.Contains(comp, `id="f-reset"`) {
		t.Fatal("duration row must not have Reset")
	}
	if !strings.Contains(comp, "insp-reset") || !strings.Contains(comp, `data-reset`) || !strings.Contains(comp, `icon("refresh")`) {
		t.Fatal("Look Color Motion summaries have Reset")
	}
	if !strings.Contains(comp, "function sliderDefault(") || !strings.Contains(comp, `closest("label.slider")`) || !strings.Contains(comp, `inspector.addEventListener("dblclick"`) {
		t.Fatal("double-click a slider track Resets that knob")
	}
	if !strings.Contains(html, "/shared/vendor/iro/iro.min.js") {
		t.Fatal("composer must vendor iro.js for Look fill/stroke")
	}
	if !strings.Contains(comp, ">Regular<") || !strings.Contains(comp, ">Semibold<") || !strings.Contains(comp, ">Bold<") {
		t.Fatal("Look weight must be Regular Semibold Bold")
	}
	if !strings.Contains(comp, "pt</span>") || !strings.Contains(comp, "font-pop") || !strings.Contains(comp, "color-pop") {
		t.Fatal("Look size is pt; font and color pops")
	}
	if !strings.Contains(html, `id="color-hex"`) || !strings.Contains(html, `id="color-save"`) || !strings.Contains(html, `id="color-cancel"`) {
		t.Fatal("color pop must have HEX, Save, and Cancel")
	}
	if !strings.Contains(html, ">Save</button>") || !strings.Contains(html, ">Cancel</button>") {
		t.Fatal("color pop Save and Cancel are the job names")
	}
	if strings.Contains(comp, `iroPicker.on("input:end"`) {
		t.Fatal("color pop must stay open until Save or Cancel")
	}
	if !strings.Contains(comp, "function saveColorPop") || !strings.Contains(comp, "function cancelColorPop") {
		t.Fatal("color pop Save writes and Cancel restores")
	}
	lookJS := mustRead(t, "web/shared/look.js")
	if strings.Contains(lookJS, "look.mark") || strings.Contains(js, "look.mark") {
		t.Fatal("overlay must not paint plot mark")
	}
	route := strings.Index(obs, `"reroute_audio":`)
	if route < 0 {
		t.Fatal("browser source must route audio into OBS")
	}
	end := route + 40
	if end > len(obs) {
		end = len(obs)
	}
	if !strings.Contains(obs[route:end], "true") {
		t.Fatal("reroute_audio must stay on")
	}
}

func TestStateLinks(t *testing.T) {
	_, ts := testSrv(t)
	origin := ts
	put := func(body map[string]any) {
		t.Helper()
		id := body["id"].(string)
		res, b := doJSON(t, "PUT", origin+"/api/slots/"+id, body)
		if res.StatusCode != 200 {
			t.Fatalf("put %s %d %s", id, res.StatusCode, b)
		}
	}
	text := func(id, label, yt string) map[string]any {
		return map[string]any{
			"id": id, "label": label, "x": 0, "y": 0, "w": 100, "h": 40, "z": 1,
			"media_kind": "text", "text_template": "Hi", "playback": "once", "volume": 100,
			"enabled": true, "youtube": yt,
		}
	}
	put(text("follow", "Follow", ""))
	pl := "https://www.youtube.com/playlist?list=PLabcdefghijkl"
	put(text("list", "List", pl))
	put(text("clip", "Clip", "dQw4w9WgXcQ"))
	put(text("junk", "Junk", "not a url"))
	put(map[string]any{
		"id": "tip", "label": "Tip", "x": 0, "y": 0, "w": 100, "h": 40, "z": 1,
		"media_kind":    "text",
		"text_template": "Thanks {user} for {amount} {message} {raid} {title} {user} {token}",
		"playback":      "once", "volume": 100, "enabled": true,
	})
	put(map[string]any{
		"id": "shown", "label": "Shown", "x": 0, "y": 0, "w": 100, "h": 40, "z": 1,
		"media_kind": "text", "text_template": "{title} by {channel} {user}",
		"playback": "once", "volume": 100, "enabled": true, "youtube": pl,
	})
	put(map[string]any{
		"id": "raid", "label": "Raid", "x": 0, "y": 0, "w": 200, "h": 80, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true,
	})
	put(map[string]any{
		"id": "raid-t", "label": "t", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi {zeta}", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "raid",
	})
	put(map[string]any{
		"id": "raid-a", "label": "a", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "{alpha}", "playback": "once", "volume": 100,
		"enabled": true, "parent_id": "raid",
	})
	res, b := doJSON(t, "PUT", origin+"/api/settings", map[string]string{"token": "secret"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var st struct {
		StopAll string `json:"stop_all"`
		Slots   []Slot `json:"slots"`
	}
	getJSON(t, origin, "/api/state", &st)
	by := map[string]Slot{}
	for _, sl := range st.Slots {
		by[sl.ID] = sl
	}
	pop := origin + "/api/popup/"
	tok := "?token=secret"
	follow := by["follow"].Links
	if follow == nil ||
		follow.Fire != pop+"follow"+tok+"&user=Ada" ||
		follow.Update != pop+"follow/update"+tok+"&user=Ada" ||
		follow.Stop != pop+"follow/stop"+tok ||
		follow.CopyFire != pop+"follow"+tok ||
		follow.CopyUpdate != pop+"follow/update"+tok ||
		follow.CopyStop != pop+"follow/stop"+tok {
		t.Fatalf("follow %+v", follow)
	}
	list := by["list"].Links
	plQ := "playlist=" + encQuery(pl)
	if list == nil || list.CopyFire != pop+"list"+tok+"&"+plQ || list.Fire != pop+"list"+tok+"&user=Ada&"+plQ {
		t.Fatalf("list %+v", list)
	}
	clip := by["clip"].Links
	if clip == nil || clip.CopyFire != pop+"clip"+tok+"&yt=dQw4w9WgXcQ" || !strings.Contains(clip.Fire, "user=Ada&yt=dQw4w9WgXcQ") {
		t.Fatalf("clip %+v", clip)
	}
	junk := by["junk"].Links
	if junk == nil || strings.Contains(junk.CopyFire, "yt=") || strings.Contains(junk.CopyFire, "playlist=") || strings.Contains(junk.Fire, "yt=") {
		t.Fatalf("junk %+v", junk)
	}
	if by["raid-t"].Links != nil {
		t.Fatalf("member links %+v", by["raid-t"].Links)
	}
	raid := by["raid"].Links
	raidQ := tok + "&alpha=" + sampleVar("alpha") + "&zeta=" + sampleVar("zeta")
	if raid == nil || raid.Fire != pop+"raid"+tok+"&user=Ada" ||
		raid.CopyFire != pop+"raid"+raidQ || raid.CopyUpdate != pop+"raid/update"+raidQ ||
		raid.CopyStop != pop+"raid/stop"+tok || strings.Contains(raid.CopyStop, "alpha") {
		t.Fatalf("group %+v", raid)
	}
	tipQ := tok + "&user=Ada&amount=500&message=hello-there&raid=" + sampleVar("raid") + "&title=" + sampleVar("title")
	tip := by["tip"].Links
	if tip == nil || tip.CopyFire != pop+"tip"+tipQ || tip.CopyUpdate != pop+"tip/update"+tipQ ||
		tip.Fire != pop+"tip"+tok+"&user=Ada" || tip.CopyStop != pop+"tip/stop"+tok ||
		strings.Count(tip.CopyFire, "token=") != 1 {
		t.Fatalf("tip %+v", tip)
	}
	shown := by["shown"].Links
	if shown == nil || shown.CopyFire != pop+"shown"+tok+"&user=Ada&"+plQ ||
		shown.Fire != pop+"shown"+tok+"&user=Ada&"+plQ ||
		strings.Contains(shown.CopyFire, "title=") || strings.Contains(shown.CopyFire, "channel=") {
		t.Fatalf("shown %+v", shown)
	}
	if st.StopAll != pop+"stop_all"+tok {
		t.Fatal(st.StopAll)
	}
	req, err := http.NewRequest("GET", origin+"/api/state", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "evil.example"
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(body), "evil.example") || !strings.Contains(string(body), pop+"follow"+tok) {
		t.Fatalf("host spoof %s", body)
	}
	odd := "a&b c!'()*~"
	res, b = doJSON(t, "PUT", origin+"/api/settings", map[string]string{"token": odd})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, origin, "/api/state", &st)
	var followOdd *slotLinks
	for i := range st.Slots {
		if st.Slots[i].ID == "follow" {
			followOdd = st.Slots[i].Links
		}
	}
	want := "token=" + encQuery(odd)
	if followOdd == nil || !strings.Contains(followOdd.CopyFire, want) || strings.Contains(followOdd.CopyFire, " ") || strings.Contains(followOdd.Fire, "&b") {
		t.Fatalf("token encode %+v", followOdd)
	}
}

func TestCollections(t *testing.T) {
	s, ts := testSrv(t)
	if err := s.setSetting("active_collection", "gone"); err != nil {
		t.Fatal(err)
	}
	s.ensureActiveCollection()
	if s.activeCollection() != "main" {
		t.Fatal(s.activeCollection())
	}
	put := func(text string) {
		t.Helper()
		res, b := doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
			"id": "follow", "label": "Follow", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
			"media_kind": "text", "text_template": text, "playback": "once", "volume": 100, "enabled": true,
		})
		if res.StatusCode != 200 {
			t.Fatal(res.StatusCode, string(b))
		}
	}
	put("Main {user}")
	res, b := doJSON(t, "POST", ts+"/api/collections", map[string]any{"label": "Night"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	if st["collection"].(map[string]any)["id"] != "main" {
		t.Fatal(st["collection"])
	}
	res, b = doJSON(t, "POST", ts+"/api/collections/main/duplicate", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var dup Collection
	if json.Unmarshal(b, &dup) != nil || dup.ID != "main-copy" || dup.Label != "Main copy" {
		t.Fatal(string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/collections/main-copy/activate", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	put("Other {user}")
	res, b = doJSON(t, "PUT", ts+"/api/settings", map[string]string{"canvas_w": "1080", "canvas_h": "1920"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	if res.StatusCode != 200 || !strings.Contains(string(b), "Other Ada") {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	if !slotVisible(st, "follow") {
		t.Fatal("expected live follow")
	}
	res, b = doJSON(t, "POST", ts+"/api/collections/main/activate", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	canvas := st["canvas"].(map[string]any)
	if st["collection"].(map[string]any)["id"] != "main" || canvas["w"].(float64) != 1920 || canvas["h"].(float64) != 1080 {
		t.Fatal(st["collection"], canvas)
	}
	if slotVisible(st, "follow") {
		t.Fatal("switch must stop")
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	if res.StatusCode != 200 || !strings.Contains(string(b), "Main Ada") || strings.Contains(string(b), "Other") {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/collections/main-copy/activate", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	canvas = st["canvas"].(map[string]any)
	if slotVisible(st, "follow") || canvas["w"].(float64) != 1080 || canvas["h"].(float64) != 1920 {
		t.Fatal(canvas, slotVisible(st, "follow"))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	if res.StatusCode != 200 || !strings.Contains(string(b), "Other Ada") {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Stale {user}", "playback": "once", "volume": 100, "enabled": true,
		"collection_id": "main",
	})
	if res.StatusCode != 409 || !strings.Contains(string(b), "collection changed") {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	if res.StatusCode != 200 || !strings.Contains(string(b), "Other Ada") || strings.Contains(string(b), "Stale") {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/collections/main", map[string]string{"label": "Main copy"})
	if res.StatusCode != 400 || !strings.Contains(string(b), "name taken") {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "DELETE", ts+"/api/collections/main-copy", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	if st["collection"].(map[string]any)["id"] != "night" {
		t.Fatal(st["collection"])
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "DELETE", ts+"/api/collections/main", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "DELETE", ts+"/api/collections/night", nil)
	if res.StatusCode != 400 || !strings.Contains(string(b), "last collection") {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/collections/nope/activate", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode, string(b))
	}
}

func TestOverlays(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/hello", map[string]any{
		"id": "hello", "label": "Hello", "x": 10, "y": 12, "w": 200, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "Hi {user}", "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/overlays", map[string]any{"label": "Frame"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var ov Overlay
	if json.Unmarshal(b, &ov) != nil || ov.ID == "" || ov.URL != "/overlay/"+ov.ID+"/" {
		t.Fatal(string(b))
	}
	page, err := http.Get(ts + "/overlay/" + ov.ID + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(page.Body)
	page.Body.Close()
	if page.StatusCode != 200 || !strings.Contains(string(body), "app.js") {
		t.Fatalf("overlay page %d", page.StatusCode)
	}
	missing, err := http.Get(ts + "/overlay/no-such/")
	if err != nil {
		t.Fatal(err)
	}
	missing.Body.Close()
	if missing.StatusCode != 404 {
		t.Fatal(missing.StatusCode)
	}
	var st map[string]any
	getJSON(t, ts, "/api/state?overlay="+ov.ID, &st)
	if len(st["slots"].([]any)) != 0 {
		t.Fatal(st["slots"])
	}
	lib := st["library"].([]any)
	if len(lib) != 1 || lib[0].(map[string]any)["id"] != "hello" {
		t.Fatal(lib)
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/hello/place", map[string]any{"overlay_id": ov.ID})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state?overlay="+ov.ID, &st)
	placed := st["slots"].([]any)[0].(map[string]any)
	if placed["x"].(float64) != 80 || placed["text_template"] != "Hi {user}" {
		t.Fatal(placed)
	}
	getJSON(t, ts, "/api/state", &st)
	home := st["slots"].([]any)[0].(map[string]any)
	if home["x"].(float64) != 10 || home["text_template"] != "Hi {user}" {
		t.Fatal(home)
	}
	also, _ := home["also_on"].([]any)
	if len(also) != 1 || also[0] != "Frame" {
		t.Fatal(home["also_on"])
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/hello", map[string]any{
		"id": "hello", "label": "Hello", "x": 80, "y": 80, "w": 200, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "Next {user}", "playback": "once", "volume": 100, "enabled": true,
		"overlay_id": ov.ID,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	if st["slots"].([]any)[0].(map[string]any)["text_template"] != "Next {user}" {
		t.Fatal(st["slots"])
	}
	if st["canvas"].(map[string]any)["w"].(float64) != 1920 {
		t.Fatal(st["canvas"])
	}
	res, b = doJSON(t, "PUT", ts+"/api/settings", map[string]string{"canvas_w": "1280", "canvas_h": "720", "overlay_id": ov.ID})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state?overlay="+ov.ID, &st)
	if st["canvas"].(map[string]any)["w"].(float64) != 1280 || st["canvas"].(map[string]any)["h"].(float64) != 720 {
		t.Fatal(st["canvas"])
	}
	getJSON(t, ts, "/api/state", &st)
	if st["canvas"].(map[string]any)["w"].(float64) != 1920 {
		t.Fatal("first overlay canvas", st["canvas"])
	}
	res, b = doJSON(t, "PUT", ts+"/api/settings", map[string]string{"canvas_w": "1600", "canvas_h": "900", "overlay_id": ov.ID})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state?overlay="+ov.ID, &st)
	if st["canvas"].(map[string]any)["w"].(float64) != 1600 || st["canvas"].(map[string]any)["h"].(float64) != 900 {
		t.Fatal(st["canvas"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"canvas_w": "0", "canvas_h": "900", "overlay_id": ov.ID})
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"canvas_w": "nope", "canvas_h": "900", "overlay_id": ov.ID})
	getJSON(t, ts, "/api/state?overlay="+ov.ID, &st)
	if st["canvas"].(map[string]any)["w"].(float64) != 1600 || st["canvas"].(map[string]any)["h"].(float64) != 900 {
		t.Fatal("bad canvas size must not write", st["canvas"])
	}
	mainWS := wsDial(t, ts)
	frameWS := wsDialQuery(t, ts, "/ws?overlay="+ov.ID)
	readType(t, mainWS, "config", 2*time.Second)
	readType(t, mainWS, "snapshot", 2*time.Second)
	readType(t, frameWS, "config", 2*time.Second)
	readType(t, frameWS, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/hello?user=Ada", nil)
	if res.StatusCode != 200 || !strings.Contains(string(b), "Next Ada") {
		t.Fatal(res.StatusCode, string(b))
	}
	if readType(t, mainWS, "show", 2*time.Second)["text"] != "Next Ada" {
		t.Fatal("main show")
	}
	if readType(t, frameWS, "show", 2*time.Second)["text"] != "Next Ada" {
		t.Fatal("frame show")
	}
	res, b = doJSON(t, "DELETE", ts+"/api/slots/hello?overlay="+ov.ID, nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var gone map[string]any
	if json.Unmarshal(b, &gone) != nil || gone["deleted"] == true {
		t.Fatal(string(b))
	}
	names, _ := gone["also_on"].([]any)
	if len(names) != 1 || names[0] != "Main" {
		t.Fatal(gone)
	}
	readType(t, frameWS, "config", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/hello?user=Ada", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	readType(t, mainWS, "show", 2*time.Second)
	readNoType(t, frameWS, "show", 300*time.Millisecond)
	res, b = doJSON(t, "DELETE", ts+"/api/slots/hello", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, _ = doJSON(t, "POST", ts+"/api/popup/hello?user=Ada", nil)
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode)
	}
}

func wsDialQuery(t *testing.T, base, path string) *websocket.Conn {
	t.Helper()
	u := "ws" + strings.TrimPrefix(base, "http") + path
	c, _, err := websocket.Dial(context.Background(), u, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close(websocket.StatusNormalClosure, "") })
	return c
}

func readNoType(t *testing.T, c *websocket.Conn, typ string, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		_, data, err := c.Read(ctx)
		cancel()
		if err != nil {
			return
		}
		var m map[string]any
		if json.Unmarshal(data, &m) == nil && m["type"] == typ {
			t.Fatalf("unexpected %s", typ)
		}
	}
}

func mustRead(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestLastFireDetail(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	res, b := doJSON(t, "POST", ts+"/api/popup/logo?user=Ada", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	ev := st["events"].([]any)[0].(map[string]any)
	if ev["action"] != "show" || !strings.Contains(ev["detail"].(string), "Ada") {
		t.Fatal(ev)
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/logo/update?user=Bea", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	getJSON(t, ts, "/api/state", &st)
	ev = st["events"].([]any)[0].(map[string]any)
	if ev["action"] != "update" || !strings.Contains(ev["detail"].(string), "Bea") {
		t.Fatal(ev)
	}
	js := mustRead(t, "web/triggers/app.js")
	if !strings.Contains(js, "Fire again") {
		t.Fatal("missing Fire again")
	}
	i := strings.Index(js, "function fireAgain")
	chunk := js[i : i+strings.Index(js[i:], "\n  lastFire")]
	if strings.Contains(chunk, "links.fire") {
		t.Fatal("Fire again uses links.fire")
	}
	if !strings.Contains(mustRead(t, "web/triggers/index.html"), "Last fire") {
		t.Fatal("missing Last fire")
	}
}

func TestLockedGroupKind(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/box", map[string]any{
		"id": "box", "label": "Box", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "volume": 100, "enabled": true, "locked": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/box", map[string]any{
		"id": "box", "label": "Box", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "text", "text_template": "Hi", "playback": "once", "volume": 100,
		"enabled": true, "locked": true,
	})
	if res.StatusCode != 409 {
		t.Fatal(res.StatusCode, string(b))
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "box" && m["media_kind"] != "group" {
			t.Fatal(m["media_kind"])
		}
	}
}

func TestPlacementLock(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	body := map[string]any{
		"id": "logo", "label": "Logo", "x": 100, "y": 40, "w": 320, "h": 180, "z": 1,
		"media_kind": "image", "media_path": "logo.png", "playback": "once", "volume": 100,
		"enabled": true, "locked": true,
	}
	res, b := doJSON(t, "PUT", ts+"/api/slots/logo", body)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	var got map[string]any
	for _, raw := range st["slots"].([]any) {
		m := raw.(map[string]any)
		if m["id"] == "logo" {
			got = m
		}
	}
	if got == nil || got["locked"] != true {
		t.Fatal(got)
	}
	body["x"] = 140
	res, b = doJSON(t, "PUT", ts+"/api/slots/logo", body)
	if res.StatusCode != 409 {
		t.Fatal(res.StatusCode, string(b))
	}
	body["x"] = 100
	body["enabled"] = false
	res, b = doJSON(t, "PUT", ts+"/api/slots/logo", body)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "DELETE", ts+"/api/slots/logo?overlay=main", nil)
	if res.StatusCode != 409 {
		t.Fatal(res.StatusCode, string(b))
	}
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, "data-eye") {
		t.Fatal("eye")
	}
	if !strings.Contains(js, `icon(s.locked ? "lock" : "lock-open")`) {
		t.Fatal("lock icon")
	}
	if strings.Contains(js, "locked-mark") {
		t.Fatal("lock word")
	}
	nudge := js[strings.Index(js, "function nudgeSelected"):strings.Index(js, "function saveNudge")]
	if !strings.Contains(nudge, "isLocked") {
		t.Fatal("nudge")
	}
	arrow := strings.Index(js, `e.key !== "ArrowLeft"`)
	if !strings.Contains(js[arrow:arrow+240], "isLocked(slotById(sel))") {
		t.Fatal("arrow key still saves a locked slot")
	}
	drag := js[strings.Index(js, `boxes.addEventListener("pointerdown"`):strings.Index(js, `boxes.addEventListener("pointermove"`)]
	if !strings.Contains(drag, "isLocked") {
		t.Fatal("drag")
	}
	if !strings.Contains(js, `del-slot").disabled = !cur || isLocked(cur)`) {
		t.Fatal("trash")
	}
	boxAt := strings.Index(js, "function addBox")
	handles := js[boxAt : boxAt+strings.Index(js[boxAt:], "var ordered")]
	if !strings.Contains(handles, "!isLocked(s)") {
		t.Fatal("resize")
	}
	refit := js[strings.Index(js, "function refitGroup"):strings.Index(js, "function placeGroup")]
	if !strings.Contains(refit, "kids.some(isLocked)") {
		t.Fatal("refit moves a locked member")
	}
	if !strings.Contains(js, "topFx(s.media_kind) || isLocked(s)") {
		t.Fatal("group on a locked slot")
	}
	if !strings.Contains(js, "isLocked(g) || membersOf(g.id).some(isLocked)") {
		t.Fatal("ungroup a locked box")
	}
}

func TestMultiSelect(t *testing.T) {
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, "function ctrlSelect") || !strings.Contains(js, "e.ctrlKey) ctrlSelect") || !strings.Contains(js, "ev.ctrlKey") {
		t.Fatal("ctrl-click")
	}
	if strings.Contains(js, "function alignSelected") || strings.Contains(js, "Align left") || strings.Contains(js, "shiftSelect") {
		t.Fatal("align")
	}
	html := mustRead(t, "web/composer/index.html")
	if strings.Contains(html, "align-left") || strings.Contains(mustRead(t, "web/composer/icons.svg"), "tabler-layout-align-left") {
		t.Fatal("align icons")
	}
	if !strings.Contains(js, "function groupTargets") || !strings.Contains(js, `group-slot").disabled = !groupTargets().length`) {
		t.Fatal("group")
	}
	paint := strings.Index(js, `name.className = "chrome-name"`)
	if paint < 0 || !strings.Contains(js[paint-160:paint], "s.id === sel") {
		t.Fatal("plot name for one slot")
	}
}

func TestExportImportCollection(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	if err := os.WriteFile(filepath.Join(s.mediaDir, "spare.png"), png1x1, 0644); err != nil {
		t.Fatal(err)
	}
	var n0 int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM collections`).Scan(&n0); err != nil {
		t.Fatal(err)
	}
	res, b := doJSON(t, "POST", ts+"/api/collections/import", "nope")
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode, string(b))
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM collections`).Scan(&n); err != nil || n != n0 {
		t.Fatal(n, err)
	}
	resGet, err := http.Get(ts + "/api/collections/main/export")
	if err != nil {
		t.Fatal(err)
	}
	zipBytes, _ := io.ReadAll(resGet.Body)
	resGet.Body.Close()
	if resGet.StatusCode != 200 {
		t.Fatal(resGet.StatusCode, string(zipBytes))
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if !names["collection.json"] || !names["media/logo.png"] || names["media/spare.png"] {
		t.Fatal(names)
	}
	if err := os.Remove(filepath.Join(s.mediaDir, "logo.png")); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodPost, ts+"/api/collections/import", bytes.NewReader(zipBytes))
	resPost, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resPost.Body)
	resPost.Body.Close()
	if resPost.StatusCode != 200 {
		t.Fatal(resPost.StatusCode, string(body))
	}
	var imported Collection
	if json.Unmarshal(body, &imported) != nil || imported.Label != "Main copy" || imported.ID == "" {
		t.Fatal(string(body))
	}
	if s.activeCollection() != "main" {
		t.Fatal(s.activeCollection())
	}
	var path string
	if err := s.db.QueryRow(`SELECT media_path FROM slots WHERE collection_id=? AND id=?`, imported.ID, "logo").Scan(&path); err != nil || path != "logo.png" {
		t.Fatal(path, err)
	}
	got, err := os.ReadFile(filepath.Join(s.mediaDir, "logo.png"))
	if err != nil || !bytes.Equal(got, png1x1) {
		t.Fatal(err)
	}
	for _, page := range []string{"web/composer/index.html", "web/triggers/index.html"} {
		html := mustRead(t, page)
		if !strings.Contains(html, "file-col-export") || !strings.Contains(html, "> Export") || !strings.Contains(html, "file-col-import") || !strings.Contains(html, "> Import") {
			t.Fatal(page)
		}
	}
}

func TestOpacity(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/banner", map[string]any{
		"id": "banner", "label": "Banner", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi", "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var saved Slot
	if json.Unmarshal(b, &saved) != nil || saved.Look.Opacity != 100 || strings.Contains(string(b), `"opacity"`) {
		t.Fatal("omitted stays fully visible", string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/pic", map[string]any{
		"id": "pic", "label": "Pic", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "image", "media_path": "", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"opacity": 40},
	})
	if res.StatusCode != 200 || json.Unmarshal(b, &saved) != nil || saved.Look.Opacity != 40 || !strings.Contains(string(b), `"opacity":40`) {
		t.Fatal("image opacity", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/pop", map[string]any{
		"id": "pop", "label": "Pop", "x": 0, "y": 0, "w": 40, "h": 40, "z": 1,
		"media_kind": "confetti", "playback": "once", "enabled": true,
		"look": map[string]any{"opacity": 40},
	})
	if res.StatusCode != 200 || json.Unmarshal(b, &saved) != nil || saved.Look.Opacity != 100 || strings.Contains(string(b), `"opacity"`) {
		t.Fatal("confetti drops opacity", res.StatusCode, string(b))
	}
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, `sliderRow("f-opacity", "Opacity"`) || !strings.Contains(js, "fill.style.opacity") || !strings.Contains(js, `String(opEl.value).trim() === ""`) {
		t.Fatal("composer opacity")
	}
	ov := mustRead(t, "web/overlay/app.js")
	if !strings.Contains(ov, `setProperty("--op"`) || !strings.Contains(mustRead(t, "web/overlay/style.css"), "var(--op, 1)") || !strings.Contains(ov, "el.style.opacity = solid(msg.look)") {
		t.Fatal("overlay opacity")
	}
}

func TestMediaFit(t *testing.T) {
	s, ts := testSrv(t)
	putLogo(t, s, ts)
	res, b := doJSON(t, "PUT", ts+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "Logo", "x": 100, "y": 40, "w": 320, "h": 180, "z": 1,
		"media_kind": "image", "media_path": "logo.png", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"media_fit": "cover"},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var saved Slot
	if json.Unmarshal(b, &saved) != nil || saved.Look.MediaFit != "cover" || !strings.Contains(string(b), `"media_fit":"cover"`) {
		t.Fatal("image cover", string(b))
	}
	var st struct {
		Slots []Slot `json:"slots"`
	}
	getJSON(t, ts, "/api/state", &st)
	found := false
	for _, sl := range st.Slots {
		if sl.ID == "logo" {
			found = true
			if sl.Look.MediaFit != "cover" {
				t.Fatal("state cover", sl.Look.MediaFit)
			}
		}
	}
	if !found {
		t.Fatal("logo missing")
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	show := readType(t, c, "show", 2*time.Second)
	lk, _ := show["look"].(map[string]any)
	if lk["media_fit"] != "cover" {
		t.Fatal("show cover", show)
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/banner", map[string]any{
		"id": "banner", "label": "Banner", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"media_fit": "cover"},
	})
	if res.StatusCode != 200 || json.Unmarshal(b, &saved) != nil || saved.Look.MediaFit == "cover" || strings.Contains(string(b), `"media_fit"`) {
		t.Fatal("text drops media_fit", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/pop", map[string]any{
		"id": "pop", "label": "Pop", "x": 0, "y": 0, "w": 40, "h": 40, "z": 1,
		"media_kind": "confetti", "playback": "once", "enabled": true,
		"look": map[string]any{"media_fit": "cover"},
	})
	if res.StatusCode != 200 || json.Unmarshal(b, &saved) != nil || saved.Look.MediaFit == "cover" || strings.Contains(string(b), `"media_fit"`) {
		t.Fatal("confetti drops media_fit", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "Logo", "x": 100, "y": 40, "w": 320, "h": 180, "z": 1,
		"media_kind": "image", "media_path": "logo.png", "playback": "once", "volume": 100, "enabled": true,
		"look": map[string]any{"media_fit": "fill"},
	})
	if res.StatusCode != 400 {
		t.Fatal("unknown media_fit", res.StatusCode, string(b))
	}
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, "Contain") || !strings.Contains(js, "Cover") || !strings.Contains(js, `s.look.media_fit === "cover"`) {
		t.Fatal("composer media fit")
	}
	ov := mustRead(t, "web/overlay/app.js")
	if !strings.Contains(ov, `look.media_fit === "cover"`) || !strings.Contains(ov, "objectFit") {
		t.Fatal("overlay media fit")
	}
}

func TestSoloAudio(t *testing.T) {
	s, ts := testSrv(t)
	var kv map[string]string
	getJSON(t, ts, "/api/settings", &kv)
	if kv["solo_audio"] != "0" {
		t.Fatal(kv["solo_audio"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"solo_audio": "1"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["solo_audio"] != "1" {
		t.Fatal(kv["solo_audio"])
	}
	if err := os.WriteFile(filepath.Join(s.mediaDir, "a.mp3"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.mediaDir, "b.mp3"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.mediaDir, "logo.png"), png1x1, 0644); err != nil {
		t.Fatal(err)
	}
	put := func(id, kind, path string) {
		t.Helper()
		res, b := doJSON(t, "PUT", ts+"/api/slots/"+id, map[string]any{
			"id": id, "label": id, "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
			"media_kind": kind, "media_path": path, "text_template": "",
			"playback": "loop", "duration_ms": nil, "volume": 100, "enabled": true,
		})
		if res.StatusCode != 200 {
			t.Fatal(id, res.StatusCode, string(b))
		}
	}
	put("a", "audio", "a.mp3")
	put("b", "audio", "b.mp3")
	put("logo", "image", "logo.png")
	doJSON(t, "POST", ts+"/api/popup/a", nil)
	doJSON(t, "POST", ts+"/api/popup/logo", nil)
	doJSON(t, "POST", ts+"/api/popup/b", nil)
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	if slotVisible(st, "a") || !slotVisible(st, "b") || !slotVisible(st, "logo") {
		t.Fatal("solo", slotVisible(st, "a"), slotVisible(st, "b"), slotVisible(st, "logo"))
	}
	var nA, nB int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM visible WHERE slot_id=?`, "a").Scan(&nA); err != nil || nA != 0 {
		t.Fatal("stopped row", nA, err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM visible WHERE slot_id=?`, "b").Scan(&nB); err != nil || nB != 1 {
		t.Fatal("survivor row", nB, err)
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"token": "keep"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["solo_audio"] != "1" || kv["token"] != "keep" {
		t.Fatal(kv["solo_audio"], kv["token"])
	}
	if strings.Contains(mustRead(t, "web/triggers/index.html"), "Solo audio") {
		t.Fatal("triggers has Solo audio")
	}
	menu := mustRead(t, "web/shared/menu.js")
	if !strings.Contains(menu, `getElementById("solo-audio")`) || !strings.Contains(menu, "solo_audio") {
		t.Fatal("solo audio payload is composer-only")
	}
	if !strings.Contains(mustRead(t, "web/composer/index.html"), "Solo audio") {
		t.Fatal("composer settings")
	}
}

func TestMutePreviewAudio(t *testing.T) {
	s, ts := testSrv(t)
	var kv map[string]string
	getJSON(t, ts, "/api/settings", &kv)
	if kv["overlay_preview_mute"] != "0" {
		t.Fatal(kv["overlay_preview_mute"])
	}
	if _, err := s.db.Exec(`DELETE FROM settings WHERE key='overlay_preview_mute'`); err != nil {
		t.Fatal(err)
	}
	getJSON(t, ts, "/api/settings", &kv)
	if kv["overlay_preview_mute"] != "0" {
		t.Fatal("missing row", kv["overlay_preview_mute"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"overlay_preview_mute": "1"})
	getJSON(t, ts, "/api/settings", &kv)
	if kv["overlay_preview_mute"] != "1" {
		t.Fatal(kv["overlay_preview_mute"])
	}
	html := mustRead(t, "web/composer/index.html")
	preview := strings.Index(html, "Overlay preview background")
	mute := strings.Index(html, "Mute preview audio")
	if preview < 0 || mute < preview {
		t.Fatal("Mute preview audio must follow Overlay preview background")
	}
	if !strings.Contains(html, `id="overlay-preview-mute"`) {
		t.Fatal("composer mute checkbox")
	}
	trig := mustRead(t, "web/triggers/index.html")
	if strings.Contains(trig, "Mute preview audio") || strings.Contains(trig, "overlay-preview-mute") {
		t.Fatal("triggers settings must not have Mute preview audio")
	}
	menu := mustRead(t, "web/shared/menu.js")
	if !strings.Contains(menu, `getElementById("overlay-preview-mute")`) || !strings.Contains(menu, "overlay_preview_mute") {
		t.Fatal("mute preview payload is composer-only")
	}
	c := wsDial(t, ts)
	cfg := readType(t, c, "config", 2*time.Second)
	if cfg["overlay_preview_mute"] != "1" {
		t.Fatal(cfg["overlay_preview_mute"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"overlay_preview_mute": "0"})
	cfg = readType(t, c, "config", 2*time.Second)
	if cfg["overlay_preview_mute"] != "0" {
		t.Fatal(cfg["overlay_preview_mute"])
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"overlay_preview_mute": "nope"})
	cfg = readType(t, c, "config", 2*time.Second)
	if cfg["overlay_preview_mute"] != "0" {
		t.Fatal("junk mute must stay off on overlay config", cfg["overlay_preview_mute"])
	}
	js := mustRead(t, "web/overlay/app.js")
	if !strings.Contains(js, "overlay_preview_mute") || !strings.Contains(js, "previewMuted()") {
		t.Fatal("overlay applies overlay_preview_mute on config")
	}
	if !strings.Contains(js, "if (previewMuted()) return;") {
		t.Fatal("click-to-unlock must not unmute Overlay preview while mute is on")
	}
}

func TestSoloAudioParallel(t *testing.T) {
	s, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"solo_audio": "1"})
	if err := os.WriteFile(filepath.Join(s.mediaDir, "a.mp3"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.mediaDir, "b.mp3"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	put := func(id, path string) {
		t.Helper()
		res, b := doJSON(t, "PUT", ts+"/api/slots/"+id, map[string]any{
			"id": id, "label": id, "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
			"media_kind": "audio", "media_path": path, "text_template": "",
			"playback": "loop", "duration_ms": 5000, "volume": 100, "enabled": true,
		})
		if res.StatusCode != 200 {
			t.Fatal(id, res.StatusCode, string(b))
		}
	}
	put("a", "a.mp3")
	put("b", "b.mp3")
	ov := mustRead(t, "web/overlay/app.js")
	if !strings.Contains(ov, "Number(n._seq) !== Number(seq)") || !strings.Contains(ov, "n._seq = msg.seq") {
		t.Fatal("stale stop must not hide a newer take")
	}
	post := func(id string) int {
		res, err := http.Post(ts+"/api/popup/"+id, "application/json", nil)
		if err != nil {
			t.Error(err)
			return 0
		}
		res.Body.Close()
		return res.StatusCode
	}
	for i := 0; i < 30; i++ {
		doJSON(t, "POST", ts+"/api/popup/stop_all", nil)
		var wg sync.WaitGroup
		codes := make([]int, 2)
		wg.Add(2)
		go func() { defer wg.Done(); codes[0] = post("a") }()
		go func() { defer wg.Done(); codes[1] = post("b") }()
		wg.Wait()
		if codes[0] != 200 || codes[1] != 200 {
			t.Fatal("fire", i, codes)
		}
		var st map[string]any
		getJSON(t, ts, "/api/state", &st)
		n := 0
		if slotVisible(st, "a") {
			n++
		}
		if slotVisible(st, "b") {
			n++
		}
		if n != 1 {
			t.Fatal("one sound stays", i, n)
		}
	}
}

func TestImportRejectsBadCollection(t *testing.T) {
	s, ts := testSrv(t)
	var n0 int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM collections`).Scan(&n0); err != nil {
		t.Fatal(err)
	}
	post := func(pack colPack) int {
		t.Helper()
		raw, err := json.Marshal(pack)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.Create("collection.json")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		req, _ := http.NewRequest(http.MethodPost, ts+"/api/collections/import", &buf)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	slot := packSlot{ID: "a", Label: "A", MediaKind: "text"}
	ov := func(places ...packPlace) []packOv {
		return []packOv{{Label: "Main", CanvasW: 1920, CanvasH: 1080, Placements: places}}
	}
	if post(colPack{Label: "Nope", Overlays: []packOv{}}) != 400 {
		t.Fatal("empty overlays")
	}
	if post(colPack{Label: "Nope", Slots: []packSlot{slot}, Overlays: ov(
		packPlace{SlotID: "a", W: 40, H: 40, Enabled: true},
		packPlace{SlotID: "a", X: 8, W: 40, H: 40, Enabled: true},
	)}) != 400 {
		t.Fatal("duplicate placement")
	}
	if post(colPack{Label: "Nope", Slots: []packSlot{slot}, Overlays: ov(
		packPlace{SlotID: "a", ParentID: "gone", W: 40, H: 40, Enabled: true},
	)}) != 400 {
		t.Fatal("missing parent")
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM collections`).Scan(&n); err != nil || n != n0 {
		t.Fatal(n, err)
	}
}

func TestTimeLeft(t *testing.T) {
	const mark = "[[time left]]"
	comp := mustRead(t, "web/composer/app.js")
	if !strings.Contains(comp, "Time left") || !strings.Contains(comp, mark) || !strings.Contains(comp, "dataset.mark") {
		t.Fatal("composer chip")
	}
	got := renderTemplate("in "+mark+" {missing} {user}", map[string]string{"user": "Ada"})
	if got != "in "+mark+"  Ada" {
		t.Fatal(got)
	}
	ov := mustRead(t, "web/overlay/app.js")
	start := strings.Index(ov, "function paintTimeLeft(")
	end := strings.Index(ov, "function show(")
	if start < 0 || end < start {
		t.Fatal("overlay tick")
	}
	block := ov[start:end]
	if !strings.Contains(ov, mark) || !strings.Contains(block, "TIME_LEFT") || !strings.Contains(block, "setInterval") || strings.Contains(block, "chat") {
		t.Fatal("overlay tick reads chat or skips the mark")
	}

	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/banner", map[string]any{
		"id": "banner", "label": "Banner", "x": 0, "y": 0, "w": 400, "h": 80, "z": 0,
		"media_kind": "text", "text_template": "Hi " + mark, "playback": "once",
		"duration_ms": 5000, "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/banner", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	if show["text"] != "Hi "+mark {
		t.Fatal("show text", show["text"])
	}
	time.Sleep(300 * time.Millisecond)
	c2 := wsDial(t, ts)
	readType(t, c2, "config", 2*time.Second)
	snap := readType(t, c2, "snapshot", 2*time.Second)
	rows, _ := snap["visible"].([]any)
	var left float64
	for _, raw := range rows {
		row, _ := raw.(map[string]any)
		if row["id"] != "banner" {
			continue
		}
		left, _ = row["duration_ms"].(float64)
	}
	if left <= 0 || left > 4800 {
		t.Fatal("snapshot restarts the full duration", left)
	}
}

func TestOverlayPerf(t *testing.T) {
	if strings.Contains(mustRead(t, "web/overlay/index.html"), "pixi.min.js") {
		t.Fatal("overlay html loads pixi up front")
	}
	if !strings.Contains(mustRead(t, "web/composer/index.html"), "/shared/vendor/pixi/pixi.min.js") {
		t.Fatal("composer keeps pixi")
	}
	if strings.Contains(mustRead(t, "web/overlay/style.css"), "will-change") {
		t.Fatal("stylesheet leaves will-change on")
	}
	js := mustRead(t, "web/overlay/app.js")
	primeAt := strings.Index(js, "function primeWill(")
	takeAt := strings.Index(js, "function takeVideo(")
	if primeAt < 0 || takeAt < primeAt {
		t.Fatal("primeWill")
	}
	prime := js[primeAt:takeAt]
	flatAt := strings.Index(prime, `data-flat") === "1"`)
	setAt := strings.Index(prime, `willChange = "transform, opacity"`)
	if flatAt < 0 || setAt < flatAt {
		t.Fatal("will-change on a flat slot")
	}
	hideAt := strings.Index(js, "function hide(")
	if hideAt < 0 {
		t.Fatal("older hide clears will-change")
	}
	hide := js[hideAt:]
	toAt := strings.Index(hide, "setTimeout")
	if toAt < 0 {
		t.Fatal("older hide clears will-change")
	}
	timeout := hide[toAt:]
	genAt := strings.Index(timeout, "hideGen[id] !== g")
	clrAt := strings.Index(timeout, `willChange = ""`)
	if genAt < 0 || clrAt < genAt {
		t.Fatal("older hide clears will-change")
	}
	if strings.Index(hide, "primeWill(") < 0 || strings.Index(hide, "primeWill(") > strings.Index(hide, `classList.remove("is-on")`) {
		t.Fatal("will-change before is-on drops")
	}

	ptAt := strings.Index(js, "function paintTimeLeft(")
	armAt := strings.Index(js, "function armClock(")
	if ptAt < 0 || armAt < ptAt {
		t.Fatal("time left tick")
	}
	pt := js[ptAt:armAt]
	relAt := strings.Index(pt, "if (relayout")
	if relAt < 0 || !strings.Contains(pt[relAt:], "applyLook") || !strings.Contains(pt[:relAt], "ticker-copy") {
		t.Fatal("time left tick")
	}
	head := pt[:relAt]
	if strings.Contains(head, "applyLook") || strings.Contains(head, "fillHeight") || strings.Contains(head, "paceTicker") || strings.Contains(head, "--ticker-ms") {
		t.Fatal("tick measures")
	}

	look := mustRead(t, "web/shared/look.js")
	if !strings.Contains(look, "_heshFs") || !strings.Contains(look, "clientWidth") || !strings.Contains(look, "clientHeight") || !strings.Contains(look, "font_size") || !strings.Contains(look, "textContent") {
		t.Fatal("shrink cache key")
	}
	if !strings.Contains(look, `fonts.status === "loaded"`) {
		t.Fatal("cache before fonts")
	}
	shrink := strings.Index(look, `fit !== "shrink"`)
	if shrink < 0 {
		t.Fatal("cache after the shrink loop")
	}
	tail := look[shrink:]
	if strings.Index(tail, "scrollWidth") < strings.Index(tail, "cachedFs(") {
		t.Fatal("cache after the shrink loop")
	}

	ensAt := strings.Index(js, "function ensurePixi(")
	sendAt := strings.Index(js, "function sendEnded(")
	if ensAt < 0 || sendAt < ensAt {
		t.Fatal("startTheme waits on the marked theme script")
	}
	block := js[ensAt:sendAt]
	if !strings.Contains(block, "data-pixi") || !strings.Contains(block, "pixi.min.js") || !strings.Contains(block, ".then(") {
		t.Fatal("startTheme waits on the marked theme script")
	}
	if strings.Contains(block, "popup.isConnected") || !strings.Contains(block, "panel.isConnected") || !strings.Contains(block, "pixiPromise = null") {
		t.Fatal("pixi start follows a detached panel or a failed load never retries")
	}
	emAt := strings.Index(js, "function mountEmotes(")
	flatFn := strings.Index(js, "function flatMedia(")
	if emAt < 0 || flatFn < emAt || strings.Contains(js[emAt:flatFn], "pixi") {
		t.Fatal("confetti or emotes load pixi")
	}
	if !strings.Contains(js, `preload = "none"`) || !strings.Contains(js, `preload = "auto"`) || !strings.Contains(js, "videoPool") || strings.Contains(js, ".load(") {
		t.Fatal("video pool")
	}
	parkAt := strings.Index(js, "function parkVideo(")
	relFn := strings.Index(js, "function releaseMedia(")
	if parkAt < 0 || relFn < parkAt {
		t.Fatal("pool keyed by seq")
	}
	park := js[parkAt:relFn]
	if strings.Contains(park, "mediaSrc") || strings.Contains(park, "?s=") {
		t.Fatal("pool keyed by seq")
	}
	patchAt := strings.Index(js, "function patchKind(")
	updAt := strings.Index(js, "function update(")
	if patchAt < 0 || updAt < patchAt || !strings.Contains(js[patchAt:updAt], "_heshURL") || !strings.Contains(js[patchAt:updAt], "el.loop") || !strings.Contains(js[patchAt:updAt], "_heshEnded") {
		t.Fatal("update restarts a pooled video")
	}
	takeAt2 := strings.Index(js, "function takeVideo(")
	parkAt2 := strings.Index(js, "function parkVideo(")
	if takeAt2 < 0 || parkAt2 < takeAt2 || !strings.Contains(js[takeAt2:parkAt2], "_heshReplay") || !strings.Contains(js, "el._heshReplay") {
		t.Fatal("pooled replay treats the old end as a new one")
	}
	fillAt := strings.Index(js, "function fillKind(")
	mountAt := strings.Index(js, "function mountEmotes(")
	if fillAt < 0 || mountAt < fillAt {
		t.Fatal("fillKind")
	}
	fill := js[fillAt:mountAt]
	if strings.Index(fill, `preload = "auto"`) < strings.Index(fill, "el._heshStart = start") {
		t.Fatal("preload before the play handler")
	}

	obs := mustRead(t, "obs.go")
	fnAt := strings.Index(obs, "func obsBrowserSettings")
	fnEnd := strings.Index(obs, "func (o *obsClient) ensureBrowserSource")
	if fnAt < 0 || fnEnd < fnAt {
		t.Fatal("fps_custom")
	}
	fn := obs[fnAt:fnEnd]
	fpsAt := strings.Index(fn, `"fps_custom"`)
	if fpsAt < 0 || fpsAt+40 > len(fn) || !strings.Contains(fn[fpsAt:fpsAt+40], "false") {
		t.Fatal("fps_custom")
	}
	for _, name := range []string{"../../docs/md/obs.md", "../../docs/md/overlay.md"} {
		page := mustRead(t, name)
		if !strings.Contains(page, "Custom FPS 30") || !strings.Contains(page, "Hardware Acceleration") || !strings.Contains(page, "smaller canvas") {
			t.Fatal(name)
		}
	}

	s, ts := testSrv(t)
	dir := filepath.Join(s.dataDir, "themes", "pixi-drop")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "theme.css"), []byte("/*x*/"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "theme.js"), []byte("var PIXI = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	res, err := http.Get(ts + "/overlay/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if res.StatusCode != 200 || strings.Contains(html, "pixi.min.js") {
		t.Fatal("served overlay loads pixi", res.StatusCode)
	}
	if !strings.Contains(html, `data-pixi="1" src="/shared/themes/lcd-glass/theme.js"`) {
		t.Fatal("lcd-glass mark")
	}
	if !strings.Contains(html, `data-pixi="1" src="/shared/themes/pixi-drop/theme.js"`) {
		t.Fatal("data-dir mark")
	}
	if strings.Contains(html, `data-pixi="1" src="/shared/themes/base/theme.js"`) {
		t.Fatal("base marked")
	}
}

func TestLayerFind(t *testing.T) {
	html := mustRead(t, "web/composer/index.html")
	find := strings.Index(html, `id="layer-find"`)
	list := strings.Index(html, `id="layer-list"`)
	if find < 0 || list < find || !strings.Contains(html[find-40:find], "Find") {
		t.Fatal("layer-list Find field")
	}
	if !strings.Contains(html, `id="emote-find"`) {
		t.Fatal("emotes Find")
	}
	js := mustRead(t, "web/composer/app.js")
	start := strings.Index(js, "function layerHit(")
	end := strings.Index(js, "function layerListed(")
	if start < 0 || end < start {
		t.Fatal("layer filter")
	}
	hit := js[start:end]
	if !strings.Contains(hit, "s.label") || !strings.Contains(hit, "s.id") {
		t.Fatal("filter reads label and id")
	}
	if !strings.Contains(js, `addEventListener("input", applyLayerFind)`) || !strings.Contains(js, "if (layerQuery()) return;") {
		t.Fatal("find rebuilds the plot or reorders hidden rows")
	}
	if strings.Contains(mustRead(t, "web/triggers/index.html"), "layer-find") {
		t.Fatal("triggers layer find")
	}
}

func TestSBFill(t *testing.T) {
	var data map[string]any
	if json.Unmarshal([]byte(`{"raider":{"name":"Ada"},"viewers":12}`), &data) != nil {
		t.Fatal("json")
	}
	vars := sbFill("Twitch", "Raid", data)
	if vars["user"] != "Ada" || vars["amount"] != "12" {
		t.Fatal(vars)
	}
	if json.Unmarshal([]byte(`{"user":{"name":"Anon"},"anonymous":true,"bits":50,"text":"hi"}`), &data) != nil {
		t.Fatal("json")
	}
	vars = sbFill("Twitch", "Cheer", data)
	if _, ok := vars["user"]; ok || vars["amount"] != "50" || vars["message"] != "hi" {
		t.Fatal(vars)
	}
	if json.Unmarshal([]byte(`{"user":{"name":"Bob"},"text":"yo","broadcaster":{"name":"Host"}}`), &data) != nil {
		t.Fatal("json")
	}
	vars = sbFill("Twitch", "ChatMessage", data)
	if vars["user"] != "Bob" || vars["message"] != "yo" || vars["tier"] != "" || vars["gifter"] != "" {
		t.Fatal(vars)
	}
	if json.Unmarshal([]byte(`{"user":{"name":"Pat"},"amount":"$1.00","message":"thanks"}`), &data) != nil {
		t.Fatal("json")
	}
	vars = sbFill("YouTube", "SuperChat", data)
	if vars["user"] != "Pat" || vars["amount"] != "$1.00" || vars["message"] != "thanks" {
		t.Fatal(vars)
	}
	if json.Unmarshal([]byte(`{"user":{"name":"Bea"},"recipient":{"name":"Ada"},"subTier":"1000"}`), &data) != nil {
		t.Fatal("json")
	}
	vars = sbFill("Twitch", "GiftSub", data)
	if vars["user"] != "Ada" || vars["gifter"] != "Bea" || vars["amount"] != "1" || vars["tier"] != "1000" {
		t.Fatal(vars)
	}
	if json.Unmarshal([]byte(`{"user":{"name":"Bea"},"total":10,"subTier":"1000"}`), &data) != nil {
		t.Fatal("json")
	}
	vars = sbFill("Twitch", "GiftBomb", data)
	if vars["user"] != "Bea" || vars["amount"] != "10" || vars["tier"] != "1000" {
		t.Fatal(vars)
	}
}

func TestSBSkipBombGiftSub(t *testing.T) {
	bomb := map[string]any{"fromCommunitySubGift": true, "communitySubGiftCount": 10.0}
	if !sbSkipBombGiftSub("Twitch", "GiftSub", bomb) {
		t.Fatal("bomb")
	}
	if !sbSkipBombGiftSub("twitch", "giftsub", map[string]any{"fromCommunitySubGift": true, "communitySubGiftCount": 2.0}) {
		t.Fatal("count 2")
	}
	if sbSkipBombGiftSub("Twitch", "GiftSub", map[string]any{"fromCommunitySubGift": true, "communitySubGiftCount": 1.0}) {
		t.Fatal("one random")
	}
	if sbSkipBombGiftSub("Twitch", "GiftSub", map[string]any{"fromCommunitySubGift": false, "communitySubGiftCount": 10.0}) {
		t.Fatal("targeted")
	}
	if sbSkipBombGiftSub("Twitch", "GiftSub", map[string]any{"fromCommunitySubGift": true}) {
		t.Fatal("missing count")
	}
	if sbSkipBombGiftSub("Twitch", "GiftSub", nil) {
		t.Fatal("nil")
	}
	if sbSkipBombGiftSub("Twitch", "GiftBomb", bomb) {
		t.Fatal("GiftBomb")
	}
	if sbSkipBombGiftSub("Kick", "GiftSubscription", bomb) {
		t.Fatal("Kick")
	}
	if sbSkipBombGiftSub("YouTube", "MembershipGift", bomb) {
		t.Fatal("YouTube")
	}
}

func TestSBBindings(t *testing.T) {
	s, ts := testSrv(t)
	put := func(id, kind, parent string) {
		t.Helper()
		body := map[string]any{
			"id": id, "label": id, "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
			"media_kind": kind, "text_template": "Hi {user}", "playback": "once", "volume": 100, "enabled": true,
		}
		if parent != "" {
			body["parent_id"] = parent
		}
		res, b := doJSON(t, "PUT", ts+"/api/slots/"+id, body)
		if res.StatusCode != 200 {
			t.Fatal(id, res.StatusCode, string(b))
		}
	}
	put("banner", "text", "")
	put("box", "group", "")
	put("kid", "text", "box")
	res, b := doJSON(t, "POST", ts+"/api/slots/kid/sb", map[string]string{"source": "Twitch", "type": "Raid", "action": "fire"})
	if res.StatusCode != 404 {
		t.Fatal("member", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/banner/sb", map[string]string{"source": "nope", "type": "Nope", "action": "fire"})
	if res.StatusCode != 400 {
		t.Fatal("unknown", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/banner/sb", map[string]string{"source": "twitch", "type": "raid", "action": "fire", "reward_title": "nope"})
	var row sbBinding
	if res.StatusCode != 200 || json.Unmarshal(b, &row) != nil || row.Label != "Twitch · Raid" || row.Source != "Twitch" || row.Type != "Raid" || row.RewardTitle != "" || row.Action != "fire" {
		t.Fatal(res.StatusCode, string(b))
	}
	fireID := row.ID
	res, b = doJSON(t, "POST", ts+"/api/slots/banner/sb", map[string]string{"source": "Twitch", "type": "Raid", "action": "fire"})
	if res.StatusCode != 400 {
		t.Fatal("dup", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/banner/sb", map[string]string{"source": "Twitch", "type": "Raid", "action": "stop"})
	if res.StatusCode != 200 || json.Unmarshal(b, &row) != nil || row.Action != "stop" {
		t.Fatal("stop", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/banner/sb", map[string]string{"source": "Twitch", "type": "RewardRedemption", "action": "fire"})
	if res.StatusCode != 400 {
		t.Fatal("title", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/banner/sb", map[string]string{"source": "Twitch", "type": "RewardRedemption", "action": "fire", "reward_title": "Hydrate"})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/banner/sb", map[string]string{"source": "Twitch", "type": "RewardRedemption", "action": "fire", "reward_title": "hydrate"})
	if res.StatusCode != 400 {
		t.Fatal("title dup", res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/banner/sb/"+strconv.FormatInt(fireID, 10), map[string]string{"action": "stop"})
	if res.StatusCode != 400 {
		t.Fatal("put dup", res.StatusCode, string(b))
	}
	var st map[string]any
	getJSON(t, ts, "/api/state", &st)
	var bannerSB, kidHas bool
	for _, raw := range st["slots"].([]any) {
		sl := raw.(map[string]any)
		if sl["id"] == "kid" {
			_, kidHas = sl["streamerbot"]
		}
		if sl["id"] == "banner" {
			bannerSB = len(sl["streamerbot"].([]any)) == 3
		}
	}
	if !bannerSB || kidHas {
		t.Fatal("state", bannerSB, kidHas)
	}
	res, b = doJSON(t, "POST", ts+"/api/collections/main/duplicate", nil)
	var dup Collection
	if res.StatusCode != 200 || json.Unmarshal(b, &dup) != nil || dup.ID == "" || dup.ID == "main" {
		t.Fatal(res.StatusCode, string(b))
	}
	if s.activeCollection() != "main" {
		t.Fatal(s.activeCollection())
	}
	var nDup int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sb_bindings WHERE collection_id=?`, dup.ID).Scan(&nDup); err != nil || nDup != 3 {
		t.Fatal("duplicate", nDup, err)
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/banner/sb?collection="+dup.ID, map[string]string{"source": "Twitch", "type": "Follow", "action": "fire"})
	if res.StatusCode != 409 {
		t.Fatal("stale collection", res.StatusCode, string(b))
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sb_bindings WHERE collection_id=?`, dup.ID).Scan(&nDup); err != nil || nDup != 3 {
		t.Fatal("stale wrote", nDup, err)
	}
	res, b = doJSON(t, "POST", ts+"/api/slots/banner/sb?collection=main", map[string]string{"source": "Twitch", "type": "Follow", "action": "fire"})
	if res.StatusCode != 200 {
		t.Fatal("collection", res.StatusCode, string(b))
	}
	resGet, err := http.Get(ts + "/api/collections/main/export")
	if err != nil {
		t.Fatal(err)
	}
	zipBytes, _ := io.ReadAll(resGet.Body)
	resGet.Body.Close()
	req, _ := http.NewRequest(http.MethodPost, ts+"/api/collections/import", bytes.NewReader(zipBytes))
	resPost, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resPost.Body)
	resPost.Body.Close()
	var imported Collection
	if resPost.StatusCode != 200 || json.Unmarshal(body, &imported) != nil {
		t.Fatal(resPost.StatusCode, string(body))
	}
	if s.activeCollection() != "main" {
		t.Fatal("import activated")
	}
	var nImp int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sb_bindings WHERE collection_id=? AND slot_id=? AND type=?`, imported.ID, "banner", "Raid").Scan(&nImp); err != nil || nImp != 2 {
		t.Fatal("import", nImp, err)
	}
	res, b = doJSON(t, "DELETE", ts+"/api/slots/banner", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var left int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sb_bindings WHERE collection_id=? AND slot_id=?`, "main", "banner").Scan(&left); err != nil || left != 0 {
		t.Fatal("delete", left, err)
	}
}

func fakeSB(t *testing.T) (port string, push func(source, typ string, data any), setConnected func([]string), subscribed func() map[string][]string, raw func([]byte)) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var conn *websocket.Conn
	var wmu sync.Mutex
	connected := []string{"twitch", "youtube", "kick"}
	var lastSub map[string][]string
	write := func(c *websocket.Conn, b []byte) error {
		wmu.Lock()
		defer wmu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		return c.Write(ctx, websocket.MessageText, b)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		mu.Lock()
		if conn != nil {
			conn.Close(websocket.StatusNormalClosure, "")
		}
		conn = c
		mu.Unlock()
		hello, _ := json.Marshal(map[string]any{"request": "Hello"})
		if write(c, hello) != nil {
			return
		}
		for {
			_, b, err := c.Read(context.Background())
			if err != nil {
				return
			}
			var req struct {
				ID      string          `json:"id"`
				Request string          `json:"request"`
				Events  json.RawMessage `json:"events"`
			}
			if json.Unmarshal(b, &req) != nil || req.ID == "" {
				continue
			}
			if req.Request == "Subscribe" || req.Request == "UnSubscribe" {
				var ev map[string][]string
				if json.Unmarshal(req.Events, &ev) == nil && req.Request == "Subscribe" {
					mu.Lock()
					lastSub = ev
					mu.Unlock()
				}
			}
			resp := map[string]any{"status": "ok", "id": req.ID}
			switch req.Request {
			case "GetEvents":
				resp["events"] = map[string][]string{
					"twitch":  {"Raid", "Follow", "Cheer", "ChatMessage", "RewardRedemption", "Sub"},
					"youtube": {"SuperChat", "Message"},
					"kick":    {"Follow", "ChatMessage"},
				}
			case "GetBroadcaster":
				mu.Lock()
				resp["connected"] = append([]string(nil), connected...)
				mu.Unlock()
			}
			out, _ := json.Marshal(resp)
			if write(c, out) != nil {
				return
			}
		}
	})
	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)
	t.Cleanup(func() {
		srv.Close()
		ln.Close()
	})
	_, port, err = net.SplitHostPort(ln.Addr().String())
	if err != nil || port == "8080" {
		t.Fatal(ln.Addr())
	}
	send := func(body []byte) {
		t.Helper()
		mu.Lock()
		c := conn
		mu.Unlock()
		if c == nil {
			t.Fatal("no streamer.bot connection")
		}
		if err := write(c, body); err != nil {
			t.Fatal(err)
		}
	}
	raw = send
	push = func(source, typ string, data any) {
		t.Helper()
		body, _ := json.Marshal(map[string]any{
			"event": map[string]string{"source": source, "type": typ},
			"data":  data,
		})
		send(body)
	}
	setConnected = func(names []string) {
		mu.Lock()
		connected = append([]string(nil), names...)
		mu.Unlock()
	}
	subscribed = func() map[string][]string {
		mu.Lock()
		defer mu.Unlock()
		return lastSub
	}
	return port, push, setConnected, subscribed, raw
}

func waitSBGen(t *testing.T, s *Server, gen int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if s.sb.ready() && s.sb.generation() > gen {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("streamer.bot disconnected")
}

func waitShown(t *testing.T, base, id string, want bool) map[string]any {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	var st map[string]any
	for time.Now().Before(deadline) {
		st = map[string]any{}
		getJSON(t, base, "/api/state", &st)
		if slotVisible(st, id) == want {
			return st
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s visible=%v", id, want)
	return nil
}

func putText(t *testing.T, base, id, text string) {
	t.Helper()
	res, b := doJSON(t, "PUT", base+"/api/slots/"+id, map[string]any{
		"id": id, "label": id, "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": text, "playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(id, res.StatusCode, string(b))
	}
}

func bindSB(t *testing.T, base, id, source, typ, action, title string) int64 {
	t.Helper()
	res, b := doJSON(t, "POST", base+"/api/slots/"+id+"/sb", map[string]string{
		"source": source, "type": typ, "action": action, "reward_title": title,
	})
	if res.StatusCode != 200 {
		t.Fatal(id, source, typ, action, res.StatusCode, string(b))
	}
	var row sbBinding
	if json.Unmarshal(b, &row) != nil || row.ID == 0 {
		t.Fatal(string(b))
	}
	return row.ID
}

func TestSBPlatforms(t *testing.T) {
	s, ts := testSrv(t)
	if s.setting("sb_platforms") != "" {
		t.Fatal(s.setting("sb_platforms"))
	}
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"token": "keep"})
	if s.setting("sb_platforms") != "" || s.setting("token") != "keep" {
		t.Fatal("omit", s.setting("sb_platforms"))
	}
	port, _, setConnected, _, _ := fakeSB(t)
	setConnected([]string{"youtube"})
	res, b := doJSON(t, "PUT", ts+"/api/settings", map[string]string{"sb_host": "127.0.0.1", "sb_port": port})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	s.sb.unstub()
	waitSBGen(t, s, 0)
	var got map[string]string
	if json.Unmarshal([]byte(s.setting("sb_platforms")), &got) != nil || got["youtube"] != "1" || got["twitch"] != "0" || got["kick"] != "0" || got["tips"] != "0" {
		t.Fatal(s.setting("sb_platforms"))
	}
	explicit := `{"twitch":"1","youtube":"0","kick":"0","tips":"0","hardware":"0","other":"0"}`
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"sb_platforms": explicit})
	if s.setting("sb_platforms") != explicit {
		t.Fatal(s.setting("sb_platforms"))
	}
	setConnected([]string{"kick"})
	gen := s.sb.generation()
	s.sb.kick()
	waitSBGen(t, s, gen)
	if s.setting("sb_platforms") != explicit {
		t.Fatal("replaced", s.setting("sb_platforms"))
	}
	var h map[string]any
	getJSON(t, ts, "/api/health", &h)
	if h["streamerbot"] != true {
		t.Fatal(h["streamerbot"])
	}
}

func TestSBDispatch(t *testing.T) {
	s, ts := testSrv(t)
	port, push, _, sub, _ := fakeSB(t)
	allOn := `{"twitch":"1","youtube":"1","kick":"1","tips":"0","hardware":"0","other":"0"}`
	res, b := doJSON(t, "PUT", ts+"/api/settings", map[string]string{"sb_host": "127.0.0.1", "sb_port": port, "sb_platforms": allOn})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	s.sb.unstub()
	waitSBGen(t, s, 0)
	putText(t, ts, "banner", "{user} {amount}")
	fireID := bindSB(t, ts, "banner", "Twitch", "Raid", "fire", "")
	deadline := time.Now().Add(2 * time.Second)
	for {
		names := sub()["twitch"]
		ok := false
		for _, n := range names {
			if n == "Raid" {
				ok = true
			}
			if n == "*" {
				t.Fatal("subscribed to *")
			}
		}
		if ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("subscribe", sub())
		}
		time.Sleep(20 * time.Millisecond)
	}
	push("Twitch", "Raid", map[string]any{
		"isTest": true, "isFromSharedChatGuest": true,
		"raider": map[string]any{"name": "Ada"}, "viewers": 12,
	})
	st := waitShown(t, ts, "banner", true)
	ev := st["events"].([]any)[0].(map[string]any)
	var detail map[string]string
	if ev["action"] != "show" || json.Unmarshal([]byte(ev["detail"].(string)), &detail) != nil || detail["user"] != "Ada" || detail["amount"] != "12" {
		t.Fatal(ev)
	}
	res, b = doJSON(t, "DELETE", ts+"/api/slots/banner/sb/"+strconv.FormatInt(fireID, 10), nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	bindSB(t, ts, "banner", "Twitch", "Raid", "stop", "")
	push("Twitch", "Raid", map[string]any{"raider": map[string]any{"name": "Ada"}, "viewers": 3})
	st = waitShown(t, ts, "banner", false)
	ev = st["events"].([]any)[0].(map[string]any)
	if ev["action"] != "stop" || !strings.HasPrefix(ev["detail"].(string), "sb:") {
		t.Fatal(ev)
	}
	bindSB(t, ts, "banner", "Twitch", "Raid", "fire", "")
	push("Twitch", "Raid", map[string]any{"raider": map[string]any{"name": "Ada"}, "viewers": 4})
	waitShown(t, ts, "banner", true)
	putText(t, ts, "other", "{user}")
	bindSB(t, ts, "other", "Twitch", "Raid", "fire", "")
	push("Twitch", "Raid", map[string]any{"raider": map[string]any{"name": "Bea"}, "viewers": 8})
	waitShown(t, ts, "other", true)
	if !slotVisible(waitShown(t, ts, "banner", true), "banner") {
		t.Fatal("banner")
	}
	putText(t, ts, "redeem", "{user} {amount}")
	bindSB(t, ts, "redeem", "Twitch", "RewardRedemption", "fire", "Hydrate")
	push("Twitch", "RewardRedemption", map[string]any{
		"user": map[string]any{"name": "Sam"}, "userInput": "water",
		"reward": map[string]any{"title": "Hydrate me", "cost": 50},
	})
	time.Sleep(150 * time.Millisecond)
	st = map[string]any{}
	getJSON(t, ts, "/api/state", &st)
	if slotVisible(st, "redeem") {
		t.Fatal("title mismatch showed")
	}
	push("Twitch", "RewardRedemption", map[string]any{
		"user": map[string]any{"name": "Sam"}, "userInput": "water",
		"reward": map[string]any{"title": "hydrate", "cost": 50},
	})
	waitShown(t, ts, "redeem", true)
	putText(t, ts, "chat", "{user} {message}")
	bindSB(t, ts, "chat", "Twitch", "ChatMessage", "fire", "")
	push("Twitch", "ChatMessage", map[string]any{"user": map[string]any{"name": "Bob"}, "text": "yo"})
	st = waitShown(t, ts, "chat", true)
	var chatText string
	for _, raw := range st["slots"].([]any) {
		sl := raw.(map[string]any)
		if sl["id"] == "chat" {
			chatText, _ = sl["text"].(string)
		}
	}
	if chatText != "Bob yo" {
		t.Fatal(chatText)
	}
	putText(t, ts, "late", "{user}")
	bindSB(t, ts, "late", "Twitch", "Raid", "fire", "")
	off := `{"twitch":"0","youtube":"1","kick":"1","tips":"0","hardware":"0","other":"0"}`
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"sb_platforms": off})
	push("Twitch", "Raid", map[string]any{"raider": map[string]any{"name": "Cyd"}, "viewers": 1})
	time.Sleep(150 * time.Millisecond)
	st = map[string]any{}
	getJSON(t, ts, "/api/state", &st)
	if slotVisible(st, "late") {
		t.Fatal("unticked twitch showed")
	}
	var kept bool
	for _, raw := range st["slots"].([]any) {
		sl := raw.(map[string]any)
		if sl["id"] != "late" {
			continue
		}
		rows, _ := sl["streamerbot"].([]any)
		kept = len(rows) == 1
	}
	if !kept {
		t.Fatal("binding dropped")
	}
	on := `{"twitch":"1","youtube":"1","kick":"1","tips":"0","hardware":"0","other":"0"}`
	doJSON(t, "PUT", ts+"/api/settings", map[string]string{"sb_platforms": on})
	putText(t, ts, "gift", "{user} {amount} {gifter}")
	giftFire := bindSB(t, ts, "gift", "Twitch", "GiftSub", "fire", "")
	push("Twitch", "GiftSub", map[string]any{
		"fromCommunitySubGift": false, "communitySubGiftCount": 0,
		"user": map[string]any{"name": "Bea"}, "recipient": map[string]any{"name": "Ada"},
	})
	st = waitShown(t, ts, "gift", true)
	ev = st["events"].([]any)[0].(map[string]any)
	detail = map[string]string{}
	if ev["action"] != "show" || json.Unmarshal([]byte(ev["detail"].(string)), &detail) != nil || detail["user"] != "Ada" || detail["amount"] != "1" || detail["gifter"] != "Bea" {
		t.Fatal(ev)
	}
	doJSON(t, "POST", ts+"/api/popup/gift/stop", nil)
	waitShown(t, ts, "gift", false)
	push("Twitch", "GiftSub", map[string]any{
		"fromCommunitySubGift": true, "communitySubGiftCount": 1,
		"user": map[string]any{"name": "Bea"}, "recipient": map[string]any{"name": "Cyd"},
	})
	st = waitShown(t, ts, "gift", true)
	ev = st["events"].([]any)[0].(map[string]any)
	detail = map[string]string{}
	if ev["action"] != "show" || json.Unmarshal([]byte(ev["detail"].(string)), &detail) != nil || detail["user"] != "Cyd" || detail["amount"] != "1" {
		t.Fatal(ev)
	}
	doJSON(t, "POST", ts+"/api/popup/gift/stop", nil)
	waitShown(t, ts, "gift", false)
	push("Twitch", "GiftSub", map[string]any{
		"fromCommunitySubGift": true, "communitySubGiftCount": 10,
		"user": map[string]any{"name": "Bea"}, "recipient": map[string]any{"name": "Dee"},
	})
	time.Sleep(150 * time.Millisecond)
	st = map[string]any{}
	getJSON(t, ts, "/api/state", &st)
	if slotVisible(st, "gift") {
		t.Fatal("bomb GiftSub showed")
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/gift?user=Url&amount=1", nil)
	if res.StatusCode != 200 {
		t.Fatal("fetch", res.StatusCode, string(b))
	}
	waitShown(t, ts, "gift", true)
	doJSON(t, "POST", ts+"/api/popup/gift/stop", nil)
	waitShown(t, ts, "gift", false)
	push("Twitch", "GiftSub", map[string]any{
		"fromCommunitySubGift": true,
		"user":                 map[string]any{"name": "Bea"}, "recipient": map[string]any{"name": "Eve"},
	})
	waitShown(t, ts, "gift", true)
	res, b = doJSON(t, "DELETE", ts+"/api/slots/gift/sb/"+strconv.FormatInt(giftFire, 10), nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	bindSB(t, ts, "gift", "Twitch", "GiftSub", "stop", "")
	push("Twitch", "GiftSub", map[string]any{
		"fromCommunitySubGift": true, "communitySubGiftCount": 10,
		"user": map[string]any{"name": "Bea"}, "recipient": map[string]any{"name": "Fay"},
	})
	time.Sleep(150 * time.Millisecond)
	st = map[string]any{}
	getJSON(t, ts, "/api/state", &st)
	if !slotVisible(st, "gift") {
		t.Fatal("bomb GiftSub stopped")
	}
	ev = st["events"].([]any)[0].(map[string]any)
	if ev["action"] == "stop" && ev["slot_id"] == "gift" {
		t.Fatal(ev)
	}
	putText(t, ts, "bomb", "{user} {amount}")
	bindSB(t, ts, "bomb", "Twitch", "GiftBomb", "fire", "")
	push("Twitch", "GiftBomb", map[string]any{
		"user": map[string]any{"name": "Bea"}, "total": 10,
	})
	st = waitShown(t, ts, "bomb", true)
	ev = st["events"].([]any)[0].(map[string]any)
	detail = map[string]string{}
	if ev["action"] != "show" || json.Unmarshal([]byte(ev["detail"].(string)), &detail) != nil || detail["user"] != "Bea" || detail["amount"] != "10" {
		t.Fatal(ev)
	}
}

func TestSBBigEvent(t *testing.T) {
	s, ts := testSrv(t)
	port, push, _, _, raw := fakeSB(t)
	allOn := `{"twitch":"1","youtube":"1","kick":"1","tips":"0","hardware":"0","other":"0"}`
	res, b := doJSON(t, "PUT", ts+"/api/settings", map[string]string{"sb_host": "127.0.0.1", "sb_port": port, "sb_platforms": allOn})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	s.sb.unstub()
	waitSBGen(t, s, 0)
	putText(t, ts, "banner", "{user}")
	bindSB(t, ts, "banner", "Twitch", "Raid", "fire", "")
	raw([]byte("not-json"))
	name := strings.Repeat("A", 40*1024)
	push("Twitch", "Raid", map[string]any{"raider": map[string]any{"name": name}, "viewers": 1})
	st := waitShown(t, ts, "banner", true)
	var text string
	for _, raw := range st["slots"].([]any) {
		sl := raw.(map[string]any)
		if sl["id"] == "banner" {
			text, _ = sl["text"].(string)
		}
	}
	if text != name {
		t.Fatal(len(text))
	}
}

func TestSBPicker(t *testing.T) {
	_, ts := testSrv(t)
	var body map[string]any
	getJSON(t, ts, "/api/streamerbot/events", &body)
	groups, _ := body["groups"].([]any)
	seen := map[string]bool{}
	var twitchMore, twitchAlerts bool
	for _, raw := range groups {
		g := raw.(map[string]any)
		key, _ := g["key"].(string)
		seen[key] = true
		if key != "twitch" {
			continue
		}
		for _, item := range g["alerts"].([]any) {
			if item.(map[string]any)["type"] == "Raid" {
				twitchAlerts = true
			}
		}
		for _, item := range g["more"].([]any) {
			if item.(map[string]any)["type"] == "ChatMessage" {
				twitchMore = true
			}
		}
	}
	if !twitchAlerts || !twitchMore || !seen["youtube"] || !seen["kick"] || seen["tips"] {
		t.Fatal(seen, twitchAlerts, twitchMore)
	}
}

func TestSBPages(t *testing.T) {
	switches := []string{"Twitch", "YouTube", "Kick", "Tips", "Hardware", "Other"}
	for _, page := range []string{"web/composer/index.html", "web/triggers/index.html"} {
		html := mustRead(t, page)
		if !strings.Contains(html, `id="set-sb"`) || !strings.Contains(html, "Streamer.bot") {
			t.Fatal(page, "settings")
		}
		for _, word := range switches {
			if !strings.Contains(html, word) {
				t.Fatal(page, word)
			}
		}
	}
	js := mustRead(t, "web/triggers/app.js")
	for _, word := range []string{"Add Streamer.bot event", "Find", "More", "On a slot", "Fire", "Stop", "Reward title"} {
		if !strings.Contains(js, word) {
			t.Fatal(word)
		}
	}
	if !strings.Contains(js, "!sbShown(b)") {
		t.Fatal("a platform that is off still paints the line")
	}
	comp := mustRead(t, "web/composer/app.js")
	if strings.Contains(comp, "Add Streamer.bot event") || strings.Contains(comp, "/api/streamerbot/events") {
		t.Fatal("composer has the picker")
	}
	menu := mustRead(t, "web/shared/menu.js")
	if !strings.Contains(menu, "sb_platforms") || !strings.Contains(menu, "sb_host") {
		t.Fatal("settings payload")
	}
	if !strings.Contains(menu, `getElementById("sb-pick")`) {
		t.Fatal("escape closes settings under the event picker")
	}
}

func TestSlotStayCopy(t *testing.T) {
	comp := mustRead(t, "web/composer/app.js")
	if strings.Contains(comp, "blank = sticky") || strings.Contains(comp, "Fired (sticky") {
		t.Fatal("composer stay copy must say banner, not sticky")
	}
	if !strings.Contains(comp, `blank = banner`) || !strings.Contains(comp, `blank = one shot`) {
		t.Fatal("Duration placeholder is banner, or one shot on particles")
	}
	if !strings.Contains(comp, "Fired (banner — Stop to end)") {
		t.Fatal("Fire status uses banner")
	}
	if strings.Contains(comp, "Video, audio, and a group that contains them show at full size with no motion. Blank duration stays on until Stop") {
		t.Fatal("video, audio, and group Motion helper must not say blank Duration always stays until Stop")
	}
	if !strings.Contains(comp, "Blank duration ends when the file ends") || !strings.Contains(comp, "Blank duration ends when the last once video or audio ends") {
		t.Fatal("video, audio, and group Motion helper names until-ended")
	}
	page := mustRead(t, "../../docs/md/composer.md")
	stay := page[strings.Index(page, "## How long it stays"):]
	if i := strings.Index(stay, "\n## "); i > 0 {
		stay = stay[:i]
	}
	for _, word := range []string{
		"Until ended when the file ends",
		"Until ended after one shot",
		"Linger",
		"Until last once video or audio",
	} {
		if !strings.Contains(stay, word) {
			t.Fatal("How long it stays missing", word)
		}
	}
	spec := mustRead(t, "../../docs/SPEC.md")
	sec := spec[strings.Index(spec, "### Slot playback and stop"):]
	if i := strings.Index(sec, "\n### "); i > 0 {
		sec = sec[:i]
	}
	for _, mode := range []string{"Timed popup", "Until ended", "Banner until Stop"} {
		if !strings.Contains(sec, mode) {
			t.Fatal("Slot playback and stop missing", mode)
		}
	}
}
