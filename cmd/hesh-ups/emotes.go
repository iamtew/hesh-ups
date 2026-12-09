package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const emoteAPIDefault = "https://emotes.crippled.dev"

var (
	emoteLoginRe = regexp.MustCompile(`^[a-z0-9_]{1,25}$`)
	emoteCodeRe  = regexp.MustCompile(`^[A-Za-z0-9_]{1,50}$`)
)

// emoteRow is one cached Twitch emote. File is the name under emotes/{set}/.
type emoteRow struct {
	Code     string `json:"code"`
	Set      string `json:"set"`
	Animated bool   `json:"animated"`
	Enabled  bool   `json:"enabled"`
	File     string `json:"file"`
}

type emoteAPIItem struct {
	Animated  bool   `json:"animated"`
	Code      string `json:"code"`
	Provider  *int   `json:"provider"`
	ZeroWidth bool   `json:"zero_width"`
	URLs      []struct {
		Size string `json:"size"`
		URL  string `json:"url"`
	} `json:"urls"`
}

func (s *Server) emoteBase() string {
	if s.emoteAPI != "" {
		return strings.TrimRight(s.emoteAPI, "/")
	}
	return emoteAPIDefault
}

func (s *Server) emoteDir() string {
	return filepath.Join(s.dataDir, "emotes")
}

func (s *Server) loadEmotes() []emoteRow {
	b, err := os.ReadFile(filepath.Join(s.emoteDir(), "manifest.json"))
	if err != nil {
		return nil
	}
	var rows []emoteRow
	if json.Unmarshal(b, &rows) != nil {
		return nil
	}
	return rows
}

func (s *Server) saveEmotes(rows []emoteRow) error {
	if rows == nil {
		rows = []emoteRow{}
	}
	dir := s.emoteDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0644)
}

func emotePublicURL(row emoteRow) string {
	return "/emotes/" + row.Set + "/" + row.File
}

func (s *Server) emoteList() []map[string]any {
	rows := s.loadEmotes()
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if row.Set != "channel" && row.Set != "global" || row.File == "" {
			continue
		}
		out = append(out, map[string]any{
			"code": row.Code, "set": row.Set, "animated": row.Animated,
			"enabled": row.Enabled, "url": emotePublicURL(row),
		})
	}
	return out
}

// resolveEmotes is the picture list a fire may use. Empty means empty_slot.
func (s *Server) resolveEmotes(l Look) []string {
	rows := s.loadEmotes()
	byRef := map[string]emoteRow{}
	var all []string
	for _, row := range rows {
		if !row.Enabled || row.File == "" {
			continue
		}
		path := filepath.Join(s.emoteDir(), row.Set, row.File)
		if _, err := os.Stat(path); err != nil {
			continue
		}
		ref := row.Set + "/" + row.Code
		byRef[ref] = row
		all = append(all, emotePublicURL(row))
	}
	if l.Faces == "all" {
		return all
	}
	var out []string
	for _, ref := range l.Emotes {
		row, ok := byRef[ref]
		if !ok {
			continue
		}
		out = append(out, emotePublicURL(row))
		if l.Faces == "one" {
			break
		}
	}
	return out
}

func (s *Server) applyEmoteEnabled(toggles []emoteRow) {
	if len(toggles) == 0 {
		return
	}
	want := map[string]bool{}
	for _, t := range toggles {
		if t.Set != "channel" && t.Set != "global" || !emoteCodeRe.MatchString(t.Code) {
			continue
		}
		want[t.Set+"/"+t.Code] = t.Enabled
	}
	if len(want) == 0 {
		return
	}
	rows := s.loadEmotes()
	for i := range rows {
		if on, ok := want[rows[i].Set+"/"+rows[i].Code]; ok {
			rows[i].Enabled = on
		}
	}
	_ = s.saveEmotes(rows)
}

func flagOn(v, fallback string) bool {
	if v == "" {
		v = fallback
	}
	return v != "0"
}

func (s *Server) syncEmotes(channel, channelOn, globalOn, animated string) (int, string, string) {
	s.emoteMu.Lock()
	defer s.emoteMu.Unlock()
	if channelOn == "" {
		channelOn = s.setting("emote_channel_on")
	}
	if globalOn == "" {
		globalOn = s.setting("emote_global_on")
	}
	if animated == "" {
		animated = s.setting("emote_animated")
	}
	if channel == "" {
		channel = s.setting("emote_channel")
	}
	channel = strings.ToLower(strings.TrimSpace(channel))
	chOn := flagOn(channelOn, "1")
	glOn := flagOn(globalOn, "1")
	animOn := flagOn(animated, "1")
	if chOn && channel == "" {
		return 400, "channel_missing", "Channel is missing"
	}
	if chOn && !emoteLoginRe.MatchString(channel) {
		return 400, "channel_missing", "Channel is missing"
	}
	_ = s.setSetting("emote_channel", channel)
	if chOn {
		_ = s.setSetting("emote_channel_on", "1")
	} else {
		_ = s.setSetting("emote_channel_on", "0")
	}
	if glOn {
		_ = s.setSetting("emote_global_on", "1")
	} else {
		_ = s.setSetting("emote_global_on", "0")
	}
	if animOn {
		_ = s.setSetting("emote_animated", "1")
	} else {
		_ = s.setSetting("emote_animated", "0")
	}

	old := map[string]bool{}
	for _, row := range s.loadEmotes() {
		old[row.Set+"/"+row.Code] = row.Enabled
	}
	client := &http.Client{Timeout: 30 * time.Second}
	var channelItems, globalItems []emoteAPIItem
	if chOn {
		items, err := fetchEmoteJSON(client, s.emoteBase()+"/v1/channel/"+url.PathEscape(channel)+"/twitch")
		if err != nil {
			return 502, "emote_sync", "Sync emotes failed"
		}
		channelItems = items
	}
	if glOn {
		items, err := fetchEmoteJSON(client, s.emoteBase()+"/v1/global/twitch")
		if err != nil {
			return 502, "emote_sync", "Sync emotes failed"
		}
		globalItems = items
	}
	var next []emoteRow
	if chOn {
		rows, err := s.storeEmoteSet("channel", channelItems, animOn, old)
		if err != nil {
			return 500, "error", err.Error()
		}
		next = append(next, rows...)
	} else {
		_ = os.RemoveAll(filepath.Join(s.emoteDir(), "channel"))
	}
	if glOn {
		rows, err := s.storeEmoteSet("global", globalItems, animOn, old)
		if err != nil {
			return 500, "error", err.Error()
		}
		next = append(next, rows...)
	} else {
		_ = os.RemoveAll(filepath.Join(s.emoteDir(), "global"))
	}
	if err := s.saveEmotes(next); err != nil {
		return 500, "error", err.Error()
	}
	return 200, "", ""
}

