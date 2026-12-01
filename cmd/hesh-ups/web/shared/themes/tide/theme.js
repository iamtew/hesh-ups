/* Tide waterline. start(panel) / stop(panel). Reads --primary and --accent. */
(function (global) {
  var THEME_ID = "tide";
  var CANVAS_CLASS = "tide-pixi";
  var STEPS = 28;
  var FOAM = 6;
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

  function waveY(x, w, h, phase) {
    var base = h * 0.58;
    var amp = Math.max(4, h * 0.12);
    var u = x / Math.max(1, w);
    return base
      + Math.sin(phase + u * Math.PI * 2.2) * amp
      + Math.sin(phase * 0.65 + u * Math.PI * 4.1) * amp * 0.35;
  }

  function draw(g, w, h, phase, primary, accent) {
    var pts = [];
    var i;
    for (i = 0; i <= STEPS; i++) {
      var x = (w * i) / STEPS;
      pts.push(x, waveY(x, w, h, phase));
    }
    g.clear();
    g.moveTo(0, h);
    g.lineTo(pts[0], pts[1]);
    for (i = 2; i < pts.length; i += 2) g.lineTo(pts[i], pts[i + 1]);
    g.lineTo(w, h);
    g.closePath();
    g.fill({ color: primary, alpha: 0.72 });

    g.moveTo(pts[0], pts[1]);
    for (i = 2; i < pts.length; i += 2) g.lineTo(pts[i], pts[i + 1]);
    g.stroke({
      width: Math.max(2, h * 0.03),
      color: accent,
      alpha: 0.95,
      cap: "round",
      join: "round"
    });

    for (i = 0; i < FOAM; i++) {
      var fx = ((i / FOAM) * w + phase * 28) % w;
      g.circle(fx, waveY(fx, w, h, phase) - h * 0.02, 1.5 + (i % 3));
    }
    g.fill({ color: accent, alpha: 0.8 });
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

    var g = new PIXI.Graphics();
    app.stage.addChild(g);
    run.phase = 0;
    app.ticker.add(function () {
      if (run.cancelled || !run.app) return;
      var dt = Math.min(0.05, app.ticker.deltaMS / 1000);
      run.phase += dt * 1.35;
      draw(
        g,
        run.app.renderer.width,
        run.app.renderer.height,
        run.phase,
        cssColor(panelEl, "--primary", 0x1f8cff),
        cssColor(panelEl, "--accent", 0xd8fff2)
      );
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
    var run = { cancelled: false, app: null, ro: null, phase: 0 };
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
      runners.delete(panelEl);
    }
    var leftover = panelEl.querySelectorAll("canvas." + CANVAS_CLASS);
    for (var i = 0; i < leftover.length; i++) leftover[i].remove();
  }

  global.SeshThemes = global.SeshThemes || { catalog: [], effects: {} };
  global.SeshThemes.effects[THEME_ID] = { start: start, stop: stop };
})(window);
