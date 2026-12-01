/* Trace runner. start(panel) / stop(panel). Reads --primary and --accent. */
(function (global) {
  var THEME_ID = "trace";
  var CANVAS_CLASS = "trace-pixi";
  var HEADS = 6;
  var GLOW = 20;
  var STEPS = 32;
  var runners = new WeakMap();

  function panelSize(panelEl) {
    var box = panelEl.getBoundingClientRect();
    return {
      w: Math.max(1, Math.round(box.width || panelEl.clientWidth || 1)),
      h: Math.max(1, Math.round(box.height || panelEl.clientHeight || 1))
    };
  }

  function parseColor(raw) {
    var s = (raw || "").trim();
    var hex = s.match(/^#([0-9a-f]{3}|[0-9a-f]{6})$/i);
    if (hex) {
      var h = hex[1];
      if (h.length === 3) h = h[0] + h[0] + h[1] + h[1] + h[2] + h[2];
      return parseInt(h, 16);
    }
    var rgb = s.match(/^rgba?\(\s*([\d.]+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)/i);
    if (!rgb) return null;
    return ((rgb[1] | 0) << 16) | ((rgb[2] | 0) << 8) | (rgb[3] | 0);
  }

  function cssColor(panelEl, name, fallback) {
    var popup = panelEl.closest ? panelEl.closest(".popup") : null;
    var raw = popup ? getComputedStyle(popup).getPropertyValue(name) : "";
    var n = parseColor(raw);
    return n == null ? fallback : n;
  }

  function glowTexture(PIXI) {
    var c = document.createElement("canvas");
    c.width = GLOW;
    c.height = GLOW;
    var ctx = c.getContext("2d");
    var g = ctx.createRadialGradient(GLOW / 2, GLOW / 2, 0, GLOW / 2, GLOW / 2, GLOW / 2);
    g.addColorStop(0, "rgba(255,255,255,1)");
    g.addColorStop(0.4, "rgba(255,255,255,0.55)");
    g.addColorStop(1, "rgba(255,255,255,0)");
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, GLOW, GLOW);
    return PIXI.Texture.from(c);
  }

  function pointAt(dist, inset, iw, ih) {
    var p = 2 * (iw + ih);
    var d = ((dist % p) + p) % p;
    if (d <= iw) return { x: inset + d, y: inset };
    d -= iw;
    if (d <= ih) return { x: inset + iw, y: inset + d };
    d -= ih;
    if (d <= iw) return { x: inset + iw - d, y: inset + ih };
    d -= iw;
    return { x: inset, y: inset + ih - d };
  }

  function build(PIXI, app) {
    var tex = glowTexture(PIXI);
    var g = new PIXI.Graphics();
    app.stage.addChild(g);
    var heads = [];
    for (var i = 0; i < HEADS; i++) {
      var s = new PIXI.Sprite(tex);
      s.anchor.set(0.5);
      s.blendMode = "add";
      app.stage.addChild(s);
      heads.push(s);
    }
    return { g: g, heads: heads, textures: [tex] };
  }

  function draw(panelEl, fx, w, h, dist, phase) {
    var primary = cssColor(panelEl, "--primary", 0xf0a35e);
    var accent = cssColor(panelEl, "--accent", 0xfff4e0);
    var inset = Math.max(4, Math.min(w, h) * 0.06);
    var iw = Math.max(1, w - inset * 2);
    var ih = Math.max(1, h - inset * 2);
    var g = fx.g;
    g.clear();
    if (typeof g.roundRect === "function") g.roundRect(inset, inset, iw, ih, 8);
    else g.rect(inset, inset, iw, ih);
    g.stroke({ width: 1, color: primary, alpha: 0.55 });

    var amp = Math.max(2, h * 0.055);
    var y0 = h - inset - amp - 2;
    var i;
    g.moveTo(inset, y0);
    for (i = 1; i <= STEPS; i++) {
      var x = inset + (iw * i) / STEPS;
      var y = y0
        + Math.sin(phase + x * 0.045) * amp
        + Math.sin(phase * 1.7 + x * 0.02) * amp * 0.45;
      g.lineTo(x, y);
    }
    g.stroke({ width: 1.5, color: primary, alpha: 0.8, cap: "round", join: "round" });

    var gap = Math.max(6, Math.min(iw, ih) * 0.04);
    for (i = 0; i < fx.heads.length; i++) {
      var pt = pointAt(dist - i * gap, inset, iw, ih);
      var s = fx.heads[i];
      s.x = pt.x;
      s.y = pt.y;
      s.tint = accent;
      s.alpha = 0.95 - i * 0.14;
      s.scale.set(i === 0 ? 0.85 : 0.55);
    }
  }

  function destroyTextures(list) {
    if (!list) return;
    for (var i = 0; i < list.length; i++) {
      try {
        list[i].destroy(true);
      } catch (err) {
        /* texture teardown is best-effort */
      }
    }
  }

  async function boot(panelEl, run, PIXI) {
    var app = new PIXI.Application();
    var size = panelSize(panelEl);
    await app.init({
      width: size.w,
      height: size.h,
      backgroundAlpha: 0,
      antialias: true,
      autoDensity: true,
      resolution: Math.min(global.devicePixelRatio || 1, 2),
      preference: "webgl"
    });
    if (run.cancelled) {
      app.destroy(true);
      return;
    }
    run.app = app;
    app.canvas.className = CANVAS_CLASS;
    app.canvas.style.position = "absolute";
    app.canvas.style.inset = "0";
    app.canvas.style.width = "100%";
    app.canvas.style.height = "100%";
    app.canvas.style.pointerEvents = "none";
    panelEl.insertBefore(app.canvas, panelEl.firstChild);

    var fx = build(PIXI, app);
    run.textures = fx.textures;
    run.dist = 0;
    run.phase = 0;
    app.ticker.add(function () {
      if (run.cancelled || !run.app) return;
      var dt = Math.min(0.05, app.ticker.deltaMS / 1000);
      var w = run.app.renderer.width;
      var h = run.app.renderer.height;
      run.dist += dt * Math.max(70, (w + h) * 0.45);
      run.phase += dt * 2.2;
      draw(panelEl, fx, w, h, run.dist, run.phase);
    });
    run.ro = new ResizeObserver(function () {
      if (run.cancelled || !run.app) return;
      var next = panelSize(panelEl);
      run.app.renderer.resize(next.w, next.h);
    });
    run.ro.observe(panelEl);
  }

  function start(panelEl) {
    if (!panelEl) return;
    stop(panelEl);
    var PIXI = global.PIXI;
    if (!PIXI || typeof PIXI.Application !== "function" || typeof PIXI.Graphics !== "function") return;
    var run = { cancelled: false, app: null, ro: null, textures: null, dist: 0, phase: 0 };
    runners.set(panelEl, run);
    boot(panelEl, run, PIXI).catch(function () {
      stop(panelEl);
    });
  }

  function stop(panelEl) {
    if (!panelEl) return;
    var run = runners.get(panelEl);
    if (run) {
      run.cancelled = true;
      if (run.ro) run.ro.disconnect();
      if (run.app) {
        try {
          run.app.destroy(true);
        } catch (err) {
          /* destroy is best-effort so the next theme can start */
        }
      }
      destroyTextures(run.textures);
      runners.delete(panelEl);
    }
    var leftover = panelEl.querySelectorAll("canvas." + CANVAS_CLASS);
    for (var i = 0; i < leftover.length; i++) leftover[i].remove();
  }

  global.SeshThemes = global.SeshThemes || { catalog: [], effects: {} };
  global.SeshThemes.effects[THEME_ID] = { start: start, stop: stop };
})(window);
