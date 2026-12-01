package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// One down host must not stall the take. The whole fill shares ytBudget;
// each hop dies at ytHop.
const (
	ytHop    = 2 * time.Second
	ytBudget = 4 * time.Second
)

const ytTickerSep = " • "

var (
	ytVideoIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	ytListIDRe  = regexp.MustCompile(`^[A-Za-z0-9_-]{13,}$`)
	ytListPref  = regexp.MustCompile(`^(PL|RD|UU|FL|OL|LL)`)
)

type ytClient struct {
	HTTP      *http.Client
	Invidious []string
	Relays    []string
	OEmbed    string
}

type ytItem struct {
	Title   string
	Channel string
}

func defaultYT() *ytClient {
	return &ytClient{
		HTTP: &http.Client{Timeout: ytHop},
		Invidious: []string{
			"https://inv.nadeko.net",
			"https://inv.tux.pizza",
			"https://invidious.f5.si",
		},
		Relays: []string{
			"https://feed2json.org/convert?url=",
			"https://api.rss2json.com/v1/api.json?rss_url=",
		},
		OEmbed: "https://www.youtube.com/oembed",
	}
}

func (s *Server) ytClient() *ytClient {
	if s.yt == nil {
		s.yt = defaultYT()
	}
	if s.yt.HTTP == nil {
		s.yt.HTTP = &http.Client{Timeout: ytHop}
	}
	return s.yt
}

func cloneVars(vars map[string]string) map[string]string {
	out := make(map[string]string, len(vars)+8)
	for k, v := range vars {
		out[k] = v
	}
	return out
}

func setIfAbsent(vars map[string]string, key, val string) {
	if _, ok := vars[key]; !ok {
		vars[key] = val
	}
}

func parseListID(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") && !strings.Contains(raw, " ") && (ytListIDRe.MatchString(raw) || ytListPref.MatchString(raw)) {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		if !strings.Contains(raw, "://") {
			u, err = url.Parse("https://" + raw)
		}
	}
	if err == nil && u != nil {
		if id := u.Query().Get("list"); id != "" {
			return id
		}
	}
	if m := regexp.MustCompile(`[?&]list=([A-Za-z0-9_-]+)`).FindStringSubmatch(raw); len(m) == 2 {
		return m[1]
	}
	return ""
}

func parseVideoID(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") && !strings.Contains(raw, "/") && ytVideoIDRe.MatchString(raw) && !ytListPref.MatchString(raw) {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		if !strings.Contains(raw, "://") {
			u, err = url.Parse("https://" + raw)
		}
	}
	if err != nil || u == nil {
		return ""
	}
	if id := u.Query().Get("v"); ytVideoIDRe.MatchString(id) {
		return id
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	path := strings.Trim(u.Path, "/")
	parts := strings.Split(path, "/")
	if host == "youtu.be" && len(parts) > 0 && ytVideoIDRe.MatchString(parts[0]) {
		return parts[0]
	}
	if len(parts) >= 2 {
		switch parts[0] {
		case "shorts", "embed", "live":
			if ytVideoIDRe.MatchString(parts[1]) {
				return parts[1]
			}
		}
	}
	return ""
}

// parseYouTube returns "playlist" or "video" and the id. Empty id = unusable.
func parseYouTube(raw string) (kind, id string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ""
	}
	if list := parseListID(raw); list != "" {
		if u, err := url.Parse(raw); err == nil && u.Query().Get("list") != "" {
			return "playlist", list
		}
		if !strings.Contains(raw, "://") && (ytListPref.MatchString(raw) || ytListIDRe.MatchString(raw)) {
			return "playlist", list
		}
	}
	if vid := parseVideoID(raw); vid != "" {
		return "video", vid
	}
	if list := parseListID(raw); list != "" {
		return "playlist", list
	}
	return "", ""
}

func formatTicker(items []ytItem) string {
	var parts []string
	for _, it := range items {
		line := strings.TrimSpace(it.Title)
		ch := strings.TrimSpace(it.Channel)
		if line != "" && ch != "" {
			line = line + " by " + ch
		} else if line == "" {
			line = ch
		}
		if line != "" {
			parts = append(parts, line)
		}
	}
	return strings.Join(parts, ytTickerSep)
}

func (s *Server) fillYouTube(ctx context.Context, sl Slot, vars map[string]string) {
	if vars == nil {
		return
	}
	raw := ""
	force := ""
	if v := strings.TrimSpace(vars["playlist"]); v != "" {
		raw, force = v, "playlist"
	} else if v := strings.TrimSpace(vars["yt"]); v != "" {
		raw, force = v, "video"
	} else if strings.TrimSpace(sl.YouTube) != "" {
		raw = sl.YouTube
	}
	if strings.TrimSpace(raw) == "" {
		return
	}
	kind, id := parseYouTube(raw)
	if force == "playlist" {
		kind = "playlist"
		if lid := parseListID(raw); lid != "" {
			id = lid
		}
	}
	if force == "video" {
		kind = "video"
		if vid := parseVideoID(raw); vid != "" {
			id = vid
		}
	}
	if id == "" {
		s.applyYTErr(vars, sl.ID, "Could not load playlist. Is it public?")
		return
	}
	var err error
	if kind == "playlist" {
		err = s.fetchPlaylist(ctx, id, vars)
	} else {
		err = s.fetchVideo(ctx, id, vars)
	}
	if err != nil {
		s.applyYTErr(vars, sl.ID, err.Error())
	}
}

