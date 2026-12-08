// Cannon pieces. Overlay and the composer Fire preview share this.
// ponytail: life is 1.6s and gravity is 1600px/s^2. Add knobs if a real canvas needs a different arc.
(function () {
  var COLORS = ["#ee6b6b", "#e09a4a", "#b4c84a", "#4ec99a", "#5aa8e8", "#7a8cf0", "#b67ae8", "#e87ab0"];
  var LIFE = 1.6;
  var GRAVITY = 1600;

  function start(opts) {
    var host = opts && opts.host;
    if (!host) return function () {};
    var w = opts.w || 1;
    var h = opts.h || 1;
    var colors = (opts.colors && opts.colors.length) ? opts.colors : COLORS;
    var aim = opts.aim == null ? 270 : opts.aim;
    var spread = opts.spread > 0 ? opts.spread : 50;
    var speed = opts.speed > 0 ? opts.speed : 900;
    var size = opts.size > 0 ? opts.size : 10;
    var burst = opts.burst || 0;
    var rate = opts.rate || 0;
    var canvas = document.createElement("canvas");
    canvas.className = "confetti-fx";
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
      var i, deg, rad, spd, piece;
      for (i = 0; i < n; i++) {
        deg = aim + (Math.random() - 0.5) * spread;
        rad = deg * Math.PI / 180;
        spd = speed * (0.7 + Math.random() * 0.6);
        piece = {
          x: opts.x || 0,
          y: opts.y || 0,
          vx: Math.cos(rad) * spd,
          vy: Math.sin(rad) * spd,
          w: size * (0.45 + Math.random() * 0.7),
          h: size * (0.18 + Math.random() * 0.22),
          rot: Math.random() * Math.PI * 2,
          spin: (Math.random() - 0.5) * 14,
          color: colors[(Math.random() * colors.length) | 0],
          age: 0,
          life: LIFE * (0.75 + Math.random() * 0.45),
        };
        pieces.push(piece);
      }
    }

    function finish() {
      if (dead) return;
      dead = true;
      if (raf) cancelAnimationFrame(raf);
      if (canvas.parentNode) canvas.parentNode.removeChild(canvas);
    }

    function frame(now) {
      var dt, i, p, fade, n;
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
      for (i = pieces.length - 1; i >= 0; i--) {
        p = pieces[i];
        p.age += dt;
        if (p.age >= p.life) {
          pieces.splice(i, 1);
          continue;
        }
        p.vy += GRAVITY * dt;
        p.x += p.vx * dt;
        p.y += p.vy * dt;
        p.rot += p.spin * dt;
        fade = 1;
        if (p.age > p.life * 0.7) fade = 1 - (p.age - p.life * 0.7) / (p.life * 0.3);
        ctx.globalAlpha = fade;
        ctx.save();
        ctx.translate(p.x, p.y);
        ctx.rotate(p.rot);
        ctx.fillStyle = p.color;
        ctx.fillRect(-p.w / 2, -p.h / 2, p.w, p.h);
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

  window.heshConfetti = { start: start };
})();
