(function (w) {
  var FAMILIES = {
    inter: "Inter, sans-serif",
    oswald: "Oswald, sans-serif",
    montserrat: "Montserrat, sans-serif",
    rubik: "Rubik, sans-serif",
    playfair: '"Playfair Display", serif',
    jetbrains: '"JetBrains Mono", monospace',
    outfit: "Outfit, sans-serif",
  };

  function innerBox(el) {
    var cs = getComputedStyle(el);
    return {
      w: el.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight),
      h: el.clientHeight - parseFloat(cs.paddingTop) - parseFloat(cs.paddingBottom),
    };
  }

  // Same text, font size, and box: reuse the size. A resize changes the box and misses.
  function measureKey(t, look, size, boxEl) {
    return [
      size,
      look.font || "",
      look.font_weight || "",
      look.stroke_w != null ? look.stroke_w : "",
      look.shadow_w != null ? look.shadow_w : "",
      look.fit || "",
      boxEl.clientWidth,
      boxEl.clientHeight,
      t.textContent,
    ].join("\n");
  }

  function fontsReady() {
    return !document.fonts || document.fonts.status === "loaded";
  }

  function cachedFs(t, look, size, boxEl) {
    if (!fontsReady() || !t._heshFs) return 0;
    if (t._heshKey !== measureKey(t, look, size, boxEl)) return 0;
    return t._heshFs;
  }

  function storeFs(t, look, size, boxEl, fs) {
    if (!fontsReady()) {
      t._heshKey = "";
      t._heshFs = 0;
      return;
    }
    t._heshKey = measureKey(t, look, size, boxEl);
    t._heshFs = fs;
  }

  function fillHeight(t, boxEl, size, strokeW) {
    t.style.lineHeight = "1.05";
    var fs = size;
    var limit = boxEl.clientHeight - strokeW * 2;
    t.style.fontSize = fs + "px";
    while (fs > 8 && t.scrollHeight > limit + 1) {
      fs--;
      t.style.fontSize = fs + "px";
    }
    return fs;
  }

  function paintThemeColor(el, name, value) {
    if (value) el.style.setProperty(name, value);
    else el.style.removeProperty(name);
  }

  // Theme and wash CSS read these on the popup that carries data-theme or data-wash.
  // Composer calls applyLook on the inner fill, so walk up to that popup.
  function paintThemeColors(host, look) {
    var popup = (host.closest && host.closest(".popup")) || host;
    paintThemeColor(popup, "--primary", look.primary);
    paintThemeColor(popup, "--accent", look.accent);
  }

  // Theme CSS sets text-shadow on .ticker-copy. Slot Shadow w above 0 must win there too.
  function paintTextShadow(t, look) {
    var shw = look.shadow_w != null ? look.shadow_w : 0;
    var nodes = [t];
    var copies = t.querySelectorAll(".ticker-copy");
    for (var i = 0; i < copies.length; i++) nodes.push(copies[i]);
    for (var j = 0; j < nodes.length; j++) {
      if (shw > 0) nodes[j].style.setProperty("text-shadow", "0 0 " + shw + "px " + (look.shadow || "#111111"));
      else nodes[j].style.removeProperty("text-shadow");
    }
  }

  function applyLook(host, look) {
    look = look || {};
    paintThemeColors(host, look);
    var t = host.querySelector(".banner-text");
    if (!t) return;
    var size = look.font_size || 24;
    var weight = look.font_weight || 600;
    var fill = look.fill || "#ffffff";
    var stroke = look.stroke || "#111111";
    var sw = look.stroke_w != null ? look.stroke_w : 3;
    var align = look.align || "center";
    var valign = look.v_align || "middle";
    var fit = look.fit || "shrink";
    var font = look.font || "inter";
    t.style.fontFamily = FAMILIES[font] || FAMILIES.inter;
    t.style.fontWeight = String(weight);
    t.style.fontSize = size + "px";
    t.style.lineHeight = "";
    t.style.color = fill;
    t.style.webkitTextStroke = sw ? sw + "px " + stroke : "0";
    t.style.paintOrder = "stroke fill";
    // Shadow w 0 leaves theme CSS text-shadow. Above 0 wins, offset 0, blur = Shadow w.
    paintTextShadow(t, look);
    t.style.textAlign = align;
    t.style.overflow = "hidden";
    t.style.width = "100%";
    t.style.height = "auto";
    var wrap = host.querySelector(".banner-content");
    if (wrap) {
      wrap.style.justifyContent = align === "left" ? "flex-start" : align === "right" ? "flex-end" : "center";
      wrap.style.alignItems = valign === "top" ? "flex-start" : valign === "bottom" ? "flex-end" : "center";
    }
    var boxEl = wrap || host;
    if (fit === "ellipsis") {
      unwrapTicker(t);
      t.style.whiteSpace = "nowrap";
      t.style.textOverflow = "ellipsis";
      t.style.maxHeight = "100%";
      refitWhenFontsReady(host, look);
      return;
    }
    t.style.textOverflow = "clip";
    t.style.maxHeight = "none";
    if (fit === "ticker") {
      t.style.whiteSpace = "nowrap";
      wrapTicker(t);
      paintTextShadow(t, look);
      var tfs = cachedFs(t, look, size, boxEl);
      if (!tfs) {
        tfs = fillHeight(t, boxEl, size, sw);
        paceTicker(t, innerBox(boxEl), tfs);
        storeFs(t, look, size, boxEl, tfs);
      } else {
        t.style.lineHeight = "1.05";
        t.style.fontSize = tfs + "px";
      }
      refitWhenFontsReady(host, look);
      return;
    }
    unwrapTicker(t);
    t.style.whiteSpace = "normal";
    if (fit !== "shrink") {
      refitWhenFontsReady(host, look);
      return;
    }
    var fs = cachedFs(t, look, size, boxEl);
    if (fs) {
      t.style.lineHeight = "1.05";
      t.style.fontSize = fs + "px";
      refitWhenFontsReady(host, look);
      return;
    }
    fs = fillHeight(t, boxEl, size, sw);
    while (fs > 8 && (t.scrollHeight > boxEl.clientHeight + 1 || t.scrollWidth > boxEl.clientWidth + 1)) {
      fs--;
      t.style.fontSize = fs + "px";
    }
    storeFs(t, look, size, boxEl, fs);
    refitWhenFontsReady(host, look);
  }

  function refitWhenFontsReady(host, look) {
    if (document.fonts && document.fonts.status !== "loaded") {
      document.fonts.ready.then(function () { applyLook(host, look); });
    }
  }

  function unwrapTicker(t) {
    var track = t.querySelector(":scope > .ticker-track");
    if (!track) return;
    var copy = track.querySelector(".ticker-copy");
    t.innerHTML = copy ? copy.innerHTML : "";
  }

  function wrapTicker(t) {
    if (t.querySelector(":scope > .ticker-track")) return;
    var html = t.innerHTML;
    t.innerHTML = "";
    var track = document.createElement("div");
    track.className = "ticker-track";
    track.innerHTML = '<span class="ticker-copy">' + html + '</span><span class="ticker-copy" aria-hidden="true">' + html + "</span>";
    t.appendChild(track);
  }

  function paceTicker(t, box, fs) {
    var track = t.querySelector(":scope > .ticker-track");
    if (!track) return;
    var copy = track.querySelector(".ticker-copy");
    if (!copy) return;
    var gap = parseFloat(getComputedStyle(copy).paddingRight) || 0;
    var textW = copy.offsetWidth - gap;
    if (textW <= box.w + 1) {
      track.classList.add("ticker-static");
      return;
    }
    track.classList.remove("ticker-static");
    var pxPerSec = Math.max(80, fs * 3);
    var ms = Math.max(1000, Math.round(copy.offsetWidth / pxPerSec * 1000));
    track.style.setProperty("--ticker-ms", ms + "ms");
  }

  w.applyLook = applyLook;
  w.lookFamilies = FAMILIES;
})(window);
