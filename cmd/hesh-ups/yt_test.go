package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestParseYouTube(t *testing.T) {
	cases := []struct {
		in, kind, id string
	}{
		{"dQw4w9WgXcQ", "video", "dQw4w9WgXcQ"},
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", "video", "dQw4w9WgXcQ"},
		{"https://youtu.be/dQw4w9WgXcQ", "video", "dQw4w9WgXcQ"},
		{"https://www.youtube.com/shorts/dQw4w9WgXcQ", "video", "dQw4w9WgXcQ"},
		{"PLabcdefghijklm", "playlist", "PLabcdefghijklm"},
		{"https://www.youtube.com/playlist?list=PLabcdefghijklm", "playlist", "PLabcdefghijklm"},
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=PLabcdefghijklm", "playlist", "PLabcdefghijklm"},
		{"", "", ""},
		{"nope", "", ""},
	}
	for _, c := range cases {
		kind, id := parseYouTube(c.in)
		if kind != c.kind || id != c.id {
			t.Fatalf("%q -> %s %s, want %s %s", c.in, kind, id, c.kind, c.id)
		}
	}
}

func TestFormatTicker(t *testing.T) {
	got := formatTicker([]ytItem{
		{Title: "Kickflip", Channel: "Ada"},
		{Title: "Heelflip", Channel: "Bea"},
	})
	want := "Kickflip by Ada • Heelflip by Bea"
	if got != want {
		t.Fatal(got)
	}
}

type tripCount struct{ n int }

func (t *tripCount) RoundTrip(*http.Request) (*http.Response, error) {
	t.n++
	return nil, io.EOF
}

func TestFireYouTubeNoNetwork(t *testing.T) {
	s, ts := testSrv(t)
	rt := &tripCount{}
	s.yt.HTTP = &http.Client{Transport: rt}
	res, b := doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "Thanks {user}!", "playback": "once",
		"duration_ms": 5000, "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	if res.StatusCode != 200 || !strings.Contains(string(b), "Thanks Ada!") {
		t.Fatal(res.StatusCode, string(b))
	}
	if rt.n != 0 {
		t.Fatalf("network %d", rt.n)
	}
}

func startYTStub(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/playlists/", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"title": "Crew",
			"videos": []map[string]string{
				{"title": "Kickflip", "author": "Ada"},
				{"title": "Heelflip", "author": "Bea"},
			},
		})
	})
	mux.HandleFunc("/oembed", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"title": "Never Gonna", "author_name": "Rick",
		})
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go http.Serve(ln, mux)
	return "http://" + ln.Addr().String()
}

func wireYT(s *Server, base string) {
	s.yt = &ytClient{
		HTTP:      http.DefaultClient,
		Invidious: []string{base},
		OEmbed:    base + "/oembed",
	}
}

