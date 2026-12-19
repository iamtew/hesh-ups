// Hearts rise in the slot box. Overlay and the composer Fire preview share this.
// Sway is fixed. No knob.
(function () {
  var SWAY = 12;
  var BUILTIN = {
    classic: { style: "classic", fill: "#ee6b6b" },
    round: { style: "round", fill: "#e87ab0" },
    slim: { style: "slim", fill: "#b67ae8" },
  };

  function styleOK(s) {
    return s === "classic" || s === "round" || s === "slim";
  }

  function oneHeart(h, fallback) {
    h = h || {};
    var style = styleOK(h.style) ? h.style : (fallback || "classic");
    var fill = h.fill || (BUILTIN[style] && BUILTIN[style].fill) || "#ee6b6b";
    return {
      style: style,
      fill: fill,
      stroke: h.stroke || "#111111",
      sw: h.stroke_w > 0 ? h.stroke_w : 0,
    };
  }

  function poolOf(opts) {
    var pool = [];
    var on = opts.heartOn || [];
    var i, name, h;
    // Old slots still send heart_on until the next save.
    for (i = 0; i < on.length; i++) {
      name = on[i];
      if (!BUILTIN[name]) continue;
      pool.push(oneHeart({ style: BUILTIN[name].style, fill: BUILTIN[name].fill, stroke_w: 0 }));
    }
    var custom = opts.hearts || [];
    for (i = 0; i < custom.length; i++) {
      h = custom[i] || {};
      pool.push(oneHeart(h, "classic"));
    }
    if (!pool.length) pool.push(oneHeart({}));
    return pool;
  }

  // Classic is symmetrical. Round is wider, with rounder lobes. Slim is taller.
  function trace(ctx, style, size) {
    var sx = size, sy = size, lobe = 0.5;
    if (style === "round") { sx = size * 1.3; sy = size * 0.82; lobe = 0.56; }
    if (style === "slim") { sx = size * 0.68; sy = size * 1.24; lobe = 0.4; }
    ctx.beginPath();
    ctx.moveTo(0, sy * 0.36);
    ctx.bezierCurveTo(-sx * 0.02, sy * 0.1, -sx * lobe, sy * 0.12, -sx * lobe, -sy * 0.06);
    ctx.bezierCurveTo(-sx * lobe, -sy * 0.46, -sx * 0.1, -sy * 0.5, 0, -sy * 0.16);
    ctx.bezierCurveTo(sx * 0.1, -sy * 0.5, sx * lobe, -sy * 0.46, sx * lobe, -sy * 0.06);
    ctx.bezierCurveTo(sx * lobe, sy * 0.12, sx * 0.02, sy * 0.1, 0, sy * 0.36);
    ctx.closePath();
  }

  function paintHeart(ctx, heart, size) {
    heart = oneHeart(heart);
    trace(ctx, heart.style, size);
    ctx.fillStyle = heart.fill;
    ctx.fill();
    if (heart.sw > 0) {
      ctx.strokeStyle = heart.stroke;
      ctx.lineWidth = heart.sw;
      ctx.stroke();
    }
  }

  // Inspector fold and Shape picker. Same path as the rising hearts.
  function paint(canvas, heart) {
    if (!canvas) return;
    var ctx = canvas.getContext("2d");
    if (!ctx) return;
    var w = canvas.width;
    var h = canvas.height;
    ctx.clearRect(0, 0, w, h);
    ctx.save();
    ctx.translate(w / 2, h / 2 + 1);
    paintHeart(ctx, heart, Math.min(w, h) * 0.72);
    ctx.restore();
  }

  function start(opts) {
    var host = opts && opts.host;
    if (!host) return function () {};
    var w = opts.w || 1;
    var h = opts.h || 1;
    var speed = opts.speed > 0 ? opts.speed : 480;
    var size = opts.size > 0 ? opts.size : 64;
    var burst = opts.burst || 0;
    var rate = opts.rate || 0;
    var pool = poolOf(opts);
    var canvas = document.createElement("canvas");
    canvas.width = w;
    canvas.height = h;
    canvas.style.cssText = "position:absolute;left:0;top:0;width:100%;height:100%;pointer-events:none";
    host.appendChild(canvas);
    var ctx = canvas.getContext("2d");
    if (!ctx) {
      if (canvas.parentNode) canvas.parentNode.removeChild(canvas);
      // After start returns, so the caller can store the stop handle first.
      var timer = 0;
      if (opts.onDone) timer = setTimeout(opts.onDone, 0);
      return function () {
        if (timer) clearTimeout(timer);
        timer = 0;
      };
    }
    var pieces = [];
    var acc = 0;
    var last = 0;
    var dead = false;
    var raf = 0;
    var cursor = (Math.random() * pool.length) | 0;

    function spawn(n) {
      var k, pick, margin, span;
      // A heart wider than the box still starts on the bottom edge.
      margin = Math.min(size * 0.4, Math.max(0, (w - 1) / 2));
      span = Math.max(0, w - margin * 2);
      for (k = 0; k < n; k++) {
        pick = pool[cursor % pool.length];
        cursor++;
        pieces.push({
          x0: margin + Math.random() * span,
          phase: Math.random() * Math.PI * 2,
          age: 0,
          life: (h / speed) * (0.85 + Math.random() * 0.3),
          pick: pick,
        });
      }
    }

    function finish() {
      if (dead) return;
      dead = true;
      if (raf) cancelAnimationFrame(raf);
      if (canvas.parentNode) canvas.parentNode.removeChild(canvas);
    }

    function frame(now) {
      var dt, n, k, p, u, y0, y1, alpha;
      if (dead) return;
      if (!last) last = now;
      dt = Math.min(0.05, (now - last) / 1000);
      last = now;
      if (rate > 0) {
        acc += rate * dt;
        n = acc | 0;
        if (n > 0) {
          if (n > 40) n = 40;
          acc -= n;
          spawn(n);
        }
      }
      ctx.clearRect(0, 0, w, h);
      // Tip on the bottom, fade out before the top. Taller than the box still rises.
      y0 = h - Math.min(size * 0.36, h * 0.2);
      y1 = Math.min(size * 0.5, h * 0.25);
      if (y1 > y0 - h * 0.35) y1 = y0 - h * 0.35;
      for (k = pieces.length - 1; k >= 0; k--) {
        p = pieces[k];
        p.age += dt;
        u = p.age / p.life;
        if (u >= 1) {
          pieces.splice(k, 1);
          continue;
        }
        alpha = u < 0.62 ? 1 : (1 - u) / 0.38;
        ctx.save();
        ctx.translate(p.x0 + Math.sin(p.phase + u * Math.PI * 2) * SWAY, y0 + (y1 - y0) * u);
        ctx.globalAlpha = alpha;
        paintHeart(ctx, p.pick, size);
        ctx.restore();
      }
      ctx.globalAlpha = 1;
      if (pieces.length === 0 && rate <= 0) {
        var done = opts.onDone;
        finish();
        if (done) done();
        return;
      }
      raf = requestAnimationFrame(frame);
    }

    if (burst > 0) spawn(burst);
    raf = requestAnimationFrame(frame);
    return finish;
  }

  window.heshHearts = { start: start, paint: paint };
})();
