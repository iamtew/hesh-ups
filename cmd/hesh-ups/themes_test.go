package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDropInTheme(t *testing.T) {
	s, base := testSrv(t)
	dir := filepath.Join(s.dataDir, "themes", "demo")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "theme.css"), []byte("/*demo-plate*/"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "theme.json"), []byte(`{"name":"Demo"}`), 0644); err != nil {
		t.Fatal(err)
	}

	var list []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	res := getJSON(t, base, "/api/themes", &list)
	if res.StatusCode != 200 {
		t.Fatalf("themes %d", res.StatusCode)
	}
	got := map[string]string{}
	for _, th := range list {
		got[th.ID] = th.Name
	}
	if got["plain"] != "Plain" || got["base"] != "Base" || got["demo"] != "Demo" {
		t.Fatalf("themes %+v", list)
	}
	if list[0].ID != "plain" {
		t.Fatalf("plain first: %+v", list)
	}

	res, b := doJSON(t, "PUT", base+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "f", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi", "theme": "demo",
		"playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatalf("put demo %d %s", res.StatusCode, b)
	}
	res, b = doJSON(t, "PUT", base+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "f", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi", "theme": "no-such",
		"playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 400 {
		t.Fatalf("bad theme %d %s", res.StatusCode, b)
	}

	cssRes, err := http.Get(base + "/shared/themes/demo/theme.css")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(cssRes.Body)
	cssRes.Body.Close()
	if cssRes.StatusCode != 200 || !strings.Contains(string(body), "demo-plate") {
		t.Fatalf("css %d %s", cssRes.StatusCode, body)
	}

	page, err := http.Get(base + "/overlay/")
	if err != nil {
		t.Fatal(err)
	}
	html, _ := io.ReadAll(page.Body)
	page.Body.Close()
	text := string(html)
	if page.StatusCode != 200 || !strings.Contains(text, "/shared/themes/demo/theme.css") || !strings.Contains(text, "/shared/themes/base/theme.css") || !strings.Contains(text, "/shared/themes/lcd-glass/theme.js") {
		t.Fatalf("overlay tags missing: %s", text)
	}
	if strings.Contains(text, "<!--theme-css-->") || strings.Contains(text, "demo/theme.js") {
		t.Fatalf("overlay injection: %s", text)
	}
}

func TestOmittedTheme(t *testing.T) {
	_, base := testSrv(t)
	res, b := doJSON(t, "PUT", base+"/api/slots/follow", map[string]any{
		"id": "follow", "label": "f", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "text", "text_template": "Hi",
		"playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatalf("text %d %s", res.StatusCode, b)
	}
	var text Slot
	if err := json.Unmarshal(b, &text); err != nil {
		t.Fatal(err)
	}
	if text.Theme != "base" {
		t.Fatalf("text theme %q", text.Theme)
	}
	res, b = doJSON(t, "PUT", base+"/api/slots/logo", map[string]any{
		"id": "logo", "label": "l", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "image", "media_path": "logo.png",
		"playback": "once", "volume": 100, "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatalf("image %d %s", res.StatusCode, b)
	}
	var img Slot
	if err := json.Unmarshal(b, &img); err != nil {
		t.Fatal(err)
	}
	if img.Theme != "plain" {
		t.Fatalf("image theme %q", img.Theme)
	}
}

func TestThemeColorVars(t *testing.T) {
	for _, id := range []string{"base", "lcd-glass", "sesh-glass", "sesh-glass-old", "3026-d3c0", "aurora", "tide", "rain", "orbit", "trace"} {
		b, err := os.ReadFile(filepath.Join("web", "shared", "themes", id, "theme.css"))
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if !strings.Contains(s, "--primary:") || !strings.Contains(s, "--accent:") || !strings.Contains(s, "var(--primary)") || !strings.Contains(s, "var(--accent)") {
			t.Fatalf("%s missing primary and accent", id)
		}
	}
}

func TestThemeMenuIsSelect(t *testing.T) {
	js := mustRead(t, "web/composer/app.js")
	if strings.Count(js, "function menuRow(") != 1 {
		t.Fatal("menuRow")
	}
	if !strings.Contains(js, `menuRow("f-theme", "Theme"`) || !strings.Contains(js, "<select id=") {
		t.Fatal("theme select")
	}
	if !strings.Contains(js, "function slotMenuRow(") {
		t.Fatal("slot menu")
	}
}
