// Plume in the slot box. Overlay and the composer Fire preview share this.
// ponytail: streak life is 2.4s. No lifetime knob; add one if a plume has to hang longer than the throw.
(function () {
  var COLORS = ["#ee6b6b", "#e09a4a", "#b4c84a", "#4ec99a", "#5aa8e8", "#7a8cf0", "#b67ae8", "#e87ab0"];
  var LIFE = 2.4;
  // One sim, three draws: fine fast filament, mid, slow fat.
  var LAYERS = [
    { len: 0.55, thick: 1.6, alpha: 0.22 },
    { len: 1.1, thick: 0.7, alpha: 0.5 },
    { len: 2.1, thick: 0.28, alpha: 0.85 },
  ];

  function hash(ix, iy) {
    var n = (ix * 374761393 + iy * 668265263) | 0;
    n = Math.imul(n ^ (n >> 13), 1274126177);
    return ((n ^ (n >> 16)) >>> 0) / 4294967295;
  }

  function noise(x, y) {
    var x0 = Math.floor(x), y0 = Math.floor(y);
    var tx = x - x0, ty = y - y0;
    tx = tx * tx * (3 - 2 * tx);
    ty = ty * ty * (3 - 2 * ty);
    var a = hash(x0, y0), b = hash(x0 + 1, y0), c = hash(x0, y0 + 1), d = hash(x0 + 1, y0 + 1);
    return a + (b - a) * tx + (c - a) * ty + (a - b - c + d) * tx * ty;
  }

  function curl(x, y) {
    var e = 0.2;
    return {
      x: noise(x, y + e) - noise(x, y - e),
      y: noise(x - e, y) - noise(x + e, y),
    };
  }

  function rgb(c) {
    var h = String(c || "").replace("#", "");
    if (h.length === 3) h = h[0] + h[0] + h[1] + h[1] + h[2] + h[2];
    var n = parseInt(h, 16);
    if (!isFinite(n)) n = 0xffffff;
    return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255 };
  }

  function mix(a, b, t) {
    return "rgb(" +
      ((a.r + (b.r - a.r) * t) | 0) + "," +
      ((a.g + (b.g - a.g) * t) | 0) + "," +
      ((a.b + (b.b - a.b) * t) | 0) + ")";
  }

  function ramp(cols, t) {
    if (cols.length === 1) return cols[0].css;
    var u = Math.min(0.999, Math.max(0, t)) * (cols.length - 1);
    var i = u | 0;
    return mix(cols[i], cols[i + 1], u - i);
  }

  function start(opts) {
    var host = opts && opts.host;
    if (!host) return function () {};
    var w = opts.w || 1;
    var h = opts.h || 1;
    var raw = (opts.colors && opts.colors.length) ? opts.colors : COLORS;
    var cols = [];
    var i;
    for (i = 0; i < raw.length; i++) {
      var p = rgb(raw[i]);
      p.css = raw[i];
      cols.push(p);
    }
    var aim = opts.aim == null ? 270 : opts.aim;
    var spread = opts.spread > 0 ? opts.spread : 50;
    var speed = opts.speed > 0 ? opts.speed : 900;
    var size = opts.size > 0 ? opts.size : 10;
    var burst = opts.burst || 0;
    var rate = opts.rate || 0;
    var canvas = document.createElement("canvas");
    canvas.className = "smoke-fx";
    canvas.width = w;
    canvas.height = h;
    canvas.style.cssText = "position:absolute;left:0;top:0;width:100%;height:100%;pointer-events:none";
    host.appendChild(canvas);
    var ctx = canvas.getContext("2d");
    var pieces = [];
    var acc = 0;
    var last = 0;
    var dead = false;
    var raf = 0;

    function spawn(n) {
      var k, deg, rad, spd;
      for (k = 0; k < n; k++) {
        deg = aim + (Math.random() - 0.5) * spread;
        rad = deg * Math.PI / 180;
        spd = speed * (0.65 + Math.random() * 0.5);
        pieces.push({
          x: Math.random() * w,
          y: Math.random() * h,
          vx: Math.cos(rad) * spd,
          vy: Math.sin(rad) * spd,
          rad: rad,
          age: 0,
          life: LIFE * (0.75 + Math.random() * 0.4),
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
      var dt, n, k, p, t, spd, ang, mag, c, cx, cy, cm, dirx, diry, dm, layer, len, thick;
      if (dead) return;
      if (!last) last = now;
      dt = Math.min(0.05, (now - last) / 1000);
      last = now;
      if (rate > 0) {
        acc += rate * dt;
        n = acc | 0;
        if (n > 0) {
          if (n > 80) n = 80;
          acc -= n;
          spawn(n);
        }
      }
      ctx.clearRect(0, 0, w, h);
      for (k = pieces.length - 1; k >= 0; k--) {
        p = pieces[k];
        p.age += dt;
        if (p.age >= p.life || p.x < 0 || p.y < 0 || p.x > w || p.y > h) {
          pieces.splice(k, 1);
          continue;
        }
        c = curl(p.x * 0.02, p.y * 0.02);
        cx = c.x;
        cy = c.y;
        cm = Math.hypot(cx, cy) || 1;
        dirx = Math.cos(p.rad) * 0.62 + cx / cm * 0.38;
        diry = Math.sin(p.rad) * 0.62 + cy / cm * 0.38;
        dm = Math.hypot(dirx, diry) || 1;
        mag = Math.hypot(p.vx, p.vy) || speed;
        p.vx = dirx / dm * mag;
        p.vy = diry / dm * mag;
        p.x += p.vx * dt;
        p.y += p.vy * dt;
        if (p.x < 0 || p.y < 0 || p.x > w || p.y > h) {
          pieces.splice(k, 1);
          continue;
        }
        t = p.age / p.life;
        spd = Math.hypot(p.vx, p.vy);
        ang = Math.atan2(p.vy, p.vx);
        ctx.save();
        ctx.translate(p.x, p.y);
        ctx.rotate(ang);
        ctx.fillStyle = ramp(cols, t);
        for (i = 0; i < LAYERS.length; i++) {
          layer = LAYERS[i];
          len = layer.len * size * (0.4 + spd / speed);
          thick = layer.thick * size * 0.28;
          ctx.globalAlpha = (1 - t) * layer.alpha;
          ctx.fillRect(-len / 2, -thick / 2, len, thick);
        }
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

  window.heshSmoke = { start: start };
})();