func fetchEmoteJSON(client *http.Client, raw string) ([]emoteAPIItem, error) {
	res, err := client.Get(raw)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, errStatus(res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	var items []emoteAPIItem
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Server) storeEmoteSet(set string, items []emoteAPIItem, animOn bool, old map[string]bool) ([]emoteRow, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	dir := filepath.Join(s.emoteDir(), set)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	keep := map[string]bool{}
	var rows []emoteRow
	for _, it := range items {
		if it.ZeroWidth || !emoteCodeRe.MatchString(it.Code) {
			continue
		}
		if it.Provider != nil && *it.Provider != 0 {
			continue
		}
		if it.Animated && !animOn {
			continue
		}
		pic := pickEmoteURL(it)
		if pic == "" {
			continue
		}
		name, err := s.downloadEmote(client, dir, it.Code, pic)
		if err != nil {
			continue
		}
		keep[name] = true
		on := true
		if prev, ok := old[set+"/"+it.Code]; ok {
			on = prev
		}
		rows = append(rows, emoteRow{Code: it.Code, Set: set, Animated: it.Animated, Enabled: on, File: name})
	}
	ents, _ := os.ReadDir(dir)
	for _, ent := range ents {
		if ent.IsDir() || keep[ent.Name()] {
			continue
		}
		_ = os.Remove(filepath.Join(dir, ent.Name()))
	}
	return rows, nil
}

func pickEmoteURL(it emoteAPIItem) string {
	var fallback string
	for _, u := range it.URLs {
		if u.URL == "" {
			continue
		}
		if u.Size == "2x" {
			return u.URL
		}
		if u.Size == "1x" && fallback == "" {
			fallback = u.URL
		}
		if fallback == "" {
			fallback = u.URL
		}
	}
	return fallback
}

func (s *Server) downloadEmote(client *http.Client, dir, code, raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errStatus(400)
	}
	res, err := client.Get(raw)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", errStatus(res.StatusCode)
	}
	ext := strings.ToLower(filepath.Ext(u.Path))
	switch ext {
	case ".png", ".gif", ".webp", ".jpg", ".jpeg":
	default:
		ext = ".png"
		ct := strings.ToLower(res.Header.Get("Content-Type"))
		if strings.Contains(ct, "gif") {
			ext = ".gif"
		} else if strings.Contains(ct, "webp") {
			ext = ".webp"
		}
	}
	// ponytail: code is the file name. Windows folds case, so two codes that differ only by case share one file.
	name := code + ext
	dst, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return "", err
	}
	_, err = io.Copy(dst, io.LimitReader(res.Body, 4<<20))
	dst.Close()
	if err != nil {
		_ = os.Remove(filepath.Join(dir, name))
		return "", err
	}
	return name, nil
}

type statusErr int

func (e statusErr) Error() string { return http.StatusText(int(e)) }

func errStatus(code int) error { return statusErr(code) }

func (s *Server) handleEmotes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"emotes": s.emoteList()})
}

func (s *Server) handlePutEmotes(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Emotes []emoteRow `json:"emotes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid_slot", "invalid json")
		return
	}
	s.emoteMu.Lock()
	s.applyEmoteEnabled(body.Emotes)
	s.emoteMu.Unlock()
	writeJSON(w, 200, map[string]any{"emotes": s.emoteList()})
}

func (s *Server) handleSyncEmotes(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Channel   string     `json:"emote_channel"`
		ChannelOn string     `json:"emote_channel_on"`
		GlobalOn  string     `json:"emote_global_on"`
		Animated  string     `json:"emote_animated"`
		Emotes    []emoteRow `json:"emotes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err != io.EOF {
		writeErr(w, 400, "invalid_slot", "invalid json")
		return
	}
	if len(body.Emotes) > 0 {
		s.emoteMu.Lock()
		s.applyEmoteEnabled(body.Emotes)
		s.emoteMu.Unlock()
	}
	code, key, msg := s.syncEmotes(body.Channel, body.ChannelOn, body.GlobalOn, body.Animated)
	if code != 200 {
		writeErr(w, code, key, msg)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "emotes": s.emoteList()})
}

func (s *Server) handleEmoteFile(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/emotes/")
	parts := strings.Split(rel, "/")
	if len(parts) != 2 || (parts[0] != "channel" && parts[0] != "global") {
		http.NotFound(w, r)
		return
	}
	name := filepath.Base(parts[1])
	if name != parts[1] || name == "." || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	dir := filepath.Join(s.emoteDir(), parts[0])
	clean := filepath.Join(dir, name)
	if !strings.HasPrefix(clean, dir) {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, clean)
}