func (s *Server) handleYouTube(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimSpace(r.URL.Query().Get("url"))
	if raw == "" {
		writeErr(w, http.StatusBadRequest, "invalid_slot", "empty url")
		return
	}
	vars := map[string]string{}
	ctx, cancel := context.WithTimeout(r.Context(), ytBudget)
	defer cancel()
	s.fillYouTube(ctx, Slot{YouTube: raw}, vars)
	if vars["video_id"] == "" && vars["list_id"] == "" {
		writeJSON(w, http.StatusOK, map[string]string{})
		return
	}
	writeJSON(w, http.StatusOK, vars)
}

func (s *Server) applyYTErr(vars map[string]string, slotID, msg string) {
	if msg == "" {
		msg = "Could not load playlist. Is it public?"
	}
	s.logEvent("yt", slotID, msg, "error")
	setIfAbsent(vars, "title", msg)
	setIfAbsent(vars, "channel", msg)
	setIfAbsent(vars, "playlist_title", msg)
	setIfAbsent(vars, "ticker", msg)
}

func (s *Server) fetchVideo(ctx context.Context, id string, vars map[string]string) error {
	yt := s.ytClient()
	watch := "https://www.youtube.com/watch?v=" + url.QueryEscape(id)
	u := yt.OEmbed + "?format=json&url=" + url.QueryEscape(watch)
	b, err := yt.get(ctx, u)
	if err != nil {
		return fmt.Errorf("Could not load video")
	}
	var data struct {
		Title      string `json:"title"`
		AuthorName string `json:"author_name"`
	}
	if json.Unmarshal(b, &data) != nil || strings.TrimSpace(data.Title) == "" {
		return fmt.Errorf("Could not load video")
	}
	title := strings.TrimSpace(data.Title)
	ch := strings.TrimSpace(data.AuthorName)
	setIfAbsent(vars, "video_id", id)
	setIfAbsent(vars, "title", title)
	setIfAbsent(vars, "channel", ch)
	setIfAbsent(vars, "playlist_title", title)
	setIfAbsent(vars, "ticker", formatTicker([]ytItem{{Title: title, Channel: ch}}))
	return nil
}

func (s *Server) fetchPlaylist(ctx context.Context, id string, vars map[string]string) error {
	yt := s.ytClient()
	for _, host := range yt.Invidious {
		if ctx.Err() != nil {
			break
		}
		u := strings.TrimRight(host, "/") + "/api/v1/playlists/" + url.PathEscape(id)
		b, err := yt.get(ctx, u)
		if err != nil {
			continue
		}
		title, items := parseInvidious(b)
		if len(items) == 0 {
			continue
		}
		applyPlaylist(vars, id, title, items)
		return nil
	}
	feed := "https://www.youtube.com/feeds/videos.xml?playlist_id=" + url.QueryEscape(id)
	for _, prefix := range yt.Relays {
		if ctx.Err() != nil {
			break
		}
		b, err := yt.get(ctx, prefix+url.QueryEscape(feed))
		if err != nil {
			continue
		}
		title, items := parseRelay(b)
		if len(items) == 0 {
			continue
		}
		applyPlaylist(vars, id, title, items)
		return nil
	}
	return fmt.Errorf("Could not load playlist. Is it public?")
}

func applyPlaylist(vars map[string]string, id, title string, items []ytItem) {
	if title == "" {
		title = "Playlist"
	}
	setIfAbsent(vars, "list_id", id)
	setIfAbsent(vars, "playlist_title", title)
	if len(items) > 0 {
		setIfAbsent(vars, "title", items[0].Title)
		setIfAbsent(vars, "channel", items[0].Channel)
	}
	setIfAbsent(vars, "ticker", formatTicker(items))
}

func parseInvidious(b []byte) (string, []ytItem) {
	var data struct {
		Title  string `json:"title"`
		Videos []struct {
			Title  string `json:"title"`
			Author string `json:"author"`
		} `json:"videos"`
	}
	if json.Unmarshal(b, &data) != nil {
		return "", nil
	}
	var items []ytItem
	for _, v := range data.Videos {
		t := strings.TrimSpace(v.Title)
		if t == "" {
			continue
		}
		items = append(items, ytItem{Title: t, Channel: strings.TrimSpace(v.Author)})
	}
	return strings.TrimSpace(data.Title), items
}

func parseRelay(b []byte) (string, []ytItem) {
	var generic struct {
		Title  string `json:"title"`
		Status string `json:"status"`
		Feed   struct {
			Title string `json:"title"`
		} `json:"feed"`
		Items []struct {
			Title  string          `json:"title"`
			Author json.RawMessage `json:"author"`
		} `json:"items"`
	}
	if json.Unmarshal(b, &generic) != nil {
		return "", nil
	}
	title := strings.TrimSpace(generic.Title)
	if generic.Status == "ok" && generic.Feed.Title != "" {
		title = strings.TrimSpace(generic.Feed.Title)
	}
	var items []ytItem
	for _, it := range generic.Items {
		t := strings.TrimSpace(it.Title)
		if t == "" {
			continue
		}
		items = append(items, ytItem{Title: t, Channel: relayAuthor(it.Author)})
	}
	return title, items
}

func relayAuthor(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var obj struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return strings.TrimSpace(obj.Name)
	}
	return ""
}

func (c *ytClient) get(ctx context.Context, u string) ([]byte, error) {
	hop, cancel := context.WithTimeout(ctx, ytHop)
	defer cancel()
	req, err := http.NewRequestWithContext(hop, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return b, nil
}
