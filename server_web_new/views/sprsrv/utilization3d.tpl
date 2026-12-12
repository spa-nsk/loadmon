<style>
    .u3d-wrap { position: relative; }
    .u3d-stage { width: 100%; height: 72vh; min-height: 480px; border: 1px solid var(--bs-border-color); border-radius: .6rem; overflow: hidden; background: radial-gradient(ellipse at 50% 20%, #26303f 0%, #10141b 65%, #080a0e 100%); }
    .u3d-stage canvas { display:block; width:100%; height:100%; }
    .u3d-toolbar { display:flex; flex-wrap:wrap; gap:.4rem; align-items:center; margin-bottom:.5rem; }
    .u3d-toolbar .form-select, .u3d-toolbar .form-range { max-width: 260px; }
    .u3d-toolbar .form-range { min-width: 180px; }
    .u3d-legend { display:flex; gap:.65rem; flex-wrap:wrap; font-size:.8rem; color:var(--bs-secondary-color); }
    .u3d-legend i { display:inline-block; width:10px; height:10px; border-radius:2px; margin-right:.25rem; }
    .u3d-panel { position:absolute; right:10px; top:10px; width:270px; max-height:60%; overflow:auto; background:rgba(10,14,20,.82); color:#dbe3ef; border:1px solid rgba(255,255,255,.12); border-radius:.5rem; padding:.6rem .7rem; font-size:.8rem; pointer-events:auto; z-index:3; }
    .u3d-panel[hidden] { display:none; }
    .u3d-panel-toggle { position:absolute; left:10px; top:10px; z-index:4; }
    .u3d-panel b { color:#fff; }
    .u3d-panel .u3d-row { margin:.2rem 0; }
    .u3d-tip { position:absolute; pointer-events:none; background:rgba(8,12,18,.94); color:#eaf0f8; border:1px solid rgba(255,255,255,.16); border-radius:.4rem; padding:.35rem .5rem; font-size:.78rem; display:none; z-index:5; white-space:nowrap; }
    .u3d-stats { display:flex; gap:.4rem; flex-wrap:wrap; font-size:.78rem; color:var(--bs-secondary-color); }
    .u3d-stats span { background:var(--bs-tertiary-bg); border:1px solid var(--bs-border-color); border-radius:1rem; padding:.15rem .55rem; }
    .u3d-clusters { display:grid; grid-template-columns:repeat(auto-fill,minmax(230px,1fr)); gap:.5rem; margin-top:.6rem; }
    .u3d-cluster-card { background:var(--bs-tertiary-bg); border:1px solid var(--bs-border-color); border-radius:.45rem; padding:.45rem .6rem; font-size:.8rem; }
    .u3d-cluster-card b { color:var(--bs-emphasis-color); }
</style>

<div class="hero-text mb-2">
    <h2>3D-утилизация виртуальной инфраструктуры</h2>
    <div class="text-muted">Гибрид физических шкафов площадки и логического уровня «кластер → ESXi-хост → VM». Режимы: детальные данные за 3 суток и суточные агрегаты.</div>
</div>

<div class="u3d-toolbar">
    <div class="btn-group btn-group-sm" role="group" id="u3dMode">
        <button type="button" class="btn btn-outline-primary active" data-mode="3d">3 суток</button>
        <button type="button" class="btn btn-outline-primary" data-mode="daily">Суточный</button>
    </div>
    <select id="u3dSite" class="form-select form-select-sm"></select>
    <select id="u3dMetric" class="form-select form-select-sm">
        <option value="cpu">CPU</option>
        <option value="mem">RAM</option>
        <option value="disk">Диск</option>
    </select>
    <label class="small text-muted mb-0" for="u3dTime">Таймлайн</label>
    <input type="range" class="form-range" id="u3dTime" min="0" max="0" value="0" step="1">
    <span class="small text-muted" id="u3dTimeLabel">—</span>
    <button class="btn btn-sm btn-outline-secondary" id="u3dRefresh" type="button">Обновить</button>
    <span class="small text-muted" id="u3dStatus">загрузка…</span>
</div>
<div class="u3d-legend mb-2">
    <span><i style="background:#2fb344"></i>&lt; 60%</span>
    <span><i style="background:#f59f00"></i>60–85%</span>
    <span><i style="background:#e64980"></i>&gt; 85%</span>
    <span>Колонна хоста — высота по выбранной метрике; кубы VM — vCPU/RAM/диск.</span>
</div>
<div class="u3d-stats mb-2" id="u3dStats"></div>

<div class="u3d-wrap">
    <div class="u3d-stage" id="u3dStage"></div>
    <button type="button" class="btn btn-sm btn-outline-light u3d-panel-toggle" id="u3dPanelToggle">Панель</button>
    <div class="u3d-panel" id="u3dPanel">Выберите кластер/хост/VM.</div>
    <div class="u3d-tip" id="u3dTip"></div>
</div>
<div class="u3d-clusters" id="u3dClusterList"></div>

<script src="/static/js/three.min.js?v={{.StaticVer}}"></script>
<script>
(function () {
    'use strict';
    var stage = document.getElementById('u3dStage');
    if (!stage || !window.THREE) { stage.innerHTML = '<div class="p-4 text-muted">three.js не загружен</div>'; return; }
    var THREE = window.THREE;

    var state = { mode: '3d', metric: 'cpu', site: '', data: null, series: [], timeIndex: 0, timer: null };
    var scene, camera, renderer, root, raycaster, pointer = new THREE.Vector2(), objects = [];
    var selected = null;

    function metricOf(o) {
        if (!o) return 0;
        if (state.metric === 'mem') return Number(o.memPct || 0);
        if (state.metric === 'disk') return Number(o.diskPct || 0);
        return Number(o.cpuPct || 0);
    }
    function colorFor(pct) {
        if (pct >= 85) return 0xe64980;
        if (pct >= 60) return 0xf59f00;
        return 0x2fb344;
    }
    function fmt(v, d) { return (Number.isFinite(Number(v)) ? Number(v).toFixed(d == null ? 1 : d) : '—'); }

    function animate() {
        requestAnimationFrame(animate);
        if (renderer && scene && camera) renderer.render(scene, camera);
    }

    function init() {
        scene = new THREE.Scene();
        camera = new THREE.PerspectiveCamera(45, 1, 0.1, 5000);
        camera.position.set(28, 26, 34);
        renderer = new THREE.WebGLRenderer({ antialias: true, alpha: false });
        renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
        stage.appendChild(renderer.domElement);
        scene.add(new THREE.AmbientLight(0xffffff, 0.55));
        var d1 = new THREE.DirectionalLight(0xffffff, 0.8); d1.position.set(20, 40, 25); scene.add(d1);
        var d2 = new THREE.DirectionalLight(0x6ea8ff, 0.35); d2.position.set(-30, 15, -20); scene.add(d2);
        raycaster = new THREE.Raycaster();
        root = new THREE.Group(); scene.add(root);
        window.addEventListener('resize', resize);
        renderer.domElement.addEventListener('pointermove', onMove);
        renderer.domElement.addEventListener('pointerdown', onDown);
        renderer.domElement.addEventListener('wheel', function (e) {
            e.preventDefault();
            var f = e.deltaY > 0 ? 1.08 : 0.925;
            camera.position.multiplyScalar(f);
        }, { passive: false });
        resize();
        animate();
    }

    function resize() {
        if (!renderer) return;
        var w = stage.clientWidth || 800, h = stage.clientHeight || 480;
        camera.aspect = w / h; camera.updateProjectionMatrix();
        renderer.setSize(w, h, false);
    }

    var orbit = { down: false, x: 0, y: 0, theta: 0.72, phi: 0.62, r: 48, target: new THREE.Vector3(0, 2, 0) };
    function updateCamera() {
        camera.position.x = orbit.target.x + Math.sin(orbit.theta) * Math.cos(orbit.phi) * orbit.r;
        camera.position.y = orbit.target.y + Math.sin(orbit.phi) * orbit.r;
        camera.position.z = orbit.target.z + Math.cos(orbit.theta) * Math.cos(orbit.phi) * orbit.r;
        camera.lookAt(orbit.target);
    }
    function onDown(e) { orbit.down = true; orbit.x = e.clientX; orbit.y = e.clientY; }
    function onMove(e) {
        if (orbit.down) {
            var dx = e.clientX - orbit.x, dy = e.clientY - orbit.y;
            orbit.theta -= dx * 0.008;
            orbit.phi = Math.max(0.12, Math.min(1.42, orbit.phi + dy * 0.006));
            orbit.x = e.clientX; orbit.y = e.clientY;
            updateCamera();
            return;
        }
        var rect = renderer.domElement.getBoundingClientRect();
        pointer.x = ((e.clientX - rect.left) / rect.width) * 2 - 1;
        pointer.y = -((e.clientY - rect.top) / rect.height) * 2 + 1;
        raycaster.setFromCamera(pointer, camera);
        var hit = raycaster.intersectObjects(objects, false)[0];
        var tip = document.getElementById('u3dTip');
        if (hit && hit.object.userData && hit.object.userData.info) {
            var d = hit.object.userData.info;
            tip.style.display = 'block';
            tip.style.left = (e.clientX - rect.left + 12) + 'px';
            tip.style.top = (e.clientY - rect.top + 12) + 'px';
            tip.innerHTML = d.html;
        } else {
            tip.style.display = 'none';
        }
    }
    window.addEventListener('pointerup', function () { orbit.down = false; });
    window.addEventListener('mousemove', function (e) { if (orbit.down) onMove(e); });

    function clearRoot() {
        while (root.children.length) {
            var c = root.children.pop();
            if (c.geometry) c.geometry.dispose();
            if (c.material) c.material.dispose();
        }
        objects = [];
    }

    function addBox(w, h, d, x, y, z, color, opacity) {
        var mat = new THREE.MeshStandardMaterial({ color: color, roughness: 0.55, metalness: 0.15, transparent: opacity != null && opacity < 1, opacity: opacity == null ? 1 : opacity });
        var mesh = new THREE.Mesh(new THREE.BoxGeometry(w, h, d), mat);
        mesh.position.set(x, y, z);
        root.add(mesh);
        return mesh;
    }

    function buildScene() {
        clearRoot();
        var data = state.data;
        if (!data || !data.sites || !data.sites.length) {
            document.getElementById('u3dPanel').textContent = 'Нет данных за выбранный период.';
            return;
        }
        var site = data.sites.filter(function (s) { return s.name === state.site; })[0] || data.sites[0];
        state.site = site.name;
        var siteSel = document.getElementById('u3dSite');
        if (siteSel.value !== site.name) siteSel.value = site.name;

        // Физический слой: шкафы. Если координаты не заданы — сетка.
        var racks = site.racks || [];
        var needed = Math.max(1, racks.length);
        var cols = Math.max(1, Math.ceil(Math.sqrt(needed)));
        var rackPos = {};
        racks.forEach(function (r, i) {
            var x = (r.mapX >= 0 && r.mapY >= 0) ? r.mapX * 1.6 : (i % cols) * 3.2 - cols * 1.6;
            var z = (r.mapX >= 0 && r.mapY >= 0) ? r.mapY * 1.6 : Math.floor(i / cols) * 2.4 - Math.ceil(needed / cols) * 1.2;
            rackPos[r.id] = { x: x, z: z };
            var h = Math.max(2, (r.uHeight || 42) / 10);
            var m = addBox(1.7, h, 1.7, x, h / 2, z, 0x4b5563, 0.55);
            m.userData.info = { html: '<b>Шкаф ' + r.name + '</b><br>юнитов: ' + (r.uHeight || '—') };
            objects.push(m);
        });

        // Логический слой: кластеры, хосты, VM.
        var clusters = site.clusters || [];
        clusters.forEach(function (cl, ci) {
            var anchor = { x: 0, z: 0 };
            var hp = (cl.hosts || []).map(function (h) { return rackPos[h.rackId]; }).filter(Boolean);
            if (hp.length) {
                anchor.x = hp.reduce(function (a, p) { return a + p.x; }, 0) / hp.length;
                anchor.z = hp.reduce(function (a, p) { return a + p.z; }, 0) / hp.length;
            } else {
                anchor.x = (ci - (clusters.length - 1) / 2) * 7;
                anchor.z = -7;
            }
            // Платформа кластера.
            var plat = addBox(5.4, 0.35, 4.2, anchor.x, 3.3, anchor.z, 0x233047, 0.9);
            plat.userData.info = { html: '<b>' + cl.name + '</b><br>ядра: ' + cl.cores + ' · RAM: ' + fmt(cl.ramGb, 0) + ' ГБ · диск: ' + fmt(cl.diskGb, 0) + ' ГБ<br>CPU ' + fmt(cl.cpuPct) + '% · RAM ' + fmt(cl.memPct) + '% · диск ' + fmt(cl.diskPct) + '%' };
            objects.push(plat);
            var cLabel = makeLabel(cl.name + ' · ' + cl.cores + 'C / ' + fmt(cl.ramGb, 0) + 'G');
            cLabel.position.set(anchor.x, 4.2, anchor.z);
            root.add(cLabel);

            (cl.hosts || []).forEach(function (h, hi) {
                var n = Math.max(1, (cl.hosts || []).length);
                var hx = anchor.x + ((hi - (n - 1) / 2) * 1.05);
                var hz = anchor.z + 1.1;
                var pct = metricOf(h);
                var hh = 1.2 + Math.min(1, Math.max(0, pct / 100)) * 4.2;
                var col = addBox(0.55, hh, 0.55, hx, 3.5 + hh / 2, hz, colorFor(pct), 1);
                col.userData.info = { html: '<b>' + h.name + '</b><br>ядра: ' + h.cores + ' · RAM: ' + fmt(h.ramGb, 0) + ' ГБ<br>CPU ' + fmt(h.cpuPct) + '% · RAM ' + fmt(h.memPct) + '%<br>CPU ready: ' + fmt(h.cpuReadyMs) + ' мс · balloon: ' + fmt(h.balloonMb) + ' МБ · swap: ' + fmt(h.swapMb) + ' МБ' };
                objects.push(col);

                (h.vms || []).forEach(function (vm, vi) {
                    var nv = Math.max(1, (h.vms || []).length);
                    var ang = (vi / nv) * Math.PI * 2;
                    var rad = 0.7 + (vi % 3) * 0.32;
                    var vx = hx + Math.cos(ang) * rad;
                    var vz = hz + Math.sin(ang) * rad;
                    var vp = metricOf(vm);
                    var sz = 0.1 + Math.min(0.42, (vm.vcpu || 1) * 0.035 + (vm.ramGb || 0) / 220);
                    var cube = addBox(sz, sz, sz, vx, 3.7 + sz / 2, vz, colorFor(vp), 0.95);
                    cube.userData.info = { html: '<b>VM ' + (vm.name || vm.id) + '</b><br>vCPU: ' + vm.vcpu + ' · RAM: ' + fmt(vm.ramGb, 0) + ' ГБ · диск: ' + fmt(vm.diskGb, 0) + ' ГБ<br>CPU ' + fmt(vm.cpuPct) + '% · RAM ' + fmt(vm.memPct) + '% · диск ' + fmt(vm.diskPct) + '%<br>ready ' + fmt(vm.cpuReadyMs) + ' мс · balloon ' + fmt(vm.balloonMb) + ' МБ · swap ' + fmt(vm.swapMb) + ' МБ' };
                    objects.push(cube);
                });
            });
        });

        // Автоматически вписываем логическую сцену в кадр: иначе при
        // сохранённых координатах площадки объекты могут оказаться за
        // пределами камеры (и страница выглядит пустой).
        if (root.children.length) {
            var box = new THREE.Box3().setFromObject(root);
            if (!box.isEmpty()) {
                var center = box.getCenter(new THREE.Vector3());
                var size = box.getSize(new THREE.Vector3());
                orbit.target.set(center.x, Math.max(1.5, center.y * 0.55), center.z);
                orbit.r = Math.max(8, Math.max(size.x, size.z, size.y) * 1.45);
            }
        }
        updateCamera();

        // Пол и сетка.
        var gw = Math.max(30, cols * 4.5);
        var floor = new THREE.Mesh(new THREE.PlaneGeometry(gw, gw), new THREE.MeshStandardMaterial({ color: 0x111821, roughness: 1 }));
        floor.rotation.x = -Math.PI / 2; floor.position.y = -0.02; root.add(floor);
        var grid = new THREE.GridHelper(gw, Math.round(gw / 2), 0x2e4057, 0x1c2838);
        grid.position.y = 0.01; root.add(grid);
        updateCamera();
        renderPanel(site);
        updateStats(site);
    }

    function makeLabel(text) {
        var c = document.createElement('canvas'); c.width = 512; c.height = 64;
        var x = c.getContext('2d'); x.fillStyle = 'rgba(8,12,18,.72)'; x.fillRect(0, 0, c.width, c.height);
        x.font = 'bold 24px sans-serif'; x.fillStyle = '#eaf2ff'; x.textAlign = 'center'; x.fillText(text, 256, 40);
        var tex = new THREE.CanvasTexture(c);
        var sp = new THREE.Sprite(new THREE.SpriteMaterial({ map: tex, transparent: true }));
        sp.scale.set(4.2, 0.52, 1);
        return sp;
    }

    function renderPanel(site) {
        var el = document.getElementById('u3dPanel');
        var html = '<b>' + site.name + '</b>';
        var clusters = site.clusters || [];
        clusters.forEach(function (cl) {
            html += '<div class="u3d-row" style="margin-top:.45rem"><b>' + cl.name + '</b><br>' +
                'ядра <b>' + cl.cores + '</b> · RAM <b>' + fmt(cl.ramGb, 0) + '</b> ГБ · диск <b>' + fmt(cl.diskGb, 0) + '</b> ГБ<br>' +
                'CPU ' + fmt(cl.cpuPct) + '% · RAM ' + fmt(cl.memPct) + '% · диск ' + fmt(cl.diskPct) + '%<br>' +
                'хостов: ' + (cl.hosts || []).length + ' · VM: ' + (cl.hosts || []).reduce(function (a, h) { return a + (h.vms || []).length; }, 0) + '</div>';
        });
        el.innerHTML = html || 'Нет кластеров.';

        var list = document.getElementById('u3dClusterList');
        if (list) {
            list.innerHTML = '';
            clusters.forEach(function (cl) {
                var card = document.createElement('div');
                card.className = 'u3d-cluster-card';
                card.innerHTML = '<b>' + cl.name + '</b> · хостов ' + (cl.hosts || []).length +
                    ' · VM ' + (cl.hosts || []).reduce(function (a, h) { return a + (h.vms || []).length; }, 0) +
                    '<br>ядра <b>' + cl.cores + '</b> · RAM <b>' + fmt(cl.ramGb, 0) + '</b> ГБ · диск <b>' + fmt(cl.diskGb, 0) + '</b> ГБ' +
                    '<br>CPU ' + fmt(cl.cpuPct) + '% · RAM ' + fmt(cl.memPct) + '% · диск ' + fmt(cl.diskPct) + '%';
                list.appendChild(card);
            });
        }
    }

    function updateStats(site) {
        var clusters = site.clusters || [];
        var hosts = clusters.reduce(function (a, c) { return a + (c.hosts || []).length; }, 0);
        var vms = clusters.reduce(function (a, c) { return a + (c.hosts || []).reduce(function (b, h) { return b + (h.vms || []).length; }, 0); }, 0);
        var cores = clusters.reduce(function (a, c) { return a + (c.cores || 0); }, 0);
        var ram = clusters.reduce(function (a, c) { return a + (c.ramGb || 0); }, 0);
        document.getElementById('u3dStats').innerHTML =
            '<span>Кластеров: <b>' + clusters.length + '</b></span>' +
            '<span>Хостов: <b>' + hosts + '</b></span>' +
            '<span>VM: <b>' + vms + '</b></span>' +
            '<span>Ядер: <b>' + cores + '</b></span>' +
            '<span>RAM: <b>' + fmt(ram, 0) + '</b> ГБ</span>';
    }

    function buildTimeline() {
        var all = {};
        (state.data.series || []).forEach(function (s) {
            (s.points || []).forEach(function (p) { all[p.t] = 1; });
        });
        var ts = Object.keys(all).map(Number).sort(function (a, b) { return a - b; });
        state.times = ts;
        var inp = document.getElementById('u3dTime');
        inp.max = Math.max(0, ts.length - 1);
        inp.value = Math.max(0, ts.length - 1);
        state.timeIndex = Number(inp.value);
        showTimelineValue();
    }

    function showTimelineValue() {
        var ts = state.times || [];
        var el = document.getElementById('u3dTimeLabel');
        if (!ts.length) { el.textContent = '—'; return; }
        var t = ts[Math.min(state.timeIndex, ts.length - 1)] * 1000;
        el.textContent = new Date(t).toLocaleString();
    }

    function applyTimeline() {
        var ts = state.times || [];
        if (!ts.length) return;
        var t = ts[Math.min(state.timeIndex, ts.length - 1)];
        (state.data.series || []).forEach(function (s) {
            var p = (s.points || []).filter(function (x) { return x.t <= t; }).pop();
            if (!p) return;
            (state.data.sites || []).forEach(function (site) {
                (site.clusters || []).forEach(function (cl) {
                    if (Number(cl.id) === Number(s.clusterId)) {
                        cl.cpuPct = p.cpu; cl.memPct = p.mem;
                    }
                });
            });
        });
        buildScene();
    }

    function load() {
        var status = document.getElementById('u3dStatus');
        status.textContent = 'загрузка…';
        var q = '?mode=' + encodeURIComponent(state.mode);
        fetch('/sprsrv/utilization3d/data' + q, { credentials: 'same-origin' })
            .then(function (r) { if (!r.ok) throw new Error('HTTP ' + r.status); return r.json(); })
            .then(function (data) {
                state.data = data;
                var sel = document.getElementById('u3dSite');
                sel.innerHTML = '';
                (data.sites || []).forEach(function (s) {
                    var o = document.createElement('option'); o.value = s.name; o.textContent = s.name; sel.appendChild(o);
                });
                if (!data.sites || !data.sites.length) { status.textContent = 'нет данных'; return; }
                if (!state.site || !data.sites.some(function (s) { return s.name === state.site; })) state.site = data.sites[0].name;
                sel.value = state.site;
                buildTimeline();
                buildScene();
                status.textContent = 'обновлено ' + new Date().toLocaleTimeString() + ' · ' + (state.mode === '3d' ? '3 суток' : 'суточные');
            })
            .catch(function (e) { status.textContent = 'ошибка: ' + e.message; });
    }

    init();
    document.querySelectorAll('#u3dMode button').forEach(function (b) {
        b.addEventListener('click', function () {
            document.querySelectorAll('#u3dMode button').forEach(function (x) { x.classList.remove('active'); });
            b.classList.add('active');
            state.mode = b.dataset.mode;
            state.site = '';
            load();
        });
    });
    document.getElementById('u3dSite').addEventListener('change', function (e) { state.site = e.target.value; buildScene(); });
    document.getElementById('u3dMetric').addEventListener('change', function (e) { state.metric = e.target.value; buildScene(); });
    document.getElementById('u3dTime').addEventListener('input', function (e) { state.timeIndex = Number(e.target.value); showTimelineValue(); applyTimeline(); });
    document.getElementById('u3dRefresh').addEventListener('click', load);
    document.getElementById('u3dPanelToggle').addEventListener('click', function () {
        var p = document.getElementById('u3dPanel');
        p.hidden = !p.hidden;
        this.textContent = p.hidden ? 'Показать панель' : 'Панель';
        resize();
    });
    load();
    state.timer = setInterval(load, 15000);
})();
</script>
