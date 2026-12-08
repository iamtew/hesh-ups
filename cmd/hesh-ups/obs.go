package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type obsClient struct {
	s         *Server
	mu        sync.Mutex
	conn      *websocket.Conn
	online    bool
	list      []string
	canvasW   int
	canvasH   int
	sceneColl string
	stubbed   bool // ponytail: tests only; reconnect loop must not clear it
	wait      map[string]chan obsResp
	cancel    context.CancelFunc
	kickCh    chan struct{}
	wmu       sync.Mutex // websocket writes are not concurrent-safe
}

type obsResp struct {
	status json.RawMessage
	data   json.RawMessage
	err    error
}

func newOBS(s *Server) *obsClient {
	o := &obsClient{s: s, wait: map[string]chan obsResp{}, kickCh: make(chan struct{}, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	o.cancel = cancel
	go o.loop(ctx)
	return o
}

func (o *obsClient) stop() {
	if o.cancel != nil {
		o.cancel()
	}
	o.mu.Lock()
	if o.conn != nil {
		o.conn.Close(websocket.StatusNormalClosure, "")
	}
	o.online = false
	o.sceneColl = ""
	o.mu.Unlock()
}

func (o *obsClient) kick() {
	o.mu.Lock()
	if o.conn != nil {
		o.conn.Close(websocket.StatusNormalClosure, "")
		o.conn = nil
	}
	o.mu.Unlock()
	select {
	case o.kickCh <- struct{}{}:
	default:
	}
}

func (o *obsClient) connected() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.online
}

func (o *obsClient) info() (scenes []string, w, h int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.list, o.canvasW, o.canvasH
}

func (o *obsClient) sceneCollection() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.sceneColl
}

// stubLive is tests only: pretend OBS is up with this scene collection.
func (o *obsClient) stubLive(coll string, scenes []string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.stubbed = true
	o.online = true
	o.sceneColl = coll
	o.list = append([]string(nil), scenes...)
}

func obsSourceName(label string) string {
	label = strings.TrimSpace(label)
	if label == "" {
		label = "Main"
	}
	return "Hesh Ups · " + label
}

func (o *obsClient) loop(ctx context.Context) {
	backoff := time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		o.mu.Lock()
		stub := o.stubbed
		o.mu.Unlock()
		if stub {
			select {
			case <-ctx.Done():
				return
			case <-o.kickCh:
			case <-time.After(time.Second):
			}
			continue
		}
		err := o.session(ctx)
		o.mu.Lock()
		if o.stubbed {
			o.mu.Unlock()
			continue
		}
		o.online = false
		o.list = nil
		o.canvasW = 0
		o.canvasH = 0
		o.sceneColl = ""
		if o.conn != nil {
			o.conn.Close(websocket.StatusNormalClosure, "")
			o.conn = nil
		}
		o.mu.Unlock()
		if err == nil {
			backoff = time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-o.kickCh:
			backoff = time.Second
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > 15*time.Second {
			backoff = 15 * time.Second
		}
		if backoff < time.Second {
			backoff = time.Second
		}
		if backoff == 0 {
			backoff = time.Second
		}
	}
}

