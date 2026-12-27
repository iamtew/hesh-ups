// Spinning silhouette block. Overlay and composer plot share this.
// Three loads on the first paint. Alpha cutoff stays 128.
(function () {
  var CUTOFF = 128;
  var MASK_MAX = 256;
  var threeP = null;
  var pose = {};

  function loadThree() {
    if (threeP) return threeP;
    threeP = import("/shared/vendor/three/three.module.js").catch(function (err) {
      threeP = null;
      throw err;
    });
    return threeP;
  }

  function lookOf(lk) {
    lk = lk || {};
    var thickness = +lk.thickness;
    if (!(thickness >= 4 && thickness <= 55)) thickness = 18;
    var spin = lk.spin === "x" || lk.spin === "tumble" || lk.spin === "still" ? lk.spin : "y";
    var speed = lk.spin_speed != null ? +lk.spin_speed : 70;
    if (!(speed >= -240 && speed <= 240)) speed = 70;
    return { thickness: thickness, spin: spin, spin_speed: speed };
  }

  function rates(lk) {
    var s = lk.spin_speed / 100;
    if (lk.spin === "still" || lk.spin_speed === 0) return { x: 0, y: 0, z: 0 };
    if (lk.spin === "x") return { x: s, y: 0, z: 0 };
    if (lk.spin === "tumble") return { x: s * 0.4 / 0.7, y: s, z: s * 0.2 / 0.7 };
    return { x: 0, y: s, z: 0 };
  }

  function makeCanvas(w, h) {
    var c = document.createElement("canvas");
    c.width = w;
    c.height = h;
    return c;
  }

  function sampleMask(mask, w, h, x, y) {
    if (x < 0 || y < 0 || x >= w || y >= h) return 0;
    return mask[y * w + x];
  }

  function maskFromImage(image) {
    var srcW = image.naturalWidth || image.width;
    var srcH = image.naturalHeight || image.height;
    if (!srcW || !srcH) throw new Error("Image has no size");
    var scale = Math.min(1, MASK_MAX / Math.max(srcW, srcH));
    var w = Math.max(1, Math.round(srcW * scale));
    var h = Math.max(1, Math.round(srcH * scale));
    var canvas = makeCanvas(w, h);
    var ctx = canvas.getContext("2d", { willReadFrequently: true });
    if (!ctx) throw new Error("Canvas unavailable");
    ctx.drawImage(image, 0, 0, w, h);
    var data = ctx.getImageData(0, 0, w, h).data;
    var mask = new Uint8Array(w * h);
    var clear = false;
    for (var i = 0, p = 0; i < mask.length; i++, p += 4) {
      mask[i] = data[p + 3] >= CUTOFF ? 1 : 0;
      if (!mask[i]) clear = true;
    }
    // A JPEG photo has no clear pixels. The block is a rectangle.
    if (!clear) {
      for (i = 0; i < mask.length; i++) mask[i] = 1;
    }
    return { mask: mask, w: w, h: h, srcW: srcW, srcH: srcH };
  }

  function marchingSegments(mask, w, h) {
    var segs = [];
    function add(a, b) { segs.push([a, b]); }
    for (var y = -1; y < h; y++) {
      for (var x = -1; x < w; x++) {
        var tl = sampleMask(mask, w, h, x, y);
        var tr = sampleMask(mask, w, h, x + 1, y);
        var br = sampleMask(mask, w, h, x + 1, y + 1);
        var bl = sampleMask(mask, w, h, x, y + 1);
        var idx = (tl ? 1 : 0) | (tr ? 2 : 0) | (br ? 4 : 0) | (bl ? 8 : 0);
        if (idx === 0 || idx === 15) continue;
        var T = [x + 0.5, y];
        var R = [x + 1, y + 0.5];
        var B = [x + 0.5, y + 1];
        var L = [x, y + 0.5];
        switch (idx) {
          case 1: add(L, T); break;
          case 2: add(T, R); break;
          case 3: add(L, R); break;
          case 4: add(R, B); break;
          case 5: add(L, T); add(R, B); break;
          case 6: add(T, B); break;
          case 7: add(L, B); break;
          case 8: add(B, L); break;
          case 9: add(T, B); break;
          case 10: add(T, R); add(B, L); break;
          case 11: add(R, B); break;
          case 12: add(L, R); break;
          case 13: add(T, R); break;
          case 14: add(L, T); break;
        }
      }
    }
    return segs;
  }

  function ptKey(p) {
    return Math.round(p[0] * 2) + "," + Math.round(p[1] * 2);
  }

  function edgeKey(a, b) {
    var ka = ptKey(a);
    var kb = ptKey(b);
    return ka < kb ? ka + "|" + kb : kb + "|" + ka;
  }

  function chainLoops(segs) {
    var adj = new Map();
    function link(a, b) {
      var k = ptKey(a);
      if (!adj.has(k)) adj.set(k, []);
      adj.get(k).push(b);
    }
    segs.forEach(function (seg) {
      link(seg[0], seg[1]);
      link(seg[1], seg[0]);
    });
    var used = new Set();
    var loops = [];
    segs.forEach(function (seg) {
      var startId = edgeKey(seg[0], seg[1]);
      if (used.has(startId)) return;
      var loop = [seg[0]];
      var prev = seg[0];
      var cur = seg[1];
      used.add(startId);
      var guard = segs.length + 2;
      while (guard--) {
        loop.push(cur);
        var neigh = adj.get(ptKey(cur)) || [];
        var next = null;
        for (var i = 0; i < neigh.length; i++) {
          var n = neigh[i];
          var id = edgeKey(cur, n);
          if (!used.has(id) && ptKey(n) !== ptKey(prev)) {
            next = n;
            used.add(id);
            break;
          }
        }
        if (!next) break;
        prev = cur;
        cur = next;
        if (ptKey(cur) === ptKey(loop[0])) break;
      }
      if (loop.length >= 4 && ptKey(cur) === ptKey(loop[0])) loops.push(loop);
    });
    return loops;
  }

  function douglasPeucker(points, eps) {
    if (points.length <= 2) return points.slice();
    var maxD = 0;
    var idx = 0;
    var last = points.length - 1;
    var ax = points[0][0];
    var ay = points[0][1];
    var bx = points[last][0];
    var by = points[last][1];
    var abx = bx - ax;
    var aby = by - ay;
    var ab2 = abx * abx + aby * aby || 1;
    for (var i = 1; i < last; i++) {
      var px = points[i][0] - ax;
      var py = points[i][1] - ay;
      var t = Math.max(0, Math.min(1, (px * abx + py * aby) / ab2));
      var dx = px - abx * t;
      var dy = py - aby * t;
      var d = dx * dx + dy * dy;
      if (d > maxD) {
        maxD = d;
        idx = i;
      }
    }
    if (maxD > eps * eps) {
      var left = douglasPeucker(points.slice(0, idx + 1), eps);
      var right = douglasPeucker(points.slice(idx), eps);
      return left.slice(0, -1).concat(right);
    }
    return [points[0], points[last]];
  }

  function simplifyLoop(loop, eps) {
    var open = loop.slice();
    if (ptKey(open[0]) === ptKey(open[open.length - 1])) open.pop();
    if (open.length < 3) return open;
    open.push(open[0]);
    var simple = douglasPeucker(open, eps);
    if (ptKey(simple[0]) === ptKey(simple[simple.length - 1])) simple.pop();
    return simple;
  }

  function loopArea(loop) {
    var a = 0;
    for (var i = 0, j = loop.length - 1; i < loop.length; j = i++) {
      a += loop[j][0] * loop[i][1] - loop[i][0] * loop[j][1];
    }
    return a / 2;
  }

  function pointInLoop(pt, loop) {
    var inside = false;
    for (var i = 0, j = loop.length - 1; i < loop.length; j = i++) {
      var xi = loop[i][0], yi = loop[i][1];
      var xj = loop[j][0], yj = loop[j][1];
      var hit = ((yi > pt[1]) !== (yj > pt[1])) &&
        (pt[0] < (xj - xi) * (pt[1] - yi) / ((yj - yi) || 1e-12) + xi);
      if (hit) inside = !inside;
    }
    return inside;
  }

  function centroid(loop) {
    var x = 0, y = 0;
    loop.forEach(function (p) { x += p[0]; y += p[1]; });
    return [x / loop.length, y / loop.length];
  }

  function insidePoint(loop) {
    var c = centroid(loop);
    if (pointInLoop(c, loop)) return c;
    var area = loopArea(loop);
    for (var i = 0, j = loop.length - 1; i < loop.length; j = i++) {
      var mx = (loop[j][0] + loop[i][0]) / 2;
      var my = (loop[j][1] + loop[i][1]) / 2;
      var dx = loop[i][0] - loop[j][0];
      var dy = loop[i][1] - loop[j][1];
      var len = Math.hypot(dx, dy) || 1;
      var nx = -dy / len;
      var ny = dx / len;
      if (area < 0) {
        nx = -nx;
        ny = -ny;
      }
      var inward = [mx + nx * 0.2, my + ny * 0.2];
      if (pointInLoop(inward, loop)) return inward;
      var outward = [mx - nx * 0.2, my - ny * 0.2];
      if (pointInLoop(outward, loop)) return outward;
    }
    return c;
  }

  function classifyLoops(loops) {
    var items = loops.map(function (loop) {
      return { loop: loop, area: Math.abs(loopArea(loop)), c: insidePoint(loop) };
    }).filter(function (item) {
      return item.area >= 0.25 && item.loop.length >= 3;
    });
    items.sort(function (a, b) { return b.area - a.area; });
    items.forEach(function (item, i) {
      var depth = 0;
      for (var j = 0; j < i; j++) {
        if (pointInLoop(item.c, items[j].loop)) depth++;
      }
      item.hole = depth % 2 === 1;
    });
    var shapes = [];
    items.forEach(function (item) {
      if (item.hole) return;
      var holes = [];
      items.forEach(function (other) {
        if (!other.hole) return;
        if (!pointInLoop(other.c, item.loop)) return;
        var nested = false;
        items.forEach(function (mid) {
          if (mid === item || mid === other || mid.hole) return;
          if (mid.area < item.area && mid.area > other.area &&
              pointInLoop(other.c, mid.loop) && pointInLoop(mid.c, item.loop)) {
            nested = true;
          }
        });
        if (!nested) holes.push(other.loop);
      });
      shapes.push({ outer: item.loop, holes: holes });
    });
    return shapes;
  }

  function contoursFromImage(image) {
    var packed = maskFromImage(image);
    var loops = chainLoops(marchingSegments(packed.mask, packed.w, packed.h))
      .map(function (loop) { return simplifyLoop(loop, 0.85); });
    return { packed: packed, shapes: classifyLoops(loops) };
  }

  function sampleSideColor(image) {
    var srcW = image.naturalWidth || image.width;
    var srcH = image.naturalHeight || image.height;
    if (!srcW || !srcH) return "#888888";
    var scale = Math.min(1, MASK_MAX / Math.max(srcW, srcH));
    var w = Math.max(1, Math.round(srcW * scale));
    var h = Math.max(1, Math.round(srcH * scale));
    var canvas = makeCanvas(w, h);
    var ctx = canvas.getContext("2d", { willReadFrequently: true });
    if (!ctx) return "#888888";
    ctx.drawImage(image, 0, 0, w, h);
    var data = ctx.getImageData(0, 0, w, h).data;
    var r = 0, g = 0, b = 0, n = 0;
    function alphaAt(x, y) {
      if (x < 0 || y < 0 || x >= w || y >= h) return 0;
      return data[(y * w + x) * 4 + 3];
    }
    for (var y = 0; y < h; y++) {
      for (var x = 0; x < w; x++) {
        var i = (y * w + x) * 4;
        if (data[i + 3] < CUTOFF) continue;
        if (alphaAt(x - 1, y) >= CUTOFF && alphaAt(x + 1, y) >= CUTOFF &&
            alphaAt(x, y - 1) >= CUTOFF && alphaAt(x, y + 1) >= CUTOFF) continue;
        r += data[i];
        g += data[i + 1];
        b += data[i + 2];
        n++;
      }
    }
    if (!n) return "#888888";
    function hex(v) {
      var c = Math.round(v / n);
      c = Math.round(c + (255 - c) * 0.28);
      return ("0" + c.toString(16)).slice(-2);
    }
    return "#" + hex(r) + hex(g) + hex(b);
  }

  function splitLidGroups(geometry) {
    var next = [];
    geometry.groups.forEach(function (group) {
      if (group.materialIndex === 0) {
        var half = group.count / 2;
        next.push({ start: group.start, count: half, materialIndex: 0 });
        next.push({ start: group.start + half, count: half, materialIndex: 1 });
      } else {
        next.push({ start: group.start, count: group.count, materialIndex: 2 });
      }
    });
    geometry.clearGroups();
    next.forEach(function (group) {
      geometry.addGroup(group.start, group.count, group.materialIndex);
    });
  }

  function start(opts) {
    var host = opts && opts.host;
    if (!host) return function () {};
    var w = Math.max(1, opts.w || host.clientWidth || 1);
    var h = Math.max(1, opts.h || host.clientHeight || 1);
    var url = opts.url || "";
    var key = opts.key || "";
    var lk = lookOf(opts.look);
    var dead = false;
    var raf = 0;
    var renderer = null;
    var scene = null;
    var camera = null;
    var block = null;
    var THREE = null;
    var image = null;
    var traced = null;
    var capTex = null;
    var backTex = null;
    var last = 0;
    var canvas = document.createElement("canvas");
    canvas.className = "spin-fx";
    canvas.style.cssText = "position:absolute;left:0;top:0;width:100%;height:100%;pointer-events:none;display:block";
    host.appendChild(canvas);

    function savePose() {
      if (!key || !block) return;
      pose[key] = { x: block.rotation.x, y: block.rotation.y, z: block.rotation.z };
    }

    function restorePose() {
      if (!block) return;
      var p = key && pose[key];
      if (opts.reset || !p) {
        block.rotation.set(0, 0, 0);
        if (key) pose[key] = { x: 0, y: 0, z: 0 };
        return;
      }
      block.rotation.set(p.x, p.y, p.z);
    }

    function disposeBlock() {
      if (!block || !scene) return;
      scene.remove(block);
      if (block.geometry) block.geometry.dispose();
      var mats = block.material;
      if (mats) {
        (Array.isArray(mats) ? mats : [mats]).forEach(function (m) {
          if (m && m.dispose) m.dispose();
        });
      }
      block = null;
    }

    function disposeTex() {
      if (capTex) { capTex.dispose(); capTex = null; }
      if (backTex) { backTex.dispose(); backTex = null; }
    }

    function frameCamera() {
      if (!camera || !block || !THREE) return;
      var box = new THREE.Box3().setFromObject(block);
      var size = box.getSize(new THREE.Vector3());
      var radius = 0.5 * Math.hypot(size.x, size.y, size.z);
      camera.aspect = w / Math.max(h, 1);
      camera.position.z = Math.max(1.6, radius / Math.sin(THREE.MathUtils.degToRad(20)) * 1.05);
      camera.updateProjectionMatrix();
    }

    function shapeFromLoops(packed, item) {
      var srcW = packed.srcW;
      var srcH = packed.srcH;
      var scale = Math.max(srcW, srcH);
      function toShape(loop, clockwise) {
        var mapped = loop.map(function (p) {
          var ix = p[0] / packed.w * srcW;
          var iy = p[1] / packed.h * srcH;
          return new THREE.Vector2(ix / scale, (srcH - iy) / scale);
        });
        var mappedArea = loopArea(mapped.map(function (v) { return [v.x, v.y]; }));
        if (clockwise ? mappedArea > 0 : mappedArea < 0) mapped.reverse();
        return mapped;
      }
      var shape = new THREE.Shape(toShape(item.outer, false));
      item.holes.forEach(function (hole) {
        shape.holes.push(new THREE.Path(toShape(hole, true)));
      });
      return shape;
    }

    function remapCapUVs(geometry, packed, depth) {
      var pos = geometry.attributes.position;
      var uv = geometry.attributes.uv;
      var srcW = packed.srcW;
      var srcH = packed.srcH;
      var scale = Math.max(srcW, srcH);
      for (var i = 0; i < pos.count; i++) {
        var z = pos.getZ(i);
        if (z > 0.0001 && z < depth - 0.0001) continue;
        uv.setXY(i, pos.getX(i) * scale / srcW, pos.getY(i) * scale / srcH);
      }
      uv.needsUpdate = true;
    }

    function makeTex(img, mirror) {
      var tex;
      if (mirror) {
        var c = makeCanvas(img.naturalWidth || img.width, img.naturalHeight || img.height);
        var ctx = c.getContext("2d");
        ctx.translate(c.width, 0);
        ctx.scale(-1, 1);
        ctx.drawImage(img, 0, 0);
        tex = new THREE.CanvasTexture(c);
      } else {
        tex = new THREE.Texture(img);
      }
      tex.magFilter = THREE.NearestFilter;
      tex.minFilter = THREE.NearestFilter;
      tex.generateMipmaps = false;
      tex.colorSpace = THREE.SRGBColorSpace;
      tex.needsUpdate = true;
      return tex;
    }

    function rebuild() {
      if (!THREE || !image || !scene) return;
      if (!traced) traced = contoursFromImage(image);
      if (!traced.shapes.length) {
        disposeBlock();
        return;
      }
      var depth = lk.thickness / 100;
      var geometry;
      try {
        var shapes = traced.shapes.map(function (item) {
          return shapeFromLoops(traced.packed, item);
        });
        geometry = new THREE.ExtrudeGeometry(shapes, {
          depth: depth,
          bevelEnabled: false,
          curveSegments: 1,
          steps: 1,
        });
        remapCapUVs(geometry, traced.packed, depth);
        splitLidGroups(geometry);
        geometry.computeBoundingBox();
        geometry.center();
      } catch (err) {
        if (geometry) geometry.dispose();
        disposeBlock();
        return;
      }
      if (!capTex) capTex = makeTex(image, false);
      if (!backTex) backTex = makeTex(image, true);
      var backMat = new THREE.MeshBasicMaterial({
        map: backTex, transparent: true, alphaTest: CUTOFF / 255, side: THREE.FrontSide,
      });
      var capMat = new THREE.MeshBasicMaterial({
        map: capTex, transparent: true, alphaTest: CUTOFF / 255, side: THREE.FrontSide,
      });
      var sideMat = new THREE.MeshLambertMaterial({
        color: sampleSideColor(image), side: THREE.FrontSide,
      });
      var prev = block ? { x: block.rotation.x, y: block.rotation.y, z: block.rotation.z } : null;
      disposeBlock();
      block = new THREE.Mesh(geometry, [backMat, capMat, sideMat]);
      if (prev) block.rotation.set(prev.x, prev.y, prev.z);
      else restorePose();
      scene.add(block);
      frameCamera();
    }

    function tick(now) {
      if (dead) return;
      raf = requestAnimationFrame(tick);
      var dt = last ? Math.min(0.05, (now - last) / 1000) : 0;
      last = now;
      if (block) {
        var r = rates(lk);
        block.rotation.x += r.x * dt;
        block.rotation.y += r.y * dt;
        block.rotation.z += r.z * dt;
        savePose();
      }
      if (renderer && scene && camera) renderer.render(scene, camera);
    }

    function boot() {
      return loadThree().then(function (mod) {
        if (dead) return;
        THREE = mod;
        renderer = new THREE.WebGLRenderer({ canvas: canvas, antialias: true, alpha: true });
        renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5));
        renderer.outputColorSpace = THREE.SRGBColorSpace;
        renderer.setClearColor(0x000000, 0);
        renderer.setSize(w, h, false);
        scene = new THREE.Scene();
        camera = new THREE.PerspectiveCamera(40, w / Math.max(h, 1), 0.1, 20);
        camera.position.set(0, 0, 2.6);
        scene.add(new THREE.AmbientLight(0xffffff, 0.72));
        var keyLight = new THREE.DirectionalLight(0xffffff, 1.05);
        keyLight.position.set(1.4, 1.8, 2.2);
        scene.add(keyLight);
        if (!url) return;
        return new Promise(function (resolve, reject) {
          var img = new Image();
          img.onload = function () { resolve(img); };
          img.onerror = reject;
          img.src = url;
        }).then(function (img) {
          if (dead) return;
          image = img;
          traced = null;
          disposeTex();
          rebuild();
        });
      }).catch(function () {});
    }

    boot();
    raf = requestAnimationFrame(tick);

    function stop() {
      if (dead) return;
      savePose();
      dead = true;
      if (raf) cancelAnimationFrame(raf);
      disposeBlock();
      disposeTex();
      if (renderer) {
        renderer.dispose();
        renderer.forceContextLoss();
        renderer = null;
      }
      if (canvas.parentNode) canvas.parentNode.removeChild(canvas);
    }

    stop.setLook = function (next) {
      var prevT = lk.thickness;
      lk = lookOf(next);
      if (lk.thickness !== prevT) rebuild();
    };
    stop.resetPose = function () {
      if (!block) {
        if (key) pose[key] = { x: 0, y: 0, z: 0 };
        return;
      }
      block.rotation.set(0, 0, 0);
      if (key) pose[key] = { x: 0, y: 0, z: 0 };
    };
    stop.setSize = function (nw, nh) {
      w = Math.max(1, nw || 1);
      h = Math.max(1, nh || 1);
      if (renderer) renderer.setSize(w, h, false);
      frameCamera();
    };
    stop.url = url;
    stop.w = w;
    stop.h = h;
    return stop;
  }

  window.heshSpin = { start: start, load: loadThree };
})();
