package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// washAssetRe is the only path a data-folder wash may serve.
var washAssetRe = regexp.MustCompile(`^washes/([a-z0-9-]+)/(wash\.(?:css|js|json))$`)

type washInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	hasJS bool
	pixi  bool // wash.js mentions PIXI; overlay loads the library before start
}

// listWashes is every folder that has wash.css.
// A data-dir folder with the same id replaces the embedded one.
func (s *Server) listWashes() []washInfo {
	found := map[string]washInfo{}
	if sub, err := fs.Sub(webFS, "web/shared/washes"); err == nil {
		scanWashes(sub, found)
	}
	scanWashes(os.DirFS(filepath.Join(s.dataDir, "washes")), found)
	ids := make([]string, 0, len(found))
	for id := range found {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]washInfo, 0, len(ids))
	for _, id := range ids {
		out = append(out, found[id])
	}
	return out
}

func (s *Server) washOK(id string) bool {
	for _, w := range s.listWashes() {
		if w.ID == id {
			return true
		}
	}
	return false
}

func scanWashes(fsys fs.FS, into map[string]washInfo) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id := e.Name()
		if !slotIDRe.MatchString(id) {
			continue
		}
		if _, err := fs.Stat(fsys, id+"/wash.css"); err != nil {
			continue
		}
		_, jsErr := fs.Stat(fsys, id+"/wash.js")
		pixi := false
		if jsErr == nil {
			if b, err := fs.ReadFile(fsys, id+"/wash.js"); err == nil && bytes.Contains(b, []byte("PIXI")) {
				pixi = true
			}
		}
		into[id] = washInfo{ID: id, Name: washName(fsys, id), hasJS: jsErr == nil, pixi: pixi}
	}
}

func washName(fsys fs.FS, id string) string {
	b, err := fs.ReadFile(fsys, id+"/wash.json")
	if err != nil {
		return id
	}
	var meta struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(b, &meta) != nil {
		return id
	}
	name := strings.TrimSpace(meta.Name)
	if name == "" {
		return id
	}
	return name
}

func (s *Server) injectWashes(html []byte) []byte {
	var css, js strings.Builder
	for _, w := range s.listWashes() {
		css.WriteString("    <link rel=\"stylesheet\" href=\"/shared/washes/" + w.ID + "/wash.css\" />\n")
		if w.hasJS {
			// data-pixi marks a wash whose script needs PIXI, including a data-dir wash. drift does not.
			mark := ""
			if w.pixi {
				mark = ` data-pixi="1"`
			}
			js.WriteString("    <script" + mark + " src=\"/shared/washes/" + w.ID + "/wash.js\"></script>\n")
		}
	}
	out := bytes.ReplaceAll(html, []byte("<!--wash-css-->"), []byte(strings.TrimRight(css.String(), "\n")))
	return bytes.ReplaceAll(out, []byte("<!--wash-js-->"), []byte(strings.TrimRight(js.String(), "\n")))
}

func (s *Server) handleWashes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.listWashes())
}
