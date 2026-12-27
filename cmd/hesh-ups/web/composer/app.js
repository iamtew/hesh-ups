(function () {
  var state = { canvas: { w: 1920, h: 1080 }, slots: [], obs: { connected: false, scenes: [] } };
  var sel = null;
  var selMore = [];

  function selectedIds() {
    var ids = [];
    if (sel && slotById(sel)) ids.push(sel);
    selMore.forEach(function (id) {
      if (id !== sel && slotById(id) && ids.indexOf(id) < 0) ids.push(id);
    });
    return ids;
  }

  function inSel(id) {
    return selectedIds().indexOf(id) >= 0;
  }

  function onlySel(id) {
    var next = id || null;
    if (next !== sel || selMore.length) stopMotionPlay();
    if (next !== sel) cancelColorPop();
    sel = next;
    selMore = [];
  }

  // Ctrl-click adds or removes one slot. A plain click stays one slot.
  function ctrlSelect(id) {
    if (!id || !slotById(id)) return;
    stopMotionPlay();
    cancelColorPop();
    if (id === sel) {
      if (!selMore.length) { sel = null; return; }
      sel = selMore[0];
      selMore = selMore.slice(1);
      return;
    }
    var at = selMore.indexOf(id);
    if (at >= 0) {
      selMore.splice(at, 1);
      return;
    }
    if (sel) selMore.push(sel);
    sel = id;
  }
  var hoverId = "";
  var drag = null;
  var layerDrag = null;
  var layerDragMoved = false;
  var gridReady = false;
  var stage = document.getElementById("stage");
  var stageWrap = document.getElementById("stage-wrap");
  var boxes = document.getElementById("boxes");
  var plotFit = true;
  var plotZoom = 1;
  var plotLeft = 0;
  var plotTop = 0;
  var plotCanvasW = 0;
  var plotCanvasH = 0;
  var spaceHeld = false;
  var plotOver = false;
  var plotPan = null;
  var ZOOM_MIN = 0.05;
  var ZOOM_MAX = 8;
  var ZOOM_STEP = 1.25;
  var PAN_KEEP = 48;
  var grid = document.getElementById("grid");
  var list = document.getElementById("layer-list");
  var inspector = document.getElementById("inspector");
  var hint = document.getElementById("empty-hint");
  var downBanner = document.getElementById("down-banner");
  var textOverlay = document.getElementById("text-overlay");
  var statusTimer = null;
  var undoStep = null;
  var redoStep = null;
  var undoBusy = false;
  var geomBefore = null;
  var geomSel0 = null;
  var nudgeBefore = null;
  var nudgeSel0 = null;
  var DEFAULT_DURATION_MS = 5000;
  var MARKS = ["#ee6b6b", "#e09a4a", "#b4c84a", "#4ec99a", "#5aa8e8", "#7a8cf0", "#b67ae8", "#e87ab0"];

  function markOf(s) {
    var m = String((s && s.look && s.look.mark) || "").toLowerCase();
    if (MARKS.indexOf(m) >= 0) return m;
    var h = 0;
    var id = (s && s.id) || "";
    for (var i = 0; i < id.length; i++) h = (h * 31 + id.charCodeAt(i)) >>> 0;
    return MARKS[h % MARKS.length];
  }

  function nextMark() {
    var counts = {};
    MARKS.forEach(function (c) { counts[c] = 0; });
    (state.slots || []).forEach(function (s) { counts[markOf(s)]++; });
    var best = MARKS[0];
    var n = 1e9;
    MARKS.forEach(function (c) {
      if (counts[c] < n) { n = counts[c]; best = c; }
    });
    return best;
  }

  function icon(name) {
    return '<svg class="icon" aria-hidden="true"><use href="icons.svg#tabler-' + name + '"></use></svg>';
  }

  function esc(s) {
    return String(s == null ? "" : s).replace(/[&<>"']/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
    });
  }

  var THEMES = [{ id: "plain", name: "Plain" }];
  var WASHES = [{ id: "drift", name: "Drift" }];
  var FONTS = [
    { id: "inter", name: "Inter" },
    { id: "oswald", name: "Oswald" },
    { id: "montserrat", name: "Montserrat" },
    { id: "rubik", name: "Rubik" },
    { id: "playfair", name: "Playfair Display" },
    { id: "jetbrains", name: "JetBrains Mono" },
    { id: "outfit", name: "Outfit" },
  ];
  var HEX_RE = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/;
  var iroPicker = null;
  var iroTarget = null;
  var iroSilent = false;
  var iroSnap = null;
  var FIRE_PH = [
    { name: "user", label: "user" },
    { name: "amount", label: "amount" },
    { name: "message", label: "message" },
  ];
  var YT_PH = [
    { name: "title", label: "title" },
    { name: "channel", label: "channel" },
    { name: "playlist_title", label: "playlist title" },
    { name: "ticker", label: "ticker" },
    { name: "list_id", label: "list id" },
    { name: "video_id", label: "video id" },
  ];
  var ytPreview = {};
  var textDraft = "";

  function kindIcon(s) {
    return kindIconName(s.media_kind);
  }

  function kindIconName(kind) {
    if (kind === "group") return "stack-2";
    if (kind === "image") return "photo";
    if (kind === "spin") return "rotate-3d";
    if (kind === "gif") return "gif";
    if (kind === "video") return "movie";
    if (kind === "audio") return "volume";
    if (kind === "confetti") return "confetti";
    if (kind === "smoke") return "cloud-fog";
    if (kind === "hearts") return "heart";
    if (kind === "emote") return "mood-smile";
    if (kind === "wash") return "ripple";
    return "letter-t";
  }

  function emoteLook(lk) {
    lk = lk || {};
    var faces = lk.faces === "one" || lk.faces === "these" ? lk.faces : "all";
    var emotes = (lk.emotes || []).slice();
    if (faces === "all") emotes = [];
    if (faces === "one") emotes = emotes.slice(0, 1);
    return {
      style: lk.style === "burst" ? "burst" : "rain",
      linger: !!lk.linger,
      faces: faces,
      emotes: emotes,
      aim: (lk.aim == null || lk.aim === "") ? 270 : normDeg(lk.aim),
      spread: lk.spread > 0 ? Math.min(180, lk.spread) : 50,
      density: lk.density > 0 ? Math.min(400, lk.density) : 16,
      speed: lk.speed > 0 ? Math.min(3000, Math.max(100, lk.speed)) : 480,
      size: lk.size > 0 ? Math.min(256, Math.max(24, lk.size)) : 64,
    };
  }

  var HEART_ON = ["classic", "round", "slim"];
  var HEART_FILL = { classic: "#ee6b6b", round: "#e87ab0", slim: "#b67ae8" };

  function heartDirOK(s) {
    return s === "up" || s === "down" || s === "left" || s === "right";
  }

  function heartFills(h) {
    var out = [];
    (h.fills || []).forEach(function (c) {
      if (out.length >= 3) return;
      if (lookHexOK(c)) out.push(String(c).toLowerCase());
    });
    return out;
  }

  function oneHeart(h) {
    h = h || {};
    var fills = heartFills(h);
    var fill = lookHexOK(h.fill) ? String(h.fill).toLowerCase() : (fills[0] || "#ee6b6b");
    var out = {
      fill: fill,
      stroke: lookHexOK(h.stroke) ? String(h.stroke).toLowerCase() : "#111111",
      stroke_w: Math.min(20, Math.max(0, +h.stroke_w || 0)),
    };
    if (fills.length >= 2) {
      out.fills = fills;
      out.dir = heartDirOK(h.dir) ? h.dir : "up";
    }
    return out;
  }

  function heartFillList(h) {
    return (h.fills && h.fills.length >= 2) ? h.fills : [h.fill];
  }

  function heartsLook(lk) {
    lk = lk || {};
    var hearts = [];
    var raw = lk.heart_on || [];
    HEART_ON.forEach(function (id) {
      if (raw.indexOf(id) >= 0) hearts.push(oneHeart({ fill: HEART_FILL[id], stroke: "#111111", stroke_w: 0 }));
    });
    (lk.hearts || []).forEach(function (h) {
      if (hearts.length >= 6) return;
      hearts.push(oneHeart(h));
    });
    if (!hearts.length) hearts.push(oneHeart({}));
    return {
      hearts: hearts,
      density: lk.density > 0 ? Math.min(400, lk.density) : 16,
      speed: lk.speed > 0 ? Math.min(3000, Math.max(100, lk.speed)) : 480,
      size: lk.size > 0 ? Math.min(256, Math.max(24, lk.size)) : 64,
    };
  }

  function paintHeartCards() {
    if (!window.heshHearts || !window.heshHearts.paint) return;
    var s = slotById(sel);
    if (!s || s.media_kind !== "hearts") return;
    var lk = document.querySelector("#inspector [data-heart-i]")
      ? heartsLook(lookFromForm(s))
      : heartsLook(s.look);
    lk.hearts.forEach(function (h, i) {
      var prev = document.querySelector('#inspector [data-heart-preview="' + i + '"]');
      if (prev) window.heshHearts.paint(prev, h, lk.size);
    });
  }

  function burstSlot(s) {
    return !!(s && (s.media_kind === "confetti" || s.media_kind === "smoke" || (s.media_kind === "emote" && emoteLook(s.look).style === "burst")));
  }

  function topFx(kind) {
    return kind === "confetti" || kind === "smoke" || kind === "hearts" || kind === "emote" || kind === "wash";
  }

  function fireId(s) {
    return s.parent_id || s.id;
  }

  function absRect(s) {
    if (!s.parent_id) return { x: s.x, y: s.y, w: s.w, h: s.h };
    var p = slotById(s.parent_id);
    if (!p) return { x: s.x, y: s.y, w: s.w, h: s.h };
    return { x: p.x + s.x, y: p.y + s.y, w: s.w, h: s.h };
  }

  // Min size stays 32×32. Position and size may hang off the canvas.
  function clampCanvas(x, y, w, h) {
    w = Math.max(32, w);
    h = Math.max(32, h);
    return { x: x, y: y, w: w, h: h };
  }

  function normDeg(d) {
    d = Number(d) || 0;
    d = d % 360;
    if (d < 0) d += 360;
    return d;
  }

  // 0° is right, clockwise. Omitted aim is 270 (12 o'clock). Other zeros mean unset.
  function confettiLook(lk) {
    lk = lk || {};
    var colors = lk.colors && lk.colors.length ? lk.colors.slice(0, 8) : MARKS.slice();
    return {
      aim: (lk.aim == null || lk.aim === "") ? 270 : normDeg(lk.aim),
      spread: lk.spread > 0 ? Math.min(180, lk.spread) : 50,
      density: lk.density > 0 ? Math.min(400, lk.density) : 80,
      speed: lk.speed > 0 ? Math.min(3000, Math.max(100, lk.speed)) : 900,
      size: lk.size > 0 ? Math.min(32, Math.max(4, lk.size)) : 10,
      colors: colors,
    };
  }

  // Size is hundredths of 1×. Width 0 and turbulence 0 are real. Old streak sizes fall back.
  function smokeLook(lk) {
    lk = lk || {};
    var colors = lk.colors && lk.colors.length ? lk.colors.slice(0, 8) : ["#d8d8d8"];
    if (colors.length === MARKS.length) {
      var marks = true;
      for (var ci = 0; ci < MARKS.length; ci++) {
        if (String(colors[ci] || "").toLowerCase() !== MARKS[ci]) { marks = false; break; }
      }
      if (marks) colors = ["#d8d8d8"];
    }
    var size = lk.size > 0 ? lk.size : 100;
    if (size < 25 || size > 400) size = 100;
    var width = lk.width == null || lk.width === "" ? 60 : +lk.width;
    if (!(width >= 0)) width = 60;
    if (width > 400) width = 400;
    var turb = lk.turbulence == null || lk.turbulence === "" ? 30 : +lk.turbulence;
    if (!(turb >= 0)) turb = 30;
    if (turb > 100) turb = 100;
    var life = lk.lifetime > 0 ? Math.min(60, lk.lifetime) : 4;
    return {
      density: lk.density > 0 ? Math.min(400, lk.density) : 24,
      size: size,
      width: Math.round(width),
      turbulence: Math.round(turb),
      lifetime: life,
      colors: colors,
    };
  }

  function clampPoint(x, y) {
    return { x: x, y: y };
  }

  function wedgePath(spread) {
    var r = 46, cx = 50, cy = 50;
    var a0 = -spread / 2 * Math.PI / 180;
    var a1 = spread / 2 * Math.PI / 180;
    var x0 = cx + Math.cos(a0) * r, y0 = cy + Math.sin(a0) * r;
    var x1 = cx + Math.cos(a1) * r, y1 = cy + Math.sin(a1) * r;
    return "M " + cx + " " + cy + " L " + x0.toFixed(2) + " " + y0.toFixed(2) +
      " A " + r + " " + r + " 0 0 1 " + x1.toFixed(2) + " " + y1.toFixed(2) + " Z";
  }

  function edgeXY(spread, sign) {
    var rad = sign * spread / 2 * Math.PI / 180;
    return { x: 50 + Math.cos(rad) * 46, y: 50 + Math.sin(rad) * 46 };
  }

  // Spawn width is Width × Size. Floor 32 px so Width 0 still has a mark to grab.
  function smokeSpotD(s) {
    var lk = smokeLook(s.look);
    return Math.max(32, lk.width * lk.size / 100);
  }

  function spotNode(s) {
    var d = smokeSpotD(s);
    var wrap = document.createElement("div");
    wrap.className = "cannon spot";
    wrap.style.width = "calc(" + d + " * 100cqw / var(--canvas-w))";
    wrap.style.height = "calc(" + d + " * 100cqh / var(--canvas-h))";
    wrap.style.left = "calc(" + (-d / 2) + " * 100cqw / var(--canvas-w))";
    wrap.style.top = "calc(" + (-d / 2) + " * 100cqh / var(--canvas-h))";
    wrap.innerHTML =
      '<svg viewBox="0 0 100 100">' +
      '<path class="spot-ring" data-handle="move" d="M 4 50 A 46 46 0 0 1 96 50 Z"/>' +
      '<circle class="cone-dot" data-handle="move" cx="50" cy="50" r="5"/>' +
      "</svg>";
    return wrap;
  }

  function cannonNode(s) {
    if (s.media_kind === "smoke") return spotNode(s);
    var lk = s.media_kind === "emote" ? emoteLook(s.look) : confettiLook(s.look);
    var a = edgeXY(lk.spread, -1);
    var b = edgeXY(lk.spread, 1);
    var wrap = document.createElement("div");
    wrap.className = "cannon";
    wrap.innerHTML =
      '<svg viewBox="0 0 100 100">' +
      '<g class="cone-rot" transform="rotate(' + lk.aim + ' 50 50)">' +
      '<path class="cone-wedge" data-handle="aim" d="' + wedgePath(lk.spread) + '"/>' +
      '<line class="cone-axis" data-handle="aim" x1="36" y1="50" x2="96" y2="50"/>' +
      '<circle class="cone-knob" data-handle="edge-a" cx="' + a.x.toFixed(2) + '" cy="' + a.y.toFixed(2) + '" r="5"/>' +
      '<circle class="cone-knob" data-handle="edge-b" cx="' + b.x.toFixed(2) + '" cy="' + b.y.toFixed(2) + '" r="5"/>' +
      "</g>" +
      '<circle class="cone-dot" data-handle="move" cx="50" cy="50" r="5"/>' +
      "</svg>";
    return wrap;
  }

  var confettiRun = {};

  function fxLayer() {
    var layer = document.getElementById("fx-layer");
    if (layer) return layer;
    layer = document.createElement("div");
    layer.id = "fx-layer";
    boxes.parentNode.insertBefore(layer, boxes);
    return layer;
  }

  function stopConfettiPreview(id) {
    var run = confettiRun[id];
    if (!run) return;
    run.stop();
    delete confettiRun[id];
  }

  function wedgeFromFixed(fixed, pointer) {
    var cw = normDeg(pointer - fixed);
    var spread, aim;
    if (cw <= 180) {
      spread = cw;
      aim = normDeg(fixed + cw / 2);
    } else {
      spread = 360 - cw;
      aim = normDeg(pointer + spread / 2);
    }
    spread = Math.round(spread);
    if (spread < 1) spread = 1;
    if (spread > 180) spread = 180;
    return { aim: Math.round(normDeg(aim)), spread: spread };
  }

  function startConfettiPreview(s) {
    if (!s || s.media_kind !== "confetti" || !window.heshConfetti) return;
    stopConfettiPreview(s.id);
    var lk = confettiLook(s.look);
    var burst = s.playback !== "loop" && !(s.duration_ms > 0);
    var stop = window.heshConfetti.start({
      host: fxLayer(),
      w: state.canvas.w,
      h: state.canvas.h,
      x: s.x,
      y: s.y,
      aim: lk.aim,
      spread: lk.spread,
      speed: lk.speed,
      size: lk.size,
      colors: lk.colors,
      burst: burst ? lk.density : 0,
      rate: burst ? 0 : lk.density,
      onDone: function () { delete confettiRun[s.id]; },
    });
    confettiRun[s.id] = { stop: stop, hold: !burst };
    if (!burst && s.duration_ms > 0) {
      setTimeout(function () {
        if (confettiRun[s.id] && confettiRun[s.id].stop === stop) stopConfettiPreview(s.id);
      }, s.duration_ms);
    }
  }

  var smokeRun = {};

  function stopSmokePreview(id) {
    var run = smokeRun[id];
    if (!run) return;
    run.stop();
    delete smokeRun[id];
  }

  // Trash, undo, and a kind change drop the slot. The cloud sits on the fx layer, not the box.
  function stopOrphanSmoke() {
    Object.keys(smokeRun).forEach(function (id) {
      var sl = slotById(id);
      if (!sl || sl.media_kind !== "smoke") stopSmokePreview(id);
    });
  }

  function startSmokePreview(s) {
    if (!s || s.media_kind !== "smoke" || !window.heshSmoke) return;
    stopSmokePreview(s.id);
    var lk = smokeLook(s.look);
    var burst = s.playback !== "loop" && !(s.duration_ms > 0);
    var stop = window.heshSmoke.start({
      host: fxLayer(),
      w: state.canvas.w,
      h: state.canvas.h,
      x: s.x,
      y: s.y,
      size: lk.size,
      width: lk.width,
      turbulence: lk.turbulence,
      lifetime: lk.lifetime,
      colors: lk.colors,
      burst: burst ? lk.density : 0,
      rate: burst ? 0 : lk.density,
      onDone: function () { delete smokeRun[s.id]; },
    });
    smokeRun[s.id] = { stop: stop, hold: !burst };
    if (!burst && s.duration_ms > 0) {
      setTimeout(function () {
        if (smokeRun[s.id] && smokeRun[s.id].stop === stop) stopSmokePreview(s.id);
      }, s.duration_ms);
    }
  }

  var heartsRun = {};
  var heartOpen = {};

  // Fold state is keyed by index. A delete has to slide the ones after it down.
  function shiftHeartOpen(id, dropAt) {
    var prefix = id + ":";
    var next = {};
    Object.keys(heartOpen).forEach(function (key) {
      if (key.indexOf(prefix) !== 0) return;
      var i = +key.slice(prefix.length);
      if (i === dropAt || !(i >= 0)) return;
      var dest = i > dropAt ? i - 1 : i;
      if (heartOpen[key] === false) next[prefix + dest] = false;
    });
    Object.keys(heartOpen).forEach(function (key) {
      if (key.indexOf(prefix) === 0) delete heartOpen[key];
    });
    Object.keys(next).forEach(function (key) { heartOpen[key] = next[key]; });
  }

  function stopHeartsPreview(id) {
    var run = heartsRun[id];
    if (!run) return;
    run.stop();
    delete heartsRun[id];
  }

  // Trash, undo, and a kind change drop the slot. The host sits on the fx layer, not the box.
  function stopOrphanHearts() {
    Object.keys(heartsRun).forEach(function (id) {
      var sl = slotById(id);
      if (!sl || sl.media_kind !== "hearts") stopHeartsPreview(id);
    });
  }

  function placeHeartsHost(s) {
    var run = heartsRun[s.id];
    if (!run || !run.host) return;
    var layer = document.getElementById("fx-layer");
    if (!layer) return;
    var z = layer.clientWidth / (state.canvas.w || 1);
    if (!(z > 0)) z = 1;
    run.host.style.zoom = String(z);
    run.host.style.left = (s.x * z) + "px";
    run.host.style.top = (s.y * z) + "px";
    run.host.style.width = (s.w || 1) + "px";
    run.host.style.height = (s.h || 1) + "px";
    run.host.style.zIndex = String(s.z || 0);
  }

  function startHeartsPreview(s) {
    if (!s || s.media_kind !== "hearts" || !window.heshHearts) return;
    stopHeartsPreview(s.id);
    var lk = heartsLook(s.look);
    var burst = s.playback !== "loop" && !(s.duration_ms > 0);
    var layer = fxLayer();
    var host = document.createElement("div");
    host.style.position = "absolute";
    host.style.overflow = "hidden";
    host.style.pointerEvents = "none";
    layer.appendChild(host);
    var stopFx = window.heshHearts.start({
      host: host,
      w: s.w || 1,
      h: s.h || 1,
      hearts: lk.hearts,
      speed: lk.speed,
      size: lk.size,
      burst: burst ? lk.density : 0,
      rate: burst ? 0 : lk.density,
      onDone: function () {
        if (host.parentNode) host.parentNode.removeChild(host);
        delete heartsRun[s.id];
      },
    });
    function stop() {
      stopFx();
      if (host.parentNode) host.parentNode.removeChild(host);
    }
    heartsRun[s.id] = { stop: stop, host: host };
    placeHeartsHost(s);
  }

  var emoteRun = {};

  function stopEmotePreview(id) {
    var run = emoteRun[id];
    if (!run) return;
    run.stop();
    delete emoteRun[id];
  }

  function selectedEmoteRefs() {
    var refs = [];
    document.querySelectorAll("#emote-pick [data-emote]").forEach(function (btn) {
      if (!btn.classList.contains("off")) refs.push(btn.getAttribute("data-emote"));
    });
    return refs;
  }

  function emotePreviewURLs(look, rows) {
    var ek = emoteLook(look);
    var on = (rows || []).filter(function (e) { return e.enabled && e.url; });
    if (ek.faces === "all") return on.map(function (e) { return e.url; });
    var want = {};
    ek.emotes.forEach(function (ref) { want[ref] = true; });
    return on.filter(function (e) { return want[e.set + "/" + e.code]; }).map(function (e) { return e.url; });
  }

  function paintEmotePick(s) {
    var box = document.getElementById("emote-pick");
    if (!box) return;
    var ek = emoteLook(s.look);
    if (ek.faces === "all") {
      box.innerHTML = '<p class="muted">All on. Turn emotes off in Settings.</p>';
      return;
    }
    fetch("/api/emotes").then(function (r) { return r.json(); }).then(function (body) {
      var host = document.getElementById("emote-pick");
      if (!host || inspector.dataset.slot !== s.id) return;
      var on = (body.emotes || []).filter(function (e) { return e.enabled; });
      if (!on.length) {
        host.innerHTML = '<p class="muted">Sync emotes in Settings.</p>';
        return;
      }
      host.innerHTML = "";
      on.forEach(function (row) {
        var ref = row.set + "/" + row.code;
        var picked = ek.emotes.indexOf(ref) >= 0;
        var btn = document.createElement("button");
        btn.type = "button";
        btn.className = "emote-tile" + (picked ? "" : " off");
        btn.setAttribute("data-emote", ref);
        var img = document.createElement("img");
        img.src = row.url;
        img.alt = "";
        btn.appendChild(img);
        var name = document.createElement("span");
        name.textContent = row.code;
        btn.appendChild(name);
        host.appendChild(btn);
      });
    }).catch(function () {});
  }

  function startEmotePreview(s) {
    if (!s || s.media_kind !== "emote" || !window.heshEmotes) return;
    stopEmotePreview(s.id);
    fetch("/api/emotes").then(function (r) { return r.json(); }).then(function (body) {
      if (!slotById(s.id)) return;
      var urls = emotePreviewURLs(s.look, body.emotes || []);
      if (!urls.length) return;
      var layer = fxLayer();
      var ek = emoteLook(s.look);
      var burstStyle = ek.style === "burst";
      var z = layer.clientWidth / (state.canvas.w || 1);
      var host = document.createElement("div");
      host.style.position = "absolute";
      host.style.overflow = burstStyle ? "visible" : "hidden";
      host.style.pointerEvents = "none";
      host.style.zoom = isFinite(z) && z > 0 ? String(z) : "1";
      if (burstStyle) {
        host.style.left = "0";
        host.style.top = "0";
        host.style.width = state.canvas.w + "px";
        host.style.height = state.canvas.h + "px";
      } else {
        host.style.left = s.x + "px";
        host.style.top = s.y + "px";
        host.style.width = (s.w || 1) + "px";
        host.style.height = (s.h || 1) + "px";
      }
      layer.appendChild(host);
      var oneShot = s.playback !== "loop" && !(s.duration_ms > 0) && !ek.linger;
      var stop = window.heshEmotes.start({
        host: host,
        own: true,
        w: burstStyle ? state.canvas.w : (s.w || 1),
        h: burstStyle ? state.canvas.h : (s.h || 1),
        x: s.x,
        y: s.y,
        style: ek.style,
        linger: ek.linger,
        aim: ek.aim,
        spread: ek.spread,
        speed: ek.speed,
        size: ek.size,
        urls: urls,
        burst: oneShot ? ek.density : 0,
        rate: oneShot ? 0 : ek.density,
        onDone: function () { delete emoteRun[s.id]; },
      });
      emoteRun[s.id] = { stop: stop };
      if (!oneShot && !ek.linger && s.duration_ms > 0) {
        setTimeout(function () {
          if (emoteRun[s.id] && emoteRun[s.id].stop === stop) stopEmotePreview(s.id);
        }, s.duration_ms);
      }
      if (ek.linger && s.duration_ms > 0) {
        setTimeout(function () {
          if (emoteRun[s.id] && emoteRun[s.id].stop === stop) stopEmotePreview(s.id);
        }, s.duration_ms);
      }
    }).catch(function () {});
  }

  // Group box is the union of its members. Empty group keeps its box.
  // Shifts member x,y so the union's top-left is 0,0. Returns slots that changed.
  function refitGroup(id) {
    var g = slotById(id);
    if (!g || g.media_kind !== "group" || isLocked(g)) return [];
    var kids = membersOf(id);
    if (!kids.length) return [];
    if (kids.some(isLocked)) {
      // A locked member keeps its x,y, so the group origin stays too.
      var farX = 1, farY = 1;
      kids.forEach(function (c) {
        var rx = Math.round(c.x + c.w), ry = Math.round(c.y + c.h);
        if (rx > farX) farX = rx;
        if (ry > farY) farY = ry;
      });
      if (g.w === farX && g.h === farY) return [];
      g.w = farX;
      g.h = farY;
      return [g];
    }
    var minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    kids.forEach(function (c) {
      var ax = g.x + c.x, ay = g.y + c.y;
      if (ax < minX) minX = ax;
      if (ay < minY) minY = ay;
      if (ax + c.w > maxX) maxX = ax + c.w;
      if (ay + c.h > maxY) maxY = ay + c.h;
    });
    minX = Math.round(minX);
    minY = Math.round(minY);
    var nw = Math.max(1, Math.round(maxX - minX));
    var nh = Math.max(1, Math.round(maxY - minY));
    var changed = [];
    kids.forEach(function (c) {
      var rx = Math.round(g.x + c.x - minX);
      var ry = Math.round(g.y + c.y - minY);
      if (c.x !== rx || c.y !== ry) {
        c.x = rx;
        c.y = ry;
        changed.push(c);
      }
    });
    if (g.x !== minX || g.y !== minY || g.w !== nw || g.h !== nh) {
      g.x = minX;
      g.y = minY;
      g.w = nw;
      g.h = nh;
      changed.push(g);
    }
    return changed;
  }

  function placeGroup(id) {
    var g = slotById(id);
    if (!g) return;
    var el = boxes.querySelector('.box[data-id="' + id + '"]');
    if (!el) return;
    placeBox(el, g);
    fitFill(el, g);
    membersOf(id).forEach(function (c) {
      var cel = el.querySelector(':scope > .box[data-id="' + c.id + '"]');
      if (!cel) return;
      placeBox(cel, c);
      fitFill(cel, c);
    });
  }

  // Skip one load-triggered heal while the fitted boxes are still being PUT.
  var healSkip = false;
  function healGroups() {
    if (drag || healSkip) return [];
    var batch = [];
    (state.slots || []).forEach(function (s) {
      if (s.media_kind !== "group") return;
      refitGroup(s.id).forEach(function (sl) {
        if (batch.indexOf(sl) < 0) batch.push(sl);
      });
    });
    return batch;
  }
  function saveHealed(batch) {
    healSkip = true;
    putChain(batch).then(function () { healSkip = false; }, function () { healSkip = false; });
  }

  function themeFx() {
    return (window.SeshThemes && window.SeshThemes.effects) || {};
  }

  function stopThemes(root) {
    var fx = themeFx();
    root.querySelectorAll(".theme-panel").forEach(function (p) {
      Object.keys(fx).forEach(function (id) {
        if (fx[id] && fx[id].stop) fx[id].stop(p);
      });
    });
  }

  function washFx() {
    return (window.SeshWashes && window.SeshWashes.effects) || {};
  }

  function stopWashes(root) {
    var fx = washFx();
    root.querySelectorAll(".wash-panel").forEach(function (p) {
      Object.keys(fx).forEach(function (id) {
        if (fx[id] && fx[id].stop) fx[id].stop(p);
      });
    });
  }

  function stopSpin(el) {
    if (!el || !el._spinStop) return;
    el._spinStop();
    el._spinStop = null;
    el._spinURL = "";
  }

  function resetSpinTree(s) {
    if (!s) return;
    function one(slot) {
      var box = boxes.querySelector('.box[data-id="' + slot.id + '"]');
      if (box && box._spinStop && box._spinStop.resetPose) box._spinStop.resetPose();
    }
    one(s);
    if (s.media_kind === "group") membersOf(s.id).forEach(one);
  }

  function startSpin(el, s, reset) {
    if (!el || !s || !s.media_path || !window.heshSpin) return;
    var fill = el.querySelector(":scope > .box-fill") || el;
    var url = "/media/" + s.media_path;
    if (el._spinStop && el._spinURL === url) {
      if (reset && el._spinStop.resetPose) el._spinStop.resetPose();
      if (el._spinStop.setLook) el._spinStop.setLook(s.look);
      if (el._spinStop.setSize) el._spinStop.setSize(s.w, s.h);
      return;
    }
    stopSpin(el);
    el._spinURL = url;
    el._spinStop = window.heshSpin.start({
      host: fill,
      url: url,
      w: s.w,
      h: s.h,
      look: s.look,
      key: s.id,
      reset: !!reset,
    });
  }

  function startWash(popup) {
    var id = popup.getAttribute("data-wash");
    var panel = popup.querySelector(".wash-panel");
    var fx = washFx();
    if (!panel || !id || !fx[id] || !fx[id].start) return;
    fx[id].start(panel);
  }

  function origin() {
    return location.origin;
  }

  function setStatus(msg) {
    var el = document.getElementById("bar-status");
    el.textContent = msg || "";
    if (statusTimer) clearTimeout(statusTimer);
    if (msg) {
      statusTimer = setTimeout(function () { el.textContent = ""; }, 4000);
    }
  }

  function fail(msg) {
    if (window.heshFail) window.heshFail(msg);
    else setStatus(msg);
  }

  function linksOf(s) {
    if (!s) return null;
    var top = slotById(fireId(s)) || s;
    return top.links || null;
  }

  function copyText(text) {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      return navigator.clipboard.writeText(text).catch(function () {
        return copyFallback(text);
      });
    }
    return copyFallback(text);
  }

  function copyFallback(text) {
    return new Promise(function (resolve, reject) {
      var ta = document.createElement("textarea");
      ta.value = text;
      ta.style.position = "fixed";
      ta.style.left = "-9999px";
      document.body.appendChild(ta);
      ta.select();
      try {
        if (!document.execCommand("copy")) throw new Error("copy");
        resolve();
      } catch (err) {
        reject(err);
      }
      document.body.removeChild(ta);
    });
  }

  function errMsg(r) {
    return r.json().then(function (e) {
      return (e && e.message) || r.statusText || "failed";
    }).catch(function () { return r.statusText || "failed"; });
  }

  function setObsPill(st) {
    if (window.heshPaintObs) window.heshPaintObs(st);
  }

  function applyGridFlags(flags, snap) {
    var g = flags || "";
    document.getElementById("grid-thirds").checked = g.indexOf("thirds") >= 0;
    document.getElementById("grid-fifths").checked = g.indexOf("fifths") >= 0;
    document.getElementById("grid-center").checked = g.indexOf("center") >= 0;
    document.getElementById("grid-safe").checked = g.indexOf("safe") >= 0;
    document.getElementById("snap").checked = snap === "1";
    gridReady = true;
  }

  function pointerToCanvas(ev) {
    var r = stage.getBoundingClientRect();
    if (r.width <= 0 || r.height <= 0) return { x: 0, y: 0 };
    return {
      x: ((ev.clientX - r.left) / r.width) * state.canvas.w,
      y: ((ev.clientY - r.top) / r.height) * state.canvas.h,
    };
  }

  function canvasPerCss() {
    var r = stage.getBoundingClientRect();
    return {
      x: r.width > 0 ? state.canvas.w / r.width : 1,
      y: r.height > 0 ? state.canvas.h / r.height : 1,
    };
  }

  // Fit is the canvas letterboxed in the pane. 100% is one canvas pixel per CSS pixel.
  function fitZoom() {
    var ww = stageWrap.clientWidth;
    var hh = stageWrap.clientHeight;
    var cw = state.canvas.w || 1;
    var ch = state.canvas.h || 1;
    if (ww <= 0 || hh <= 0) return 1;
    var z = Math.min(ww / cw, hh / ch) * 0.9;
    if (!isFinite(z) || z <= 0) z = 1;
    return z;
  }

  function clampPan(sw, sh, ww, hh) {
    plotLeft = Math.min(ww - PAN_KEEP, Math.max(PAN_KEEP - sw, plotLeft));
    plotTop = Math.min(hh - PAN_KEEP, Math.max(PAN_KEEP - sh, plotTop));
  }

  function paintPlotBar() {
    var size = document.getElementById("plot-size");
    if (size) size.textContent = state.canvas.w + "×" + state.canvas.h;
    var pct = document.getElementById("plot-zoom");
    if (pct) pct.textContent = Math.round(plotZoom * 100) + "%";
    var zout = document.getElementById("zoom-out");
    var zin = document.getElementById("zoom-in");
    if (zout) zout.disabled = plotZoom <= ZOOM_MIN + 1e-6;
    if (zin) zin.disabled = plotZoom >= ZOOM_MAX - 1e-6;
  }

  function paintPlotCursor() {
    stageWrap.classList.toggle("space-pan", spaceHeld && plotOver && !plotPan);
    stageWrap.classList.toggle("panning", !!plotPan);
  }

  function paintPlotPtr(ev) {
    var el = document.getElementById("plot-ptr");
    if (!el) return;
    if (!ev) {
      el.textContent = "";
      return;
    }
    var p = pointerToCanvas(ev);
    el.textContent = Math.round(p.x) + ", " + Math.round(p.y);
  }

  // Size #stage from the zoom. Pan by offset. No transform or zoom on #stage.
  function layoutPlot() {
    if (!stageWrap) return;
    if (plotFit) plotZoom = fitZoom();
    else {
      if (plotZoom < ZOOM_MIN) plotZoom = ZOOM_MIN;
      if (plotZoom > ZOOM_MAX) plotZoom = ZOOM_MAX;
    }
    var sw = Math.max(1, Math.round(state.canvas.w * plotZoom));
    var sh = Math.max(1, Math.round(state.canvas.h * plotZoom));
    stage.style.width = sw + "px";
    stage.style.height = sh + "px";
    var ww = stageWrap.clientWidth;
    var hh = stageWrap.clientHeight;
    if (plotFit) {
      plotLeft = (ww - sw) / 2;
      plotTop = (hh - sh) / 2;
    } else {
      clampPan(sw, sh, ww, hh);
    }
    stage.style.left = Math.round(plotLeft) + "px";
    stage.style.top = Math.round(plotTop) + "px";
    stageWrap.classList.toggle("is-fit", plotFit);
    paintPlotBar();
    fitFills();
  }

  function zoomAt(next, clientX, clientY) {
    if (next < ZOOM_MIN) next = ZOOM_MIN;
    if (next > ZOOM_MAX) next = ZOOM_MAX;
    if (!isFinite(next) || next <= 0) return;
    var wrap = stageWrap.getBoundingClientRect();
    var r = stage.getBoundingClientRect();
    var cw = state.canvas.w || 1;
    var ch = state.canvas.h || 1;
    var cx = r.width > 0 ? ((clientX - r.left) / r.width) * cw : 0;
    var cy = r.height > 0 ? ((clientY - r.top) / r.height) * ch : 0;
    plotFit = false;
    plotZoom = next;
    var sw = Math.max(1, Math.round(cw * plotZoom));
    var sh = Math.max(1, Math.round(ch * plotZoom));
    plotLeft = clientX - wrap.left - (cx / cw) * sw;
    plotTop = clientY - wrap.top - (cy / ch) * sh;
    layoutPlot();
    if (plotPan) {
      plotPan.x = clientX;
      plotPan.y = clientY;
      plotPan.left = plotLeft;
      plotPan.top = plotTop;
    }
  }

  function stepZoom(dir, clientX, clientY) {
    zoomAt(plotZoom * (dir > 0 ? ZOOM_STEP : 1 / ZOOM_STEP), clientX, clientY);
  }

  function plotCenter() {
    var wrap = stageWrap.getBoundingClientRect();
    return { x: wrap.left + wrap.width / 2, y: wrap.top + wrap.height / 2 };
  }

  function cw(dx, dy, deg) {
    var rad = deg * Math.PI / 180;
    return { x: dx * Math.cos(rad) - dy * Math.sin(rad), y: dx * Math.sin(rad) + dy * Math.cos(rad) };
  }

  function boxHandleAt(s, x, y) {
    if (!s || s.media_kind === "group" || burstSlot(s)) return "";
    var r = absRect(s);
    var sc = canvasPerCss();
    var hx = 4 * sc.x, hy = 4 * sc.y;
    var hs = [
      ["nw", r.x, r.y], ["n", r.x + r.w / 2, r.y], ["ne", r.x + r.w, r.y],
      ["w", r.x, r.y + r.h / 2], ["e", r.x + r.w, r.y + r.h / 2],
      ["sw", r.x, r.y + r.h], ["s", r.x + r.w / 2, r.y + r.h], ["se", r.x + r.w, r.y + r.h],
    ];
    for (var i = 0; i < hs.length; i++) {
      if (Math.abs(x - hs[i][1]) <= hx && Math.abs(y - hs[i][2]) <= hy) return hs[i][0];
    }
    return "";
  }

  // Cannon chrome is 144 canvas px / viewBox 100. Hit the dot, knobs, axis, and wedge.
  // Smoke is the upper half-disk. Diameter follows Width × Size, at least 32 px.
  // A small pad around the origin keeps the dot easy to grab from below.
  function burstHandleAt(s, x, y) {
    if (!burstSlot(s)) return "";
    if (s.media_kind === "smoke") {
      var sw = smokeSpotD(s);
      var dx = x - s.x, dy = y - s.y;
      var r2 = (sw / 2) * (sw / 2);
      if (dx * dx + dy * dy <= 8 * 8) return "move";
      return y <= s.y && dx * dx + dy * dy <= r2 ? "move" : "";
    }
    var k = 100 / 144;
    var sx = (x - s.x) * k + 50;
    var sy = (y - s.y) * k + 50;
    var lk = s.media_kind === "emote" ? emoteLook(s.look) : confettiLook(s.look);
    function near(ax, ay, rad) {
      var dx = sx - ax, dy = sy - ay;
      return dx * dx + dy * dy <= rad * rad;
    }
    if (s.id === sel) {
      var ea = edgeXY(lk.spread, -1);
      var eb = edgeXY(lk.spread, 1);
      var pa = cw(ea.x - 50, ea.y - 50, lk.aim);
      var pb = cw(eb.x - 50, eb.y - 50, lk.aim);
      if (near(50 + pa.x, 50 + pa.y, 5)) return "edge-a";
      if (near(50 + pb.x, 50 + pb.y, 5)) return "edge-b";
    }
    if (near(50, 50, 5)) return "move";
    var loc = cw(sx - 50, sy - 50, -lk.aim);
    if (loc.x >= -14 && loc.x <= 46 && Math.abs(loc.y) <= 1.5) return "aim";
    var dist = Math.sqrt(loc.x * loc.x + loc.y * loc.y);
    if (dist <= 46) {
      var ang = Math.atan2(loc.y, loc.x) * 180 / Math.PI;
      var half = (lk.spread || 50) / 2;
      if (ang >= -half && ang <= half) return "aim";
    }
    return "";
  }

  // The name is painted above the box and may hang outside the stage. It takes
  // the pointer so the event still reaches #boxes; the rect below is the hit.
  function nameHit(s, x, y) {
    if (!s || !inSel(s.id)) return false;
    var el = boxes.querySelector('.box[data-id="' + s.id + '"] > .chrome-name');
    if (!el) return false;
    var nr = el.getBoundingClientRect();
    var sr = stage.getBoundingClientRect();
    if (sr.width <= 0 || sr.height <= 0 || nr.width <= 0 || nr.height <= 0) return false;
    var nx = ((nr.left - sr.left) / sr.width) * state.canvas.w;
    var ny = ((nr.top - sr.top) / sr.height) * state.canvas.h;
    var nw = (nr.width / sr.width) * state.canvas.w;
    var nh = (nr.height / sr.height) * state.canvas.h;
    return x >= nx && y >= ny && x <= nx + nw && y <= ny + nh;
  }

  function handleOn(s, x, y) {
    if (burstSlot(s)) {
      var burst = burstHandleAt(s, x, y);
      if (burst) return burst;
      if (nameHit(s, x, y)) return "move";
      return "";
    }
    if (!s || s.id !== sel) return "";
    var edge = boxHandleAt(s, x, y);
    if (edge) return edge;
    if (nameHit(s, x, y)) return "move";
    return "";
  }

  function slotHits(s, x, y) {
    if (!s || !stageShown(s)) return false;
    if (nameHit(s, x, y)) return true;
    if (burstSlot(s)) return burstHandleAt(s, x, y) !== "";
    var r = absRect(s);
    return x >= r.x && y >= r.y && x <= r.x + r.w && y <= r.y + r.h;
  }

  function frontSlotAt(x, y) {
    var found = null;
    state.slots.filter(function (s) { return !s.parent_id; }).sort(function (a, b) { return b.z - a.z; }).some(function (s) {
      if (!stageShown(s)) return false;
      if (s.media_kind === "group") {
        if (membersOf(s.id).some(function (c) {
          if (!stageShown(c) || !slotHits(c, x, y)) return false;
          found = c;
          return true;
        })) return true;
      }
      if (!slotHits(s, x, y)) return false;
      found = s;
      return true;
    });
    return found;
  }

  // Teal outline on the box a still click would select. Not the selection, not a save.
  // The ring sits on the stage so a covered slot still shows when its layer row is hovered.
  function setHover(id) {
    if (drag && drag.armed) id = "";
    if (layerDrag && layerDrag.on) id = "";
    if (id === sel) id = "";
    var s = id ? slotById(id) : null;
    if (!s || !stageShown(s)) id = "";
    if (hoverId === id) return;
    hoverId = id;
    paintHover();
  }

  function hoverFromPointer(ev) {
    if (drag && drag.armed) {
      setHover("");
      return;
    }
    var hp = pointerToCanvas(ev);
    var hit = frontSlotAt(hp.x, hp.y);
    setHover(hit ? hit.id : "");
  }

  function paintHover() {
    boxes.querySelectorAll(".box.hover").forEach(function (el) { el.classList.remove("hover"); });
    var ring = document.getElementById("hover-ring");
    var s = hoverId ? slotById(hoverId) : null;
    if (!s || s.id === sel || !stageShown(s)) {
      if (ring) ring.hidden = true;
      return;
    }
    if (burstSlot(s)) {
      if (ring) ring.hidden = true;
      var el = boxes.querySelector('.box[data-id="' + s.id + '"]');
      if (el) el.classList.add("hover");
      return;
    }
    if (!ring) return;
    var r = absRect(s);
    var cw = state.canvas.w || 1;
    var ch = state.canvas.h || 1;
    ring.hidden = false;
    ring.style.left = (r.x / cw * 100) + "%";
    ring.style.top = (r.y / ch * 100) + "%";
    ring.style.width = (r.w / cw * 100) + "%";
    ring.style.height = (r.h / ch * 100) + "%";
  }

  function slotById(id) {
    return state.slots.filter(function (s) { return s.id === id; })[0];
  }

  // Fire id. Lowercase, runs outside a-z0-9 become one dash. Same rule as slotSlug in slots.go.
  function slotSlug(label) {
    return String(label || "").toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "");
  }

  // Unique label for a new top-level slot. Bag is adjective × noun; when that
  // is used up, the same shape plus a number. Skip a name whose slug is already an id.
  function freshSlotLabel() {
    var adjs = ["soggy", "feral", "haunted", "crispy", "nervous", "majestic", "expired", "luminous", "suspicious", "damp", "heroic", "sleepy", "shiny", "polite", "wobbly", "urgent", "velvet", "cosmic", "grumpy", "buttery", "tiny", "loud", "fancy", "lost"];
    var nouns = ["pigeon", "toaster", "goblin", "potato", "sock", "waffle", "badger", "lantern", "comet", "accordion", "muffin", "raccoon", "cactus", "kettle", "penguin", "nugget", "trombone", "pickle", "otter", "beacon", "dumpling", "maraca", "turnip", "yodel"];
    function cap(w) { return w.charAt(0).toUpperCase() + w.slice(1); }
    var used = {};
    var taken = { stop_all: 1 };
    state.slots.forEach(function (s) {
      if (s.label) used[String(s.label).toLowerCase()] = 1;
      if (s.id) taken[s.id] = 1;
    });
    function freeName(name) {
      var slug = slotSlug(name);
      return slug && !used[name.toLowerCase()] && !taken[slug];
    }
    var free = [];
    adjs.forEach(function (a) {
      nouns.forEach(function (n) {
        var name = cap(a) + " " + cap(n);
        if (freeName(name)) free.push(name);
      });
    });
    if (free.length) return free[Math.floor(Math.random() * free.length)];
    var base = cap(adjs[Math.floor(Math.random() * adjs.length)]) + " " + cap(nouns[Math.floor(Math.random() * nouns.length)]);
    var n = 2;
    while (!freeName(base + " " + n)) n++;
    return base + " " + n;
  }

  function stateURL() {
    var id = (state.overlay && state.overlay.id) || "";
    try {
      if (!id) id = sessionStorage.getItem("hesh-ups-overlay") || "";
    } catch (e) { /* private mode */ }
    return "/api/state?overlay=" + encodeURIComponent(id);
  }

  function load() {
    return fetch(stateURL()).then(function (r) {
      if (!r.ok) throw new Error("down");
      downBanner.hidden = true;
      return r.json();
    }).then(function (s) {
      (s.slots || []).forEach(function (sl) {
        sl.enabled = sl.enabled !== false && sl.enabled !== 0 && sl.enabled !== "0";
        sl.locked = sl.locked === true || sl.locked === 1 || sl.locked === "1";
      });
      var prevCol = state.collection && state.collection.id;
      var nextCol = s.collection && s.collection.id;
      var switched = prevCol && nextCol && prevCol !== nextCol;
      var draft = null;
      if (!switched && !textOverlay.hidden) {
        var src = document.getElementById("text-source");
        if (src) draft = src.value;
      }
      if (switched) {
        textOverlay.hidden = true;
        if (sel && !(s.slots || []).some(function (sl) { return sl.id === sel; })) onlySel(null);
        forgetHistory();
      }
      state = s;
      stopOrphanSmoke();
      stopOrphanHearts();
      if (s.overlay && s.overlay.id) {
        try { sessionStorage.setItem("hesh-ups-overlay", s.overlay.id); } catch (e) { /* private mode */ }
      }
      if (draft != null && sel) {
        var sl = slotById(sel);
        if (sl) sl.text_template = draft;
      }
      var healed = healGroups();
      render();
      if (healed.length) saveHealed(healed);
    }).catch(function () {
      downBanner.hidden = false;
    });
  }

  function collectionQuery() {
    if (!state.collection || !state.collection.id) return "";
    return "?collection=" + encodeURIComponent(state.collection.id);
  }

  function overlayQuery() {
    var q = [];
    if (state.collection && state.collection.id) q.push("collection=" + encodeURIComponent(state.collection.id));
    if (state.overlay && state.overlay.id) q.push("overlay=" + encodeURIComponent(state.overlay.id));
    return q.length ? "?" + q.join("&") : "";
  }

  function putSlot(slot) {
    if (state.collection && state.collection.id) slot.collection_id = state.collection.id;
    if (state.overlay && state.overlay.id) slot.overlay_id = state.overlay.id;
    return fetch("/api/slots/" + encodeURIComponent(slot.id), {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(slot),
    }).then(function (r) {
      return r.json().then(function (body) {
        if (!r.ok) {
          var msg = (body && body.message) || "Save failed";
          fail(msg);
          var err = new Error(msg);
          err.save = true;
          throw err;
        }
        return body;
      });
    });
  }

  // Geometry and eye saves share a queue with label renames. A rename deletes the
  // old id; a save that is already in flight must not create that id again.
  var writes = Promise.resolve();
  function afterWrites(fn) {
    var job = writes.then(fn, fn);
    writes = job.then(function () {}, function () {});
    return job;
  }

  function saveSlot(slot) {
    var snap = {};
    Object.keys(slot).forEach(function (k) { snap[k] = slot[k]; });
    return afterWrites(function () {
      var cur = slotById(snap.id);
      if (!cur) {
        cur = slotById(sel);
        if (!cur) return;
        cur.x = snap.x;
        cur.y = snap.y;
        cur.w = snap.w;
        cur.h = snap.h;
        cur.z = snap.z;
        cur.enabled = snap.enabled;
        return putSlot(cur).then(load);
      }
      return putSlot(snap).then(load);
    });
  }

  function fileKind(kind) {
    return kind === "image" || kind === "gif" || kind === "video" || kind === "audio" || kind === "spin";
  }

  function needsFile(s) {
    return !!(s && fileKind(s.media_kind) && !s.media_path);
  }

  function addParent() {
    var cur = slotById(sel);
    if (cur && cur.media_kind === "group") return cur;
    if (cur && cur.parent_id) return slotById(cur.parent_id);
    return null;
  }

  function fileDurationKind(kind) {
    return kind === "video" || kind === "audio" || kind === "gif";
  }

  function skipGifBlocks(b, i) {
    while (i < b.length) {
      var n = b[i++];
      if (!n) return i;
      i += n;
      if (i > b.length) return -1;
    }
    return -1;
  }

  // One cycle in ms. A frame delay of 0 or 1 (hundredths of a second) counts as 10, matching the browsers that play the overlay.
  function gifLengthMs(buf) {
    var b = new Uint8Array(buf);
    if (b.length < 13 || b[0] !== 0x47 || b[1] !== 0x49 || b[2] !== 0x46) return null;
    var i = 13;
    if (b[10] & 0x80) i += 3 * (1 << ((b[10] & 7) + 1));
    var total = 0;
    var frames = 0;
    while (i < b.length) {
      var c = b[i++];
      if (c === 0x3B) break;
      if (c === 0x21) {
        if (i >= b.length) return null;
        var label = b[i++];
        if (label === 0xF9 && i + 3 < b.length && b[i] >= 4) {
          var delay = b[i + 2] | (b[i + 3] << 8);
          if (delay < 2) delay = 10;
          total += delay * 10;
          frames++;
        }
        i = skipGifBlocks(b, i);
        if (i < 0) return null;
        continue;
      }
      if (c === 0x2C) {
        if (i + 9 > b.length) return null;
        i += 8;
        if (b[i++] & 0x80) i += 3 * (1 << ((b[i - 1] & 7) + 1));
        if (i >= b.length) return null;
        i++;
        i = skipGifBlocks(b, i);
        if (i < 0) return null;
        continue;
      }
      return null;
    }
    return frames ? total : null;
  }

  // File length in ms. Video and audio round up. Null when there is no finite duration.
  function mediaDurationMs(kind, path) {
    if (!path || !fileDurationKind(kind)) return Promise.resolve(null);
    if (kind === "gif") {
      return fetch("/media/" + path).then(function (r) {
        if (!r.ok) throw new Error("media");
        return r.arrayBuffer();
      }).then(gifLengthMs).catch(function () { return null; });
    }
    return new Promise(function (resolve) {
      var el = document.createElement(kind === "video" ? "video" : "audio");
      el.preload = "metadata";
      function done(ms) {
        el.removeAttribute("src");
        el.onloadedmetadata = null;
        el.onerror = null;
        resolve(ms);
      }
      el.onloadedmetadata = function () {
        var ms = Math.ceil(el.duration * 1000);
        done(isFinite(ms) && ms > 0 ? ms : null);
      };
      el.onerror = function () { done(null); };
      el.src = "/media/" + path;
    });
  }

  function assignMedia(s, path, kind) {
    if (s.media_kind === "spin") {
      if (kind !== "image") {
        fail("Wrong file");
        return Promise.resolve();
      }
      s.media_path = path;
      return saveSlot(s);
    }
    s.media_path = path;
    s.media_kind = kind;
    if (s.parent_id || !fileDurationKind(kind)) return saveSlot(s);
    return mediaDurationMs(kind, path).then(function (ms) {
      if (ms != null) s.duration_ms = ms;
      return saveSlot(s);
    });
  }

  function fileAccept(kind) {
    if (kind === "image" || kind === "spin") return ".png,.jpg,.jpeg,.webp";
    if (kind === "gif") return ".gif";
    if (kind === "video") return ".mp4,.webm";
    if (kind === "audio") return ".mp3,.wav,.ogg";
    return "";
  }

  function dtHasFiles(e) {
    var t = e.dataTransfer;
    if (!t || !t.types) return false;
    return [].indexOf.call(t.types, "Files") >= 0;
  }

  function fileDropZone(e) {
    var el = e.target;
    return el && el.closest ? el.closest(".file-drop") : null;
  }

  function clearFileDropOver() {
    inspector.querySelectorAll(".file-drop.over").forEach(function (el) {
      el.classList.remove("over");
    });
  }

  function uploadPickedFile(file) {
    if (!file) return;
    var fd = new FormData();
    fd.append("file", file);
    fetch("/api/media", { method: "POST", body: fd }).then(function (r) {
      if (!r.ok) return errMsg(r).then(fail);
      return r.json().then(function (m) {
        if (!m.path) {
          fail("Upload failed");
          return;
        }
        var s = slotById(sel);
        if (!s) return;
        return assignMedia(s, m.path, m.kind);
      });
    }).catch(function () { fail("Upload failed"); });
  }

  function pictureExt(file) {
    var t = (file && file.type) || "";
    if (t === "image/png") return ".png";
    if (t === "image/jpeg" || t === "image/jpg") return ".jpg";
    if (t === "image/webp") return ".webp";
    if (t === "image/gif") return ".gif";
    var n = String((file && file.name) || "").toLowerCase();
    if (/\.png$/.test(n)) return ".png";
    if (/\.jpe?g$/.test(n)) return ".jpg";
    if (/\.webp$/.test(n)) return ".webp";
    if (/\.gif$/.test(n)) return ".gif";
    return "";
  }

  function isClipAV(file) {
    var t = (file && file.type) || "";
    if (t.indexOf("video/") === 0 || t.indexOf("audio/") === 0) return true;
    return /\.(mp4|webm|mp3|wav|ogg)$/.test(String((file && file.name) || "").toLowerCase());
  }

  // A picture only. Video, audio, a URL, or text is not a picture.
  function clipboardPicture(cd) {
    if (!cd) return null;
    // A copied link often carries a thumbnail. That is a URL, not a picture to store.
    var types = cd.types;
    if (types && [].indexOf.call(types, "text/uri-list") >= 0) return null;
    if (cd.items) {
      for (var u = 0; u < cd.items.length; u++) {
        if (cd.items[u].type === "text/uri-list") return null;
      }
    }
    function pick(list) {
      for (var k = 0; k < list.length; k++) if (isClipAV(list[k])) return "av";
      for (var n = 0; n < list.length; n++) if (pictureExt(list[n])) return list[n];
      return null;
    }
    var list = [];
    if (cd.files) {
      for (var i = 0; i < cd.files.length; i++) list.push(cd.files[i]);
    }
    var found = pick(list);
    if (found === "av") return null;
    if (found) return found;
    // files can be a dummy entry while the picture sits on items.
    if (cd.items) {
      for (var j = 0; j < cd.items.length; j++) {
        var it = cd.items[j];
        if (it.kind !== "file") continue;
        var got = it.getAsFile();
        if (got) list.push(got);
      }
    }
    found = pick(list);
    if (found === "av" || !found) return null;
    return found;
  }

  // Server keeps the basename and the extension. A clipboard name is often "blob" or has a space.
  function pasteUploadName(file) {
    var ext = pictureExt(file);
    if (!ext) return "paste.png";
    var base = String(file.name || "").replace(/^.*[\\/]/, "");
    var lower = base.toLowerCase();
    var known = lower.endsWith(ext) || (ext === ".jpg" && lower.endsWith(".jpeg"));
    if (known && /^[A-Za-z0-9._-]+$/.test(base)) return base;
    return "paste" + ext;
  }

  // One paste at a time. The target is the selection at Ctrl+V, not whatever is selected when the upload returns.
  var pasteQueue = Promise.resolve();

  function dropFresh(id) {
    return fetch("/api/slots/" + encodeURIComponent(id) + overlayQuery(), { method: "DELETE" }).then(function () {
      return load();
    }, function () {}).catch(function () {});
  }

  // Paste. One image or gif keeps the file. Any other selection adds an image slot first.
  function pastePicture(file) {
    if (!file) return;
    var s = slotById(sel);
    var target = selectedIds().length < 2 && s && (s.media_kind === "image" || s.media_kind === "gif" || s.media_kind === "spin") ? s.id : "";
    var nest = target ? null : addParent();
    var run = pasteQueue.then(function () {
      var ready = target ? Promise.resolve(target) : addSlot("image", nest);
      return ready.then(function (id) {
        if (!id) return;
        var cur = slotById(id);
        if (!cur || !(cur.media_kind === "image" || cur.media_kind === "gif" || cur.media_kind === "spin")) {
          if (!target) return dropFresh(id);
          return;
        }
        var fd = new FormData();
        fd.append("file", file, pasteUploadName(file));
        return fetch("/api/media", { method: "POST", body: fd }).then(function (r) {
          if (!r.ok) return errMsg(r).then(function (msg) {
            fail(msg);
            if (!target) return dropFresh(id);
          });
          return r.json().then(function (m) {
            var slot = slotById(id);
            if (!m.path || !slot || !(slot.media_kind === "image" || slot.media_kind === "gif" || slot.media_kind === "spin")) {
              fail("Upload failed");
              if (!target) return dropFresh(id);
              return;
            }
            return assignMedia(slot, m.path, m.kind).catch(function () {
              if (!target) return dropFresh(id);
            });
          });
        }).catch(function () {
          fail("Upload failed");
          if (!target) return dropFresh(id);
        });
      });
    }).catch(function () { fail("Upload failed"); });
    pasteQueue = run.then(function () {}, function () {});
  }

  function resetLookKnobs(s) {
    var look = s.look || {};
    look.font = "inter";
    look.font_size = 24;
    look.font_weight = 600;
    look.fill = "#ffffff";
    look.stroke = "#111111";
    look.stroke_w = 3;
    look.shadow = "#111111";
    look.shadow_w = 0;
    look.align = "center";
    look.v_align = "middle";
    look.fit = "shrink";
    s.look = look;
    return saveSlot(s);
  }

  function resetColor(s) {
    var look = s.look || {};
    delete look.mark;
    s.look = look;
    return saveSlot(s);
  }

  function resetThemeColor(s, key) {
    var look = s.look || {};
    delete look[key];
    s.look = look;
    return saveSlot(s);
  }

  function resetConfetti(s) {
    var look = s.look || {};
    look.aim = 270;
    look.spread = 50;
    look.density = 80;
    look.speed = 900;
    look.size = 10;
    look.colors = MARKS.slice();
    s.look = look;
    s.playback = "once";
    return saveSlot(s);
  }

  function resetSmoke(s) {
    var look = s.look || {};
    look.density = 24;
    look.size = 100;
    look.width = 60;
    look.turbulence = 30;
    look.lifetime = 4;
    look.colors = ["#d8d8d8"];
    delete look.aim;
    delete look.spread;
    delete look.speed;
    s.look = look;
    s.playback = "once";
    return saveSlot(s);
  }

  function resetEmote(s) {
    var look = s.look || {};
    look.style = "rain";
    look.faces = "all";
    look.linger = false;
    look.emotes = [];
    look.aim = 270;
    look.spread = 50;
    look.density = 16;
    look.speed = 480;
    look.size = 64;
    s.look = look;
    s.playback = "once";
    return saveSlot(s);
  }

  function resetHearts(s) {
    var look = s.look || {};
    look.hearts = [{ fill: "#ee6b6b", stroke: "#111111", stroke_w: 0 }];
    delete look.heart_on;
    look.density = 16;
    look.speed = 480;
    look.size = 64;
    s.look = look;
    s.playback = "once";
    return saveSlot(s);
  }

  function resetMotion(s) {
    var look = s.look || {};
    look.motion = "fade";
    look.motion_out = "fade";
    look.motion_ms = 200;
    look.motion_from = "bottom";
    look.motion_to = "bottom";
    s.look = look;
    var timed = !s.parent_id && fileDurationKind(s.media_kind) && s.media_path;
    if (!timed) {
      s.duration_ms = DEFAULT_DURATION_MS;
      return saveSlot(s);
    }
    return mediaDurationMs(s.media_kind, s.media_path).then(function (ms) {
      if (ms == null) fail("Could not read duration");
      else s.duration_ms = ms;
      return saveSlot(s);
    });
  }

  // Shown default for one inspector slider. Kind picks density, size, and speed.
  function sliderDefault(id, s) {
    var kind = s && s.media_kind;
    if (id === "f-opacity" || id === "f-vol") return 100;
    if (id === "f-font-size") return 24;
    if (id === "f-stroke-w") return 3;
    if (id === "f-shadow-w") return 0;
    if (id === "f-motion-ms") return 200;
    if (id === "f-spread") return 50;
    if (id === "f-aim") return 270;
    if (id === "f-width") return 60;
    if (id === "f-turbulence") return 30;
    if (id === "f-lifetime") return 4;
    if (/^f-heart-\d+-sw$/.test(id)) return 0;
    if (id === "f-density") {
      if (kind === "smoke") return 24;
      if (kind === "hearts" || kind === "emote") return 16;
      return 80;
    }
    if (id === "f-speed") {
      if (kind === "hearts" || kind === "emote") return 480;
      return 900;
    }
    if (id === "f-size") {
      if (kind === "smoke") return "1.00";
      if (kind === "hearts" || kind === "emote") return 64;
      return 10;
    }
    if (id === "f-thickness") return 18;
    if (id === "f-spin-speed") return 70;
    return null;
  }

  function persist(old, body) {
    var from = old.id;
    if (body.id !== from) forgetHistory();
    return afterWrites(function () {
      return putSlot(body).then(function () {
        if (body.id === from) return;
        // Delete of a group removes its members. Point them at the new id first.
        var kids = state.slots.filter(function (c) { return c.parent_id === from; });
        var chain = Promise.resolve();
        kids.forEach(function (c) {
          chain = chain.then(function () {
            var copy = {};
            Object.keys(c).forEach(function (k) { copy[k] = c[k]; });
            copy.parent_id = body.id;
            return putSlot(copy);
          });
        });
        return chain.then(function () {
          return fetch("/api/slots/" + encodeURIComponent(from) + collectionQuery(), { method: "DELETE" });
        });
      }).then(function () {
        if (!sel || sel === from || sel === body.id) onlySel(body.id);
        if (!body.parent_id) return load();
        var live = slotById(body.id);
        if (live) {
          live.x = body.x;
          live.y = body.y;
          live.w = body.w;
          live.h = body.h;
        }
        refitGroup(body.parent_id);
        var rest = [];
        var g = slotById(body.parent_id);
        if (g) rest.push(g);
        membersOf(body.parent_id).forEach(function (c) {
          if (c.id !== body.id) rest.push(c);
        });
        if (live && (live.x !== body.x || live.y !== body.y || live.w !== body.w || live.h !== body.h)) {
          var again = {};
          Object.keys(body).forEach(function (k) { again[k] = body[k]; });
          again.x = live.x;
          again.y = live.y;
          again.w = live.w;
          again.h = live.h;
          rest.unshift(again);
        }
        var chain = Promise.resolve();
        rest.forEach(function (sl) {
          chain = chain.then(function () { return putSlot(sl); });
        });
        return chain.then(load);
      });
    });
  }

  function paintGrid() {
    var w = state.canvas.w, h = state.canvas.h;
    grid.setAttribute("viewBox", "0 0 " + w + " " + h);
    var lines = [];
    var flags = (document.getElementById("grid-thirds").checked ? "thirds," : "") +
      (document.getElementById("grid-fifths").checked ? "fifths," : "") +
      (document.getElementById("grid-center").checked ? "center," : "") +
      (document.getElementById("grid-safe").checked ? "safe" : "");
    function line(x1, y1, x2, y2) {
      lines.push('<line x1="' + x1 + '" y1="' + y1 + '" x2="' + x2 + '" y2="' + y2 + '" stroke="rgba(0,128,128,0.45)" stroke-width="2"/>');
    }
    function splits(n) {
      for (var i = 1; i < n; i++) {
        line((i * w) / n, 0, (i * w) / n, h);
        line(0, (i * h) / n, w, (i * h) / n);
      }
    }
    if (flags.indexOf("thirds") >= 0) splits(3);
    if (flags.indexOf("fifths") >= 0) splits(5);
    if (flags.indexOf("center") >= 0) {
      line(w / 2, 0, w / 2, h); line(0, h / 2, w, h / 2);
    }
    if (flags.indexOf("safe") >= 0) {
      var m = Math.round(h * 0.05);
      lines.push('<rect x="' + m + '" y="' + m + '" width="' + (w - 2 * m) + '" height="' + (h - 2 * m) + '" fill="none" stroke="rgba(0,128,128,0.45)"/>');
    }
    grid.innerHTML = lines.join("");
  }

  function axisGuides(horizontal, skipId) {
    var w = state.canvas.w, h = state.canvas.h;
    var g = horizontal ? [0, w, w / 2] : [0, h, h / 2];
    function splits(n) {
      var span = horizontal ? w : h;
      for (var i = 1; i < n; i++) g.push((i * span) / n);
    }
    if (document.getElementById("grid-thirds").checked) splits(3);
    if (document.getElementById("grid-fifths").checked) splits(5);
    if (document.getElementById("grid-safe").checked) {
      var m = Math.round(h * 0.05);
      if (horizontal) g.push(m, w - m);
      else g.push(m, h - m);
    }
    state.slots.forEach(function (s) {
      if (s.id === sel || (skipId && s.id === skipId)) return;
      var r = absRect(s);
      if (horizontal) g.push(r.x, r.x + r.w, r.x + r.w / 2);
      else g.push(r.y, r.y + r.h, r.y + r.h / 2);
    });
    return g;
  }

  // points: {p, rate}. rate is how far that point moves per 1px of the returned shift.
  // Closest point within 12px wins. A fixed anchor means the center's rate is 1/2.
  function snapDelta(points, guides) {
    if (!document.getElementById("snap").checked) return 0;
    var best = 0, d = 12;
    points.forEach(function (pt) {
      guides.forEach(function (g) {
        var dist = Math.abs(pt.p - g);
        if (dist < d) { d = dist; best = (g - pt.p) / pt.rate; }
      });
    });
    return best;
  }

  function isOn(s) {
    return !!s && s.enabled !== false && s.enabled !== 0 && s.enabled !== "0";
  }

  function isLocked(s) {
    return !!(s && s.locked);
  }

  function stageShown(s) {
    if (!isOn(s)) return false;
    if (s.parent_id) return isOn(slotById(s.parent_id));
    return true;
  }

  function toggleEye(s) {
    if (!s) return;
    s.enabled = !isOn(s);
    render();
    saveSlot(s).catch(function () { load(); });
  }

  function toggleLock(s) {
    if (!s) return;
    s.locked = !s.locked;
    render();
    saveSlot(s).catch(function () { load(); });
  }

  function membersOf(id) {
    return state.slots.filter(function (c) { return c.parent_id === id; }).sort(function (a, b) { return b.z - a.z; });
  }

  // Banner: blank Duration and the slot does not end on its own. Matches waitEnded.
  function staysUntilStop(s) {
    if (!s) return false;
    if (s.duration_ms != null && s.duration_ms > 0) return false;
    var kind = s.media_kind;
    var loop = s.playback === "loop";
    if (kind === "video" || kind === "audio" || kind === "confetti" || kind === "smoke" || kind === "hearts") return loop;
    if (kind === "emote") return emoteLook(s.look).linger || loop;
    if (kind === "group") {
      var hasOnce = false, hasLoop = false;
      membersOf(s.id).forEach(function (c) {
        if (c.media_kind !== "video" && c.media_kind !== "audio") return;
        if (c.playback === "loop") hasLoop = true;
        else hasOnce = true;
      });
      return !(hasOnce && !hasLoop);
    }
    return true;
  }

  function layerQuery() {
    var el = document.getElementById("layer-find");
    return el ? el.value.trim().toLowerCase() : "";
  }

  function layerHit(s, q) {
    return String(s.label || "").toLowerCase().indexOf(q) >= 0 || String(s.id || "").toLowerCase().indexOf(q) >= 0;
  }

  // A group stays when a member matches, so that row is still reachable.
  // The row being renamed stays too, or F2 on a hidden selection has nothing to edit.
  function layerListed(s, q) {
    if (!q || layerHit(s, q)) return true;
    if (rename && rename.id === s.id) return true;
    var renaming = rename && slotById(rename.id);
    if (renaming && renaming.parent_id === s.id) return true;
    return s.media_kind === "group" && membersOf(s.id).some(function (c) { return layerHit(c, q); });
  }

  function applyLayerFind() {
    var q = layerQuery();
    var tops = list.querySelectorAll(":scope > li");
    for (var i = 0; i < tops.length; i++) {
      var li = tops[i];
      var s = slotById(li.dataset.id);
      li.hidden = !(!q || !s || layerListed(s, q));
      var kids = li.querySelectorAll(":scope > ul.members > li");
      for (var k = 0; k < kids.length; k++) {
        var c = slotById(kids[k].dataset.id);
        kids[k].hidden = !!(q && c && !layerHit(c, q) && !(rename && rename.id === c.id));
      }
    }
  }

  function placeBox(el, s) {
    if (burstSlot(s) && !s.parent_id) {
      el.style.left = (s.x / state.canvas.w * 100) + "%";
      el.style.top = (s.y / state.canvas.h * 100) + "%";
      el.style.width = "0";
      el.style.height = "0";
      el.style.zIndex = String(s.z || 0);
      return;
    }
    if (s.parent_id) {
      var p = slotById(s.parent_id);
      var pw = (p && p.w) || 1;
      var ph = (p && p.h) || 1;
      el.style.left = (s.x / pw * 100) + "%";
      el.style.top = (s.y / ph * 100) + "%";
      el.style.width = (s.w / pw * 100) + "%";
      el.style.height = (s.h / ph * 100) + "%";
      el.style.zIndex = String(s.z || 0);
      return;
    }
    el.style.left = (s.x / state.canvas.w * 100) + "%";
    el.style.top = (s.y / state.canvas.h * 100) + "%";
    el.style.width = (s.w / state.canvas.w * 100) + "%";
    el.style.height = (s.h / state.canvas.h * 100) + "%";
    el.style.zIndex = String(s.z || 0);
    if (s.media_kind === "hearts") placeHeartsHost(s);
  }

  function previewText(tmpl) {
    var filled = String(tmpl || "").replace(/\{([A-Za-z_][A-Za-z0-9_]*)\}/g, function (_, name) {
      if (ytPreview[name]) return ytPreview[name];
      if (name === "user") return "Ada";
      return name;
    });
    return esc(filled);
  }

  function phToken(name) {
    return "{" + name + "}";
  }

  function fillChipList(el, list) {
    el.innerHTML = "";
    list.forEach(function (p) {
      var b = document.createElement("button");
      b.type = "button";
      b.dataset.ph = p.name;
      b.innerHTML = '<span class="ph-name">' + esc(p.label) + '</span><span class="ph-token">' + esc(phToken(p.name)) + "</span>";
      el.appendChild(b);
    });
  }

  function syncTextSourceToForm() {
    var src = document.getElementById("text-source");
    var ft = document.getElementById("f-text");
    if (src && ft) ft.value = src.value;
    var s = slotById(sel);
    if (s && src) s.text_template = src.value;
  }

  function paintTextPreview() {
    var host = document.getElementById("text-preview");
    if (!host) return;
    stopThemes(host);
    host.innerHTML = "";
    var s = slotById(sel);
    var src = document.getElementById("text-source");
    var tmpl = src ? src.value : (s && s.text_template) || "";
    var theme = val("f-theme", (s && s.theme) || "plain");
    var look = s && inspector.querySelector(".swatch") ? lookFromForm(s) : (s && s.look) || {};
    var w = s ? Math.max(32, s.w) : 320;
    var h = s ? Math.max(32, s.h) : 180;
    var popup = document.createElement("div");
    popup.className = "popup";
    popup.setAttribute("data-theme", theme);
    popup.style.width = w + "px";
    popup.style.height = h + "px";
    var wrap = document.createElement("div");
    wrap.className = "banner-content" + (theme === "plain" ? "" : " theme-panel");
    wrap.style.width = "100%";
    wrap.style.height = "100%";
    var t = document.createElement("div");
    t.className = "banner-text";
    t.innerHTML = previewText(tmpl);
    wrap.appendChild(t);
    popup.appendChild(wrap);
    host.appendChild(popup);
    if (window.applyLook) window.applyLook(popup, look);
    var fx = themeFx();
    if (theme !== "plain" && fx[theme] && fx[theme].start) fx[theme].start(wrap);
    var box = host.getBoundingClientRect();
    var scale = Math.min(box.width / w, box.height / h, 1);
    if (!isFinite(scale) || scale <= 0) scale = 1;
    popup.style.transformOrigin = "center center";
    popup.style.transform = "scale(" + scale + ")";
  }

  var TIME_LEFT = "[[time left]]";

  function insertTextAtCaret(tok) {
    var src = document.getElementById("text-source");
    if (!src) return;
    src.focus();
    var ok = false;
    try { ok = document.execCommand("insertText", false, tok); } catch (e) { ok = false; }
    if (!ok) {
      var start = src.selectionStart || 0;
      var end = src.selectionEnd || 0;
      src.value = src.value.slice(0, start) + tok + src.value.slice(end);
      var pos = start + tok.length;
      src.setSelectionRange(pos, pos);
    }
    syncTextSourceToForm();
    applyInspectorPreview();
    paintTextPreview();
  }

  function insertPlaceholder(name) {
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(name)) return;
    insertTextAtCaret(phToken(name));
  }

  function addTimeLeftChip(el) {
    var b = document.createElement("button");
    b.type = "button";
    b.dataset.mark = TIME_LEFT;
    b.innerHTML = '<span class="ph-name">Time left</span><span class="ph-token">' + esc(TIME_LEFT) + "</span>";
    el.appendChild(b);
  }

  function hideTextEditor() {
    stopThemes(document.getElementById("text-preview"));
    textOverlay.hidden = true;
    ytPreview = {};
  }

  function loadYouTubePreview() {
    ytPreview = {};
    var url = String(val("f-youtube", "") || "").trim();
    if (!url) {
      paintTextPreview();
      return;
    }
    fetch("/api/youtube?url=" + encodeURIComponent(url)).then(function (r) {
      if (!r.ok) return {};
      return r.json();
    }).then(function (v) {
      if (textOverlay.hidden) return;
      ytPreview = v && typeof v === "object" ? v : {};
      paintTextPreview();
    }).catch(function () {
      if (!textOverlay.hidden) paintTextPreview();
    });
  }

  function openTextEditor() {
    if (!textOverlay.hidden) return;
    var ft = document.getElementById("f-text");
    if (!ft) return;
    closeFontPop();
    cancelColorPop();
    var fileMenu = document.getElementById("file-menu");
    if (fileMenu) fileMenu.hidden = true;
    textDraft = ft.value;
    document.getElementById("text-source").value = ft.value;
    textOverlay.hidden = false;
    loadYouTubePreview();
    setTimeout(function () {
      var src = document.getElementById("text-source");
      if (src) src.focus();
    }, 0);
  }

  function cancelTextEditor() {
    if (textOverlay.hidden) return;
    var src = document.getElementById("text-source");
    if (src) src.value = textDraft;
    var ft = document.getElementById("f-text");
    if (ft) ft.value = textDraft;
    var s = slotById(sel);
    if (s) s.text_template = textDraft;
    hideTextEditor();
    applyInspectorPreview();
  }

  function saveTextEditor() {
    if (textOverlay.hidden) return;
    syncTextSourceToForm();
    var src = document.getElementById("text-source");
    if (src) textDraft = src.value;
    hideTextEditor();
    applyInspectorPreview();
    var s = slotById(sel);
    if (!s) return;
    withForm(s, function (body) { return persist(s, body); }).catch(function () {});
  }

  function slotLive(s) {
    if (!s) return false;
    if (s.visible) return true;
    var p = s.parent_id ? slotById(s.parent_id) : null;
    return !!(p && p.visible);
  }

  function slotPreview(s) {
    if (!s || !sel) return false;
    if (s.id === sel) return true;
    return !!(s.parent_id && s.parent_id === sel);
  }

  function slotFilled(s) {
    return slotLive(s) || slotPreview(s);
  }

  function paintSlot(s) {
    if (!s) return;
    var el = boxes.querySelector('.box[data-id="' + s.id + '"]');
    if (el) fillBox(el, s);
    var li = list.querySelector('li[data-id="' + s.id + '"]');
    if (li) li.classList.toggle("live", slotLive(s));
  }

  function paintSlotTree(s) {
    paintSlot(s);
    if (s && s.media_kind === "group") membersOf(s.id).forEach(paintSlot);
  }

  // Overlay lays out in canvas pixels then zooms. Plot boxes are % of the
  // letterboxed stage, so the fill is canvas-sized and zoomed to the box.
  function fitFill(el, s) {
    var fill = el.querySelector(":scope > .box-fill");
    if (!fill || !s) return;
    var w = s.w || 1;
    var z = el.clientWidth / w;
    fill.style.width = s.w + "px";
    fill.style.height = s.h + "px";
    fill.style.zoom = isFinite(z) && z > 0 ? String(z) : "1";
  }

  function fitFills() {
    boxes.querySelectorAll(".box").forEach(function (el) {
      fitFill(el, slotById(el.dataset.id));
    });
    state.slots.forEach(function (s) {
      if (s.media_kind === "hearts") placeHeartsHost(s);
    });
  }

  function fillBox(el, s) {
    stopThemes(el);
    stopWashes(el);
    var keepSpin = s.media_kind === "spin" && s.media_path && el._spinStop && el._spinURL === "/media/" + s.media_path;
    var parent = s.parent_id ? slotById(s.parent_id) : null;
    var live = slotLive(s);
    var host = !!(sel && slotById(sel) && slotById(sel).parent_id === s.id);
    var filled = slotFilled(s);
    el.className = "box popup"
      + (inSel(s.id) ? " sel" : "")
      + (burstSlot(s) && s.id === hoverId && !inSel(s.id) ? " hover" : "")
      + (live ? " live" : "")
      + (filled ? " filled" : " plot")
      + (s.media_kind === "group" ? " group" : "")
      + (burstSlot(s) ? " cannon" : "")
      + (parent ? " child" : "")
      + (host ? " host" : "");
    el.style.setProperty("--mark", markOf(s));
    el.removeAttribute("data-theme");
    el.removeAttribute("data-wash");
    el.querySelectorAll(":scope > .box-fill, :scope > .chrome-tag, :scope > .chrome-name, :scope > .cannon").forEach(function (n) {
      if (keepSpin && n.classList.contains("box-fill")) return;
      n.remove();
    });
    if (!keepSpin) stopSpin(el);
    var before = el.querySelector(".handle");
    function add(node) {
      if (before) el.insertBefore(node, before);
      else el.appendChild(node);
    }
    if (filled && (s.media_kind === "image" || s.media_kind === "gif" || (s.media_kind === "video" && s.media_path) || s.media_kind === "text" || s.media_kind === "wash" || (s.media_kind === "spin" && s.media_path))) {
      var fill = keepSpin ? el.querySelector(":scope > .box-fill") : document.createElement("div");
      if (!fill) fill = document.createElement("div");
      fill.className = "box-fill";
      fill.style.width = s.w + "px";
      fill.style.height = s.h + "px";
      if (s.media_kind === "spin") {
        if (!keepSpin) add(fill);
        startSpin(el, s, slotLive(s) && el.getAttribute("data-spin-live") !== "1");
        if (slotLive(s)) el.setAttribute("data-spin-live", "1");
        else el.removeAttribute("data-spin-live");
      } else if (s.media_kind === "image" || s.media_kind === "gif") {
        var img = document.createElement("img");
        img.src = "/media/" + s.media_path;
        img.style.objectFit = (s.look && s.look.media_fit === "cover") ? "cover" : "contain";
        fill.appendChild(img);
      } else if (s.media_kind === "video" && s.media_path) {
        var v = document.createElement("video");
        v.muted = true;
        v.autoplay = true;
        v.src = "/media/" + s.media_path;
        v.style.objectFit = (s.look && s.look.media_fit === "cover") ? "cover" : "contain";
        if (s.playback === "loop") v.loop = true;
        fill.appendChild(v);
      } else if (s.media_kind === "text") {
        var theme = s.theme || "plain";
        el.setAttribute("data-theme", theme);
        var wrap = document.createElement("div");
        wrap.className = "banner-content" + (theme === "plain" ? "" : " theme-panel");
        var t = document.createElement("div");
        t.className = "banner-text";
        t.innerHTML = previewText(s.text_template);
        wrap.appendChild(t);
        fill.appendChild(wrap);
        var fx = themeFx();
        if (theme !== "plain" && fx[theme] && fx[theme].start) fx[theme].start(wrap);
      } else if (s.media_kind === "wash") {
        var pack = s.theme || "drift";
        el.setAttribute("data-wash", pack);
        var washPanel = document.createElement("div");
        washPanel.className = "wash-panel";
        fill.appendChild(washPanel);
      }
      if (s.media_kind !== "spin") add(fill);
      var op = s.look && s.look.opacity != null ? +s.look.opacity : 100;
      if (!(op >= 0)) op = 100;
      if (op > 100) op = 100;
      if (s.media_kind === "video") {
        var vid = fill.querySelector("video");
        if (vid) vid.style.opacity = String(op / 100);
      } else {
        fill.style.opacity = String(op / 100);
      }
      if (s.media_kind === "text" && window.applyLook) window.applyLook(fill, s.look);
      if (s.media_kind === "wash") {
        if (window.applyLook) window.applyLook(fill, s.look);
        startWash(el);
      }
      fitFill(el, s);
    }
    if (motionPlay && motionPlay.id === s.id) showPhase(motionPlay, motionPlay.phase, true);
    if (burstSlot(s)) add(cannonNode(s));
    if (s.id === sel || selMore.indexOf(s.id) >= 0) {
      var name = document.createElement("div");
      name.className = "chrome-name";
      name.textContent = s.label || s.id;
      if (s.media_kind === "smoke") {
        name.style.bottom = "calc(" + (smokeSpotD(s) / 2 + 6) + " * 100cqh / var(--canvas-h))";
      }
      add(name);
    }
    if (s.media_kind === "group" || parent) {
      var tag = document.createElement("div");
      tag.className = "chrome-tag";
      tag.textContent = s.media_kind === "group" ? "GROUP" : "IN " + ((parent && (parent.label || parent.id)) || s.parent_id);
      add(tag);
    }
  }

  // Plot only. In, then Out. OBS does not see it.
  var motionPlay = null;

  function motionTarget(s) {
    var el = boxes.querySelector('.box[data-id="' + s.id + '"]');
    if (!el) return null;
    if (s.media_kind === "group" || s.media_kind === "audio") return el;
    var fill = el.querySelector(":scope > .box-fill");
    if (!fill) return el;
    if (s.media_kind === "video") {
      var vid = fill.querySelector("video");
      if (vid) return vid;
    }
    return fill;
  }

  // Transform on an ancestor blanks video in this WebView. Same skip as the overlay.
  function groupSkipsMotion(s) {
    if (!s || s.media_kind !== "group") return false;
    return membersOf(s.id).some(function (m) {
      return m.media_kind === "video" || m.media_kind === "audio";
    });
  }

  function clearMotionNode(n, prev) {
    if (!n) return;
    n.classList.remove("is-on");
    n.removeAttribute("data-motion");
    n.removeAttribute("data-from");
    n.removeAttribute("data-flat");
    n.style.removeProperty("--motion-ms");
    n.style.removeProperty("--op");
    n.style.removeProperty("--play-z");
    if (prev != null) n.style.opacity = prev;
  }

  function stopMotionPlay() {
    var job = motionPlay;
    if (!job) return;
    motionPlay = null;
    if (job.timer) clearTimeout(job.timer);
    clearMotionNode(job.node, job.prev);
  }

  function showPhase(job, phase, keep) {
    var s = slotById(job.id);
    if (!s) {
      stopMotionPlay();
      return;
    }
    var n = motionTarget(s);
    if (!n) return;
    if (job.node !== n) {
      clearMotionNode(job.node, job.prev);
      job.prev = n.style.opacity;
      job.node = n;
    }
    job.phase = phase;
    var mot = phase === "out" ? (job.out || job.inn || "fade") : (job.inn || "fade");
    var edge = phase === "out" ? (job.to || "bottom") : (job.from || "bottom");
    n.setAttribute("data-motion", mot);
    n.setAttribute("data-from", edge);
    n.style.setProperty("--motion-ms", job.ms + "ms");
    var op = 100;
    if (s.media_kind !== "group" && s.media_kind !== "audio" && s.look && s.look.opacity != null) {
      op = +s.look.opacity;
      if (!(op >= 0)) op = 100;
      if (op > 100) op = 100;
    }
    n.style.setProperty("--op", String(op / 100));
    if (n.classList.contains("box")) {
      var z = s.w ? n.clientWidth / s.w : 1;
      n.style.setProperty("--play-z", isFinite(z) && z > 0 ? String(z) : "1");
    }
    var flat = groupSkipsMotion(s);
    if (flat) n.setAttribute("data-flat", "1");
    else n.removeAttribute("data-flat");
    n.style.opacity = "";
    // A video or audio member blanks if this box transforms or fades. Stay put.
    if (flat) {
      n.classList.add("is-on");
      return;
    }
    if (phase === "out") {
      n.classList.remove("is-on");
      return;
    }
    if (keep) {
      n.classList.add("is-on");
      return;
    }
    n.classList.remove("is-on");
    void n.offsetWidth;
    n.classList.add("is-on");
  }

  function playMotion() {
    var s = slotById(sel);
    if (!s || s.parent_id || s.media_kind === "confetti" || s.media_kind === "smoke" || s.media_kind === "hearts" || s.media_kind === "emote" || s.media_kind === "wash") return;
    stopMotionPlay();
    var lk = s.look || {};
    var inn = val("f-motion", lk.motion || "fade");
    var job = {
      id: s.id,
      ms: Math.min(2000, Math.max(0, Math.round(+val("f-motion-ms", lk.motion_ms != null ? lk.motion_ms : 200)) || 0)),
      inn: inn,
      out: val("f-motion-out", lk.motion_out || inn),
      from: val("f-motion-from", lk.motion_from || "bottom"),
      to: val("f-motion-to", lk.motion_to || "bottom"),
      phase: "in",
      timer: null,
      node: null,
      prev: "",
    };
    motionPlay = job;
    showPhase(job, "in", false);
    if (motionPlay !== job) return;
    if (!job.node) {
      motionPlay = null;
      return;
    }
    var settle = job.ms + 20;
    job.timer = setTimeout(function () {
      if (motionPlay !== job) return;
      showPhase(job, "out", false);
      if (motionPlay !== job) return;
      job.timer = setTimeout(function () {
        if (motionPlay !== job) return;
        stopMotionPlay();
      }, settle);
    }, job.ms);
  }

  function applyInspectorPreview() {
    var s = slotById(sel);
    if (!s || !document.getElementById("f-x")) return;
    if (burstSlot(s)) {
      var pt = clampPoint(+document.getElementById("f-x").value || 0, +document.getElementById("f-y").value || 0);
      s.x = Math.round(pt.x);
      s.y = Math.round(pt.y);
      var sx = document.getElementById("f-x");
      var sy = document.getElementById("f-y");
      if (sx && String(sx.value) !== String(s.x)) sx.value = s.x;
      if (sy && String(sy.value) !== String(s.y)) sy.value = s.y;
      var typedC = document.getElementById("f-label").value;
      if (!s.parent_id) {
        var idC = document.getElementById("f-id");
        if (idC) idC.value = typedC === (s.label || "") ? s.id : slotSlug(typedC);
      }
      if (inspector.querySelector(".swatch")) s.look = lookFromForm(s);
      var cel = boxes.querySelector('.box[data-id="' + s.id + '"]');
      if (cel) {
        placeBox(cel, s);
        fillBox(cel, s);
        var cname = cel.querySelector(".chrome-name");
        if (cname) cname.textContent = typedC || s.id;
      }
      paintLayerName(s, typedC);
      return;
    }
    var w = s.media_kind === "group" ? s.w : Math.max(32, +document.getElementById("f-w").value || 0);
    var h = s.media_kind === "group" ? s.h : Math.max(32, +document.getElementById("f-h").value || 0);
    var x = +document.getElementById("f-x").value || 0;
    var y = +document.getElementById("f-y").value || 0;
    var originX = 0, originY = 0;
    if (s.parent_id) {
      var p = slotById(s.parent_id);
      if (p) { originX = p.x; originY = p.y; }
    }
    var box = clampCanvas(originX + x, originY + y, w, h);
    s.x = Math.round(box.x - originX);
    s.y = Math.round(box.y - originY);
    s.w = Math.round(box.w);
    s.h = Math.round(box.h);
    if (s.parent_id) refitGroup(s.parent_id);
    function setNum(id, n) {
      var el = document.getElementById(id);
      if (el && String(el.value) !== String(n)) el.value = n;
    }
    setNum("f-x", s.x);
    setNum("f-y", s.y);
    setNum("f-w", s.w);
    setNum("f-h", s.h);
    // Label stays the saved one until persist. A drag save must not stick a
    // typed label onto the old fire id.
    var typed = document.getElementById("f-label").value;
    if (!s.parent_id) {
      var idEl = document.getElementById("f-id");
      if (idEl) idEl.value = typed === (s.label || "") ? s.id : slotSlug(typed);
    }
    var ft = document.getElementById("f-text");
    if (ft) s.text_template = ft.value;
    var fth = document.getElementById("f-theme");
    if (fth) s.theme = fth.value;
    var fwsh = document.getElementById("f-wash");
    if (fwsh) s.theme = fwsh.value;
    if (inspector.querySelector(".swatch")) s.look = lookFromForm(s);
    var el = boxes.querySelector('.box[data-id="' + s.id + '"]');
    if (s.parent_id) {
      placeGroup(s.parent_id);
      if (el) fillBox(el, s);
    } else if (el) {
      placeBox(el, s);
      fillBox(el, s);
      if (s.media_kind === "group") {
        membersOf(s.id).forEach(function (c) {
          var cel = el.querySelector(':scope > .box[data-id="' + c.id + '"]');
          if (cel) {
            placeBox(cel, c);
            fillBox(cel, c);
          }
        });
      }
    }
    var shown = typed || s.id;
    if (el) {
      var name = el.querySelector(".chrome-name");
      if (name) name.textContent = shown;
    }
    paintLayerName(s, typed);
    if (s.media_kind === "hearts") paintHeartCards();
  }

  // Empty typed stays empty in the field. Plot name falls back to the id.
  // Writing that fallback into the focused field makes a cleared label impossible.
  function paintLayerName(s, typed) {
    var li = list.querySelector('li[data-id="' + s.id + '"]');
    if (!li) return;
    var sp = li.querySelector(".layer-name");
    if (!sp) return;
    if (sp.id === "layer-rename") {
      if (document.activeElement !== sp && sp.value !== typed) sp.value = typed;
      return;
    }
    sp.textContent = typed || s.id;
  }

  // Collapsed groups for this window. Missing id means open.
  var LAYER_FOLD_KEY = "hesh-ups-layers";
  var layerFold = {};
  try { layerFold = JSON.parse(sessionStorage.getItem(LAYER_FOLD_KEY) || "{}") || {}; } catch (e) { layerFold = {}; }

  function saveLayerFold() {
    try { sessionStorage.setItem(LAYER_FOLD_KEY, JSON.stringify(layerFold)); } catch (e) {}
  }

  function layerCollapsed(id) { return layerFold[id] === false; }

  function copySlot(s) {
    var copy = {};
    Object.keys(s).forEach(function (k) { copy[k] = s[k]; });
    if (s.look && typeof s.look === "object") {
      copy.look = {};
      Object.keys(s.look).forEach(function (k) {
        copy.look[k] = Array.isArray(s.look[k]) ? s.look[k].slice() : s.look[k];
      });
    }
    return copy;
  }

  function snapSlot(s) {
    var copy = copySlot(s);
    delete copy.links;
    delete copy.visible;
    delete copy.also_on;
    delete copy.collection_id;
    delete copy.overlay_id;
    return copy;
  }

  function snapAll() {
    var m = {};
    (state.slots || []).forEach(function (s) { m[s.id] = snapSlot(s); });
    return m;
  }

  function remember(before, selBefore) {
    if (undoBusy || !before) return;
    var after = snapAll();
    var from = {}, to = {};
    var ids = {};
    Object.keys(before).forEach(function (id) { ids[id] = true; });
    Object.keys(after).forEach(function (id) { ids[id] = true; });
    Object.keys(ids).forEach(function (id) {
      if (JSON.stringify(before[id] || null) === JSON.stringify(after[id] || null)) return;
      if (before[id]) from[id] = before[id];
      if (after[id]) to[id] = after[id];
    });
    if (!Object.keys(from).length && !Object.keys(to).length) return;
    undoStep = { from: from, to: to, selFrom: selBefore, selTo: sel };
    redoStep = null;
  }

  function trackWrite(before, selBefore, p) {
    if (!p || !p.then) return p;
    return p.then(function (v) {
      remember(before, selBefore);
      return v;
    });
  }

  function dropRedo() { redoStep = null; }

  function forgetHistory() {
    undoStep = null;
    redoStep = null;
  }

  function putRank(s) {
    if (s.media_kind === "group") return 0;
    if (!s.parent_id) return 1;
    return 2;
  }

  function goneIds(had, want) {
    var ids = Object.keys(had).filter(function (id) { return !want[id]; });
    var skip = {};
    ids.forEach(function (id) {
      if (!had[id] || had[id].media_kind !== "group") return;
      ids.forEach(function (cid) {
        if (had[cid] && had[cid].parent_id === id) skip[cid] = true;
      });
    });
    return ids.filter(function (id) { return !skip[id]; });
  }

  // Existing slots keep text, eye, theme: only the box (and cannon aim/spread) move.
  // A missing id is a create, so that PUT is the whole snapshot (Trash / Duplicate / Group).
  function putForWant(want, had) {
    return Object.keys(want).map(function (id) {
      var w = want[id];
      var live = slotById(id);
      if (!live || !had[id]) return copySlot(w);
      var next = copySlot(live);
      next.x = w.x;
      next.y = w.y;
      next.w = w.w;
      next.h = w.h;
      next.z = w.z;
      next.parent_id = w.parent_id || "";
      if (w.look) {
        next.look = next.look || {};
        if (w.look.aim != null) next.look.aim = w.look.aim;
        if (w.look.spread != null) next.look.spread = w.look.spread;
      }
      return next;
    }).sort(function (a, b) { return putRank(a) - putRank(b); });
  }

  function applyMaps(want, had, nextSel) {
    undoBusy = true;
    var ok = true;
    var puts = putForWant(want, had);
    var chain = Promise.resolve();
    puts.forEach(function (sl) {
      chain = chain.then(function () { return putSlot(sl); });
    });
    goneIds(had, want).forEach(function (id) {
      chain = chain.then(function () {
        return fetch("/api/slots/" + encodeURIComponent(id) + overlayQuery(), { method: "DELETE" }).then(function (r) {
          if (r.ok) return;
          return r.json().then(function (body) {
            var msg = (body && body.message) || "Undo failed";
            fail(msg);
            var err = new Error(msg);
            err.save = true;
            throw err;
          });
        });
      });
    });
    return chain.then(function () {
      onlySel(nextSel);
      return load();
    }).then(function () {
      if (nextSel && !slotById(nextSel)) onlySel(null);
    }).catch(function () {
      ok = false;
      return load();
    }).then(function () {
      undoBusy = false;
      if (!ok) return Promise.reject();
    }, function () {
      undoBusy = false;
      return Promise.reject();
    });
  }

  function historyBusy() {
    return undoBusy || !!drag || !!layerDrag || nudgeDirty;
  }

  function runUndo() {
    if (historyBusy()) return;
    afterWrites(function () {
      if (!undoStep || undoBusy) return;
      var step = undoStep;
      return applyMaps(step.from, step.to, step.selFrom).then(function () {
        undoStep = null;
        redoStep = step;
        setStatus("undone");
      });
    }).catch(function () {});
  }

  function runRedo() {
    if (historyBusy()) return;
    afterWrites(function () {
      if (!redoStep || undoBusy) return;
      var step = redoStep;
      return applyMaps(step.to, step.from, step.selTo).then(function () {
        redoStep = null;
        undoStep = step;
        setStatus("redone");
      });
    }).catch(function () {});
  }

  function siblingsOf(parentId) {
    var pid = parentId || "";
    return state.slots.filter(function (c) { return (c.parent_id || "") === pid; }).sort(function (a, b) { return b.z - a.z; });
  }

  function putChain(slots) {
    return afterWrites(function () {
      var chain = Promise.resolve();
      slots.forEach(function (sl) {
        chain = chain.then(function () { return putSlot(sl); });
      });
      return chain.then(load);
    }).catch(function () { return load(); });
  }

  // ponytail: one level. The server rejects a group inside a group.
  function moveLayer(dragId, parentId, index) {
    var s = slotById(dragId);
    if (!s) return;
    if (parentId && (s.media_kind === "group" || topFx(s.media_kind) || parentId === s.id)) { render(); return; }
    var oldParent = s.parent_id || "";
    if ((parentId || "") !== oldParent && (isLocked(s) || (parentId && isLocked(slotById(parentId))) || (oldParent && isLocked(slotById(oldParent))))) {
      render();
      return;
    }
    var cur = siblingsOf(oldParent).findIndex(function (c) { return c.id === s.id; });
    if (oldParent === (parentId || "") && (index === cur || index === cur + 1)) { render(); return; }
    var dest = siblingsOf(parentId).filter(function (c) { return c.id !== s.id; });
    if (index < 0) index = 0;
    if (index > dest.length) index = dest.length;
    var before = snapAll();
    var sel0 = sel;
    var moved = copySlot(s);
    if ((parentId || "") !== oldParent) {
      var abs = absRect(s);
      if (parentId) {
        var p = slotById(parentId);
        if (!p) { render(); return; }
        moved.x = Math.round(abs.x - p.x);
        moved.y = Math.round(abs.y - p.y);
        moved.parent_id = parentId;
        delete layerFold[parentId];
        saveLayerFold();
      } else {
        moved.x = Math.round(abs.x);
        moved.y = Math.round(abs.y);
        moved.parent_id = "";
      }
    }
    dest.splice(index, 0, moved);
    var puts = [];
    function stamp(list, forceId) {
      var n = list.length;
      list.forEach(function (sl, i) {
        var z = n - i;
        var live = slotById(sl.id);
        var parentChanged = (sl.parent_id || "") !== ((live && live.parent_id) || "");
        var xyChanged = live && (sl.x !== live.x || sl.y !== live.y);
        if (sl.z !== z || parentChanged || xyChanged || sl.id === forceId) {
          sl.z = z;
          if (puts.indexOf(sl) < 0) puts.push(sl);
        }
      });
    }
    stamp(dest, moved.id);
    if ((parentId || "") !== oldParent) {
      stamp(siblingsOf(oldParent).filter(function (c) { return c.id !== s.id; }), "");
      s.x = moved.x;
      s.y = moved.y;
      s.parent_id = moved.parent_id || "";
      [parentId, oldParent].forEach(function (pid) {
        if (!pid) return;
        refitGroup(pid).forEach(function (sl) {
          var hit = null;
          puts.forEach(function (p) { if (p.id === sl.id) hit = p; });
          if (hit) {
            hit.x = sl.x;
            hit.y = sl.y;
            hit.w = sl.w;
            hit.h = sl.h;
            hit.parent_id = sl.parent_id || "";
          } else {
            puts.push(copySlot(sl));
          }
        });
      });
    }
    if (puts.length) trackWrite(before, sel0, putChain(puts));
    else render();
  }

  // Every selected slot must be a free top-level slot. A group, a member, a lock, confetti, smoke, hearts, or emote stays out.
  function groupTargets() {
    var ids = selectedIds();
    var slots = [];
    for (var i = 0; i < ids.length; i++) {
      var s = slotById(ids[i]);
      if (!s || s.parent_id || s.media_kind === "group" || topFx(s.media_kind) || isLocked(s)) return [];
      slots.push(s);
    }
    return slots;
  }

  function groupSelected() {
    var slots = groupTargets();
    if (!slots.length) return;
    var before = snapAll();
    var sel0 = sel;
    var lead = slotById(sel) || slots[0];
    var label = freshSlotLabel();
    var id = slotSlug(label);
    var minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity, maxZ = -Infinity;
    var on = false;
    slots.forEach(function (s) {
      if (s.x < minX) minX = s.x;
      if (s.y < minY) minY = s.y;
      if (s.x + s.w > maxX) maxX = s.x + s.w;
      if (s.y + s.h > maxY) maxY = s.y + s.h;
      if (s.z > maxZ) maxZ = s.z;
      if (isOn(s)) on = true;
    });
    var ordered = slots.slice().sort(function (a, b) { return b.z - a.z; });
    var children = ordered.map(function (s, i) {
      var child = copySlot(s);
      child.x = Math.round(s.x - minX);
      child.y = Math.round(s.y - minY);
      child.z = ordered.length - i;
      child.parent_id = id;
      return child;
    });
    var group = {
      id: id, label: label, x: Math.round(minX), y: Math.round(minY),
      w: Math.max(1, Math.round(maxX - minX)), h: Math.max(1, Math.round(maxY - minY)), z: maxZ,
      media_kind: "group", media_path: "", text_template: "", playback: "once",
      duration_ms: lead.duration_ms == null ? null : lead.duration_ms,
      volume: 100, enabled: on, parent_id: "", theme: "plain", youtube: "",
      look: {
        mark: (lead.look && lead.look.mark) || nextMark(),
        motion: (lead.look && lead.look.motion) || "fade",
        motion_out: (lead.look && (lead.look.motion_out || lead.look.motion)) || "fade",
        motion_ms: lead.look && lead.look.motion_ms != null ? lead.look.motion_ms : 200,
        motion_from: (lead.look && lead.look.motion_from) || "bottom",
        motion_to: (lead.look && lead.look.motion_to) || "bottom",
      },
    };
    trackWrite(before, sel0, afterWrites(function () {
      var chain = putSlot(group);
      children.forEach(function (child) {
        chain = chain.then(function () { return putSlot(child); });
      });
      return chain.then(function () {
        onlySel(id);
        delete layerFold[id];
        saveLayerFold();
        return load();
      });
    }).catch(function () { return load(); }));
  }

  function ungroupSelected() {
    var g = slotById(sel);
    if (!g || g.media_kind !== "group" || isLocked(g) || membersOf(g.id).some(isLocked)) return;
    var kids = membersOf(g.id).map(copySlot);
    var tops = siblingsOf("").filter(function (c) { return c.id !== g.id; });
    var at = siblingsOf("").findIndex(function (c) { return c.id === g.id; });
    if (at < 0) at = tops.length;
    kids.forEach(function (c) {
      var abs = absRect(slotById(c.id));
      c.x = Math.round(abs.x);
      c.y = Math.round(abs.y);
      c.parent_id = "";
    });
    var ordered = tops.slice(0, at).concat(kids).concat(tops.slice(at));
    var n = ordered.length;
    var zOf = {};
    ordered.forEach(function (sl, i) { zOf[sl.id] = n - i; });
    var puts = [];
    kids.forEach(function (c) {
      c.z = zOf[c.id];
      puts.push(c);
    });
    tops.forEach(function (sl) {
      if (sl.z !== zOf[sl.id]) {
        var copy = copySlot(sl);
        copy.z = zOf[sl.id];
        puts.push(copy);
      }
    });
    var nextSel = kids.length ? kids[0].id : null;
    var before = snapAll();
    var sel0 = sel;
    trackWrite(before, sel0, afterWrites(function () {
      var chain = Promise.resolve();
      puts.forEach(function (sl) {
        chain = chain.then(function () { return putSlot(sl); });
      });
      return chain.then(function () {
        return fetch("/api/slots/" + encodeURIComponent(g.id) + overlayQuery(), { method: "DELETE" });
      }).then(function () {
        onlySel(nextSel);
        return load();
      });
    }).catch(function () { return load(); }));
  }

  function paintOverlay() {
    var selEl = document.getElementById("overlay");
    if (!selEl) return;
    var ovs = state.overlays || [];
    var cur = (state.overlay && state.overlay.id) || "";
    var same = selEl.options.length === ovs.length;
    for (var i = 0; same && i < ovs.length; i++) {
      if (selEl.options[i].value !== ovs[i].id || selEl.options[i].textContent !== ovs[i].label) same = false;
    }
    if (!same) {
      selEl.innerHTML = "";
      ovs.forEach(function (o) {
        var opt = document.createElement("option");
        opt.value = o.id;
        opt.textContent = o.label;
        selEl.appendChild(opt);
      });
    }
    if (cur) selEl.value = cur;
  }

  function overlayPath() {
    return (state.overlay && state.overlay.url) || "/overlay/";
  }

  // Inline Rename on .layer-name. Same save as the inspector Label. One at a time.
  var rename = null;
  var rendering = false;
  var eatRowClick = false;

  function takeLayerRename() {
    if (!rename) return null;
    var job = rename;
    var input = document.getElementById("layer-rename");
    var typed = input ? input.value : job.saved;
    rename = null;
    layerDrag = null;
    layerDragMoved = false;
    return { id: job.id, saved: job.saved, typed: typed };
  }

  function finishLayerRename(job) {
    if (!job) return;
    var s = slotById(job.id);
    function savedLabel() {
      if (s) s.label = job.saved;
      var lab = document.getElementById("f-label");
      if (lab && inspector.dataset.slot === job.id) lab.value = job.saved;
    }
    if (!s || job.typed === job.saved) return;
    var lab = document.getElementById("f-label");
    if (!lab || inspector.dataset.slot !== job.id) {
      savedLabel();
      return;
    }
    lab.value = job.typed;
    // The id ask is async. endLayerRename repaints the inspector from the slot
    // before readForm runs, so the typed label has to be on the slot or the
    // save keeps the old label with the new id.
    s.label = job.typed;
    withForm(s, function (body) {
      s.label = body.label;
      return persist(s, body).catch(function () { return load(); });
    }).then(function (body) {
      if (body) return;
      savedLabel();
      applyInspectorPreview();
      render();
    });
  }

  function endLayerRename(commit) {
    var job = takeLayerRename();
    if (!job) return;
    if (!commit) {
      var s = slotById(job.id);
      if (s) s.label = job.saved;
      var lab = document.getElementById("f-label");
      if (lab && inspector.dataset.slot === job.id) {
        lab.value = job.saved;
        applyInspectorPreview();
      }
    } else finishLayerRename(job);
    render();
  }

  function mountLayerRename(value, caret) {
    if (!rename) return;
    var li = list.querySelector('li[data-id="' + rename.id + '"]');
    if (!li) return;
    var name = li.querySelector(".layer-name");
    if (!name || name.id === "layer-rename") return;
    var input = document.createElement("input");
    input.type = "text";
    input.id = "layer-rename";
    input.className = "layer-name";
    input.value = value;
    input.setAttribute("aria-label", "Label");
    input.setAttribute("autocomplete", "off");
    input.spellcheck = false;
    input.addEventListener("pointerdown", function (e) { e.stopPropagation(); });
    input.addEventListener("input", function () {
      var lab = document.getElementById("f-label");
      if (lab) lab.value = input.value;
      applyInspectorPreview();
    });
    input.addEventListener("keydown", function (e) {
      if (e.isComposing) return;
      if (e.key === "Escape") {
        e.preventDefault();
        e.stopPropagation();
        endLayerRename(false);
      } else if (e.key === "Enter") {
        e.preventDefault();
        e.stopPropagation();
        endLayerRename(true);
      }
    });
    input.addEventListener("blur", function () {
      if (rendering) return;
      if (rename && document.getElementById("layer-rename") === input) endLayerRename(true);
    });
    name.replaceWith(input);
    if (caret) {
      input.focus();
      try { input.setSelectionRange(caret[0], caret[1]); } catch (err) { /* empty */ }
    }
  }

  function beginRename(id) {
    if (selectedIds().length > 1) return;
    var s = slotById(id);
    if (!s) return;
    if (rename && rename.id === id && document.getElementById("layer-rename")) {
      var again = document.getElementById("layer-rename");
      again.focus();
      again.select();
      return;
    }
    if (rename) finishLayerRename(takeLayerRename());
    if (s.parent_id && layerCollapsed(s.parent_id)) {
      delete layerFold[s.parent_id];
      saveLayerFold();
    }
    closeSlotMenu();
    layerDrag = null;
    layerDragMoved = false;
    onlySel(s.id);
    rename = { id: s.id, saved: s.label || "" };
    render();
    var input = document.getElementById("layer-rename");
    if (!input) { rename = null; return; }
    input.focus();
    input.select();
    var li = input.closest("li");
    if (li) li.scrollIntoView({ block: "nearest" });
  }

  function render() {
    selMore = selMore.filter(function (id) { return id !== sel && slotById(id); });
    if (sel && !slotById(sel)) sel = selMore.length ? selMore.shift() : null;
    if (motionPlay && !slotById(motionPlay.id)) stopMotionPlay();
    if (rename && sel !== rename.id) finishLayerRename(takeLayerRename());
    var renameTyped = "";
    var renameHad = false;
    var renameCaret = null;
    var renameEl = document.getElementById("layer-rename");
    if (rename && renameEl) {
      renameHad = true;
      renameTyped = renameEl.value;
      if (document.activeElement === renameEl) renameCaret = [renameEl.selectionStart, renameEl.selectionEnd];
    }
    rendering = true;
    if (hoverId && (hoverId === sel || !stageShown(slotById(hoverId)))) hoverId = "";
    if (window.heshPaintCollection) window.heshPaintCollection(state);
    paintOverlay();
    window.heshOverlayPath = overlayPath;
    window.heshOverlayID = function () { return (state.overlay && state.overlay.id) || ""; };
    window.heshUseOverlay = function (id) {
      state.overlay = { id: id };
      try { sessionStorage.setItem("hesh-ups-overlay", id); } catch (e) { /* private mode */ }
      forgetHistory();
    };
    setObsPill(state);
    document.getElementById("btn720").className = state.canvas.w === 1280 && state.canvas.h === 720 ? "sel" : "";
    document.getElementById("btn1080").className = state.canvas.w === 1920 && state.canvas.h === 1080 ? "sel" : "";
    fillCanvasSize();
    hint.hidden = state.slots.length > 0;
    stage.style.setProperty("--canvas-w", String(state.canvas.w));
    stage.style.setProperty("--canvas-h", String(state.canvas.h));
    if (state.canvas.w !== plotCanvasW || state.canvas.h !== plotCanvasH) {
      plotFit = true;
      plotCanvasW = state.canvas.w;
      plotCanvasH = state.canvas.h;
    }
    layoutPlot();
    paintGrid();
    function layerRow(s) {
      var li = document.createElement("li");
      var cls = [];
      if (inSel(s.id)) cls.push("sel");
      if (s.media_kind === "group") cls.push("group");
      if (s.parent_id) cls.push("child");
      if (sel && slotById(sel) && slotById(sel).parent_id === s.id) cls.push("host");
      if (!isOn(s) || (s.parent_id && !isOn(slotById(s.parent_id)))) cls.push("off");
      if (needsFile(s)) cls.push("need-file");
      li.dataset.id = s.id;
      if (slotLive(s)) cls.push("live");
      li.className = cls.join(" ");
      var row = document.createElement("div");
      row.className = "row";
      var on = isOn(s);
      var folded = s.media_kind === "group" && layerCollapsed(s.id);
      var chev = s.media_kind === "group"
        ? '<button type="button" class="chev' + (folded ? "" : " open") + '" data-chev="' + esc(s.id) + '" aria-label="' + (folded ? "Expand" : "Collapse") + '" aria-expanded="' + (folded ? "false" : "true") + '"></button>'
        : "";
      row.innerHTML =
        chev +
        '<span class="kind" style="background:' + esc(markOf(s)) + '">' + icon(kindIcon(s)) + "</span>" +
        '<span class="layer-name"></span>' +
        '<button type="button" data-eye="' + esc(s.id) + '" aria-label="' + (on ? "Hide" : "Show") + '">' + icon(on ? "eye" : "eye-off") + "</button>" +
        '<button type="button" data-lock="' + esc(s.id) + '" aria-label="Lock" aria-pressed="' + (s.locked ? "true" : "false") + '">' + icon(s.locked ? "lock" : "lock-open") + "</button>";
      var nameEl = row.querySelector(".layer-name");
      nameEl.textContent = s.label || s.id;
      nameEl.addEventListener("dblclick", function (e) {
        if (e.button) return;
        e.preventDefault();
        e.stopPropagation();
        layerDrag = null;
        layerDragMoved = false;
        beginRename(s.id);
      });
      if (needsFile(s)) row.setAttribute("data-house", "pick-file");
      row.addEventListener("click", function (e) {
        if (eatRowClick) { eatRowClick = false; return; }
        if (e.target.closest("#layer-rename")) return;
        if (layerDragMoved) { layerDragMoved = false; return; }
        if (e.target.closest("[data-eye]")) {
          e.preventDefault();
          e.stopPropagation();
          toggleEye(s);
          return;
        }
        if (e.target.closest("[data-lock]")) {
          e.preventDefault();
          e.stopPropagation();
          toggleLock(s);
          return;
        }
        if (e.target.closest("[data-chev]")) {
          e.preventDefault();
          e.stopPropagation();
          if (layerFold[s.id] === false) delete layerFold[s.id];
          else layerFold[s.id] = false;
          saveLayerFold();
          render();
          return;
        }
        if (e.ctrlKey) ctrlSelect(s.id);
        else onlySel(s.id);
        render();
      });
      li.appendChild(row);
      if (s.media_kind === "group" && !folded) {
        var sub = document.createElement("ul");
        sub.className = "members";
        membersOf(s.id).forEach(function (c) { sub.appendChild(layerRow(c)); });
        li.appendChild(sub);
      }
      return li;
    }
    function addBox(s, host) {
      if (!stageShown(s)) return;
      var el = document.createElement("div");
      el.dataset.id = s.id;
      host.appendChild(el);
      placeBox(el, s);
      fillBox(el, s);
      if (s.media_kind === "group") {
        membersOf(s.id).forEach(function (c) { addBox(c, el); });
      }
      if (s.id === sel && s.media_kind !== "group" && !burstSlot(s) && !isLocked(s)) {
        ["n", "s", "e", "w", "nw", "ne", "sw", "se"].forEach(function (h) {
          var hd = document.createElement("div");
          hd.className = "handle " + h;
          hd.dataset.handle = h;
          el.appendChild(hd);
        });
      }
    }
    var ordered = state.slots.filter(function (s) { return !s.parent_id; }).sort(function (a, b) { return b.z - a.z; });
    list.innerHTML = "";
    ordered.forEach(function (s) { list.appendChild(layerRow(s)); });
    applyLayerFind();
    boxes.querySelectorAll(".box").forEach(function (el) {
      stopThemes(el);
      stopWashes(el);
      stopSpin(el);
    });
    boxes.innerHTML = "";
    ordered.forEach(function (s) { addBox(s, boxes); });
    if (rename && slotById(rename.id) && sel === rename.id) {
      mountLayerRename(renameHad ? renameTyped : (slotById(rename.id).label || ""), renameCaret);
      if (renameHad) {
        var lab = document.getElementById("f-label");
        if (lab && inspector.dataset.slot === rename.id) {
          lab.value = renameTyped;
          applyInspectorPreview();
        }
      }
    }
    rendering = false;
    paintHover();
    var ae = document.activeElement;
    var typing = ae && inspector.contains(ae) && ae.id !== "f-file" &&
      (ae.tagName === "TEXTAREA" || (ae.tagName === "INPUT" && ae.type !== "file"));
    if (colorPopOpen() && inspector.dataset.slot !== (sel || "")) cancelColorPop();
    if (textOverlay.hidden && !colorPopOpen() && !(typing && inspector.dataset.slot === (sel || "")) && !(renameHad && rename && rename.id === sel)) paintInspector();
    if (colorPopOpen()) applyInspectorPreview();
    var cur = slotById(sel);
    var many = selectedIds().length > 1;
    document.getElementById("group-slot").disabled = !groupTargets().length;
    document.getElementById("ungroup-slot").disabled = many || !cur || cur.media_kind !== "group" || isLocked(cur) || membersOf(cur.id).some(isLocked);
    document.getElementById("dup-slot").disabled = many || !cur || !!cur.parent_id;
    document.getElementById("del-slot").disabled = !cur || isLocked(cur);
    if (many) {
      document.getElementById("del-slot").disabled = !selectedIds().some(function (id) {
        var sl = slotById(id);
        return sl && !isLocked(sl);
      });
    }
    var on = !!cur;
    var fire = on && !cur.parent_id;
    var fileReady = !needsFile(cur);
    document.getElementById("f-save").disabled = !on;
    document.getElementById("f-stop").disabled = !on;
    document.getElementById("f-test").disabled = !on || !fileReady;
    document.getElementById("f-update").disabled = !on || !fileReady;
    document.getElementById("f-copy").disabled = !fire;
    document.getElementById("f-copy-update").disabled = !fire;
    var inGroup = !!addParent();
    document.querySelectorAll("[data-add-kind]").forEach(function (btn) {
      btn.disabled = inGroup && topFx(btn.getAttribute("data-add-kind"));
    });
    closeTipIfGone();
  }

  var INSP_OPEN_KEY = "hesh-ups-insp";
  var inspOpen = {};
  try {
    inspOpen = JSON.parse(sessionStorage.getItem(INSP_OPEN_KEY) || "{}") || {};
  } catch (e) {
    inspOpen = {};
  }

  function saveInspOpen() {
    try { sessionStorage.setItem(INSP_OPEN_KEY, JSON.stringify(inspOpen)); } catch (e) {}
  }

  function fontFamily(id) {
    var map = window.lookFamilies || {};
    return (map[id] || map.inter || "sans-serif").replace(/"/g, "'");
  }

  function fontMeta(id) {
    for (var i = 0; i < FONTS.length; i++) {
      if (FONTS[i].id === id) return FONTS[i];
    }
    return FONTS[0];
  }

  function lookHexOK(s) {
    return HEX_RE.test(String(s || ""));
  }

  function cssColorToHex(raw) {
    raw = String(raw || "").trim().toLowerCase();
    if (lookHexOK(raw)) {
      if (raw.length === 4) return "#" + raw[1] + raw[1] + raw[2] + raw[2] + raw[3] + raw[3];
      return raw;
    }
    var m = raw.match(/^rgba?\(\s*([\d.]+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)/);
    if (!m) return "";
    function h(n) {
      var s = Math.max(0, Math.min(255, Math.round(Number(n)))).toString(16);
      return s.length < 2 ? "0" + s : s;
    }
    return "#" + h(m[1]) + h(m[2]) + h(m[3]);
  }

  // Theme CSS is the default. A throwaway popup reads --primary and --accent.
  function themeColorDefaults(theme) {
    return packColorDefaults("data-theme", theme);
  }

  function washColorDefaults(pack) {
    return packColorDefaults("data-wash", pack);
  }

  function packColorDefaults(attr, id) {
    var popup = document.createElement("div");
    popup.className = "popup";
    popup.setAttribute(attr, id || "");
    popup.style.cssText = "position:absolute;left:-9999px;top:0;width:1px;height:1px;";
    document.body.appendChild(popup);
    var cs = getComputedStyle(popup);
    var out = {
      primary: cssColorToHex(cs.getPropertyValue("--primary")),
      accent: cssColorToHex(cs.getPropertyValue("--accent")),
    };
    popup.remove();
    return out;
  }

  function colorRow(id, label, hex, opt) {
    opt = opt || {};
    hex = hex || "#ffffff";
    var resetBtn = opt.reset
      ? '<button type="button" class="insp-reset" data-reset="' + opt.reset + '" aria-label="Reset ' + label + '">' + icon("refresh") + "</button>"
      : "";
    var defAttr = opt.themeDefault ? ' data-theme-default="' + esc(opt.themeDefault) + '"' : "";
    return fieldRow(label,
      '<span class="prop-track color-fields">' +
      '<button type="button" class="color-swatch" id="' + id + '-swatch" data-color-for="' + id + '" style="background:' + esc(hex) + '" aria-label="' + label + ' color"></button>' +
      '<input id="' + id + '" type="text" spellcheck="false" autocomplete="off" value="' + esc(hex) + '"' + defAttr + '>' +
      resetBtn +
      "</span>");
  }

  // Empty when the field still shows the theme CSS default, so a theme change does not freeze that hex.
  function themeColorValue(id, key, prev) {
    var stored = prev && prev[key];
    var el = document.getElementById(id);
    if (!el) return stored || undefined;
    var hex = lookHexOK(el.value) ? el.value.toLowerCase() : "";
    if (!hex) return stored || undefined;
    var d = (el.getAttribute("data-theme-default") || "").toLowerCase();
    if (d && hex === d) return undefined;
    if (!d && !stored && hex === "#ffffff") return undefined;
    return hex;
  }

  function fontPickerHtml(cur) {
    var id = cur || "inter";
    var meta = fontMeta(id);
    return fieldRow("Font",
      '<span class="prop-track menu"><input type="hidden" id="f-font" value="' + esc(id) + '">' +
      '<button type="button" id="f-font-btn" class="font-pick-btn" aria-haspopup="listbox" aria-expanded="false" aria-controls="font-pop" style="font-family:' + fontFamily(id) + '">' +
      esc(meta.name) + "</button></span>");
  }

  function placePop(el, anchor) {
    var r = anchor.getBoundingClientRect();
    el.style.left = Math.max(8, Math.min(r.left, window.innerWidth - el.offsetWidth - 8)) + "px";
    var top = r.bottom + 6;
    if (top + el.offsetHeight > window.innerHeight - 8) top = Math.max(8, r.top - el.offsetHeight - 6);
    el.style.top = top + "px";
    if (el.id === "font-pop") el.style.width = r.width + "px";
  }

  function closeFontPop() {
    var pop = document.getElementById("font-pop");
    var btn = document.getElementById("f-font-btn");
    if (pop) pop.hidden = true;
    if (btn) btn.setAttribute("aria-expanded", "false");
  }

  function colorPopOpen() {
    var pop = document.getElementById("color-pop");
    return !!(pop && !pop.hidden && iroTarget);
  }

  function paintColorHex(hex) {
    var el = document.getElementById("color-hex");
    if (!el || document.activeElement === el) return;
    el.value = hex;
  }

  function closeColorPop() {
    var pop = document.getElementById("color-pop");
    if (pop) pop.hidden = true;
    iroTarget = null;
    iroSnap = null;
  }

  // Put back the hex from when the pop opened. Preview only; no PUT.
  function cancelColorPop() {
    if (iroTarget && iroSnap != null) {
      setLookColor(iroTarget, iroSnap, false);
      applyInspectorPreview();
    }
    closeColorPop();
  }

  function saveColorPop() {
    if (!colorPopOpen()) return;
    var hexEl = document.getElementById("color-hex");
    if (hexEl && lookHexOK(hexEl.value)) {
      setLookColor(iroTarget, hexEl.value.toLowerCase(), false);
      applyInspectorPreview();
    }
    persistLookNow();
    closeColorPop();
  }

  function fillFontPop() {
    var pop = document.getElementById("font-pop");
    if (!pop || pop.dataset.ready) return;
    FONTS.forEach(function (fn) {
      var b = document.createElement("button");
      b.type = "button";
      b.setAttribute("role", "option");
      b.setAttribute("data-font", fn.id);
      b.style.fontFamily = fontFamily(fn.id);
      b.textContent = fn.name;
      pop.appendChild(b);
    });
    pop.dataset.ready = "1";
  }

  function openFontPop(btn) {
    fillFontPop();
    var pop = document.getElementById("font-pop");
    var cur = val("f-font", "inter");
    pop.querySelectorAll("[data-font]").forEach(function (b) {
      b.setAttribute("aria-selected", b.getAttribute("data-font") === cur ? "true" : "false");
    });
    pop.hidden = false;
    btn.setAttribute("aria-expanded", "true");
    placePop(pop, btn);
  }

  function ensureIro() {
    if (iroPicker || !window.iro) return;
    iroPicker = new window.iro.ColorPicker("#color-iro", {
      width: 180,
      color: "#ffffff",
      layout: [
        { component: window.iro.ui.Box },
        { component: window.iro.ui.Slider, options: { sliderType: "hue" } },
      ],
    });
    iroPicker.on("color:change", function (c) {
      if (iroSilent || !iroTarget) return;
      setLookColor(iroTarget, c.hexString, true);
      applyInspectorPreview();
    });
  }

  function setLookColor(id, hex, fromPicker) {
    var inp = document.getElementById(id);
    var sw = document.getElementById(id + "-swatch");
    if (inp) inp.value = hex;
    if (sw) sw.style.background = hex;
    if (iroTarget === id) paintColorHex(hex);
    if (!fromPicker && iroPicker && iroTarget === id) {
      iroSilent = true;
      iroPicker.color.hexString = hex;
      iroSilent = false;
    }
  }

  function openColorPop(id, swatch) {
    var pop = document.getElementById("color-pop");
    if (!pop) return;
    if (colorPopOpen() && iroTarget !== id) cancelColorPop();
    pop.hidden = false;
    ensureIro();
    if (!iroPicker) {
      pop.hidden = true;
      return;
    }
    iroTarget = id;
    var inp = document.getElementById(id);
    var hex = (inp && lookHexOK(inp.value)) ? inp.value : "#ffffff";
    if (iroSnap == null) iroSnap = hex;
    var hexEl = document.getElementById("color-hex");
    if (hexEl) hexEl.value = hex;
    iroSilent = true;
    iroPicker.color.set(hex);
    iroSilent = false;
    placePop(pop, swatch);
  }

  function persistLookNow() {
    var s = slotById(sel);
    if (!s) return;
    withForm(s, function (body) { return persist(s, body); }).catch(function () {});
  }

  function pickFont(id) {
    var hid = document.getElementById("f-font");
    var btn = document.getElementById("f-font-btn");
    var meta = fontMeta(id);
    if (hid) hid.value = id;
    if (btn) {
      btn.textContent = meta.name;
      btn.style.fontFamily = fontFamily(id);
    }
    closeFontPop();
    applyInspectorPreview();
    persistLookNow();
  }

  // Where the value sits between min and max. The track fill reads this as --p.
  function sliderPct(value, min, max) {
    var span = Number(max) - Number(min);
    if (!span) return 0;
    var p = (Number(value) - Number(min)) / span;
    if (p < 0) p = 0;
    if (p > 1) p = 1;
    return Math.round(p * 1000) / 10;
  }

  function fieldRow(label, control, extra) {
    var tag = extra === "wrap" ? "div" : "label";
    return "<" + tag + ' class="prop' + (extra ? " " + extra : "") + '"><span class="prop-name">' + label + "</span>" + control + "</" + tag + ">";
  }

  function textRow(id, label, value, opt) {
    opt = opt || {};
    return fieldRow(label, '<span class="prop-track"><input id="' + id + '" type="text" value="' + esc(value || "") + '"' +
      (opt.readonly ? " readonly" : "") + "></span>");
  }

  function numRow(id, label, value, opt) {
    opt = opt || {};
    var shown = value == null || value === "" ? "" : String(value);
    var attrs = ' id="' + id + '" type="number" value="' + esc(shown) + '"';
    if (opt.min != null) attrs += ' min="' + opt.min + '"';
    if (opt.placeholder) attrs += ' placeholder="' + esc(opt.placeholder) + '"';
    if (opt.readonly) attrs += " readonly";
    return fieldRow(label, '<span class="prop-track"><input' + attrs + "></span>");
  }

  function menuRow(id, label, optionsHtml) {
    return fieldRow(label, '<span class="prop-track menu"><select id="' + id + '">' + optionsHtml + "</select></span>");
  }

  function choiceRow(id, label, options, current) {
    var btns = "";
    options.forEach(function (o) {
      var on = String(o.value) === String(current);
      btns += '<button type="button" data-choice="' + esc(o.value) + '" aria-pressed="' + (on ? "true" : "false") + '">' + esc(o.label) + "</button>";
    });
    return '<div class="prop"><span class="prop-name">' + label + "</span>" +
      '<span class="choice" role="group" aria-label="' + esc(label) + '">' +
      '<input type="hidden" id="' + id + '" value="' + esc(current == null ? "" : current) + '">' +
      btns + "</span></div>";
  }

  function checkRow(id, label, on) {
    return '<label class="prop check"><span class="prop-name">' + label + "</span>" +
      '<span class="prop-track"><input type="checkbox" id="' + id + '"' + (on ? " checked" : "") + "></span></label>";
  }

  function fileRow(kind, path) {
    var input = '<input id="f-file" type="file" accept="' + fileAccept(kind) + '">';
    if (!path) return '<label class="file-drop empty">' + input + "<span>Pick a file</span></label>";
    return fieldRow("File", '<span class="prop-track">' + input + '<span class="file-name">' + esc(path) + "</span></span>", "file-drop");
  }

  function opacityRow(s) {
    var lk = s.look || {};
    var n = lk.opacity != null ? lk.opacity : 100;
    return sliderRow("f-opacity", "Opacity", n, 0, 100, '<span class="unit">%</span>');
  }

  function sliderRow(id, label, value, min, max, unitHtml) {
    return '<label class="prop slider" style="--p:' + sliderPct(value, min, max) + '%">' +
      '<span class="prop-name">' + label + "</span>" +
      '<span class="slider-track">' +
      '<input id="' + id + '" type="number" min="' + min + '" max="' + max + '" step="1" value="' + value + '">' +
      (unitHtml || "") +
      '<input id="' + id + '-range" type="range" tabindex="-1" min="' + min + '" max="' + max + '" step="1" value="' + value + '" data-for="' + id + '" aria-hidden="true">' +
      "</span></label>";
  }

  // Stored size is hundredths of 1×. The Meat Bag sees the multiplier.
  function smokeSizeRow(stored) {
    var shown = (stored / 100).toFixed(2);
    return '<label class="prop slider" style="--p:' + sliderPct(stored, 25, 400) + '%">' +
      '<span class="prop-name">Size</span>' +
      '<span class="slider-track">' +
      '<input id="f-size" type="number" min="0.25" max="4" step="0.05" value="' + shown + '">' +
      '<span class="unit">×</span>' +
      '<input id="f-size-range" type="range" tabindex="-1" min="0.25" max="4" step="0.05" value="' + shown + '" data-for="f-size" aria-hidden="true">' +
      "</span></label>";
  }

  var MOTION_TYPES = [
    { value: "fade", label: "fade" },
    { value: "slide", label: "slide" },
    { value: "scale", label: "scale" },
    { value: "pop", label: "pop" },
  ];
  var MOTION_EDGES = [
    { value: "top", label: "top" },
    { value: "bottom", label: "bottom" },
    { value: "left", label: "left" },
    { value: "right", label: "right" },
  ];

  function inspSec(id, title, inner, openDefault) {
    var open = inspOpen[id];
    if (open == null) open = openDefault;
    var reset = (id === "font" || id === "motion" || id === "confetti" || id === "smoke" || id === "hearts" || id === "emote")
      ? '<button type="button" class="insp-reset" data-reset="' + id + '" aria-label="Reset ' + title + '">' + icon("refresh") + "</button>"
      : "";
    return '<details class="insp-sec" data-sec="' + id + '"' + (open ? " open" : "") + "><summary>" + title + reset + '</summary><div class="insp-body">' + inner + "</div></details>";
  }

  function paintInspector() {
    closeFontPop();
    cancelColorPop();
    var s = slotById(sel);
    if (!s) {
      document.getElementById("inspector-pane").classList.remove("in-group", "member");
      inspector.innerHTML = '<p class="muted">Select a slot</p>';
      inspector.dataset.slot = "";
      closeTipIfGone();
      return;
    }
    var kind = s.media_kind || "text";
    var child = !!s.parent_id;
    var parent = child ? slotById(s.parent_id) : null;
    var pane = document.getElementById("inspector-pane");
    pane.classList.toggle("in-group", child || kind === "group");
    pane.classList.toggle("member", child);
    var html = "";
    if (kind === "group") {
      html += '<div class="where">Group</div>';
    } else if (child) {
      html += '<button type="button" class="where member" id="f-parent">In group · ' + esc((parent && (parent.label || parent.id)) || s.parent_id) + "</button>";
    }
    if (s.also_on && s.also_on.length) {
      html += '<div class="where">Also on ' + esc(s.also_on.join(", ")) + "</div>";
    }
    var curMark = markOf(s);
    var sw = "";
    MARKS.forEach(function (c) {
      sw += '<button type="button" class="swatch" data-mark="' + c + '" title="' + c + '" aria-label="Color ' + c + '" aria-pressed="' + (c === curMark ? "true" : "false") + '" style="background:' + c + '"></button>';
    });
    html += inspSec("slot", "Slot",
      textRow("f-label", "Label", s.label || "") +
      textRow("f-id", "Id", s.id, { readonly: true }) +
      (kind === "group" ? "" : fieldRow("Color",
        '<span class="mark-controls"><span class="swatches">' + sw + "</span>" +
        '<button type="button" class="insp-reset" data-reset="color" aria-label="Reset Color">' + icon("refresh") + "</button></span>",
        "wrap")), true);
    if (kind === "text") {
      var lk = s.look || {};
      var themeOpts = "";
      THEMES.forEach(function (th) {
        themeOpts += '<option value="' + esc(th.id) + '"' + ((s.theme || "plain") === th.id ? " selected" : "") + ">" + esc(th.name) + "</option>";
      });
      var themeNow = s.theme || "plain";
      var themeColors = "";
      if (themeNow !== "plain") {
        var defs = themeColorDefaults(themeNow);
        themeColors =
          colorRow("f-primary", "Primary", lk.primary || defs.primary || "#ffffff", { reset: "primary", themeDefault: defs.primary || "" }) +
          colorRow("f-accent", "Accent", lk.accent || defs.accent || "#ffffff", { reset: "accent", themeDefault: defs.accent || "" });
      }
      html += inspSec("text", "Text",
        '<label class="stack">Text <textarea id="f-text">' + esc(s.text_template || "") + "</textarea></label>" +
        '<label class="stack">YouTube URL or ID <input id="f-youtube" type="text" spellcheck="false" autocomplete="off" placeholder="youtube.com/playlist?list=… or watch?v=…" value="' + esc(s.youtube || "") + '"></label>' +
        opacityRow(s), true);
      html += inspSec("theme", "Theme",
        menuRow("f-theme", "Theme", themeOpts) +
        themeColors, true);
      html += inspSec("font", "Font",
        fontPickerHtml(lk.font || "inter") +
        sliderRow("f-font-size", "Size", lk.font_size || 24, 8, 400, '<span class="unit">pt</span>') +
        menuRow("f-font-weight", "Weight", '<option value="400">Regular</option><option value="600">Semibold</option><option value="700">Bold</option>') +
        colorRow("f-fill", "Fill", lk.fill || "#ffffff") +
        colorRow("f-stroke", "Stroke", lk.stroke || "#111111") +
        sliderRow("f-stroke-w", "Stroke w", lk.stroke_w != null ? lk.stroke_w : 3, 0, 20, '<span class="unit">px</span>') +
        colorRow("f-shadow", "Shadow", lk.shadow || "#111111") +
        sliderRow("f-shadow-w", "Shadow w", lk.shadow_w != null ? lk.shadow_w : 0, 0, 20, '<span class="unit">px</span>') +
        choiceRow("f-align", "Align", [
          { value: "left", label: "left" },
          { value: "center", label: "center" },
          { value: "right", label: "right" },
        ], lk.align || "center") +
        choiceRow("f-v-align", "V align", [
          { value: "top", label: "top" },
          { value: "middle", label: "middle" },
          { value: "bottom", label: "bottom" },
        ], lk.v_align || "middle") +
        menuRow("f-fit", "Fit", '<option value="shrink">shrink</option><option value="wrap">wrap</option><option value="ellipsis">ellipsis</option><option value="ticker">ticker</option>') +
        '<p class="muted">Size is the max; ticker fills the box height and scrolls long lines</p>', false);
    }
    if (kind === "image" || kind === "gif" || kind === "video" || kind === "audio" || kind === "spin") {
      var mediaInner = fileRow(kind, s.media_path) +
        menuRow("f-media", "Existing", "");
      if (kind === "video" || kind === "audio") {
        mediaInner += choiceRow("f-play", "Playback", [
          { value: "once", label: "once" },
          { value: "loop", label: "loop" },
        ], s.playback || "once") +
          sliderRow("f-vol", "Volume", s.volume, 0, 100, '<span class="unit">%</span>');
      }
      if (kind === "image" || kind === "gif" || kind === "video") {
        mediaInner += choiceRow("f-media-fit", "Fit", [
          { value: "contain", label: "Contain" },
          { value: "cover", label: "Cover" },
        ], (s.look && s.look.media_fit) || "contain") + opacityRow(s);
      }
      html += inspSec("media", "Media", mediaInner, true);
    }
    if (kind === "spin") {
      var slk = s.look || {};
      var spinNow = slk.spin === "x" || slk.spin === "tumble" || slk.spin === "still" ? slk.spin : "y";
      var thick = slk.thickness >= 4 && slk.thickness <= 55 ? slk.thickness : 18;
      var spd = slk.spin_speed != null ? slk.spin_speed : 70;
      html += inspSec("spin", "Spin",
        sliderRow("f-thickness", "Thickness", thick, 4, 55) +
        choiceRow("f-spin", "Spin", [
          { value: "y", label: "Spin Y" },
          { value: "x", label: "Spin X" },
          { value: "tumble", label: "Tumble" },
          { value: "still", label: "Still" },
        ], spinNow) +
        sliderRow("f-spin-speed", "Speed", spd, -240, 240), true);
    }
    if (kind === "confetti") {
      var ck = confettiLook(s.look);
      var chips = "";
      ck.colors.forEach(function (c, i) {
        chips += '<span class="palette-chip">' +
          '<button type="button" class="color-swatch" id="f-color-' + i + '-swatch" data-color-for="f-color-' + i + '" style="background:' + esc(c) + '" aria-label="Palette color ' + (i + 1) + '"></button>' +
          '<input id="f-color-' + i + '" type="hidden" value="' + esc(c) + '">' +
          (ck.colors.length > 1 ? '<button type="button" class="palette-x" data-palette-del="' + i + '" aria-label="Remove color">' + icon("x") + "</button>" : "") +
          "</span>";
      });
      if (ck.colors.length < 8) chips += '<button type="button" id="f-palette-add" aria-label="Add color">' + icon("plus") + "</button>";
      html += inspSec("confetti", "Confetti",
        fieldRow("Palette", '<div class="palette">' + chips + "</div>", "wrap") +
        sliderRow("f-density", "Density", ck.density, 1, 400) +
        sliderRow("f-spread", "Spread", ck.spread, 1, 180, '<span class="unit">°</span>') +
        sliderRow("f-aim", "Aim", ck.aim, 0, 359, '<span class="unit">°</span>') +
        sliderRow("f-speed", "Speed", ck.speed, 100, 3000, '<span class="unit">px/s</span>') +
        sliderRow("f-size", "Size", ck.size, 4, 32, '<span class="unit">px</span>') +
        choiceRow("f-play", "Playback", [
          { value: "once", label: "once" },
          { value: "loop", label: "loop" },
        ], s.playback || "once") +
        '<p class="muted">0° points right, clockwise. A new cannon starts at 270°, 12 o\'clock. Spread is the cone, up to a half circle. Density is pieces in one shot, or pieces per second while it stays up.</p>', true);
    }
    if (kind === "smoke") {
      var sk = smokeLook(s.look);
      var smokeChips = "";
      sk.colors.forEach(function (c, i) {
        smokeChips += '<span class="palette-chip">' +
          '<button type="button" class="color-swatch" id="f-color-' + i + '-swatch" data-color-for="f-color-' + i + '" style="background:' + esc(c) + '" aria-label="Palette color ' + (i + 1) + '"></button>' +
          '<input id="f-color-' + i + '" type="hidden" value="' + esc(c) + '">' +
          (sk.colors.length > 1 ? '<button type="button" class="palette-x" data-palette-del="' + i + '" aria-label="Remove color">' + icon("x") + "</button>" : "") +
          "</span>";
      });
      if (sk.colors.length < 8) smokeChips += '<button type="button" id="f-palette-add" aria-label="Add color">' + icon("plus") + "</button>";
      html += inspSec("smoke", "Smoke",
        fieldRow("Palette", '<div class="palette">' + smokeChips + "</div>", "wrap") +
        sliderRow("f-density", "Density", sk.density, 1, 400) +
        smokeSizeRow(sk.size) +
        sliderRow("f-width", "Width", sk.width, 0, 400, '<span class="unit">px</span>') +
        sliderRow("f-turbulence", "Turbulence", sk.turbulence, 0, 100) +
        sliderRow("f-lifetime", "Lifetime", sk.lifetime, 1, 60, '<span class="unit">s</span>') +
        choiceRow("f-play", "Playback", [
          { value: "once", label: "once" },
          { value: "loop", label: "loop" },
        ], s.playback || "once") +
        '<p class="muted">The half-circle is the origin. Width and Size set how wide it is. Size is the puff scale. Lifetime is how long one puff lives. Density is puffs in one shot, or puffs per second while it stays up.</p>', true);
    }
    if (kind === "hearts") {
      var hk = heartsLook(s.look);
      var cards = "";
      hk.hearts.forEach(function (h, i) {
        var open = heartOpen[s.id + ":" + i] !== false;
        var del = hk.hearts.length > 1
          ? '<button type="button" data-heart-del="' + i + '" aria-label="Remove heart">' + icon("x") + "</button>"
          : "";
        var fills = heartFillList(h);
        var chips = "";
        fills.forEach(function (c, fi) {
          chips += '<span class="palette-chip">' +
            '<button type="button" class="color-swatch" id="f-heart-' + i + "-fill-" + fi + '-swatch" data-color-for="f-heart-' + i + "-fill-" + fi + '" style="background:' + esc(c) + '" aria-label="Fill color ' + (fi + 1) + '"></button>' +
            '<input id="f-heart-' + i + "-fill-" + fi + '" type="hidden" value="' + esc(c) + '">' +
            (fills.length > 1 ? '<button type="button" class="palette-x" data-heart-fill-del="' + i + '" data-heart-fill-at="' + fi + '" aria-label="Remove color">' + icon("x") + "</button>" : "") +
            "</span>";
        });
        if (fills.length < 3) chips += '<button type="button" data-heart-fill-add="' + i + '" aria-label="Add color">' + icon("plus") + "</button>";
        cards += '<details class="heart-fold" data-heart-i="' + i + '"' + (open ? " open" : "") + "><summary>" +
          '<canvas class="heart-preview" data-heart-preview="' + i + '" width="22" height="22"></canvas>' +
          del + "</summary><div class=\"insp-body\">" +
          fieldRow("Fill", '<div class="palette">' + chips + "</div>", "wrap") +
          (fills.length >= 2 ? choiceRow("f-heart-" + i + "-dir", "Direction", [
            { value: "up", label: "Up" },
            { value: "down", label: "Down" },
            { value: "left", label: "Left" },
            { value: "right", label: "Right" },
          ], h.dir || "up") : "") +
          colorRow("f-heart-" + i + "-stroke", "Stroke", h.stroke) +
          sliderRow("f-heart-" + i + "-sw", "Stroke w", h.stroke_w, 0, 20, '<span class="unit">px</span>') +
          "</div></details>";
      });
      var addHeart = hk.hearts.length < 6
        ? '<button type="button" id="f-heart-add" aria-label="Add heart">' + icon("plus") + "</button>"
        : "";
      html += inspSec("hearts", "Hearts",
        cards + addHeart +
        sliderRow("f-density", "Density", hk.density, 1, 400) +
        sliderRow("f-speed", "Speed", hk.speed, 100, 3000, '<span class="unit">px/s</span>') +
        sliderRow("f-size", "Size", hk.size, 24, 256, '<span class="unit">px</span>') +
        choiceRow("f-play", "Playback", [
          { value: "once", label: "once" },
          { value: "loop", label: "loop" },
        ], s.playback || "once") +
        '<p class="muted">They rise from the bottom of the box and fade out before the top. Fill is one color, or two or three colors in a gradient. Density is hearts in one shot, or hearts per second while it stays up.</p>', true);
    }
    if (kind === "emote") {
      var ek = emoteLook(s.look);
      html += inspSec("emote", "Emote",
        choiceRow("f-style", "Style", [
          { value: "rain", label: "Rain" },
          { value: "burst", label: "Burst" },
        ], ek.style) +
        choiceRow("f-faces", "Emotes", [
          { value: "one", label: "One" },
          { value: "these", label: "These" },
          { value: "all", label: "All on" },
        ], ek.faces) +
        checkRow("f-linger", "Linger", ek.linger) +
        '<div id="emote-pick" class="emote-grid"></div>' +
        sliderRow("f-density", "Density", ek.density, 1, 400) +
        (ek.style === "burst"
          ? sliderRow("f-spread", "Spread", ek.spread, 1, 180, '<span class="unit">°</span>') +
            sliderRow("f-aim", "Aim", ek.aim, 0, 359, '<span class="unit">°</span>')
          : "") +
        sliderRow("f-speed", "Speed", ek.speed, 100, 3000, '<span class="unit">px/s</span>') +
        sliderRow("f-size", "Size", ek.size, 24, 256, '<span class="unit">px</span>') +
        choiceRow("f-play", "Playback", [
          { value: "once", label: "once" },
          { value: "loop", label: "loop" },
        ], s.playback || "once") +
        '<p class="muted">One is a single emote. These is the ones you turn on here. All on uses every emote left on in Settings. Density is pictures in one shot, or pictures per second while it stays up. Linger bounces them until they rest on the floor.</p>', true);
    }
    if (kind === "wash") {
      var wlk = s.look || {};
      var washOpts = "";
      WASHES.forEach(function (w) {
        washOpts += '<option value="' + esc(w.id) + '"' + ((s.theme || "drift") === w.id ? " selected" : "") + ">" + esc(w.name) + "</option>";
      });
      var washNow = s.theme || "drift";
      var washDefs = washColorDefaults(washNow);
      html += inspSec("wash", "Wash",
        menuRow("f-wash", "Wash", washOpts) +
        opacityRow(s) +
        colorRow("f-primary", "Primary", wlk.primary || washDefs.primary || "#ffffff", { reset: "primary", themeDefault: washDefs.primary || "" }) +
        colorRow("f-accent", "Accent", wlk.accent || washDefs.accent || "#ffffff", { reset: "accent", themeDefault: washDefs.accent || "" }), true);
    }
    if (!child) {
      var lookNow = s.look || {};
      var inn = lookNow.motion || "fade";
      var out = lookNow.motion_out || inn;
      var dur = numRow("f-dur", "Duration", s.duration_ms == null ? "" : s.duration_ms, {
        min: 0,
        placeholder: (kind === "confetti" || kind === "smoke" || kind === "hearts" || kind === "emote") ? "blank = one shot" : "blank = banner",
      });
      var loopPlay = (s.playback || "once") === "loop";
      var timedDur = s.duration_ms != null && s.duration_ms > 0;
      var stayHelp = "In and Out run for Time. Slide uses From and To. Blank duration is a banner until Stop (milliseconds). Default for new slots is 5000.";
      if (kind === "spin") {
        stayHelp = "In and Out run for Time. Slide uses From and To. Blank duration is a banner until Stop (milliseconds). A new spin starts with Duration blank.";
      } else if (kind === "video" || kind === "audio") {
        stayHelp = "In and Out run for Time. Slide uses From and To. Video and audio show at full size with no motion. " +
          (timedDur
            ? (loopPlay ? "Loop repeats until that clock." : "Once: cut if the file is longer, hold the last frame if it ends first.")
            : (loopPlay ? "Blank duration is a banner until Stop. Default for new slots is 5000." : "Blank duration ends when the file ends. Default for new slots is 5000."));
      } else if (kind === "group") {
        stayHelp = "In and Out run for Time. Slide uses From and To. A group that contains video or audio shows at full size with no motion. How long it stays is set on the group. " +
          (timedDur ? "A number stops the whole group." : (staysUntilStop(s) ? "Blank duration is a banner until Stop." : "Blank duration ends when the last once video or audio ends."));
      }
      var motionInner = (kind === "confetti" || kind === "smoke" || kind === "hearts" || kind === "emote")
        ? dur +
          '<p class="muted">' + (kind === "emote"
            ? (timedDur
              ? "A number keeps spraying that many milliseconds, then clears."
              : emoteLook(s.look).linger
              ? "Linger keeps that shot until Stop. Loop sprays while it stays up."
              : loopPlay
              ? "Loop stays until Stop."
              : "Blank and once ends when the pictures are gone. Linger keeps that shot until Stop. Loop stays until Stop.")
            : kind === "hearts"
            ? (timedDur
              ? "A number keeps rising that many milliseconds, then clears."
              : loopPlay
              ? "Loop stays until Stop."
              : "Blank and once is one shot that ends when the hearts are gone. Loop stays until Stop.")
            : (timedDur
              ? "A number keeps spraying that many milliseconds, then clears."
              : loopPlay
              ? "Loop stays until Stop."
              : "Blank and once is one shot that ends when the pieces are gone. Loop stays until Stop.")) + "</p>"
        : kind === "wash"
        ? dur +
          '<p class="muted">' + (timedDur ? "A number keeps the wash that long, then clears." : "Blank stays on until Stop (milliseconds). A number keeps the wash that long, then clears.") + "</p>"
        : choiceRow("f-motion", "In", MOTION_TYPES, inn) +
          (inn === "slide" ? choiceRow("f-motion-from", "From", MOTION_EDGES, lookNow.motion_from || "bottom") : "") +
          choiceRow("f-motion-out", "Out", MOTION_TYPES, out) +
          (out === "slide" ? choiceRow("f-motion-to", "To", MOTION_EDGES, lookNow.motion_to || "bottom") : "") +
          sliderRow("f-motion-ms", "Time", lookNow.motion_ms != null ? lookNow.motion_ms : 200, 0, 2000, '<span class="unit">ms</span>') +
          '<button type="button" id="motion-play">Play</button>' +
          dur +
          '<p class="muted">' + stayHelp + "</p>";
      html += inspSec("motion", "Motion", motionInner, false);
    }
    html += inspSec("transform", "Transform",
      '<div class="geom">' +
      numRow("f-x", "Left", s.x) +
      numRow("f-y", "Top", s.y) +
      (burstSlot(s) ? "" :
        numRow("f-w", "Width", s.w, { readonly: kind === "group" }) +
        numRow("f-h", "Height", s.h, { readonly: kind === "group" })) +
      "</div>" +
      '<p class="muted">' + (burstSlot(s)
        ? "The dot is Left and Top, in canvas pixels."
        : (child
          ? "Pixels inside the group. The group box is the union of its members."
          : (kind === "group"
            ? "Canvas pixels. Width and height are the union of the members."
            : "Canvas pixels."))) + "</p>", false);
    inspector.innerHTML = html;
    inspector.dataset.slot = s.id;
    if (kind === "hearts") paintHeartCards();
    var play = document.getElementById("f-play");
    if (play) play.value = s.playback || "once";
    var styleSel = document.getElementById("f-style");
    if (styleSel) styleSel.value = emoteLook(s.look).style;
    var facesSel = document.getElementById("f-faces");
    if (facesSel) facesSel.value = emoteLook(s.look).faces;
    if (kind === "emote") paintEmotePick(s);
    var lk = s.look || {};
    var fw = document.getElementById("f-font-weight");
    if (fw) fw.value = String(lk.font_weight || 600);
    var fn = document.getElementById("f-font");
    if (fn) fn.value = lk.font || "inter";
    var al = document.getElementById("f-align");
    if (al) al.value = lk.align || "center";
    var va = document.getElementById("f-v-align");
    if (va) va.value = lk.v_align || "middle";
    var fi = document.getElementById("f-fit");
    if (fi) fi.value = lk.fit || "shrink";
    var mo = document.getElementById("f-motion");
    if (mo) mo.value = lk.motion || "fade";
    var moOut = document.getElementById("f-motion-out");
    if (moOut) moOut.value = lk.motion_out || lk.motion || "fade";
    var moFrom = document.getElementById("f-motion-from");
    if (moFrom) moFrom.value = lk.motion_from || "bottom";
    var moTo = document.getElementById("f-motion-to");
    if (moTo) moTo.value = lk.motion_to || "bottom";
    var mediaSel = document.getElementById("f-media");
    if (mediaSel) {
      fetch("/api/media").then(function (r) { return r.json(); }).then(function (m) {
        var selEl = document.getElementById("f-media");
        if (!selEl) return;
        selEl.innerHTML = '<option value="">(pick)</option>';
        (m.files || []).forEach(function (f) {
          if (f.kind && f.kind !== (kind === "spin" ? "image" : kind)) return;
          var o = document.createElement("option");
          o.value = f.path;
          o.dataset.kind = f.kind || "";
          o.textContent = f.path;
          if (f.path === s.media_path) o.selected = true;
          selEl.appendChild(o);
        });
      });
    }
    closeTipIfGone();
  }

  function val(id, fallback) {
    var el = document.getElementById(id);
    if (!el) return fallback;
    return el.value;
  }

  function lookFromForm(s) {
    var prev = s.look || {};
    var look = {
      font: val("f-font", prev.font || "inter"),
      font_size: Math.min(400, Math.max(8, +val("f-font-size", prev.font_size || 24) || 24)),
      font_weight: +val("f-font-weight", prev.font_weight || 600),
      fill: lookHexOK(val("f-fill", "")) ? val("f-fill") : (prev.fill || "#ffffff"),
      stroke: lookHexOK(val("f-stroke", "")) ? val("f-stroke") : (prev.stroke || "#111111"),
      stroke_w: +val("f-stroke-w", prev.stroke_w != null ? prev.stroke_w : 3),
      shadow: (function () {
        var el = document.getElementById("f-shadow");
        if (!el) return undefined;
        return lookHexOK(el.value) ? el.value : (prev.shadow || "#111111");
      })(),
      shadow_w: (function () {
        var el = document.getElementById("f-shadow-w");
        if (!el) return undefined;
        return Math.min(20, Math.max(0, Math.round(+el.value) || 0));
      })(),
      align: val("f-align", prev.align || "center"),
      v_align: val("f-v-align", prev.v_align || "middle"),
      fit: val("f-fit", prev.fit || "shrink"),
      motion: val("f-motion", prev.motion || "fade"),
      motion_out: val("f-motion-out", prev.motion_out || prev.motion || "fade"),
      motion_ms: Math.min(2000, Math.max(0, Math.round(+val("f-motion-ms", prev.motion_ms != null ? prev.motion_ms : 200)) || 0)),
      motion_from: val("f-motion-from", prev.motion_from || "bottom"),
      motion_to: val("f-motion-to", prev.motion_to || "bottom"),
      opacity: (function () {
        var opEl = document.getElementById("f-opacity");
        if (!opEl) return undefined;
        if (String(opEl.value).trim() === "") return prev.opacity != null ? prev.opacity : 100;
        var opN = Math.round(+opEl.value);
        if (!(opN >= 0)) opN = 100;
        return Math.min(100, opN);
      })(),
      media_fit: (function () {
        var fitEl = document.getElementById("f-media-fit");
        if (!fitEl) return undefined;
        return fitEl.value === "cover" ? "cover" : "contain";
      })(),
      mark: (prev.mark && MARKS.indexOf(String(prev.mark).toLowerCase()) >= 0) ? prev.mark : undefined,
      primary: themeColorValue("f-primary", "primary", prev),
      accent: themeColorValue("f-accent", "accent", prev),
    };
    if (s.media_kind === "emote") {
      var ek = emoteLook(prev);
      look.style = val("f-style", ek.style);
      look.faces = val("f-faces", ek.faces);
      var lingerEl = document.getElementById("f-linger");
      look.linger = !!(lingerEl && lingerEl.checked);
      look.density = Math.min(400, Math.max(1, +val("f-density", ek.density) || ek.density));
      look.speed = Math.min(3000, Math.max(100, +val("f-speed", ek.speed) || ek.speed));
      look.size = Math.min(256, Math.max(24, +val("f-size", ek.size) || ek.size));
      if (document.getElementById("f-aim")) {
        look.aim = normDeg(Math.round(normDeg(+val("f-aim", ek.aim))));
        look.spread = Math.min(180, Math.max(1, +val("f-spread", ek.spread) || ek.spread));
      } else {
        look.aim = ek.aim;
        look.spread = ek.spread;
      }
      if (look.faces === "all") look.emotes = [];
      else if (document.getElementById("emote-pick")) look.emotes = selectedEmoteRefs();
      else look.emotes = ek.emotes;
    } else if (s.media_kind === "hearts") {
      var hk = heartsLook(prev);
      look.density = Math.min(400, Math.max(1, +val("f-density", hk.density) || hk.density));
      look.speed = Math.min(3000, Math.max(100, +val("f-speed", hk.speed) || hk.speed));
      look.size = Math.min(256, Math.max(24, +val("f-size", hk.size) || hk.size));
      if (document.querySelector("#inspector [data-heart-i]")) {
        var cards = [];
        var nHeart = document.querySelectorAll("#inspector [data-heart-i]").length;
        for (var hi = 0; hi < nHeart; hi++) {
          var stroke = val("f-heart-" + hi + "-stroke", "");
          var prevH = hk.hearts[hi] || {};
          var fills = [];
          for (var fi = 0; fi < 3; fi++) {
            var fv = val("f-heart-" + hi + "-fill-" + fi, "");
            if (!fv) break;
            fills.push(lookHexOK(fv) ? fv.toLowerCase() : ((heartFillList(prevH)[fi]) || "#ee6b6b"));
          }
          if (!fills.length) fills = heartFillList(prevH);
          cards.push(oneHeart({
            fill: fills[0],
            fills: fills.length >= 2 ? fills : [],
            dir: val("f-heart-" + hi + "-dir", prevH.dir || "up"),
            stroke: lookHexOK(stroke) ? stroke.toLowerCase() : (prevH.stroke || "#111111"),
            stroke_w: Math.min(20, Math.max(0, +val("f-heart-" + hi + "-sw", prevH.stroke_w || 0) || 0)),
          }));
        }
        if (!cards.length) cards.push(oneHeart({}));
        look.hearts = cards;
      } else {
        look.hearts = hk.hearts;
      }
      delete look.heart_on;
    } else if (s.media_kind === "smoke") {
      var sk = smokeLook(prev);
      look.density = Math.min(400, Math.max(1, +val("f-density", sk.density) || sk.density));
      look.size = Math.min(400, Math.max(25, Math.round((+val("f-size", sk.size / 100) || (sk.size / 100)) * 100)));
      var widthEl = document.getElementById("f-width");
      look.width = widthEl && String(widthEl.value).trim() !== "" ? Math.min(400, Math.max(0, Math.round(+widthEl.value))) : sk.width;
      if (!(look.width >= 0)) look.width = sk.width;
      var turbEl = document.getElementById("f-turbulence");
      look.turbulence = turbEl && String(turbEl.value).trim() !== "" ? Math.min(100, Math.max(0, Math.round(+turbEl.value))) : sk.turbulence;
      if (!(look.turbulence >= 0)) look.turbulence = sk.turbulence;
      look.lifetime = Math.min(60, Math.max(1, +val("f-lifetime", sk.lifetime) || sk.lifetime));
      var smokeColors = [];
      for (var si = 0; si < 8; si++) {
        var ssw = document.getElementById("f-color-" + si);
        if (!ssw) break;
        if (lookHexOK(ssw.value)) smokeColors.push(ssw.value.toLowerCase());
      }
      look.colors = smokeColors.length ? smokeColors : sk.colors;
    } else if (document.getElementById("f-spread")) {
      var ck = confettiLook(prev);
      look.aim = normDeg(Math.round(normDeg(+val("f-aim", ck.aim))));
      look.spread = Math.min(180, Math.max(1, +val("f-spread", ck.spread) || ck.spread));
      look.density = Math.min(400, Math.max(1, +val("f-density", ck.density) || ck.density));
      look.speed = Math.min(3000, Math.max(100, +val("f-speed", ck.speed) || ck.speed));
      look.size = Math.min(32, Math.max(4, +val("f-size", ck.size) || ck.size));
      var colors = [];
      for (var i = 0; i < 8; i++) {
        var sw = document.getElementById("f-color-" + i);
        if (!sw) break;
        if (lookHexOK(sw.value)) colors.push(sw.value.toLowerCase());
      }
      look.colors = colors.length ? colors : ck.colors;
    }
    if (s.media_kind === "spin") {
      look.thickness = Math.min(55, Math.max(4, Math.round(+val("f-thickness", prev.thickness || 18)) || 18));
      look.spin = val("f-spin", prev.spin || "y");
      var spEl = document.getElementById("f-spin-speed");
      if (spEl && String(spEl.value).trim() !== "") {
        look.spin_speed = Math.min(240, Math.max(-240, Math.round(+spEl.value)));
        if (!isFinite(look.spin_speed)) look.spin_speed = prev.spin_speed != null ? prev.spin_speed : 70;
      } else {
        look.spin_speed = prev.spin_speed != null ? prev.spin_speed : 70;
      }
    }
    return look;
  }

  // Id change asks. readForm stays sync and uses the id idRename already accepted.
  function idRename(s) {
    if (!s) return Promise.resolve(null);
    if (s.parent_id) return Promise.resolve(s.id);
    var labelEl = document.getElementById("f-label");
    var nid = slotSlug(labelEl ? labelEl.value : "");
    if (!nid) {
      fail("Label needs a letter or number");
      return Promise.resolve(null);
    }
    if (nid === "stop_all" || (nid !== s.id && slotById(nid))) {
      fail("Id already used");
      return Promise.resolve(null);
    }
    if (nid === s.id) return Promise.resolve(s.id);
    return window.heshAsk({
      title: "Change id",
      message: "Changing id creates a new slot; the old URL will 404. Continue?",
      ok: "Continue",
    }).then(function (yes) {
      if (!yes) {
        if (labelEl) labelEl.value = s.label || "";
        applyInspectorPreview();
        return null;
      }
      return nid;
    });
  }

  function withForm(s, fn) {
    return idRename(s).then(function (nid) {
      if (nid == null) return null;
      var body = readForm(s, nid);
      if (!body) return null;
      return Promise.resolve(fn(body)).then(function () { return body; });
    });
  }

  function readForm(s, nid) {
    var durEl = document.getElementById("f-dur");
    var label = document.getElementById("f-label").value;
    nid = nid || s.id;
    var kind = s.media_kind || "text";
    var body = {
      id: nid,
      label: label,
      x: +document.getElementById("f-x").value,
      y: +document.getElementById("f-y").value,
      w: document.getElementById("f-w") ? +document.getElementById("f-w").value : s.w,
      h: document.getElementById("f-h") ? +document.getElementById("f-h").value : s.h,
      z: s.z,
      media_kind: kind,
      media_path: val("f-media", s.media_path || "") || s.media_path || "",
      text_template: val("f-text", s.text_template || ""),
      youtube: kind === "text" ? val("f-youtube", s.youtube || "") : "",
      playback: kind === "wash" ? "loop" : val("f-play", s.playback || "once"),
      duration_ms: durEl ? (durEl.value === "" ? null : +durEl.value) : s.duration_ms,
      volume: document.getElementById("f-vol") ? +document.getElementById("f-vol").value : s.volume,
      theme: kind === "wash" ? val("f-wash", s.theme || "drift") : val("f-theme", s.theme || "plain"),
      parent_id: s.parent_id || "",
      enabled: s.enabled,
      locked: !!s.locked,
      look: lookFromForm(s),
    };
    if (kind !== "text" && kind !== "wash") body.theme = "plain";
    if (kind !== "text") body.text_template = kind === "group" ? "" : body.text_template;
    if (kind === "text" || kind === "group" || kind === "confetti" || kind === "smoke" || kind === "hearts" || kind === "emote" || kind === "wash") body.media_path = "";
    if (kind === "group") body.text_template = "";
    return body;
  }

  function buttonFrom(e) {
    var path = e.composedPath ? e.composedPath() : [];
    for (var i = 0; i < path.length; i++) {
      if (path[i] && path[i].tagName === "BUTTON") return path[i];
    }
    return e.target && e.target.closest ? e.target.closest("button") : null;
  }

  document.getElementById("wrap").addEventListener("click", function (e) {
    var s = slotById(sel);
    if (!s) return;
    var btn = buttonFrom(e);
    var id = btn ? btn.id : e.target.id;
    if (colorPopOpen() && id !== "f-save" && !(btn && btn.classList.contains("color-swatch")) && e.target.id !== iroTarget) {
      var onPlot = e.target.closest && (e.target.closest("#stage-wrap") || e.target.closest("#boxes"));
      if (!onPlot) cancelColorPop();
    }
    if (btn && btn.getAttribute("data-emote") && s.media_kind === "emote") {
      var facesNow = val("f-faces", "these");
      if (facesNow === "one") {
        document.querySelectorAll("#emote-pick [data-emote]").forEach(function (el) {
          el.classList.toggle("off", el !== btn);
        });
      } else {
        btn.classList.toggle("off");
      }
      withForm(s, function (picked) { return persist(s, picked); }).catch(function () {});
      return;
    }
    if (btn && btn.getAttribute("data-palette-del") != null) {
      var kept = (s.media_kind === "smoke" ? smokeLook(s.look) : confettiLook(s.look)).colors.slice();
      kept.splice(+btn.getAttribute("data-palette-del"), 1);
      if (kept.length < 1) return;
      s.look = lookFromForm(s);
      s.look.colors = kept;
      paintInspector();
      withForm(s, function (trimmed) { return persist(s, trimmed); }).catch(function () {});
      return;
    }
    if (btn && btn.getAttribute("data-heart-del") != null) {
      e.preventDefault();
      e.stopPropagation();
      var dropAt = +btn.getAttribute("data-heart-del");
      var keptHearts = heartsLook(lookFromForm(s));
      if (keptHearts.hearts.length < 2) return;
      keptHearts.hearts.splice(dropAt, 1);
      shiftHeartOpen(s.id, dropAt);
      s.look = lookFromForm(s);
      s.look.hearts = keptHearts.hearts;
      delete s.look.heart_on;
      paintInspector();
      withForm(s, function (trimmed) { return persist(s, trimmed); }).catch(function () {});
      return;
    }
    if (btn && btn.getAttribute("data-heart-fill-add") != null) {
      var addAt = +btn.getAttribute("data-heart-fill-add");
      var addHearts = heartsLook(lookFromForm(s));
      var addH = addHearts.hearts[addAt];
      if (!addH) return;
      var addFills = heartFillList(addH).slice();
      if (addFills.length >= 3) return;
      var nextFill = "#ffffff";
      MARKS.forEach(function (c) {
        if (nextFill === "#ffffff" && addFills.indexOf(c) < 0) nextFill = c;
      });
      addFills.push(nextFill);
      addH.fill = addFills[0];
      addH.fills = addFills;
      addH.dir = addH.dir || "up";
      s.look = lookFromForm(s);
      s.look.hearts = addHearts.hearts;
      delete s.look.heart_on;
      paintInspector();
      withForm(s, function (added) { return persist(s, added); }).catch(function () {});
      return;
    }
    if (btn && btn.getAttribute("data-heart-fill-del") != null) {
      var delHeart = +btn.getAttribute("data-heart-fill-del");
      var delFill = +btn.getAttribute("data-heart-fill-at");
      var delHearts = heartsLook(lookFromForm(s));
      var delH = delHearts.hearts[delHeart];
      if (!delH) return;
      var keptFills = heartFillList(delH).slice();
      if (keptFills.length < 2) return;
      keptFills.splice(delFill, 1);
      delH.fill = keptFills[0];
      if (keptFills.length >= 2) {
        delH.fills = keptFills;
        delH.dir = delH.dir || "up";
      } else {
        delete delH.fills;
        delete delH.dir;
      }
      s.look = lookFromForm(s);
      s.look.hearts = delHearts.hearts;
      delete s.look.heart_on;
      paintInspector();
      withForm(s, function (trimmed) { return persist(s, trimmed); }).catch(function () {});
      return;
    }
    if (id === "f-heart-add") {
      var addedHearts = heartsLook(lookFromForm(s));
      if (addedHearts.hearts.length >= 6) return;
      addedHearts.hearts.push(oneHeart({}));
      s.look = lookFromForm(s);
      s.look.hearts = addedHearts.hearts;
      delete s.look.heart_on;
      heartOpen[s.id + ":" + (addedHearts.hearts.length - 1)] = true;
      paintInspector();
      withForm(s, function (added) { return persist(s, added); }).catch(function () {});
      return;
    }
    if (id === "f-palette-add") {
      var have = (s.media_kind === "smoke" ? smokeLook(s.look) : confettiLook(s.look)).colors.slice();
      if (have.length >= 8) return;
      var next = "#ffffff";
      MARKS.forEach(function (c) {
        if (next === "#ffffff" && have.indexOf(c) < 0) next = c;
      });
      have.push(next);
      s.look = lookFromForm(s);
      s.look.colors = have;
      paintInspector();
      withForm(s, function (added) { return persist(s, added); }).catch(function () {});
      return;
    }
    if (btn && btn.classList.contains("color-swatch")) {
      closeFontPop();
      openColorPop(btn.getAttribute("data-color-for"), btn);
      return;
    }
    if (id === "f-font-btn") {
      cancelColorPop();
      var list = document.getElementById("font-pop");
      if (list && !list.hidden) closeFontPop();
      else openFontPop(btn);
      return;
    }
    if (btn && btn.classList.contains("swatch")) {
      var mark = btn.getAttribute("data-mark");
      withForm(s, function (body) {
        body.look.mark = mark;
        return persist(s, body).then(function () { return load(); });
      }).catch(function () {});
      return;
    }
    if (id === "f-parent") {
      onlySel(s.parent_id);
      render();
      return;
    }
    if (id === "f-save") {
      if (colorPopOpen()) saveColorPop();
      else withForm(s, function (body) { return persist(s, body); }).catch(function () {});
    }
    if (id === "f-test") {
      withForm(s, function (fired) {
      return persist(s, fired).then(function () {
        var links = linksOf(slotById(fired.id) || fired);
        if (!links || !links.fire) throw new Error("links");
        return window.heshPopupPost(links.fire);
      }).then(function (r) {
        if (!r.ok) return errMsg(r).then(fail);
        var fid = fireId(fired);
        var fs = slotById(fid);
        if (fs) {
          fs.visible = true;
          paintSlotTree(fs);
          resetSpinTree(fs);
          if (fs.media_kind === "confetti") startConfettiPreview(fs);
          if (fs.media_kind === "smoke") startSmokePreview(fs);
          if (fs.media_kind === "hearts") startHeartsPreview(fs);
          if (fs.media_kind === "emote") startEmotePreview(fs);
        }
        var live = fs || fired;
        setStatus(staysUntilStop(live) ? "Fired (banner — Stop to end)" : "Fired " + fid);
      }).catch(function (err) {
        if (!err || !err.save) fail("Fire failed");
      });
      });
    }
    if (id === "f-update") {
      withForm(s, function (upd) {
      return persist(s, upd).then(function () {
        var links = linksOf(slotById(upd.id) || upd);
        if (!links || !links.update) throw new Error("links");
        return window.heshPopupPost(links.update);
      }).then(function (r) {
        if (!r.ok) return errMsg(r).then(fail);
        setStatus("Updated " + fireId(upd));
        return load();
      }).catch(function (err) {
        if (!err || !err.save) fail("Update failed");
      });
      });
    }
    if (id === "f-stop") {
      var stopLinks = linksOf(s);
      if (!stopLinks || !stopLinks.stop) { fail("Stop failed"); return; }
      window.heshPopupPost(stopLinks.stop).then(function (r) {
        if (r.ok) {
          var hid = slotById(fireId(s));
          if (hid) {
            hid.visible = false;
            paintSlotTree(hid);
            stopConfettiPreview(hid.id);
            stopSmokePreview(hid.id);
            stopHeartsPreview(hid.id);
            stopEmotePreview(hid.id);
          }
          setStatus("Stopped " + fireId(s));
        } else errMsg(r).then(fail);
      }).catch(function () { fail("Stop failed"); });
    }
    if (id === "f-copy") {
      var fireLinks = linksOf(s);
      var fireAbs = fireLinks && window.heshPopupAbs(fireLinks.copy_fire);
      if (!fireAbs) { fail("Copy failed"); return; }
      copyText(fireAbs).then(function () { setStatus("Copied fire URL"); }).catch(function () { fail("Copy failed"); });
    }
    if (id === "f-copy-update") {
      var updLinks = linksOf(s);
      var updAbs = updLinks && window.heshPopupAbs(updLinks.copy_update);
      if (!updAbs) { fail("Copy failed"); return; }
      copyText(updAbs).then(function () { setStatus("Copied update URL"); }).catch(function () { fail("Copy failed"); });
    }
  });
  document.getElementById("font-pop").addEventListener("click", function (e) {
    var b = e.target.closest("[data-font]");
    if (b) pickFont(b.getAttribute("data-font"));
  });
  document.addEventListener("click", function (e) {
    var t = e.target;
    if (!t.closest) return;
    if (!t.closest("#font-pop") && t.id !== "f-font-btn") closeFontPop();
    if (!t.closest("#add-overlay") && t.id !== "add-slot") closeAdd();
  });
  document.getElementById("color-hex").addEventListener("input", function () {
    if (!iroTarget || !lookHexOK(this.value)) return;
    setLookColor(iroTarget, this.value.toLowerCase(), false);
    applyInspectorPreview();
  });
  document.getElementById("color-hex").addEventListener("keydown", function (e) {
    if (e.key === "Enter") {
      e.preventDefault();
      saveColorPop();
    }
  });
  document.getElementById("color-save").addEventListener("click", saveColorPop);
  document.getElementById("color-cancel").addEventListener("click", cancelColorPop);
  document.addEventListener("keydown", function (e) {
    if (!(e.ctrlKey || e.metaKey) || String(e.key).toLowerCase() !== "s") return;
    var settingsOverlay = document.getElementById("settings-overlay");
    if (settingsOverlay && !settingsOverlay.hidden) return;
    if (rename) {
      e.preventDefault();
      endLayerRename(true);
      return;
    }
    var s = slotById(sel);
    if (!s) return;
    e.preventDefault();
    if (!textOverlay.hidden) {
      syncTextSourceToForm();
      var src = document.getElementById("text-source");
      if (src) textDraft = src.value;
    }
    if (colorPopOpen()) {
      saveColorPop();
      return;
    }
    withForm(s, function (body) { return persist(s, body); }).catch(function () {});
  });
  inspector.addEventListener("click", function (e) {
    var play = e.target.closest && e.target.closest("#motion-play");
    if (play) {
      e.preventDefault();
      playMotion();
      return;
    }
    var choice = e.target.closest && e.target.closest("[data-choice]");
    if (!choice || !inspector.contains(choice)) return;
    var group = choice.closest(".choice");
    var input = group && group.querySelector("input");
    if (!input) return;
    input.value = choice.getAttribute("data-choice");
    group.querySelectorAll("[data-choice]").forEach(function (b) {
      b.setAttribute("aria-pressed", b === choice ? "true" : "false");
    });
    input.dispatchEvent(new Event("change", { bubbles: true }));
  });
  inspector.addEventListener("click", function (e) {
    var btn = e.target.closest && e.target.closest(".insp-reset");
    if (!btn) return;
    e.preventDefault();
    e.stopPropagation();
    cancelColorPop();
    var s = slotById(sel);
    if (!s) return;
    var sec = btn.getAttribute("data-reset");
    if (sec === "font") resetLookKnobs(s);
    else if (sec === "color") resetColor(s);
    else if (sec === "primary" || sec === "accent") resetThemeColor(s, sec);
    else if (sec === "motion") resetMotion(s);
    else if (sec === "confetti") resetConfetti(s);
    else if (sec === "smoke") resetSmoke(s);
    else if (sec === "hearts") resetHearts(s);
    else if (sec === "emote") resetEmote(s);
  }, true);
  // Double-click the track Resets that knob. The number still selects its digits.
  inspector.addEventListener("dblclick", function (e) {
    var row = e.target.closest && e.target.closest("label.slider");
    if (!row || (e.target.type === "number")) return;
    var num = row.querySelector('input[type="number"]');
    var s = slotById(sel);
    if (!num || !s) return;
    var def = sliderDefault(num.id, s);
    if (def == null) return;
    e.preventDefault();
    num.value = def;
    syncSlider(num);
    applyInspectorPreview();
    num.dispatchEvent(new Event("change", { bubbles: true }));
  });
  inspector.addEventListener("toggle", function (e) {
    var el = e.target;
    if (el.classList && el.classList.contains("heart-fold")) {
      var slot = slotById(sel);
      var idx = el.getAttribute("data-heart-i");
      if (slot && idx != null) heartOpen[slot.id + ":" + idx] = el.open;
      return;
    }
    if (!el.classList || !el.classList.contains("insp-sec")) return;
    var id = el.getAttribute("data-sec");
    if (!id) return;
    inspOpen[id] = el.open;
    saveInspOpen();
  }, true);
  function paintSlider(num) {
    if (!num) return;
    var range = document.getElementById(num.id + "-range");
    if (range) range.value = num.value;
    var row = num.closest && num.closest("label.slider");
    if (row) row.style.setProperty("--p", sliderPct(num.value, num.min, num.max) + "%");
  }

  function syncSlider(el) {
    var forId = el.getAttribute && el.getAttribute("data-for");
    var num = null;
    if (forId) {
      num = document.getElementById(forId);
      if (num) num.value = el.value;
    } else if (el.id && el.type === "number") {
      num = el;
      forId = el.id;
    }
    if (num) paintSlider(num);
    return forId || el.id;
  }

  inspector.addEventListener("focusin", function (e) {
    var id = e.target && e.target.id;
    if (id !== "f-x" && id !== "f-y" && id !== "f-w" && id !== "f-h") return;
    if (geomBefore) return;
    geomBefore = snapAll();
    geomSel0 = sel;
  });
  inspector.addEventListener("input", function (e) {
    var id = syncSlider(e.target);
    if (id === "f-fill" || id === "f-stroke" || id === "f-shadow" || id === "f-primary" || id === "f-accent") {
      if (!lookHexOK(e.target.value)) return;
      setLookColor(id, e.target.value, false);
      applyInspectorPreview();
      return;
    }
    if (id === "f-x" || id === "f-y" || id === "f-w" || id === "f-h") {
      if (isLocked(slotById(sel))) return;
      if (!geomBefore) {
        geomBefore = snapAll();
        geomSel0 = sel;
      }
      applyInspectorPreview();
      return;
    }
    if (id === "f-label" || id === "f-text" || id === "f-theme" || id === "f-wash" ||
        id === "f-font" || id === "f-font-size" || id === "f-font-weight" || id === "f-stroke-w" || id === "f-shadow-w" || id === "f-align" || id === "f-v-align" || id === "f-fit" || id === "f-youtube" || id === "f-opacity" || id === "f-media-fit" ||
        id === "f-aim" || id === "f-spread" || id === "f-density" || id === "f-speed" || id === "f-size" ||
        id === "f-width" || id === "f-turbulence" || id === "f-lifetime" ||
        id === "f-thickness" || id === "f-spin-speed" ||
        (id && id.indexOf("f-heart-") === 0)) {
      if (id && /^f-heart-\d+-(fill-\d+|stroke)$/.test(id)) {
        if (!lookHexOK(e.target.value)) return;
        setLookColor(id, e.target.value, false);
      }
      applyInspectorPreview();
    }
  });
  inspector.addEventListener("change", function (e) {
    if (e.target.id === "f-file" && e.target.files[0]) {
      uploadPickedFile(e.target.files[0]);
      return;
    }
    if (e.target.id === "f-media" && e.target.value) {
      var s = slotById(sel);
      if (!s) return;
      var opt = e.target.selectedOptions && e.target.selectedOptions[0];
      var kind = (opt && opt.dataset.kind) || s.media_kind;
      assignMedia(s, e.target.value, kind);
      return;
    }
    if (e.target.id === "f-id") return;
    if ((e.target.id === "f-fill" || e.target.id === "f-stroke" || e.target.id === "f-shadow" || e.target.id === "f-primary" || e.target.id === "f-accent") && !lookHexOK(e.target.value)) return;
    var field = syncSlider(e.target);
    var persistIds = { "f-x": 1, "f-y": 1, "f-w": 1, "f-h": 1, "f-label": 1, "f-text": 1, "f-youtube": 1, "f-play": 1, "f-dur": 1, "f-vol": 1, "f-theme": 1, "f-wash": 1,
      "f-font": 1, "f-font-size": 1, "f-font-weight": 1, "f-fill": 1, "f-stroke": 1, "f-stroke-w": 1, "f-shadow": 1, "f-shadow-w": 1, "f-align": 1, "f-v-align": 1, "f-fit": 1, "f-motion": 1,
      "f-motion-out": 1, "f-motion-from": 1, "f-motion-to": 1, "f-motion-ms": 1,
      "f-primary": 1, "f-accent": 1, "f-aim": 1, "f-spread": 1, "f-density": 1, "f-speed": 1, "f-size": 1,
      "f-width": 1, "f-turbulence": 1, "f-lifetime": 1,
      "f-style": 1, "f-faces": 1, "f-linger": 1, "f-opacity": 1, "f-media-fit": 1,
      "f-thickness": 1, "f-spin": 1, "f-spin-speed": 1 };
    if (!persistIds[field] && !(field && field.indexOf("f-heart-") === 0)) return;
    if (colorPopOpen() && field === iroTarget) return;
    if (colorPopOpen()) cancelColorPop();
    var s = slotById(sel);
    if (!s) return;
    var geom = field === "f-x" || field === "f-y" || field === "f-w" || field === "f-h";
    if (geom && isLocked(s)) return;
    var before = geom ? geomBefore : null;
    var sel0 = geom ? geomSel0 : null;
    if (geom) {
      geomBefore = null;
      geomSel0 = null;
    }
    var p = withForm(s, function (body) {
      applyInspectorPreview();
      return persist(s, body);
    }).catch(function () {});
    if (geom) trackWrite(before || snapAll(), sel0, p);
  });
  document.addEventListener("dragover", function (e) {
    if (!dtHasFiles(e)) return;
    e.preventDefault();
    var zone = fileDropZone(e);
    e.dataTransfer.dropEffect = zone ? "copy" : "none";
    inspector.querySelectorAll(".file-drop").forEach(function (el) {
      el.classList.toggle("over", el === zone);
    });
  });
  document.addEventListener("dragleave", function (e) {
    var zone = fileDropZone(e);
    if (zone && e.relatedTarget && zone.contains(e.relatedTarget)) return;
    if (zone) zone.classList.remove("over");
    if (!e.relatedTarget) clearFileDropOver();
  });
  document.addEventListener("drop", function (e) {
    if (!dtHasFiles(e)) return;
    e.preventDefault();
    var zone = fileDropZone(e);
    clearFileDropOver();
    if (!zone) return;
    uploadPickedFile(e.dataTransfer.files[0]);
  });

  list.addEventListener("click", function (e) {
    var eye = e.target.closest("[data-eye]");
    if (!eye) return;
    e.preventDefault();
    e.stopPropagation();
  });

  function clearDropMarks() {
    list.querySelectorAll(".drop-before, .drop-after, .drop-into, .dragging").forEach(function (el) {
      el.classList.remove("drop-before", "drop-after", "drop-into", "dragging");
    });
  }

  function dropTarget(clientY, dragId) {
    var dragSlot = slotById(dragId);
    if (!dragSlot) return null;
    var bounds = list.getBoundingClientRect();
    if (clientY < bounds.top || clientY > bounds.bottom) return null;
    var rows = list.querySelectorAll(".row");
    var hit = null;
    for (var i = 0; i < rows.length; i++) {
      var r = rows[i].getBoundingClientRect();
      if (clientY >= r.top && clientY < r.bottom) { hit = rows[i]; break; }
    }
    if (!hit) {
      var rest = siblingsOf("").filter(function (c) { return c.id !== dragId; });
      return { parentId: "", index: rest.length, into: false, hitId: "", after: true };
    }
    var id = hit.parentElement.dataset.id;
    var s = slotById(id);
    if (!s) return null;
    var rr = hit.getBoundingClientRect();
    var rel = rr.height ? (clientY - rr.top) / rr.height : 0.5;
    var after = rel >= 0.5;
    if (s.media_kind === "group" && !s.parent_id && rel > 0.25 && rel < 0.75) {
      if (dragSlot.media_kind === "group" || id === dragId) return null;
      return { parentId: id, index: 0, into: true, hitId: id, after: false };
    }
    if (dragSlot.media_kind === "group" && s.parent_id) {
      s = slotById(s.parent_id) || s;
      id = s.id;
    }
    var parentId = dragSlot.media_kind === "group" ? "" : (s.parent_id || "");
    var sibs = siblingsOf(parentId).filter(function (c) { return c.id !== dragId; });
    var idx;
    if (id === dragId) {
      var at = siblingsOf(parentId).findIndex(function (c) { return c.id === dragId; });
      idx = after ? at + 1 : at;
      if (idx < 0) idx = 0;
    } else {
      idx = sibs.findIndex(function (c) { return c.id === id; });
      if (idx < 0) idx = sibs.length;
      else if (after) idx += 1;
    }
    return { parentId: parentId, index: idx, into: false, hitId: id, after: after };
  }

  function showDrop(dragId, t) {
    clearDropMarks();
    var row = list.querySelector('li[data-id="' + dragId + '"] > .row');
    if (row) row.classList.add("dragging");
    if (!t) return;
    if (t.into) {
      var host = list.querySelector('li[data-id="' + t.hitId + '"]');
      if (host) host.classList.add("drop-into");
      return;
    }
    if (!t.hitId) {
      var tops = list.querySelectorAll(":scope > li");
      var last = tops[tops.length - 1];
      if (last) last.classList.add("drop-after");
      return;
    }
    var li = list.querySelector('li[data-id="' + t.hitId + '"]');
    if (li) li.classList.add(t.after ? "drop-after" : "drop-before");
  }

  function setGrab(on) {
    document.body.classList.toggle("grabbing", !!on);
  }

  function endLayerDrag(e) {
    if (!layerDrag) return;
    var job = layerDrag;
    layerDrag = null;
    setGrab(false);
    var t = job.on ? dropTarget(e.clientY, job.id) : null;
    clearDropMarks();
    if (t) moveLayer(job.id, t.parentId, t.index);
    else if (job.on) render();
    else layerDragMoved = false;
  }

  list.addEventListener("pointerdown", function (e) {
    if (e.button !== 0) return;
    eatRowClick = false;
    if (e.target.closest("#layer-rename")) return;
    if (rename) {
      var eye = e.target.closest("[data-eye]");
      var chev = e.target.closest("[data-chev]");
      var rowR = e.target.closest(".row");
      var nextId = rowR && rowR.parentElement && rowR.parentElement.dataset.id;
      finishLayerRename(takeLayerRename());
      if (nextId) {
        onlySel(nextId);
        setHover("");
      }
      eatRowClick = true;
      if (eye) toggleEye(slotById(eye.getAttribute("data-eye")));
      else if (chev) {
        var gid = chev.getAttribute("data-chev");
        if (layerFold[gid] === false) delete layerFold[gid];
        else layerFold[gid] = false;
        saveLayerFold();
        render();
      } else render();
      return;
    }
    if (e.detail > 1 && e.target.closest(".layer-name")) {
      layerDrag = null;
      layerDragMoved = false;
      return;
    }
    if (e.target.closest("[data-eye]") || e.target.closest("[data-lock]") || e.target.closest("[data-chev]")) return;
    var row = e.target.closest(".row");
    if (!row || !list.contains(row)) return;
    var id = row.parentElement.dataset.id;
    if (!id) return;
    if (e.shiftKey) return;
    // Hidden siblings still have a z. Reordering the visible rows would bury the slot among them.
    if (layerQuery()) return;
    layerDrag = { id: id, x: e.clientX, y: e.clientY, on: false };
    layerDragMoved = false;
    onlySel(id);
    setHover("");
    row.setPointerCapture(e.pointerId);
  });
  list.addEventListener("pointermove", function (e) {
    if (!layerDrag) return;
    if (!layerDrag.on) {
      if (Math.abs(e.clientX - layerDrag.x) < 4 && Math.abs(e.clientY - layerDrag.y) < 4) return;
      layerDrag.on = true;
      layerDragMoved = true;
      setGrab(true);
      setHover("");
    }
    showDrop(layerDrag.id, dropTarget(e.clientY, layerDrag.id));
  });
  list.addEventListener("pointerover", function (e) {
    if (layerDrag && layerDrag.on) return;
    var row = e.target.closest(".row");
    if (!row || !list.contains(row)) return;
    var id = row.parentElement && row.parentElement.dataset.id;
    setHover(id || "");
  });
  list.addEventListener("pointerout", function (e) {
    var to = e.relatedTarget;
    if (to && list.contains(to) && to.closest(".row")) return;
    if (!to) return;
    var row = e.target.closest(".row");
    if (!row || !list.contains(row)) return;
    var id = row.parentElement && row.parentElement.dataset.id;
    if (id && hoverId === id) setHover("");
  });
  list.addEventListener("pointerup", endLayerDrag);
  list.addEventListener("pointercancel", function () {
    layerDrag = null;
    layerDragMoved = false;
    setGrab(false);
    clearDropMarks();
    render();
  });

  var slotMenu = document.getElementById("slot-menu");
  var slotMenuIx = 0;

  function closeSlotMenu() {
    if (!slotMenu || slotMenu.hidden) return;
    if (slotMenu.contains(document.activeElement)) document.activeElement.blur();
    slotMenu.hidden = true;
  }
  window.heshHideSlotMenu = closeSlotMenu;

  function hideFileMenu() {
    if (window.heshHideFileMenu) window.heshHideFileMenu();
  }

  function slotMenuItems() {
    return slotMenu.querySelectorAll("button");
  }

  function markSlotMenu(i) {
    var items = slotMenuItems();
    if (!items.length) return;
    slotMenuIx = i;
    items.forEach(function (b, n) { b.classList.toggle("sel", n === i); });
    items[i].focus();
  }

  function moveSlotMenu(dir) {
    var items = slotMenuItems();
    var i = slotMenuIx;
    var n;
    for (n = 0; n < items.length; n++) {
      i = (i + dir + items.length) % items.length;
      if (!items[i].disabled) {
        markSlotMenu(i);
        return;
      }
    }
  }

  function placeSlotMenu(x, y) {
    slotMenu.style.visibility = "hidden";
    slotMenu.style.left = "0px";
    slotMenu.style.top = "0px";
    slotMenu.hidden = false;
    var w = slotMenu.offsetWidth;
    var h = slotMenu.offsetHeight;
    var left = x;
    var top = y;
    if (left + w > window.innerWidth) left = x - w;
    if (top + h > window.innerHeight) top = y - h;
    if (left < 0) left = 0;
    if (top < 0) top = 0;
    slotMenu.style.left = left + "px";
    slotMenu.style.top = top + "px";
    slotMenu.style.visibility = "";
  }

  // Slot menu item. menuRow builds inspector selects; a second function with that name replaces it.
  function slotMenuRow(act, ic, label, shortcut, disabled, sep) {
    return '<button type="button" role="menuitem" data-act="' + act + '"' +
      (disabled ? " disabled" : "") +
      (sep ? ' class="sep"' : "") + ">" +
      icon(ic) + "<span>" + label + "</span>" +
      (shortcut ? '<span class="kbd">' + shortcut + "</span>" : "") +
      "</button>";
  }

  function openSlotMenu(x, y, kind) {
    hideFileMenu();
    if (kind === "add") {
      slotMenu.innerHTML = slotMenuRow("add", "plus", "Add slot", "", false, false);
    } else {
      var s = slotById(sel);
      var on = isOn(s);
      slotMenu.innerHTML =
        slotMenuRow("eye", on ? "eye" : "eye-off", on ? "Hide" : "Show", "", false, false) +
        slotMenuRow("rename", "letter-t", "Rename", "F2", selectedIds().length > 1, false) +
        slotMenuRow("group", "folder", "Group", "", document.getElementById("group-slot").disabled, false) +
        slotMenuRow("ungroup", "folder-minus", "Ungroup", "", document.getElementById("ungroup-slot").disabled, false) +
        slotMenuRow("dup", "copy", "Duplicate", "Ctrl+D", document.getElementById("dup-slot").disabled, false) +
        slotMenuRow("trash", "trash", "Trash", "Delete", document.getElementById("del-slot").disabled, true);
    }
    placeSlotMenu(x, y);
    var items = slotMenuItems();
    var i = 0;
    while (i < items.length && items[i].disabled) i++;
    if (i >= items.length) i = 0;
    markSlotMenu(i);
  }

  function runSlotMenu(act) {
    closeSlotMenu();
    if (act === "add") {
      openAdd();
      return;
    }
    if (act === "eye") {
      toggleEye(slotById(sel));
      return;
    }
    if (act === "rename") {
      beginRename(sel);
      return;
    }
    if (act === "group") document.getElementById("group-slot").click();
    if (act === "ungroup") document.getElementById("ungroup-slot").click();
    if (act === "dup") document.getElementById("dup-slot").click();
    if (act === "trash") document.getElementById("del-slot").click();
  }

  slotMenu.addEventListener("click", function (e) {
    e.stopPropagation();
    var b = e.target.closest("button");
    if (!b || b.disabled) return;
    runSlotMenu(b.getAttribute("data-act"));
  });
  slotMenu.addEventListener("pointerover", function (e) {
    var b = e.target.closest("button");
    if (!b || b.disabled || !slotMenu.contains(b)) return;
    var items = slotMenuItems();
    var i;
    for (i = 0; i < items.length; i++) {
      if (items[i] === b) {
        markSlotMenu(i);
        return;
      }
    }
  });
  slotMenu.addEventListener("contextmenu", function (e) {
    e.preventDefault();
    e.stopPropagation();
    closeSlotMenu();
  });
  document.addEventListener("click", function (e) {
    if (slotMenu.hidden || slotMenu.contains(e.target)) return;
    closeSlotMenu();
  });
  // Plot pointerdown selects and rebuilds the boxes, so the click never arrives.
  document.addEventListener("pointerdown", function (e) {
    if (slotMenu.hidden || slotMenu.contains(e.target)) return;
    closeSlotMenu();
  }, true);
  document.addEventListener("contextmenu", function () {
    closeSlotMenu();
  });
  list.addEventListener("contextmenu", function (e) {
    if (e.target.closest("#layer-rename")) return;
    var row = e.target.closest(".row");
    if (!row || !list.contains(row)) return;
    var id = row.parentElement && row.parentElement.dataset.id;
    if (!id) return;
    e.preventDefault();
    e.stopPropagation();
    onlySel(id);
    setHover("");
    render();
    openSlotMenu(e.clientX, e.clientY, "slot");
  });
  function onPlotMenu(e) {
    e.preventDefault();
    e.stopPropagation();
    var p = pointerToCanvas(e);
    var s = frontSlotAt(p.x, p.y);
    if (!s) {
      openSlotMenu(e.clientX, e.clientY, "add");
      return;
    }
    onlySel(s.id);
    setHover("");
    render();
    openSlotMenu(e.clientX, e.clientY, "slot");
  }
  stage.addEventListener("contextmenu", onPlotMenu);
  hint.addEventListener("contextmenu", function (e) {
    e.preventDefault();
    e.stopPropagation();
    openSlotMenu(e.clientX, e.clientY, "add");
  });

  var addSlotBtn = document.getElementById("add-slot");
  var addDialog = document.getElementById("add-overlay");

  function closeAdd() {
    if (addDialog) addDialog.hidden = true;
  }

  function kindIcon(kind) {
    if (kind && kind.media_kind) kind = kind.media_kind;
    return kindIconName(kind);
  }

  function openAdd() {
    var box = document.getElementById("add-existing");
    var lib = state.library || [];
    var blocked = !!addParent();
    document.querySelectorAll("#add-new [data-add-kind]").forEach(function (b) {
      if (topFx(b.getAttribute("data-add-kind"))) b.disabled = blocked;
    });
    if (!lib.length) {
      box.innerHTML = '<p class="muted">Every slot is already on this overlay.</p>';
    } else {
      box.innerHTML = lib.map(function (row) {
        var on = (row.on || []).join(", ");
        return '<button type="button" class="add-row" data-place="' + esc(row.id) + '" data-kind="' + esc(row.media_kind || "") + '">' +
          icon(kindIcon(row.media_kind)) +
          '<span>' + esc(row.label || row.id) + '</span>' +
          (on ? '<span class="on">' + esc(on) + '</span>' : '') +
          '</button>';
      }).join("");
    }
    addDialog.hidden = false;
  }

  function placeExisting(id, kind) {
    closeAdd();
    var parent = addParent();
    if (topFx(kind) || kind === "group") parent = null;
    var body = { overlay_id: state.overlay && state.overlay.id };
    if (parent) body.parent_id = parent.id;
    fetch("/api/slots/" + encodeURIComponent(id) + "/place", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).then(function (r) {
      if (!r.ok) return errMsg(r).then(fail);
      return r.json().then(function (sl) {
        onlySel(sl.id);
        dropRedo();
        return load();
      });
    }).catch(function () { fail("Add failed"); });
  }

  function addSlot(kind, nest) {
    closeAdd();
    // A passed nest (including null) is the parent from the click that asked. Omitted keeps addParent().
    var parent = arguments.length < 2 ? (topFx(kind) ? null : addParent()) : nest;
    if (topFx(kind) && parent) return Promise.resolve(null);
    var label = freshSlotLabel();
    var id, x, y, w, h, z, parentId, dur;
    if (parent) {
      var n = 1;
      while (slotById(parent.id + "-" + n)) n++;
      id = parent.id + "-" + n;
      x = 16; y = 16; w = 160; h = 80;
      z = 1;
      membersOf(parent.id).forEach(function (s) { if ((s.z || 0) >= z) z = s.z + 1; });
      parentId = parent.id;
      dur = null;
      delete layerFold[parent.id];
      saveLayerFold();
    } else {
      id = slotSlug(label);
      x = 80; y = 80; w = 320; h = 180;
      z = 1;
      state.slots.forEach(function (s) { if ((s.z || 0) >= z) z = s.z + 1; });
      parentId = "";
      dur = DEFAULT_DURATION_MS;
    }
    return fetch("/api/slots/" + id, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        id: id, label: label, x: x, y: y, w: w, h: h, z: z,
        media_kind: kind, media_path: "",
        text_template: kind === "text" ? "New slot" : "",
        playback: kind === "wash" ? "loop" : "once",
        duration_ms: kind === "wash" || kind === "spin" ? null : dur, volume: 100, enabled: true, parent_id: parentId,
        theme: kind === "text" ? "base" : kind === "wash" ? "drift" : "plain",
        look: { mark: nextMark() },
        collection_id: state.collection && state.collection.id,
      }),
    }).then(function (r) {
      if (!r.ok) return errMsg(r).then(function (msg) { fail(msg); return null; });
      onlySel(id);
      dropRedo();
      return load().then(function () { return id; });
    });
  }

  addSlotBtn.addEventListener("click", function (e) {
    e.stopPropagation();
    openAdd();
  });
  hint.addEventListener("click", function (e) {
    e.stopPropagation();
    openAdd();
  });
  document.getElementById("add-close").addEventListener("click", closeAdd);
  addDialog.addEventListener("click", function (e) {
    if (e.target === addDialog) closeAdd();
  });
  function onAddKindClick(e) {
    var b = e.target.closest("[data-add-kind]");
    if (!b || b.disabled) return;
    addSlot(b.getAttribute("data-add-kind"));
  }
  document.getElementById("add-new").addEventListener("click", onAddKindClick);
  document.getElementById("add-existing").addEventListener("click", function (e) {
    var b = e.target.closest("[data-place]");
    if (!b) return;
    placeExisting(b.getAttribute("data-place"), b.getAttribute("data-kind"));
  });
  document.getElementById("layer-add").addEventListener("click", onAddKindClick);
  document.getElementById("overlay").addEventListener("change", function () {
    var id = document.getElementById("overlay").value;
    if (!id || (state.overlay && state.overlay.id === id)) return;
    state.overlay = { id: id };
    try { sessionStorage.setItem("hesh-ups-overlay", id); } catch (e) { /* private mode */ }
    onlySel(null);
    forgetHistory();
    load();
  });
  document.getElementById("group-slot").addEventListener("click", groupSelected);
  document.getElementById("ungroup-slot").addEventListener("click", ungroupSelected);
  document.getElementById("dup-slot").addEventListener("click", function () {
    var s = slotById(sel);
    if (!s || s.parent_id) return;
    var before = snapAll();
    var sel0 = sel;
    fetch("/api/slots/" + encodeURIComponent(s.id) + "/duplicate" + overlayQuery(), { method: "POST" }).then(function (r) {
      if (!r.ok) return errMsg(r).then(fail);
      return r.json().then(function (sl) {
        onlySel(sl.id);
        setStatus("Duplicated " + sl.id);
        return load().then(function () { remember(before, sel0); });
      });
    }).catch(function () { fail("Duplicate failed"); });
  });
  document.getElementById("del-slot").addEventListener("click", function () {
    var ids = selectedIds().filter(function (id) {
      var sl = slotById(id);
      return sl && !isLocked(sl);
    });
    ids = ids.filter(function (id) {
      var sl = slotById(id);
      return !(sl.parent_id && ids.indexOf(sl.parent_id) >= 0);
    });
    if (!ids.length) return;
    var before = snapAll();
    var sel0 = sel;
    var chain = Promise.resolve();
    ids.forEach(function (id) {
      chain = chain.then(function () {
        return fetch("/api/slots/" + encodeURIComponent(id) + overlayQuery(), { method: "DELETE" }).then(function (r) {
          return r.json().then(function (body) {
            if (!r.ok) throw new Error((body && body.message) || "Trash failed");
            if (ids.length === 1 && body && body.also_on && body.also_on.length) {
              var label = (state.overlay && state.overlay.label) || "this overlay";
              setStatus("Removed from " + label + ". Still on " + body.also_on.join(", "));
            }
          });
        });
      });
    });
    chain.then(function () {
      onlySel(null);
      return load().then(function () { remember(before, sel0); });
    }).catch(function () {
      onlySel(null);
      fail("Trash failed");
      return load();
    });
  });
  document.getElementById("layer-find").addEventListener("input", applyLayerFind);

  function openSurface(surface) {
    var body = { surface: surface };
    if (surface === "overlay") body.path = overlayPath();
    fetch("/api/view/open", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).catch(function () {});
  }
  document.getElementById("btn-triggers").addEventListener("click", function () { openSurface("triggers"); });
  document.getElementById("btn-overlay").addEventListener("click", function () { openSurface("overlay"); });
  document.getElementById("copy-triggers").addEventListener("click", function () {
    copyText(origin() + "/triggers/").then(function () { setStatus("Copied triggers URL"); }).catch(function () { fail("Copy failed"); });
  });
  document.getElementById("copy-overlay").addEventListener("click", function () {
    copyText(origin() + overlayPath()).then(function () { setStatus("Copied overlay URL"); }).catch(function () { fail("Copy failed"); });
  });
  document.getElementById("stop-all").addEventListener("click", function () {
    if (!state.stop_all) { fail("Stop all failed"); return; }
    window.heshPopupPost(state.stop_all).then(function (r) {
      if (r.ok) {
        state.slots.forEach(function (sl) {
          sl.visible = false;
          stopConfettiPreview(sl.id);
          stopSmokePreview(sl.id);
          stopHeartsPreview(sl.id);
        });
        state.slots.filter(function (sl) { return !sl.parent_id; }).forEach(paintSlotTree);
        setStatus("Stopped all");
      } else errMsg(r).then(fail);
    }).catch(function () { fail("Stop all failed"); });
  });
  var canvasPut = Promise.resolve();
  var canvasFillOverlay = "";
  function putCanvas(w, h) {
    // Blur of Width/Height queues a typed write, then 720p/1080p queues the preset.
    // Serialize so the later click is the size that stays.
    // Pin overlay_id now: a later overlay switch must not land this size on the next canvas.
    var oid = window.heshOverlayID ? window.heshOverlayID() : "";
    canvasPut = canvasPut.catch(function () {}).then(function () {
      return fetch("/api/settings", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ canvas_w: String(w), canvas_h: String(h), overlay_id: oid }) }).then(function (r) {
        if (!r.ok) throw new Error("canvas");
        return load();
      });
    }).catch(function () { return load().catch(function () {}); });
    return canvasPut;
  }
  window.heshPutCanvas = putCanvas;
  function canvasPx(el) {
    var t = String(el.value || "").trim();
    if (!/^[0-9]+$/.test(t)) return 0;
    var n = parseInt(t, 10);
    return n > 0 ? n : 0;
  }
  function fillCanvasSize() {
    var w = document.getElementById("canvas-w");
    var h = document.getElementById("canvas-h");
    if (!state.canvas) return;
    var oid = (state.overlay && state.overlay.id) || "";
    var force = oid !== canvasFillOverlay;
    canvasFillOverlay = oid;
    if (force || document.activeElement !== w) w.value = String(state.canvas.w);
    if (force || document.activeElement !== h) h.value = String(state.canvas.h);
  }
  function writeCanvasSize() {
    var wEl = document.getElementById("canvas-w");
    var hEl = document.getElementById("canvas-h");
    var w = canvasPx(wEl);
    var h = canvasPx(hEl);
    if (!w || !h) {
      if (state.canvas) {
        wEl.value = String(state.canvas.w);
        hEl.value = String(state.canvas.h);
      }
      return;
    }
    if (state.canvas && w === state.canvas.w && h === state.canvas.h) return;
    putCanvas(w, h);
  }
  document.getElementById("btn720").addEventListener("click", function () {
    putCanvas(1280, 720);
  });
  document.getElementById("btn1080").addEventListener("click", function () {
    putCanvas(1920, 1080);
  });
  ["canvas-w", "canvas-h"].forEach(function (id) {
    var el = document.getElementById(id);
    el.addEventListener("change", writeCanvasSize);
    el.addEventListener("keydown", function (e) {
      if (e.key === "Enter") {
        e.preventDefault();
        writeCanvasSize();
      }
    });
  });
  document.getElementById("zoom-out").addEventListener("click", function () {
    var c = plotCenter();
    stepZoom(-1, c.x, c.y);
  });
  document.getElementById("zoom-in").addEventListener("click", function () {
    var c = plotCenter();
    stepZoom(1, c.x, c.y);
  });
  document.getElementById("plot-fit").addEventListener("click", function () {
    plotFit = true;
    layoutPlot();
  });
  ["grid-thirds", "grid-fifths", "grid-center", "grid-safe", "snap"].forEach(function (id) {
    document.getElementById(id).addEventListener("change", function () {
      var g = [];
      if (document.getElementById("grid-thirds").checked) g.push("thirds");
      if (document.getElementById("grid-fifths").checked) g.push("fifths");
      if (document.getElementById("grid-center").checked) g.push("center");
      if (document.getElementById("grid-safe").checked) g.push("safe");
      fetch("/api/settings", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({
        composer_grid: g.length ? g.join(",") : "off",
        composer_snap: document.getElementById("snap").checked ? "1" : "0",
      }) });
      paintGrid();
    });
  });

  document.getElementById("obs-pill").addEventListener("click", function () {
    if (window.heshOpenSettings) window.heshOpenSettings("obs");
  });
  fillChipList(document.getElementById("text-chips-fire"), FIRE_PH);
  addTimeLeftChip(document.getElementById("text-chips-fire"));
  fillChipList(document.getElementById("text-chips-yt"), YT_PH);
  document.getElementById("text-chips-fire").addEventListener("click", function (e) {
    var b = e.target.closest("button");
    if (!b) return;
    if (b.dataset.mark) insertTextAtCaret(b.dataset.mark);
    else if (b.dataset.ph) insertPlaceholder(b.dataset.ph);
  });
  document.getElementById("text-chips-yt").addEventListener("click", function (e) {
    var b = e.target.closest("button");
    if (b && b.dataset.ph) insertPlaceholder(b.dataset.ph);
  });
  document.getElementById("text-custom-insert").addEventListener("click", function () {
    var raw = String(document.getElementById("text-custom").value || "").replace(/^\{|\}$/g, "");
    insertPlaceholder(raw);
  });
  document.getElementById("text-custom").addEventListener("keydown", function (e) {
    if (e.key !== "Enter") return;
    e.preventDefault();
    var raw = String(e.target.value || "").replace(/^\{|\}$/g, "");
    insertPlaceholder(raw);
  });
  document.getElementById("text-source").addEventListener("input", function () {
    syncTextSourceToForm();
    applyInspectorPreview();
    paintTextPreview();
  });
  window.addEventListener("resize", function () {
    if (!textOverlay.hidden) paintTextPreview();
  });
  document.getElementById("text-close").addEventListener("click", cancelTextEditor);
  document.getElementById("text-cancel").addEventListener("click", cancelTextEditor);
  document.getElementById("text-save").addEventListener("click", saveTextEditor);
  inspector.addEventListener("click", function (e) {
    if (e.target.id === "f-text") openTextEditor();
  });
  inspector.addEventListener("focusin", function (e) {
    if (e.target.id === "f-text") openTextEditor();
  });
  function deskDialogOpen() {
    var ids = ["ask-overlay", "settings-overlay", "text-overlay", "add-overlay", "font-pop", "color-pop"];
    for (var i = 0; i < ids.length; i++) {
      var el = document.getElementById(ids[i]);
      if (el && !el.hidden) return true;
    }
    return false;
  }

  function typingTarget(e) {
    var t = e.target;
    if (!t || !t.tagName) return false;
    var tag = t.tagName;
    return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || t.isContentEditable;
  }

  function paintNudge(s) {
    var fx = document.getElementById("f-x");
    if (fx) fx.value = s.x;
    var fy = document.getElementById("f-y");
    if (fy) fy.value = s.y;
    if (s.parent_id) placeGroup(s.parent_id);
    else if (s.media_kind === "group") placeGroup(s.id);
    else {
      var el = boxes.querySelector('.box[data-id="' + s.id + '"]');
      if (el) placeBox(el, s);
    }
  }

  function nudgeOne(s, dx, dy) {
    if (burstSlot(s)) {
      var pt = clampPoint(s.x + dx, s.y + dy);
      s.x = Math.round(pt.x);
      s.y = Math.round(pt.y);
    } else if (s.parent_id) {
      var par = slotById(s.parent_id);
      var ax = (par ? par.x : 0) + s.x + dx;
      var ay = (par ? par.y : 0) + s.y + dy;
      var inner = clampCanvas(ax, ay, s.w, s.h);
      s.x = Math.round(inner.x - (par ? par.x : 0));
      s.y = Math.round(inner.y - (par ? par.y : 0));
      refitGroup(s.parent_id);
    } else {
      var box = clampCanvas(s.x + dx, s.y + dy, s.w, s.h);
      s.x = box.x;
      s.y = box.y;
    }
    paintNudge(s);
  }

  function nudgeSelected(key, shift) {
    var step = shift ? 10 : 1;
    var dx = key === "ArrowLeft" ? -step : key === "ArrowRight" ? step : 0;
    var dy = key === "ArrowUp" ? -step : key === "ArrowDown" ? step : 0;
    if (!dx && !dy) return;
    var ids = selectedIds();
    ids.forEach(function (id) {
      var s = slotById(id);
      if (!s || isLocked(s)) return;
      if (s.parent_id && ids.indexOf(s.parent_id) >= 0) return;
      nudgeOne(s, dx, dy);
    });
  }

  function saveNudge() {
    var before = nudgeBefore;
    var sel0 = nudgeSel0;
    nudgeBefore = null;
    nudgeSel0 = null;
    var batch = [];
    var ids = selectedIds();
    ids.forEach(function (id) {
      var s = slotById(id);
      if (!s || isLocked(s)) return;
      if (s.parent_id && ids.indexOf(s.parent_id) >= 0) return;
      if (s.parent_id) {
        refitGroup(s.parent_id);
        var g = slotById(s.parent_id);
        if (g && batch.indexOf(g) < 0) batch.push(g);
        membersOf(s.parent_id).forEach(function (c) {
          if (batch.indexOf(c) < 0) batch.push(c);
        });
      }
      if (batch.indexOf(s) < 0) batch.push(s);
    });
    if (!batch.length) return;
    trackWrite(before, sel0, putChain(batch));
  }

  var nudgeHeld = {};
  var nudgeDirty = false;

  var HOUSE = {
    "group-slot": { name: "Group", key: "", text: "Puts the selected slots in a new group." },
    "ungroup-slot": { name: "Ungroup", key: "", text: "Lifts members out and removes the group." },
    "dup-slot": { name: "Duplicate", key: "Ctrl+D", text: "Copies this slot onto this overlay." },
    "del-slot": { name: "Trash", key: "Delete", text: "Takes this slot off this overlay." },
    "add-slot": { name: "Add slot", key: "", text: "Opens New and Add existing." },
    "empty-hint": { name: "Add slot", key: "", text: "Opens New and Add existing." },
    "f-save": { name: "Save", key: "Ctrl+S", text: "Writes the slot." },
    "f-test": { name: "Fire", key: "", text: "Puts this slot on stream." },
    "f-update": { name: "Update", key: "", text: "Changes the live slot without playing In again." },
    "f-stop": { name: "Stop", key: "", text: "Takes this slot off stream." },
    "f-copy": { name: "Copy fire URL", key: "", text: "Copies that link." },
    "f-copy-update": { name: "Copy update URL", key: "", text: "Copies that link." },
    "copy-triggers": { name: "Copy triggers URL", key: "", text: "Copies that link." },
    "copy-overlay": { name: "Copy overlay URL", key: "", text: "Copies that link." },
    "btn720": { name: "720p", key: "", text: "Sets this overlay's canvas." },
    "btn1080": { name: "1080p", key: "", text: "Sets this overlay's canvas." },
    "canvas-w": { name: "Width", key: "", text: "Sets this overlay's canvas." },
    "canvas-h": { name: "Height", key: "", text: "Sets this overlay's canvas." },
    "grid-thirds": { name: "thirds", key: "", text: "Grid lines on the plot only." },
    "grid-fifths": { name: "fifths", key: "", text: "Grid lines on the plot only." },
    "grid-center": { name: "center", key: "", text: "Grid lines on the plot only." },
    "grid-safe": { name: "safe", key: "", text: "Grid lines on the plot only." },
    "snap": { name: "Snap", key: "", text: "Locks edges and centers to the grid and other slots." },
    "hints": { name: "Hints", key: "", text: "Shows names, keys, and what each control does." },
    "zoom-out": { name: "Zoom out", key: "", text: "Steps the plot out. Space and the wheel do the same." },
    "zoom-in": { name: "Zoom in", key: "", text: "Steps the plot in. Space and the wheel do the same." },
    "plot-fit": { name: "Fit", key: "", text: "Fits the canvas in the pane and recenters." },
    "stop-all": { name: "Stop all", key: "", text: "Takes every slot off stream." },
    "obs-pill": { name: "OBS pill", key: "", text: "Opens Settings on OBS." },
    "btn-triggers": { name: "Triggers", key: "", text: "Opens that window." },
    "btn-overlay": { name: "Overlay preview", key: "", text: "Opens that window." },
    "collection": { name: "Collection", key: "", text: "The popup set that is on." },
    "overlay": { name: "Overlay", key: "", text: "The canvas you are editing." },
    "pick-file": { name: "Pick a file", key: "", text: "" },
    "open-composer": { name: "Open window", key: "", text: "Opens Composer." },
    "browser-composer": { name: "Open in browser", key: "", text: "Opens Composer in the browser." },
    "copy-composer": { name: "Copy composer URL", key: "", text: "Copies that link." },
    "open-triggers": { name: "Open window", key: "", text: "Opens Triggers." },
    "browser-triggers": { name: "Open in browser", key: "", text: "Opens Triggers in the browser." },
    "copy-triggers-menu": { name: "Copy triggers URL", key: "", text: "Copies that link." },
    "open-overlay": { name: "Open window", key: "", text: "Opens Overlay preview." },
    "browser-overlay": { name: "Open in browser", key: "", text: "Opens Overlay preview in the browser." },
    "copy-overlay-menu": { name: "Copy overlay URL", key: "", text: "Copies that link." },
    "file-col-new": { name: "New collection", key: "", text: "Asks for a name and adds a collection." },
    "file-col-dup": { name: "Duplicate collection", key: "", text: "Asks for a name and copies this collection." },
    "file-col-export": { name: "Export", key: "", text: "Saves this collection as one file." },
    "file-col-import": { name: "Import", key: "", text: "Adds a collection from a file." },
    "file-col-rename": { name: "Rename collection", key: "", text: "Asks for a new name." },
    "file-col-delete": { name: "Delete collection", key: "", text: "Asks, then deletes this collection." },
    "file-ov-new": { name: "New overlay", key: "", text: "Adds an empty overlay at this canvas size." },
    "file-ov-rename": { name: "Rename overlay", key: "", text: "Asks for a new name." },
    "file-ov-delete": { name: "Delete overlay", key: "", text: "Asks, then deletes this overlay." },
    "file-settings": { name: "Settings", key: "", text: "Opens OBS, App, and Emotes." },
    "file-help": { name: "Help", key: "", text: "Opens Pages on Composer." },
    "file-close": { name: "Close", key: "", text: "Closes this window." },
    "file-quit": { name: "Exit", key: "", text: "Quits the app." }
  };

  var hintsOn = false;
  var escapeHadShell = false;
  var tipTimer = 0;
  var tipTarget = null;
  var tipX = 0;
  var tipY = 0;
  var houseTip = document.createElement("div");
  houseTip.id = "house-tip";
  houseTip.hidden = true;
  houseTip.innerHTML = '<div class="house-top"><span class="house-name"></span><span class="kbd"></span></div><div class="house-text"></div>';
  document.body.appendChild(houseTip);

  function houseCopy(el) {
    if (!el || el.nodeType !== 1) return null;
    if (el.closest("#slot-menu") || el.closest("#house-tip")) return null;
    if (el.closest("#add-overlay") || el.closest("#settings-overlay") || el.closest("#text-overlay") || el.closest("#ask-overlay")) return null;
    if (el.hasAttribute("data-eye")) {
      return { name: el.getAttribute("aria-label") === "Hide" ? "Hide" : "Show", key: "", text: "The eye: hides this slot on this overlay, or shows it." };
    }
    if (el.hasAttribute("data-lock")) {
      return { name: "Lock", key: "", text: "Holds this box. Drag, nudge, resize, and Trash skip it." };
    }
    if (el.hasAttribute("data-chev")) {
      return { name: el.getAttribute("aria-label") || "Expand", key: "", text: "Folds or opens the group's members in the list." };
    }
    if (el.classList.contains("insp-reset")) {
      return { name: "Reset", key: "", text: "Restores that section's defaults." };
    }
    if (el.hasAttribute("data-add-kind") && el.closest("#layer-add")) {
      var addKind = el.getAttribute("data-add-kind");
      if (addKind === "hearts") return { name: "hearts", key: "", text: "They rise" };
      if (addKind === "wash") return { name: "wash", key: "", text: "A moving field" };
      return { name: addKind, key: "", text: "Adds a slot of that kind." };
    }
    var key = el.getAttribute("data-house") || "";
    if (!key && el.id && HOUSE[el.id]) key = el.id;
    if (key && HOUSE[key]) return HOUSE[key];
    return null;
  }

  function tipHost(node) {
    var el = node && node.nodeType === 1 ? node : node && node.parentElement;
    while (el && el !== document.body) {
      if (houseCopy(el)) return el;
      el = el.parentElement;
    }
    return null;
  }

  // A disabled button is not a hit target, so the event lands on an ancestor.
  // A menu painted over that button is not an ancestor, so it must not match.
  function hitSkippedButton(el, under) {
    if (!under) return false;
    if (under === el || el.contains(under)) return true;
    var n = el.parentElement;
    while (n) {
      if (n === under) return true;
      n = n.parentElement;
    }
    return false;
  }

  function disabledHostAt(x, y) {
    var under = document.elementFromPoint(x, y);
    var nodes = document.querySelectorAll("button:disabled");
    var i, r, el;
    for (i = nodes.length - 1; i >= 0; i--) {
      el = nodes[i];
      if (!houseCopy(el) || !hitSkippedButton(el, under)) continue;
      r = el.getBoundingClientRect();
      if (r.width === 0 || r.height === 0) continue;
      if (x >= r.left && x <= r.right && y >= r.top && y <= r.bottom) return el;
    }
    return null;
  }

  function hostAt(x, y) {
    var under = document.elementFromPoint(x, y);
    var host = under && tipHost(under);
    if (host) return host;
    return disabledHostAt(x, y);
  }

  function closeTipIfGone() {
    if (tipTarget && !tipTarget.isConnected) hideHouseTip();
  }

  function hideHouseTip() {
    clearTimeout(tipTimer);
    tipTimer = 0;
    tipTarget = null;
    houseTip.hidden = true;
  }

  function fillTip(copy) {
    houseTip.querySelector(".house-name").textContent = copy.name || "";
    var kbd = houseTip.querySelector(".kbd");
    kbd.hidden = !copy.key;
    kbd.textContent = copy.key || "";
    var text = houseTip.querySelector(".house-text");
    text.hidden = !copy.text;
    text.textContent = copy.text || "";
  }

  function moveTip(x, y) {
    houseTip.hidden = false;
    houseTip.style.left = "0px";
    houseTip.style.top = "0px";
    var w = houseTip.offsetWidth;
    var h = houseTip.offsetHeight;
    var left = x + 14;
    var top = y + 16;
    if (left + w > window.innerWidth) left = x - w - 8;
    if (top + h > window.innerHeight) top = y - h - 8;
    if (left < 4) left = 4;
    if (top < 4) top = 4;
    houseTip.style.left = left + "px";
    houseTip.style.top = top + "px";
  }

  function tipsBlocked() {
    if (drag || layerDrag || rename) return true;
    if (slotMenu && !slotMenu.hidden) return true;
    if (deskDialogOpen()) return true;
    return false;
  }

  function armTip(host) {
    if (tipsBlocked()) { hideHouseTip(); return; }
    var copy = houseCopy(host);
    if (!copy) { hideHouseTip(); return; }
    if (host === tipTarget && !houseTip.hidden) {
      moveTip(tipX, tipY);
      return;
    }
    if (host === tipTarget && tipTimer) return;
    clearTimeout(tipTimer);
    tipTimer = 0;
    tipTarget = host;
    if (hintsOn) {
      fillTip(copy);
      moveTip(tipX, tipY);
      return;
    }
    houseTip.hidden = true;
    tipTimer = setTimeout(function () {
      tipTimer = 0;
      if (tipTarget !== host || tipsBlocked()) return;
      if (hostAt(tipX, tipY) !== host) return;
      fillTip(houseCopy(host));
      moveTip(tipX, tipY);
    }, 400);
  }

  function setHints(on) {
    hintsOn = !!on;
    try {
      if (hintsOn) sessionStorage.setItem("hesh-ups-hints", "1");
      else sessionStorage.removeItem("hesh-ups-hints");
    } catch (err) { /* private mode */ }
    var b = document.getElementById("hints");
    if (b) {
      b.setAttribute("aria-pressed", hintsOn ? "true" : "false");
      b.classList.toggle("sel", hintsOn);
    }
    var leg = document.getElementById("plot-legend");
    if (leg) leg.hidden = !hintsOn;
    if (!hintsOn) hideHouseTip();
  }

  document.getElementById("hints").addEventListener("click", function () {
    setHints(!hintsOn);
  });
  try { setHints(sessionStorage.getItem("hesh-ups-hints") === "1"); } catch (err) { setHints(false); }
  document.addEventListener("pointermove", function (e) {
    tipX = e.clientX;
    tipY = e.clientY;
    if (tipsBlocked()) { hideHouseTip(); return; }
    var host = tipHost(e.target) || disabledHostAt(e.clientX, e.clientY);
    if (!host) { hideHouseTip(); return; }
    armTip(host);
  });
  document.addEventListener("pointerdown", function () { hideHouseTip(); });
  // pointerleave does not bubble, so moving onto a disabled button does not close the tip.
  document.documentElement.addEventListener("pointerleave", function (e) {
    if (!e.relatedTarget) hideHouseTip();
  });
  window.addEventListener("blur", hideHouseTip);
  document.addEventListener("keydown", function (e) {
    escapeHadShell = false;
    if (e.key !== "Escape") return;
    var ask = document.getElementById("ask-overlay");
    var settings = document.getElementById("settings-overlay");
    var sb = document.getElementById("sb-overlay");
    escapeHadShell = (!!ask && !ask.hidden) || (!!settings && !settings.hidden) || (!!sb && !sb.hidden);
  }, true);

  document.addEventListener("paste", function (e) {
    if (typingTarget(e) || deskDialogOpen() || rename) return;
    var file = clipboardPicture(e.clipboardData);
    if (!file) return;
    e.preventDefault();
    pastePicture(file);
  });

  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape" && rename && !e.isComposing) {
      e.preventDefault();
      endLayerRename(false);
      return;
    }
    if (!slotMenu.hidden) {
      if (e.key === "Escape") {
        closeSlotMenu();
        e.preventDefault();
        return;
      }
      if (e.key === "ArrowDown") {
        e.preventDefault();
        moveSlotMenu(1);
        return;
      }
      if (e.key === "ArrowUp") {
        e.preventDefault();
        moveSlotMenu(-1);
        return;
      }
      if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
        e.preventDefault();
        return;
      }
      if (e.key === "Enter") {
        e.preventDefault();
        var pick = slotMenuItems()[slotMenuIx];
        if (pick && !pick.disabled) runSlotMenu(pick.getAttribute("data-act"));
        return;
      }
      if (e.key === " ") return;
      closeSlotMenu();
    }
    if (e.key === "Escape") {
      var fontPop = document.getElementById("font-pop");
      var colorPop = document.getElementById("color-pop");
      if ((fontPop && !fontPop.hidden) || (colorPop && !colorPop.hidden)) {
        closeFontPop();
        cancelColorPop();
        return;
      }
      if (addDialog && !addDialog.hidden) {
        closeAdd();
        return;
      }
      if (!textOverlay.hidden) {
        cancelTextEditor();
        return;
      }
      if (deskDialogOpen() || typingTarget(e) || escapeHadShell) return;
      if (e.repeat) return;
      var fileMenu = document.getElementById("file-menu");
      if (fileMenu && !fileMenu.hidden) {
        hideFileMenu();
        return;
      }
      if (hintsOn) {
        setHints(false);
        return;
      }
      if (!sel && !selMore.length) return;
      onlySel(null);
      render();
      return;
    }
    if (e.key === "F2" && !e.repeat && !typingTarget(e) && !deskDialogOpen() && slotById(sel) && selectedIds().length < 2) {
      e.preventDefault();
      beginRename(sel);
      return;
    }
    if (typingTarget(e) || deskDialogOpen()) return;
    if (rename) return;
    if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && !e.repeat) {
      var chord = String(e.key).toLowerCase();
      if (chord === "z") {
        e.preventDefault();
        runUndo();
        return;
      }
      if (chord === "y") {
        e.preventDefault();
        runRedo();
        return;
      }
    }
    if ((e.ctrlKey || e.metaKey) && String(e.key).toLowerCase() === "d" && !e.repeat) {
      var dup = document.getElementById("dup-slot");
      if (!dup || dup.disabled) return;
      e.preventDefault();
      dup.click();
      return;
    }
    if ((e.key === "Delete" || e.key === "Backspace") && !e.repeat) {
      var del = document.getElementById("del-slot");
      if (!del || del.disabled) return;
      e.preventDefault();
      del.click();
      return;
    }
    if (e.key !== "ArrowLeft" && e.key !== "ArrowRight" && e.key !== "ArrowUp" && e.key !== "ArrowDown") return;
    if (!slotById(sel) || drag || (isLocked(slotById(sel)) && selectedIds().every(function (id) {
      var sl = slotById(id);
      return !sl || isLocked(sl);
    }))) return;
    e.preventDefault();
    if (!nudgeDirty) {
      nudgeBefore = snapAll();
      nudgeSel0 = sel;
    }
    nudgeHeld[e.key] = true;
    nudgeDirty = true;
    nudgeSelected(e.key, e.shiftKey);
  });
  document.addEventListener("keyup", function (e) {
    if (!nudgeHeld[e.key]) return;
    delete nudgeHeld[e.key];
    if (Object.keys(nudgeHeld).length || !nudgeDirty) return;
    nudgeDirty = false;
    saveNudge();
  });

  var plotDblMoved = false;
  var plotUpAt = 0;
  boxes.addEventListener("pointerdown", function (ev) {
    if (ev.button) return;
    if (spaceHeld) return;
    if (rename) {
      var p0 = pointerToCanvas(ev);
      var hit = frontSlotAt(p0.x, p0.y);
      finishLayerRename(takeLayerRename());
      if (hit) {
        onlySel(hit.id);
        setHover("");
      }
      render();
      return;
    }
    if (Date.now() - plotUpAt > 500) plotDblMoved = false;
    var p = pointerToCanvas(ev);
    var front = frontSlotAt(p.x, p.y);
    var cur = slotById(sel);
    var handle = "";
    var s = null;
    var pickFront = false;
    if (cur && stageShown(cur)) {
      handle = handleOn(cur, p.x, p.y);
      if (handle || slotHits(cur, p.x, p.y)) {
        s = cur;
        if (!handle) handle = "move";
        pickFront = true;
      }
    }
    if (!s) {
      s = front;
      if (!s) return;
      handle = handleOn(s, p.x, p.y) || "move";
    }
    if (ev.ctrlKey) {
      ctrlSelect(s.id);
      setHover("");
      render();
      return;
    }
    if (sel !== s.id || selMore.length) {
      onlySel(s.id);
      render();
    }
    if (isLocked(s)) return;
    var r = absRect(s);
    drag = {
      handle: handle,
      x: r.x, y: r.y, w: r.w, h: r.h,
      px: p.x, py: p.y,
      sx: ev.clientX, sy: ev.clientY,
      armed: false,
      pickFront: pickFront,
      frontId: front && front.id,
    };
    if (burstSlot(s) && s.media_kind !== "smoke") {
      var lk = s.media_kind === "emote" ? emoteLook(s.look) : confettiLook(s.look);
      drag.fixed = handle === "edge-a" ? normDeg(lk.aim + lk.spread / 2) : normDeg(lk.aim - lk.spread / 2);
    }
    drag.before = snapAll();
    drag.sel0 = sel;
    boxes.setPointerCapture(ev.pointerId);
  });
  boxes.addEventListener("pointermove", function (ev) {
    if (!drag) {
      hoverFromPointer(ev);
      return;
    }
    if (!drag.armed) {
      if (Math.hypot(ev.clientX - drag.sx, ev.clientY - drag.sy) < 4) return;
      drag.armed = true;
      setHover("");
      setGrab(drag.handle === "move");
    }
    var s = slotById(sel);
    if (!s) return;
    var p = pointerToCanvas(ev);
    var dx = p.x - drag.px, dy = p.y - drag.py;
    var hdl = drag.handle;
    if (burstSlot(s)) {
      var elc = boxes.querySelector('.box[data-id="' + s.id + '"]');
      s.look = s.look || {};
      if (hdl === "move") {
        var mx = drag.x + dx, my = drag.y + dy;
        mx += snapDelta([{ p: mx, rate: 1 }], axisGuides(true, ""));
        my += snapDelta([{ p: my, rate: 1 }], axisGuides(false, ""));
        var pt = clampPoint(mx, my);
        s.x = Math.round(pt.x);
        s.y = Math.round(pt.y);
        if (elc) placeBox(elc, s);
      } else if (hdl === "aim") {
        s.look.aim = Math.round(normDeg(Math.atan2(p.y - s.y, p.x - s.x) * 180 / Math.PI));
        if (elc) fillBox(elc, s);
      } else {
        var pointer = normDeg(Math.atan2(p.y - s.y, p.x - s.x) * 180 / Math.PI);
        var next = wedgeFromFixed(drag.fixed, pointer);
        s.look.aim = next.aim;
        s.look.spread = next.spread;
        if (elc) fillBox(elc, s);
      }
      var fa = document.getElementById("f-aim");
      if (fa) { fa.value = s.look.aim || 0; paintSlider(fa); }
      var fsp = document.getElementById("f-spread");
      if (fsp) { fsp.value = s.look.spread || 50; paintSlider(fsp); }
      var fx = document.getElementById("f-x");
      if (fx) fx.value = s.x;
      var fy = document.getElementById("f-y");
      if (fy) fy.value = s.y;
      return;
    }
    var x = drag.x, y = drag.y, w = drag.w, h = drag.h;
    if (hdl === "move") {
      x += dx; y += dy;
    } else {
      if (hdl.indexOf("w") >= 0) { x += dx; w -= dx; }
      if (hdl.indexOf("e") >= 0) { w += dx; }
      if (hdl.indexOf("n") >= 0) { y += dy; h -= dy; }
      if (hdl.indexOf("s") >= 0) { h += dy; }
    }
    w = Math.max(32, w); h = Math.max(32, h);
    var gx = axisGuides(true, s.parent_id || "");
    var gy = axisGuides(false, s.parent_id || "");
    if (hdl === "move") {
      x += snapDelta([{p: x, rate: 1}, {p: x + w / 2, rate: 1}, {p: x + w, rate: 1}], gx);
      y += snapDelta([{p: y, rate: 1}, {p: y + h / 2, rate: 1}, {p: y + h, rate: 1}], gy);
    } else {
      var right = x + w, bottom = y + h;
      if (hdl.indexOf("w") >= 0) {
        x += snapDelta([{p: x, rate: 1}, {p: (x + right) / 2, rate: 0.5}], gx);
        w = right - x;
      }
      if (hdl.indexOf("e") >= 0) {
        w = Math.max(32, right + snapDelta([{p: right, rate: 1}, {p: (x + right) / 2, rate: 0.5}], gx) - x);
      }
      if (hdl.indexOf("n") >= 0) {
        y += snapDelta([{p: y, rate: 1}, {p: (y + bottom) / 2, rate: 0.5}], gy);
        h = bottom - y;
      }
      if (hdl.indexOf("s") >= 0) {
        h = Math.max(32, bottom + snapDelta([{p: bottom, rate: 1}, {p: (y + bottom) / 2, rate: 0.5}], gy) - y);
      }
    }
    var box = clampCanvas(x, y, w, h);
    x = box.x; y = box.y; w = box.w; h = box.h;
    if (s.parent_id) {
      var par = slotById(s.parent_id);
      s.w = Math.round(w);
      s.h = Math.round(h);
      s.x = Math.round(x - (par ? par.x : 0));
      s.y = Math.round(y - (par ? par.y : 0));
      refitGroup(s.parent_id);
    } else {
      s.x = Math.round(x); s.y = Math.round(y); s.w = Math.round(w); s.h = Math.round(h);
    }
    var fx = document.getElementById("f-x");
    if (fx) {
      document.getElementById("f-x").value = s.x;
      document.getElementById("f-y").value = s.y;
      document.getElementById("f-w").value = s.w;
      document.getElementById("f-h").value = s.h;
    }
    if (s.parent_id) placeGroup(s.parent_id);
    else {
      var el = boxes.querySelector('.box[data-id="' + s.id + '"]');
      if (el) {
        placeBox(el, s);
        fitFill(el, s);
        if (s.media_kind === "group") {
          membersOf(s.id).forEach(function (c) {
            var cel = el.querySelector(':scope > .box[data-id="' + c.id + '"]');
            if (cel) {
              placeBox(cel, c);
              fitFill(cel, c);
            }
          });
        }
      }
    }
  });
  boxes.addEventListener("pointerleave", function () {
    setHover("");
  });
  boxes.addEventListener("pointercancel", function () {
    setGrab(false);
    drag = null;
    setHover("");
  });
  boxes.addEventListener("pointerup", function (ev) {
    setGrab(false);
    if (!drag) {
      hoverFromPointer(ev);
      return;
    }
    var pickFront = drag.pickFront;
    var armed = drag.armed;
    var frontId = drag.frontId;
    var before = drag.before;
    var sel0 = drag.sel0;
    drag = null;
    plotDblMoved = plotDblMoved || armed;
    plotUpAt = Date.now();
    if (!armed) {
      if (pickFront && frontId && frontId !== sel) {
        onlySel(frontId);
        render();
      }
      hoverFromPointer(ev);
      return;
    }
    var s = slotById(sel);
    if (s && s.parent_id) {
      refitGroup(s.parent_id);
      var batch = [s];
      var g = slotById(s.parent_id);
      if (g && batch.indexOf(g) < 0) batch.push(g);
      membersOf(s.parent_id).forEach(function (c) {
        if (batch.indexOf(c) < 0) batch.push(c);
      });
      trackWrite(before, sel0, putChain(batch));
    } else if (s) {
      trackWrite(before, sel0, saveSlot(s));
    }
    hoverFromPointer(ev);
  });
  boxes.addEventListener("dblclick", function (ev) {
    if (ev.button) return;
    ev.preventDefault();
    if (plotDblMoved) return;
    if (!textOverlay.hidden) return;
    var block = ["ask-overlay", "settings-overlay", "add-overlay"];
    for (var i = 0; i < block.length; i++) {
      var el = document.getElementById(block[i]);
      if (el && !el.hidden) return;
    }
    var p = pointerToCanvas(ev);
    var s = frontSlotAt(p.x, p.y);
    if (!s || s.media_kind !== "text") return;
    if (nameHit(s, p.x, p.y)) {
      var nr = absRect(s);
      if (!(p.x >= nr.x && p.y >= nr.y && p.x <= nr.x + nr.w && p.y <= nr.y + nr.h)) return;
    }
    if (sel !== s.id || selMore.length) {
      onlySel(s.id);
      render();
    }
    if (!document.getElementById("f-text")) paintInspector();
    openTextEditor();
  });

  if (window.ResizeObserver) {
    new ResizeObserver(fitFills).observe(stage);
    new ResizeObserver(layoutPlot).observe(stageWrap);
  }
  window.addEventListener("resize", layoutPlot);
  layoutPlot();

  function spacePanOk(e) {
    if (typingTarget(e) || deskDialogOpen() || rename) return false;
    if (!slotMenu.hidden) return false;
    return true;
  }
  document.addEventListener("keydown", function (e) {
    if (e.key !== " " || e.repeat || !spacePanOk(e)) return;
    spaceHeld = true;
    paintPlotCursor();
    e.preventDefault();
  });
  document.addEventListener("keyup", function (e) {
    if (e.key !== " ") return;
    spaceHeld = false;
    if (plotPan) {
      plotPan = null;
      paintPlotCursor();
    } else {
      paintPlotCursor();
    }
  });
  window.addEventListener("blur", function () {
    spaceHeld = false;
    plotPan = null;
    paintPlotCursor();
  });
  stageWrap.addEventListener("pointerenter", function () {
    plotOver = true;
    paintPlotCursor();
  });
  stageWrap.addEventListener("pointerleave", function () {
    plotOver = false;
    paintPlotPtr(null);
    paintPlotCursor();
  });
  stageWrap.addEventListener("pointermove", function (ev) {
    paintPlotPtr(ev);
    if (!plotPan) return;
    if (ev.clientX !== plotPan.x || ev.clientY !== plotPan.y) plotFit = false;
    plotLeft = plotPan.left + (ev.clientX - plotPan.x);
    plotTop = plotPan.top + (ev.clientY - plotPan.y);
    layoutPlot();
  });
  stageWrap.addEventListener("pointerdown", function (ev) {
    if (!spaceHeld || ev.button) return;
    ev.preventDefault();
    ev.stopPropagation();
    plotPan = { x: ev.clientX, y: ev.clientY, left: plotLeft, top: plotTop };
    paintPlotCursor();
    stageWrap.setPointerCapture(ev.pointerId);
  }, true);
  stageWrap.addEventListener("pointerup", function () {
    if (!plotPan) return;
    plotPan = null;
    paintPlotCursor();
  });
  stageWrap.addEventListener("pointercancel", function () {
    plotPan = null;
    paintPlotCursor();
  });
  stageWrap.addEventListener("wheel", function (ev) {
    if (!spaceHeld) return;
    ev.preventDefault();
    if (ev.deltaY === 0) return;
    stepZoom(ev.deltaY < 0 ? 1 : -1, ev.clientX, ev.clientY);
  }, { passive: false });
  stageWrap.addEventListener("contextmenu", function (e) {
    if (stage.contains(e.target) || e.target === stage) return;
    onPlotMenu(e);
  });

  window.heshStatus = setStatus;
  window.heshApplyGrid = function (flags, snap) {
    if (gridReady) return;
    applyGridFlags(flags, snap);
  };
  window.heshApplyNameSize = function (v) {
    var n = parseInt(v, 10);
    if (!isFinite(n)) n = 10;
    if (n < 8) n = 8;
    if (n > 24) n = 24;
    stage.style.setProperty("--plot-name-size", n + "px");
  };
  window.heshApplyCanvasBg = function (v) {
    if (v !== "studio_navy" && v !== "checkerboard_big" && v !== "checkerboard_small") v = "black";
    stage.setAttribute("data-bg", v);
  };
  fetch("/api/settings").then(function (r) {
    if (!r.ok) throw new Error("settings");
    return r.json();
  }).then(function (kv) {
    window.heshApplyCanvasBg(kv.composer_canvas_bg);
  }).catch(function () {});
  window.heshReload = function () { return load(); };
  fetch("/api/themes").then(function (r) {
    if (!r.ok) throw new Error("themes");
    return r.json();
  }).then(function (list) {
    if (list && list.length) THEMES = list;
  }).catch(function () {}).then(function () {
    return fetch("/api/washes").then(function (r) {
      if (!r.ok) throw new Error("washes");
      return r.json();
    }).then(function (list) {
      if (list && list.length) WASHES = list;
    }).catch(function () {});
  }).then(function () {
    return fetch("/api/settings");
  }).then(function (r) { return r.json(); }).then(function (kv) {
    if (window.heshFillSettings) window.heshFillSettings(kv);
    return load();
  }).then(function () {
    setInterval(function () {
      fetch("/api/state").then(function (r) {
        if (!r.ok) throw new Error("down");
        downBanner.hidden = true;
        return r.json();
      }).then(function (s) {
        if (window.heshPaintCollection) window.heshPaintCollection(s);
        var next = s.collection && s.collection.id;
        var cur = state.collection && state.collection.id;
        if (next && cur && next !== cur) {
          load();
          return;
        }
        state.obs = s.obs;
        state.stop_all = s.stop_all;
        (s.slots || []).forEach(function (sl) {
          var cur = slotById(sl.id);
          if (!cur) return;
          cur.links = sl.links;
          var on = !!sl.visible;
          var changed = !!cur.visible !== on;
          cur.visible = on;
          if (changed) paintSlotTree(cur);
          if (cur.media_kind === "confetti") {
            if (!on) stopConfettiPreview(cur.id);
            else if (!confettiRun[cur.id] && (cur.playback === "loop" || (cur.duration_ms != null && cur.duration_ms > 0))) startConfettiPreview(cur);
          }
          if (cur.media_kind === "smoke") {
            if (!on) stopSmokePreview(cur.id);
            else if (!smokeRun[cur.id] && (cur.playback === "loop" || (cur.duration_ms != null && cur.duration_ms > 0))) startSmokePreview(cur);
          }
          if (cur.media_kind === "hearts") {
            if (!on) stopHeartsPreview(cur.id);
            else if (!heartsRun[cur.id] && (cur.playback === "loop" || (cur.duration_ms != null && cur.duration_ms > 0))) startHeartsPreview(cur);
          }
          if (cur.media_kind === "emote") {
            if (!on) stopEmotePreview(cur.id);
            else if (!emoteRun[cur.id] && (cur.playback === "loop" || (cur.duration_ms != null && cur.duration_ms > 0) || emoteLook(cur.look).linger)) startEmotePreview(cur);
          }
        });
        setObsPill(s);
      }).catch(function () {
        downBanner.hidden = false;
      });
    }, 2000);
  });
})();
