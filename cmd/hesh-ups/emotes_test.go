package main

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func startEmoteStub(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	base := "http://" + ln.Addr().String()
	mux := http.NewServeMux()
	pic := base + "/pic/a.png"
	write := func(w http.ResponseWriter, items []map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(items)
	}
	item := func(code string, animated, zero bool, provider int) map[string]any {
		return map[string]any{
			"animated": animated, "code": code, "provider": provider, "zero_width": zero,
			"urls": []map[string]string{{"size": "1x", "url": pic}, {"size": "2x", "url": pic}},
		}
	}
	mux.HandleFunc("/v1/global/twitch", func(w http.ResponseWriter, r *http.Request) {
		write(w, []map[string]any{
			item("Hi", false, false, 0),
			item("Spin", true, false, 0),
			item("Nope", false, false, 1),
			item("Hide", false, true, 0),
		})
	})
	mux.HandleFunc("/v1/channel/", func(w http.ResponseWriter, r *http.Request) {
		write(w, []map[string]any{item("Mine", false, false, 0)})
	})
	mux.HandleFunc("/pic/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(png1x1)
	})
	go http.Serve(ln, mux)
	t.Cleanup(func() { ln.Close() })
	return base
}

func TestEmoteSyncAndFire(t *testing.T) {
	s, ts := testSrv(t)
	s.emoteAPI = startEmoteStub(t)

	res, b := doJSON(t, "POST", ts+"/api/emotes/sync", map[string]any{
		"emote_channel_on": "1",
		"emote_global_on":  "0",
		"emote_animated":   "0",
	})
	if res.StatusCode != 400 || !strings.Contains(string(b), "Channel is missing") {
		t.Fatal("missing channel", res.StatusCode, string(b))
	}

	res, b = doJSON(t, "PUT", ts+"/api/slots/rain", map[string]any{
		"id": "rain", "label": "Rain", "x": 10, "y": 10, "w": 400, "h": 200, "z": 1,
		"media_kind": "emote", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var saved Slot
	if json.Unmarshal(b, &saved) != nil || saved.Look.Style != "rain" || saved.Look.Faces != "all" ||
		saved.Look.Density != 16 || saved.Look.Size != 64 || saved.Look.Linger {
		t.Fatalf("defaults %s", b)
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/rain", nil)
	if res.StatusCode != 400 || !strings.Contains(string(b), "empty_slot") {
		t.Fatal("empty before sync", res.StatusCode, string(b))
	}

	res, b = doJSON(t, "POST", ts+"/api/emotes/sync", map[string]any{
		"emote_channel":    "TeW_1",
		"emote_channel_on": "1",
		"emote_global_on":  "1",
		"emote_animated":   "0",
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var cat struct {
		Emotes []emoteRow `json:"emotes"`
	}
	if json.Unmarshal(b, &cat) != nil || len(cat.Emotes) != 2 {
		t.Fatalf("want Hi and Mine, got %s", b)
	}
	got, err := http.Get(ts + "/emotes/global/Hi.png")
	if err != nil || got.StatusCode != 200 {
		t.Fatal("file", got, err)
	}
	got.Body.Close()
	if s.setting("emote_channel") != "tew_1" {
		t.Fatal(s.setting("emote_channel"))
	}

	res, b = doJSON(t, "PUT", ts+"/api/emotes", map[string]any{
		"emotes": []map[string]any{{"code": "Hi", "set": "global", "enabled": false}},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/emotes/sync", map[string]any{
		"emote_channel": "tew_1", "emote_channel_on": "1", "emote_global_on": "1", "emote_animated": "0",
	})
	if res.StatusCode != 200 || json.Unmarshal(b, &cat) != nil {
		t.Fatal(res.StatusCode, string(b))
	}
	for _, row := range cat.Emotes {
		if row.Code == "Hi" && row.Set == "global" && row.Enabled {
			t.Fatal("resync kept Hi on")
		}
	}

	res, b = doJSON(t, "PUT", ts+"/api/slots/rain", map[string]any{
		"id": "rain", "label": "Rain", "x": 10, "y": 10, "w": 400, "h": 200, "z": 1,
		"media_kind": "emote", "playback": "once", "enabled": true,
		"look": map[string]any{"faces": "one", "emotes": []string{"channel/Mine"}},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	c := wsDial(t, ts)
	readType(t, c, "config", 2*time.Second)
	readType(t, c, "snapshot", 2*time.Second)
	res, b = doJSON(t, "POST", ts+"/api/popup/rain", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	show := readType(t, c, "show", 2*time.Second)
	urls, _ := show["emotes"].([]any)
	if show["media_kind"] != "emote" || show["media_url"] != "" || len(urls) != 1 || urls[0] != "/emotes/channel/Mine.png" {
		t.Fatal(show)
	}
	var n int
	if s.db.QueryRow(`SELECT COUNT(*) FROM visible WHERE slot_id=?`, "rain").Scan(&n) != nil || n != 0 {
		t.Fatal("once without linger is not sticky", n)
	}

	res, b = doJSON(t, "PUT", ts+"/api/slots/pile", map[string]any{
		"id": "pile", "label": "Pile", "x": 10, "y": 10, "w": 400, "h": 200, "z": 2,
		"media_kind": "emote", "playback": "once", "duration_ms": nil, "enabled": true,
		"look": map[string]any{"linger": true, "faces": "one", "emotes": []string{"channel/Mine"}},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/pile", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	if s.db.QueryRow(`SELECT COUNT(*) FROM visible WHERE slot_id=?`, "pile").Scan(&n) != nil || n != 1 {
		t.Fatal("linger once stays", n)
	}

	res, b = doJSON(t, "PUT", ts+"/api/slots/box", map[string]any{
		"id": "box", "label": "Box", "x": 0, "y": 0, "w": 200, "h": 100, "z": 1,
		"media_kind": "group", "playback": "once", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "PUT", ts+"/api/slots/rain", map[string]any{
		"id": "rain", "label": "Rain", "x": 0, "y": 0, "w": 10, "h": 10, "z": 1,
		"media_kind": "emote", "playback": "once", "enabled": true, "parent_id": "box",
	})
	if res.StatusCode != 400 {
		t.Fatal("emote in a group", res.StatusCode, string(b))
	}
}
