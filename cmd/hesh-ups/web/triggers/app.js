(function () {
  window.heshStatus = setStatus;
  var statusTimer = 0;
  var stopAll = "";
  var activeCol = "";
  var lastKey = "";
  var byId = {};
  var downBanner = document.getElementById("down-banner");
  var list = document.getElementById("list");
  var empty = document.getElementById("empty");
  var lastFire = document.getElementById("last-fire");
  var lastFireKey = "";

  function icon(name) {
    return '<svg class="icon" aria-hidden="true"><use href="/composer/icons.svg#tabler-' + name + '"></use></svg>';
  }

  function kindIcon(s) {
    if (s.media_kind === "group") return "stack-2";
    if (s.media_kind === "image") return "photo";
    if (s.media_kind === "spin") return "rotate-3d";
    if (s.media_kind === "gif") return "gif";
    if (s.media_kind === "video") return "movie";
    if (s.media_kind === "audio") return "volume";
    if (s.media_kind === "confetti") return "confetti";
    if (s.media_kind === "smoke") return "cloud-fog";
    if (s.media_kind === "hearts") return "heart";
    if (s.media_kind === "emote") return "mood-smile";
    if (s.media_kind === "wash") return "ripple";
    return "letter-t";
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

  function linksOf(id) {
    var s = byId[id];
    return (s && s.links) || null;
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
      return (e && (e.message || e.error)) || r.statusText;
    }).catch(function () {
      return r.statusText;
    });
  }

  function topSlots(slots) {
    return (slots || []).filter(function (s) {
      return !s.parent_id;
    }).sort(function (a, b) {
      if (a.z !== b.z) return b.z - a.z;
      return a.id < b.id ? -1 : a.id > b.id ? 1 : 0;
    });
  }

  function isOn(s) {
    return s.enabled !== false && s.enabled !== 0 && s.enabled !== "0";
  }

  var sbPlatforms = { twitch: "1", youtube: "1", kick: "1", tips: "0", hardware: "0", other: "0" };
  var sbTips = { streamlabs: 1, streamelements: 1, kofi: 1, tipeeestream: 1, patreon: 1, donordrive: 1, fourthwall: 1, throne: 1, pally: 1, pallygg: 1, treatstream: 1, shopify: 1 };
  var sbHardware = { elgato: 1, midi: 1, vtubestudio: 1, voicemod: 1, pulsoid: 1, hyperate: 1, obsbot: 1, meldstudio: 1, meld: 1 };

  function sbBucket(source) {
    var s = String(source || "").trim().toLowerCase();
    if (s === "twitch" || s === "youtube" || s === "kick") return s;
    if (sbTips[s]) return "tips";
    if (sbHardware[s]) return "hardware";
    return "other";
  }

  // A platform that is off stays in state and is not painted.
  function sbShown(b) {
    return sbPlatforms[sbBucket(b.source)] !== "0";
  }

  function layoutKey(rows) {
    return rows.map(function (s) {
      var binds = (s.streamerbot || []).map(function (b) {
        return [b.id, b.action, b.reward_title || "", sbShown(b) ? "1" : "0"].join(":");
      }).join(",");
      return [s.id, s.label || "", s.media_kind || "", isOn(s) ? "1" : "0", binds].join("\t");
    }).join("\n");
  }

  function sbAct(act, word, on) {
    var btn = document.createElement("button");
    btn.type = "button";
    btn.setAttribute("data-act", act);
    btn.textContent = word;
    if (on) btn.className = "sel";
    return btn;
  }

  function sbLines(s) {
    var box = document.createElement("div");
    box.className = "sb-lines";
    (s.streamerbot || []).forEach(function (b) {
      if (!sbShown(b)) return;
      var line = document.createElement("div");
      line.className = "sb-line";
      line.dataset.bind = String(b.id);
      var lab = document.createElement("span");
      lab.textContent = (b.label || (b.source + " · " + b.type)) + (b.reward_title ? " " + b.reward_title : "");
      line.appendChild(lab);
      line.appendChild(sbAct("sb-fire", "Fire", b.action === "fire"));
      line.appendChild(sbAct("sb-stop", "Stop", b.action === "stop"));
      var trash = document.createElement("button");
      trash.type = "button";
      trash.className = "icon-btn";
      trash.setAttribute("data-act", "sb-trash");
      trash.setAttribute("aria-label", "Trash");
      trash.innerHTML = icon("trash");
      line.appendChild(trash);
      box.appendChild(line);
    });
    var add = document.createElement("button");
    add.type = "button";
    add.className = "icon-btn";
    add.setAttribute("data-act", "sb-add");
    add.setAttribute("aria-label", "Add Streamer.bot event");
    add.innerHTML = icon("plus");
    box.appendChild(add);
    return box;
  }

  function sbBinding(slotId, bindId) {
    var rows = (byId[slotId] && byId[slotId].streamerbot) || [];
    for (var i = 0; i < rows.length; i++) {
      if (String(rows[i].id) === String(bindId)) return rows[i];
    }
    return null;
  }

  function withCollection(path) {
    if (!activeCol) return path;
    var join = path.indexOf("?") >= 0 ? "&" : "?";
    return path + join + "collection=" + encodeURIComponent(activeCol);
  }

  function sbWrite(path, method, body) {
    return fetch(withCollection(path), {
      method: method,
      headers: body ? { "Content-Type": "application/json" } : {},
      body: body ? JSON.stringify(body) : undefined,
    }).then(function (r) {
      if (!r.ok) return errMsg(r).then(function (m) { fail(m); });
      return load();
    }).catch(function () { fail("Streamer.bot event failed"); });
  }

  var sbBusy = {};

  function sbLineAct(slotId, bindId, act) {
    var key = slotId + "\n" + bindId;
    if (sbBusy[key]) return;
    var path = "/api/slots/" + encodeURIComponent(slotId) + "/sb/" + encodeURIComponent(bindId);
    var p;
    if (act === "sb-trash") {
      sbBusy[key] = true;
      p = sbWrite(path, "DELETE");
    } else {
      var bind = sbBinding(slotId, bindId);
      if (!bind) return;
      sbBusy[key] = true;
      p = sbWrite(path, "PUT", {
        action: act === "sb-fire" ? "fire" : "stop",
        reward_title: bind.reward_title || "",
      });
    }
    p.then(function () { delete sbBusy[key]; });
  }

  function paintLive(rows) {
    rows.forEach(function (s) {
      var row = list.querySelector('[data-id="' + s.id + '"]');
      if (!row) return;
      row.classList.toggle("on", !!s.visible);
      var live = row.querySelector(".live");
      if (live) live.setAttribute("title", s.visible ? "live" : "idle");
    });
  }

  function render(rows) {
    empty.hidden = rows.length > 0;
    list.innerHTML = "";
    rows.forEach(function (s) {
      var row = document.createElement("div");
      var on = isOn(s);
      row.className = "row" + (on ? "" : " off") + (s.visible ? " on" : "");
      row.dataset.id = s.id;
      row.innerHTML =
        '<span class="kind" title="' + (s.media_kind || "text") + '">' + icon(kindIcon(s)) + "</span>" +
        '<span class="live" title="' + (s.visible ? "live" : "idle") + '">LIVE</span>' +
        '<span class="who"><span class="label"></span><span class="id"></span></span>' +
        '<span class="acts">' +
        '<button type="button" class="btn-fire" data-act="fire">' + icon("player-play") + " Fire</button>" +
        '<button type="button" data-act="update">' + icon("pencil") + " Update</button>" +
        '<button type="button" data-act="stop">' + icon("player-stop") + " Stop</button>" +
        '<button type="button" class="icon-btn" data-act="copy-fire" title="Copy fire URL" aria-label="Copy fire URL">' + icon("link-f") + "</button>" +
        '<button type="button" class="icon-btn" data-act="copy-update" title="Copy update URL" aria-label="Copy update URL">' + icon("pencil") + "</button>" +
        '<button type="button" class="icon-btn" data-act="copy-stop" title="Copy stop URL" aria-label="Copy stop URL">' + icon("link-s") + "</button>" +
        "</span>";
      row.querySelector(".label").textContent = s.label || s.id;
      row.querySelector(".id").textContent = s.id;
      if (!on) row.title = "Disabled — fire is 404 until the composer eye is on";
      row.appendChild(sbLines(s));
      list.appendChild(row);
    });
  }

  var loadGen = 0;

  function pageToken() {
    return new URLSearchParams(location.search).get("token") || "";
  }

  function withToken(path) {
    var t = pageToken();
    if (!t) return path;
    return path + (path.indexOf("?") >= 0 ? "&" : "?") + "token=" + encodeURIComponent(t);
  }

  function load() {
    var gen = ++loadGen;
    return fetch(withToken("/api/state?scope=fireable")).then(function (r) {
      if (!r.ok) throw new Error("down");
      return r.json();
    }).then(function (s) {
      if (gen !== loadGen) return;
      downBanner.hidden = true;
      stopAll = s.stop_all || "";
      var nextCol = (s.collection && s.collection.id) || "";
      // The picker was opened on the set that was on screen. A switch would
      // attach the click to the other set's slot when the ids match.
      if (activeCol && nextCol !== activeCol) closeSBEvent();
      activeCol = nextCol;
      if (window.heshPaintCollection) window.heshPaintCollection(s);
      if (window.heshPaintObs) window.heshPaintObs(s);
      var rows = topSlots(s.slots);
      byId = {};
      rows.forEach(function (row) { byId[row.id] = row; });
      paintSBSlots(rows);
      if (s.streamerbot && s.streamerbot.platforms) sbPlatforms = s.streamerbot.platforms;
      var key = ((s.collection && s.collection.id) || "") + "\n" + JSON.stringify(sbPlatforms) + "\n" + layoutKey(rows);
      if (key !== lastKey) {
        lastKey = key;
        render(rows);
      } else {
        paintLive(rows);
      }
      paintLast(s.events);
    }).catch(function () {
      if (gen !== loadGen) return;
      downBanner.hidden = false;
    });
  }

  function buttonFrom(e) {
    var path = e.composedPath ? e.composedPath() : [];
    for (var i = 0; i < path.length; i++) {
      if (path[i] && path[i].tagName === "BUTTON") return path[i];
    }
    return e.target && e.target.closest ? e.target.closest("button") : null;
  }

  function varsText(detail) {
    var vars = {};
    try { vars = JSON.parse(detail || "{}"); } catch (e) { return ""; }
    if (!vars || typeof vars !== "object" || Array.isArray(vars)) return "";
    return Object.keys(vars).sort().map(function (k) { return k + "=" + vars[k]; }).join(" ");
  }

  function fireWhen(ts) {
    var d = new Date(ts);
    if (isNaN(d.getTime())) return ts || "";
    return d.toLocaleString();
  }

  function paintLast(events) {
    var rows = (events || []).filter(function (e) {
      return e && e.result === "ok" && (e.action === "show" || e.action === "update");
    });
    var key = rows.map(function (e) {
      var slot = byId[e.slot_id];
      return [e.id, e.action, e.slot_id, (slot && slot.label) || "", slot ? "1" : "0", e.detail].join("\t");
    }).join("\n");
    if (key === lastFireKey) return;
    lastFireKey = key;
    lastFire.innerHTML = "";
    if (!rows.length) return;
    var h = document.createElement("h2");
    h.textContent = "Last fire";
    lastFire.appendChild(h);
    rows.forEach(function (ev) {
      var row = document.createElement("div");
      row.className = "fire-row";
      row.dataset.slot = ev.slot_id || "";
      row.dataset.action = ev.action || "";
      row.dataset.detail = ev.detail || "";
      var slot = byId[ev.slot_id];
      var name = document.createElement("span");
      name.textContent = (slot && (slot.label || slot.id)) || ev.slot_id || "";
      var when = document.createElement("span");
      when.textContent = fireWhen(ev.ts);
      var vars = document.createElement("span");
      vars.className = "fire-vars";
      vars.textContent = varsText(ev.detail);
      row.appendChild(when);
      row.appendChild(name);
      row.appendChild(vars);
      if (slot) {
        var btn = document.createElement("button");
        btn.type = "button";
        btn.textContent = "Fire again";
        btn.setAttribute("data-act", "again");
        row.appendChild(btn);
      }
      lastFire.appendChild(row);
    });
  }

  function fireAgain(row) {
    var id = row.dataset.slot;
    if (!id || !byId[id]) return;
    var vars = {};
    try { vars = JSON.parse(row.dataset.detail || "{}"); } catch (e) { vars = {}; }
    if (!vars || typeof vars !== "object" || Array.isArray(vars)) vars = {};
    var q = new URLSearchParams();
    Object.keys(vars).sort().forEach(function (k) {
      if (vars[k] != null && vars[k] !== "") q.set(k, String(vars[k]));
    });
    var tok = "";
    try { tok = new URL(stopAll, location.origin).searchParams.get("token") || ""; } catch (e) {}
    if (tok) q.set("token", tok);
    var path = "/api/popup/" + encodeURIComponent(id);
    if (row.dataset.action === "update") path += "/update";
    var search = q.toString();
    fetch(path + (search ? "?" + search : ""), { method: "POST" }).then(function (r) {
      if (!r.ok) return errMsg(r).then(fail);
      setStatus("Fired " + id);
      return load();
    }).catch(function () { fail("Fire failed"); });
  }

  lastFire.addEventListener("click", function (e) {
    var btn = buttonFrom(e);
    if (!btn || btn.getAttribute("data-act") !== "again") return;
    var row = btn.closest(".fire-row");
    if (!row) return;
    fireAgain(row);
  });

  list.addEventListener("click", function (e) {
    var btn = buttonFrom(e);
    if (!btn || !list.contains(btn)) return;
    var row = btn.closest(".row");
    if (!row) return;
    var id = row.dataset.id;
    var act = btn.getAttribute("data-act");
    if (act === "sb-add") { openSBEvent(id); return; }
    if (act === "sb-trash" || act === "sb-fire" || act === "sb-stop") {
      var line = btn.closest(".sb-line");
      if (!line) return;
      sbLineAct(id, line.dataset.bind, act);
      return;
    }
    if (act === "fire") {
      var fire = linksOf(id);
      if (!fire || !fire.fire) { fail("Fire failed"); return; }
      window.heshPopupPost(fire.fire).then(function (r) {
        if (!r.ok) return errMsg(r).then(fail);
        setStatus("Fired " + id);
        return load();
      }).catch(function () { fail("Fire failed"); });
      return;
    }
    if (act === "update") {
      var upd = linksOf(id);
      if (!upd || !upd.update) { fail("Update failed"); return; }
      window.heshPopupPost(upd.update).then(function (r) {
        if (!r.ok) return errMsg(r).then(fail);
        setStatus("Updated " + id);
        return load();
      }).catch(function () { fail("Update failed"); });
      return;
    }
    if (act === "stop") {
      var stop = linksOf(id);
      if (!stop || !stop.stop) { fail("Stop failed"); return; }
      window.heshPopupPost(stop.stop).then(function (r) {
        if (!r.ok) return errMsg(r).then(fail);
        setStatus("Stopped " + id);
        return load();
      }).catch(function () { fail("Stop failed"); });
      return;
    }
    if (act === "copy-fire" || act === "copy-update" || act === "copy-stop") {
      var copied = linksOf(id);
      var key = act === "copy-fire" ? "copy_fire" : act === "copy-update" ? "copy_update" : "copy_stop";
      var label = act === "copy-fire" ? "Copied fire URL" : act === "copy-update" ? "Copied update URL" : "Copied stop URL";
      var abs = copied && window.heshPopupAbs(copied[key]);
      if (!abs) { fail("Copy failed"); return; }
      copyText(abs).then(function () { setStatus(label); }).catch(function () { fail("Copy failed"); });
    }
  });

  var sbOverlay = document.getElementById("sb-overlay");
  var sbSlot = document.getElementById("sb-slot");
  var sbKindSlot = document.getElementById("sb-kind-slot");
  var sbRows = [];

  function paintSBSlots(rows) {
    sbRows = rows || [];
    var keep = sbSlot.value;
    sbSlot.innerHTML = "";
    sbRows.forEach(function (s) {
      var o = document.createElement("option");
      o.value = s.id;
      o.textContent = (s.label || s.id) + " (" + s.id + ")";
      sbSlot.appendChild(o);
    });
    if (keep && sbRows.some(function (s) { return s.id === keep; })) sbSlot.value = keep;
    var empty = sbRows.length === 0;
    sbKindSlot.disabled = empty;
    sbSlot.disabled = empty || document.querySelector('input[name="sb-kind"]:checked').value !== "slot";
    if (empty && document.querySelector('input[name="sb-kind"]:checked').value === "slot") {
      document.querySelector('input[name="sb-kind"][value="pack"]').checked = true;
    }
  }

  function sbKind() {
    var el = document.querySelector('input[name="sb-kind"]:checked');
    return el ? el.value : "pack";
  }

  function sbPick() {
    var kind = sbKind();
    if (kind !== "slot") return { kind: "pack" };
    if (!sbSlot.value) {
      fail("No fireable slots");
      return null;
    }
    return { kind: "slot", id: sbSlot.value };
  }

  function openSB() {
    paintSBSlots(sbRows);
    sbOverlay.hidden = false;
  }

  function closeSB() {
    sbOverlay.hidden = true;
  }

  document.querySelectorAll('input[name="sb-kind"]').forEach(function (el) {
    el.addEventListener("change", function () {
      sbSlot.disabled = sbKind() !== "slot" || sbRows.length === 0;
    });
  });
  document.getElementById("empty-composer").addEventListener("click", function () {
    fetch("/api/view/open", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ surface: "composer" }),
    }).catch(function () {});
  });
  document.getElementById("btn-sb").addEventListener("click", openSB);
  document.getElementById("sb-close").addEventListener("click", closeSB);
  sbOverlay.addEventListener("click", function (e) {
    if (e.target === sbOverlay) closeSB();
  });
  document.addEventListener("keydown", function (e) {
    if (e.key !== "Escape") return;
    if (sbEventOverlay && !sbEventOverlay.hidden) { closeSBEvent(); return; }
    if (!sbOverlay.hidden) closeSB();
  });
  document.getElementById("sb-copy").addEventListener("click", function () {
    var pick = sbPick();
    if (!pick) return;
    if (window.heshCopySBImport) window.heshCopySBImport(pick.kind, pick.id);
  });
  document.getElementById("sb-save").addEventListener("click", function () {
    var pick = sbPick();
    if (!pick) return;
    if (window.heshSaveSBImport) window.heshSaveSBImport(pick.kind, pick.id);
  });
  document.getElementById("btn-fire-all").addEventListener("click", function () {
    var ids = [];
    list.querySelectorAll(".row:not(.off)").forEach(function (row) {
      ids.push(row.dataset.id);
    });
    if (!ids.length) { fail("Nothing to fire"); return; }
    window.heshAsk({
      title: "Fire all",
      message: "Fire all? Every slot that is on will show.",
      ok: "Fire all",
    }).then(function (yes) {
      if (!yes) return;
      Promise.all(ids.map(function (id) {
        var links = linksOf(id);
        if (!links || !links.fire) return Promise.reject(new Error("links"));
        return window.heshPopupPost(links.fire);
      })).then(function () {
        setStatus("Fired all");
        return load();
      }).catch(function () { fail("Fire all failed"); });
    });
  });

  document.getElementById("btn-stop-all").addEventListener("click", function () {
    if (!stopAll) { fail("Stop all failed"); return; }
    window.heshPopupPost(stopAll).then(function (r) {
      if (!r.ok) return errMsg(r).then(fail);
      setStatus("Stopped all");
      return load();
    }).catch(function () { fail("Stop all failed"); });
  });

  var sbEventSlot = "";
  var sbEventBody = null;
  var sbEventOverlay = document.createElement("div");
  sbEventOverlay.id = "sb-pick";
  sbEventOverlay.className = "blur-overlay";
  sbEventOverlay.hidden = true;
  sbEventOverlay.innerHTML =
    '<div id="sb-pick-panel" role="dialog" aria-modal="true" aria-labelledby="sb-pick-title">' +
    '<div class="settings-head"><span id="sb-pick-title">Add Streamer.bot event</span>' +
    '<button type="button" id="sb-pick-x" aria-label="Close">' + icon("x") + "</button></div>" +
    '<div class="sb-body"><label>Find <input id="sb-find" type="text" autocomplete="off" spellcheck="false" /></label>' +
    '<div id="sb-pick-list"></div></div></div>';
  document.body.appendChild(sbEventOverlay);

  function sbHit(label, q) {
    return !q || String(label || "").toLowerCase().indexOf(q) >= 0;
  }

  function sbEventButton(item) {
    var btn = document.createElement("button");
    btn.type = "button";
    btn.textContent = item.label || (item.source + " · " + item.type);
    btn.addEventListener("click", function () { addSBEvent(item); });
    return btn;
  }

  function paintSBEvents() {
    var listEl = document.getElementById("sb-pick-list");
    var find = document.getElementById("sb-find");
    if (!listEl || !sbEventBody) return;
    var q = find ? find.value.trim().toLowerCase() : "";
    listEl.innerHTML = "";
    var onSlot = (sbEventBody.on_slot || []).filter(function (item) { return sbHit(item.label, q); });
    if (onSlot.length) {
      var head = document.createElement("p");
      head.className = "settings-hint";
      head.textContent = "On a slot";
      listEl.appendChild(head);
      onSlot.forEach(function (item) { listEl.appendChild(sbEventButton(item)); });
    }
    (sbEventBody.groups || []).forEach(function (g) {
      var alerts = (g.alerts || []).filter(function (item) { return sbHit(item.label, q); });
      var more = (g.more || []).filter(function (item) { return sbHit(item.label, q); });
      if (!alerts.length && !more.length) return;
      var title = document.createElement("p");
      title.className = "settings-hint";
      title.textContent = g.label || "";
      listEl.appendChild(title);
      alerts.forEach(function (item) { listEl.appendChild(sbEventButton(item)); });
      if (!more.length) return;
      var box = document.createElement("details");
      var sum = document.createElement("summary");
      sum.textContent = "More";
      if (q) box.open = true;
      box.appendChild(sum);
      more.forEach(function (item) { box.appendChild(sbEventButton(item)); });
      listEl.appendChild(box);
    });
  }

  function postSBEvent(item, title) {
    if (sbEventOverlay.hidden) return;
    closeSBEvent();
    sbWrite("/api/slots/" + encodeURIComponent(sbEventSlot) + "/sb", "POST", {
      source: item.source,
      type: item.type,
      action: "fire",
      reward_title: title || "",
    });
  }

  function addSBEvent(item) {
    if (!item.reward) { postSBEvent(item, ""); return; }
    window.heshAsk({ title: "Reward title", field: true, ok: "Add" }).then(function (v) {
      if (v == null || !String(v).trim()) return;
      postSBEvent(item, String(v).trim());
    });
  }

  var pickGen = 0;

  function closeSBEvent() {
    pickGen++;
    sbEventOverlay.hidden = true;
  }

  function openSBEvent(slotId) {
    var gen = ++pickGen;
    sbEventSlot = slotId;
    fetch("/api/streamerbot/events").then(function (r) {
      if (!r.ok) throw new Error("events");
      return r.json();
    }).then(function (body) {
      if (gen !== pickGen) return;
      sbEventBody = body;
      var find = document.getElementById("sb-find");
      if (find) find.value = "";
      paintSBEvents();
      sbEventOverlay.hidden = false;
      if (find) find.focus();
    }).catch(function () {
      if (gen !== pickGen) return;
      fail("Streamer.bot events failed");
    });
  }

  document.getElementById("sb-pick-x").addEventListener("click", closeSBEvent);
  sbEventOverlay.addEventListener("click", function (e) { if (e.target === sbEventOverlay) closeSBEvent(); });
  document.getElementById("sb-find").addEventListener("input", paintSBEvents);

  fetch("/api/settings").then(function (r) {
    if (!r.ok) return;
    return r.json().then(function (kv) {
      if (window.heshFillSettings) window.heshFillSettings(kv);
    });
  }).catch(function () {
    // LAN dock cannot read settings. Fire still works with the page token.
  }).then(function () {
    return load();
  }).then(function () {
    setInterval(load, 2000);
  }).catch(function () {
    downBanner.hidden = false;
  });
})();
