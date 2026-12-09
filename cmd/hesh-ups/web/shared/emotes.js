// Emote pieces. Overlay and the composer Fire preview share this.
// ponytail: gravity 1600, burst life 1.6s, linger damps until the floor. Cap 300.
(function () {
  var GRAVITY = 1600;
  var LIFE = 1.6;
  var CAP = 300;

  function start(opts) {
    var host = opts && opts.host;
    if (!host || !opts.urls || !opts.urls.length) return function () {};
    var w = opts.w || 1;
    var h = opts.h || 1;
    var style = opts.style === "burst" ? "burst" : "rain";
    var linger = !!opts.linger;
    var aim = opts.aim == null ? 270 : opts.aim;
    var spread = opts.spread > 0 ? opts.spread : 50;
    var speed = opts.speed > 0 ? opts.speed : 480;
    var size = opts.size > 0 ? opts.size : 64;
    var burst = opts.burst || 0;
    var rate = opts.rate || 0;
    var cap = opts.cap > 0 ? opts.cap : CAP;
    var urls = opts.urls;
    var pieces = [];
    var acc = 0;
    var last = 0;
    var dead = false;
    var raf = 0;

    function spawn(n) {
      var i, room, deg, rad, spd, p, img;
      room = cap - pieces.length;
      if (room <= 0) return;
      if (n > room) n = room;
      for (i = 0; i < n; i++) {
        img = document.createElement("img");
        img.className = "emote-piece";
        img.alt = "";
        img.draggable = false;
        img.src = urls[(Math.random() * urls.length) | 0];
        host.appendChild(img);
        p = { img: img, size: size * (0.85 + Math.random() * 0.3), age: 0, rest: false };
        if (style === "burst") {
          deg = aim + (Math.random() - 0.5) * spread;
          rad = deg * Math.PI / 180;
          spd = speed * (0.7 + Math.random() * 0.6);
          p.x = opts.x || 0;
          p.y = opts.y || 0;
          p.vx = Math.cos(rad) * spd;
          p.vy = Math.sin(rad) * spd;
          p.life = LIFE * (0.75 + Math.random() * 0.45);
        } else {
          p.x = p.size / 2 + Math.random() * Math.max(1, w - p.size);
          p.y = -p.size * 0.2;
          p.vx = (Math.random() - 0.5) * speed * 0.35;
          p.vy = speed * (0.75 + Math.random() * 0.5);
        }
        pieces.push(p);
      }
    }

    function drop(i) {
      var p = pieces[i];
      if (p.img && p.img.parentNode) p.img.parentNode.removeChild(p.img);
      pieces.splice(i, 1);
    }

    function finish() {
      if (dead) return;
      dead = true;
      if (raf) cancelAnimationFrame(raf);
      while (pieces.length) drop(0);
      if (opts.own && host.parentNode) host.parentNode.removeChild(host);
    }

    function place(p) {
      p.img.style.left = (p.x - p.size / 2) + "px";
      p.img.style.top = (p.y - p.size / 2) + "px";
      p.img.style.width = p.size + "px";
      p.img.style.height = p.size + "px";
    }

    function bounce(p, dt) {
      var r = p.size / 2;
      if (p.rest) return;
      p.vy += GRAVITY * dt;
      p.vx *= Math.exp(-0.9 * dt);
      p.x += p.vx * dt;
      p.y += p.vy * dt;
      if (p.x < r) { p.x = r; p.vx = Math.abs(p.vx) * 0.55; }
      if (p.x > w - r) { p.x = w - r; p.vx = -Math.abs(p.vx) * 0.55; }
      if (p.y < r) { p.y = r; p.vy = Math.abs(p.vy) * 0.55; }
      if (p.y > h - r) {
        p.y = h - r;
        p.vy = -Math.abs(p.vy) * 0.4;
        if (Math.abs(p.vy) < 40 && Math.abs(p.vx) < 40) {
          p.vx = 0;
          p.vy = 0;
          p.rest = true;
        }
      }
    }

    function frame(now) {
      var dt, i, p, n;
      if (dead) return;
      if (!last) last = now;
      dt = Math.min(0.05, (now - last) / 1000);
      last = now;
      if (rate > 0 && pieces.length < cap) {
        acc += rate * dt;
        n = acc | 0;
        if (n > 0) {
          if (n > 40) n = 40;
          acc -= n;
          spawn(n);
        }
      }
      for (i = pieces.length - 1; i >= 0; i--) {
        p = pieces[i];
        if (linger) {
          bounce(p, dt);
          place(p);
          continue;
        }
        if (style === "burst") {
          p.age += dt;
          if (p.age >= p.life) { drop(i); continue; }
          p.vy += GRAVITY * dt;
          p.x += p.vx * dt;
          p.y += p.vy * dt;
          p.img.style.opacity = p.age > p.life * 0.7 ? String(1 - (p.age - p.life * 0.7) / (p.life * 0.3)) : "1";
          place(p);
          continue;
        }
        p.x += p.vx * dt;
        p.y += p.vy * dt;
        if (p.y > h + p.size) { drop(i); continue; }
        place(p);
      }
      if (pieces.length === 0 && rate <= 0 && !linger) {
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

  window.heshEmotes = { start: start };
})();