func (o *obsClient) session(ctx context.Context) error {
	host := o.s.setting("obs_host")
	port := o.s.setting("obs_port")
	pass := o.s.setting("obs_password")
	url := "ws://" + host + ":" + port
	dctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	c, _, err := websocket.Dial(dctx, url, nil)
	cancel()
	if err != nil {
		return err
	}
	_, data, err := c.Read(ctx)
	if err != nil {
		c.Close(websocket.StatusNormalClosure, "")
		return err
	}
	var hello struct {
		Op int `json:"op"`
		D  struct {
			Authentication *struct {
				Challenge string `json:"challenge"`
				Salt      string `json:"salt"`
			} `json:"authentication"`
		} `json:"d"`
	}
	if json.Unmarshal(data, &hello) != nil {
		c.Close(websocket.StatusNormalClosure, "")
		return errors.New("hello")
	}
	ident := map[string]any{"op": 1, "d": map[string]any{"rpcVersion": 1}}
	if hello.D.Authentication != nil {
		ident["d"] = map[string]any{"rpcVersion": 1, "authentication": obsAuth(pass, hello.D.Authentication.Salt, hello.D.Authentication.Challenge)}
	}
	b, _ := json.Marshal(ident)
	if err := o.write(ctx, c, b); err != nil {
		c.Close(websocket.StatusNormalClosure, "")
		return err
	}
	_, data, err = c.Read(ctx)
	if err != nil {
		c.Close(websocket.StatusNormalClosure, "")
		return err
	}
	var identified struct {
		Op int `json:"op"`
	}
	if json.Unmarshal(data, &identified) != nil || identified.Op != 2 {
		c.Close(websocket.StatusNormalClosure, "")
		return errors.New("identify")
	}
	o.mu.Lock()
	o.conn = c
	o.online = true
	o.mu.Unlock()
	done := make(chan struct{})
	go func() {
		o.readLoop(ctx, c)
		close(done)
	}()
	_ = o.refresh()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return errors.New("disconnected")
	}
}

func (o *obsClient) readLoop(ctx context.Context, c *websocket.Conn) {
	for {
		_, data, err := c.Read(ctx)
		if err != nil {
			return
		}
		var msg struct {
			Op int             `json:"op"`
			D  json.RawMessage `json:"d"`
		}
		if json.Unmarshal(data, &msg) != nil {
			continue
		}
		if msg.Op != 7 {
			continue
		}
		var d struct {
			RequestId     string          `json:"requestId"`
			RequestStatus json.RawMessage `json:"requestStatus"`
			ResponseData  json.RawMessage `json:"responseData"`
		}
		if json.Unmarshal(msg.D, &d) != nil {
			continue
		}
		if d.RequestId == "" {
			continue
		}
		o.mu.Lock()
		ch := o.wait[d.RequestId]
		delete(o.wait, d.RequestId)
		if d.ResponseData != nil {
			var sl struct {
				CurrentProgramSceneName string `json:"currentProgramSceneName"`
				Scenes                  []struct {
					SceneName string `json:"sceneName"`
				} `json:"scenes"`
			}
			if json.Unmarshal(d.ResponseData, &sl) == nil && sl.Scenes != nil {
				names := make([]string, 0, len(sl.Scenes))
				for _, sc := range sl.Scenes {
					names = append(names, sc.SceneName)
				}
				o.list = names
			}
		}
		o.mu.Unlock()
		if ch != nil {
			ch <- obsResp{status: d.RequestStatus, data: d.ResponseData}
		}
	}
}

func (o *obsClient) request(typ string, data any) (json.RawMessage, error) {
	id := fmt.Sprintf("%d", time.Now().UnixNano())
	ch := make(chan obsResp, 1)
	o.mu.Lock()
	c := o.conn
	if c == nil || !o.online {
		o.mu.Unlock()
		return nil, errors.New("disconnected")
	}
	o.wait[id] = ch
	o.mu.Unlock()
	body := map[string]any{"op": 6, "d": map[string]any{"requestType": typ, "requestId": id}}
	if data != nil {
		body["d"].(map[string]any)["requestData"] = data
	}
	b, _ := json.Marshal(body)
	if err := o.write(context.Background(), c, b); err != nil {
		return nil, err
	}
	select {
	case r := <-ch:
		if err := obsFailed(r.status); err != nil {
			return nil, err
		}
		return r.data, nil
	case <-time.After(5 * time.Second):
		return nil, errors.New("timeout")
	}
}

func (o *obsClient) write(ctx context.Context, c *websocket.Conn, b []byte) error {
	o.wmu.Lock()
	defer o.wmu.Unlock()
	return c.Write(ctx, websocket.MessageText, b)
}

