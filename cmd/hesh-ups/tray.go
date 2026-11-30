//go:build windows

package main

import (
	"embed"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/getlantern/systray"
	"github.com/jchv/go-webview2"
)

const docsURL = "https://iamtew.github.io/hesh-ups/docs.html#composer"

var (
	viewMu     sync.Mutex
	composerWV webview2.WebView
	overlayWV  webview2.WebView
	triggersWV webview2.WebView
)

//go:embed icon.ico
var trayIcon []byte

//go:embed icons/*.ico
var menuIcons embed.FS

func runTray(s *Server) {
	systray.Run(func() { onReady(s) }, func() {})
}

func setMenuIcon(item *systray.MenuItem, name string) {
	b, err := menuIcons.ReadFile("icons/" + name + ".ico")
	if err != nil {
		return
	}
	item.SetIcon(b)
}

func onReady(s *Server) {
	s.closeViews = closeViews
	s.onHelp = func() { openBrowser(docsURL) }
	s.openView = func(surface string) { openSurface(s, surface) }
	s.onQuit = func() {
		closeViews()
		systray.Quit()
	}
	systray.SetIcon(trayIcon)
	systray.SetTooltip("hesh-ups " + version)
	mComposer := systray.AddMenuItem("Composer", "Open composer")
	setMenuIcon(mComposer, "layout-board")
	mComposerWin := mComposer.AddSubMenuItem("Open window", "Open composer WebView")
	setMenuIcon(mComposerWin, "app-window")
	mComposerWeb := mComposer.AddSubMenuItem("Open in browser", "Open composer in browser")
	setMenuIcon(mComposerWeb, "world")
	mTriggers := systray.AddMenuItem("Triggers", "Open triggers")
	setMenuIcon(mTriggers, "app-window")
	mTriggersWin := mTriggers.AddSubMenuItem("Open window", "Open triggers WebView")
	setMenuIcon(mTriggersWin, "app-window")
	mTriggersWeb := mTriggers.AddSubMenuItem("Open in browser", "Open triggers in browser")
	setMenuIcon(mTriggersWeb, "world")
	mOverlay := systray.AddMenuItem("Overlay preview", "Open overlay")
	setMenuIcon(mOverlay, "stack-2")
	mOverlayWin := mOverlay.AddSubMenuItem("Open window", "Open overlay WebView")
	setMenuIcon(mOverlayWin, "app-window")
	mOverlayWeb := mOverlay.AddSubMenuItem("Open in browser", "Open overlay in browser")
	setMenuIcon(mOverlayWeb, "world")
	mOBS := systray.AddMenuItem("OBS: disconnected", "")
	setMenuIcon(mOBS, "video-off")
	mOBS.Disable()
	mAuto := systray.AddMenuItemCheckbox("Run at login", "", s.setting("autostart") == "1")
	setMenuIcon(mAuto, "login-2")
	mData := systray.AddMenuItem("Open data folder", "")
	setMenuIcon(mData, "folder")
	mQuit := systray.AddMenuItem("Exit", "")
	setMenuIcon(mQuit, "logout")
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		last := false
		first := true
		for range t.C {
			on := s.obs.connected()
			if on {
				mOBS.SetTitle("OBS: connected")
			} else {
				mOBS.SetTitle("OBS: disconnected")
			}
			if first || on != last {
				if on {
					setMenuIcon(mOBS, "video")
				} else {
					setMenuIcon(mOBS, "video-off")
				}
				last = on
				first = false
			}
		}
	}()
	go func() {
		for {
			select {
			case <-mComposerWin.ClickedCh:
				openSurface(s, "composer")
			case <-mComposerWeb.ClickedCh:
				openBrowser(httpBase(s) + "/composer/")
			case <-mTriggersWin.ClickedCh:
				openSurface(s, "triggers")
			case <-mTriggersWeb.ClickedCh:
				openBrowser(httpBase(s) + "/triggers/")
			case <-mOverlayWin.ClickedCh:
				openSurface(s, "overlay")
			case <-mOverlayWeb.ClickedCh:
				openBrowser(httpBase(s) + "/overlay/")
			case <-mAuto.ClickedCh:
				on := !mAuto.Checked()
				if on {
					mAuto.Check()
				} else {
					mAuto.Uncheck()
				}
				v := "0"
				if on {
					v = "1"
				}
				_ = s.setSetting("autostart", v)
				setAutostart(on)
			case <-mData.ClickedCh:
				_ = exec.Command("explorer.exe", s.dataDir).Start()
			case <-mQuit.ClickedCh:
				closeViews()
				systray.Quit()
				return
			}
		}
	}()
	if s.setting("open_composer") != "0" {
		openSurface(s, "composer")
	}
	if s.setting("open_triggers") == "1" {
		openSurface(s, "triggers")
	}
	if s.setting("open_overlay") == "1" {
		openSurface(s, "overlay")
	}
}

