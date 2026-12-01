(function () {
  var state = { canvas: { w: 1920, h: 1080 }, slots: [], obs: { connected: false, scenes: [] } };
  var sel = null;
  var drag = null;
  var gridReady = false;
  var stage = document.getElementById("stage");
  var boxes = document.getElementById("boxes");
  var grid = document.getElementById("grid");
  var list = document.getElementById("layer-list");
  var inspector = document.getElementById("inspector");
  var hint = document.getElementById("empty-hint");
  var downBanner = document.getElementById("down-banner");
  var settingsOverlay = document.getElementById("settings-overlay");
  var textOverlay = document.getElementById("text-overlay");
  var fileMenu = document.getElementById("file-menu");
  var btnFile = document.getElementById("btn-file");
  var token = "";
  var statusTimer = null;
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

  var THEMES = [
    { id: "plain", name: "Plain" },
    { id: "lcd-glass", name: "LCD Glass" },
    { id: "sesh-glass", name: "Sesh Glass" },
    { id: "sesh-glass-old", name: "Sesh Glass Old" },
    { id: "3026-d3c0", name: "3026 D3C0" },
  ];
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
    if (s.media_kind === "group") return "stack-2";
    if (s.media_kind === "image" || s.media_kind === "gif") return "photo";
    if (s.media_kind === "video") return "movie";
    if (s.media_kind === "audio") return "volume";
    return "letter-t";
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

  function boundsFor(s) {
    if (s.parent_id) {
      var p = slotById(s.parent_id);
      if (p) return { w: p.w, h: p.h };
    }
    return { w: state.canvas.w, h: state.canvas.h };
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

  function tokenQuery() {
    return token ? "?token=" + encodeURIComponent(token) : "";
  }

  function youtubeKind(raw) {
    raw = String(raw || "").trim();
    if (!raw) return "";
    try {
      var u = new URL(raw.indexOf("://") >= 0 ? raw : "https://" + raw);
      if (u.searchParams.get("list")) return "playlist";
      if (u.searchParams.get("v")) return "yt";
      var host = u.hostname.replace(/^www\./, "");
      if (host === "youtu.be") return "yt";
      if (/\/(shorts|embed|live)\//.test(u.pathname)) return "yt";
    } catch (e) {}
    if (/^(PL|RD|UU|FL|OL|LL)/i.test(raw) || /^[A-Za-z0-9_-]{13,}$/.test(raw)) return "playlist";
    return "yt";
  }

  function youtubeQuery(s) {
    var raw = String((s && s.youtube) || "").trim();
    if (!raw) return "";
    return youtubeKind(raw) + "=" + encodeURIComponent(raw);
  }

  function fireSample(s) {
    var y = youtubeQuery(s);
    return y ? "user=Ada&" + y : "user=Ada";
  }

  function popupURL(id, extra) {
    var q = tokenQuery();
    if (extra) q = q ? q + "&" + extra : "?" + extra;
    return origin() + "/api/popup/" + encodeURIComponent(id) + q;
  }

  function updateURL(id, extra) {
    var q = tokenQuery();
    if (extra) q = q ? q + "&" + extra : "?" + extra;
    return origin() + "/api/popup/" + encodeURIComponent(id) + "/update" + q;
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

  function setObsPill(connected) {
    var el = document.getElementById("obs-pill");
    el.className = connected ? "up" : "";
    document.getElementById("obs-pill-text").textContent = connected ? "OBS connected" : "OBS offline";
    var st = document.getElementById("obs-status");
    if (st) st.textContent = connected ? "Connected" : "Disconnected";
  }

  function fillObsMeta(obs) {
    var size = document.getElementById("obs-size");
    var match = document.getElementById("obs-match");
    var box = document.getElementById("obs-scenes");
    var cw = obs && obs.canvas ? obs.canvas.w : 0;
    var ch = obs && obs.canvas ? obs.canvas.h : 0;
    var on = obs && obs.connected && cw > 0 && ch > 0;
    size.textContent = on ? ("OBS canvas " + cw + "×" + ch) : "OBS canvas unknown";
    match.disabled = !on;
    match.dataset.w = on ? String(cw) : "";
    match.dataset.h = on ? String(ch) : "";
    var saved = [];
    try {
      saved = JSON.parse(document.getElementById("obs-attach").value || "[]");
    } catch (e) {
      saved = [];
    }
    var all = !document.getElementById("obs-attach").value;
    box.innerHTML = "";
    (obs && obs.scenes ? obs.scenes : []).forEach(function (name) {
      var lab = document.createElement("label");
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.value = name;
      cb.checked = all || saved.indexOf(name) >= 0;
      lab.appendChild(cb);
      lab.appendChild(document.createTextNode(" " + name));
      box.appendChild(lab);
    });
  }

  function applyGridFlags(flags, snap) {
    var g = flags || "";
    document.getElementById("grid-thirds").checked = g.indexOf("thirds") >= 0;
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

  function load() {
    return fetch("/api/state").then(function (r) {
      if (!r.ok) throw new Error("down");
      downBanner.hidden = true;
      return r.json();
    }).then(function (s) {
      (s.slots || []).forEach(function (sl) {
        sl.enabled = sl.enabled !== false && sl.enabled !== 0 && sl.enabled !== "0";
      });
      var draft = null;
      if (!textOverlay.hidden) {
        var src = document.getElementById("text-source");
        if (src) draft = src.value;
      }
      state = s;
      if (draft != null && sel) {
        var sl = slotById(sel);
        if (sl) sl.text_template = draft;
      }
      render();
    }).catch(function () {
      downBanner.hidden = false;
    });
  }

  function putSlot(slot) {
    return fetch("/api/slots/" + encodeURIComponent(slot.id), {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(slot),
    }).then(function (r) {
      return r.json().then(function (body) {
        if (!r.ok) {
          var msg = (body && body.message) || "Save failed";
          setStatus(msg);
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
    s.media_path = path;
    s.media_kind = kind;
    if (s.parent_id || !fileDurationKind(kind)) return saveSlot(s);
    return mediaDurationMs(kind, path).then(function (ms) {
      if (ms != null) s.duration_ms = ms;
      return saveSlot(s);
    });
  }

  function fileAccept(kind) {
    if (kind === "image") return ".png,.jpg,.jpeg,.webp";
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
      if (!r.ok) return errMsg(r).then(setStatus);
      return r.json().then(function (m) {
        if (!m.path) {
          setStatus("Upload failed");
          return;
        }
        var s = slotById(sel);
        if (!s) return;
        return assignMedia(s, m.path, m.kind);
      });
    }).catch(function () { setStatus("Upload failed"); });
  }

  function resetLookKnobs(s) {
    var look = s.look || {};
    look.font = "inter";
    look.font_size = 24;
    look.font_weight = 600;
    look.fill = "#ffffff";
    look.stroke = "#111111";
    look.stroke_w = 3;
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

  function resetMotion(s) {
    var look = s.look || {};
    look.motion = "fade";
    s.look = look;
    var timed = !s.parent_id && fileDurationKind(s.media_kind) && s.media_path;
    if (!timed) {
      s.duration_ms = DEFAULT_DURATION_MS;
      return saveSlot(s);
    }
    return mediaDurationMs(s.media_kind, s.media_path).then(function (ms) {
      if (ms == null) setStatus("Could not read duration");
      else s.duration_ms = ms;
      return saveSlot(s);
    });
  }

  function persist(old, body) {
    var from = old.id;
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
          return fetch("/api/slots/" + encodeURIComponent(from), { method: "DELETE" });
        });
      }).then(function () {
        sel = body.id;
        return load();
      });
    });
  }

  function paintGrid() {
    var w = state.canvas.w, h = state.canvas.h;
    grid.setAttribute("viewBox", "0 0 " + w + " " + h);
    var lines = [];
    var flags = (document.getElementById("grid-thirds").checked ? "thirds," : "") +
      (document.getElementById("grid-center").checked ? "center," : "") +
      (document.getElementById("grid-safe").checked ? "safe" : "");
    function line(x1, y1, x2, y2) {
      lines.push('<line x1="' + x1 + '" y1="' + y1 + '" x2="' + x2 + '" y2="' + y2 + '" stroke="rgba(0,128,128,0.45)" stroke-width="2"/>');
    }
    if (flags.indexOf("thirds") >= 0) {
      line(w / 3, 0, w / 3, h); line((2 * w) / 3, 0, (2 * w) / 3, h);
      line(0, h / 3, w, h / 3); line(0, (2 * h) / 3, w, (2 * h) / 3);
    }
    if (flags.indexOf("center") >= 0) {
      line(w / 2, 0, w / 2, h); line(0, h / 2, w, h / 2);
    }
    if (flags.indexOf("safe") >= 0) {
      var m = Math.round(h * 0.05);
      lines.push('<rect x="' + m + '" y="' + m + '" width="' + (w - 2 * m) + '" height="' + (h - 2 * m) + '" fill="none" stroke="rgba(0,128,128,0.45)"/>');
    }
    grid.innerHTML = lines.join("");
  }

  function snapVal(v, others) {
    if (!document.getElementById("snap").checked) return v;
    var best = v;
    var d = 12;
    others.forEach(function (o) {
      if (Math.abs(v - o) < d) { d = Math.abs(v - o); best = o; }
    });
    return best;
  }

  function axisGuides(horizontal) {
    var w = state.canvas.w, h = state.canvas.h;
    var g = horizontal ? [0, w, w / 2] : [0, h, h / 2];
    if (document.getElementById("grid-thirds").checked) {
      if (horizontal) g.push(w / 3, (2 * w) / 3);
      else g.push(h / 3, (2 * h) / 3);
    }
    if (document.getElementById("grid-safe").checked) {
      var m = Math.round(h * 0.05);
      if (horizontal) g.push(m, w - m);
      else g.push(m, h - m);
    }
    state.slots.forEach(function (s) {
      if (s.id === sel) return;
      var r = absRect(s);
      if (horizontal) g.push(r.x, r.x + r.w, r.x + r.w / 2);
      else g.push(r.y, r.y + r.h, r.y + r.h / 2);
    });
    return g;
  }

  function snapEdge(pos, size, guides) {
    if (!document.getElementById("snap").checked) return pos;
    var best = pos;
    var d = 12;
    function consider(edge) {
      guides.forEach(function (g) {
        var delta = Math.abs(edge - g);
        if (delta < d) {
          d = delta;
          best = pos + (g - edge);
        }
      });
    }
    consider(pos);
    consider(pos + size);
    return best;
  }

  function isOn(s) {
    return !!s && s.enabled !== false && s.enabled !== 0 && s.enabled !== "0";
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

  function membersOf(id) {
    return state.slots.filter(function (c) { return c.parent_id === id; }).sort(function (a, b) { return b.z - a.z; });
  }

  function placeBox(el, s) {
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

  function insertPlaceholder(name) {
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(name)) return;
    var src = document.getElementById("text-source");
    if (!src) return;
    src.focus();
    var tok = phToken(name);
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
    fileMenu.hidden = true;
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
    var body = readForm(s);
    if (body) persist(s, body).catch(function () {});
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
  }

  function fillBox(el, s) {
    stopThemes(el);
    var parent = s.parent_id ? slotById(s.parent_id) : null;
    var live = slotLive(s);
    var host = !!(sel && slotById(sel) && slotById(sel).parent_id === s.id);
    var filled = slotFilled(s);
    el.className = "box popup"
      + (s.id === sel ? " sel" : "")
      + (live ? " live" : "")
      + (filled ? " filled" : " plot")
      + (s.media_kind === "group" ? " group" : "")
      + (parent ? " child" : "")
      + (host ? " host" : "");
    el.style.setProperty("--mark", markOf(s));
    el.removeAttribute("data-theme");
    el.querySelectorAll(":scope > .box-fill, :scope > .chrome-tag, :scope > .chrome-name").forEach(function (n) { n.remove(); });
    var before = el.querySelector(".handle");
    function add(node) {
      if (before) el.insertBefore(node, before);
      else el.appendChild(node);
    }
    if (filled && (s.media_kind === "image" || s.media_kind === "gif" || (s.media_kind === "video" && s.media_path) || s.media_kind === "text")) {
      var fill = document.createElement("div");
      fill.className = "box-fill";
      fill.style.width = s.w + "px";
      fill.style.height = s.h + "px";
      if (s.media_kind === "image" || s.media_kind === "gif") {
        var img = document.createElement("img");
        img.src = "/media/" + s.media_path;
        fill.appendChild(img);
      } else if (s.media_kind === "video" && s.media_path) {
        var v = document.createElement("video");
        v.muted = true;
        v.autoplay = true;
        v.src = "/media/" + s.media_path;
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
      }
      add(fill);
      if (s.media_kind === "text" && window.applyLook) window.applyLook(fill, s.look);
      fitFill(el, s);
    }
    var name = document.createElement("div");
    name.className = "chrome-name";
    name.textContent = s.label || s.id;
    add(name);
    if (s.media_kind === "group" || parent) {
      var tag = document.createElement("div");
      tag.className = "chrome-tag";
      tag.textContent = s.media_kind === "group" ? "GROUP" : "IN " + ((parent && (parent.label || parent.id)) || s.parent_id);
      add(tag);
    }
  }

  function applyInspectorPreview() {
    var s = slotById(sel);
    if (!s || !document.getElementById("f-x")) return;
    var w = Math.max(32, +document.getElementById("f-w").value || 0);
    var h = Math.max(32, +document.getElementById("f-h").value || 0);
    var x = +document.getElementById("f-x").value || 0;
    var y = +document.getElementById("f-y").value || 0;
    var lim = boundsFor(s);
    w = Math.max(32, Math.min(w, lim.w));
    h = Math.max(32, Math.min(h, lim.h));
    x = Math.max(0, Math.min(lim.w - w, x));
    y = Math.max(0, Math.min(lim.h - h, y));
    s.x = Math.round(x);
    s.y = Math.round(y);
    s.w = Math.round(w);
    s.h = Math.round(h);
    s.z = Math.round(+document.getElementById("f-z").value || 0);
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
    if (inspector.querySelector(".swatch")) s.look = lookFromForm(s);
    var el = boxes.querySelector('.box[data-id="' + s.id + '"]');
    if (el) {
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
    var li = list.querySelector('li[data-id="' + s.id + '"]');
    if (li) {
      var sp = li.querySelector(".layer-name");
      if (sp) sp.textContent = shown;
    }
  }

  function render() {
    setObsPill(state.obs && state.obs.connected);
    document.getElementById("btn720").className = state.canvas.w === 1280 ? "sel" : "";
    document.getElementById("btn1080").className = state.canvas.w === 1920 ? "sel" : "";
    hint.style.display = state.slots.length ? "none" : "block";
    stage.style.setProperty("--canvas-w", String(state.canvas.w));
    stage.style.setProperty("--canvas-h", String(state.canvas.h));
    paintGrid();
    function layerRow(s) {
      var li = document.createElement("li");
      var cls = [];
      if (s.id === sel) cls.push("sel");
      if (s.media_kind === "group") cls.push("group");
      if (s.parent_id) cls.push("child");
      if (sel && slotById(sel) && slotById(sel).parent_id === s.id) cls.push("host");
      if (!isOn(s) || (s.parent_id && !isOn(slotById(s.parent_id)))) cls.push("off");
      li.dataset.id = s.id;
      if (slotLive(s)) cls.push("live");
      li.className = cls.join(" ");
      var row = document.createElement("div");
      row.className = "row";
      var on = isOn(s);
      row.innerHTML = '<button type="button" data-eye="' + esc(s.id) + '" aria-label="' + (on ? "disable" : "enable") + '">' + icon(on ? "eye" : "eye-off") + "</button>" +
        '<span class="pip" style="background:' + esc(markOf(s)) + '"></span>' +
        icon(kindIcon(s)) + '<span class="layer-name"></span>';
      row.querySelector(".layer-name").textContent = s.label || s.id;
      row.addEventListener("click", function (e) {
        if (e.target.closest("[data-eye]")) {
          e.preventDefault();
          e.stopPropagation();
          toggleEye(s);
          return;
        }
        sel = s.id;
        render();
      });
      li.appendChild(row);
      if (s.media_kind === "group") {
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
      if (s.id === sel) {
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
    boxes.innerHTML = "";
    ordered.forEach(function (s) { addBox(s, boxes); });
    var ae = document.activeElement;
    var typing = ae && inspector.contains(ae) && ae.id !== "f-kind" && ae.id !== "f-file" &&
      (ae.tagName === "TEXTAREA" || (ae.tagName === "INPUT" && ae.type !== "file"));
    if (textOverlay.hidden && !(typing && inspector.dataset.slot === (sel || ""))) paintInspector();
    var cur = slotById(sel);
    document.getElementById("dup-slot").disabled = !cur || !!cur.parent_id;
    document.getElementById("del-slot").disabled = !cur;
    var on = !!cur;
    var fire = on && !cur.parent_id;
    ["f-save", "f-test", "f-update", "f-stop"].forEach(function (id) {
      document.getElementById(id).disabled = !on;
    });
    document.getElementById("f-copy").disabled = !fire;
    document.getElementById("f-copy-update").disabled = !fire;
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

  function colorRow(id, label, hex) {
    hex = hex || "#ffffff";
    return '<label class="span">' + label +
      '<span class="color-fields">' +
      '<button type="button" class="color-swatch" id="' + id + '-swatch" data-color-for="' + id + '" style="background:' + esc(hex) + '" aria-label="' + label + ' color"></button>' +
      '<input id="' + id + '" type="text" spellcheck="false" autocomplete="off" value="' + esc(hex) + '">' +
      "</span></label>";
  }

  function fontPickerHtml(cur) {
    var id = cur || "inter";
    var meta = fontMeta(id);
    return '<label>Font <input type="hidden" id="f-font" value="' + esc(id) + '">' +
      '<button type="button" id="f-font-btn" class="font-pick-btn" aria-haspopup="listbox" aria-expanded="false" aria-controls="font-pop" style="font-family:' + fontFamily(id) + '">' +
      esc(meta.name) + "</button></label>";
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

  function closeColorPop() {
    var pop = document.getElementById("color-pop");
    if (pop) pop.hidden = true;
    iroTarget = null;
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
    iroPicker.on("input:end", function () {
      if (!iroTarget) return;
      persistLookNow();
    });
  }

  function setLookColor(id, hex, fromPicker) {
    var inp = document.getElementById(id);
    var sw = document.getElementById(id + "-swatch");
    if (inp) inp.value = hex;
    if (sw) sw.style.background = hex;
    if (!fromPicker && iroPicker && iroTarget === id) {
      iroSilent = true;
      iroPicker.color.hexString = hex;
      iroSilent = false;
    }
  }

  function openColorPop(id, swatch) {
    var pop = document.getElementById("color-pop");
    if (!pop) return;
    pop.hidden = false;
    ensureIro();
    if (!iroPicker) {
      pop.hidden = true;
      return;
    }
    iroTarget = id;
    var inp = document.getElementById(id);
    var hex = (inp && lookHexOK(inp.value)) ? inp.value : "#ffffff";
    iroSilent = true;
    iroPicker.color.set(hex);
    iroSilent = false;
    placePop(pop, swatch);
  }

  function persistLookNow() {
    var s = slotById(sel);
    if (!s) return;
    var body = readForm(s);
    if (!body) return;
    persist(s, body).catch(function () {});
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

  function inspSec(id, title, inner, openDefault) {
    var open = inspOpen[id];
    if (open == null) open = openDefault;
    var reset = (id === "look" || id === "color" || id === "motion")
      ? '<button type="button" class="insp-reset" data-reset="' + id + '" title="Reset" aria-label="Reset ' + title + '">' + icon("refresh") + "</button>"
      : "";
    return '<details class="insp-sec" data-sec="' + id + '"' + (open ? " open" : "") + "><summary>" + title + reset + '</summary><div class="insp-body">' + inner + "</div></details>";
  }

  function paintInspector() {
    closeFontPop();
    closeColorPop();
    var s = slotById(sel);
    if (!s) {
      document.getElementById("inspector-pane").classList.remove("in-group", "member");
      inspector.innerHTML = '<p class="muted">Select a slot</p>';
      inspector.dataset.slot = "";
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
    var kindOpts = '<option value="text">text</option><option value="image">image</option><option value="gif">gif</option><option value="video">video</option><option value="audio">audio</option>';
    html += inspSec("slot", "Slot",
      "<label>Type <select id=\"f-kind\">" + kindOpts + (child ? "" : '<option value="group">group</option>') + "</select></label>" +
      '<label>Label <input id="f-label" value="' + esc(s.label || "") + '"></label>' +
      '<label>Id <input id="f-id" value="' + esc(s.id) + '" readonly></label>', true);
    html += inspSec("transform", "Transform",
      '<div class="geom">' +
      '<label>X <input id="f-x" type="number" value="' + s.x + '"></label>' +
      '<label>Y <input id="f-y" type="number" value="' + s.y + '"></label>' +
      '<label>W <input id="f-w" type="number" value="' + s.w + '"></label>' +
      '<label>H <input id="f-h" type="number" value="' + s.h + '"></label>' +
      '<label class="span">Z <input id="f-z" type="number" value="' + s.z + '"></label>' +
      "</div>", true);
    if (kind === "text") {
      var lk = s.look || {};
      var themeOpts = "";
      THEMES.forEach(function (th) {
        themeOpts += '<option value="' + th.id + '"' + ((s.theme || "plain") === th.id ? " selected" : "") + ">" + th.name + "</option>";
      });
      html += inspSec("text", "Text",
        '<label>Text <textarea id="f-text">' + esc(s.text_template || "") + "</textarea></label>" +
        '<label>YouTube URL or ID <input id="f-youtube" type="text" spellcheck="false" autocomplete="off" placeholder="youtube.com/playlist?list=… or watch?v=…" value="' + esc(s.youtube || "") + '"></label>' +
        "<label>Theme <select id=\"f-theme\">" + themeOpts + "</select></label>", true);
      html += inspSec("look", "Look",
        fontPickerHtml(lk.font || "inter") +
        '<div class="geom">' +
        '<label>Size <span class="unit-row"><input id="f-font-size" type="number" min="8" max="400" value="' + (lk.font_size || 24) + '"><span class="unit">pt</span></span></label>' +
        '<label>Weight <select id="f-font-weight"><option value="400">Regular</option><option value="600">Semibold</option><option value="700">Bold</option></select></label>' +
        colorRow("f-fill", "Fill", lk.fill || "#ffffff") +
        colorRow("f-stroke", "Stroke", lk.stroke || "#111111") +
        '<label>Stroke w <input id="f-stroke-w" type="number" min="0" max="20" value="' + (lk.stroke_w != null ? lk.stroke_w : 3) + '"></label>' +
        '<label>Align <select id="f-align"><option value="left">left</option><option value="center">center</option><option value="right">right</option></select></label>' +
        '<label>V align <select id="f-v-align"><option value="top">top</option><option value="middle">middle</option><option value="bottom">bottom</option></select></label>' +
        '<label class="span">Fit <select id="f-fit"><option value="shrink">shrink</option><option value="wrap">wrap</option><option value="ellipsis">ellipsis</option><option value="ticker">ticker</option></select></label>' +
        "</div>" +
        '<p class="muted">Size is the max; ticker fills the box height and scrolls long lines</p>', false);
    }
    if (kind === "image" || kind === "gif" || kind === "video" || kind === "audio") {
      var mediaInner = '<label class="file-drop">File <input id="f-file" type="file" accept="' + fileAccept(kind) + '"></label>' +
        '<label>Existing <select id="f-media"></select></label>';
      if (kind === "video" || kind === "audio") {
        mediaInner += '<label>Playback <select id="f-play"><option>once</option><option>loop</option></select></label>' +
          '<label>Volume <input id="f-vol" type="number" min="0" max="100" value="' + s.volume + '"></label>';
      }
      html += inspSec("media", "Media", mediaInner, true);
    }
    if (kind === "group") {
      var members = "";
      state.slots.filter(function (c) { return c.parent_id === s.id; }).forEach(function (c) {
        members += "<li>" + esc(c.label || c.id) + " (" + esc(c.media_kind) + ")</li>";
      });
      html += inspSec("members", "Members",
        '<ul id="f-members">' + members + "</ul>" +
        '<label>Add member <select id="f-add-kind"><option value="text">text</option><option value="image">image</option><option value="gif">gif</option><option value="video">video</option><option value="audio">audio</option></select></label>' +
        '<p><button type="button" id="f-add-member">' + icon("plus") + " Add member</button></p>", true);
    }
    var curMark = markOf(s);
    var sw = "";
    MARKS.forEach(function (c) {
      sw += '<button type="button" class="swatch" data-mark="' + c + '" title="' + c + '" aria-label="Color ' + c + '" aria-pressed="' + (c === curMark ? "true" : "false") + '" style="background:' + c + '"></button>';
    });
    html += inspSec("color", "Color", '<div class="swatches">' + sw + "</div>", false);
    if (!child) {
      html += inspSec("motion", "Motion",
        '<label>Motion <select id="f-motion"><option value="fade">fade</option><option value="slide">slide</option><option value="scale">scale</option></select></label>' +
        '<label>Duration <input id="f-dur" type="number" min="0" placeholder="blank = sticky" value="' + (s.duration_ms == null ? "" : s.duration_ms) + '"></label>' +
        '<p class="muted">Blank duration stays on until Stop (milliseconds). Default for new slots is 5000.</p>', false);
    }
    inspector.innerHTML = html;
    inspector.dataset.slot = s.id;
    document.getElementById("f-kind").value = kind;
    var play = document.getElementById("f-play");
    if (play) play.value = s.playback || "once";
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
    var mediaSel = document.getElementById("f-media");
    if (mediaSel) {
      fetch("/api/media").then(function (r) { return r.json(); }).then(function (m) {
        var selEl = document.getElementById("f-media");
        if (!selEl) return;
        selEl.innerHTML = '<option value="">(pick)</option>';
        (m.files || []).forEach(function (f) {
          if (f.kind && f.kind !== kind) return;
          var o = document.createElement("option");
          o.value = f.path;
          o.dataset.kind = f.kind || "";
          o.textContent = f.path;
          if (f.path === s.media_path) o.selected = true;
          selEl.appendChild(o);
        });
      });
    }
  }

  function val(id, fallback) {
    var el = document.getElementById(id);
    if (!el) return fallback;
    return el.value;
  }

  function lookFromForm(s) {
    var prev = s.look || {};
    return {
      font: val("f-font", prev.font || "inter"),
      font_size: Math.min(400, Math.max(8, +val("f-font-size", prev.font_size || 24) || 24)),
      font_weight: +val("f-font-weight", prev.font_weight || 600),
      fill: lookHexOK(val("f-fill", "")) ? val("f-fill") : (prev.fill || "#ffffff"),
      stroke: lookHexOK(val("f-stroke", "")) ? val("f-stroke") : (prev.stroke || "#111111"),
      stroke_w: +val("f-stroke-w", prev.stroke_w != null ? prev.stroke_w : 3),
      align: val("f-align", prev.align || "center"),
      v_align: val("f-v-align", prev.v_align || "middle"),
      fit: val("f-fit", prev.fit || "shrink"),
      motion: val("f-motion", prev.motion || "fade"),
      mark: (prev.mark && MARKS.indexOf(String(prev.mark).toLowerCase()) >= 0) ? prev.mark : undefined,
    };
  }

  function readForm(s) {
    var durEl = document.getElementById("f-dur");
    var label = document.getElementById("f-label").value;
    var nid = s.id;
    if (!s.parent_id) {
      nid = slotSlug(label);
      if (!nid) {
        setStatus("Label needs a letter or number");
        return null;
      }
      if (nid === "stop_all" || (nid !== s.id && slotById(nid))) {
        setStatus("Id already used");
        return null;
      }
      if (nid !== s.id) {
        if (!confirm("Changing id creates a new slot; the old URL will 404. Continue?")) {
          document.getElementById("f-label").value = s.label || "";
          applyInspectorPreview();
          return null;
        }
      }
    }
    var kind = val("f-kind", s.media_kind);
    var body = {
      id: nid,
      label: label,
      x: +document.getElementById("f-x").value,
      y: +document.getElementById("f-y").value,
      w: +document.getElementById("f-w").value,
      h: +document.getElementById("f-h").value,
      z: +document.getElementById("f-z").value,
      media_kind: kind,
      media_path: val("f-media", s.media_path || "") || s.media_path || "",
      text_template: val("f-text", s.text_template || ""),
      youtube: kind === "text" ? val("f-youtube", s.youtube || "") : "",
      playback: val("f-play", s.playback || "once"),
      duration_ms: durEl ? (durEl.value === "" ? null : +durEl.value) : s.duration_ms,
      volume: document.getElementById("f-vol") ? +document.getElementById("f-vol").value : s.volume,
      theme: val("f-theme", s.theme || "plain"),
      parent_id: s.parent_id || "",
      enabled: s.enabled,
      look: lookFromForm(s),
    };
    if (kind !== "text") body.theme = "plain";
    if (kind !== "text") body.text_template = kind === "group" ? "" : body.text_template;
    if (kind === "text" || kind === "group") body.media_path = "";
    if (kind === "group") body.text_template = "";
    return body;
  }

  function showSettingsPage(name) {
    document.querySelectorAll(".settings-nav button").forEach(function (b) {
      b.classList.toggle("sel", b.dataset.set === name);
    });
    document.getElementById("set-obs").hidden = name !== "obs";
    document.getElementById("set-app").hidden = name !== "app";
  }

  function fillSettings(kv) {
    document.getElementById("obs-host").value = kv.obs_host || "";
    document.getElementById("obs-port").value = kv.obs_port || "";
    document.getElementById("obs-pass").value = kv.obs_password || "";
    document.getElementById("obs-src").value = kv.obs_browser_source || "";
    document.getElementById("obs-attach").value = kv.obs_attach_scenes || "";
    document.getElementById("obs-stack").value = kv.obs_stack === "back" ? "back" : "front";
    document.getElementById("autostart").checked = kv.autostart === "1";
    document.getElementById("open-composer").checked = kv.open_composer !== "0";
    document.getElementById("open-triggers").checked = kv.open_triggers === "1";
    document.getElementById("open-overlay").checked = kv.open_overlay === "1";
    document.getElementById("app-token").value = kv.token || "";
    document.getElementById("obs-msg").textContent = "";
    token = kv.token || "";
    if (!gridReady) applyGridFlags(kv.composer_grid, kv.composer_snap);
  }

  function attachScenesJSON() {
    var inputs = document.querySelectorAll("#obs-scenes input[type=checkbox]");
    if (!inputs.length) {
      return document.getElementById("obs-attach").value || "";
    }
    var names = [];
    inputs.forEach(function (el) {
      if (el.checked) names.push(el.value);
    });
    return JSON.stringify(names);
  }

  function settingsPayload() {
    return {
      obs_host: document.getElementById("obs-host").value,
      obs_port: document.getElementById("obs-port").value,
      obs_password: document.getElementById("obs-pass").value,
      obs_browser_source: document.getElementById("obs-src").value,
      obs_attach_scenes: attachScenesJSON(),
      obs_stack: document.getElementById("obs-stack").value === "back" ? "back" : "front",
      autostart: document.getElementById("autostart").checked ? "1" : "0",
      open_composer: document.getElementById("open-composer").checked ? "1" : "0",
      open_triggers: document.getElementById("open-triggers").checked ? "1" : "0",
      open_overlay: document.getElementById("open-overlay").checked ? "1" : "0",
      token: document.getElementById("app-token").value,
    };
  }

  function saveSettings() {
    return fetch("/api/settings", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(settingsPayload()),
    });
  }

  function openSettings(page) {
    fileMenu.hidden = true;
    showSettingsPage(page || "obs");
    settingsOverlay.hidden = false;
    fetch("/api/settings").then(function (r) {
      if (!r.ok) throw new Error("settings");
      return r.json();
    }).then(function (kv) {
      fillSettings(kv);
      return fetch("/api/obs/scenes");
    }).then(function (r) {
      if (!r || !r.ok) return { connected: false, scenes: [], canvas: { w: 0, h: 0 } };
      return r.json();
    }).then(function (obs) {
      fillObsMeta(obs);
    }).catch(function () {
      setStatus("Could not load settings");
    });
  }

  function closeSettings() {
    if (settingsOverlay.hidden) return;
    saveSettings().then(function () {
      token = document.getElementById("app-token").value;
      settingsOverlay.hidden = true;
      load();
    });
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
    if (btn && btn.classList.contains("color-swatch")) {
      closeFontPop();
      openColorPop(btn.getAttribute("data-color-for"), btn);
      return;
    }
    if (id === "f-font-btn") {
      closeColorPop();
      var list = document.getElementById("font-pop");
      if (list && !list.hidden) closeFontPop();
      else openFontPop(btn);
      return;
    }
    if (btn && btn.classList.contains("swatch")) {
      var body = readForm(s);
      if (!body) return;
      body.look.mark = btn.getAttribute("data-mark");
      persist(s, body).then(function () { return load(); }).catch(function () {});
      return;
    }
    if (id === "f-parent") {
      sel = s.parent_id;
      render();
      return;
    }
    if (id === "f-save") {
      var body = readForm(s);
      if (!body) return;
      persist(s, body).catch(function () {});
    }
    if (id === "f-test") {
      var fired = readForm(s);
      if (!fired) return;
      persist(s, fired).then(function () {
        return fetch(popupURL(fireId(fired), fireSample(fired)), { method: "POST" });
      }).then(function (r) {
        if (!r.ok) return errMsg(r).then(setStatus);
        var fid = fireId(fired);
        var fs = slotById(fid);
        if (fs) {
          fs.visible = true;
          paintSlotTree(fs);
        }
        var sticky = (fired.duration_ms == null || fired.duration_ms <= 0) && fired.media_kind !== "video" && fired.media_kind !== "audio" && fired.media_kind !== "group";
        setStatus(sticky ? "Fired (sticky — Stop to end)" : "Fired " + fid);
      }).catch(function (err) {
        if (!err || !err.save) setStatus("Fire failed");
      });
    }
    if (id === "f-update") {
      var upd = readForm(s);
      if (!upd) return;
      persist(s, upd).then(function () {
        return fetch(updateURL(fireId(upd), fireSample(upd)), { method: "POST" });
      }).then(function (r) {
        if (!r.ok) return errMsg(r).then(setStatus);
        setStatus("Updated " + fireId(upd));
        return load();
      }).catch(function (err) {
        if (!err || !err.save) setStatus("Update failed");
      });
    }
    if (id === "f-stop") {
      fetch(origin() + "/api/popup/" + encodeURIComponent(fireId(s)) + "/stop" + tokenQuery(), { method: "POST" }).then(function (r) {
        if (r.ok) {
          var hid = slotById(fireId(s));
          if (hid) {
            hid.visible = false;
            paintSlotTree(hid);
          }
          setStatus("Stopped " + fireId(s));
        } else errMsg(r).then(setStatus);
      }).catch(function () { setStatus("Stop failed"); });
    }
    if (id === "f-copy") {
      var fireCopy = readForm(s) || s;
      copyText(popupURL(fireId(fireCopy), youtubeQuery(fireCopy))).then(function () { setStatus("Copied fire URL"); }).catch(function () { setStatus("Copy failed"); });
    }
    if (id === "f-copy-update") {
      var updCopy = readForm(s) || s;
      copyText(updateURL(fireId(updCopy), youtubeQuery(updCopy))).then(function () { setStatus("Copied update URL"); }).catch(function () { setStatus("Copy failed"); });
    }
    if (id === "f-add-member") {
      var kind = (document.getElementById("f-add-kind") || {}).value || "text";
      var n = 1;
      while (slotById(s.id + "-" + n)) n++;
      var cid = s.id + "-" + n;
      fetch("/api/slots/" + cid, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          id: cid, label: kind, x: 16, y: 16, w: 160, h: 80, z: n,
          media_kind: kind, media_path: "", text_template: kind === "text" ? "New slot" : "",
          playback: "once", duration_ms: null, volume: 100, enabled: true,
          parent_id: s.id, theme: "plain", look: { mark: nextMark() },
        }),
      }).then(function (r) {
        if (!r.ok) return errMsg(r).then(setStatus);
        sel = cid;
        return load();
      });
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
    if (!t.closest("#color-pop") && !t.closest(".color-swatch")) closeColorPop();
  });
  document.addEventListener("keydown", function (e) {
    if (!(e.ctrlKey || e.metaKey) || String(e.key).toLowerCase() !== "s") return;
    if (!settingsOverlay.hidden) return;
    var s = slotById(sel);
    if (!s) return;
    e.preventDefault();
    if (!textOverlay.hidden) {
      syncTextSourceToForm();
      var src = document.getElementById("text-source");
      if (src) textDraft = src.value;
    }
    var body = readForm(s);
    if (body) persist(s, body).catch(function () {});
  });
  inspector.addEventListener("click", function (e) {
    var btn = e.target.closest && e.target.closest(".insp-reset");
    if (!btn) return;
    e.preventDefault();
    e.stopPropagation();
    var s = slotById(sel);
    if (!s) return;
    var sec = btn.getAttribute("data-reset");
    if (sec === "look") resetLookKnobs(s);
    else if (sec === "color") resetColor(s);
    else if (sec === "motion") resetMotion(s);
  }, true);
  inspector.addEventListener("toggle", function (e) {
    var el = e.target;
    if (!el.classList || !el.classList.contains("insp-sec")) return;
    var id = el.getAttribute("data-sec");
    if (!id) return;
    inspOpen[id] = el.open;
    saveInspOpen();
  }, true);
  inspector.addEventListener("input", function (e) {
    var id = e.target.id;
    if (id === "f-fill" || id === "f-stroke") {
      if (!lookHexOK(e.target.value)) return;
      setLookColor(id, e.target.value, false);
      applyInspectorPreview();
      return;
    }
    if (id === "f-x" || id === "f-y" || id === "f-w" || id === "f-h" || id === "f-z" || id === "f-label" || id === "f-text" || id === "f-theme" ||
        id === "f-font" || id === "f-font-size" || id === "f-font-weight" || id === "f-stroke-w" || id === "f-align" || id === "f-v-align" || id === "f-fit" || id === "f-youtube") {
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
    if ((e.target.id === "f-fill" || e.target.id === "f-stroke") && !lookHexOK(e.target.value)) return;
    var persistIds = { "f-x": 1, "f-y": 1, "f-w": 1, "f-h": 1, "f-z": 1, "f-label": 1, "f-kind": 1, "f-text": 1, "f-youtube": 1, "f-play": 1, "f-dur": 1, "f-vol": 1, "f-theme": 1,
      "f-font": 1, "f-font-size": 1, "f-font-weight": 1, "f-fill": 1, "f-stroke": 1, "f-stroke-w": 1, "f-align": 1, "f-v-align": 1, "f-fit": 1, "f-motion": 1 };
    if (!persistIds[e.target.id]) return;
    var s = slotById(sel);
    if (!s) return;
    var body = readForm(s);
    if (!body) return;
    if (e.target.id === "f-kind") {
      if (body.media_kind === "text" && !body.text_template) body.text_template = "New slot";
      if (body.media_kind !== "text") body.text_template = "";
      if (body.media_kind === "text" || body.media_kind === "group") body.media_path = "";
      var needsFile = body.media_kind === "image" || body.media_kind === "gif" || body.media_kind === "video" || body.media_kind === "audio";
      if (needsFile && !body.media_path) {
        s.media_kind = body.media_kind;
        paintInspector();
        return;
      }
    }
    applyInspectorPreview();
    persist(s, body).catch(function () {});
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

  document.getElementById("add-slot").addEventListener("click", function () {
    var label = freshSlotLabel();
    var id = slotSlug(label);
    var n = 1;
    state.slots.forEach(function (s) { if ((s.z || 0) >= n) n = s.z + 1; });
    fetch("/api/slots/" + id, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        id: id, label: label, x: 80, y: 80, w: 320, h: 180, z: n,
        media_kind: "text", media_path: "", text_template: "New slot", playback: "once",
        duration_ms: DEFAULT_DURATION_MS, volume: 100, enabled: true, parent_id: "", theme: "plain",
        look: { mark: nextMark() },
      }),
    }).then(function () { sel = id; return load(); });
  });
  document.getElementById("dup-slot").addEventListener("click", function () {
    var s = slotById(sel);
    if (!s || s.parent_id) return;
    fetch("/api/slots/" + encodeURIComponent(s.id) + "/duplicate", { method: "POST" }).then(function (r) {
      if (!r.ok) return errMsg(r).then(setStatus);
      return r.json().then(function (sl) {
        sel = sl.id;
        setStatus("Duplicated " + sl.id);
        return load();
      });
    }).catch(function () { setStatus("Duplicate failed"); });
  });
  document.getElementById("del-slot").addEventListener("click", function () {
    var s = slotById(sel);
    if (!s) return;
    fetch("/api/slots/" + encodeURIComponent(s.id), { method: "DELETE" }).then(function () { sel = null; return load(); });
  });

  function openSurface(surface) {
    fetch("/api/view/open", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ surface: surface }),
    }).catch(function () {});
  }
  document.getElementById("btn-triggers").addEventListener("click", function () { openSurface("triggers"); });
  document.getElementById("btn-overlay").addEventListener("click", function () { openSurface("overlay"); });
  document.getElementById("copy-triggers").addEventListener("click", function () {
    copyText(origin() + "/triggers/").then(function () { setStatus("Copied"); }).catch(function () { setStatus("Copy failed"); });
  });
  document.getElementById("copy-overlay").addEventListener("click", function () {
    copyText(origin() + "/overlay/").then(function () { setStatus("Copied"); }).catch(function () { setStatus("Copy failed"); });
  });
  document.getElementById("stop-all").addEventListener("click", function () {
    fetch(origin() + "/api/popup/stop_all" + tokenQuery(), { method: "POST" }).then(function (r) {
      if (r.ok) {
        state.slots.forEach(function (sl) { sl.visible = false; });
        state.slots.filter(function (sl) { return !sl.parent_id; }).forEach(paintSlotTree);
        setStatus("Stopped all");
      } else errMsg(r).then(setStatus);
    }).catch(function () { setStatus("Stop all failed"); });
  });
  document.getElementById("btn720").addEventListener("click", function () {
    fetch("/api/settings", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ canvas_w: "1280", canvas_h: "720" }) }).then(load);
  });
  document.getElementById("btn1080").addEventListener("click", function () {
    fetch("/api/settings", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ canvas_w: "1920", canvas_h: "1080" }) }).then(load);
  });
  ["grid-thirds", "grid-center", "grid-safe", "snap"].forEach(function (id) {
    document.getElementById(id).addEventListener("change", function () {
      var g = [];
      if (document.getElementById("grid-thirds").checked) g.push("thirds");
      if (document.getElementById("grid-center").checked) g.push("center");
      if (document.getElementById("grid-safe").checked) g.push("safe");
      fetch("/api/settings", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({
        composer_grid: g.length ? g.join(",") : "off",
        composer_snap: document.getElementById("snap").checked ? "1" : "0",
      }) });
      paintGrid();
    });
  });

  document.getElementById("obs-match").addEventListener("click", function () {
    var w = document.getElementById("obs-match").dataset.w;
    var h = document.getElementById("obs-match").dataset.h;
    if (!w || !h) return;
    fetch("/api/settings", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ canvas_w: w, canvas_h: h }),
    }).then(load);
  });
  document.getElementById("obs-pill").addEventListener("click", function () { openSettings("obs"); });
  document.getElementById("obs-browser").addEventListener("click", function () {
    var msg = document.getElementById("obs-msg");
    if (attachScenesJSON() === "[]") {
      msg.textContent = "Tick at least one scene.";
      return;
    }
    saveSettings().then(function () {
      return fetch("/api/obs/browser-source", { method: "POST" });
    }).then(function (r) {
      if (r.ok) {
        msg.textContent = "Browser Source created or updated.";
        return;
      }
      return r.json().then(function (e) {
        msg.textContent = (e && e.message) || "failed";
      });
    });
  });

  btnFile.addEventListener("click", function (e) {
    e.stopPropagation();
    fileMenu.hidden = !fileMenu.hidden;
    btnFile.setAttribute("aria-expanded", fileMenu.hidden ? "false" : "true");
  });
  document.getElementById("file-settings").addEventListener("click", function () { openSettings("obs"); });
  document.getElementById("file-help").addEventListener("click", function () {
    fileMenu.hidden = true;
    fetch("/api/help", { method: "POST" }).catch(function () {});
  });
  document.getElementById("file-close").addEventListener("click", function () {
    fileMenu.hidden = true;
    fetch("/api/view/close", { method: "POST" }).finally(function () { window.close(); });
  });
  document.getElementById("file-quit").addEventListener("click", function () {
    fetch("/api/quit", { method: "POST" }).catch(function () {});
  });
  document.querySelectorAll(".settings-nav button").forEach(function (b) {
    b.addEventListener("click", function () { showSettingsPage(b.dataset.set); });
  });
  document.getElementById("settings-close").addEventListener("click", closeSettings);
  settingsOverlay.addEventListener("click", function (e) {
    if (e.target === settingsOverlay) closeSettings();
  });
  fillChipList(document.getElementById("text-chips-fire"), FIRE_PH);
  fillChipList(document.getElementById("text-chips-yt"), YT_PH);
  document.getElementById("text-chips-fire").addEventListener("click", function (e) {
    var b = e.target.closest("button");
    if (b && b.dataset.ph) insertPlaceholder(b.dataset.ph);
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
  document.addEventListener("keydown", function (e) {
    if (e.key !== "Escape") return;
    var fontPop = document.getElementById("font-pop");
    var colorPop = document.getElementById("color-pop");
    if ((fontPop && !fontPop.hidden) || (colorPop && !colorPop.hidden)) {
      closeFontPop();
      closeColorPop();
      return;
    }
    if (!textOverlay.hidden) {
      cancelTextEditor();
      return;
    }
    closeSettings();
  });
  document.addEventListener("click", function () {
    fileMenu.hidden = true;
    btnFile.setAttribute("aria-expanded", "false");
  });
  fileMenu.addEventListener("click", function (e) { e.stopPropagation(); });

  boxes.addEventListener("pointerdown", function (ev) {
    var t = ev.target;
    var box = t.closest(".box");
    if (!box) return;
    sel = box.dataset.id;
    var s = slotById(sel);
    var p = pointerToCanvas(ev);
    drag = {
      handle: t.dataset.handle || "move",
      x: s.x, y: s.y, w: s.w, h: s.h,
      px: p.x, py: p.y,
    };
    box.setPointerCapture(ev.pointerId);
    render();
  });
  boxes.addEventListener("pointermove", function (ev) {
    if (!drag) return;
    var s = slotById(sel);
    if (!s) return;
    var p = pointerToCanvas(ev);
    var dx = p.x - drag.px, dy = p.y - drag.py;
    var x = drag.x, y = drag.y, w = drag.w, h = drag.h;
    var hdl = drag.handle;
    if (hdl === "move") {
      x += dx; y += dy;
    } else {
      if (hdl.indexOf("w") >= 0) { x += dx; w -= dx; }
      if (hdl.indexOf("e") >= 0) { w += dx; }
      if (hdl.indexOf("n") >= 0) { y += dy; h -= dy; }
      if (hdl.indexOf("s") >= 0) { h += dy; }
    }
    w = Math.max(32, w); h = Math.max(32, h);
    var gx = axisGuides(true), gy = axisGuides(false);
    if (s.parent_id) {
      var par = slotById(s.parent_id);
      if (par) {
        gx = [0, par.w, par.w / 2];
        gy = [0, par.h, par.h / 2];
      }
    }
    if (hdl === "move") {
      x = snapEdge(x, w, gx);
      y = snapEdge(y, h, gy);
    } else {
      if (hdl.indexOf("w") >= 0) x = snapVal(x, gx);
      if (hdl.indexOf("e") >= 0) w = Math.max(32, snapVal(x + w, gx) - x);
      if (hdl.indexOf("n") >= 0) y = snapVal(y, gy);
      if (hdl.indexOf("s") >= 0) h = Math.max(32, snapVal(y + h, gy) - y);
    }
    var lim = boundsFor(s);
    w = Math.max(32, Math.min(w, lim.w));
    h = Math.max(32, Math.min(h, lim.h));
    x = Math.max(0, Math.min(lim.w - w, x));
    y = Math.max(0, Math.min(lim.h - h, y));
    s.x = Math.round(x); s.y = Math.round(y); s.w = Math.round(w); s.h = Math.round(h);
    var fx = document.getElementById("f-x");
    if (fx) {
      document.getElementById("f-x").value = s.x;
      document.getElementById("f-y").value = s.y;
      document.getElementById("f-w").value = s.w;
      document.getElementById("f-h").value = s.h;
    }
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
  });
  boxes.addEventListener("pointerup", function () {
    if (!drag) return;
    var s = slotById(sel);
    drag = null;
    if (s) saveSlot(s);
  });

  if (window.ResizeObserver) {
    new ResizeObserver(fitFills).observe(stage);
  }
  window.addEventListener("resize", fitFills);

  fetch("/api/health").then(function (r) { return r.json(); }).then(function (h) {
    document.getElementById("file-version").textContent = h.version || "";
  }).catch(function () {});
  fetch("/api/settings").then(function (r) { return r.json(); }).then(function (kv) {
    fillSettings(kv);
    return load();
  }).then(function () {
    setInterval(function () {
      fetch("/api/state").then(function (r) {
        if (!r.ok) throw new Error("down");
        downBanner.hidden = true;
        return r.json();
      }).then(function (s) {
        state.obs = s.obs;
        (s.slots || []).forEach(function (sl) {
          var cur = slotById(sl.id);
          if (!cur) return;
          var on = !!sl.visible;
          if (!!cur.visible === on) return;
          cur.visible = on;
          paintSlotTree(cur);
        });
        setObsPill(s.obs && s.obs.connected);
      }).catch(function () {
        downBanner.hidden = false;
      });
    }, 2000);
  });
})();
