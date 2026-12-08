package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestSBEncodeRoundTrip(t *testing.T) {
	raw, err := os.ReadFile("testdata/streamerbot/fetch_url.json")
	if err != nil {
		t.Fatal(err)
	}
	var frozen map[string]any
	if err := json.Unmarshal(raw, &frozen); err != nil {
		t.Fatal(err)
	}
	if int(frozen["type"].(float64)) != sbFetchType {
		t.Fatalf("frozen Fetch URL type %v", frozen["type"])
	}
	fn, body, err := generalPack("http://127.0.0.1:18745", "")
	if err != nil || fn != "hesh-ups.sb" {
		t.Fatalf("pack %s %v", fn, err)
	}
	if !strings.HasPrefix(body, "U0JBR") {
		t.Fatal("import must start U0JBR")
	}
	inner, err := decodeSBImport(body)
	if err != nil {
		t.Fatal(err)
	}
	text := string(inner)
	if !strings.Contains(text, `"type": 1007`) {
		t.Fatal(text)
	}
	if !strings.Contains(text, `"weight": 0.0`) {
		t.Fatal("weight must serialize as 0.0")
	}
	if strings.Contains(text, "Ada") {
		t.Fatal("SB URLs must not use Ada samples")
	}
	if !strings.Contains(text, "/api/popup/%slot%?") || !strings.Contains(text, "user=%user%") {
		t.Fatal(text)
	}
	if !strings.Contains(text, "Hesh Ups · Fire") || !strings.Contains(text, "Hesh Ups · Stop all") {
		t.Fatal(text)
	}
	_, body2, err := generalPack("http://127.0.0.1:18745", "")
	if err != nil || body != body2 {
		t.Fatal("GUIDs must be stable")
	}
}

func TestSBSlotPackMaps(t *testing.T) {
	fn, body, err := slotPack("http://127.0.0.1:9", "", "follow", "", []string{"Thanks {user}! {amount}"})
	if err != nil || fn != "hesh-ups-follow.sb" {
		t.Fatalf("%s %v", fn, err)
	}
	inner, err := decodeSBImport(body)
	if err != nil {
		t.Fatal(err)
	}
	text := string(inner)
	if strings.Contains(text, "%slot%") || strings.Contains(text, "Ada") {
		t.Fatal(text)
	}
	if !strings.Contains(text, "/api/popup/follow?") || !strings.Contains(text, "user=%user%") || !strings.Contains(text, "amount=%amount%") {
		t.Fatal(text)
	}
	if strings.Contains(text, "message=%message%") {
		t.Fatal("only placeholders in the text")
	}
	if !strings.Contains(text, "Hesh Ups · follow · Fire") {
		t.Fatal(text)
	}
	_, bodyYT, err := slotPack("http://127.0.0.1:9", "tok", "follow", "https://www.youtube.com/watch?v=abcdefghijk", []string{"{title} by {user}"})
	if err != nil {
		t.Fatal(err)
	}
	yt, _ := decodeSBImport(bodyYT)
	got := string(yt)
	if !strings.Contains(got, "token=tok") || !strings.Contains(got, "user=%user%") {
		t.Fatal(got)
	}
	if strings.Contains(got, "title=%title%") {
		t.Fatal("YouTube fill keys omitted when yt is on the link")
	}
	if !strings.Contains(got, "yt=") {
		t.Fatal(got)
	}
}