func httpBase(s *Server) string {
	return "http://" + s.setting("bind") + ":" + s.setting("port")
}

func openSurface(s *Server, surface string) {
	base := httpBase(s)
	switch surface {
	case "composer":
		go openView("composer", base+"/composer/", s.dataDir, 1280, 800)
	case "triggers":
		go openView("triggers", base+"/triggers/", s.dataDir, 640, 760)
	case "overlay":
		go openView("overlay", base+"/overlay/", s.dataDir, 1280, 720)
	}
}

func openBrowser(url string) {
	// explorer, not cmd /c start: start shares this console and closes the tray.
	_ = exec.Command("explorer.exe", url).Start()
}

func closeViews() {
	viewMu.Lock()
	cvs := []webview2.WebView{composerWV, overlayWV, triggersWV}
	viewMu.Unlock()
	for _, wv := range cvs {
		if wv == nil {
			continue
		}
		w := wv
		w.Dispatch(func() { w.Terminate() })
	}
}

func liveView(surface string) *webview2.WebView {
	switch surface {
	case "composer":
		return &composerWV
	case "triggers":
		return &triggersWV
	default:
		return &overlayWV
	}
}

func viewCaption(surface string) string {
	switch surface {
	case "composer":
		return "Composer | Hesh Ups"
	case "triggers":
		return "Triggers | Hesh Ups"
	default:
		return "Overlay preview | Hesh Ups"
	}
}

// Same switch OBS Browser Source uses. Set before the first WebView so every
// window (composer, triggers, overlay) shares it. Read once per user-data folder.
func allowAutoplay() {
	const flag = "--autoplay-policy=no-user-gesture-required"
	cur := os.Getenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS")
	if strings.Contains(cur, "autoplay-policy=") {
		return
	}
	next := flag
	if cur != "" {
		next = cur + " " + flag
	}
	_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", next)
}

func openView(surface, url, dataDir string, w, h int) {
	// One OS thread + one WebView2 user-data folder per window. A shared
	// folder makes go-webview2 log.Fatal when the second environment fails.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	allowAutoplay()
	slot := liveView(surface)
	viewMu.Lock()
	if *slot != nil {
		viewMu.Unlock()
		return
	}
	viewMu.Unlock()
	caption := viewCaption(surface)
	wv := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath: filepath.Join(dataDir, "wv-"+surface),
		WindowOptions: webview2.WindowOptions{
			Title:  caption,
			IconId: 1, // akavel/rsrc first -ico; 0 is the default app glyph
		},
	})
	if wv == nil {
		messageBox("hesh-ups", "WebView2 is required.")
		os.Exit(1)
	}
	viewMu.Lock()
	if *slot != nil {
		viewMu.Unlock()
		wv.Destroy()
		return
	}
	*slot = wv
	viewMu.Unlock()
	wv.SetTitle(caption)
	wv.SetSize(w, h, webview2.HintNone)
	if surface == "composer" {
		const swMaximize = 3
		syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow").Call(uintptr(wv.Window()), swMaximize)
	}
	wv.Navigate(url)
	wv.Run() // blocks this goroutine only; click loop uses go openView
	viewMu.Lock()
	if *slot == wv {
		*slot = nil
	}
	viewMu.Unlock()
	wv.Destroy()
}

func messageBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}
