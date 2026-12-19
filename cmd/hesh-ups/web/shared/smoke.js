// Spot cloud on the full canvas. Overlay and the composer Fire preview share this.
// Origin is x,y. Puffs grow, rise, and stay until life ends, even past the canvas edge.
(function () {
  var COLORS = ["#d8d8d8"];

  function rgb(c) {
    var h = String(c || "").replace("#", "");
    if (h.length === 3) h = h[0] + h[0] + h[1] + h[1] + h[2] + h[2];
    var n = parseInt(h, 16);
    if (!isFinite(n)) n = 0xd8d8d8;
    return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255 };
  }

  function start(opts) {
    var host = opts && opts.host;
    if (!host) return function () {};
    var w = opts.w || 1;
    var h = opts.h || 1;
    var ox = opts.x || 0;
    var oy = opts.y || 0;
    var colors = (opts.colors && opts.colors.length) ? opts.colors : COLORS;
    // Size is hundredths of 1× (100 = 1.00×). Old streak sizes 4–32 fall back to 1×.
    var sizeN = opts.size > 0 ? opts.size : 100;
    if (sizeN < 25) sizeN = 100;
    var size = sizeN / 100;
    var width = opts.width == null ? 60 : opts.width;
    if (width < 0) width = 0;
    var turbN = opts.turbulence == null ? 30 : opts.turbulence;
    if (turbN < 0) turbN = 0;
    var turb = turbN / 100;
    var life = opts.lifetime > 0 ? opts.lifetime : 4;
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
    // Spotsmoke intensity 5 opacity. Density only changes spawn rate.
    var baseAlpha = 0.26;

    function spawn(n) {
      var k, spread, exposureRoll, exposure, puffCount, puffs, i, hex, col;
      spread = width * size;
      for (k = 0; k < n; k++) {
        exposureRoll = Math.random();
        exposure = exposureRoll < 0.6 ? 1 : exposureRoll < 0.85 ? 0.72 : 0.45;
        puffCount = 3 + Math.floor(Math.random() * 3);
        puffs = [];
        for (i = 0; i < puffCount; i++) {
          puffs.push({
            angle: Math.random() * Math.PI * 2,
            dist: 0.3 + Math.random() * 0.7,
            sizeMul: 0.45 + Math.random() * 0.45,
            phase: Math.random() * Math.PI * 2,
            freq: 1.2 + Math.random() * 2.2,
          });
        }
        hex = colors[(Math.random() * colors.length) | 0];
        col = rgb(hex);
        pieces.push({
          x: ox + (Math.random() - 0.5) * spread * 0.4,
          y: oy,
          seed: Math.random() * 1000,
          swayFreq: 0.4 + Math.random() * 0.6 + turb * 1.5,
          swayAmp: spread * (0.3 + Math.random() * 0.5) * (0.3 + turb),
          driftX: (Math.random() - 0.5) * turb * 20 * size,
          riseSpeed: 18 + Math.random() * 14 + turb * 20,
          startSize: (4 + Math.random() * 4) * size,
          maxSize: (30 + width * 0.25 + Math.random() * 20) * size,
          rotationSpeed: (Math.random() - 0.5) * 1.2 * (0.3 + turb),
          puffs: puffs,
          exposure: exposure,
          rgb: col,
          age: 0,
          life: life * (0.7 + Math.random() * 0.6),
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
      var dt, n, k, p, t, ease, sz, fadeIn, fadeOut, alpha, rotation, i, puff, noise, puffDist, px, py, puffSize, puffAlpha, gradient;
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
        if (p.age >= p.life) {
          pieces.splice(k, 1);
          continue;
        }
        t = p.age / p.life;
        p.y -= p.riseSpeed * dt;
        p.x += Math.sin(p.age * p.swayFreq + p.seed) * p.swayAmp * dt * 0.6 + p.driftX * dt;
        ease = 1 - Math.pow(1 - Math.min(t, 1), 2);
        sz = p.startSize + (p.maxSize - p.startSize) * ease;
        fadeIn = Math.min(t / 0.15, 1);
        fadeOut = Math.min((1 - t) / 0.4, 1);
        alpha = Math.max(0, Math.min(fadeIn, fadeOut)) * baseAlpha * p.exposure;
        if (alpha <= 0.002) continue;
        rotation = p.age * p.rotationSpeed;
        for (i = 0; i < p.puffs.length; i++) {
          puff = p.puffs[i];
          noise = 0.7 + 0.15 * Math.sin(p.age * puff.freq + puff.phase) +
            0.15 * Math.sin(p.age * puff.freq * 1.7 + puff.phase * 1.3);
          puffDist = puff.dist * sz * 0.55;
          px = p.x + Math.cos(puff.angle + rotation) * puffDist;
          py = p.y + Math.sin(puff.angle + rotation) * puffDist * 0.7;
          puffSize = Math.max(1, sz * puff.sizeMul * noise);
          puffAlpha = Math.max(0, alpha * (0.55 + 0.45 * noise));
          gradient = ctx.createRadialGradient(px, py, 0, px, py, puffSize);
          gradient.addColorStop(0, "rgba(" + p.rgb.r + "," + p.rgb.g + "," + p.rgb.b + "," + puffAlpha + ")");
          gradient.addColorStop(0.6, "rgba(" + p.rgb.r + "," + p.rgb.g + "," + p.rgb.b + "," + (puffAlpha * 0.45) + ")");
          gradient.addColorStop(1, "rgba(" + p.rgb.r + "," + p.rgb.g + "," + p.rgb.b + ",0)");
          ctx.fillStyle = gradient;
          ctx.beginPath();
          ctx.arc(px, py, puffSize, 0, Math.PI * 2);
          ctx.fill();
        }
      }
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
