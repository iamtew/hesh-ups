(function () {
  // Fire stays on this page. Copy keeps the absolute listen address from /api/state.
  function popupURL(raw) {
    if (typeof raw !== "string" || raw === "" || /[\u0000-\u0020\\]/.test(raw)) return null;
    var u;
    try { u = new URL(raw, location.origin); } catch (e) { return null; }
    if (u.protocol !== "http:" && u.protocol !== "https:") return null;
    if (u.username || u.password || u.hash) return null;
    if (u.pathname !== "/api/popup/stop_all" && !/^\/api\/popup\/[a-z0-9-]+(\/(update|stop))?$/.test(u.pathname)) return null;
    return u;
  }
  window.heshPopupPost = function (raw) {
    var u = popupURL(raw);
    if (!u) return Promise.reject(new Error("links"));
    return fetch(u.pathname + u.search, { method: "POST" });
  };
  window.heshPopupAbs = function (raw) {
    var u = popupURL(raw);
    return u ? u.href : "";
  };

  var fileMenu = document.getElementById("file-menu");
  var btnFile = document.getElementById("btn-file");
  var settingsOverlay = document.getElementById("settings-overlay");
  if (!fileMenu || !btnFile) return;

  // Name and confirm stay in the app. WebView prompt/confirm shows the localhost URL.
  var askOverlay = document.createElement("div");
  askOverlay.id = "ask-overlay";
  askOverlay.className = "blur-overlay";
  askOverlay.hidden = true;
  askOverlay.innerHTML =
    '<div id="ask-panel" role="dialog" aria-modal="true" aria-labelledby="ask-title">' +
      '<div class="settings-head"><span id="ask-title"></span>' +
      '<button type="button" id="ask-x" aria-label="Cancel">' +
      '<svg class="icon" aria-hidden="true"><use href="/composer/icons.svg#tabler-x"></use></svg></button></div>' +
      '<div class="ask-body"><p id="ask-msg" class="settings-hint"></p>' +
      '<label id="ask-field">Name <input id="ask-input" type="text" spellcheck="false" autocomplete="off" /></label>' +
      '<div class="settings-actions"><button type="button" id="ask-cancel">Cancel</button>' +
      '<button type="button" id="ask-ok">OK</button></div></div></div>';
  document.body.appendChild(askOverlay);

  function finishAsk(val) {
    var done = askOverlay._finish;
    askOverlay._finish = null;
    askOverlay.hidden = true;
    if (done) done(val);
  }

  // alert: message, OK only. field: name. Otherwise confirm. Delete is the danger action.
  function dismissAsk() {
    finishAsk(askOverlay._alert ? true : null);
  }

  window.heshAsk = function (opts) {
    opts = opts || {};
    return new Promise(function (resolve) {
      if (askOverlay._finish) finishAsk(null);
      var alertOnly = !!opts.alert && !opts.field;
      askOverlay._alert = alertOnly;
      document.getElementById("ask-title").textContent = opts.title || "";
      var msg = document.getElementById("ask-msg");
      msg.textContent = opts.message || "";
      msg.hidden = !opts.message;
      var field = document.getElementById("ask-field");
      var input = document.getElementById("ask-input");
      field.hidden = !opts.field;
      input.value = opts.field ? (opts.value || "") : "";
      document.getElementById("ask-cancel").hidden = alertOnly;
      document.getElementById("ask-x").hidden = alertOnly;
      var okBtn = document.getElementById("ask-ok");
      okBtn.textContent = opts.ok || "OK";
      okBtn.classList.toggle("danger", okBtn.textContent === "Delete");
      askOverlay._finish = resolve;
      askOverlay.hidden = false;
      if (opts.field) {
        input.focus();
        input.select();
      } else {
        okBtn.focus();
      }
    });
  };

  window.heshFail = function (msg) {
    return window.heshAsk({ title: msg || "Failed", alert: true });
  };

  document.getElementById("ask-ok").addEventListener("click", function () {
    var field = document.getElementById("ask-field");
    if (!field.hidden) finishAsk(document.getElementById("ask-input").value);
    else finishAsk(true);
  });
  document.getElementById("ask-cancel").addEventListener("click", function () { finishAsk(null); });
  document.getElementById("ask-x").addEventListener("click", function () { dismissAsk(); });
  askOverlay.addEventListener("click", function (e) {
    if (e.target === askOverlay) dismissAsk();
  });
  document.getElementById("ask-input").addEventListener("keydown", function (e) {
    if (e.key !== "Enter") return;
    e.preventDefault();
    document.getElementById("ask-ok").click();
  });

  function note(msg) {
    if (window.heshStatus) window.heshStatus(msg);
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
      ta.setAttribute("readonly", "");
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

  function hideMenu() {
    fileMenu.hidden = true;
    btnFile.setAttribute("aria-expanded", "false");
  }
  window.heshHideFileMenu = hideMenu;

  function postView(path, surface) {
    var body = { surface: surface };
    if (surface === "overlay" && window.heshOverlayPath) body.path = window.heshOverlayPath();
    fetch(path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).catch(function () {});
  }

  function errHTTP(r) {
    return r.json().then(function (e) {
      return (e && (e.message || e.error)) || r.statusText;
    }).catch(function () {
      return r.statusText;
    });
  }

  window.heshCopySBImport = function (kind, id) {
    var q = "?kind=" + encodeURIComponent(kind || "pack");
    if (id) q += "&id=" + encodeURIComponent(id);
    return fetch("/api/streamerbot/import" + q).then(function (r) {
      if (!r.ok) return errHTTP(r).then(function (m) { throw new Error(m); });
      return r.json();
    }).then(function (d) {
      if (!d || !d.import) throw new Error("import");
      return copyText(d.import);
    }).then(function () {
      note("Copied Streamer.bot import");
    }).catch(function (err) {
      window.heshFail((err && err.message) || "Copy failed");
    });
  };

  var sbSaveBusy = false;
  window.heshSaveSBImport = function (kind, id) {
    if (sbSaveBusy) {
      window.heshFail("Save As is already open");
      return Promise.resolve();
    }
    sbSaveBusy = true;
    var body = { kind: kind || "pack" };
    if (id) body.id = id;
    return fetch("/api/streamerbot/save", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).then(function (r) {
      if (!r.ok) return errHTTP(r).then(function (m) { throw new Error(m); });
      return r.json();
    }).then(function (d) {
      if (d && d.cancelled) return;
      if (d && d.ok) note("Saved Streamer.bot import");
      else window.heshFail("Save failed");
    }).catch(function (err) {
      window.heshFail((err && err.message) || "Save failed");
    }).finally(function () {
      sbSaveBusy = false;
    });
  };

  var copied = { composer: "Copied composer URL", triggers: "Copied triggers URL", overlay: "Copied overlay URL" };

  fileMenu.addEventListener("click", function (e) {
    e.stopPropagation();
    var btn = e.target.closest("button");
    if (!btn) return;
    var surface = btn.getAttribute("data-surface");
    var act = btn.getAttribute("data-act");
    if (surface && act === "window") {
      hideMenu();
      postView("/api/view/open", surface);
      return;
    }
    if (surface && act === "browser") {
      hideMenu();
      postView("/api/view/browser", surface);
      return;
    }
    if (surface && act === "copy") {
      var url = location.origin + "/" + surface + "/";
      if (surface === "overlay" && window.heshOverlayPath) url = location.origin + window.heshOverlayPath();
      // LAN dock opened with ?token=. Copy triggers URL has to keep it or the paste 401s.
      if (surface === "triggers") {
        var tok = new URLSearchParams(location.search).get("token");
        if (tok) url += "?token=" + encodeURIComponent(tok);
      }
      copyText(url).then(function () {
        note(copied[surface] || "Copied");
      }).catch(function () { window.heshFail("Copy failed"); });
      return;
    }
  });

  btnFile.addEventListener("click", function (e) {
    e.stopPropagation();
    if (window.heshHideSlotMenu) window.heshHideSlotMenu();
    fileMenu.hidden = !fileMenu.hidden;
    btnFile.setAttribute("aria-expanded", fileMenu.hidden ? "false" : "true");
  });
  document.addEventListener("click", hideMenu);

  document.getElementById("file-settings").addEventListener("click", function () { openSettings("obs"); });
  document.getElementById("file-help").addEventListener("click", function () {
    hideMenu();
    fetch("/api/help", { method: "POST" }).catch(function () {});
  });
  document.getElementById("file-close").addEventListener("click", function () {
    hideMenu();
    fetch("/api/view/close", { method: "POST" }).finally(function () { window.close(); });
  });
  document.getElementById("file-quit").addEventListener("click", function () {
    fetch("/api/quit", { method: "POST" }).catch(function () {});
  });

  var activeCollection = { id: "main", label: "Main" };
  var collectionLive = false;
  var collectionCount = 1;

  window.heshPaintCollection = function (s) {
    var sel = document.getElementById("collection");
    if (!sel || !s) return;
    if (s.collection && s.collection.id) activeCollection = s.collection;
    collectionLive = (s.slots || []).some(function (sl) { return !!sl.visible; });
    var cols = s.collections || [];
    collectionCount = cols.length;
    var same = sel.options.length === cols.length;
    for (var i = 0; same && i < cols.length; i++) {
      if (sel.options[i].value !== cols[i].id || sel.options[i].textContent !== cols[i].label) same = false;
    }
    if (!same) {
      sel.innerHTML = "";
      cols.forEach(function (c) {
        var o = document.createElement("option");
        o.value = c.id;
        o.textContent = c.label;
        sel.appendChild(o);
      });
    }
    if (activeCollection.id) sel.value = activeCollection.id;
  };

  function collectionCall(path, method, body) {
    hideMenu();
    var opt = { method: method };
    if (body) {
      opt.headers = { "Content-Type": "application/json" };
      opt.body = JSON.stringify(body);
    }
    return fetch(path, opt).then(function (r) {
      if (!r.ok) {
        return r.json().then(function (e) {
          throw new Error((e && e.message) || "Collection failed");
        });
      }
      if (window.heshReload) return window.heshReload();
    }).catch(function (err) {
      window.heshFail(err.message || "Collection failed");
      if (window.heshReload) window.heshReload();
    });
  }

  var colSel = document.getElementById("collection");
  if (colSel) {
    colSel.addEventListener("change", function () {
      var next = colSel.value;
      var prev = activeCollection.id;
      if (!next || next === prev) return;
      var label = colSel.options[colSel.selectedIndex] ? colSel.options[colSel.selectedIndex].textContent : next;
      if (!collectionLive) {
        collectionCall("/api/collections/" + encodeURIComponent(next) + "/activate", "POST");
        return;
      }
      window.heshAsk({
        title: "Switch collection",
        message: "Switch to " + label + "? Popups on air will stop.",
        ok: "Switch",
      }).then(function (yes) {
        if (!yes) {
          colSel.value = prev;
          return;
        }
        collectionCall("/api/collections/" + encodeURIComponent(next) + "/activate", "POST");
      });
    });
  }
  document.getElementById("file-col-new").addEventListener("click", function () {
    hideMenu();
    window.heshAsk({ title: "New collection", field: true, ok: "Create" }).then(function (label) {
      if (label == null || !String(label).trim()) return;
      collectionCall("/api/collections", "POST", { label: String(label).trim() });
    });
  });
  document.getElementById("file-col-dup").addEventListener("click", function () {
    collectionCall("/api/collections/" + encodeURIComponent(activeCollection.id) + "/duplicate", "POST");
  });
  document.getElementById("file-col-export").addEventListener("click", function () {
    hideMenu();
    var id = activeCollection.id;
    var name = String(activeCollection.label || "collection").replace(/[^A-Za-z0-9._-]+/g, "-").replace(/^-+|-+$/g, "") || "collection";
    name += ".hesh";
    var picked = window.showSaveFilePicker
      ? window.showSaveFilePicker({ suggestedName: name })
      : Promise.resolve(null);
    picked.then(function (handle) {
      return fetch("/api/collections/" + encodeURIComponent(id) + "/export").then(function (r) {
        if (!r.ok) return r.json().then(function (e) { throw new Error((e && e.message) || "Export failed"); });
        return r.blob().then(function (blob) {
          if (handle) {
            return handle.createWritable().then(function (w) {
              return w.write(blob).then(function () { return w.close(); });
            });
          }
          var a = document.createElement("a");
          var url = URL.createObjectURL(blob);
          a.href = url;
          a.download = name;
          a.click();
          setTimeout(function () { URL.revokeObjectURL(url); }, 1000);
        });
      });
    }).catch(function (err) {
      if (err && err.name === "AbortError") return;
      window.heshFail(err.message || "Export failed");
    });
  });
  var importFile = document.createElement("input");
  importFile.type = "file";
  importFile.accept = ".hesh,.zip";
  importFile.hidden = true;
  document.body.appendChild(importFile);
  document.getElementById("file-col-import").addEventListener("click", function () {
    hideMenu();
    importFile.value = "";
    importFile.click();
  });
  importFile.addEventListener("change", function () {
    var f = importFile.files && importFile.files[0];
    if (!f) return;
    fetch("/api/collections/import", { method: "POST", body: f }).then(function (r) {
      if (!r.ok) return r.json().then(function (e) { throw new Error((e && e.message) || "Import failed"); });
      return r.json();
    }).then(function (c) {
      note("Imported " + ((c && c.label) || "collection"));
      if (window.heshReload) return window.heshReload();
    }).catch(function (err) {
      window.heshFail(err.message || "Import failed");
    });
  });
  document.getElementById("file-col-rename").addEventListener("click", function () {
    hideMenu();
    window.heshAsk({
      title: "Rename collection",
      field: true,
      value: activeCollection.label || "",
      ok: "Rename",
    }).then(function (label) {
      if (label == null || !String(label).trim()) return;
      collectionCall("/api/collections/" + encodeURIComponent(activeCollection.id), "PUT", { label: String(label).trim() });
    });
  });
  function currentOverlayID() {
    if (window.heshOverlayID) {
      var id = window.heshOverlayID();
      if (id) return Promise.resolve(id);
    }
    return fetch("/api/state").then(function (r) { return r.json(); }).then(function (s) {
      return (s.overlay && s.overlay.id) || "";
    });
  }

  var ovNew = document.getElementById("file-ov-new");
  if (ovNew) {
    ovNew.addEventListener("click", function () {
      hideMenu();
      window.heshAsk({ title: "New overlay", field: true, ok: "Create" }).then(function (label) {
      if (label == null || !String(label).trim()) return;
      var body = { label: String(label).trim() };
      if (window.heshOverlayID) body.overlay_id = window.heshOverlayID();
      fetch("/api/overlays", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      }).then(function (r) {
        if (!r.ok) return r.json().then(function (e) { throw new Error((e && e.message) || "Overlay failed"); });
        return r.json();
      }).then(function (o) {
        if (o && o.id && window.heshUseOverlay) window.heshUseOverlay(o.id);
        if (window.heshReload) return window.heshReload();
      }).catch(function (err) { window.heshFail(err.message || "Overlay failed"); });
      });
    });
    document.getElementById("file-ov-rename").addEventListener("click", function () {
      hideMenu();
      currentOverlayID().then(function (id) {
        if (!id) return;
        var cur = (window.heshOverlayID && stateLabel()) || "";
        window.heshAsk({ title: "Rename overlay", field: true, value: cur, ok: "Rename" }).then(function (label) {
          if (label == null || !String(label).trim()) return;
          collectionCall("/api/overlays/" + encodeURIComponent(id), "PUT", { label: String(label).trim() });
        });
      }).catch(function () { window.heshFail("Overlay failed"); });
    });
    document.getElementById("file-ov-delete").addEventListener("click", function () {
      currentOverlayID().then(function (id) {
        if (!id) return;
        var name = stateLabel() || "this overlay";
        window.heshAsk({
          title: "Delete overlay",
          message: "Delete overlay " + name + "? Places on it are removed. A slot that is only here is deleted. Media files stay.",
          ok: "Delete",
        }).then(function (yes) {
          if (!yes) return;
          collectionCall("/api/overlays/" + encodeURIComponent(id), "DELETE");
        });
      }).catch(function () { window.heshFail("Overlay failed"); });
    });
  }

  function stateLabel() {
    var sel = document.getElementById("overlay");
    if (!sel || sel.selectedIndex < 0) return "";
    return sel.options[sel.selectedIndex].textContent || "";
  }

  document.getElementById("file-col-delete").addEventListener("click", function () {
    hideMenu();
    if (collectionCount < 2) {
      window.heshFail("Can't delete the last collection");
      return;
    }
    var name = activeCollection.label || "this collection";
    window.heshAsk({
      title: "Delete collection",
      message: "Delete collection " + name + "? Its popups are removed. Another collection is switched on, and popups on air will stop. Media files stay.",
      ok: "Delete",
    }).then(function (yes) {
      if (!yes) return;
      collectionCall("/api/collections/" + encodeURIComponent(activeCollection.id), "DELETE");
    });
  });

  fetch("/api/health").then(function (r) { return r.json(); }).then(function (h) {
    document.getElementById("file-version").textContent = h.version || "";
  }).catch(function () {});

  if (!settingsOverlay) return;

  function showSettingsPage(name) {
    document.querySelectorAll(".settings-nav button").forEach(function (b) {
      b.classList.toggle("sel", b.dataset.set === name);
    });
    document.getElementById("set-obs").hidden = name !== "obs";
    var sbPage = document.getElementById("set-sb");
    if (sbPage) sbPage.hidden = name !== "sb";
    document.getElementById("set-app").hidden = name !== "app";
    var emotes = document.getElementById("set-emotes");
    if (emotes) emotes.hidden = name !== "emotes";
  }

  var emoteDraft = [];

  function paintEmoteGrid() {
    var grid = document.getElementById("emote-grid");
    var find = document.getElementById("emote-find");
    if (!grid) return;
    var q = find ? find.value.toLowerCase() : "";
    grid.innerHTML = "";
    emoteDraft.forEach(function (row) {
      if (q && String(row.code).toLowerCase().indexOf(q) < 0) return;
      var btn = document.createElement("button");
      btn.type = "button";
      btn.className = "emote-tile" + (row.enabled ? "" : " off");
      btn.title = row.enabled ? "On" : "Off";
      var img = document.createElement("img");
      img.src = row.url || "";
      img.alt = "";
      btn.appendChild(img);
      var name = document.createElement("span");
      name.textContent = row.code;
      btn.appendChild(name);
      var set = document.createElement("span");
      set.className = "set";
      set.textContent = row.set === "channel" ? "Channel" : "Global";
      btn.appendChild(set);
      btn.addEventListener("click", function () {
        row.enabled = !row.enabled;
        paintEmoteGrid();
      });
      grid.appendChild(btn);
    });
  }

  function loadEmoteGrid() {
    if (!document.getElementById("emote-grid")) return Promise.resolve();
    return fetch("/api/emotes").then(function (r) {
      if (!r.ok) throw new Error("emotes");
      return r.json();
    }).then(function (body) {
      emoteDraft = (body.emotes || []).map(function (row) {
        return { code: row.code, set: row.set, enabled: !!row.enabled, url: row.url };
      });
      paintEmoteGrid();
    });
  }

  function emotePrefs() {
    return {
      emote_channel: document.getElementById("emote-channel").value.trim(),
      emote_channel_on: document.getElementById("emote-channel-on").checked ? "1" : "0",
      emote_global_on: document.getElementById("emote-global-on").checked ? "1" : "0",
      emote_animated: document.getElementById("emote-animated").checked ? "1" : "0",
    };
  }

  function emoteEnabledBody() {
    return {
      emotes: emoteDraft.map(function (row) {
        return { code: row.code, set: row.set, enabled: !!row.enabled };
      }),
    };
  }

  var obsOverlays = [];

  function obsSourceName(label) {
    label = String(label || "").trim() || "Main";
    return "Hesh Ups · " + label;
  }

  function paintObsLock(obs, col) {
    var live = (obs && obs.scene_collection) || "";
    var lock = (col && col.obs_scene_collection) || "";
    var connected = !!(obs && obs.connected);
    var mismatch = connected && !!lock && !!live && lock !== live;
    var st = document.getElementById("obs-status");
    if (st) {
      if (!connected) st.textContent = "Disconnected";
      else if (live) st.textContent = "Connected · OBS scene collection " + live;
      else st.textContent = "Connected";
    }
    var lockEl = document.getElementById("obs-lock");
    if (lockEl) {
      if (!lock) lockEl.textContent = "Not locked · add Browser Sources by hand, or Create / update to lock";
      else if (!connected) lockEl.textContent = "Locked to OBS scene collection " + lock;
      else if (mismatch) lockEl.textContent = "This collection is locked to " + lock + ". OBS has " + live + ". Switch OBS to " + lock + ", or Lock to " + live + ". Create / update is off.";
      else lockEl.textContent = "Locked to OBS scene collection " + lock;
    }
    var lockBtn = document.getElementById("obs-lock-btn");
    if (lockBtn) {
      lockBtn.hidden = !connected || !live || lock === live;
      lockBtn.textContent = live ? ("Lock to " + live) : "Lock to live";
    }
    var unlockBtn = document.getElementById("obs-unlock");
    if (unlockBtn) unlockBtn.hidden = !lock;
    var createBtn = document.getElementById("obs-browser");
    if (createBtn) createBtn.disabled = !connected || !live || mismatch;
  }

  window.heshPaintObs = function (s) {
    var el = document.getElementById("obs-pill");
    var obs = s && s.obs;
    var col = s && s.collection;
    var connected = !!(obs && obs.connected);
    var live = (obs && obs.scene_collection) || "";
    var lock = (col && col.obs_scene_collection) || "";
    var mismatch = connected && !!lock && !!live && lock !== live;
    if (el) {
      el.className = connected && !mismatch ? "up" : "";
      var text = document.getElementById("obs-pill-text");
      if (text) {
        if (!connected) text.textContent = "OBS offline";
        else if (mismatch) text.textContent = "OBS mismatch";
        else text.textContent = "OBS connected";
      }
    }
    var sbSt = document.getElementById("sb-status");
    if (sbSt) sbSt.textContent = (s && s.streamerbot && s.streamerbot.connected) ? "Connected" : "Disconnected";
    if (s && s.overlays) obsOverlays = s.overlays;
    var settings = document.getElementById("settings-overlay");
    if (settings && !settings.hidden) paintObsLock(obs, col);
  };

  function fillObsMeta(obs, col) {
    var size = document.getElementById("obs-size");
    var match = document.getElementById("obs-match");
    var box = document.getElementById("obs-scenes");
    var cw = obs && obs.canvas ? obs.canvas.w : 0;
    var ch = obs && obs.canvas ? obs.canvas.h : 0;
    var on = obs && obs.connected && cw > 0 && ch > 0;
    paintObsLock(obs, col);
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

  var sbSwitch = ["twitch", "youtube", "kick", "tips", "hardware", "other"];

  // Empty sb_platforms is the unsaved default: Twitch, YouTube, and Kick on.
  function paintSBPlatforms(raw) {
    var on = { twitch: true, youtube: true, kick: true, tips: false, hardware: false, other: false };
    if (raw) {
      try {
        var got = JSON.parse(raw);
        var known = false;
        sbSwitch.forEach(function (k) {
          if (got[k] === "1" || got[k] === "0") { on[k] = got[k] === "1"; known = true; }
        });
        if (!known) on = { twitch: true, youtube: true, kick: true, tips: false, hardware: false, other: false };
      } catch (e) {}
    }
    sbSwitch.forEach(function (k) {
      var el = document.getElementById("sb-" + k);
      if (el) el.checked = !!on[k];
    });
  }

  function sbPlatformsPayload() {
    var body = {};
    sbSwitch.forEach(function (k) {
      var el = document.getElementById("sb-" + k);
      body[k] = el && el.checked ? "1" : "0";
    });
    return JSON.stringify(body);
  }

  function knownBg(v, fallback) {
    if (v === "black" || v === "studio_navy" || v === "checkerboard_big" || v === "checkerboard_small") return v;
    return fallback;
  }

  function fillSettings(kv) {
    document.getElementById("obs-host").value = kv.obs_host || "";
    document.getElementById("obs-port").value = kv.obs_port || "";
    document.getElementById("obs-pass").value = kv.obs_password || "";
    var sbHost = document.getElementById("sb-host");
    if (sbHost) {
      sbHost.value = kv.sb_host || "";
      document.getElementById("sb-port").value = kv.sb_port || "";
      document.getElementById("sb-pass").value = kv.sb_password || "";
      paintSBPlatforms(kv.sb_platforms || "");
    }
    document.getElementById("obs-attach").value = kv.obs_attach_scenes || "";
    document.getElementById("obs-stack").value = kv.obs_stack === "back" ? "back" : "front";
    document.getElementById("autostart").checked = kv.autostart === "1";
    document.getElementById("open-composer").checked = kv.open_composer !== "0";
    document.getElementById("open-triggers").checked = kv.open_triggers === "1";
    document.getElementById("open-overlay").checked = kv.open_overlay === "1";
    document.getElementById("app-token").value = kv.token || "";
    var allowLan = document.getElementById("allow-lan");
    if (allowLan) allowLan.checked = kv.bind === "0.0.0.0";
    paintLanURLs(kv.lan_ipv4 || "");
    var plotName = document.getElementById("plot-name-size");
    if (plotName) plotName.value = kv.composer_name_size || "10";
    var solo = document.getElementById("solo-audio");
    if (solo) solo.checked = kv.solo_audio === "1";
    var canvasBg = document.getElementById("composer-canvas-bg");
    if (canvasBg) canvasBg.value = knownBg(kv.composer_canvas_bg, "black");
    var overlayBg = document.getElementById("overlay-preview-bg");
    if (overlayBg) overlayBg.value = knownBg(kv.overlay_preview_bg, "studio_navy");
    var overlayMute = document.getElementById("overlay-preview-mute");
    if (overlayMute) overlayMute.checked = kv.overlay_preview_mute === "1";
    if (window.heshApplyNameSize) window.heshApplyNameSize(kv.composer_name_size);
    if (window.heshApplyCanvasBg) window.heshApplyCanvasBg(kv.composer_canvas_bg);
    var emoteChannel = document.getElementById("emote-channel");
    if (emoteChannel) {
      emoteChannel.value = kv.emote_channel || "";
      document.getElementById("emote-channel-on").checked = kv.emote_channel_on !== "0";
      document.getElementById("emote-global-on").checked = kv.emote_global_on !== "0";
      document.getElementById("emote-animated").checked = kv.emote_animated !== "0";
    }
    document.getElementById("obs-msg").textContent = "";
    if (window.heshSetToken) window.heshSetToken(kv.token || "");
    if (window.heshApplyGrid) window.heshApplyGrid(kv.composer_grid, kv.composer_snap);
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

  var lanIPv4 = "";

  function paintLanURLs(ip) {
    if (ip) lanIPv4 = ip;
    var box = document.getElementById("lan-urls");
    var on = document.getElementById("allow-lan");
    if (!box || !on) return;
    if (!on.checked || !lanIPv4) {
      box.hidden = true;
      box.textContent = "";
      return;
    }
    var port = location.port || "80";
    var path = window.heshOverlayPath ? window.heshOverlayPath() : "/overlay/";
    var token = document.getElementById("app-token").value;
    box.hidden = false;
    box.textContent = "Overlay " + "http://" + lanIPv4 + ":" + port + path +
      " Triggers http://" + lanIPv4 + ":" + port + "/triggers/?token=" + encodeURIComponent(token);
  }

  function settingsPayloadBase() {
    return {
      obs_host: document.getElementById("obs-host").value,
      obs_port: document.getElementById("obs-port").value,
      obs_password: document.getElementById("obs-pass").value,
      sb_host: document.getElementById("sb-host").value,
      sb_port: document.getElementById("sb-port").value,
      sb_password: document.getElementById("sb-pass").value,
      sb_platforms: sbPlatformsPayload(),
      obs_attach_scenes: attachScenesJSON(),
      obs_stack: document.getElementById("obs-stack").value === "back" ? "back" : "front",
      autostart: document.getElementById("autostart").checked ? "1" : "0",
      open_composer: document.getElementById("open-composer").checked ? "1" : "0",
      open_triggers: document.getElementById("open-triggers").checked ? "1" : "0",
      open_overlay: document.getElementById("open-overlay").checked ? "1" : "0",
      token: document.getElementById("app-token").value,
      bind: document.getElementById("allow-lan") && document.getElementById("allow-lan").checked ? "0.0.0.0" : "127.0.0.1",
    };
  }

  function settingsPayload() {
    var body = settingsPayloadBase();
    if (document.getElementById("emote-channel")) {
      var prefs = emotePrefs();
      Object.keys(prefs).forEach(function (k) { body[k] = prefs[k]; });
    }
    var plotName = document.getElementById("plot-name-size");
    if (plotName) body.composer_name_size = plotName.value;
    var solo = document.getElementById("solo-audio");
    if (solo) body.solo_audio = solo.checked ? "1" : "0";
    var canvasBg = document.getElementById("composer-canvas-bg");
    if (canvasBg) body.composer_canvas_bg = canvasBg.value;
    var overlayBg = document.getElementById("overlay-preview-bg");
    if (overlayBg) body.overlay_preview_bg = overlayBg.value;
    var overlayMute = document.getElementById("overlay-preview-mute");
    if (overlayMute) body.overlay_preview_mute = overlayMute.checked ? "1" : "0";
    return body;
  }

  function saveSettings() {
    var saved = fetch("/api/settings", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(settingsPayload()),
    });
    if (!document.getElementById("emote-grid")) return saved;
    return saved.then(function (r) {
      if (!r.ok) return r;
      return fetch("/api/emotes", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(emoteEnabledBody()),
      }).then(function () { return r; }, function () { return r; });
    });
  }

  function openSettings(page) {
    hideMenu();
    showSettingsPage(page || "obs");
    settingsOverlay.hidden = false;
    fetch("/api/settings").then(function (r) {
      if (!r.ok) throw new Error("settings");
      return r.json();
    }).then(function (kv) {
      fillSettings(kv);
      return loadEmoteGrid();
    }).then(function () {
      return fetch("/api/obs/scenes");
    }).then(function (r) {
      if (!r || !r.ok) return { connected: false, scenes: [], canvas: { w: 0, h: 0 } };
      return r.json();
    }).then(function (obs) {
      return fetch("/api/state").then(function (r) {
        if (!r.ok) return { obs: obs };
        return r.json().then(function (st) {
          if (st.overlays) obsOverlays = st.overlays;
          if (st.collection) activeCollection = st.collection;
          fillObsMeta(obs, st.collection);
          window.heshPaintObs(st);
          return st;
        });
      }).catch(function () {
        fillObsMeta(obs, activeCollection);
      });
    }).catch(function () {
      window.heshFail("Could not load settings");
    });
  }

  function discardSettings() {
    if (!settingsOverlay || settingsOverlay.hidden) return;
    settingsOverlay.hidden = true;
  }

  function commitSettings() {
    if (!settingsOverlay || settingsOverlay.hidden) return;
    var allowLanOn = document.getElementById("allow-lan");
    var tokenField = document.getElementById("app-token");
    if (allowLanOn && allowLanOn.checked && !(tokenField && tokenField.value.trim())) {
      window.heshFail("Allow other PCs on this network needs a token");
      return;
    }
    saveSettings().then(function (r) {
      if (!r || !r.ok) {
        window.heshFail("Could not save settings");
        return;
      }
      if (window.heshSetToken) window.heshSetToken(document.getElementById("app-token").value);
      if (window.heshApplyNameSize) {
        var nameSize = document.getElementById("plot-name-size");
        if (nameSize) window.heshApplyNameSize(nameSize.value);
      }
      if (window.heshApplyCanvasBg) {
        var canvasBg = document.getElementById("composer-canvas-bg");
        if (canvasBg) window.heshApplyCanvasBg(canvasBg.value);
      }
      settingsOverlay.hidden = true;
      if (window.heshReload) window.heshReload();
    }).catch(function () {
      window.heshFail("Could not save settings");
    });
  }

  window.heshFillSettings = fillSettings;
  window.heshOpenSettings = openSettings;

  document.querySelectorAll(".settings-nav button").forEach(function (b) {
    b.addEventListener("click", function () { showSettingsPage(b.dataset.set); });
  });
  document.getElementById("settings-close").addEventListener("click", discardSettings);
  document.getElementById("settings-cancel").addEventListener("click", discardSettings);
  document.getElementById("settings-ok").addEventListener("click", commitSettings);
  var allowLan = document.getElementById("allow-lan");
  if (allowLan) allowLan.addEventListener("change", function () { paintLanURLs(""); });
  var appToken = document.getElementById("app-token");
  if (appToken) appToken.addEventListener("input", function () { paintLanURLs(""); });
  var plotNameSize = document.getElementById("plot-name-size");
  if (plotNameSize) plotNameSize.addEventListener("wheel", function (e) { e.preventDefault(); }, { passive: false });
  var emoteFind = document.getElementById("emote-find");
  if (emoteFind) emoteFind.addEventListener("input", paintEmoteGrid);
  var emoteSync = document.getElementById("emote-sync");
  if (emoteSync) emoteSync.addEventListener("click", function () {
    var msg = document.getElementById("emote-msg");
    msg.textContent = "Sync emotes…";
    var body = emotePrefs();
    body.emotes = emoteEnabledBody().emotes;
    fetch("/api/emotes/sync", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).then(function (r) {
      return r.json().then(function (j) { return { ok: r.ok, body: j }; });
    }).then(function (res) {
      if (!res.ok) {
        msg.textContent = (res.body && res.body.message) || "Sync emotes failed";
        return;
      }
      emoteDraft = (res.body.emotes || []).map(function (row) {
        return { code: row.code, set: row.set, enabled: !!row.enabled, url: row.url };
      });
      paintEmoteGrid();
      msg.textContent = "Synced " + emoteDraft.length;
    }).catch(function () {
      msg.textContent = "Sync emotes failed";
    });
  });
  settingsOverlay.addEventListener("click", function (e) {
    if (e.target === settingsOverlay) discardSettings();
  });
  document.getElementById("obs-match").addEventListener("click", function () {
    var btn = document.getElementById("obs-match");
    if (!btn.dataset.w || !btn.dataset.h) return;
    if (window.heshPutCanvas) {
      window.heshPutCanvas(btn.dataset.w, btn.dataset.h);
      return;
    }
    var canvasBody = { canvas_w: btn.dataset.w, canvas_h: btn.dataset.h };
    if (window.heshOverlayID) canvasBody.overlay_id = window.heshOverlayID();
    fetch("/api/settings", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(canvasBody),
    }).then(function () {
      if (window.heshReload) window.heshReload();
    });
  });
  function tickedSceneNames() {
    var names = [];
    document.querySelectorAll("#obs-scenes input[type=checkbox]").forEach(function (el) {
      if (el.checked) names.push(el.value);
    });
    return names;
  }

  document.getElementById("obs-lock-btn").addEventListener("click", function () {
    fetch("/api/obs/scenes").then(function (r) { return r.json(); }).then(function (obs) {
      var live = (obs && obs.scene_collection) || "";
      if (!obs.connected || !live) return;
      window.heshAsk({
        title: "Lock to " + live,
        message: "This collection will lock to OBS scene collection " + live + ". Create / update still needs a confirm.",
        ok: "Lock",
      }).then(function (yes) {
        if (!yes) return;
        collectionCall("/api/collections/" + encodeURIComponent(activeCollection.id), "PUT", { obs_scene_collection: live });
      });
    });
  });
  document.getElementById("obs-unlock").addEventListener("click", function () {
    var lock = activeCollection.obs_scene_collection || "";
    window.heshAsk({
      title: "Clear lock",
      message: lock
        ? "Clear the lock on OBS scene collection " + lock + "? Create / update will not write until you lock again."
        : "Clear the OBS scene collection lock?",
      ok: "Clear lock",
    }).then(function (yes) {
      if (!yes) return;
      collectionCall("/api/collections/" + encodeURIComponent(activeCollection.id), "PUT", { obs_scene_collection: "" });
    });
  });
  document.getElementById("obs-browser").addEventListener("click", function () {
    var msg = document.getElementById("obs-msg");
    var createBtn = document.getElementById("obs-browser");
    if (createBtn.disabled) return;
    if (attachScenesJSON() === "[]") {
      msg.textContent = "Tick at least one scene.";
      return;
    }
    Promise.all([
      fetch("/api/obs/scenes").then(function (r) { return r.json(); }),
      fetch("/api/state").then(function (r) { return r.json(); }),
    ]).then(function (pair) {
      var obs = pair[0];
      var st = pair[1];
      if (st.overlays) obsOverlays = st.overlays;
      if (st.collection) activeCollection = st.collection;
      fillObsMeta(obs, st.collection);
      var live = (obs && obs.scene_collection) || "";
      if (!obs.connected || !live) {
        msg.textContent = "OBS offline.";
        return;
      }
      var lock = (st.collection && st.collection.obs_scene_collection) || "";
      if (lock && lock !== live) {
        msg.textContent = "OBS scene collection mismatch.";
        return;
      }
      var names = (obsOverlays.length ? obsOverlays : [{ label: "Main" }]).map(function (o) {
        return obsSourceName(o.label);
      });
      var scenes = tickedSceneNames();
      var head = lock
        ? "Write on OBS scene collection " + live + "."
        : "This locks this collection to OBS scene collection " + live + ".";
      return window.heshAsk({
        title: "Create / update Browser Source",
        message: head + " Sources: " + names.join(", ") + ". Scenes: " + scenes.join(", ") + ". Unticked scenes lose those sources.",
        ok: "Create / update",
      }).then(function (yes) {
        if (!yes) return;
        return saveSettings().then(function () {
          return fetch("/api/obs/browser-source", { method: "POST" });
        }).then(function (r) {
          if (r.ok) {
            msg.textContent = "Browser Source created or updated.";
            if (window.heshReload) window.heshReload();
            return;
          }
          return r.json().then(function (e) {
            msg.textContent = (e && e.message) || "failed";
          });
        });
      });
    }).catch(function () {
      msg.textContent = "Could not reach OBS.";
    });
  });
  document.addEventListener("keydown", function (e) {
    if (e.key !== "Escape") return;
    if (!askOverlay.hidden) {
      dismissAsk();
      e.stopImmediatePropagation();
      return;
    }
    var sb = document.getElementById("sb-overlay");
    if (sb && !sb.hidden) return;
    var sbPick = document.getElementById("sb-pick");
    if (sbPick && !sbPick.hidden) return;
    var text = document.getElementById("text-overlay");
    if (text && !text.hidden) return;
    var fontPop = document.getElementById("font-pop");
    var colorPop = document.getElementById("color-pop");
    if ((fontPop && !fontPop.hidden) || (colorPop && !colorPop.hidden)) return;
    discardSettings();
  });
})();