// obsFailed is set when obs-websocket answers requestStatus.result false.
// A response with no result is a failure; the HTTP call must not look like success.
func obsFailed(status json.RawMessage) error {
	var st struct {
		Result  bool   `json:"result"`
		Comment string `json:"comment"`
	}
	if json.Unmarshal(status, &st) != nil || !st.Result {
		if st.Comment != "" {
			return errors.New(st.Comment)
		}
		return errors.New("obs")
	}
	return nil
}

func obsAuth(password, salt, challenge string) string {
	h := sha256.Sum256([]byte(password + salt))
	secret := base64.StdEncoding.EncodeToString(h[:])
	h2 := sha256.Sum256([]byte(secret + challenge))
	return base64.StdEncoding.EncodeToString(h2[:])
}

func (o *obsClient) refresh() error {
	o.mu.Lock()
	stub := o.stubbed
	o.mu.Unlock()
	if stub {
		return nil
	}
	raw, err := o.request("GetSceneList", nil)
	if err != nil {
		return err
	}
	var sl struct {
		Scenes []struct {
			SceneName string `json:"sceneName"`
		} `json:"scenes"`
	}
	_ = json.Unmarshal(raw, &sl)
	names := make([]string, 0, len(sl.Scenes))
	for _, sc := range sl.Scenes {
		names = append(names, sc.SceneName)
	}
	cw, ch := 0, 0
	if vs, err := o.request("GetVideoSettings", nil); err == nil {
		var v struct {
			BaseWidth  int `json:"baseWidth"`
			BaseHeight int `json:"baseHeight"`
		}
		if json.Unmarshal(vs, &v) == nil {
			cw, ch = v.BaseWidth, v.BaseHeight
		}
	}
	coll := ""
	if raw, err := o.request("GetCurrentSceneCollection", nil); err == nil {
		var sc struct {
			CurrentSceneCollectionName string `json:"currentSceneCollectionName"`
		}
		if json.Unmarshal(raw, &sc) == nil {
			coll = strings.TrimSpace(sc.CurrentSceneCollectionName)
		}
	}
	o.mu.Lock()
	o.list = names
	o.canvasW = cw
	o.canvasH = ch
	o.sceneColl = coll
	o.mu.Unlock()
	return nil
}

func parseAttachScenes(raw string, all []string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return all
	}
	var want []string
	if json.Unmarshal([]byte(raw), &want) != nil {
		return all
	}
	sel := map[string]bool{}
	for _, n := range want {
		sel[n] = true
	}
	out := make([]string, 0, len(want))
	for _, n := range all {
		if sel[n] {
			out = append(out, n)
		}
	}
	return out
}

func obsBrowserSettings(url string, cw, ch int) map[string]any {
	return map[string]any{
		"url":                   url,
		"width":                 cw,
		"height":                ch,
		"css":                   "body { background-color: rgba(0,0,0,0) !important; margin: 0; overflow: hidden; }",
		"shutdown":              false,
		"restart_when_active":   false,
		"reroute_audio":         true,
		"fps":                   30,
		"fps_custom":            false,
		"webpage_control_level": 1,
	}
}

func (o *obsClient) ensureBrowserSource() error {
	if err := o.refresh(); err != nil {
		return err
	}
	o.mu.Lock()
	stub := o.stubbed
	all := append([]string(nil), o.list...)
	o.mu.Unlock()
	if stub {
		return nil
	}
	if len(all) == 0 {
		return errors.New("no_scenes")
	}
	want := parseAttachScenes(o.s.setting("obs_attach_scenes"), all)
	if len(want) == 0 {
		return errors.New("empty_attach")
	}
	ovs, err := o.s.listOverlays(o.s.activeCollection())
	if err != nil {
		return err
	}
	if len(ovs) == 0 {
		return errors.New("no_scenes")
	}
	in, err := o.request("GetInputList", nil)
	if err != nil {
		return err
	}
	var il struct {
		Inputs []obsInput `json:"inputs"`
	}
	_ = json.Unmarshal(in, &il)
	firstID := ovs[0].ID
	for _, ov := range ovs {
		name := obsSourceName(ov.Label)
		path := o.s.overlayPath(ov, firstID)
		cw, ch := ov.CanvasW, ov.CanvasH
		if cw <= 0 {
			cw = 1920
		}
		if ch <= 0 {
			ch = 1080
		}
		if err := o.ensureNamedBrowserSource(name, o.s.overlayListenURL(path), cw, ch, il.Inputs, want[0]); err != nil {
			return err
		}
		if err := o.syncSourceOnScenes(name, all, want); err != nil {
			return err
		}
	}
	return nil
}

