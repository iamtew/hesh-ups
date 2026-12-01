/* Aurora ribbons. start(panel) / stop(panel). Reads --primary and --accent. */
(function (global) {
  var THEME_ID = "aurora";
  var CANVAS_CLASS = "aurora-pixi";
  var TEX_W = 256;
  var TEX_H = 64;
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

  function ribbonTexture(PIXI) {
    var c = document.createElement("canvas");
    c.width = TEX_W;
    c.height = TEX_H;
    var ctx = c.getContext("2d");
    var across = ctx.createLinearGradient(0, 0, TEX_W, 0);
    across.addColorStop(0, "rgba(255,255,255,0)");
    across.addColorStop(0.18, "rgba(255,255,255,0.45)");
    across.addColorStop(0.5, "rgba(255,255,255,1)");
    across.addColorStop(0.82, "rgba(255,255,255,0.45)");
    across.addColorStop(1, "rgba(255,255,255,0)");
    ctx.fillStyle = across;
    ctx.fillRect(0, 0, TEX_W, TEX_H);
    ctx.globalCompositeOperation = "destination-in";
    var down = ctx.createLinearGradient(0, 0, 0, TEX_H);
    down.addColorStop(0, "rgba(0,0,0,0)");
    down.addColorStop(0.5, "rgba(0,0,0,1)");
    down.addColorStop(1, "rgba(0,0,0,0)");
    ctx.fillStyle = down;
    ctx.fillRect(0, 0, TEX_W, TEX_H);
    return PIXI.Texture.from(c);
  }

  function build(PIXI, app, w) {
    var tex = ribbonTexture(PIXI);
    var specs = [
      { ny: 0.34, speed: 0.16, sy: 0.5, which: "primary", phase: 0.2, x: 0.15 },
      { ny: 0.52, speed: -0.11, sy: 0.72, which: "accent", phase: 1.5, x: 0.55 },
      { ny: 0.7, speed: 0.2, sy: 0.42, which: "primary", phase: 2.8, x: 0.8 }
    ];
    var ribbons = [];
    for (var i = 0; i < specs.length; i++) {
      var s = new PIXI.Sprite(tex);
      s.anchor.set(0.5);
      s.blendMode = "add";
      app.stage.addChild(s);
      ribbons.push({ s: s, spec: specs[i], x: w * specs[i].x });
    }
    return { ribbons: ribbons, textures: [tex] };
  }

  function layout(fx, w, h) {
    for (var i = 0; i < fx.ribbons.length; i++) {
      var r = fx.ribbons[i];
      r.s.scale.set((w * 0.9) / TEX_W, Math.max(8, h * r.spec.sy) / TEX_H);
    }
  }

  function tick(panelEl, fx, w, h, now, dt) {
    var t = now * 0.001;
    var primary = cssColor(panelEl, "--primary", 0x3dffb0);
    var accent = cssColor(panelEl, "--accent", 0x7aa2ff);
    for (var i = 0; i < fx.ribbons.length; i++) {
      var r = fx.ribbons[i];
      var span = w * 0.9;
      r.x += r.spec.speed * w * dt;
      if (r.x > w + span * 0.5) r.x = -span * 0.5;
      if (r.x < -span * 0.5) r.x = w + span * 0.5;
      r.s.x = r.x;
      r.s.y = h * r.spec.ny + Math.sin(t * 0.7 + r.spec.phase) * h * 0.06;
      r.s.rotation = Math.sin(t * 0.4 + r.spec.phase) * 0.08;
      r.s.tint = r.spec.which === "accent" ? accent : primary;
      r.s.alpha = 0.38 + 0.22 * (0.5 + 0.5 * Math.sin(t * 0.9 + r.spec.phase));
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

    var fx = build(PIXI, app, size.w);
    run.textures = fx.textures;
    layout(fx, size.w, size.h);
    app.ticker.add(function () {
      if (run.cancelled || !run.app) return;
      var now = performance.now();
      var dt = Math.min(0.05, app.ticker.deltaMS / 1000);
      tick(panelEl, fx, run.app.renderer.width, run.app.renderer.height, now, dt);
    });
    run.ro = new ResizeObserver(function () {
      if (run.cancelled || !run.app) return;
      var next = panelSize(panelEl);
      run.app.renderer.resize(next.w, next.h);
      layout(fx, next.w, next.h);
    });
    run.ro.observe(panelEl);
  }

  function start(panelEl) {
    if (!panelEl) return;
    stop(panelEl);
    var PIXI = global.PIXI;
    if (!PIXI || typeof PIXI.Application !== "function") return;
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