func TestFirePlaylistQuery(t *testing.T) {
	s, ts := testSrv(t)
	wireYT(s, startYTStub(t))
	res, b := doJSON(t, "PUT", ts+"/api/slots/credits", map[string]any{
		"id": "credits", "label": "Credits", "x": 10, "y": 10, "w": 800, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "{playlist_title}: {ticker}",
		"playback": "once", "duration_ms": 5000, "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/credits?playlist=PLabcdefghijklm", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var out map[string]any
	if json.Unmarshal(b, &out) != nil {
		t.Fatal(string(b))
	}
	text, _ := out["text"].(string)
	if !strings.Contains(text, "Crew") || !strings.Contains(text, "Kickflip by Ada") || !strings.Contains(text, "Heelflip by Bea") {
		t.Fatal(text)
	}
}

func TestFireYouTubeSlotField(t *testing.T) {
	s, ts := testSrv(t)
	wireYT(s, startYTStub(t))
	res, b := doJSON(t, "PUT", ts+"/api/slots/now", map[string]any{
		"id": "now", "label": "Now", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "{title} by {channel}",
		"youtube": "dQw4w9WgXcQ", "playback": "once", "duration_ms": 5000,
		"volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var sl Slot
	if json.Unmarshal(b, &sl) != nil || sl.YouTube != "dQw4w9WgXcQ" {
		t.Fatal(string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/now", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	if !strings.Contains(string(b), "Never Gonna by Rick") {
		t.Fatal(string(b))
	}
}

func TestGetYouTubePreview(t *testing.T) {
	s, ts := testSrv(t)
	wireYT(s, startYTStub(t))
	res, b := doJSON(t, "GET", ts+"/api/youtube", nil)
	if res.StatusCode != 400 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "GET", ts+"/api/youtube?url=dQw4w9WgXcQ", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var vars map[string]string
	if json.Unmarshal(b, &vars) != nil {
		t.Fatal(string(b))
	}
	if vars["title"] != "Never Gonna" || vars["channel"] != "Rick" || vars["video_id"] != "dQw4w9WgXcQ" {
		t.Fatal(vars)
	}
	s.yt.HTTP = &http.Client{Transport: &tripCount{}}
	res, b = doJSON(t, "GET", ts+"/api/youtube?url=dQw4w9WgXcQ", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	vars = map[string]string{}
	if json.Unmarshal(b, &vars) != nil || len(vars) != 0 {
		t.Fatal(string(b))
	}
}

func TestFireYouTubeQueryOverride(t *testing.T) {
	s, ts := testSrv(t)
	wireYT(s, startYTStub(t))
	doJSON(t, "PUT", ts+"/api/slots/now", map[string]any{
		"id": "now", "label": "Now", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "{title}",
		"playback": "once", "duration_ms": 5000, "volume": 100, "enabled": true,
	})
	res, b := doJSON(t, "POST", ts+"/api/popup/now?yt=dQw4w9WgXcQ&title=Mine", nil)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	if !strings.Contains(string(b), `"text":"Mine"`) {
		t.Fatal(string(b))
	}
}

func TestYouTubeFailureIsFixedLine(t *testing.T) {
	s, ts := testSrv(t)
	s.yt.HTTP = &http.Client{Transport: &tripCount{}}
	s.yt.Invidious = []string{"http://inv.example", "http://inv.example"}
	s.yt.Relays = []string{"http://relay.example/?u="}
	res, b := doJSON(t, "PUT", ts+"/api/slots/credits", map[string]any{
		"id": "credits", "label": "Credits", "x": 10, "y": 10, "w": 800, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "{title}",
		"playback": "once", "duration_ms": 5000, "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/credits?playlist=PLabcdefghijklm", nil)
	if res.StatusCode != 200 || !strings.Contains(string(b), "Could not load playlist. Is it public?") {
		t.Fatal(res.StatusCode, string(b))
	}
	if strings.Contains(string(b), "example") || strings.Contains(string(b), "EOF") || strings.Contains(string(b), "http") {
		t.Fatal(string(b))
	}
}

type hangRT struct{ n int }

func (h *hangRT) RoundTrip(r *http.Request) (*http.Response, error) {
	h.n++
	<-r.Context().Done()
	return nil, r.Context().Err()
}

func TestYouTubeWalkGivesUp(t *testing.T) {
	s, ts := testSrv(t)
	h := &hangRT{}
	s.yt.HTTP = &http.Client{Transport: h}
	s.yt.Invidious = []string{"http://a.example", "http://b.example", "http://c.example"}
	s.yt.Relays = []string{"http://d.example/?u=", "http://e.example/?u="}
	res, b := doJSON(t, "PUT", ts+"/api/slots/credits", map[string]any{
		"id": "credits", "label": "Credits", "x": 10, "y": 10, "w": 800, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "{title}",
		"playback": "once", "duration_ms": 5000, "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	start := time.Now()
	res, b = doJSON(t, "POST", ts+"/api/popup/credits?playlist=PLabcdefghijklm", nil)
	elapsed := time.Since(start)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	if elapsed > 7*time.Second || h.n < 1 || h.n > 3 {
		t.Fatalf("elapsed %s hops %d", elapsed, h.n)
	}
}

func TestLookFitTicker(t *testing.T) {
	_, ts := testSrv(t)
	res, b := doJSON(t, "PUT", ts+"/api/slots/t", map[string]any{
		"id": "t", "label": "T", "x": 10, "y": 10, "w": 400, "h": 80, "z": 1,
		"media_kind": "text", "text_template": "{ticker}",
		"playback": "once", "duration_ms": 5000, "volume": 100, "enabled": true,
		"look": map[string]any{"fit": "ticker"},
	})
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(b))
	}
	var sl Slot
	if json.Unmarshal(b, &sl) != nil || sl.Look.Fit != "ticker" {
		t.Fatal(string(b))
	}
}
