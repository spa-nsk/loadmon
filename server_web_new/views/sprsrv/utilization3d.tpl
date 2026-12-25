<style>
    .u3d-wrap { position: relative; }
    .u3d-stage { width: 100%; height: 72vh; min-height: 480px; border: 1px solid var(--bs-border-color); border-radius: .6rem; overflow: hidden; background: radial-gradient(ellipse at 50% 20%, #26303f 0%, #10141b 65%, #080a0e 100%); }
    .u3d-stage canvas { display:block; width:100%; height:100%; }
    .u3d-toolbar { display:flex; flex-wrap:wrap; gap:.4rem; align-items:center; margin-bottom:.5rem; }
    .u3d-progress { height:3px; background:var(--bs-tertiary-bg); border-radius:2px; margin:-.15rem 0 .45rem; overflow:hidden; }
    .u3d-progress[hidden] { display:none; }
    .u3d-progress i { display:block; width:35%; height:100%; background:#38bdf8; animation:u3dProgress 1.1s ease-in-out infinite; }
    @keyframes u3dProgress { from { transform:translateX(-100%); } to { transform:translateX(300%); } }
    .u3d-status-loading { color:#38bdf8; }
    .u3d-toolbar .form-select, .u3d-toolbar .form-range { max-width: 260px; }
    .u3d-toolbar .form-range { min-width: 180px; }
    .u3d-legend { display:flex; gap:.65rem; flex-wrap:wrap; font-size:.8rem; color:var(--bs-secondary-color); }
    .u3d-legend i { display:inline-block; width:10px; height:10px; border-radius:2px; margin-right:.25rem; }
    .u3d-panel { position:absolute; right:10px; top:10px; width:270px; max-height:60%; overflow:auto; background:rgba(10,14,20,.82); color:#dbe3ef; border:1px solid rgba(255,255,255,.12); border-radius:.5rem; padding:.6rem .7rem; font-size:.8rem; pointer-events:auto; z-index:3; }
    .u3d-panel[hidden] { display:none; }
    .u3d-panel-toggle { position:absolute; left:10px; top:10px; z-index:4; }
    .u3d-panel b { color:#fff; }
    .u3d-panel .u3d-row { margin:.2rem 0; }
    .u3d-labels { position:absolute; inset:0; pointer-events:none; z-index:2; overflow:hidden; }
    .u3d-label { position:absolute; transform:translate(-50%,-50%); color:#eaf2ff; background:rgba(8,12,18,.78); border:1px solid rgba(255,255,255,.14); border-radius:.25rem; padding:1px 5px; font-size:10px; line-height:1.25; white-space:nowrap; }
    .u3d-label.cluster { font-size:12px; font-weight:600; background:rgba(15,23,42,.9); }
    .u3d-label.host { font-size:9px; color:#cbd5e1; background:rgba(8,12,18,.55); }
    .u3d-label.value { font-size:9px; padding:0 3px; background:rgba(8,12,18,.65); }
    .u3d-tip { position:absolute; pointer-events:none; background:rgba(8,12,18,.94); color:#eaf0f8; border:1px solid rgba(255,255,255,.16); border-radius:.4rem; padding:.35rem .5rem; font-size:.78rem; display:none; z-index:5; white-space:nowrap; }
    .u3d-stats { display:flex; gap:.4rem; flex-wrap:wrap; font-size:.78rem; color:var(--bs-secondary-color); }
    .u3d-stats span { background:var(--bs-tertiary-bg); border:1px solid var(--bs-border-color); border-radius:1rem; padding:.15rem .55rem; }
    .u3d-clusters { display:grid; grid-template-columns:repeat(auto-fill,minmax(230px,1fr)); gap:.5rem; margin-top:.6rem; }
    .u3d-cluster-card { background:var(--bs-tertiary-bg); border:1px solid var(--bs-border-color); border-radius:.45rem; padding:.45rem .6rem; font-size:.8rem; }
    .u3d-cluster-card b { color:var(--bs-emphasis-color); }
    .u3d-vcenters { display:grid; grid-template-columns:repeat(5,minmax(0,1fr)); gap:.45rem; margin-bottom:.45rem; }
    @media (max-width: 1200px) { .u3d-vcenters { grid-template-columns:repeat(3,minmax(0,1fr)); } }
    @media (max-width: 800px) { .u3d-vcenters { grid-template-columns:repeat(2,minmax(0,1fr)); } }
    @media (max-width: 520px) { .u3d-vcenters { grid-template-columns:1fr; } }
    .u3d-vcenter-card { background:var(--bs-tertiary-bg); border:1px solid var(--bs-border-color); border-radius:.45rem; padding:.35rem .55rem; font-size:.78rem; }
    .u3d-vcenter-card b { color:var(--bs-emphasis-color); }
    .u3d-vcenter-card .badge { font-weight:500; }
    .u3d-vc-line { display:flex; align-items:center; gap:.35rem; white-space:nowrap; min-width:0; }
    .u3d-vc-line b { overflow:hidden; text-overflow:ellipsis; min-width:0; }
    .u3d-vc-line .badge { flex-shrink:0; }
    .u3d-sites { display:grid; grid-template-columns:repeat(5,minmax(0,1fr)); gap:.45rem; margin-bottom:.55rem; }
    @media (max-width: 1200px) { .u3d-sites { grid-template-columns:repeat(3,minmax(0,1fr)); } }
    @media (max-width: 800px) { .u3d-sites { grid-template-columns:repeat(2,minmax(0,1fr)); } }
    @media (max-width: 520px) { .u3d-sites { grid-template-columns:1fr; } }
    .u3d-site-card { background:var(--bs-tertiary-bg); border:1px solid var(--bs-border-color); border-radius:.45rem; padding:.35rem .55rem; font-size:.76rem; cursor:pointer; }
    .u3d-site-card.active { border-color:#38bdf8; box-shadow:0 0 0 1px #38bdf8 inset; }
    .u3d-site-card b { color:var(--bs-emphasis-color); }
    .u3d-thresholds { display:flex; gap:.6rem; flex-wrap:wrap; align-items:center; font-size:.76rem; color:var(--bs-secondary-color); margin-bottom:.45rem; }
    .u3d-thresholds input { width:58px; display:inline-block; padding:.1rem .25rem; font-size:.76rem; }
    .u3d-cards-view { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:.7rem; }
    @media (max-width: 900px) { .u3d-cards-view { grid-template-columns:1fr; } }
    .u3d-cards-view[hidden] { display:none; }
    .u3d-card2 { background:var(--bs-tertiary-bg); border:1px solid var(--bs-border-color); border-radius:.55rem; padding:.6rem .7rem; min-width:0; overflow:hidden; }
    .u3d-card2 h6 { margin:0 0 .25rem; font-size:.95rem; }
    .u3d-card-head { display:flex; align-items:flex-start; justify-content:space-between; gap:.5rem; }
    .u3d-card-head h6 { margin:0 !important; min-width:0; }
    .u3d-card2 .sub { color:var(--bs-secondary-color); font-size:.76rem; margin-bottom:.45rem; }
    .u3d-meter-row { display:grid; grid-template-columns:52px 1fr 52px; gap:.4rem; align-items:center; font-size:.78rem; margin:.25rem 0; }
    .u3d-meter { height:12px; background:var(--bs-secondary-bg); border-radius:6px; overflow:hidden; }
    .u3d-meter i { display:block; height:100%; border-radius:6px; }
    .u3d-meter-row.u3d-mbps-row { grid-template-columns:52px 1fr 92px; }
    .u3d-meter-row.u3d-mbps-row > span:last-child { white-space:nowrap; text-align:right; }
    .u3d-billing-head { font-size:.72rem; font-weight:600; color:var(--bs-secondary-color); margin:.35rem 0 .05rem; }
    .u3d-billing-meter-row { grid-template-columns:52px 1fr 100px; margin:.15rem 0; }
    .u3d-billing-meter-row > span:last-child { white-space:nowrap; text-align:right; }
    .u3d-billing-note { font-size:.68rem; color:var(--bs-secondary-color); margin:.05rem 0 .15rem; }
    .u3d-card2 details { margin-top:.4rem; font-size:.75rem; color:var(--bs-secondary-color); max-width:100%; overflow-x:auto; }
    .u3d-card2 details table { width:100%; min-width:600px; border-collapse:collapse; margin-top:.25rem; }
    .u3d-card2 details table th, .u3d-card2 details table td { white-space:nowrap; }
    .u3d-spark { width:100%; height:44px; display:block; margin:.15rem 0 .1rem; }
    .u3d-spark-legend { font-size:.7rem; color:var(--bs-secondary-color); }
    .u3d-spark-empty { height:44px; display:flex; align-items:center; justify-content:center; font-size:.72rem; color:var(--bs-secondary-color); border:1px dashed var(--bs-border-color); border-radius:.3rem; margin:.15rem 0 .1rem; }
    .u3d-site-section { grid-column:1/-1; margin:.35rem 0 0; padding:.25rem .1rem; border-bottom:1px solid var(--bs-border-color); font-weight:600; }
    .u3d-card2 details td, .u3d-card2 details th { padding:.1rem .2rem; border-bottom:1px solid var(--bs-border-color); text-align:left; }
    .u3d-cell-warn { background-color:rgba(245,159,0,.30); color:#6b4200; font-weight:600; }
    .u3d-cell-crit { background-color:rgba(230,73,128,.35); color:#6b1030; font-weight:700; }
    .u3d-card2 details th.u3d-num, .u3d-card2 details td.u3d-num { text-align:right; }
    [data-bs-theme="dark"] .u3d-cell-warn { color:#ffd27a; }
    [data-bs-theme="dark"] .u3d-cell-crit { color:#ffb3cc; }
</style>

<div class="hero-text mb-2">
    <h2>3D-утилизация виртуальной инфраструктуры</h2>
    <div class="text-muted">Гибрид физических шкафов площадки и логического уровня «кластер → ESXi-хост → VM». Режимы: детальные данные за 3 суток и суточные агрегаты.</div>
</div>

<div class="u3d-toolbar">
    <div class="btn-group btn-group-sm" role="group" id="u3dMode">
        <button type="button" class="btn btn-outline-primary" data-mode="3d">3 суток</button>
        <button type="button" class="btn btn-outline-primary" data-mode="daily">Суточный</button>
        <button type="button" class="btn btn-outline-primary active" data-mode="current">Сейчас</button>
    </div>
    <div class="btn-group btn-group-sm" role="group" id="u3dView">
        <button type="button" class="btn btn-outline-primary" data-view="3d">3D</button>
        <button type="button" class="btn btn-outline-primary active" data-view="cards">Карточки</button>
        <button type="button" class="btn btn-outline-primary" data-view="equipment">Оборудование</button>
        <button type="button" class="btn btn-outline-primary" data-view="tags">Тэги</button>
    </div>
    <select id="u3dCardSort" class="form-select form-select-sm" style="display:none;max-width:170px">
        <option value="name">по имени</option>
        <option value="cpu">по CPU, сначала проблемные</option>
        <option value="mem">по RAM, сначала проблемные</option>
        <option value="disk">по диску, сначала проблемные</option>
        <option value="iops">по IOPS, сначала нагруженные</option>
        <option value="net">по сети, сначала нагруженные</option>
        <option value="problems">по числу проблемных VM</option>
    </select>
    <input id="u3dSearch" class="form-control form-control-sm" style="max-width:220px" placeholder="поиск кластера, VM или тега">
    <select id="u3dSite" class="form-select form-select-sm"></select>
    <select id="u3dCluster" class="form-select form-select-sm"></select>
    <span id="u3dDateRange" class="d-inline-flex align-items-center gap-1" hidden>
        <label class="small text-muted mb-0" for="u3dFrom">с</label>
        <input type="date" class="form-control form-control-sm" id="u3dFrom" style="max-width:145px">
        <label class="small text-muted mb-0" for="u3dTo">по</label>
        <input type="date" class="form-control form-control-sm" id="u3dTo" style="max-width:145px">
    </span>
    <label class="small text-muted mb-0" for="u3dTime" id="u3dTimeTitle">Таймлайн</label>
    <input type="range" class="form-range" id="u3dTime" min="0" max="0" value="0" step="1">
    <span class="small text-muted" id="u3dTimeLabel">—</span>
    <label class="form-check form-check-inline small text-muted mb-0"><input class="form-check-input" type="checkbox" id="u3dProblems"> только проблемные</label>
    <label class="form-check form-check-inline small text-muted mb-0"><input class="form-check-input" type="checkbox" id="u3dVmLabels"> подписи VM</label>
    <button class="btn btn-sm btn-outline-secondary" id="u3dPlay" type="button">▶</button>
    <button class="btn btn-sm btn-outline-secondary" id="u3dRefresh" type="button">Обновить</button>
    <button class="btn btn-sm btn-outline-secondary" id="u3dPause" type="button">Пауза</button>
    <button class="btn btn-sm btn-outline-secondary" id="u3dExpandAll" type="button">Развернуть</button>
    <button class="btn btn-sm btn-outline-secondary" id="u3dExport" type="button">CSV</button>
    <button class="btn btn-sm btn-outline-secondary" id="u3dExportAll" type="button">CSV все</button>
    <button class="btn btn-sm btn-outline-secondary" id="u3dExportVM" type="button">CSV VM</button>
    <button class="btn btn-sm btn-outline-secondary" id="u3dExportHosts" type="button">CSV хосты</button>
    <button class="btn btn-sm btn-outline-secondary" id="u3dExportTimeline" type="button">CSV динамика</button>
    <a class="btn btn-sm btn-outline-primary" id="u3dSiteEquip" href="/sprsrv/datacenterequipview/0" target="_blank" rel="noopener">Оборудование площадки</a>
    <select id="u3dRefreshSec" class="form-select form-select-sm" style="max-width:110px" title="интервал автообновления">
        <option value="15">15 сек</option>
        <option value="30">30 сек</option>
        <option value="60">60 сек</option>
        <option value="0">выкл</option>
    </select>
    <button class="btn btn-sm btn-outline-secondary" id="u3dFit" type="button">Вписать</button>
    <span class="small text-muted" id="u3dStatus">загрузка…</span>
</div>
<div class="u3d-progress" id="u3dProgress" hidden><i></i></div>
<div class="u3d-legend mb-2">
    <span><i style="background:#38bdf8"></i><span id="u3dLegendLow">&lt; 5% — недостаточная</span></span>
    <span><i style="background:#2fb344"></i><span id="u3dLegendNormal">5–74% — норма</span></span>
    <span><i style="background:#f59f00"></i><span id="u3dLegendWarn">75–94% — предупреждение</span></span>
    <span><i style="background:#e64980"></i><span id="u3dLegendCrit">≥ 95% — критично</span></span>
    <span>Порядок колонн слева направо: <b>CPU · RAM · диск</b>.</span>
    <span>ЛКМ — вращение · Shift+ЛКМ/ПКМ — панорама · колесо — масштаб · Space — таймлайн · ←/→ — шаг · F — вписать.</span>
</div>
<div class="u3d-thresholds">
    <span>Пороги:</span>
    <label>недостаточная &lt; <input class="form-control form-control-sm" type="number" min="0" max="99" step="1" id="u3dLow"> %</label>
    <label>внимание от <input class="form-control form-control-sm" type="number" min="1" max="100" step="1" id="u3dWarn"> %</label>
    <label>критично от <input class="form-control form-control-sm" type="number" min="1" max="100" step="1" id="u3dCrit"> %</label>
    <button class="btn btn-sm btn-outline-secondary py-0" type="button" id="u3dThresholdReset">сбросить</button>
</div>
<div class="u3d-vcenters" id="u3dVCenterSummary"></div>
<div class="u3d-sites" id="u3dSiteSummary"></div>
<div class="u3d-stats mb-2" id="u3dStats"></div>

<div class="u3d-wrap">
    <div class="u3d-stage" id="u3dStage"></div>
    <div class="u3d-labels" id="u3dLabels"></div>
    <button type="button" class="btn btn-sm btn-outline-light u3d-panel-toggle" id="u3dPanelToggle">Показать панель</button>
    <div class="u3d-panel" id="u3dPanel" hidden>Выберите кластер/хост/VM.</div>
    <div class="u3d-tip" id="u3dTip"></div>
</div>
<div id="u3dPhysical" class="mt-2" hidden>
    <div class="d-flex align-items-center justify-content-between mb-1">
        <div class="small text-muted">Физический слой — шкафы и оборудование площадки (штатная визуализация, ссылки на конфигурации)</div>
        <a class="btn btn-sm btn-outline-primary" id="u3dPhysicalOpen" href="/sprsrv/datacenterequipview/0" target="_blank" rel="noopener">Открыть отдельно</a>
    </div>
    <iframe id="u3dPhysicalFrame" title="Оборудование площадки" src="about:blank" style="width:100%;height:58vh;border:1px solid var(--bs-border-color);border-radius:.5rem;background:var(--bs-body-bg)"></iframe>
</div>
<div class="u3d-clusters" id="u3dClusterList"></div>
<div class="u3d-cards-view" id="u3dCards" hidden></div>
<div class="u3d-cards-view" id="u3dTags" hidden></div>
<div id="u3dDsMenu" class="ctx-menu d-none"></div>
<div id="u3dVmMenu" class="ctx-menu d-none"></div>
<div id="u3dEquipView" hidden>
    <div class="d-flex justify-content-end gap-2 mb-1">
        <a class="btn btn-sm btn-outline-primary" id="u3dEquipOpen" href="/sprsrv/datacenterequipview/0" target="_blank" rel="noopener">Открыть в новой вкладке</a>
    </div>
    <iframe id="u3dEquipFrame" title="Оборудование площадки" src="about:blank" style="width:100%;height:78vh;border:1px solid var(--bs-border-color);border-radius:.5rem;background:var(--bs-body-bg)"></iframe>
</div>

<div class="modal fade" id="u3dRackModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-xl modal-dialog-scrollable">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title" id="u3dRackTitle">Шкаф</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Закрыть"></button>
            </div>
            <div class="modal-body p-0">
                <iframe id="u3dRackFrame" title="Шкаф" style="width:100%;height:78vh;border:0" src="about:blank"></iframe>
            </div>
        </div>
    </div>
</div>

<script src="/static/js/three.min.js?v={{.StaticVer}}"></script>
<script>
(function () {
    'use strict';
    var stage = document.getElementById('u3dStage');
    // THREE/WebGL не должны блокировать загрузку данных и карточек: на
    // серверах/в RDP WebGL часто недоступен, а раньше исключение из init()
    // обрывало весь скрипт и страница навсегда оставалась «загрузка…».
    var THREE = window.THREE;

    var state = { mode: 'current', metric: 'cpu', site: '', data: null, series: [], timeIndex: 0, timer: null, fitCamera: true, onlyProblems: false, vmLabels: false, thresholds: { low: 5, warn: 75, crit: 95 }, clusterPos: {}, clusterId: '', view: 'cards', cardSort: 'name', openDetails: {}, paused: false, search: '', playing: false, playTimer: null, refreshSec: 0, expandAll: false, fromDate: '', toDate: '', reqSeq: 0, loading: false, lastLoadedAt: '', lastLoadedLabel: '', isAdmin: false, webglError: '' };
    var scene, camera, renderer, root, raycaster, pointer = THREE ? new THREE.Vector2() : null, objects = [];
    var selected = null, downPos = null, moved = false, labels = [];

    // Цветовой уровень утилизации: голубой — простой, зелёный — норма,
    // оранжевый — предупреждение, красный — критично. Границы совпадают с
    // отчётом /sprsrv/utildatacenter (utilDcPct/уровни ЦОД).
    function tierColor(pct) {
        pct = Number(pct) || 0;
        var t = state.thresholds;
        if (pct < t.low) return 0x38bdf8;
        if (pct < t.warn) return 0x2fb344;
        if (pct < t.crit) return 0xf59f00;
        return 0xe64980;
    }
    function openRackModal(id, link) {
        var frame = document.getElementById('u3dRackFrame');
        var title = document.getElementById('u3dRackTitle');
        if (!frame) return;
        var name = link && link.closest('.u3d-tip') ? '' : '';
        frame.src = '/sprsrv/rackcabinetview/' + id + '?embed=1';
        if (title) title.textContent = 'Шкаф #' + id;
        var modalEl = document.getElementById('u3dRackModal');
        if (window.bootstrap && modalEl) bootstrap.Modal.getOrCreateInstance(modalEl).show();
    }

    function updateSiteEquipLink() {
        var a = document.getElementById('u3dSiteEquip');
        if (!a || !state.data) return;
        var site = (state.data.sites || []).filter(function (s) { return s.name === state.site; })[0];
        a.href = site ? '/sprsrv/datacentersiteview/' + site.id : '/sprsrv/datacenterequipview/0';
        a.style.display = state.site === '__all__' ? 'none' : '';
    }

    function tierName(pct) {
        pct = Number(pct) || 0;
        var t = state.thresholds;
        if (pct < t.low) return 'недостаточная';
        if (pct < t.warn) return 'норма';
        if (pct < t.crit) return 'предупреждение';
        return 'критично';
    }
    function fmt(v, d) { return (Number.isFinite(Number(v)) ? Number(v).toFixed(d == null ? 1 : d) : '—'); }
    // Биллинг в карточке показываем в удобных единицах: CPU — МГц·ч → ГГц·ч →
    // ТГц·ч, память/сеть — МБ·ч → ГБ·ч → ТБ·ч, диск — ГБ·ч → ТБ·ч → ПБ·ч.
    // В тултипе при этом остаётся исходное значение в единицах хранения.
    function fmtBilling(v, units) {
        var n = Number(v);
        if (!Number.isFinite(n)) return '—';
        if (n === 0) return '0 ' + units[0];
        var sign = n < 0 ? -1 : 1;
        n = Math.abs(n);
        var i = 0;
        while (i < units.length - 1 && n >= 1000) {
            n /= 1000;
            i++;
        }
        var digits;
        if (n >= 100) digits = 1;
        else if (n >= 1) digits = 2;
        else if (n >= 0.01) digits = 4;
        else digits = 6;
        return (sign < 0 ? '-' : '') + n.toFixed(digits) + ' ' + units[i];
    }
    var BILLING_UNITS = {
        cpu: ['МГц·ч', 'ГГц·ч', 'ТГц·ч'],
        mem: ['МБ·ч', 'ГБ·ч', 'ТБ·ч'],
        disk: ['ГБ·ч', 'ТБ·ч', 'ПБ·ч'],
        net: ['МБ·ч', 'ГБ·ч', 'ТБ·ч']
    };
    function allClusters() {
        var out = [];
        ((state.data && state.data.sites) || []).forEach(function (s) {
            (s.clusters || []).forEach(function (c) { out.push(c); });
        });
        return out;
    }
    function billingMax() {
        var m = { cpu: 0, mem: 0, disk: 0, net: 0 };
        allClusters().forEach(function (c) {
            m.cpu = Math.max(m.cpu, Number(c.cpuBilling) || 0);
            m.mem = Math.max(m.mem, Number(c.memBilling) || 0);
            m.disk = Math.max(m.disk, Number(c.diskBilling) || 0);
            m.net = Math.max(m.net, Number(c.netBilling) || 0);
        });
        return m;
    }
    function billingRow(label, value, maxValue, units, color) {
        var v = Number(value) || 0;
        var w = maxValue > 0 ? Math.min(100, 100 * v / maxValue) : 0;
        return '<div class="u3d-meter-row u3d-billing-meter-row" title="Биллинг ' + label + '; 100% — максимум среди всех кластеров">' +
            '<span>' + label + '</span><span class="u3d-meter"><i style="width:' + w + '%;background:' + color + '"></i></span>' +
            '<span>' + fmtBilling(v, units) + '</span></div>';
    }
    function escAttr(v) {
        return String(v == null ? '' : v).replace(/[&<>"']/g, function (c) {
            return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
        });
    }
    function fmtDisk(gb) {
        var n = Number(gb);
        if (!Number.isFinite(n)) return '—';
        if (n > 9 * 1024) return fmt(n / 1024, 1) + ' ТБ';
        return fmt(n, 0) + ' ГБ';
    }

    function clusterReportURL(cl) {
        if (!cl.vcenter || !cl.datacenter || !cl.name) return '';
        var path = '/' + encodeURIComponent(cl.vcenter) + '/' + encodeURIComponent(cl.datacenter) + '/' + encodeURIComponent(cl.name);
        if (state.mode === 'current') return '/sprsrv/clusterperfday' + path;
        var from = state.fromDate, to = state.toDate;
        if (state.mode !== 'daily' || !from || !to) {
            var d = new Date();
            var f = new Date(d);
            f.setDate(f.getDate() - 2);
            from = ymdDate(f);
            to = ymdDate(d);
        }
        return '/sprsrv/clusterperfperiod' + path + '?from=' + encodeURIComponent(from) + '&to=' + encodeURIComponent(to);
    }

    function animate() {
        requestAnimationFrame(animate);
        if (renderer && scene && camera) {
            updateLabels();
            renderer.render(scene, camera);
        }
    }

    function init() {
        if (!THREE) throw new Error('three.js не загружен');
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
        renderer.domElement.addEventListener('contextmenu', function (e) { e.preventDefault(); });
        renderer.domElement.addEventListener('wheel', function (e) {
            e.preventDefault();
            state.fitCamera = false;
            var f = e.deltaY > 0 ? 1.08 : 0.925;
            // Масштабируем относительно точки взгляда, а не мирового нуля:
            // иначе после приближения сцена «уезжает».
            var dx = camera.position.x - orbit.target.x;
            var dy = camera.position.y - orbit.target.y;
            var dz = camera.position.z - orbit.target.z;
            camera.position.set(orbit.target.x + dx * f, orbit.target.y + dy * f, orbit.target.z + dz * f);
            orbit.r = Math.max(1, orbit.r * f);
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

    var orbit = { down: false, x: 0, y: 0, theta: 0.72, phi: 0.62, r: 48, target: THREE ? new THREE.Vector3(0, 2, 0) : null };
    function updateCamera() {
        camera.position.x = orbit.target.x + Math.sin(orbit.theta) * Math.cos(orbit.phi) * orbit.r;
        camera.position.y = orbit.target.y + Math.sin(orbit.phi) * orbit.r;
        camera.position.z = orbit.target.z + Math.cos(orbit.theta) * Math.cos(orbit.phi) * orbit.r;
        camera.lookAt(orbit.target);
    }
    var panMode = false;
    function onDown(e) {
        state.fitCamera = false;
        orbit.down = true;
        orbit.x = e.clientX; orbit.y = e.clientY;
        downPos = { x: e.clientX, y: e.clientY };
        moved = false;
        panMode = e.button === 2 || e.shiftKey;
    }
    function onMove(e) {
        if (orbit.down) {
            var dx = e.clientX - orbit.x, dy = e.clientY - orbit.y;
            if (Math.abs(e.clientX - downPos.x) + Math.abs(e.clientY - downPos.y) > 4) moved = true;
            if (panMode) {
                var right = new THREE.Vector3().setFromMatrixColumn(camera.matrix, 0);
                var up = new THREE.Vector3().setFromMatrixColumn(camera.matrix, 1);
                var k = orbit.r * 0.0018;
                orbit.target.addScaledVector(right, -dx * k);
                orbit.target.addScaledVector(up, dy * k);
            } else {
                orbit.theta -= dx * 0.008;
                orbit.phi = Math.max(0.12, Math.min(1.42, orbit.phi + dy * 0.006));
            }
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
    window.addEventListener('pointerup', function (e) { orbit.down = false; if (!moved && !panMode) pickObject(e); panMode = false; });
    window.addEventListener('mousemove', function (e) { if (orbit.down) onMove(e); });

    function pickObject(e) {
        if (!renderer) return;
        if (e.target && e.target !== renderer.domElement) return;
        var rect = renderer.domElement.getBoundingClientRect();
        if (e.clientX < rect.left || e.clientX > rect.right || e.clientY < rect.top || e.clientY > rect.bottom) return;
        pointer.x = ((e.clientX - rect.left) / rect.width) * 2 - 1;
        pointer.y = -((e.clientY - rect.top) / rect.height) * 2 + 1;
        raycaster.setFromCamera(pointer, camera);
        var hit = raycaster.intersectObjects(objects, false)[0];
        if (!hit || !hit.object.userData || !hit.object.userData.info) {
            selectObject(null);
            return;
        }
        selectObject(hit.object);
    }

    function selectObject(obj) {
        setObjectEmissive(selected, 0x000000);
        selected = obj;
        var panel = document.getElementById('u3dPanel');
        var toggle = document.getElementById('u3dPanelToggle');
        if (!obj) {
            if (panel) panel.hidden = true;
            if (toggle) toggle.textContent = 'Показать панель';
            return;
        }
        setObjectEmissive(obj, 0x334155);
        if (panel) {
            panel.hidden = false;
            panel.innerHTML = obj.userData.info.html;
        }
        if (toggle) toggle.textContent = 'Скрыть панель';
    }

    function ymdDate(d) {
        var p = function (n) { return (n < 10 ? '0' : '') + n; };
        return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate());
    }
    function initDateRange() {
        try {
            state.fromDate = localStorage.getItem('u3dFromDate') || '';
            state.toDate = localStorage.getItem('u3dToDate') || '';
        } catch (e) {}
        var to = new Date();
        var from = new Date();
        from.setDate(from.getDate() - 6);
        if (!state.toDate) state.toDate = ymdDate(to);
        if (!state.fromDate) state.fromDate = ymdDate(from);
        var fi = document.getElementById('u3dFrom');
        var ti = document.getElementById('u3dTo');
        if (fi) fi.value = state.fromDate;
        if (ti) ti.value = state.toDate;
        if (ti) ti.max = ymdDate(new Date());
    }
    function applyDateRangeVisibility() {
        var el = document.getElementById('u3dDateRange');
        if (el) el.hidden = state.mode !== 'daily';
    }
    function applyModeUI() {
        var hide = state.mode === 'current';
        ['u3dTimeTitle', 'u3dTime', 'u3dTimeLabel', 'u3dPlay'].forEach(function (id) {
            var el = document.getElementById(id);
            if (el) el.style.display = hide ? 'none' : '';
        });
    }

    function addLabel(text, x, y, z, cls) {
        var host = document.getElementById('u3dLabels');
        if (!host) return null;
        var el = document.createElement('div');
        el.className = 'u3d-label' + (cls ? ' ' + cls : '');
        el.textContent = text;
        host.appendChild(el);
        var rec = { el: el, pos: new THREE.Vector3(x, y, z) };
        labels.push(rec);
        return rec;
    }

    function updateLabels() {
        if (!renderer || !camera) return;
        var w = renderer.domElement.clientWidth || stage.clientWidth || 1;
        var h = renderer.domElement.clientHeight || stage.clientHeight || 1;
        labels.forEach(function (l) {
            var v = l.pos.clone().project(camera);
            if (v.z < -1 || v.z > 1 || v.x < -1.1 || v.x > 1.1 || v.y < -1.1 || v.y > 1.1) {
                l.el.style.display = 'none';
                return;
            }
            l.el.style.display = 'block';
            var px = (v.x * 0.5 + 0.5) * w;
            var py = (-v.y * 0.5 + 0.5) * h;
            // Не даём подписи уйти за край сцены (иначе имя кластера
            // обрезается на узких экранах).
            var half = (l.el.offsetWidth || 80) / 2 + 2;
            px = Math.max(half, Math.min(w - half, px));
            py = Math.max(10, Math.min(h - 10, py));
            l.el.style.left = px + 'px';
            l.el.style.top = py + 'px';
        });
    }

    function clearRoot() {
        while (root.children.length) {
            var c = root.children.pop();
            if (c.geometry) c.geometry.dispose();
            if (Array.isArray(c.material)) {
                c.material.forEach(function (m) { if (m.map) m.map.dispose(); if (m.dispose) m.dispose(); });
            } else if (c.material) {
                if (c.material.map) c.material.map.dispose();
                c.material.dispose();
            }
        }
        objects = [];
        labels = [];
        var lh = document.getElementById('u3dLabels');
        if (lh) lh.innerHTML = '';
        selected = null;
    }

    function addBox(w, h, d, x, y, z, color, opacity) {
        var mat = new THREE.MeshStandardMaterial({ color: color, roughness: 0.55, metalness: 0.15, transparent: opacity != null && opacity < 1, opacity: opacity == null ? 1 : opacity });
        var mesh = new THREE.Mesh(new THREE.BoxGeometry(w, h, d), mat);
        mesh.position.set(x, y, z);
        root.add(mesh);
        return mesh;
    }

    function pctOf(v) {
        v = Number(v);
        if (!Number.isFinite(v)) return 0;
        return Math.max(0, Math.min(100, v));
    }

    function cssHex(hex) {
        return '#' + ('000000' + (hex >>> 0).toString(16)).slice(-6);
    }

    // Текстура вертикальной подписи на боковых гранях колонны.
    function barLabelTexture(text, color) {
        var c = document.createElement('canvas');
        c.width = 128; c.height = 512;
        var x = c.getContext('2d');
        // Вся боковая грань окрашена по уровню утилизации; тёмная плашка —
        // только под текстом, чтобы колонны не выглядели серыми.
        x.fillStyle = cssHex(color); x.fillRect(0, 0, c.width, c.height);
        x.strokeStyle = 'rgba(255,255,255,.35)'; x.lineWidth = 8; x.strokeRect(4, 4, c.width - 8, c.height - 8);
        x.save();
        x.translate(c.width / 2, c.height / 2);
        x.rotate(-Math.PI / 2);
        x.fillStyle = 'rgba(3,7,18,.68)';
        x.fillRect(-150, -30, 300, 60);
        x.fillStyle = '#f8fbff';
        x.font = 'bold 52px sans-serif';
        x.textAlign = 'center';
        x.textBaseline = 'middle';
        x.fillText(text, 0, 2);
        x.restore();
        var tex = new THREE.CanvasTexture(c);
        tex.anisotropy = 4;
        return tex;
    }

    function makeBarMaterials(text, color) {
        var tex = barLabelTexture(text, color);
        var side = new THREE.MeshStandardMaterial({ map: tex, roughness: 0.6, metalness: 0.1 });
        var top = new THREE.MeshStandardMaterial({ color: color, roughness: 0.55, metalness: 0.15 });
        // BoxGeometry: +X, -X, +Y, -Y, +Z, -Z. Подпись на всех четырёх
        // боковых гранях — видна с любого ракурса.
        return [side, side, top, top, side, side];
    }

    function setObjectEmissive(obj, hex) {
        if (!obj) return;
        var mats = Array.isArray(obj.material) ? obj.material : [obj.material];
        mats.forEach(function (m) { if (m && m.emissive) m.emissive.setHex(hex); });
    }

    // Три смежные колонны одного объекта: CPU, RAM, диск.
    function addTriplet(label, x, z, baseY, barW, barH, barD, values, extraInfo) {
        var maxPct = Math.max(pctOf(values[0]), pctOf(values[1]), pctOf(values[2]));
        if (state.onlyProblems && maxPct < state.thresholds.warn) return;
        var gap = barW * 0.38;
        var keys = ['CPU', 'RAM', 'диск'];
        for (var i = 0; i < 3; i++) {
            var v = pctOf(values[i]);
            var h = Math.max(0.12, barH * (0.12 + 0.88 * v / 100));
            var bx = x + (i - 1) * (barW + gap);
            var bar = addBox(barW, h, barD, bx, baseY + h / 2, z, tierColor(v), 1);
            if (bar.material) bar.material.dispose();
            bar.material = makeBarMaterials(keys[i] + ' ' + fmt(values[i], 0) + '%', tierColor(v));
            bar.userData.info = {
                html: '<b>' + label + ' — ' + keys[i] + ' ' + fmt(values[i]) + '%</b><br>' +
                    'CPU ' + fmt(values[0]) + '% · RAM ' + fmt(values[1]) + '% · диск ' + fmt(values[2]) + '%' +
                    (extraInfo ? '<br>' + extraInfo : '')
            };
            objects.push(bar);
        }
    }

    // Подпись-плоскость вдоль передней грани площадки: ширина идёт по X
    // (параллельно грани), текст нарисован на canvas и не поворачивается
    // вслед за камерой.
    function addEdgeLabel(text, x, y, z, maxWidth) {
        var c = document.createElement('canvas');
        var ctx = c.getContext('2d');
        var font = 'bold 44px sans-serif';
        ctx.font = font;
        var tw = ctx.measureText(text).width;
        c.width = Math.max(64, Math.ceil(tw + 40));
        c.height = 88;
        ctx = c.getContext('2d');
        ctx.font = font;
        ctx.fillStyle = 'rgba(8,12,18,.88)';
        ctx.fillRect(0, 0, c.width, c.height);
        ctx.strokeStyle = 'rgba(148,163,184,.65)';
        ctx.lineWidth = 4;
        ctx.strokeRect(2, 2, c.width - 4, c.height - 4);
        ctx.fillStyle = '#f8fbff';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText(text, c.width / 2, c.height / 2 + 2);
        var aspect = c.width / c.height;
        var height = 0.62;
        var width = height * aspect;
        if (width > maxWidth) {
            width = maxWidth;
            height = width / aspect;
        }
        var tex = new THREE.CanvasTexture(c);
        tex.anisotropy = 4;
        var mat = new THREE.MeshBasicMaterial({ map: tex, transparent: true, side: THREE.DoubleSide, depthWrite: false });
        var mesh = new THREE.Mesh(new THREE.PlaneGeometry(width, height), mat);
        mesh.position.set(x, y, z);
        mesh.renderOrder = 10;
        root.add(mesh);
        return mesh;
    }

    function buildScene() {
        if (!root || !renderer) {
            var panel = document.getElementById('u3dPanel');
            if (panel) panel.textContent = '3D-сцена недоступна (нет WebGL/three.js). Доступны карточки.';
            return;
        }
        clearRoot();
        var data = state.data;
        if (!data || !data.sites || !data.sites.length) {
            document.getElementById('u3dPanel').textContent = 'Нет данных за выбранный период.';
            document.getElementById('u3dClusterList').innerHTML = '';
            return;
        }
        var allSites = state.site === '__all__';
        var site = data.sites.filter(function (s) { return s.name === state.site; })[0] || data.sites[0];
        if (!allSites) state.site = site.name;
        var siteSel = document.getElementById('u3dSite');
        if (!allSites && siteSel.value !== site.name) siteSel.value = site.name;
        populateClusterSelect(allSites ? null : site);

        var allSites = state.site === '__all__';
        var drawSites = allSites ? data.sites : [site];
        // LOD: при больших инфраструктурах (до 50 кластеров / 500 хостов /
        // 10 000 VM) не рисуем каждый юнит/VM отдельной колонной — иначе
        // сцена разрастается и объекты становятся микроскопическими.
        var totalHosts = 0, totalVMs = 0;
        drawSites.forEach(function (s) {
            (s.clusters || []).forEach(function (cl) {
                var hs = cl.hosts || [];
                totalHosts += hs.length;
                hs.forEach(function (h) { totalVMs += (h.vms || []).length; });
            });
        });
        // Полный рендер VM/хостов (CPU/RAM/диск) сохраняем для типовых
        // инфраструктур; LOD включаем только на очень больших конфигурациях.
        var dense = totalHosts > 300 || totalVMs > 3000;
        // Габариты площадки cluster'а считаем по фактической сетке хостов/VM,
        // чтобы объекты не выходили за её границы.
        var clusterLayout = function (cl) {
            var hs = cl.hosts || [];
            var clusterDense = dense && !(state.clusterId && String(state.clusterId) === String(cl.id));
            var cols = clusterDense ? Math.min(5, Math.max(2, Math.ceil(Math.sqrt(hs.length)))) : 3;
            if (!hs.length) cols = 1;
            var rows = Math.max(1, Math.ceil(hs.length / cols));
            var hostStep = clusterDense ? 2.0 : 2.8;
            var rowStep = clusterDense ? 1.8 : 2.5;
            var maxVMs = 0;
            hs.forEach(function (h) { maxVMs = Math.max(maxVMs, Math.min(6, (h.vms || []).length)); });
            var halfW = Math.max(5.25, (cols - 1) / 2 * hostStep + (maxVMs ? 2.0 : 0.45) + 0.45);
            var backHalf = Math.max(3.6, 3.0);
            var frontHalf = Math.max(3.6, (rows - 1) * rowStep - 0.8 + (maxVMs ? 1.15 + 0.7 : 0.45) + 0.45);
            return { clusterDense: clusterDense, cols: cols, rows: rows, hostStep: hostStep, rowStep: rowStep,
                halfW: halfW, backHalf: backHalf, frontHalf: frontHalf };
        };
        var maxPlatW = 0, maxPlatD = 0;
        drawSites.forEach(function (s) {
            (s.clusters || []).forEach(function (cl) {
                var l = clusterLayout(cl);
                maxPlatW = Math.max(maxPlatW, l.halfW * 2);
                maxPlatD = Math.max(maxPlatD, l.backHalf + l.frontHalf);
            });
        });
        var colGap = Math.max(dense ? 12.5 : 13, maxPlatW + 1.5);
        var rowGap = Math.max(dense ? 11.5 : 13, maxPlatD + 1.5);
        var clusterColsFor = function (n) {
            if (n <= 2) return Math.max(1, n);
            return Math.max(2, Math.min(10, Math.ceil(Math.sqrt(n * 1.6))));
        };
        var maxSiteCols = 1;
        drawSites.forEach(function (s) { maxSiteCols = Math.max(maxSiteCols, clusterColsFor((s.clusters || []).length)); });
        var siteSpacing = Math.max(40, maxSiteCols * colGap + 8);
        state.clusterPos = {};
        drawSites.forEach(function (site, si) {
            var ox = allSites ? (si - (drawSites.length - 1) / 2) * siteSpacing : 0;
            var oz = 0;
            // Физический слой: шкафы вынесены назад, чтобы не смешиваться с
            // логическими кластерами. Это гибрид, а не замена физики.
            var racks = state.view === '3d' ? [] : (site.racks || []);
            var rackRowZ = -9.5;
            var mapW = Math.max(1, site.mapWidth || 1);
            var mapH = Math.max(1, site.mapHeight || 1);
            var hasRackMap = racks.some(function (r) { return r.mapX >= 0 && r.mapY >= 0; });
            if (hasRackMap && window.LoadmonRackLayout &&
                !window.LoadmonRackLayout.hasMeaningfulMap(racks)) {
                hasRackMap = false;
            }
            // Шкафы без явных координат раскладываем сеткой по площадке:
            // если план площадки есть — по его размерам, иначе по числу шкафов.
            var rackCols = hasRackMap ? mapW : Math.max(1, Math.ceil(Math.sqrt(Math.max(1, racks.length) * 1.3)));
            var rackRows = hasRackMap ? mapH : Math.max(1, Math.ceil(Math.max(1, racks.length) / rackCols));
            if (window.LoadmonRackLayout) {
                window.LoadmonRackLayout.autoFill(racks, rackCols, rackRows);
            }
            // Все хосты площадки для показа оборудования внутри шкафов.
            var allHosts = [];
            (site.clusters || []).forEach(function (cl) { allHosts = allHosts.concat(cl.hosts || []); });
            racks.forEach(function (r, i) {
                var n = Math.max(1, racks.length);
                var x, z;
                if (r.mapX >= 0 && r.mapY >= 0) {
                    x = ox + (r.mapX - (rackCols + 1) / 2) * 2.4;
                    z = rackRowZ + oz + (r.mapY - (rackRows + 1) / 2) * 2.2;
                } else {
                    x = ox + (i - (n - 1) / 2) * 2.6;
                    z = rackRowZ + oz;
                }
                var h = Math.max(2.0, (r.uHeight || 42) / 10);
                var m = addBox(1.6, h, 1.5, x, h / 2, z, 0x475569, 0.38);
                // Тёмная задняя стенка и боковые направляющие — шкаф
                // перестаёт быть монолитным параллелепипедом.
                addBox(1.35, h * 0.92, 0.1, x, h / 2, z - 0.65, 0x0b1220, 0.9);
                [-0.72, 0.72].forEach(function (dx) {
                    addBox(0.1, h, 0.18, x + dx, h / 2, z + 0.72, 0x64748b, 0.98);
                });
                var rackHosts = allHosts.filter(function (hst) { return hst.rackId === r.id; });
                var unitH = h / Math.max(1, r.uHeight || 42);
                rackHosts.forEach(function (hst) {
                    var u = Math.max(1, Math.min(r.uHeight || 42, Math.round(hst.unit || 1)));
                    var y = (u - 0.5) * unitH;
                    var pct = Math.max(pctOf(hst.cpuPct), pctOf(hst.memPct));
                    var box = addBox(1.15, Math.max(0.06, unitH * 0.9), 0.28, x, y, z + 0.78, tierColor(pct), 0.96);
                    box.userData.info = {
                        html: '<b>' + hst.name + '</b><br>U ' + (hst.unit || '—') + ' · CPU ' + fmt(hst.cpuPct) + '% · RAM ' + fmt(hst.memPct) + '%' +
                            '<br>хосты: ' + (hst.vms || []).length + ' VM · ' + (hst.source === '3d' ? 'снимки 3D' : 'суточные')
                    };
                    objects.push(box);
                });
                m.userData.info = {
                    html: '<b>Шкаф ' + r.name + '</b><br>юнитов: ' + (r.uHeight || '—') +
                        ' · оборудования: ' + rackHosts.length +
                        '<br>площадка: ' + site.name +
                        '<br><a href="/sprsrv/rackcabinetview/' + r.id + '?embed=1" onclick="openRackModal(' + r.id + ', this); return false;">открыть шкаф</a>'
                };
                objects.push(m);
                addLabel('Шкаф ' + r.name, x, h + 0.5, z, 'cluster');
            });

            // Логический слой: кластеры в сетке 2×N, внутри — хосты и VM.
            var clusters = site.clusters || [];
            var clusterCols = clusterColsFor(clusters.length);
            clusters.forEach(function (cl, ci) {
                var cx = ox + (ci % clusterCols - (clusterCols - 1) / 2) * colGap;
                var cz = oz + Math.floor(ci / clusterCols) * rowGap;
                state.clusterPos[cl.id] = { x: cx, z: cz };

                var lay = clusterLayout(cl);
                // Платформа кластера: размер по крайнему хосту/VM.
                var platZ = cz + (lay.frontHalf - lay.backHalf) / 2;
                var plat = addBox(lay.halfW * 2, 0.15, lay.backHalf + lay.frontHalf, cx, 0.09, platZ, 0x1e293b, 0.92);
                plat.userData.info = {
                    html: '<b>' + cl.name + '</b><br>ядра: ' + cl.cores + ' · RAM: ' + fmt(cl.ramGb, 0) +
                        ' ГБ · диск: ' + fmtDisk(cl.diskGb) + '<br>хостов: ' + (cl.hosts || []).length +
                        ' · VM: ' + (cl.hosts || []).reduce(function (a, h) { return a + (h.vms || []).length; }, 0)
                };
                objects.push(plat);

                // Кластерные три колонны — сзади платформы.
                var clVals = [cl.cpuPct, cl.memPct, cl.diskPct];
                addTriplet(cl.name, cx, cz - 2.35, 0.35, 0.75, 3.6, 0.55,
                    clVals,
                    'ядра ' + cl.cores + ' · RAM ' + fmt(cl.ramGb, 0) + ' ГБ · диск ' + fmtDisk(cl.diskGb) +
                    '<br>диск: чтение ' + fmt(cl.diskReadMb) + ' МБ/с · запись ' + fmt(cl.diskWriteMb) + ' МБ/с · ' +
                    fmt((cl.diskReadIops || 0) + (cl.diskWriteIops || 0), 0) + ' IOPS' +
                    '<br>сеть: ' + fmt(cl.netMb) + ' МБ/с');
                // Подпись кластера и параметров — плоскостью вдоль передней
                // грани площадки (параллельно этой грани).
                addEdgeLabel((state.site === '__all__' ? site.name + ' / ' : '') + cl.name + ' · ' + fmt(clVals[0]) + '/' + fmt(clVals[1]) + '/' + fmt(clVals[2]) + '%', cx, 0.38, cz + lay.frontHalf + 0.12, Math.max(2, lay.halfW * 2 - 0.4));
                ['CPU', 'RAM', 'ДИСК'].forEach(function (t, ti) {
                    addLabel(t, cx + (ti - 1) * 1.035, 0.3, cz - 2.35, 'host');
                });

                var hosts = cl.hosts || [];
                // В плотном режиме выбранный кластер показываем детально,
                // остальные — компактными блоками (LOD).
                var hostCols = lay.cols;
                var hostStep = lay.hostStep;
                hosts.forEach(function (h, hi) {
                    var col = hi % hostCols;
                    var row = Math.floor(hi / hostCols);
                    var hx = cx + (col - (hostCols - 1) / 2) * hostStep;
                    var hz = cz - 0.8 + row * lay.rowStep;

                    if (lay.clusterDense) {
                        var hpct = Math.max(pctOf(h.cpuPct), pctOf(h.memPct));
                        var hbox = addBox(0.9, 0.5, 0.6, hx, 0.35, hz, tierColor(hpct), 0.95);
                        hbox.userData.info = {
                            html: '<b>' + h.name + '</b><br>CPU ' + fmt(h.cpuPct) + '% · RAM ' + fmt(h.memPct) + '%' +
                                ' · VM ' + (h.vms || []).length +
                                '<br>ready ' + fmt(h.cpuReadyMs) + ' мс · balloon ' + fmt(h.balloonMb) + ' МБ' +
                                '<br>источник: ' + (h.source === '3d' ? 'снимки 3D' : (h.source === 'current' ? 'текущее состояние' : 'суточные'))
                        };
                        objects.push(hbox);
                        return;
                    }

                    // Хост: CPU + RAM; третья колонна — диск кластера (по хостам
                    // заполненность диска не собирается, см. постановку).
                    addTriplet(h.name, hx, hz, 0.35, 0.3, 2.1, 0.3,
                        [h.cpuPct, h.memPct, cl.diskPct],
                        'ready ' + fmt(h.cpuReadyMs) + ' мс · balloon ' + fmt(h.balloonMb) + ' МБ · swap ' + fmt(h.swapMb) + ' МБ' +
                        '<br>диск: чтение ' + fmt(h.diskReadMb) + ' МБ/с · запись ' + fmt(h.diskWriteMb) + ' МБ/с · ' +
                        fmt((h.diskReadIops || 0) + (h.diskWriteIops || 0), 0) + ' IOPS' +
                        '<br>сеть: ' + fmt(h.netMb) + ' МБ/с · диск % — кластерный' +
                    '<br>источник: ' + (h.source === '3d' ? 'снимки 3D' : (h.source === 'current' ? 'текущее состояние' : 'суточные')));


                    // VM: три мини-колонны над/перед хостом.
                    (h.vms || []).slice(0, 6).forEach(function (vm, vi) {
                        var vx = hx + (vi - Math.min(5, (h.vms || []).length - 1) / 2) * 0.55;
                        var vz = hz + 1.15;
                        var vmLabel = 'VM ' + (vm.name || vm.id);
                        addTriplet(vmLabel, vx, vz, 0.32, 0.11, 0.8, 0.11,
                            [vm.cpuPct, vm.memPct, vm.diskPct],
                            'vCPU ' + vm.vcpu + ' · RAM ' + fmt(vm.ramGb, 0) + ' ГБ · диск ' + fmt(vm.diskGb, 0) + ' ГБ' +
                            '<br>ready ' + fmt(vm.cpuReadyMs) + ' мс · balloon ' + fmt(vm.balloonMb) + ' МБ · swap ' + fmt(vm.swapMb) + ' МБ' +
                            '<br>диск: чтение ' + fmt(vm.diskReadMb) + ' МБ/с · запись ' + fmt(vm.diskWriteMb) + ' МБ/с · ' +
                            fmt((vm.diskReadIops || 0) + (vm.diskWriteIops || 0), 0) + ' IOPS' +
                            '<br>сеть: ' + fmt(vm.netMb) + ' МБ/с' +
                        '<br>источник: ' + (vm.source === '3d' ? 'снимки 3D' : (vm.source === 'current' ? 'текущее состояние' : 'суточные')));
                        if (state.vmLabels) {
                            addLabel(vmLabel, vx, 1.9, vz, 'host');
                        }
                    });
                });
            });

        });

        // Автоматически вписываем сцену в кадр.
        if (state.fitCamera && root.children.length) {
            var box = new THREE.Box3().setFromObject(root);
            if (!box.isEmpty()) {
                var center = box.getCenter(new THREE.Vector3());
                var size = box.getSize(new THREE.Vector3());
                orbit.target.set(center.x, Math.max(1.5, center.y * 0.5), center.z);
                orbit.r = Math.max(10, Math.max(size.x, size.z, size.y) * 1.42);
            }
            state.fitCamera = false;
        }
        updateCamera();

        // Общая платформа с сеткой убрана: площадки и кластеры
        // компонуются ближе, фон не раздувает сцену.
        updateCamera();
        renderPanel(site);
        updateStats(allSites ? drawSites : site);
        renderSiteSummary();
        if (state.view === 'cards') {
            if (state.site === '__all__') renderAllCards(); else renderCards(site);
        }
    }

    function makeLabel(text, sx, sy) {
        var c = document.createElement('canvas'); c.width = 640; c.height = 80;
        var x = c.getContext('2d'); x.fillStyle = 'rgba(8,12,18,.82)'; x.fillRect(0, 0, c.width, c.height);
        x.font = 'bold 30px sans-serif'; x.fillStyle = '#f8fbff'; x.textAlign = 'center'; x.fillText(text, 320, 52);
        var tex = new THREE.CanvasTexture(c);
        var sp = new THREE.Sprite(new THREE.SpriteMaterial({ map: tex, transparent: true }));
        sp.scale.set(sx || 4.2, sy || 0.52, 1);
        return sp;
    }

    function renderPanel(site) {
        if (selected) return;
        var el = document.getElementById('u3dPanel');
        var html = '<b>' + site.name + '</b>';
        var clusters = site.clusters || [];
        clusters.forEach(function (cl) {
            html += '<div class="u3d-row" style="margin-top:.45rem"><b>' + cl.name + '</b><br>' +
                'ядра <b>' + cl.cores + '</b> · RAM <b>' + fmt(cl.ramGb, 0) + '</b> ГБ · диск <b>' + fmtDisk(cl.diskGb) + '</b><br>' +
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
                    '<br>ядра <b>' + cl.cores + '</b> · RAM <b>' + fmt(cl.ramGb, 0) + '</b> ГБ · диск <b>' + fmtDisk(cl.diskGb) + '</b>' +
                    '<br>CPU ' + fmt(cl.cpuPct) + '% · RAM ' + fmt(cl.memPct) + '% · диск ' + fmt(cl.diskPct) + '%';
                card.style.cursor = 'pointer';
                card.title = 'Клик — приблизить кластер';
                card.addEventListener('click', function () {
                    focusCluster(cl.id);
                    var cs = document.getElementById('u3dCluster');
                    if (cs) cs.value = String(cl.id);
                });
                list.appendChild(card);
            });
        }
    }

    function updateStats(siteOrSites) {
        var clusters = [];
        if (Array.isArray(siteOrSites)) {
            siteOrSites.forEach(function (s) { clusters = clusters.concat(s.clusters || []); });
        } else {
            clusters = siteOrSites.clusters || [];
        }
        var hosts = clusters.reduce(function (a, c) { return a + (c.hosts || []).length; }, 0);
        var vms = clusters.reduce(function (a, c) { return a + (c.hosts || []).reduce(function (b, h) { return b + (h.vms || []).length; }, 0); }, 0);
        var cores = clusters.reduce(function (a, c) { return a + (c.cores || 0); }, 0);
        var ram = clusters.reduce(function (a, c) { return a + (c.ramGb || 0); }, 0);
        var problemClusters = clusters.filter(function (c) {
            return Math.max(pctOf(c.cpuPct), pctOf(c.memPct), pctOf(c.diskPct)) >= state.thresholds.warn;
        }).length;
        var problemVMs = 0;
        clusters.forEach(function (c) {
            (c.hosts || []).forEach(function (h) {
                (h.vms || []).forEach(function (v) {
                    if (Math.max(pctOf(v.cpuPct), pctOf(v.memPct), pctOf(v.diskPct)) >= state.thresholds.warn) problemVMs++;
                });
            });
        });
        document.getElementById('u3dStats').innerHTML =
            '<span>Кластеров: <b>' + clusters.length + '</b></span>' +
            '<span>Хостов: <b>' + hosts + '</b></span>' +
            '<span>VM: <b>' + vms + '</b></span>' +
            '<span>Ядер: <b>' + cores + '</b></span>' +
            '<span>RAM: <b>' + fmt(ram, 0) + '</b> ГБ</span>' +
            '<span>Проблемных кластеров: <b>' + problemClusters + '</b></span>' +
            '<span>Проблемных VM: <b>' + problemVMs + '</b></span>';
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
                        if (p.disk != null) cl.diskPct = p.disk;
                    }
                });
            });
        });
        buildScene();
    }

    function clampInt(v, min, max, def) {
        v = parseInt(v, 10);
        if (!Number.isFinite(v)) return def;
        return Math.max(min, Math.min(max, v));
    }

    function loadThresholds() {
        try {
            var t = JSON.parse(localStorage.getItem('u3dThresholds') || 'null');
            if (t && Number.isFinite(Number(t.low)) && Number.isFinite(Number(t.warn)) && Number.isFinite(Number(t.crit))) {
                state.thresholds.low = clampInt(t.low, 0, 99, 5);
                state.thresholds.warn = clampInt(t.warn, 1, 100, 75);
                state.thresholds.crit = clampInt(t.crit, 1, 100, 95);
            }
        } catch (e) { /* localStorage может быть недоступен */ }
        syncThresholdInputs();
        updateLegend();
    }

    function syncThresholdInputs() {
        var t = state.thresholds;
        var low = document.getElementById('u3dLow');
        var warn = document.getElementById('u3dWarn');
        var crit = document.getElementById('u3dCrit');
        if (low) low.value = t.low;
        if (warn) warn.value = t.warn;
        if (crit) crit.value = t.crit;
    }

    function updateLegend() {
        var t = state.thresholds;
        var el = document.getElementById('u3dLegendLow');
        if (el) el.textContent = '< ' + t.low + '% — недостаточная';
        el = document.getElementById('u3dLegendNormal');
        if (el) el.textContent = t.low + '–' + (t.warn - 1) + '% — норма';
        el = document.getElementById('u3dLegendWarn');
        if (el) el.textContent = t.warn + '–' + (t.crit - 1) + '% — предупреждение';
        el = document.getElementById('u3dLegendCrit');
        if (el) el.textContent = '≥ ' + t.crit + '% — критично';
    }

    function applyThresholds() {
        var low = clampInt(document.getElementById('u3dLow').value, 0, 98, 5);
        var warn = clampInt(document.getElementById('u3dWarn').value, low + 1, 99, 75);
        var crit = clampInt(document.getElementById('u3dCrit').value, warn + 1, 100, 95);
        state.thresholds = { low: low, warn: warn, crit: crit };
        syncThresholdInputs();
        updateLegend();
        try { localStorage.setItem('u3dThresholds', JSON.stringify(state.thresholds)); } catch (e) {}
        state.fitCamera = false;
        buildScene();
    }

    function renderVCenterSummary() {
        var host = document.getElementById('u3dVCenterSummary');
        if (!host || !state.data) return;
        host.innerHTML = '';
        (state.data.vcenters || []).forEach(function (vc) {
            var count = Number(vc.alarmCount) || 0;
            var critical = Number(vc.criticalAlarmCount) || 0;
            var cls = count ? (critical ? 'text-bg-danger' : 'text-bg-warning') : 'text-bg-light';
            var text = 'алертов: ' + count + (critical ? ' (крит. ' + critical + ')' : '');
            var card = document.createElement('div');
            card.className = 'u3d-vcenter-card';
            var badge;
            if (state.isAdmin) {
                badge = '<a class="badge ' + cls + ' text-decoration-none" href="/admin/vcenteralarms?status=all&active=active&vcenter=' + encodeURIComponent(vc.name || '') + '" target="_blank" rel="noopener">' + text + '</a>';
            } else {
                badge = '<span class="badge ' + cls + '">' + text + '</span>';
            }
            card.innerHTML = '<div class="u3d-vc-line"><b title="' + vc.name + '">' + vc.name + '</b>' + badge + '</div>';
            host.appendChild(card);
        });
    }

    function renderSiteSummary() {
        var host = document.getElementById('u3dSiteSummary');
        if (!host || !state.data) return;
        host.innerHTML = '';
        (state.data.sites || []).forEach(function (site) {
            var clusters = site.clusters || [];
            var hosts = 0, vms = 0, cores = 0, ram = 0, disk = 0, cpu = 0, mem = 0, dsk = 0;
            clusters.forEach(function (cl) {
                hosts += (cl.hosts || []).length;
                vms += (cl.hosts || []).reduce(function (a, h) { return a + (h.vms || []).length; }, 0);
                cores += cl.cores || 0;
                ram += cl.ramGb || 0;
                disk += cl.diskGb || 0;
                cpu += cl.cpuPct || 0;
                mem += cl.memPct || 0;
                dsk += cl.diskPct || 0;
            });
            var n = Math.max(1, clusters.length);
            var card = document.createElement('div');
            card.className = 'u3d-site-card' + (site.name === state.site ? ' active' : '');
            card.innerHTML = '<b>' + site.name + '</b><br>кластеров ' + clusters.length +
                '<br>хостов ' + hosts + ' · VM ' + vms +
                '<br>ядра ' + cores + ' · RAM ' + fmt(ram, 0) + ' ГБ · диск ' + fmtDisk(disk) +
                '<br>CPU ' + fmt(cpu / n) + '% · RAM ' + fmt(mem / n) + '% · диск ' + fmt(dsk / n) + '%';
            card.addEventListener('click', function () {
                state.site = site.name;
                state.clusterId = '';
                selected = null;
                state.fitCamera = true;
                buildScene();
            });
            host.appendChild(card);
        });
    }

    function populateClusterSelect(site) {
        var sel = document.getElementById('u3dCluster');
        if (!sel) return;
        sel.innerHTML = '<option value="">Все кластеры</option>';
        var clusters = [];
        if (site) {
            clusters = site.clusters || [];
        } else if (state.data) {
            (state.data.sites || []).forEach(function (s) { clusters = clusters.concat(s.clusters || []); });
        }
        clusters.slice().sort(function (a, b) { return String(a.name).localeCompare(String(b.name)); }).forEach(function (cl) {
            var o = document.createElement('option');
            o.value = String(cl.id);
            o.textContent = cl.name;
            sel.appendChild(o);
        });
        if (state.clusterId && !clusters.some(function (c) { return String(c.id) === String(state.clusterId); })) {
            state.clusterId = '';
        }
        sel.value = state.clusterId || '';
    }

    function focusCluster(id) {
        state.clusterId = id ? String(id) : '';
        var p = state.clusterPos[state.clusterId];
        if (!state.clusterId || !p) {
            state.fitCamera = true;
            buildScene();
            return;
        }
        orbit.target.set(p.x, 1.8, p.z);
        orbit.r = 18;
        state.fitCamera = false;
        updateCamera();
        selected = null;
    }

    function sparkline(cl) {
        if (!state.data || !state.data.series) return '';
        var s = null;
        for (var i = 0; i < state.data.series.length; i++) {
            if (String(state.data.series[i].clusterId) === String(cl.id)) { s = state.data.series[i]; break; }
        }
        if (!s || !s.points || s.points.length < 2) return '';
        var minV = Infinity, maxV = -Infinity;
        s.points.forEach(function (p) {
            [p.cpu, p.mem, p.disk].forEach(function (v) {
                if (v == null) return;
                v = Number(v);
                if (v < minV) minV = v;
                if (v > maxV) maxV = v;
            });
        });
        if (maxV - minV < 0.5) {
            return '<div class="u3d-spark-empty">динамика без изменений за период</div>';
        }
        var w = 240, h = 44, pad = 3;
        function poly(key, color, dash) {
            var pts = [];
            s.points.forEach(function (p, i) {
                var x = pad + (w - 2 * pad) * i / (s.points.length - 1);
                var raw = p[key];
                if (key === 'disk' && raw == null) raw = cl.diskPct;
                var y = h - pad - (h - 2 * pad) * Math.min(100, Math.max(0, Number(raw) || 0)) / 100;
                pts.push(x.toFixed(1) + ',' + y.toFixed(1));
            });
            return '<polyline fill="none" stroke="' + color + '" stroke-width="2"' +
                (dash ? ' stroke-dasharray="3 2"' : '') + ' points="' + pts.join(' ') + '"/>';
        }
        var yWarn = h - pad - (h - 2 * pad) * 75 / 100;
        return '<svg class="u3d-spark" viewBox="0 0 ' + w + ' ' + h + '" preserveAspectRatio="none">' +
            '<line x1="0" y1="' + (h - pad) + '" x2="' + w + '" y2="' + (h - pad) + '" stroke="rgba(148,163,184,.25)" stroke-width="1"/>' +
            '<line x1="0" y1="' + yWarn.toFixed(1) + '" x2="' + w + '" y2="' + yWarn.toFixed(1) + '" stroke="rgba(245,159,0,.35)" stroke-width="1" stroke-dasharray="2 3"/>' +
            poly('cpu', '#2fb344') + poly('mem', '#f59f00') + poly('disk', '#38bdf8', true) + '</svg>' +
            '<div class="u3d-spark-legend">' +
            '<span style="color:#2fb344">CPU ' + fmt(cl.cpuPct) + '%</span> · ' +
            '<span style="color:#f59f00">RAM ' + fmt(cl.memPct) + '%</span> · ' +
            '<span style="color:#38bdf8">диск ' + fmt(cl.diskPct) + '%</span>' +
            '</div>';
    }

    function saveOpenDetails() {
        var host = document.getElementById('u3dCards');
        if (!host) return;
        host.querySelectorAll('details[data-key]').forEach(function (d) {
            var siteName = d.dataset.site || '';
            var k = siteName + '|' + d.dataset.cluster + '|' + d.dataset.key;
            if (d.open) state.openDetails[k] = true;
            else delete state.openDetails[k];
        });
    }

    function problemCounts(cl) {
        var vmP = 0, hostP = 0;
        (cl.hosts || []).forEach(function (h) {
            if (Math.max(pctOf(h.cpuPct), pctOf(h.memPct)) >= state.thresholds.warn) hostP++;
            (h.vms || []).forEach(function (v) {
                if (Math.max(pctOf(v.cpuPct), pctOf(v.memPct), pctOf(v.diskPct)) >= state.thresholds.warn) vmP++;
            });
        });
        return { vms: vmP, hosts: hostP };
    }

    function problemCellClass(pct) {
        pct = pctOf(pct);
        if (pct >= state.thresholds.crit) return ' u3d-cell-crit';
        if (pct >= state.thresholds.warn) return ' u3d-cell-warn';
        return '';
    }

    function datastoreMetricsMenu() {
        var menu = document.getElementById('u3dDsMenu');
        if (!menu) return;
        menu.innerHTML = '';
        menu.classList.add('d-none');
    }
    function vmMetricsMenu() {
        var menu = document.getElementById('u3dVmMenu');
        if (!menu) return;
        menu.innerHTML = '';
        menu.classList.add('d-none');
    }
    function hideMetricsMenus() {
        datastoreMetricsMenu();
        vmMetricsMenu();
    }
    function storagePeriodQuery() {
        var to = state.toDate, from = state.fromDate;
        if (!from || !to) {
            var d = new Date(), f = new Date(d);
            f.setDate(f.getDate() - 6);
            from = ymdDate(f); to = ymdDate(d);
        }
        return '?from=' + encodeURIComponent(from) + '&to=' + encodeURIComponent(to);
    }
    function showDatastoreMenu(tr, x, y) {
        var menu = document.getElementById('u3dDsMenu');
        if (!menu) return;
        vmMetricsMenu();
        var sid = tr.getAttribute('data-storage-id') || '';
        var today = ymdDate(new Date());
        var html = '';
        if (sid && sid !== '0') {
            html += '<a class="ctx-menu-item" href="/sprsrv/storagesystemmetricsview/' + encodeURIComponent(sid) +
                '?from=' + encodeURIComponent(today) + '&to=' + encodeURIComponent(today) + '" target="_blank" rel="noopener">Метрики СХД: сейчас</a>';
            html += '<a class="ctx-menu-item" href="/sprsrv/storagesystemmetricsrecent/' + encodeURIComponent(sid) +
                '" target="_blank" rel="noopener">Метрики СХД: за 3 суток</a>';
            html += '<a class="ctx-menu-item" href="/sprsrv/storagesystemmetricsview/' + encodeURIComponent(sid) +
                storagePeriodQuery() + '" target="_blank" rel="noopener">Метрики СХД: посуточно</a>';
        } else {
            html += '<span class="ctx-menu-item text-muted" style="display:block;padding:.4rem 1rem">Метрики СХД: СХД не определена</span>';
        }
        menu.innerHTML = html;
        menu.style.left = x + 'px';
        menu.style.top = y + 'px';
        menu.classList.remove('d-none');
        requestAnimationFrame(function () {
            var r = menu.getBoundingClientRect();
            var nx = x, ny = y;
            if (r.right > window.innerWidth) nx = Math.max(0, window.innerWidth - r.width - 4);
            if (r.bottom > window.innerHeight) ny = Math.max(0, window.innerHeight - r.height - 4);
            menu.style.left = nx + 'px';
            menu.style.top = ny + 'px';
        });
    }

    function showVMMenu(tr, x, y) {
        var menu = document.getElementById('u3dVmMenu');
        if (!menu) return;
        datastoreMetricsMenu();
        var v = {
            vcenter: tr.getAttribute('data-vcenter') || '',
            datacenter: tr.getAttribute('data-datacenter') || '',
            cluster: tr.getAttribute('data-cluster') || '',
            name: tr.getAttribute('data-vm') || ''
        };
        var path = '';
        if (v.vcenter && v.datacenter && v.cluster && v.name) {
            path = '/' + encodeURIComponent(v.vcenter) + '/' + encodeURIComponent(v.datacenter) + '/' +
                encodeURIComponent(v.cluster) + '/' + encodeURIComponent(v.name);
        }
        var html = '';
        if (path) {
            html += '<a class="ctx-menu-item" href="/sprsrv/vmperfday' + path +
                '" target="_blank" rel="noopener">Загрузка за текущий день</a>';
            html += '<a class="ctx-menu-item" href="/sprsrv/vmperfperiod' + path + storagePeriodQuery() +
                '" target="_blank" rel="noopener">Загрузка за период</a>';
        } else {
            html += '<span class="ctx-menu-item text-muted" style="display:block;padding:.4rem 1rem">Нет данных о расположении ВМ</span>';
        }
        menu.innerHTML = html;
        menu.style.left = x + 'px';
        menu.style.top = y + 'px';
        menu.classList.remove('d-none');
        requestAnimationFrame(function () {
            var r = menu.getBoundingClientRect();
            var nx = x, ny = y;
            if (r.right > window.innerWidth) nx = Math.max(0, window.innerWidth - r.width - 4);
            if (r.bottom > window.innerHeight) ny = Math.max(0, window.innerHeight - r.height - 4);
            menu.style.left = nx + 'px';
            menu.style.top = ny + 'px';
        });
    }

    function renderCards(site, append) {
        var host = document.getElementById('u3dCards');
        if (!host) return;
        if (!append) { saveOpenDetails(); host.innerHTML = ''; }
        var clusters = (site.clusters || []).slice();
        if (state.onlyProblems) {
            clusters = clusters.filter(function (c) {
                return Math.max(pctOf(c.cpuPct), pctOf(c.memPct), pctOf(c.diskPct)) >= state.thresholds.warn;
            });
        }
        if (state.search) {
            var q = state.search.toLowerCase();
            clusters = clusters.filter(function (c) {
                if (String(c.name).toLowerCase().indexOf(q) >= 0) return true;
                if ((c.datastores || []).some(function (d) {
                    return String(d.name || '').toLowerCase().indexOf(q) >= 0 ||
                        String(d.storageSystem || '').toLowerCase().indexOf(q) >= 0;
                })) return true;
                return (c.hosts || []).some(function (h) {
                    if (String(h.name).toLowerCase().indexOf(q) >= 0) return true;
                    if (objectTagList(h).some(function (t) {
                        return [t.name, t.description, t.categoryName]
                            .join(' ').toLowerCase().indexOf(q) >= 0;
                    })) return true;
                    return (h.vms || []).some(function (v) {
                        return String(v.name || '').toLowerCase().indexOf(q) >= 0 ||
                            objectTagList(v).some(function (t) {
                                return [t.name, t.description, t.categoryName]
                                    .join(' ').toLowerCase().indexOf(q) >= 0;
                            });
                    });
                });
            });
        }
        if (state.cardSort === 'cpu') clusters.sort(function (a, b) { return (b.cpuPct || 0) - (a.cpuPct || 0); });
        else if (state.cardSort === 'mem') clusters.sort(function (a, b) { return (b.memPct || 0) - (a.memPct || 0); });
        else if (state.cardSort === 'disk') clusters.sort(function (a, b) { return (b.diskPct || 0) - (a.diskPct || 0); });
        else if (state.cardSort === 'iops') clusters.sort(function (a, b) { return ((b.diskReadIops || 0) + (b.diskWriteIops || 0)) - ((a.diskReadIops || 0) + (a.diskWriteIops || 0)); });
        else if (state.cardSort === 'net') clusters.sort(function (a, b) { return (b.netMb || 0) - (a.netMb || 0); });
        else if (state.cardSort === 'problems') clusters.sort(function (a, b) { return problemCounts(b).vms - problemCounts(a).vms; });
        else clusters.sort(function (a, b) { return String(a.name).localeCompare(String(b.name)); });

        var maxIops = 1, maxNet = 1, maxRead = 1, maxWrite = 1;
        clusters.forEach(function (c) {
            maxIops = Math.max(maxIops, (c.diskReadIops || 0) + (c.diskWriteIops || 0));
            maxNet = Math.max(maxNet, c.netMb || 0);
            maxRead = Math.max(maxRead, c.diskReadMb || 0);
            maxWrite = Math.max(maxWrite, c.diskWriteMb || 0);
        });
        var maxBilling = billingMax();

        if (append && state.site === '__all__') {
            var sh = document.createElement('div');
            sh.className = 'u3d-site-section';
            sh.textContent = site.name + ' · кластеров ' + clusters.length;
            host.appendChild(sh);
        }
        if (!clusters.length) {
            if (!append) {
                var empty = document.createElement('div');
                empty.className = 'alert alert-secondary';
                empty.textContent = 'Нет кластеров/VM, удовлетворяющих фильтру или поиску.';
                host.appendChild(empty);
            }
            return;
        }
        clusters.forEach(function (cl) {
            var card = document.createElement('div');
            card.className = 'u3d-card2';
            var hosts = cl.hosts || [];
            var vms = [];
            hosts.forEach(function (h) { (h.vms || []).forEach(function (v) { vms.push(v); }); });
            var maxPct = Math.max(pctOf(cl.cpuPct), pctOf(cl.memPct), pctOf(cl.diskPct));
            var pc = problemCounts(cl);
            card.style.borderLeft = '4px solid ' + cssHex(tierColor(maxPct));
            var rawVMs = vms.filter(function (v) { return v.source === '3d'; }).length;
            var srcBadge = state.mode === 'current'
                ? (vms.length ? ' <span class="badge text-bg-info">текущее состояние</span>' : '')
                : (rawVMs
                    ? ' <span class="badge text-bg-info">снимки: ' + rawVMs + '/' + vms.length + ' VM</span>'
                    : (state.mode === '3d' && vms.length ? ' <span class="badge text-bg-secondary">суточные (снимков нет)</span>' : ''));
            var reportTitle = state.mode === 'current' ? 'Загрузка за текущий день' : 'Загрузка за период';
            var reportURL = clusterReportURL(cl);
            var reportLink = reportURL ? '<a class="btn btn-sm btn-outline-primary flex-shrink-0" href="' + reportURL + '" target="_blank" rel="noopener" title="' + reportTitle + '">Отчёт</a>' : '';
            var alarmCount = Number(cl.alarmCount) || 0;
            var criticalAlarmCount = Number(cl.criticalAlarmCount) || 0;
            var alarmClass = alarmCount ? (criticalAlarmCount ? 'text-bg-danger' : 'text-bg-warning') : 'text-bg-light';
            var alarmHref = '/admin/vcenteralarms?status=all&active=active&vcenter=' + encodeURIComponent(cl.vcenter || '') + '&cluster=' + encodeURIComponent(cl.name || '');
            var alarmText = 'алерты: ' + alarmCount + (criticalAlarmCount ? ' (крит. ' + criticalAlarmCount + ')' : '');
            var alarmBadge = state.isAdmin
                ? '<a class="badge ' + alarmClass + ' text-decoration-none" href="' + alarmHref + '" target="_blank" rel="noopener" title="Активные алармы vCenter по кластеру">' + alarmText + '</a>'
                : '<span class="badge ' + alarmClass + '" title="Активные алармы vCenter по кластеру">' + alarmText + '</span>';
            var html = '<div class="u3d-card-head"><h6>' + (state.site === '__all__' ? '<span class="text-muted" style="font-size:.75rem">' + site.name + '</span> · ' : '') + cl.name + ' <span class="badge text-bg-secondary">' + tierName(maxPct) + '</span>' +
                (pc.vms ? ' <span class="badge text-bg-warning">проблемных VM: ' + pc.vms + '</span>' : '') +
                (pc.hosts ? ' <span class="badge text-bg-warning">проблемных хостов: ' + pc.hosts + '</span>' : '') + srcBadge + ' ' + alarmBadge + '</h6>' +
                reportLink + '</div>' +
                '<div class="sub">ядра <b>' + cl.cores + '</b> · RAM <b>' + fmt(cl.ramGb, 0) + '</b> ГБ · диск <b>' + fmtDisk(cl.diskGb) + '</b> · хостов ' + hosts.length + ' · VM ' + vms.length + '</div>';
            [['CPU', cl.cpuPct], ['RAM', cl.memPct], ['диск', cl.diskPct]].forEach(function (m) {
                var pct = pctOf(m[1]);
                var color = cssHex(tierColor(pct));
                html += '<div class="u3d-meter-row"><span>' + m[0] + '</span><span class="u3d-meter"><i style="width:' + pct + '%;background:' + color + '"></i></span><span>' + fmt(pct) + '%</span></div>';
            });
            var readW = Math.min(100, 100 * (cl.diskReadMb || 0) / maxRead);
            var writeW = Math.min(100, 100 * (cl.diskWriteMb || 0) / maxWrite);
            html += '<div class="u3d-meter-row u3d-mbps-row" title="100% — максимум среди кластеров"><span>чтение</span><span class="u3d-meter"><i style="width:' + readW + '%;background:#38bdf8"></i></span><span>' + fmt(cl.diskReadMb) + ' МБ/с</span></div>' +
                '<div class="u3d-meter-row u3d-mbps-row" title="100% — максимум среди кластеров"><span>запись</span><span class="u3d-meter"><i style="width:' + writeW + '%;background:#f59f00"></i></span><span>' + fmt(cl.diskWriteMb) + ' МБ/с</span></div>';
            var iops = (cl.diskReadIops || 0) + (cl.diskWriteIops || 0);
            var iopsW = Math.min(100, 100 * iops / maxIops);
            var netW = Math.min(100, 100 * (cl.netMb || 0) / maxNet);
            html += '<div class="u3d-meter-row"><span>IOPS</span><span class="u3d-meter"><i style="width:' + iopsW + '%;background:#8b5cf6"></i></span><span>' + fmt(iops, 0) + '</span></div>' +
                '<div class="u3d-meter-row u3d-mbps-row"><span>сеть</span><span class="u3d-meter"><i style="width:' + netW + '%;background:#38bdf8"></i></span><span>' + fmt(cl.netMb) + ' МБ/с</span></div>';
            html += '<div class="u3d-billing-head" title="Суммарный биллинг кластера за период; шкала — относительно максимума среди всех кластеров">Биллинг</div>' +
                billingRow('CPU', cl.cpuBilling, maxBilling.cpu, BILLING_UNITS.cpu, '#2fb344') +
                billingRow('RAM', cl.memBilling, maxBilling.mem, BILLING_UNITS.mem, '#e64980') +
                billingRow('диск', cl.diskBilling, maxBilling.disk, BILLING_UNITS.disk, '#f59f00') +
                billingRow('сеть', cl.netBilling, maxBilling.net, BILLING_UNITS.net, '#38bdf8');
            html += sparkline(cl);
            var datastores = cl.datastores || [];
            if (datastores.length) {
                var dskey = site.name + '|' + cl.name + '|datastores';
                var dsopen = (state.expandAll || state.openDetails[dskey]) ? ' open' : '';
                html += '<details data-key="datastores" data-site="' + site.name + '" data-cluster="' + cl.name + '"' + dsopen + '><summary>датасторы (' + datastores.length + ')</summary>' +
                    '<table><tr><th>датастор</th><th>СХД</th><th class="u3d-num">ёмкость, ГБ</th><th class="u3d-num">свободно, ГБ</th><th class="u3d-num">занято, %</th>' +
                    '<th class="u3d-num" title="IOPS чтения по данным vSphere PerformanceManager">IOPS чт.</th>' +
                    '<th class="u3d-num" title="IOPS записи по данным vSphere PerformanceManager">IOPS зап.</th>' +
                    '<th class="u3d-num" title="Скорость чтения по данным vSphere PerformanceManager">чтение, МБ/с</th>' +
                    '<th class="u3d-num" title="Скорость записи по данным vSphere PerformanceManager">запись, МБ/с</th></tr>';
                datastores.forEach(function (ds) {
                    var hp = !!ds.hasPerf;
                    html += '<tr class="u3d-ds-row" title="Правая кнопка мыши — меню действий" data-storage-id="' + (ds.storageSystemsId || 0) + '" data-storage-name="' + (ds.storageSystem || '') + '">' +
                        '<td>' + (ds.name || ds.uid || '—') + '</td><td>' + (ds.storageSystem || '—') + '</td>' +
                        '<td class="u3d-num">' + fmt(ds.capacityGb, 0) + '</td><td class="u3d-num">' + fmt(ds.freeSpaceGb, 0) + '</td>' +
                        '<td class="u3d-num' + problemCellClass(ds.percentUsed) + '">' + fmt(ds.percentUsed) + '</td>' +
                        '<td class="u3d-num">' + (hp ? fmt(ds.readIops, 0) : '—') + '</td>' +
                        '<td class="u3d-num">' + (hp ? fmt(ds.writeIops, 0) : '—') + '</td>' +
                        '<td class="u3d-num">' + (hp ? fmt(ds.readMBps, 1) : '—') + '</td>' +
                        '<td class="u3d-num">' + (hp ? fmt(ds.writeMBps, 1) : '—') + '</td></tr>';
                });
                html += '</table></details>';
            }
            var hkey = site.name + '|' + cl.name + '|hosts';
            var hopen = (state.expandAll || state.openDetails[hkey]) ? ' open' : '';
            html += '<details data-key="hosts" data-site="' + site.name + '" data-cluster="' + cl.name + '"' + hopen + '><summary>хосты (' + hosts.length + ')</summary><table><tr><th>хост</th><th class="u3d-num">CPU, %</th><th class="u3d-num">RAM, %</th><th class="u3d-num">ready, мс</th></tr>';
            hosts.forEach(function (h) {
                html += '<tr><td>' + h.name + '</td><td class="u3d-num' + problemCellClass(h.cpuPct) + '">' + fmt(h.cpuPct) + '</td><td class="u3d-num' + problemCellClass(h.memPct) + '">' + fmt(h.memPct) + '</td><td class="u3d-num">' + fmt(h.cpuReadyMs) + '</td></tr>';
            });
            html += '</table></details>';
            if (vms.length) {
                var vkey = site.name + '|' + cl.name + '|vm';
                var vopen = (state.expandAll || state.openDetails[vkey]) ? ' open' : '';
                html += '<details data-key="vm" data-site="' + site.name + '" data-cluster="' + cl.name + '"' + vopen + '><summary>VM (' + vms.length + ')</summary><table><tr><th>VM</th><th class="u3d-num">vCPU, шт.</th><th class="u3d-num">RAM, ГБ</th><th class="u3d-num">CPU, %</th><th class="u3d-num">RAM, %</th><th class="u3d-num">диск, %</th><th class="u3d-num">ready, мс</th><th class="u3d-num">IOPS</th><th class="u3d-num">сеть, МБ/с</th></tr>';
                vms.forEach(function (v) {
                    var vmAttrs = ' class="u3d-vm-row" title="Правая кнопка мыши — меню действий"' +
                        ' data-vcenter="' + escAttr(v.vcenter) + '"' +
                        ' data-datacenter="' + escAttr(v.datacenter) + '"' +
                        ' data-cluster="' + escAttr(v.cluster) + '"' +
                        ' data-vm="' + escAttr(v.name) + '"';
                    html += '<tr' + vmAttrs + '><td>' + (v.name || v.id) + '</td><td class="u3d-num">' + v.vcpu + '</td><td class="u3d-num">' + fmt(v.ramGb, 0) + '</td>' +
                        '<td class="u3d-num' + problemCellClass(v.cpuPct) + '">' + fmt(v.cpuPct) + '</td>' +
                        '<td class="u3d-num' + problemCellClass(v.memPct) + '">' + fmt(v.memPct) + '</td>' +
                        '<td class="u3d-num' + problemCellClass(v.diskPct) + '">' + fmt(v.diskPct) + '</td>' +
                        '<td class="u3d-num">' + fmt(v.cpuReadyMs) + '</td><td class="u3d-num">' + fmt((v.diskReadIops || 0) + (v.diskWriteIops || 0), 0) + '</td><td class="u3d-num">' + fmt(v.netMb) + '</td></tr>';
                });
                html += '</table></details>';
            }
            card.innerHTML = html;
            host.appendChild(card);
        });
    }

    function objectTagList(obj) {
        if (!obj) return [];
        if (Array.isArray(obj.tags) && obj.tags.length) {
            return obj.tags.filter(function (t) { return t && String(t.name || '').trim(); });
        }
        if (String(obj.tagName || '').trim()) {
            return [{ name: obj.tagName, description: obj.tagDescription || '' }];
        }
        return [];
    }

    function renderTags() {
        var host = document.getElementById('u3dTags');
        if (!host || !state.data) return;
        var sites = state.data.sites || [];
        if (state.site && state.site !== '__all__') {
            sites = sites.filter(function (s) { return s.name === state.site; });
        }
        var q = String(state.search || '').toLowerCase();
        var groups = {};
        function group(tag) {
            var name = String(tag.name || '').trim();
            var key = String(tag.id || '').trim();
            if (!key) key = String(tag.categoryId || tag.categoryName || '') + '\u0000' + name;
            var g = groups[key];
            if (!g) {
                g = groups[key] = {
                    name: name, desc: tag.description || '',
                    category: tag.categoryName || tag.categoryId || '',
                    hosts: [], vms: []
                };
            }
            if (!g.desc && tag.description) g.desc = tag.description;
            if (!g.category && (tag.categoryName || tag.categoryId)) g.category = tag.categoryName || tag.categoryId;
            return g;
        }
        function matches(values) {
            if (!q) return true;
            return values.join(' ').toLowerCase().indexOf(q) >= 0;
        }
        sites.forEach(function (site) {
            (site.clusters || []).forEach(function (cl) {
                (cl.hosts || []).forEach(function (h) {
                    objectTagList(h).forEach(function (tag) {
                        var tn = String(tag.name || '').trim();
                        if (!tn) return;
                        var gh = group(tag);
                        if (matches([tn, tag.description, tag.categoryName, site.name, cl.name, h.name])) {
                            gh.hosts.push({ site: site.name, cluster: cl.name, h: h });
                        }
                    });
                    (h.vms || []).forEach(function (v) {
                        objectTagList(v).forEach(function (tag) {
                            var tv = String(tag.name || '').trim();
                            if (!tv) return;
                            var gv = group(tag);
                            if (matches([tv, tag.description, tag.categoryName, site.name, cl.name, h.name, v.name])) {
                                gv.vms.push({ site: site.name, cluster: cl.name, host: h.name, v: v });
                            }
                        });
                    });
                });
            });
        });
        var names = Object.keys(groups).filter(function (n) {
            return groups[n].hosts.length || groups[n].vms.length;
        }).sort(function (a, b) { return groups[a].name.localeCompare(groups[b].name); });
        if (!names.length) {
            host.innerHTML = '<div class="alert alert-secondary">' +
                (q ? 'Теги по заданному поиску не найдены.' : 'У объектов текущих данных нет тегов vSphere.') + '</div>';
            return;
        }
        var html = '';
        names.forEach(function (name) {
            var g = groups[name];
            html += '<div class="u3d-card2" style="border-left:4px solid #0d6efd">' +
                '<div class="u3d-card-head"><h6>Тэг: ' + escAttr(g.name) +
                (g.category ? ' <span class="badge text-bg-info">' + escAttr(g.category) + '</span>' : '') +
                ' <span class="badge text-bg-secondary">хостов ' + g.hosts.length + '</span>' +
                ' <span class="badge text-bg-secondary">VM ' + g.vms.length + '</span></h6></div>';
            if (g.desc) html += '<div class="sub">' + escAttr(g.desc) + '</div>';
            if (g.hosts.length) {
                html += '<details><summary>Хосты (' + g.hosts.length + ')</summary><table><tr><th>Площадка</th><th>Кластер</th><th>Хост</th><th class="u3d-num">CPU, %</th><th class="u3d-num">RAM, %</th><th class="u3d-num">Диск, %</th></tr>';
                g.hosts.forEach(function (row) {
                    var h = row.h;
                    html += '<tr><td>' + escAttr(row.site) + '</td><td>' + escAttr(row.cluster) + '</td><td>' + escAttr(h.name) + '</td>' +
                        '<td class="u3d-num">' + fmt(h.cpuPct) + '</td><td class="u3d-num">' + fmt(h.memPct) + '</td><td class="u3d-num">' + fmt(h.diskPct) + '</td></tr>';
                });
                html += '</table></details>';
            }
            if (g.vms.length) {
                html += '<details><summary>Виртуальные машины (' + g.vms.length + ')</summary><table><tr><th>Площадка</th><th>Кластер</th><th>Хост</th><th>VM</th><th class="u3d-num">CPU, %</th><th class="u3d-num">RAM, %</th><th class="u3d-num">Диск, %</th></tr>';
                g.vms.forEach(function (row) {
                    var v = row.v;
                    html += '<tr><td>' + escAttr(row.site) + '</td><td>' + escAttr(row.cluster) + '</td><td>' + escAttr(row.host) + '</td><td>' + escAttr(v.name) + '</td>' +
                        '<td class="u3d-num">' + fmt(v.cpuPct) + '</td><td class="u3d-num">' + fmt(v.memPct) + '</td><td class="u3d-num">' + fmt(v.diskPct) + '</td></tr>';
                });
                html += '</table></details>';
            }
            html += '</div>';
        });
        host.innerHTML = html;
    }

    function renderAllCards() {
        var host = document.getElementById('u3dCards');
        if (!host || !state.data) return;
        saveOpenDetails();
        host.innerHTML = '';
        (state.data.sites || []).forEach(function (site) {
            renderCards(site, true);
        });
    }

    function applyView() {
        var cards = document.getElementById('u3dCards');
        var tagsView = document.getElementById('u3dTags');
        var wrap = document.querySelector('.u3d-wrap');
        var list = document.getElementById('u3dClusterList');
        var equip = document.getElementById('u3dEquipView');
        var frame = document.getElementById('u3dEquipFrame');
        var equipOpen = document.getElementById('u3dEquipOpen');
        var physical = document.getElementById('u3dPhysical');
        var physicalFrame = document.getElementById('u3dPhysicalFrame');
        var physicalOpen = document.getElementById('u3dPhysicalOpen');
        var isCards = state.view === 'cards';
        var isEquip = state.view === 'equipment';
        var isTags = state.view === 'tags';
        var is3d = state.view === '3d';
        if (cards) cards.hidden = !isCards;
        if (tagsView) tagsView.hidden = !isTags;
        if (equip) equip.hidden = !isEquip;
        if (physical) physical.hidden = !is3d;
        if (physical && is3d && state.data) {
            var psite = state.data.sites.filter(function (s) { return s.name === state.site; })[0] || state.data.sites[0];
            var purl = psite ? '/sprsrv/datacentersiteview/' + psite.id + '?embed=1' : '/sprsrv/datacenterequipview/0?embed=1';
            if (physicalFrame && physicalFrame.getAttribute('data-src') !== purl) {
                physicalFrame.src = purl;
                physicalFrame.setAttribute('data-src', purl);
            }
            if (physicalOpen) physicalOpen.href = psite ? '/sprsrv/datacentersiteview/' + psite.id : '/sprsrv/datacenterequipview/0';
        }
        if (wrap) wrap.hidden = isCards || isEquip || isTags;
        if (list) list.hidden = isCards || isEquip || isTags;
        var sortSel = document.getElementById('u3dCardSort');
        if (sortSel) sortSel.style.display = isCards ? '' : 'none';
        document.querySelectorAll('#u3dView button').forEach(function (b) {
            b.classList.toggle('active', b.dataset.view === state.view);
        });
        try { localStorage.setItem('u3dViewV2', state.view); } catch (e) {}
        if (isCards && state.data) {
            if (state.site === '__all__') {
                renderAllCards();
            } else {
                var site = state.data.sites.filter(function (s) { return s.name === state.site; })[0] || state.data.sites[0];
                if (site) renderCards(site);
            }
        } else if (isEquip && state.data) {
            var esite = state.data.sites.filter(function (s) { return s.name === state.site; })[0] || state.data.sites[0];
            var url = esite ? '/sprsrv/datacentersiteview/' + esite.id + '?embed=1' : '/sprsrv/datacenterequipview/0?embed=1';
            if (frame && frame.getAttribute('data-src') !== url) {
                frame.src = url;
                frame.setAttribute('data-src', url);
            }
            if (equipOpen) equipOpen.href = esite ? '/sprsrv/datacentersiteview/' + esite.id : '/sprsrv/datacenterequipview/0';
        } else if (isTags && state.data) {
            renderTags();
        } else if (!isEquip && !isTags) {
            buildScene();
        }
    }

    // V2-ключи: с 2026-12-24 дефолты страницы — «Сейчас», автообновление
    // выключено, вид «Карточки». Старые сохранённые u3dView/u3dRefreshSec
    // игнорируются, чтобы новые дефолты применились сразу.
    function loadViewPrefs() {
        try {
            var v = localStorage.getItem('u3dViewV2');
            if (v === 'cards' || v === '3d' || v === 'equipment' || v === 'tags') state.view = v;
            else state.view = 'cards'; // по умолчанию показываем читаемые карточки
            var s = localStorage.getItem('u3dCardSort');
            if (s) state.cardSort = s;
            var rs = localStorage.getItem('u3dRefreshSecV2');
            if (rs !== null) state.refreshSec = parseInt(rs, 10) || 0;
        } catch (e) {}
        var sortSel = document.getElementById('u3dCardSort');
        if (sortSel) sortSel.value = state.cardSort;
        var rsSel = document.getElementById('u3dRefreshSec');
        if (rsSel) rsSel.value = String(state.refreshSec);
    }

    function csvCell(v) {
        var s = String(v == null ? '' : v);
        if (/[;"\n]/.test(s)) return '"' + s.replace(/"/g, '""') + '"';
        return s;
    }

    function exportCSV(allSites) {
        if (!state.data) return;
        var all = allSites || state.site === '__all__';
        var sites = all ? (state.data.sites || []) : (state.data.sites || []).filter(function (s) { return s.name === state.site; });
        if (!sites.length) return;
        var rows = [['Площадка', 'Кластер', 'Ядра', 'RAM ГБ', 'Диск ГБ', 'CPU %', 'RAM %', 'Диск %', 'Хостов', 'VM', 'Диск чтение МБ/с', 'Диск запись МБ/с', 'IOPS', 'Сеть МБ/с']];
        sites.forEach(function (site) {
            (site.clusters || []).forEach(function (cl) {
                var hosts = cl.hosts || [];
                var vms = hosts.reduce(function (a, h) { return a + (h.vms || []).length; }, 0);
                rows.push([
                    site.name, cl.name, cl.cores, fmt(cl.ramGb, 0), fmt(cl.diskGb, 0),
                    fmt(cl.cpuPct), fmt(cl.memPct), fmt(cl.diskPct), hosts.length, vms,
                    fmt(cl.diskReadMb), fmt(cl.diskWriteMb),
                    fmt((cl.diskReadIops || 0) + (cl.diskWriteIops || 0), 0), fmt(cl.netMb)
                ]);
            });
        });
        var csv = rows.map(function (r) { return r.map(csvCell).join(';'); }).join('\r\n');
        var blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' });
        var a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        var name = all ? 'all-sites' : state.site.replace(/[^\wа-яА-Я-]+/g, '_');
        a.download = 'utilization-' + name + '.csv';
        document.body.appendChild(a); a.click();
        setTimeout(function () { URL.revokeObjectURL(a.href); a.remove(); }, 1000);
    }

    function exportVMCSV(allSites) {
        if (!state.data) return;
        var all = allSites || state.site === '__all__';
        var sites = all ? (state.data.sites || []) : (state.data.sites || []).filter(function (s) { return s.name === state.site; });
        if (!sites.length) return;
        var rows = [['Площадка', 'Кластер', 'Хост', 'VM', 'vCPU', 'RAM ГБ', 'Диск ГБ', 'CPU %', 'RAM %', 'Диск %', 'CPU ready мс', 'Balloon МБ', 'Swap МБ', 'IOPS', 'Сеть МБ/с']];
        sites.forEach(function (site) {
            (site.clusters || []).forEach(function (cl) {
                (cl.hosts || []).forEach(function (h) {
                    (h.vms || []).forEach(function (v) {
                        rows.push([
                            site.name, cl.name, h.name, v.name || v.id, v.vcpu, fmt(v.ramGb, 0), fmt(v.diskGb, 0),
                            fmt(v.cpuPct), fmt(v.memPct), fmt(v.diskPct),
                            fmt(v.cpuReadyMs), fmt(v.balloonMb), fmt(v.swapMb),
                            fmt((v.diskReadIops || 0) + (v.diskWriteIops || 0), 0), fmt(v.netMb)
                        ]);
                    });
                });
            });
        });
        var csv = rows.map(function (r) { return r.map(csvCell).join(';'); }).join('\r\n');
        var blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' });
        var a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        a.download = 'utilization-vm-' + (all ? 'all-sites' : state.site.replace(/[^\wа-яА-Я-]+/g, '_')) + '.csv';
        document.body.appendChild(a); a.click();
        setTimeout(function () { URL.revokeObjectURL(a.href); a.remove(); }, 1000);
    }

    function exportHostCSV(allSites) {
        if (!state.data) return;
        var all = allSites || state.site === '__all__';
        var sites = all ? (state.data.sites || []) : (state.data.sites || []).filter(function (s) { return s.name === state.site; });
        if (!sites.length) return;
        var rows = [['Площадка', 'Кластер', 'Хост', 'Ядра', 'RAM ГБ', 'CPU %', 'RAM %', 'CPU ready мс', 'Balloon МБ', 'Swap МБ', 'Диск чтение МБ/с', 'Диск запись МБ/с', 'IOPS', 'Сеть МБ/с']];
        sites.forEach(function (site) {
            (site.clusters || []).forEach(function (cl) {
                (cl.hosts || []).forEach(function (h) {
                    rows.push([
                        site.name, cl.name, h.name, h.cores, fmt(h.ramGb, 0),
                        fmt(h.cpuPct), fmt(h.memPct), fmt(h.cpuReadyMs), fmt(h.balloonMb), fmt(h.swapMb),
                        fmt(h.diskReadMb), fmt(h.diskWriteMb),
                        fmt((h.diskReadIops || 0) + (h.diskWriteIops || 0), 0), fmt(h.netMb)
                    ]);
                });
            });
        });
        var csv = rows.map(function (r) { return r.map(csvCell).join(';'); }).join('\r\n');
        var blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' });
        var a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        a.download = 'utilization-hosts-' + (all ? 'all-sites' : state.site.replace(/[^\wа-яА-Я-]+/g, '_')) + '.csv';
        document.body.appendChild(a); a.click();
        setTimeout(function () { URL.revokeObjectURL(a.href); a.remove(); }, 1000);
    }

    function stopPlayback() {
        if (state.playTimer) { clearInterval(state.playTimer); state.playTimer = null; }
        state.playing = false;
        var b = document.getElementById('u3dPlay');
        if (b) b.textContent = '▶';
    }

    function togglePlayback() {
        var b = document.getElementById('u3dPlay');
        if (state.playing) { stopPlayback(); return; }
        var times = state.times || [];
        if (!times.length) return;
        if (state.timeIndex >= times.length - 1) state.timeIndex = 0;
        state.playing = true;
        if (b) b.textContent = '■';
        state.playTimer = setInterval(function () {
            var n = (state.times || []).length;
            if (!n) { stopPlayback(); return; }
            state.timeIndex = (state.timeIndex + 1) % n;
            var inp = document.getElementById('u3dTime');
            if (inp) inp.value = state.timeIndex;
            showTimelineValue();
            applyTimeline();
        }, 1000);
    }

    function stepTimeline(delta) {
        stopPlayback();
        var times = state.times || [];
        if (!times.length) return;
        state.timeIndex = Math.max(0, Math.min(times.length - 1, state.timeIndex + delta));
        var inp = document.getElementById('u3dTime');
        if (inp) inp.value = state.timeIndex;
        showTimelineValue();
        applyTimeline();
    }

    function restartTimer() {
        if (state.timer) { clearInterval(state.timer); state.timer = null; }
        if (state.refreshSec > 0) {
            state.timer = setInterval(function () { if (!state.paused) load(); }, state.refreshSec * 1000);
        }
    }

    function exportTimelineCSV(allSites) {
        if (!state.data || !state.data.series) return;
        var all = allSites || state.site === '__all__';
        var byId = {};
        (state.data.sites || []).forEach(function (site) {
            (site.clusters || []).forEach(function (cl) {
                byId[String(cl.id)] = { site: site.name, name: cl.name };
            });
        });
        var rows = [['Время', 'Площадка', 'Кластер', 'CPU %', 'RAM %', 'Диск %']];
        state.data.series.forEach(function (s) {
            var meta = byId[String(s.clusterId)] || { site: '', name: s.name };
            if (!all && meta.site !== state.site) return;
            (s.points || []).forEach(function (p) {
                var d = new Date(p.t * 1000);
                rows.push([d.toLocaleString(), meta.site, meta.name, fmt(p.cpu), fmt(p.mem), fmt(p.disk)]);
            });
        });
        var csv = rows.map(function (r) { return r.map(csvCell).join(';'); }).join('\r\n');
        var blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' });
        var a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        a.download = 'utilization-timeline-' + (all ? 'all-sites' : state.site.replace(/[^\wа-яА-Я-]+/g, '_')) + '.csv';
        document.body.appendChild(a); a.click();
        setTimeout(function () { URL.revokeObjectURL(a.href); a.remove(); }, 1000);
    }

    function loadRangeLabel() {
        if (state.mode === 'current') return 'текущее состояние (память vSphere)';
        if (state.mode === '3d') return '3 суток';
        if (state.fromDate && state.toDate) return 'суточно: ' + state.fromDate + ' — ' + state.toDate;
        return 'суточно';
    }
    function showLoading(on) {
        state.loading = !!on;
        var bar = document.getElementById('u3dProgress');
        if (bar) bar.hidden = !on;
        var status = document.getElementById('u3dStatus');
        if (!status) return;
        status.classList.toggle('u3d-status-loading', !!on);
        if (on) {
            status.innerHTML = '<span class="spinner-border spinner-border-sm me-1" role="status" aria-hidden="true"></span>обновляется…' +
                (state.lastLoadedAt ? ' · показаны данные от ' + state.lastLoadedAt : '');
        }
    }
    function showLoadedStatus() {
        var status = document.getElementById('u3dStatus');
        if (!status) return;
        var scope = state.site === '__all__' ? 'все площадки' : state.site;
        status.classList.remove('u3d-status-loading');
        status.textContent = 'данные актуальны · ' + scope + ' · ' + loadRangeLabel() + ' · обновлено ' + state.lastLoadedAt +
            (state.webglError ? ' · 3D недоступна: ' + state.webglError + ' — показаны карточки' : '');
        try { status.title = 'Последняя успешная загрузка: ' + state.lastLoadedAt + '; автообновление: ' + (state.refreshSec ? state.refreshSec + ' с' : 'выключено'); } catch (e) {}
    }
    function load() {
        var status = document.getElementById('u3dStatus');
        var seq = ++state.reqSeq;
        showLoading(true);
        var q = '?mode=' + encodeURIComponent(state.mode);
        if (state.mode === 'daily') {
            if (state.fromDate) q += '&from=' + encodeURIComponent(state.fromDate);
            if (state.toDate) q += '&to=' + encodeURIComponent(state.toDate);
        }
        fetch('/sprsrv/utilization3d/data' + q, { credentials: 'same-origin' })
            .then(function (r) { if (!r.ok) throw new Error('HTTP ' + r.status); return r.json(); })
            .then(function (data) {
                if (seq !== state.reqSeq) return;
                state.data = data;
                state.isAdmin = !!data.isAdmin;
                renderVCenterSummary();
                state.lastLoadedAt = new Date().toLocaleTimeString();
                state.lastLoadedLabel = loadRangeLabel();
                var sel = document.getElementById('u3dSite');
                sel.innerHTML = '';
                var allOpt = document.createElement('option'); allOpt.value = '__all__'; allOpt.textContent = 'Все площадки'; sel.appendChild(allOpt);
                (data.sites || []).forEach(function (s) {
                    var o = document.createElement('option'); o.value = s.name; o.textContent = s.name; sel.appendChild(o);
                });
                if (!data.sites || !data.sites.length) { showLoading(false); status.textContent = 'нет данных за выбранный период'; return; }
                if (!state.site) state.site = data.sites[0].name;
                updateSiteEquipLink();
                if (state.site !== '__all__' && !data.sites.some(function (s) { return s.name === state.site; })) state.site = data.sites[0].name;
                sel.value = state.site;
                buildTimeline();
                buildScene();
                showLoading(false);
                showLoadedStatus();
                applyView();
            })
            .catch(function (e) {
                if (seq !== state.reqSeq) return;
                showLoading(false);
                status.classList.remove('u3d-status-loading');
                status.textContent = 'ошибка обновления: ' + e.message + (state.lastLoadedAt ? ' · показаны данные от ' + state.lastLoadedAt : '');
            });
    }

    document.querySelectorAll('#u3dMode button').forEach(function (b) {
        b.addEventListener('click', function () {
            document.querySelectorAll('#u3dMode button').forEach(function (x) { x.classList.remove('active'); });
            b.classList.add('active');
            state.mode = b.dataset.mode;
            state.site = '';
            state.clusterId = '';
            selected = null;
            state.fitCamera = true;
            applyDateRangeVisibility();
            applyModeUI();
            load();
        });
    });
    document.getElementById('u3dSite').addEventListener('change', function (e) { state.site = e.target.value; state.clusterId = ''; selected = null; state.fitCamera = true; updateSiteEquipLink(); buildScene(); applyView(); if (state.lastLoadedAt) showLoadedStatus(); if (state.view === 'equipment') applyView(); });
    document.getElementById('u3dTime').addEventListener('input', function (e) { stopPlayback(); state.timeIndex = Number(e.target.value); showTimelineValue(); applyTimeline(); });
    document.getElementById('u3dRefreshSec').addEventListener('change', function (e) {
        state.refreshSec = parseInt(e.target.value, 10) || 0;
        try { localStorage.setItem('u3dRefreshSecV2', String(state.refreshSec)); } catch (e2) {}
        restartTimer();
        document.getElementById('u3dStatus').textContent = state.refreshSec
            ? 'автообновление каждые ' + state.refreshSec + ' с'
            : 'автообновление выключено';
    });
    document.getElementById('u3dPlay').addEventListener('click', togglePlayback);
    document.getElementById('u3dRefresh').addEventListener('click', load);
    document.getElementById('u3dExport').addEventListener('click', function () { exportCSV(false); });
    document.getElementById('u3dExportAll').addEventListener('click', function () { exportCSV(true); });
    document.getElementById('u3dExportVM').addEventListener('click', function () { exportVMCSV(false); });
    document.getElementById('u3dExportHosts').addEventListener('click', function () { exportHostCSV(false); });
    document.getElementById('u3dExportTimeline').addEventListener('click', function () { exportTimelineCSV(false); });
    document.getElementById('u3dExpandAll').addEventListener('click', function () {
        state.expandAll = !state.expandAll;
        state.openDetails = {};
        this.textContent = state.expandAll ? 'Свернуть' : 'Развернуть';
        if (state.view === 'cards' && state.data) {
            if (state.site === '__all__') renderAllCards();
            else {
                var site = state.data.sites.filter(function (s) { return s.name === state.site; })[0] || state.data.sites[0];
                if (site) renderCards(site);
            }
        }
    });
    document.getElementById('u3dPause').addEventListener('click', function () {
        state.paused = !state.paused;
        this.textContent = state.paused ? 'Продолжить' : 'Пауза';
        document.getElementById('u3dStatus').textContent = state.paused
            ? 'автообновление на паузе'
            : 'автообновление включено';
    });
    document.getElementById('u3dFit').addEventListener('click', function () { state.fitCamera = true; buildScene(); });
    document.getElementById('u3dCluster').addEventListener('change', function (e) {
        focusCluster(e.target.value);
    });
    document.querySelectorAll('#u3dView button').forEach(function (b) {
        b.addEventListener('click', function () {
            state.view = b.dataset.view;
            if (state.view === '3d') state.fitCamera = true;
            applyView();
        });
    });
    document.getElementById('u3dCardSort').addEventListener('change', function (e) {
        state.cardSort = e.target.value;
        try { localStorage.setItem('u3dCardSort', state.cardSort); } catch (e2) {}
        if (state.view === 'cards' && state.data) {
            var site = state.data.sites.filter(function (s) { return s.name === state.site; })[0] || state.data.sites[0];
            if (site) renderCards(site);
        }
    });
    document.getElementById('u3dSearch').addEventListener('input', function (e) {
        state.search = e.target.value.trim();
        if (state.view === 'cards' && state.data) {
            var site = state.data.sites.filter(function (s) { return s.name === state.site; })[0] || state.data.sites[0];
            if (site) renderCards(site);
        } else if (state.view === 'tags' && state.data) {
            renderTags();
        }
    });
    document.getElementById('u3dLow').addEventListener('change', applyThresholds);
    document.getElementById('u3dWarn').addEventListener('change', applyThresholds);
    document.getElementById('u3dCrit').addEventListener('change', applyThresholds);
    document.getElementById('u3dThresholdReset').addEventListener('click', function () {
        state.thresholds = { low: 5, warn: 75, crit: 95 };
        syncThresholdInputs();
        updateLegend();
        try { localStorage.removeItem('u3dThresholds'); } catch (e) {}
        state.fitCamera = false;
        buildScene();
    });
    document.getElementById('u3dProblems').addEventListener('change', function (e) {
        state.onlyProblems = e.target.checked;
        state.fitCamera = false;
        buildScene();
    });
    document.getElementById('u3dVmLabels').addEventListener('change', function (e) {
        state.vmLabels = e.target.checked;
        state.fitCamera = false;
        buildScene();
    });
    document.getElementById('u3dPanelToggle').addEventListener('click', function () {
        var p = document.getElementById('u3dPanel');
        p.hidden = !p.hidden;
        this.textContent = p.hidden ? 'Показать панель' : 'Панель';
        resize();
    });
    window.addEventListener('keydown', function (e) {
        var tag = (e.target && e.target.tagName || '').toLowerCase();
        if (tag === 'input' || tag === 'textarea' || tag === 'select') return;
        if (e.code === 'Space') { e.preventDefault(); togglePlayback(); return; }
        if (e.key === 'ArrowLeft') { e.preventDefault(); stepTimeline(-1); return; }
        if (e.key === 'ArrowRight') { e.preventDefault(); stepTimeline(1); return; }
        if (e.key === 'f' || e.key === 'F') { state.fitCamera = true; buildScene(); return; }
        if (e.key === 'p' || e.key === 'P') { document.getElementById('u3dPause').click(); return; }
        if (e.key === 'Escape') { stopPlayback(); selectObject(null); }
    });

    function onDateRangeChange() {
        var fi = document.getElementById('u3dFrom');
        var ti = document.getElementById('u3dTo');
        if (fi) state.fromDate = fi.value;
        if (ti) state.toDate = ti.value;
        try {
            localStorage.setItem('u3dFromDate', state.fromDate || '');
            localStorage.setItem('u3dToDate', state.toDate || '');
        } catch (e) {}
        if (state.mode === 'daily') load();
    }
    var fiEl = document.getElementById('u3dFrom');
    var tiEl = document.getElementById('u3dTo');
    if (fiEl) fiEl.addEventListener('change', onDateRangeChange);
    if (tiEl) tiEl.addEventListener('change', onDateRangeChange);
    document.getElementById('u3dCards').addEventListener('contextmenu', function (e) {
        var vmRow = e.target.closest('tr.u3d-vm-row');
        if (vmRow) {
            e.preventDefault();
            showVMMenu(vmRow, e.clientX, e.clientY);
            return;
        }
        var dsRow = e.target.closest('tr.u3d-ds-row');
        if (!dsRow) return;
        e.preventDefault();
        showDatastoreMenu(dsRow, e.clientX, e.clientY);
    });
    document.addEventListener('click', hideMetricsMenus);
    document.addEventListener('scroll', hideMetricsMenus, true);
    window.addEventListener('resize', hideMetricsMenus);
    document.addEventListener('contextmenu', function (e) {
        if (!e.target.closest('tr.u3d-ds-row') && !e.target.closest('#u3dDsMenu') &&
            !e.target.closest('tr.u3d-vm-row') && !e.target.closest('#u3dVmMenu')) hideMetricsMenus();
    });
    document.getElementById('u3dDsMenu').addEventListener('click', function (e) { e.stopPropagation(); });
    document.getElementById('u3dVmMenu').addEventListener('click', function (e) { e.stopPropagation(); });

    loadViewPrefs();
    loadThresholds();
    initDateRange();
    applyDateRangeVisibility();
    applyModeUI();
    try {
        init();
    } catch (e) {
        state.webglError = (e && e.message) ? e.message : String(e);
        state.view = 'cards';
        renderer = null;
        if (stage) {
            stage.innerHTML = '';
            var unavailable = document.createElement('div');
            unavailable.className = 'p-4 text-muted';
            unavailable.textContent = '3D-сцена недоступна: ' + state.webglError + '. Показаны карточки.';
            stage.appendChild(unavailable);
        }
        if (window.console && console.warn) console.warn('utilization3d: 3D-сцена недоступна — ', e);
    }
    if (!renderer) state.view = 'cards';
    load();
    restartTimer();
})();
</script>
