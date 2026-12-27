(function () {
  var canvas = document.getElementById("canvas");
  var canvasW = 0;
  var canvasH = 0;
  var slots = {};
  var nodes = {};
  var hideGen = {};
  var clocks = {};
  var TIME_LEFT = "[[time left]]";
  var proto = location.protocol === "https:" ? "wss:" : "ws:";
  var ws;
  var audioUnlocked = /OBS/i.test(navigator.userAgent);
  var pendingSound = [];

  // Same eight signals as detectOBS.js. Gate is UA "obs" or score >= 5:
  // score >= 3 alone matches desktop WebView2 (no plugins, no touch, ANGLE).
  function detectOBS() {
    var ua = navigator.userAgent.toLowerCase();
    var uaOBS = ua.indexOf("obs") !== -1;
    var noPlugins = navigator.plugins.length === 0;
    var noTouch = !("ontouchstart" in window);
    var rendererLooksOBS = false;
    try {
      var glc = document.createElement("canvas");
      var gl = glc.getContext("webgl") || glc.getContext("experimental-webgl");
      if (gl) {
        var info = gl.getExtension("WEBGL_debug_renderer_info");
        if (info) {
          var renderer = gl.getParameter(info.UNMASKED_RENDERER_WEBGL).toLowerCase();
          rendererLooksOBS =
            renderer.indexOf("swiftshader") !== -1 ||
            renderer.indexOf("angle") !== -1 ||
            renderer.indexOf("software") !== -1;
        }
      }
    } catch (e) {}
    var audioLooksOBS = false;
    try {
      var actx = new AudioContext();
      audioLooksOBS = actx.baseLatency != null && actx.baseLatency < 0.01;
    } catch (e) {}
    var storageWorks = true;
    try {
      localStorage.setItem("obs_test", "1");
      localStorage.removeItem("obs_test");
    } catch (e) {
      storageWorks = false;
    }
    var clipboardAllowed = true;
    var permP;
    try {
      permP = navigator.permissions.query({ name: "clipboard-read" });
    } catch (e) {
      clipboardAllowed = false;
      permP = Promise.resolve(null);
    }
    return Promise.resolve(permP)
      .then(function (perm) {
        if (perm) clipboardAllowed = perm.state !== "denied";
      })
      .catch(function () {
        clipboardAllowed = false;
      })
      .then(function () {
        if (!navigator.mediaDevices || !navigator.mediaDevices.enumerateDevices) {
          return [];
        }
        return navigator.mediaDevices.enumerateDevices();
      })
      .catch(function () {
        return [];
      })
      .then(function (devices) {
        var n = devices && devices.length ? devices.length : 0;
        var hits = [
          uaOBS,
          noPlugins,
          noTouch,
          rendererLooksOBS,
          audioLooksOBS,
          !storageWorks,
          !clipboardAllowed,
          n === 0,
        ];
        var score = 0;
        for (var i = 0; i < hits.length; i++) if (hits[i]) score++;
        return { uaOBS: uaOBS, score: score };
      });
  }
  var previewOn = false;
  var previewBgReady = false;
  var previewMute = false;
  var previewMuteReady = false;
  var obsDetectDone = false;
  var waitingPlay = [];
  var uaOBS = /OBS/i.test(navigator.userAgent);
  function onOBSDetect(r) {
    obsDetectDone = true;
    if (!(r && (r.uaOBS || r.score >= 5))) {
      previewOn = true;
      paintPreviewIfReady();
      applyPreviewMuteLive();
    }
    flushWaitingPlay();
  }
  detectOBS().then(onOBSDetect).catch(function () {
    // A failed detect must not leave mute-on preview waiting forever.
    onOBSDetect({ uaOBS: uaOBS, score: 0 });
  });

  // Preview fill only. CSS keeps it under html.is-preview so OBS stays transparent.
  // Wait until the saved fill is known so the desk does not flash Studio navy first.
  function paintPreviewIfReady() {
    if (!previewOn || !previewBgReady) return;
    document.documentElement.classList.add("is-preview");
  }
  function applyPreviewBg(v) {
    if (v !== "black" && v !== "checkerboard_big" && v !== "checkerboard_small") v = "studio_navy";
    document.documentElement.setAttribute("data-preview-bg", v);
    previewBgReady = true;
    paintPreviewIfReady();
  }
  function previewMuted() {
    return previewOn && previewMute;
  }
  function applyPreviewMute(v) {
    previewMute = v === "1" || v === 1;
    previewMuteReady = true;
    applyPreviewMuteLive();
    flushWaitingPlay();
  }
  function applyPreviewMuteLive() {
    if (!previewOn) return;
    var mute = previewMuted();
    var list = canvas.querySelectorAll("video, audio");
    for (var i = 0; i < list.length; i++) list[i].muted = mute;
  }
  function flushWaitingPlay() {
    var q = waitingPlay;
    waitingPlay = [];
    q.forEach(function (el) {
      if (el.isConnected && el._heshStart) el._heshStart();
    });
  }

  function unlockAudio() {
    audioUnlocked = true;
    // Mute preview keeps the blocked-play queue so a later unmute can still
    // retry sound on the next click.
    if (previewMuted()) return;
    pendingSound.forEach(function (el) {
      if (!el.isConnected) return;
      el.muted = false;
      el.volume = el._heshVol != null ? el._heshVol : 1;
      var p = el.play();
      if (p && p.catch) p.catch(function () {});
    });
    pendingSound = [];
  }
  document.addEventListener("pointerdown", unlockAudio);
  document.addEventListener("keydown", unlockAudio);

  // Canvas stays in canvas pixels. zoom fits the viewport (OBS at canvas size is 1:1).
  // A CSS transform on an ancestor blanks <video> in WebView2 and OBS.
  function fitCanvas() {
    if (canvasW <= 0 || canvasH <= 0) return;
    canvas.style.width = canvasW + "px";
    canvas.style.height = canvasH + "px";
    var s = Math.min(window.innerWidth / canvasW, window.innerHeight / canvasH);
    if (!isFinite(s) || s <= 0) s = 1;
    var ox = Math.round((window.innerWidth - canvasW * s) / 2);
    var oy = Math.round((window.innerHeight - canvasH * s) / 2);
    canvas.style.transform = "";
    canvas.style.left = ox + "px";
    canvas.style.top = oy + "px";
    canvas.style.zoom = s === 1 ? "" : String(s);
  }
  window.addEventListener("resize", fitCanvas);

  function overlayPin() {
    var parts = location.pathname.split("/").filter(Boolean);
    if (parts[0] === "overlay" && parts[1]) return parts[1];
    return "";
  }

  function connect() {
    var pin = overlayPin();
    var q = pin ? "?overlay=" + encodeURIComponent(pin) : "";
    ws = new WebSocket(proto + "//" + location.host + "/ws" + q);
    ws.onmessage = function (ev) {
      var msg;
      try {
        msg = JSON.parse(ev.data);
      } catch (e) {
        return;
      }
      if (msg.type === "pong") return;
      if (msg.type === "config") {
        applyPreviewBg(msg.overlay_preview_bg);
        applyPreviewMute(msg.overlay_preview_mute);
        slots = {};
        (msg.slots || []).forEach(function (s) {
          slots[s.id] = s;
        });
        if (msg.canvas && msg.canvas.w > 0 && msg.canvas.h > 0) {
          canvasW = msg.canvas.w;
          canvasH = msg.canvas.h;
        }
        fitCanvas();
        Object.keys(nodes).forEach(function (id) {
          if (slots[id]) {
            place(id);
            return;
          }
          if (nodes[id]._smokeStop) {
            nodes[id]._smokeStop();
            nodes[id]._smokeStop = null;
          }
          if (nodes[id]._heartsStop) {
            nodes[id]._heartsStop();
            nodes[id]._heartsStop = null;
          }
          stopWashes(nodes[id]);
          stopSpin(nodes[id]);
          if (nodes[id].parentNode) nodes[id].parentNode.removeChild(nodes[id]);
          delete nodes[id];
          clearClock(id);
        });
        return;
      }
      if (msg.type === "snapshot") {
        var keep = {};
        (msg.visible || []).forEach(function (v) {
          keep[v.id || v.slot] = true;
          show(v);
        });
        Object.keys(nodes).forEach(function (id) {
          if (!keep[id]) hide(id);
        });
        return;
      }
      if (msg.type === "show") {
        show(msg);
        return;
      }
      if (msg.type === "update") {
        update(msg);
        return;
      }
      if (msg.type === "stop") {
        hide(msg.slot, msg.seq);
        return;
      }
      if (msg.type === "clear") {
        Object.keys(nodes).forEach(function (id) { hide(id); });
      }
    };
    ws.onclose = function () {
      setTimeout(connect, 1000);
    };
  }

  function effects() {
    return (window.SeshThemes && window.SeshThemes.effects) || {};
  }

  function stopThemes(root) {
    var fx = effects();
    root.querySelectorAll(".theme-panel").forEach(function (p) {
      Object.keys(fx).forEach(function (id) {
        if (fx[id] && fx[id].stop) fx[id].stop(p);
      });
    });
  }

  var pixiPromise = null;

  function ensurePixi() {
    if (window.PIXI) return Promise.resolve();
    if (pixiPromise) return pixiPromise;
    pixiPromise = new Promise(function (resolve) {
      var s = document.createElement("script");
      s.src = "/shared/vendor/pixi/pixi.min.js";
      function finish() {
        if (!window.PIXI) {
          pixiPromise = null;
          if (s.parentNode) s.parentNode.removeChild(s);
        }
        resolve();
      }
      s.onload = finish;
      s.onerror = finish;
      document.head.appendChild(s);
    });
    return pixiPromise;
  }

  // A theme start that runs before PIXI exists returns and never retries.
  function startTheme(popup) {
    var id = popup.getAttribute("data-theme");
    var panel = popup.querySelector(".theme-panel");
    var fx = effects();
    if (!panel || !id || !fx[id] || !fx[id].start) return;
    var marked = document.querySelector('script[data-pixi="1"][src="/shared/themes/' + id + '/theme.js"]');
    if (!marked || window.PIXI) {
      fx[id].start(panel);
      return;
    }
    ensurePixi().then(function () {
      // The slot node stays in the canvas. The panel is what hide removes.
      if (!panel.isConnected || !window.PIXI) return;
      fx[id].start(panel);
    });
  }

  function washEffects() {
    return (window.SeshWashes && window.SeshWashes.effects) || {};
  }

  function stopWashes(root) {
    if (!root || !root.querySelectorAll) return;
    var fx = washEffects();
    root.querySelectorAll(".wash-panel").forEach(function (p) {
      Object.keys(fx).forEach(function (id) {
        if (fx[id] && fx[id].stop) fx[id].stop(p);
      });
    });
  }

  function stopSpin(root) {
    if (!root) return;
    if (root._spinStop) {
      root._spinStop();
      root._spinStop = null;
      root._spinURL = "";
    }
    if (!root.querySelectorAll) return;
    Array.prototype.forEach.call(root.children, function (child) {
      if (child.classList && child.classList.contains("member")) stopSpin(child);
    });
  }

  function startSpin(host, msg, reset) {
    if (!host || !window.heshSpin) return;
    var url = msg.media_url || "";
    if (!url) return;
    var w = msg.w || host.clientWidth || parseInt(host.style.width, 10) || 1;
    var h = msg.h || host.clientHeight || parseInt(host.style.height, 10) || 1;
    if (host._spinStop && host._spinURL === url && !reset) {
      if (host._spinStop.setLook) host._spinStop.setLook(msg.look);
      if (host._spinStop.setSize) host._spinStop.setSize(w, h);
      return;
    }
    stopSpin(host);
    host._spinURL = url;
    host._spinStop = window.heshSpin.start({
      host: host,
      url: url,
      w: w,
      h: h,
      look: msg.look,
      key: msg.id || msg.slot || "",
      reset: !!reset,
    });
  }

  // A wash start that runs before PIXI exists returns and never retries.
  function startWash(popup) {
    var id = popup.getAttribute("data-wash");
    var panel = popup.querySelector(".wash-panel");
    var fx = washEffects();
    if (!panel || !id || !fx[id] || !fx[id].start) return;
    var marked = document.querySelector('script[data-pixi="1"][src="/shared/washes/' + id + '/wash.js"]');
    if (!marked || window.PIXI) {
      fx[id].start(panel);
      return;
    }
    ensurePixi().then(function () {
      // Stop drops is-on at once and leaves the panel until the hide timer.
      if (!panel.isConnected || !window.PIXI) return;
      if (!popup.classList.contains("is-on") || popup.getAttribute("data-wash") !== id) return;
      fx[id].start(panel);
    });
  }

  function mountWash(n, msg) {
    var pack = msg.theme || "drift";
    n.setAttribute("data-wash", pack);
    var panel = document.createElement("div");
    panel.className = "wash-panel";
    n.appendChild(panel);
    if (window.applyLook) window.applyLook(n, msg.look);
    startWash(n);
  }

  function sendEnded(slot, seq) {
    if (ws && ws.readyState === 1) {
      ws.send(JSON.stringify({ type: "ended", slot: slot, seq: seq }));
    }
  }

  function holdClock(msg) {
    return msg.duration_ms != null && msg.duration_ms > 0;
  }

  function applyMotion(n, look, phase) {
    var lk = look || {};
    var mot = phase === "out" ? (lk.motion_out || lk.motion || "fade") : (lk.motion || "fade");
    var edge = phase === "out" ? (lk.motion_to || "bottom") : (lk.motion_from || "bottom");
    var ms = lk.motion_ms != null ? lk.motion_ms : 200;
    n.setAttribute("data-motion", mot);
    n.setAttribute("data-from", edge);
    n.style.setProperty("--motion-ms", ms + "ms");
    // Opacity on an ancestor blanks <video> in WebView2 and OBS. The slot stays
    // fully solid; the video element carries the number.
    var kind = n.getAttribute("data-kind");
    n.style.setProperty("--op", kind === "video" || kind === "audio" ? "1" : solid(lk));
  }

  function solid(look) {
    var n = look && look.opacity != null ? +look.opacity : 100;
    if (!(n >= 0)) n = 100;
    if (n > 100) n = 100;
    return String(n / 100);
  }

  function mediaFit(look) {
    return look && look.media_fit === "cover" ? "cover" : "contain";
  }

  // A still slot keeps the layer. Flat media blanks if the slot transforms.
  function primeWill(n, id) {
    if (n._willEnd) {
      n.removeEventListener("transitionend", n._willEnd);
      n._willEnd = null;
    }
    if (n.getAttribute("data-flat") === "1") {
      n.style.willChange = "";
      return;
    }
    var g = hideGen[id];
    n.style.willChange = "transform, opacity";
    function done(ev) {
      if (ev.target !== n) return;
      if (ev.propertyName !== "opacity" && ev.propertyName !== "transform") return;
      n.removeEventListener("transitionend", done);
      if (n._willEnd === done) n._willEnd = null;
      if (hideGen[id] !== g) return;
      n.style.willChange = "";
    }
    n._willEnd = done;
    n.addEventListener("transitionend", done);
  }

  // Two decoded videos per file. The ?s= seq is a cache buster, not the pool key.
  var videoPool = {};

  function takeVideo(url) {
    var list = videoPool[url];
    if (!list || !list.length) return null;
    var el = list.pop();
    // play() on an element that already ended fires ended before the seek to 0.
    el._heshReplay = !!el.ended;
    try { el.currentTime = 0; } catch (e) {}
    return el;
  }

  function parkVideo(el) {
    el.pause();
    var url = el._heshURL || "";
    if (!url) {
      el.removeAttribute("src");
      return;
    }
    var list = videoPool[url] || (videoPool[url] = []);
    if (list.length >= 2 || list.indexOf(el) >= 0) {
      if (list.indexOf(el) < 0) {
        el.removeAttribute("src");
        el._heshURL = "";
      }
      return;
    }
    el.preload = "none";
    if (el.parentNode) el.parentNode.removeChild(el);
    list.push(el);
  }

  function releaseMedia(root) {
    if (!root || !root.querySelectorAll) return;
    root.querySelectorAll("video").forEach(function (el) { parkVideo(el); });
    root.querySelectorAll("audio").forEach(function (el) {
      el.pause();
      el.removeAttribute("src");
    });
  }

  function place(id) {
    var n = nodes[id];
    var meta = slots[id];
    if (!n || !meta) return;
    var on = n.classList.contains("is-on");
    n.className = "slot popup" + (on ? " is-on" : "");
    n.setAttribute("data-kind", meta.media_kind || "");
    if (on) {
      n._look = meta.look || n._look;
      applyMotion(n, n._look, "in");
      if (meta.media_kind === "spin" && n._spinStop) {
        if (n._spinStop.setLook) n._spinStop.setLook(n._look);
        if (n._spinStop.setSize) n._spinStop.setSize(meta.w, meta.h);
      }
      if (meta.media_kind === "video") {
        var vid = n.querySelector(":scope > video");
        if (vid) vid.style.opacity = solid(n._look);
      }
      if (meta.media_kind === "group") {
        Array.prototype.forEach.call(n.children, function (child) {
          if (!child.classList || !child.classList.contains("member")) return;
          var m = slots[child.getAttribute("data-id")];
          if (!m) return;
          child.style.opacity = m.media_kind === "video" ? "1" : solid(m.look);
          if (m.media_kind === "spin" && child._spinStop) {
            if (child._spinStop.setLook) child._spinStop.setLook(m.look);
            if (child._spinStop.setSize) child._spinStop.setSize(m.w, m.h);
          }
          if (m.media_kind === "video") {
            var mv = child.querySelector("video");
            if (mv) mv.style.opacity = solid(m.look);
          }
        });
      }
    }
    if (meta.media_kind === "confetti" || meta.media_kind === "smoke" || (meta.media_kind === "emote" && (meta.look || {}).style === "burst")) {
      n.style.left = "0px";
      n.style.top = "0px";
      n.style.width = (canvasW || 0) + "px";
      n.style.height = (canvasH || 0) + "px";
      n.style.zIndex = String(meta.z || 0);
      // Burst pieces spawn at the origin. An off-canvas muzzle must still paint onto the canvas.
      n.style.overflow = meta.media_kind === "emote" ? "visible" : "";
      return;
    }
    n.style.overflow = "";
    n.style.left = (meta.x || 0) + "px";
    n.style.top = (meta.y || 0) + "px";
    n.style.width = (meta.w || 100) + "px";
    n.style.height = (meta.h || 100) + "px";
    n.style.zIndex = String(meta.z || 0);
  }

  function nodeFor(id) {
    var n = nodes[id];
    if (!n) {
      n = document.createElement("div");
      n.className = "slot popup";
      canvas.appendChild(n);
      nodes[id] = n;
    }
    place(id);
    return n;
  }

  function fillKind(host, msg, ended) {
    var kind = msg.media_kind;
    var vol = (msg.volume != null ? msg.volume : 100) / 100;
    if (kind === "image" || kind === "gif") {
      var img = document.createElement("img");
      img.src = (msg.media_url || "") + (msg.seq != null ? "?s=" + msg.seq : "");
      img.style.objectFit = mediaFit(msg.look);
      host.appendChild(img);
      return;
    }
    if (kind === "spin") {
      startSpin(host, msg, true);
      return;
    }
    if (kind === "video" || kind === "audio") {
      var pooled = kind === "video" ? takeVideo(msg.media_url || "") : null;
      var el = pooled || document.createElement(kind);
      el.autoplay = true;
      el.playsInline = true;
      el.setAttribute("playsinline", "");
      el.setAttribute("webkit-playsinline", "");
      el.muted = previewMuted();
      el._heshVol = vol;
      el._heshURL = msg.media_url || "";
      el._heshEnded = ended || null;
      el.volume = vol;
      if (kind === "video") {
        el.style.opacity = solid(msg.look);
        el.style.objectFit = mediaFit(msg.look);
      }
      if (!pooled) el.src = mediaSrc(msg);
      el.loop = msg.playback === "loop";
      if (!el._heshBound) {
        el._heshBound = true;
        el.addEventListener("playing", function () { el._heshReplay = false; });
        el.addEventListener("ended", function () {
          if (el.loop || el._heshReplay) return;
          el.pause();
          if (el._heshEnded) el._heshEnded();
        });
        el.addEventListener("canplay", function () {
          if (el._heshStart) el._heshStart();
        });
      }
      function queue() {
        if (pendingSound.indexOf(el) < 0) pendingSound.push(el);
      }
      // First play() stays unmuted at the slot volume in OBS. OBS drops a track
      // that starts muted, and a later unmute does not put it back. Overlay
      // preview may start muted when Mute preview audio is on. canplay must
      // not start a second play that mutes. NotAllowedError (a normal browser)
      // is the other path that mutes, so the picture still runs.
      var started = false;
      var tries = 0;
      var filled = false;
      function start() {
        if (started || tries > 2) return;
        // Group fillKind starts before the child is in the slot. After that,
        // canplay, flush, and play retry must not run a hidden or parked clip.
        if (filled && !el.isConnected) return;
        var slot = el.closest(".slot");
        if (slot && !slot.classList.contains("is-on")) return;
        if (filled && !slot) return;
        // Overlay preview must know the mute flag, and if mute is on the OBS
        // gate, before the first play. OBS with obs in the UA still starts
        // at once, unmuted.
        if (!uaOBS && (!previewMuteReady || (!obsDetectDone && previewMute))) {
          if (waitingPlay.indexOf(el) < 0) waitingPlay.push(el);
          return;
        }
        tries++;
        started = true;
        el.muted = previewMuted();
        el.volume = vol;
        var p = el.play();
        if (!p || !p.then) return;
        p.catch(function (err) {
          if (err && err.name === "NotAllowedError") {
            el.muted = true;
            var again = el.play();
            if (again && again.catch) again.catch(function () {});
            queue();
            return;
          }
          started = false;
          if (el.readyState >= 2) start();
        });
      }
      el._heshStart = start;
      // none -> auto can fire canplay before this element is back in the page.
      if (kind === "video") el.preload = "auto";
      host.appendChild(el);
      start();
      filled = true;
      return;
    }
    if (kind === "text") {
      var theme = msg.theme || "plain";
      host.setAttribute("data-theme", theme);
      var wrap = document.createElement("div");
      wrap.className = "banner-content" + (theme === "plain" ? "" : " theme-panel");
      var t = document.createElement("div");
      t.className = "banner-text";
      t._heshRaw = msg.text || "";
      t._heshLook = msg.look || {};
      t.innerHTML = t._heshRaw;
      wrap.appendChild(t);
      host.appendChild(wrap);
      startTheme(host);
      if (window.applyLook) window.applyLook(host, msg.look);
    }
  }

  function mountEmotes(n, msg, id) {
    if (n._emoteStop) n._emoteStop();
    var meta = slots[id] || {};
    var look = msg.look || {};
    var burstStyle = look.style === "burst";
    var linger = !!look.linger;
    var oneShot = msg.playback !== "loop" && !holdClock(msg) && !linger;
    var density = look.density || 16;
    n._emoteStop = window.heshEmotes.start({
      host: n,
      w: burstStyle ? (canvasW || 1920) : (meta.w || 320),
      h: burstStyle ? (canvasH || 1080) : (meta.h || 180),
      x: meta.x || 0,
      y: meta.y || 0,
      style: burstStyle ? "burst" : "rain",
      linger: linger,
      aim: look.aim == null ? 270 : look.aim,
      spread: look.spread || 50,
      speed: look.speed || 480,
      size: look.size || 64,
      urls: msg.emotes || [],
      burst: oneShot ? density : 0,
      rate: oneShot ? 0 : density,
      onDone: oneShot ? function () { sendEnded(id, msg.seq); } : null,
    });
  }

  function mountConfetti(n, msg, id) {
    if (n._confettiStop) n._confettiStop();
    var meta = slots[id] || {};
    var look = msg.look || {};
    var burst = msg.playback !== "loop" && !holdClock(msg);
    var density = look.density || 80;
    n._confettiStop = window.heshConfetti.start({
      host: n,
      w: canvasW || 1920,
      h: canvasH || 1080,
      x: meta.x || 0,
      y: meta.y || 0,
      aim: look.aim == null ? 270 : look.aim,
      spread: look.spread || 50,
      speed: look.speed || 900,
      size: look.size || 10,
      colors: look.colors,
      burst: burst ? density : 0,
      rate: burst ? 0 : density,
      onDone: burst ? function () { sendEnded(id, msg.seq); } : null,
    });
  }

  function mountSmoke(n, msg, id) {
    if (n._smokeStop) n._smokeStop();
    var meta = slots[id] || {};
    var look = msg.look || {};
    var burst = msg.playback !== "loop" && !holdClock(msg);
    var density = look.density || 24;
    n._smokeStop = window.heshSmoke.start({
      host: n,
      w: canvasW || 1920,
      h: canvasH || 1080,
      x: meta.x || 0,
      y: meta.y || 0,
      size: look.size || 100,
      width: look.width == null ? 60 : look.width,
      turbulence: look.turbulence == null ? 30 : look.turbulence,
      lifetime: look.lifetime || 4,
      colors: look.colors,
      burst: burst ? density : 0,
      rate: burst ? 0 : density,
      onDone: burst ? function () { sendEnded(id, msg.seq); } : null,
    });
  }

  function mountHearts(n, msg, id) {
    if (n._heartsStop) n._heartsStop();
    var meta = slots[id] || {};
    var look = msg.look || {};
    var burst = msg.playback !== "loop" && !holdClock(msg);
    var density = look.density || 16;
    n._heartsStop = window.heshHearts.start({
      host: n,
      w: meta.w || 320,
      h: meta.h || 180,
      heartOn: look.heart_on,
      hearts: look.hearts,
      speed: look.speed || 480,
      size: look.size || 64,
      burst: burst ? density : 0,
      rate: burst ? 0 : density,
      onDone: burst ? function () { sendEnded(id, msg.seq); } : null,
    });
  }

  // Opacity or transform on an ancestor blanks video/audio in WebView2/CEF.
  function flatMedia(msg) {
    var kind = msg.media_kind;
    if (kind === "confetti" || kind === "smoke" || kind === "hearts" || kind === "emote" || kind === "wash" || kind === "video" || kind === "audio") return true;
    if (kind !== "group") return false;
    var members = msg.members || [];
    for (var i = 0; i < members.length; i++) {
      var k = members[i].media_kind;
      if (k === "video" || k === "audio") return true;
    }
    return false;
  }

  function clearClock(id) {
    var c = clocks[id];
    if (!c) return;
    if (c.timer) clearInterval(c.timer);
    delete clocks[id];
  }

  // Whole seconds left. Zero duration paints a blank.
  // relayout once per fire or update so ticker/shrink measure the number, not the mark.
  // Later ticks only rewrite ticker copies so the scroll does not restart.
  function paintTimeLeft(root, secs, relayout) {
    if (!root) return;
    var texts = root.querySelectorAll(".banner-text");
    for (var i = 0; i < texts.length; i++) {
      var t = texts[i];
      var raw = t._heshRaw;
      if (raw == null || raw.indexOf(TIME_LEFT) < 0) continue;
      var next = raw.split(TIME_LEFT).join(secs);
      var copies = t.querySelectorAll(".ticker-copy");
      if (copies.length && !relayout) {
        for (var j = 0; j < copies.length; j++) copies[j].innerHTML = next;
        continue;
      }
      t.innerHTML = next;
      if (relayout && window.applyLook && t.closest) {
        var host = t.closest(".popup");
        if (host) window.applyLook(host, t._heshLook || {});
      }
    }
  }

  function armClock(id, ms) {
    clearClock(id);
    var n = nodes[id];
    if (!n) return;
    // Numeric. A string would concatenate onto Date.now() and paint NaN.
    ms = +ms;
    if (!(ms > 0)) {
      paintTimeLeft(n, "", true);
      return;
    }
    var end = Date.now() + ms;
    function tick(relayout) {
      var node = nodes[id];
      var c = clocks[id];
      if (!node || !c) {
        if (!node) clearClock(id);
        return;
      }
      var left = end - Date.now();
      if (left < 0) left = 0;
      paintTimeLeft(node, String(Math.ceil(left / 1000)), relayout);
      // Keep the record so an update at 0 still paints 0, not a blank.
      if (left <= 0 && c.timer) {
        clearInterval(c.timer);
        c.timer = null;
      }
    }
    clocks[id] = { end: end, timer: null };
    tick(true);
    if (clocks[id] && end > Date.now()) clocks[id].timer = setInterval(function () { tick(false); }, 1000);
  }

  function refreshTimeLeft(id) {
    var n = nodes[id];
    if (!n) return;
    var c = clocks[id];
    if (!c) {
      paintTimeLeft(n, "", true);
      return;
    }
    var left = c.end - Date.now();
    if (left < 0) left = 0;
    paintTimeLeft(n, String(Math.ceil(left / 1000)), true);
  }

  function show(msg) {
    var id = msg.id || msg.slot;
    hideGen[id] = (hideGen[id] || 0) + 1;
    var n = nodeFor(id);
    n._seq = msg.seq;
    if (n._confettiStop) {
      n._confettiStop();
      n._confettiStop = null;
    }
    if (n._smokeStop) {
      n._smokeStop();
      n._smokeStop = null;
    }
    if (n._heartsStop) {
      n._heartsStop();
      n._heartsStop = null;
    }
    if (n._emoteStop) {
      n._emoteStop();
      n._emoteStop = null;
    }
    stopThemes(n);
    stopWashes(n);
    stopSpin(n);
    releaseMedia(n);
    n.innerHTML = "";
    n.removeAttribute("data-theme");
    n.removeAttribute("data-wash");
    var kind = msg.media_kind;
    n.setAttribute("data-kind", kind || "");
    n._look = msg.look || (slots[id] && slots[id].look) || {};
    applyMotion(n, n._look, "in");
    if (flatMedia(msg)) {
      n.setAttribute("data-flat", "1");
      n.style.willChange = "";
      n.classList.add("is-on");
      void n.offsetWidth;
    } else {
      n.removeAttribute("data-flat");
    }
    if (kind === "group") {
      var once = 0;
      (msg.members || []).forEach(function (m) {
        if ((m.media_kind === "video" || m.media_kind === "audio") && m.playback !== "loop") once++;
      });
      var left = { n: once };
      (msg.members || []).forEach(function (m) {
        var child = document.createElement("div");
        child.className = "popup member";
        if (m.id) child.setAttribute("data-id", m.id);
        child.setAttribute("data-kind", m.media_kind || "");
        child.style.left = (m.x || 0) + "px";
        child.style.top = (m.y || 0) + "px";
        child.style.width = (m.w || 32) + "px";
        child.style.height = (m.h || 32) + "px";
        child.style.zIndex = String(m.z || 0);
        child.style.opacity = m.media_kind === "video" ? "1" : solid(m.look);
        var ended = null;
        if ((m.media_kind === "video" || m.media_kind === "audio") && m.playback !== "loop" && !holdClock(msg)) {
          ended = function () {
            left.n--;
            if (left.n <= 0) sendEnded(id, msg.seq);
          };
        }
        fillKind(child, m, ended);
        n.appendChild(child);
      });
    } else if (kind === "confetti") {
      mountConfetti(n, msg, id);
    } else if (kind === "smoke") {
      mountSmoke(n, msg, id);
    } else if (kind === "hearts") {
      mountHearts(n, msg, id);
    } else if (kind === "emote") {
      mountEmotes(n, msg, id);
    } else if (kind === "wash") {
      mountWash(n, msg);
    } else {
      var ended = null;
      if ((kind === "video" || kind === "audio") && msg.playback !== "loop" && !holdClock(msg)) {
        ended = function () { sendEnded(id, msg.seq); };
      }
      fillKind(n, msg, ended);
    }
    if (n.getAttribute("data-flat") !== "1" && !n.classList.contains("is-on")) primeWill(n, id);
    else n.style.willChange = "";
    n.classList.add("is-on");
    armClock(id, msg.duration_ms);
  }

  function mediaSrc(msg) {
    return (msg.media_url || "") + (msg.seq != null ? "?s=" + msg.seq : "");
  }

  function patchKind(host, msg, ended) {
    var kind = msg.media_kind;
    if (kind === "text") {
      var theme = msg.theme || "plain";
      var t = host.querySelector(".banner-text");
      if (!t || host.getAttribute("data-theme") !== theme) {
        stopThemes(host);
        releaseMedia(host);
        host.innerHTML = "";
        host.removeAttribute("data-theme");
        fillKind(host, msg, ended);
        return;
      }
      t._heshRaw = msg.text || "";
      t._heshLook = msg.look || {};
      t.innerHTML = t._heshRaw;
      if (window.applyLook) window.applyLook(host, msg.look);
      return;
    }
    if (kind === "image" || kind === "gif") {
      var img = host.querySelector("img");
      var next = mediaSrc(msg);
      if (img) {
        img.style.objectFit = mediaFit(msg.look);
        if (img.getAttribute("src") !== next) img.src = next;
        return;
      }
      releaseMedia(host);
      host.innerHTML = "";
      fillKind(host, msg, ended);
      return;
    }
    if (kind === "spin") {
      var spinURL = msg.media_url || "";
      if (host._spinStop && host._spinURL === spinURL) {
        if (host._spinStop.setLook) host._spinStop.setLook(msg.look);
        if (host._spinStop.setSize) host._spinStop.setSize(msg.w || host.clientWidth, msg.h || host.clientHeight);
        return;
      }
      stopSpin(host);
      host.innerHTML = "";
      startSpin(host, msg, false);
      return;
    }
    if (kind === "video" || kind === "audio") {
      var el = host.querySelector(kind);
      var vol = (msg.volume != null ? msg.volume : 100) / 100;
      var next = mediaSrc(msg);
      var url = msg.media_url || "";
      // Pooled replay keeps the old ?s= seq. Same file stays on this element.
      if (el && (el.getAttribute("src") === next || (url && el._heshURL === url))) {
        el._heshVol = vol;
        el._heshEnded = ended || null;
        el.loop = msg.playback === "loop";
        el.volume = vol;
        if (kind === "video") {
          el.style.opacity = solid(msg.look);
          el.style.objectFit = mediaFit(msg.look);
        }
        return;
      }
      releaseMedia(host);
      host.innerHTML = "";
      fillKind(host, msg, ended);
      return;
    }
    stopThemes(host);
    releaseMedia(host);
    host.innerHTML = "";
    fillKind(host, msg, ended);
  }

  function update(msg) {
    var id = msg.id || msg.slot;
    var n = nodes[id];
    if (!n || !n.classList.contains("is-on")) {
      show(msg);
      return;
    }
    var kind = msg.media_kind;
    n.setAttribute("data-kind", kind || "");
    n.style.setProperty("--op", kind === "video" || kind === "audio" ? "1" : solid(msg.look));
    if (kind === "confetti" || kind === "smoke" || kind === "hearts" || kind === "emote") return;
    if (kind === "wash") {
      n._look = msg.look || {};
      if (n.getAttribute("data-wash") !== (msg.theme || "drift")) {
        stopWashes(n);
        n.innerHTML = "";
        n.removeAttribute("data-wash");
        mountWash(n, msg);
      } else if (window.applyLook) {
        window.applyLook(n, msg.look);
      }
      refreshTimeLeft(id);
      return;
    }
    if (kind === "group") {
      var once = 0;
      (msg.members || []).forEach(function (m) {
        if ((m.media_kind === "video" || m.media_kind === "audio") && m.playback !== "loop") once++;
      });
      var left = { n: once };
      var keep = {};
      (msg.members || []).forEach(function (m) {
        keep[m.id] = true;
        var child = null;
        if (m.id) {
          for (var i = 0; i < n.children.length; i++) {
            if (n.children[i].getAttribute("data-id") === m.id) {
              child = n.children[i];
              break;
            }
          }
        }
        if (!child) {
          child = document.createElement("div");
          child.className = "popup member";
          if (m.id) child.setAttribute("data-id", m.id);
          n.appendChild(child);
        }
        child.setAttribute("data-kind", m.media_kind || "");
        child.style.left = (m.x || 0) + "px";
        child.style.top = (m.y || 0) + "px";
        child.style.width = (m.w || 32) + "px";
        child.style.height = (m.h || 32) + "px";
        child.style.zIndex = String(m.z || 0);
        child.style.opacity = m.media_kind === "video" ? "1" : solid(m.look);
        var ended = null;
        if ((m.media_kind === "video" || m.media_kind === "audio") && m.playback !== "loop" && !holdClock(msg)) {
          ended = function () {
            left.n--;
            if (left.n <= 0) sendEnded(id, msg.seq);
          };
        }
        patchKind(child, m, ended);
      });
      Array.prototype.slice.call(n.children).forEach(function (child) {
        var cid = child.getAttribute("data-id");
        if (cid && keep[cid]) return;
        stopSpin(child);
        releaseMedia(child);
        child.remove();
      });
      refreshTimeLeft(id);
      return;
    }
    var ended = null;
    if ((kind === "video" || kind === "audio") && msg.playback !== "loop" && !holdClock(msg)) {
      ended = function () { sendEnded(id, msg.seq); };
    }
    patchKind(n, msg, ended);
    refreshTimeLeft(id);
  }

  function hide(id, seq) {
    var n = nodes[id];
    if (!n) return;
    if (seq != null && n._seq != null && Number(n._seq) !== Number(seq)) return;
    clearClock(id);
    hideGen[id] = (hideGen[id] || 0) + 1;
    if (n._confettiStop) {
      n._confettiStop();
      n._confettiStop = null;
    }
    if (n._smokeStop) {
      n._smokeStop();
      n._smokeStop = null;
    }
    if (n._heartsStop) {
      n._heartsStop();
      n._heartsStop = null;
    }
    if (n._emoteStop) {
      n._emoteStop();
      n._emoteStop = null;
    }
    stopWashes(n);
    var g = hideGen[id];
    var flat = n.getAttribute("data-flat") === "1";
    var wait = 220;
    if (!flat) {
      var lk = n._look || (slots[id] && slots[id].look) || {};
      applyMotion(n, lk, "out");
      primeWill(n, id);
      var t = lk.motion_ms != null ? lk.motion_ms : 200;
      wait = t + 20;
      if (wait < 20) wait = 20;
    }
    n.classList.remove("is-on");
    n.querySelectorAll("video, audio").forEach(function (el) {
      el.pause();
    });
    setTimeout(function () {
      if (hideGen[id] !== g || n.classList.contains("is-on")) return;
      n.style.willChange = "";
      stopThemes(n);
      stopSpin(n);
      releaseMedia(n);
      n.innerHTML = "";
    }, wait);
  }

  setInterval(function () {
    if (ws && ws.readyState === 1) ws.send(JSON.stringify({ type: "ping" }));
  }, 15000);

  connect();
})();
