/* Orbit rings. start(panel) / stop(panel). Reads --primary and --accent. */
(function (global) {
  var THEME_ID = "orbit";
  var CANVAS_CLASS = "orbit-pixi";
  var DOT = 16;
  var PATHS = [
    { count: 8, rx: 0.38, ry: 0.32, speed: 0.32, alpha: 0.32 },
    { count: 5, rx: 0.22, ry: 0.18, speed: -0.5, alpha: 0.5 }
  ];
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

  function dotTexture(PIXI) {
    var c = document.createElement("canvas");
    c.width = DOT;
    c.height = DOT;
    var ctx = c.getContext("2d");
    var g = ctx.createRadialGradient(DOT / 2, DOT / 2, 0, DOT / 2, DOT / 2, DOT / 2);
    g.addColorStop(0, "rgba(255,255,255,1)");
    g.addColorStop(0.45, "rgba(255,255,255,0.7)");
    g.addColorStop(1, "rgba(255,255,255,0)");
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, DOT, DOT);
    return PIXI.Texture.from(c);
  }

  function build(PIXI, app) {
    var tex = dotTexture(PIXI);
    var rings = new PIXI.Graphics();
    app.stage.addChild(rings);
    var dots = [];
    var p, i;
    for (p = 0; p < PATHS.length; p++) {
      for (i = 0; i < PATHS[p].count; i++) {
        var s = new PIXI.Sprite(tex);
        s.anchor.set(0.5);
        s.blendMode = "add";
        app.stage.addChild(s);
        dots.push({ s: s, path: p, i: i });
      }
    }
    return { rings: rings, dots: dots, textures: [tex] };
  }

  function tick(panelEl, fx, w, h, now) {
    var t = now * 0.001;
    var primary = cssColor(panelEl, "--primary", 0xc4b5fd);
    var accent = cssColor(panelEl, "--accent", 0xf5f3ff);
    var p, i;
    fx.rings.clear();
    for (p = 0; p < PATHS.length; p++) {
      var path = PATHS[p];
      fx.rings.ellipse(w / 2, h / 2, w * path.rx, Math.max(4, h * path.ry));
      fx.rings.stroke({ width: 1, color: primary, alpha: path.alpha });
    }
    for (i = 0; i < fx.dots.length; i++) {
      var d = fx.dots[i];
      var spec = PATHS[d.path];
      var a = t * spec.speed + (d.i / spec.count) * Math.PI * 2;
      d.s.x = w / 2 + Math.cos(a) * w * spec.rx;
      d.s.y = h / 2 + Math.sin(a) * h * spec.ry;
      d.s.tint = accent;
      d.s.alpha = 0.55 + 0.35 * (0.5 + 0.5 * Math.sin(t * 2 + d.i));
      d.s.scale.set(d.path === 0 ? 0.55 : 0.4);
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
    app.ticker.add(function () {
      if (run.cancelled || !run.app) return;
      tick(panelEl, fx, run.app.renderer.width, run.app.renderer.height, performance.now());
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
    var run = { cancelled: false, app: null, ro: null, textures: null };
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
