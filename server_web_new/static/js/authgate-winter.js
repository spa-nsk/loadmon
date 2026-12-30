(function () {
  var canvas = document.getElementById('winterSky');
  if (!canvas) return;
  var ctx = canvas.getContext('2d');
  var reduce = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var flakes = [], dust = [], gusts = [], stars = [];
  var t0 = performance.now(), last = t0;
  var w = 0, h = 0, dpr = 1, focal = 420;
  var speed = 1.65;

  function rand(a, b) { return a + Math.random() * (b - a); }
  function clamp(v, a, b) { return v < a ? a : v > b ? b : v; }

  function addSeg(segs, x1, y1, x2, y2, thick) {
    segs.push([x1, y1, x2, y2, thick || 1]);
  }

  function branch(segs, x, y, ang, len, depth, thick) {
    if (depth <= 0 || len < 0.045) return;
    var x2 = x + Math.cos(ang) * len;
    var y2 = y + Math.sin(ang) * len;
    addSeg(segs, x, y, x2, y2, thick);
    var side = len * (depth > 2 ? 0.42 : 0.34);
    branch(segs, x + Math.cos(ang) * len * 0.38, y + Math.sin(ang) * len * 0.38, ang - Math.PI / 3, side, depth - 1, thick * 0.72);
    branch(segs, x + Math.cos(ang) * len * 0.38, y + Math.sin(ang) * len * 0.38, ang + Math.PI / 3, side, depth - 1, thick * 0.72);
    branch(segs, x + Math.cos(ang) * len * 0.62, y + Math.sin(ang) * len * 0.62, ang - Math.PI / 3, side * 0.72, depth - 1, thick * 0.62);
    branch(segs, x + Math.cos(ang) * len * 0.62, y + Math.sin(ang) * len * 0.62, ang + Math.PI / 3, side * 0.72, depth - 1, thick * 0.62);
    if (depth > 2) {
      branch(segs, x + Math.cos(ang) * len * 0.82, y + Math.sin(ang) * len * 0.82, ang - Math.PI / 3, side * 0.42, depth - 2, thick * 0.5);
      branch(segs, x + Math.cos(ang) * len * 0.82, y + Math.sin(ang) * len * 0.82, ang + Math.PI / 3, side * 0.42, depth - 2, thick * 0.5);
    }
    branch(segs, x2, y2, ang, len * 0.28, depth - 2, thick * 0.55);
  }

  function hexPlate(segs, r, ridges) {
    var i, a, a2;
    for (i = 0; i < 6; i++) {
      a = i * Math.PI / 3;
      a2 = (i + 1) * Math.PI / 3;
      addSeg(segs, Math.cos(a) * r, Math.sin(a) * r, Math.cos(a2) * r, Math.sin(a2) * r, 1.2);
      if (ridges) {
        addSeg(segs, 0, 0, Math.cos(a) * r, Math.sin(a) * r, 0.7);
        addSeg(segs, Math.cos(a) * r * 0.5, Math.sin(a) * r * 0.5,
          Math.cos(a + Math.PI / 6) * r * 0.46, Math.sin(a + Math.PI / 6) * r * 0.46, 0.55);
      }
    }
  }

  function makeCrystal(kind) {
    var segs = [], i, a;
    if (kind === 'plate') {
      hexPlate(segs, 0.34, true);
      hexPlate(segs, 0.62, true);
      hexPlate(segs, 0.92, false);
      for (i = 0; i < 6; i++) {
        a = i * Math.PI / 3;
        branch(segs, Math.cos(a) * 0.92, Math.sin(a) * 0.92, a, 0.22, 2, 0.7);
      }
      return segs;
    }
    if (kind === 'stellar') {
      hexPlate(segs, 0.16, true);
      for (i = 0; i < 6; i++) {
        a = i * Math.PI / 3;
        branch(segs, 0, 0, a, 1.02, 3, 1.15);
        addSeg(segs, Math.cos(a) * 0.22, Math.sin(a) * 0.22,
          Math.cos(a + Math.PI / 6) * 0.18, Math.sin(a + Math.PI / 6) * 0.18, 0.5);
      }
      return segs;
    }
    if (kind === 'fern') {
      hexPlate(segs, 0.12, true);
      for (i = 0; i < 6; i++) branch(segs, 0, 0, i * Math.PI / 3, 1.08, 4, 1.05);
      return segs;
    }
    hexPlate(segs, 0.2, true);
    hexPlate(segs, 0.38, false);
    for (i = 0; i < 6; i++) {
      a = i * Math.PI / 3;
      branch(segs, 0, 0, a, 1.0, 3, 1.2);
      branch(segs, Math.cos(a) * 0.38, Math.sin(a) * 0.38, a + Math.PI / 6, 0.16, 1, 0.45);
    }
    return segs;
  }

  var kinds = [makeCrystal('dendrite'), makeCrystal('fern'), makeCrystal('stellar'), makeCrystal('plate')];
  var starTemps = [
    [255, 168, 92],
    [255, 196, 120],
    [255, 214, 150],
    [255, 228, 186],
    [255, 240, 214],
    [255, 248, 236],
    [232, 236, 255],
    [198, 214, 255]
  ];

  function spawnFlake(atTop) {
    var z = rand(0.5, 7.6);
    var near = z < 2.15;
    return {
      x: rand(-0.18, 1.18) * w,
      y: atTop ? rand(-90, -10) : rand(-50, h + 40),
      z: z,
      vx: rand(-22, 36),
      vy: rand(26, 68) * (near ? 1.18 : 0.7),
      vz: rand(-0.24, 0.3),
      rx: rand(0, Math.PI * 2),
      ry: rand(0, Math.PI * 2),
      rz: rand(0, Math.PI * 2),
      wx: rand(-1.8, 1.8),
      wy: rand(-2.4, 2.4),
      wz: rand(-1.2, 1.2),
      size: rand(near ? 18 : 8, near ? 38 : 20),
      kind: kinds[(Math.random() * kinds.length) | 0],
      phase: rand(0, Math.PI * 2),
      flutter: rand(0.9, 2.3),
      mass: rand(0.7, 1.45)
    };
  }

  function spawnDust() {
    return { x: rand(0, w), y: rand(0, h), z: rand(0.35, 6.6), vx: rand(56, 220), vy: rand(44, 160), r: rand(0.5, 1.7) };
  }

  function resize() {
    dpr = Math.min(window.devicePixelRatio || 1, 2);
    w = Math.max(1, window.innerWidth);
    h = Math.max(1, window.innerHeight);
    canvas.width = Math.round(w * dpr);
    canvas.height = Math.round(h * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    focal = Math.max(280, h * 0.78);
    var n = Math.round(clamp(w * h / 4600, 80, 220));
    var d = Math.round(clamp(w * h / 1900, 130, 420));
    var i, temp;
    flakes = []; dust = []; gusts = []; stars = [];
    for (i = 0; i < n; i++) flakes.push(spawnFlake(false));
    for (i = 0; i < d; i++) dust.push(spawnDust());
    for (i = 0; i < 5; i++) gusts.push({ y: rand(0, h), amp: rand(16, 42), speed: rand(0.48, 1.15), phase: rand(0, 6) });
    for (i = 0; i < Math.round(clamp(w * h / 2800, 70, 200)); i++) {
      temp = starTemps[(Math.random() * starTemps.length) | 0];
      stars.push({
        x: Math.random() * w,
        y: Math.random() * h * 0.78,
        r: rand(0.35, 1.35),
        a: rand(0.28, 0.92),
        tw: rand(0.5, 1.9),
        p: rand(0, 6),
        rgb: temp
      });
    }
  }

  function rot3(x, y, z, rx, ry, rz) {
    var cx = Math.cos(rx), sx = Math.sin(rx);
    var cy = Math.cos(ry), sy = Math.sin(ry);
    var cz = Math.cos(rz), sz = Math.sin(rz);
    var y1 = y * cx - z * sx, z1 = y * sx + z * cx;
    var x2 = x * cy + z1 * sy, z2 = -x * sy + z1 * cy;
    return [x2 * cz - y1 * sz, x2 * sz + y1 * cz, z2];
  }

  function project(x, y, z) {
    var s = focal / (focal + z * 70);
    return [w * 0.5 + x * s, h * 0.42 + y * s, s];
  }

  function windAt(time, y) {
    var g = 52 + Math.sin(time * 0.52) * 30 + Math.sin(time * 0.17 + 1.7) * 18, i, band;
    for (i = 0; i < gusts.length; i++) {
      band = gusts[i];
      g += Math.sin(time * band.speed + band.phase + y * 0.01) * band.amp * 0.22;
    }
    return g;
  }

  function drawSky(time) {
    var g = ctx.createLinearGradient(0, 0, 0, h);
    g.addColorStop(0, '#000104');
    g.addColorStop(0.45, '#02060c');
    g.addColorStop(0.8, '#040910');
    g.addColorStop(1, '#070d16');
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, w, h);

    var haze = ctx.createRadialGradient(w * 0.72, h * 0.18, 10, w * 0.72, h * 0.18, w * 0.55);
    haze.addColorStop(0, 'rgba(40, 70, 110, 0.07)');
    haze.addColorStop(1, 'rgba(40, 70, 110, 0)');
    ctx.fillStyle = haze;
    ctx.fillRect(0, 0, w, h);

    var i, s, tw, c;
    for (i = 0; i < stars.length; i++) {
      s = stars[i];
      tw = reduce ? s.a : s.a * (0.62 + 0.38 * Math.sin(time * s.tw + s.p));
      c = s.rgb;
      ctx.fillStyle = 'rgba(' + c[0] + ',' + c[1] + ',' + c[2] + ',' + tw + ')';
      ctx.beginPath();
      ctx.arc(s.x, s.y, s.r, 0, Math.PI * 2);
      ctx.fill();
      if (s.r > 1.05) {
        ctx.fillStyle = 'rgba(' + c[0] + ',' + c[1] + ',' + c[2] + ',' + (tw * 0.22) + ')';
        ctx.beginPath();
        ctx.arc(s.x, s.y, s.r * 2.4, 0, Math.PI * 2);
        ctx.fill();
      }
    }

    ctx.save();
    ctx.globalAlpha = 0.045;
    ctx.fillStyle = '#8fb4cc';
    for (i = 0; i < gusts.length; i++) {
      var gy = (gusts[i].y + time * 26) % (h + 80) - 40;
      var gx = ((time * 104 + i * 90) % (w + 180)) - 90;
      ctx.beginPath();
      ctx.ellipse(gx, gy, 170, 16, -0.18, 0, Math.PI * 2);
      ctx.fill();
    }
    ctx.restore();

    ctx.fillStyle = 'rgba(160, 190, 214, 0.06)';
    ctx.beginPath();
    ctx.moveTo(0, h);
    ctx.lineTo(0, h - 26);
    ctx.quadraticCurveTo(w * 0.25, h - 46, w * 0.5, h - 28);
    ctx.quadraticCurveTo(w * 0.78, h - 12, w, h - 34);
    ctx.lineTo(w, h);
    ctx.closePath();
    ctx.fill();
  }

  function drawFlake(f) {
    var p = project(f.x - w * 0.5, f.y - h * 0.42, f.z);
    var scale = f.size * p[2];
    if (scale < 1.3) return;
    var thick = Math.max(0.4, 1.05 * p[2]);
    var segs = f.kind, i, a, b, pa, pb, fade, alpha;
    var nrm = rot3(0, 0, 1, f.rx, f.ry, f.rz);
    fade = clamp(1.18 - f.z / 8.3, 0.2, 1);
    alpha = fade * (0.52 + 0.48 * Math.abs(nrm[2]));
    ctx.save();
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';
    ctx.strokeStyle = 'rgba(232, 244, 255,' + alpha + ')';
    ctx.shadowColor = 'rgba(170, 214, 240, 0.38)';
    ctx.shadowBlur = scale > 14 ? 7 : 2;
    for (i = 0; i < segs.length; i++) {
      a = rot3(segs[i][0] * scale, segs[i][1] * scale, 0, f.rx, f.ry, f.rz);
      b = rot3(segs[i][2] * scale, segs[i][3] * scale, 0, f.rx, f.ry, f.rz);
      pa = project(f.x - w * 0.5 + a[0], f.y - h * 0.42 + a[1], f.z + a[2] / 70);
      pb = project(f.x - w * 0.5 + b[0], f.y - h * 0.42 + b[1], f.z + b[2] / 70);
      ctx.lineWidth = thick * segs[i][4];
      ctx.beginPath();
      ctx.moveTo(pa[0], pa[1]);
      ctx.lineTo(pb[0], pb[1]);
      ctx.stroke();
    }
    if (Math.abs(nrm[2]) > 0.32 && scale > 9) {
      ctx.fillStyle = 'rgba(255,255,255,' + (0.2 * alpha) + ')';
      ctx.beginPath();
      ctx.arc(p[0], p[1], scale * 0.1, 0, Math.PI * 2);
      ctx.fill();
    }
    ctx.restore();
  }

  function step(now) {
    var dt = Math.min(0.033, (now - last) / 1000) * speed;
    last = now;
    var time = (now - t0) / 1000;
    var i, f, d, wind, drag, dp;
    drawSky(time);

    if (!reduce) {
      for (i = 0; i < dust.length; i++) {
        d = dust[i];
        wind = windAt(time, d.y);
        d.x += (d.vx + wind) * dt * (1.1 - d.z * 0.08);
        d.y += d.vy * dt * (1.05 - d.z * 0.06);
        if (d.x > w + 8 || d.y > h + 8) {
          d.x = rand(-20, w * 0.3);
          d.y = rand(-30, h * 0.4);
        }
      }
      for (i = 0; i < flakes.length; i++) {
        f = flakes[i];
        wind = windAt(time, f.y);
        drag = 1.6 / f.mass;
        f.vx += ((wind / f.mass) - f.vx) * drag * dt;
        f.vy += ((42 + f.size * 0.95) / f.mass - f.vy) * 1.1 * dt;
        f.vx += Math.sin(time * f.flutter + f.phase) * 26 * dt;
        f.x += f.vx * dt;
        f.y += f.vy * dt;
        f.z += f.vz * dt;
        f.rx += f.wx * dt;
        f.ry += f.wy * dt;
        f.rz += f.wz * dt;
        if (f.y > h + 50 || f.x > w + 80 || f.x < -80 || f.z < 0.35 || f.z > 8.2) flakes[i] = spawnFlake(true);
      }
    }

    ctx.save();
    ctx.fillStyle = 'rgba(214, 232, 245, 0.58)';
    for (i = 0; i < dust.length; i++) {
      d = dust[i];
      dp = project(d.x - w * 0.5, d.y - h * 0.42, d.z);
      ctx.globalAlpha = clamp(0.85 - d.z * 0.1, 0.15, 0.8);
      ctx.beginPath();
      ctx.arc(dp[0], dp[1], Math.max(0.4, d.r * dp[2]), 0, Math.PI * 2);
      ctx.fill();
    }
    ctx.restore();

    flakes.sort(function (a, b) { return b.z - a.z; });
    for (i = 0; i < flakes.length; i++) drawFlake(flakes[i]);
    if (!reduce) requestAnimationFrame(step);
  }

  window.addEventListener('resize', function () {
    resize();
    if (reduce) step(performance.now());
  });
  resize();
  requestAnimationFrame(step);
})();