func TestSBImportHTTP(t *testing.T) {
	s, ts := testSrv(t)
	res, b := doJSON(t, "GET", ts+"/api/streamerbot/import", nil)
	if res.StatusCode != 400 {
		t.Fatal(string(b))
	}
	var pack map[string]string
	res = getJSON(t, ts, "/api/streamerbot/import?kind=pack", &pack)
	if res.StatusCode != 200 || pack["filename"] != "hesh-ups.sb" || !strings.HasPrefix(pack["import"], "U0JBR") {
		t.Fatalf("%d %v", res.StatusCode, pack)
	}
	res, b = doJSON(t, "GET", ts+"/api/streamerbot/import?kind=slot&id=follow", nil)
	if res.StatusCode != 404 {
		t.Fatal(string(b))
	}
	doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "media_kind": "text", "text_template": "Hi {user}",
		"x": 0, "y": 0, "w": 200, "h": 80, "z": 1, "enabled": true,
	})
	doJSON(t, "PUT", ts+"/api/slots/raid", map[string]any{
		"id": "raid", "label": "Raid", "media_kind": "group",
		"x": 0, "y": 0, "w": 200, "h": 80, "z": 2, "enabled": true,
	})
	doJSON(t, "PUT", ts+"/api/slots/raid-t", map[string]any{
		"id": "raid-t", "label": "Raid t", "media_kind": "text", "text_template": "{user} {amount}",
		"x": 0, "y": 0, "w": 100, "h": 40, "z": 1, "enabled": true, "parent_id": "raid",
	})
	var slot map[string]string
	res = getJSON(t, ts, "/api/streamerbot/import?kind=slot&id=follow", &slot)
	if res.StatusCode != 200 || slot["filename"] != "hesh-ups-follow.sb" {
		t.Fatalf("%d %v", res.StatusCode, slot)
	}
	inner, err := decodeSBImport(slot["import"])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(inner), "user=%user%") || strings.Contains(string(inner), "Ada") {
		t.Fatal(string(inner))
	}
	res, b = doJSON(t, "GET", ts+"/api/streamerbot/import?kind=slot&id=raid-t", nil)
	if res.StatusCode != 404 {
		t.Fatal("member pack must 404", string(b))
	}
	var group map[string]string
	getJSON(t, ts, "/api/streamerbot/import?kind=slot&id=raid", &group)
	g, _ := decodeSBImport(group["import"])
	if !strings.Contains(string(g), "amount=%amount%") {
		t.Fatal("group pack scans members", string(g))
	}
	saveSBFile = func(filename, body string) (bool, bool, error) {
		if filename != "hesh-ups.sb" || !strings.HasPrefix(body, "U0JBR") {
			t.Fatalf("save %s", filename)
		}
		return true, false, nil
	}
	t.Cleanup(func() { saveSBFile = windowsSaveSB })
	res, b = doJSON(t, "POST", ts+"/api/streamerbot/save", map[string]any{"kind": "pack"})
	if res.StatusCode != 200 || !strings.Contains(string(b), `"ok":true`) {
		t.Fatal(string(b))
	}
	saveSBFile = func(string, string) (bool, bool, error) { return false, true, nil }
	res, b = doJSON(t, "POST", ts+"/api/streamerbot/save", map[string]any{"kind": "pack"})
	if res.StatusCode != 200 || !strings.Contains(string(b), `"cancelled":true`) {
		t.Fatal(string(b))
	}
	_ = s
}

func TestSBLeftoverPathAndBusySave(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "media_kind": "text", "text_template": "Thanks {user}!",
		"x": 0, "y": 0, "w": 200, "h": 80, "z": 1, "enabled": true,
	})
	res, b := doJSON(t, "POST", ts+"/api/popup/%25slot%25", nil)
	if res.StatusCode != 404 {
		t.Fatalf("encoded leftover path %d %s", res.StatusCode, b)
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/%25slot%25/stop", nil)
	if res.StatusCode != 404 {
		t.Fatalf("encoded leftover stop %d %s", res.StatusCode, b)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	saveSBFile = func(string, string) (bool, bool, error) {
		close(started)
		<-release
		return true, false, nil
	}
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
		saveSBFile = windowsSaveSB
	})
	done := make(chan int, 1)
	go func() {
		res, err := http.Post(ts+"/api/streamerbot/save", "application/json", strings.NewReader(`{"kind":"pack"}`))
		if err != nil {
			done <- 0
			return
		}
		res.Body.Close()
		done <- res.StatusCode
	}()
	<-started
	res, b = doJSON(t, "POST", ts+"/api/streamerbot/save", map[string]any{"kind": "pack"})
	if res.StatusCode != 409 {
		t.Fatalf("second Save As %d %s", res.StatusCode, b)
	}
	close(release)
	if <-done != 200 {
		t.Fatal("first Save As")
	}
}

func TestSBLeftoverPercent(t *testing.T) {
	_, ts := testSrv(t)
	doJSON(t, "PUT", ts+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "Follow", "media_kind": "text", "text_template": "Thanks {user}!",
		"x": 0, "y": 0, "w": 200, "h": 80, "z": 1, "enabled": true,
	})
	res, b := doJSON(t, "POST", ts+"/api/popup/follow?user=%user%", nil)
	if res.StatusCode != 200 {
		t.Fatal(string(b))
	}
	if strings.Contains(string(b), "%user%") {
		t.Fatal(string(b))
	}
	res, b = doJSON(t, "POST", ts+"/api/popup/follow?user=Ada", nil)
	if !strings.Contains(string(b), "Thanks Ada!") {
		t.Fatal(string(b))
	}
}

func TestSBLiveCopy(t *testing.T) {
	res, err := http.Get("http://127.0.0.1:18745/api/health")
	if err != nil {
		t.Skip("tray not on :18745")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Skip("tray not healthy")
	}
	got, err := http.Get("http://127.0.0.1:18745/api/streamerbot/import?kind=pack")
	if err != nil {
		t.Fatal(err)
	}
	defer got.Body.Close()
	var pack map[string]string
	if err := json.NewDecoder(got.Body).Decode(&pack); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(pack["import"], "U0JBR") {
		t.Fatal(pack["import"])
	}
}
