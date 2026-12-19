package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDropInWash(t *testing.T) {
	s, base := testSrv(t)
	dir := filepath.Join(s.dataDir, "washes", "demo")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wash.css"), []byte("/*demo-field*/"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wash.json"), []byte(`{"name":"Demo"}`), 0644); err != nil {
		t.Fatal(err)
	}

	var list []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	res := getJSON(t, base, "/api/washes", &list)
	if res.StatusCode != 200 {
		t.Fatalf("washes %d", res.StatusCode)
	}
	got := map[string]string{}
	for _, w := range list {
		got[w.ID] = w.Name
	}
	if got["drift"] != "Drift" || got["demo"] != "Demo" {
		t.Fatalf("washes %+v", list)
	}

	var themes []struct {
		ID string `json:"id"`
	}
	res = getJSON(t, base, "/api/themes", &themes)
	if res.StatusCode != 200 {
		t.Fatalf("themes %d", res.StatusCode)
	}
	for _, th := range themes {
		if th.ID == "demo" || th.ID == "drift" {
			t.Fatalf("wash leaked into themes: %+v", themes)
		}
	}

	res, b := doJSON(t, "PUT", base+"/api/slots/field", map[string]any{
		"id": "field", "label": "f", "x": 0, "y": 0, "w": 40, "h": 40, "z": 0,
		"media_kind": "wash", "theme": "demo", "enabled": true,
	})
	if res.StatusCode != 200 {
		t.Fatalf("put demo %d %s", res.StatusCode, b)
	}

	cssRes, err := http.Get(base + "/shared/washes/demo/wash.css")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(cssRes.Body)
	cssRes.Body.Close()
	if cssRes.StatusCode != 200 || !strings.Contains(string(body), "demo-field") {
		t.Fatalf("css %d %s", cssRes.StatusCode, body)
	}

	page, err := http.Get(base + "/overlay/")
	if err != nil {
		t.Fatal(err)
	}
	html, _ := io.ReadAll(page.Body)
	page.Body.Close()
	text := string(html)
	if page.StatusCode != 200 || !strings.Contains(text, "/shared/washes/demo/wash.css") || !strings.Contains(text, "/shared/washes/drift/wash.css") || !strings.Contains(text, "/shared/washes/drift/wash.js") {
		t.Fatalf("overlay tags missing: %s", text)
	}
	if strings.Contains(text, "<!--wash-css-->") || strings.Contains(text, "demo/wash.js") {
		t.Fatalf("overlay injection: %s", text)
	}
}

func TestWashColorVars(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("web", "shared", "washes", "drift", "wash.css"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "--primary:") || !strings.Contains(s, "--accent:") || !strings.Contains(s, "var(--primary)") || !strings.Contains(s, "var(--accent)") {
		t.Fatal("drift missing primary and accent")
	}
}

func TestWashMenuIsSelect(t *testing.T) {
	js := mustRead(t, "web/composer/app.js")
	if !strings.Contains(js, `menuRow("f-wash", "Wash"`) || !strings.Contains(js, "<select id=") {
		t.Fatal("wash select")
	}
}
