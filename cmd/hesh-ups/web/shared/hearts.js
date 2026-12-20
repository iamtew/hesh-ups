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

  function dirOK(s) {
    return s === "up" || s === "down" || s === "left" || s === "right";
  }

  function fillsOf(h) {
    var out = [];
    var raw = h.fills || [];
    var i;
    for (i = 0; i < raw.length && out.length < 3; i++) {
      if (raw[i]) out.push(raw[i]);
    }
    return out;
  }

  function oneHeart(h, fallback) {
    h = h || {};
    var style = styleOK(h.style) ? h.style : (fallback || "classic");
    var fills = fillsOf(h);
    var fill = h.fill || (fills[0]) || (BUILTIN[style] && BUILTIN[style].fill) || "#ee6b6b";
    var out = {
      style: style,
      fill: fill,
      stroke: h.stroke || "#111111",
      sw: h.stroke_w > 0 ? h.stroke_w : (h.sw > 0 ? h.sw : 0),
    };
    if (fills.length >= 2) {
      out.fills = fills;
      out.dir = dirOK(h.dir) ? h.dir : "up";
    }
    return out;
  }

  function poolOf(opts) {
    var pool = [];
    var on = opts.heartOn || [];
    var i, name, h;
    // Read migrates heart_on into hearts. Overlay still accepts an old payload.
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

  // Classic is a round-lobe heart. Round is plump with a short tip.
  // Slim is tall with a long tip.
  function geom(style) {
    if (style === "round") {
      return { r: 0.32, sep: 0.22, cy: -0.14, tip: 0.42, c1x: 0.10, c1y: 0.40, c2x: 0.54, c2y: 0.10 };
    }
    if (style === "slim") {
      return { r: 0.22, sep: 0.18, cy: -0.22, tip: 0.58, c1x: 0.04, c1y: 0.54, c2x: 0.40, c2y: 0.18 };
    }
    return { r: 0.27, sep: 0.23, cy: -0.18, tip: 0.50, c1x: 0.06, c1y: 0.47, c2x: 0.50, c2y: 0.16 };
  }

  function metrics(style) {
    var g = geom(style);
    return { halfW: g.sep + g.r, top: -g.cy + g.r, tip: g.tip };
  }

  // Cubic pieces of a circular arc, each at most a quarter turn.
  function arcCubics(cx, cy, r, a0, a1) {
    var segs = [];
    var da = a1 - a0;
    var n = Math.max(1, Math.ceil(Math.abs(da) / (Math.PI / 2)));
    var step = da / n;
    var i, a, a2, k, p0x, p0y, p3x, p3y;
    for (i = 0; i < n; i++) {
      a = a0 + step * i;
      a2 = a + step;
      k = (4 / 3) * Math.tan(step / 4);
      p0x = cx + r * Math.cos(a);
      p0y = cy + r * Math.sin(a);
      p3x = cx + r * Math.cos(a2);
      p3y = cy + r * Math.sin(a2);
      segs.push([
        p0x, p0y,
        p0x - k * r * Math.sin(a), p0y + k * r * Math.cos(a),
        p3x + k * r * Math.sin(a2), p3y - k * r * Math.cos(a2),
        p3x, p3y,
      ]);
    }
    return segs;
  }

  function trace(ctx, style, size) {
    var g = geom(style);
    var r = size * g.r;
    var cy = size * g.cy;
    var leftCx = -size * g.sep;
    var rightCx = size * g.sep;
    var dx = size * g.sep;
    var cleftY = cy - Math.sqrt(Math.max(0, r * r - dx * dx));
    var tipY = size * g.tip;
    var leftEqX = leftCx - r;
    var aCleftL = Math.atan2(cleftY - cy, -leftCx);
    var aCleftR = Math.atan2(cleftY - cy, -rightCx);
    var a0, a1, segs, i, s;
    ctx.beginPath();
    ctx.moveTo(0, tipY);
    ctx.bezierCurveTo(-size * g.c1x, size * g.c1y, -size * g.c2x, size * g.c2y, leftEqX, cy);
    a0 = Math.PI;
    a1 = aCleftL;
    if (a1 < a0) a1 += Math.PI * 2;
    segs = arcCubics(leftCx, cy, r, a0, a1);
    for (i = 0; i < segs.length; i++) {
      s = segs[i];
      ctx.bezierCurveTo(s[2], s[3], s[4], s[5], s[6], s[7]);
    }
    a0 = aCleftR;
    a1 = 0;
    if (a1 < a0) a1 += Math.PI * 2;
    segs = arcCubics(rightCx, cy, r, a0, a1);
    for (i = 0; i < segs.length; i++) {
      s = segs[i];
      ctx.bezierCurveTo(s[2], s[3], s[4], s[5], s[6], s[7]);
    }
    ctx.bezierCurveTo(size * g.c2x, size * g.c2y, size * g.c1x, size * g.c1y, 0, tipY);
    ctx.closePath();
  }

  function fillStyleOf(ctx, heart, size) {
    var fills = heart.fills;
    if (!fills || fills.length < 2) return heart.fill;
    var m = metrics(heart.style);
    var x0 = 0, y0 = 0, x1 = 0, y1 = 0;
    var dir = heart.dir || "up";
    // Up runs from the tip toward the lobes.
    if (dir === "up") { y0 = size * m.tip; y1 = -size * m.top; }
    else if (dir === "down") { y0 = -size * m.top; y1 = size * m.tip; }
    else if (dir === "left") { x0 = size * m.halfW; x1 = -size * m.halfW; }
    else { x0 = -size * m.halfW; x1 = size * m.halfW; }
    var g = ctx.createLinearGradient(x0, y0, x1, y1);
    var i;
    for (i = 0; i < fills.length; i++) {
      g.addColorStop(i / (fills.length - 1), fills[i]);
    }
    return g;
  }

  function paintHeart(ctx, heart, size) {
    heart = oneHeart(heart);
    trace(ctx, heart.style, size);
    ctx.fillStyle = fillStyleOf(ctx, heart, size);
    ctx.fill();
    if (heart.sw > 0) {
      ctx.strokeStyle = heart.stroke;
      ctx.lineWidth = heart.sw;
      ctx.lineJoin = "round";
      ctx.lineCap = "round";
      ctx.stroke();
    }
  }

  // Inspector fold and Shape picker. Same path as the rising hearts.
  // Fit Round (widest) and Slim (tallest) in the canvas. Stroke w is slot
  // pixels; scale it so a 22px preview is not a blob.
  function paint(canvas, heart, slotSize) {
    if (!canvas) return;
    var ctx = canvas.getContext("2d");
    if (!ctx) return;
    var w = canvas.width;
    var h = canvas.height;
    ctx.clearRect(0, 0, w, h);
    heart = oneHeart(heart);
    var m = metrics(heart.style);
    var ref = slotSize > 0 ? slotSize : 64;
    var sw = 0;
    if (heart.sw > 0) sw = Math.max(1, heart.sw * (Math.min(w, h) * 0.5) / ref);
    var pad = 1 + sw / 2;
    var size = Math.min(
      (w / 2 - pad) / m.halfW,
      (h / 2 - pad) / Math.max(m.top, m.tip)
    );
    if (!(size > 0)) size = 1;
    if (heart.sw > 0) sw = Math.max(1, heart.sw * size / ref);
    ctx.save();
    ctx.translate(w / 2, h / 2 + 1);
    paintHeart(ctx, {
      style: heart.style,
      fill: heart.fill,
      fills: heart.fills,
      dir: heart.dir,
      stroke: heart.stroke,
      sw: sw,
    }, size);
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
      var k, pick, m, margin, span;
      for (k = 0; k < n; k++) {
        pick = pool[cursor % pool.length];
        cursor++;
        m = metrics(pick.style);
        // A heart wider than the box still starts on the bottom edge.
        margin = Math.min(size * m.halfW, Math.max(0, (w - 1) / 2));
        span = Math.max(0, w - margin * 2);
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
      var dt, n, k, p, u, y0, y1, alpha, m;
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
      for (k = pieces.length - 1; k >= 0; k--) {
        p = pieces[k];
        p.age += dt;
        u = p.age / p.life;
        if (u >= 1) {
          pieces.splice(k, 1);
          continue;
        }
        m = metrics(p.pick.style);
        // Tip on the bottom, fade out before the top. Taller than the box still rises.
        y0 = h - Math.min(size * m.tip, h * 0.2);
        y1 = Math.min(size * m.top, h * 0.25);
        if (y1 > y0 - h * 0.35) y1 = y0 - h * 0.35;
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
