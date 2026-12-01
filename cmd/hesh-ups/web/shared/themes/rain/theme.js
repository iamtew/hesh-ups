/* Rain streaks. start(panel) / stop(panel). Reads --primary and --accent. */
(function (global) {
  var THEME_ID = "rain";
  var CANVAS_CLASS = "rain-pixi";
  var STREAKS = 16;
  var TEX_W = 4;
  var TEX_H = 28;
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

  function streakTexture(PIXI) {
    var c = document.createElement("canvas");
    c.width = TEX_W;
    c.height = TEX_H;
    var ctx = c.getContext("2d");
    var g = ctx.createLinearGradient(0, 0, 0, TEX_H);
    g.addColorStop(0, "rgba(255,255,255,0)");
    g.addColorStop(0.35, "rgba(255,255,255,0.35)");
    g.addColorStop(1, "rgba(255,255,255,1)");
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, TEX_W, TEX_H);
    return PIXI.Texture.from(c);
  }

  function resetStreak(e, w, h, scatter) {
    e.s.x = Math.random() * w;
    e.s.y = scatter ? Math.random() * h : -8 - Math.random() * h * 0.3;
    e.vy = 70 + Math.random() * 130;
    e.len = 0.45 + Math.random() * 0.7;
    e.base = 0.28 + Math.random() * 0.45;
  }

  function build(PIXI, app, w, h) {
    var tex = streakTexture(PIXI);
    var streaks = [];
    var i;
    for (i = 0; i < STREAKS; i++) {
      var s = new PIXI.Sprite(tex);
      s.anchor.set(0.5, 1);
      s.blendMode = "add";
      app.stage.addChild(s);
      var e = { s: s };
      resetStreak(e, w, h, true);
      streaks.push(e);
    }
    var rings = new PIXI.Graphics();
    app.stage.addChild(rings);
    return { streaks: streaks, rings: rings, splashes: [], textures: [tex] };
  }

  function tick(panelEl, fx, w, h, dt) {
    var primary = cssColor(panelEl, "--primary", 0x9fd6ff);
    var accent = cssColor(panelEl, "--accent", 0xe8f6ff);
    var i;
    for (i = 0; i < fx.streaks.length; i++) {
      var e = fx.streaks[i];
      e.s.y += e.vy * dt;
      e.s.tint = primary;
      e.s.alpha = e.base;
      e.s.scale.set(1, e.len * Math.max(0.6, h / 80));
      if (e.s.y > h + 4) {
        if (fx.splashes.length < 5) {
          fx.splashes.push({ x: e.s.x, age: 0, life: 0.45 });
        }
        resetStreak(e, w, h, false);
      }
    }
    fx.rings.clear();
    for (i = fx.splashes.length - 1; i >= 0; i--) {
      var sp = fx.splashes[i];
      sp.age += dt;
      if (sp.age >= sp.life) {
        fx.splashes.splice(i, 1);
        continue;
      }
      var p = sp.age / sp.life;
      fx.rings.circle(sp.x, h * 0.9, 3 + p * Math.max(10, h * 0.22));
      fx.rings.stroke({ width: 1.5, color: accent, alpha: (1 - p) * 0.75 });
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

    var fx = build(PIXI, app, size.w, size.h);
    run.textures = fx.textures;
    app.ticker.add(function () {
      if (run.cancelled || !run.app) return;
      var dt = Math.min(0.05, app.ticker.deltaMS / 1000);
      tick(panelEl, fx, run.app.renderer.width, run.app.renderer.height, dt);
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
