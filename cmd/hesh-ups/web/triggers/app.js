(function () {
  window.heshStatus = setStatus;
  var statusTimer = 0;
  var stopAll = "";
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
    if (s.media_kind === "gif") return "gif";
    if (s.media_kind === "video") return "movie";
    if (s.media_kind === "audio") return "volume";
    if (s.media_kind === "confetti") return "confetti";
    if (s.media_kind === "emote") return "mood-smile";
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

  function layoutKey(rows) {
    return rows.map(function (s) {
      return [s.id, s.label || "", s.media_kind || "", isOn(s) ? "1" : "0"].join("\t");
    }).join("\n");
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
      list.appendChild(row);
    });
  }

  function load() {
    return fetch("/api/state?scope=fireable").then(function (r) {
      if (!r.ok) throw new Error("down");
      downBanner.hidden = true;
      return r.json();
    }).then(function (s) {
      stopAll = s.stop_all || "";
      if (window.heshPaintCollection) window.heshPaintCollection(s);
      if (window.heshPaintObs) window.heshPaintObs(s);
      var rows = topSlots(s.slots);
      byId = {};
      rows.forEach(function (row) { byId[row.id] = row; });
      paintSBSlots(rows);
      var key = ((s.collection && s.collection.id) || "") + "\n" + layoutKey(rows);
      if (key !== lastKey) {
        lastKey = key;
        render(rows);
      } else {
        paintLive(rows);
      }
      paintLast(s.events);
    }).catch(function () {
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
    if (e.key === "Escape" && !sbOverlay.hidden) closeSB();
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

  fetch("/api/settings").then(function (r) { return r.json(); }).then(function (kv) {
    if (window.heshFillSettings) window.heshFillSettings(kv);
    return load();
  }).then(function () {
    setInterval(load, 2000);
  }).catch(function () {
    downBanner.hidden = false;
  });
})();
