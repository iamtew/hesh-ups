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

// themeAssetRe is the only path a data-folder theme may serve.
var themeAssetRe = regexp.MustCompile(`^themes/([a-z0-9-]+)/(theme\.(?:css|js|json))$`)

type themeInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	hasJS bool
	pixi  bool // theme.js mentions PIXI; overlay loads the library before start
}

// listThemes is plain, then every folder that has theme.css.
// A data-dir folder with the same id replaces the embedded one.
func (s *Server) listThemes() []themeInfo {
	found := map[string]themeInfo{}
	if sub, err := fs.Sub(webFS, "web/shared/themes"); err == nil {
		scanThemes(sub, found)
	}
	scanThemes(os.DirFS(filepath.Join(s.dataDir, "themes")), found)
	ids := make([]string, 0, len(found))
	for id := range found {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]themeInfo, 0, len(ids)+1)
	out = append(out, themeInfo{ID: "plain", Name: "Plain"})
	for _, id := range ids {
		out = append(out, found[id])
	}
	return out
}

func (s *Server) themeOK(id string) bool {
	for _, th := range s.listThemes() {
		if th.ID == id {
			return true
		}
	}
	return false
}

func scanThemes(fsys fs.FS, into map[string]themeInfo) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id := e.Name()
		if id == "plain" || !slotIDRe.MatchString(id) {
			continue
		}
		if _, err := fs.Stat(fsys, id+"/theme.css"); err != nil {
			continue
		}
		_, jsErr := fs.Stat(fsys, id+"/theme.js")
		pixi := false
		if jsErr == nil {
			if b, err := fs.ReadFile(fsys, id+"/theme.js"); err == nil && bytes.Contains(b, []byte("PIXI")) {
				pixi = true
			}
		}
		into[id] = themeInfo{ID: id, Name: themeName(fsys, id), hasJS: jsErr == nil, pixi: pixi}
	}
}

func themeName(fsys fs.FS, id string) string {
	b, err := fs.ReadFile(fsys, id+"/theme.json")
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

func (s *Server) injectThemes(html []byte) []byte {
	var css, js strings.Builder
	for _, th := range s.listThemes() {
		if th.ID == "plain" {
			continue
		}
		css.WriteString("    <link rel=\"stylesheet\" href=\"/shared/themes/" + th.ID + "/theme.css\" />\n")
		if th.hasJS {
			// data-pixi marks a theme whose script needs PIXI, including a data-dir theme. base does not.
			mark := ""
			if th.pixi {
				mark = ` data-pixi="1"`
			}
			js.WriteString("    <script" + mark + " src=\"/shared/themes/" + th.ID + "/theme.js\"></script>\n")
		}
	}
	out := bytes.ReplaceAll(html, []byte("<!--theme-css-->"), []byte(strings.TrimRight(css.String(), "\n")))
	return bytes.ReplaceAll(out, []byte("<!--theme-js-->"), []byte(strings.TrimRight(js.String(), "\n")))
}

func (s *Server) handleThemes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.listThemes())
}

// userThemeFS serves themes/<id>/theme.css|js|json and washes/<id>/wash.css|js|json from the data dir first.
type userThemeFS struct {
	dataDir string
	base    fs.FS
}

func (u userThemeFS) Open(name string) (fs.File, error) {
	if m := themeAssetRe.FindStringSubmatch(name); m != nil {
		f, err := os.Open(filepath.Join(u.dataDir, "themes", m[1], m[2]))
		if err == nil {
			return f, nil
		}
	}
	if m := washAssetRe.FindStringSubmatch(name); m != nil {
		f, err := os.Open(filepath.Join(u.dataDir, "washes", m[1], m[2]))
		if err == nil {
			return f, nil
		}
	}
	return u.base.Open(name)
}