type obsInput struct {
	InputName string `json:"inputName"`
	InputKind string `json:"inputKind"`
}

func (o *obsClient) ensureNamedBrowserSource(name, url string, cw, ch int, inputs []obsInput, firstScene string) error {
	settings := obsBrowserSettings(url, cw, ch)
	for _, in := range inputs {
		if in.InputName != name {
			continue
		}
		if in.InputKind != "browser_source" {
			return errors.New("input_wrong_kind")
		}
		_, err := o.request("SetInputSettings", map[string]any{
			"inputName":     name,
			"overlay":       true,
			"inputSettings": settings,
		})
		return err
	}
	_, err := o.request("CreateInput", map[string]any{
		"sceneName":        firstScene,
		"inputName":        name,
		"inputKind":        "browser_source",
		"sceneItemEnabled": true,
		"inputSettings":    settings,
	})
	return err
}

func sceneHasSource(items []string, name string) bool {
	for _, n := range items {
		if n == name {
			return true
		}
	}
	return false
}

type obsSceneItem struct {
	SourceName     string `json:"sourceName"`
	SceneItemId    int    `json:"sceneItemId"`
	SceneItemIndex int    `json:"sceneItemIndex"`
}

func (o *obsClient) syncSourceOnScenes(name string, all, want []string) error {
	keep := map[string]bool{}
	for _, n := range want {
		keep[n] = true
	}
	stack := o.s.setting("obs_stack")
	if stack != "back" {
		stack = "front"
	}
	for _, scene := range all {
		raw, err := o.request("GetSceneItemList", map[string]any{"sceneName": scene})
		if err != nil {
			return err
		}
		var items struct {
			SceneItems []obsSceneItem `json:"sceneItems"`
		}
		_ = json.Unmarshal(raw, &items)
		id := 0
		found := false
		for _, it := range items.SceneItems {
			if it.SourceName == name {
				found = true
				id = it.SceneItemId
				break
			}
		}
		if keep[scene] {
			if !found {
				cr, err := o.request("CreateSceneItem", map[string]any{
					"sceneName":        scene,
					"sourceName":       name,
					"sceneItemEnabled": true,
				})
				if err != nil {
					return err
				}
				var created struct {
					SceneItemId int `json:"sceneItemId"`
				}
				_ = json.Unmarshal(cr, &created)
				id = created.SceneItemId
			}
			if id != 0 {
				if err := o.setStack(scene, id, stack); err != nil {
					return err
				}
			}
			continue
		}
		if found {
			if _, err := o.request("RemoveSceneItem", map[string]any{
				"sceneName":   scene,
				"sceneItemId": id,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (o *obsClient) setStack(scene string, id int, stack string) error {
	raw, err := o.request("GetSceneItemList", map[string]any{"sceneName": scene})
	if err != nil {
		return err
	}
	var items struct {
		SceneItems []obsSceneItem `json:"sceneItems"`
	}
	_ = json.Unmarshal(raw, &items)
	idx := 0
	if stack != "back" && len(items.SceneItems) > 0 {
		idx = len(items.SceneItems) - 1
	}
	_, err = o.request("SetSceneItemIndex", map[string]any{
		"sceneName":      scene,
		"sceneItemId":    id,
		"sceneItemIndex": idx,
	})
	return err
}
