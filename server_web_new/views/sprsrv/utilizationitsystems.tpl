<style>
    .u3d-toolbar { display:flex; flex-wrap:wrap; gap:.4rem; align-items:center; margin-bottom:.5rem; }
    .u3d-progress { height:3px; background:var(--bs-tertiary-bg); border-radius:2px; margin:-.15rem 0 .45rem; overflow:hidden; }
    .u3d-progress[hidden] { display:none; }
    .u3d-progress i { display:block; width:35%; height:100%; background:#38bdf8; animation:u3dProgress 1.1s ease-in-out infinite; }
    @keyframes u3dProgress { from { transform:translateX(-100%); } to { transform:translateX(300%); } }
    .u3d-status-loading { color:#38bdf8; }
    .u3d-legend { display:flex; gap:.65rem; flex-wrap:wrap; font-size:.8rem; color:var(--bs-secondary-color); }
    .u3d-legend i { display:inline-block; width:10px; height:10px; border-radius:2px; margin-right:.25rem; }
    .u3d-thresholds { display:flex; gap:.6rem; flex-wrap:wrap; align-items:center; font-size:.76rem; color:var(--bs-secondary-color); margin-bottom:.45rem; }
    .u3d-thresholds input { width:58px; display:inline-block; padding:.1rem .25rem; font-size:.76rem; }
    .u3d-it-filter { background:var(--bs-tertiary-bg); }
    .u3d-it-filter .form-control { max-width:420px; }
    .u3d-it-search-wrap { position:relative; flex:1 1 320px; max-width:480px; }
    .u3d-it-results { position:absolute; left:0; right:0; z-index:1050; max-height:320px; overflow:auto; background:var(--bs-body-bg); border:1px solid var(--bs-border-color); border-radius:.35rem; box-shadow:0 .5rem 1rem rgba(0,0,0,.18); }
    .u3d-it-results .list-group-item { cursor:pointer; }
    .u3d-it-card-warnings { display:flex; flex-wrap:wrap; gap:.35rem; align-items:center; margin:.35rem 0 .45rem; }
    .u3d-cards-view { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:.7rem; }
    @media (max-width:900px) { .u3d-cards-view { grid-template-columns:1fr; } }
    .u3d-card2 { background:var(--bs-tertiary-bg); border:1px solid var(--bs-border-color); border-radius:.55rem; padding:.6rem .7rem; min-width:0; overflow:hidden; }
    .u3d-card-head { display:flex; align-items:flex-start; justify-content:space-between; gap:.5rem; }
    .u3d-card-head h6 { margin:0 !important; min-width:0; font-size:.95rem; }
    .u3d-card2 .sub { color:var(--bs-secondary-color); font-size:.76rem; margin-bottom:.45rem; }
    .u3d-meter-row { display:grid; grid-template-columns:52px 1fr 62px; gap:.4rem; align-items:center; font-size:.78rem; margin:.25rem 0; }
    .u3d-meter { height:12px; background:var(--bs-secondary-bg); border-radius:6px; overflow:hidden; }
    .u3d-meter i { display:block; height:100%; border-radius:6px; }
    .u3d-spark { width:100%; height:44px; display:block; margin:.15rem 0 .1rem; }
    .u3d-spark-legend { font-size:.7rem; color:var(--bs-secondary-color); }
    .u3d-spark-empty { height:44px; display:flex; align-items:center; justify-content:center; font-size:.72rem; color:var(--bs-secondary-color); border:1px dashed var(--bs-border-color); border-radius:.3rem; margin:.15rem 0 .1rem; }
    .u3d-card2 details { margin-top:.4rem; font-size:.75rem; color:var(--bs-secondary-color); max-width:100%; overflow-x:auto; }
    .u3d-card2 details table { width:100%; min-width:720px; border-collapse:collapse; margin-top:.25rem; }
    .u3d-card2 details table th, .u3d-card2 details table td { white-space:nowrap; }
    .u3d-card2 details td, .u3d-card2 details th { padding:.1rem .2rem; border-bottom:1px solid var(--bs-border-color); text-align:left; }
    .u3d-card2 details th.u3d-num, .u3d-card2 details td.u3d-num { text-align:right; }
    .u3d-cell-warn { background-color:rgba(245,159,0,.30); color:#6b4200; font-weight:600; }
    .u3d-cell-crit { background-color:rgba(230,73,128,.35); color:#6b1030; font-weight:700; }
    [data-bs-theme="dark"] .u3d-cell-warn { color:#ffd27a; }
    [data-bs-theme="dark"] .u3d-cell-crit { color:#ffb3cc; }
</style>

<div class="hero-text mb-2">
    <h2>Утилизация ИТ системы</h2>
    <div class="text-muted">Карточки ИТ-систем и входящих в них серверов; принадлежность — по <b>ServerSprRecords.ITSystemKey</b>.</div>
</div>

<div class="u3d-toolbar">
    <div class="btn-group btn-group-sm" role="group" id="u3dMode">
        <button type="button" class="btn btn-outline-primary" data-mode="3d">3 суток</button>
        <button type="button" class="btn btn-outline-primary" data-mode="daily">Суточный</button>
        <button type="button" class="btn btn-outline-primary active" data-mode="current">Сейчас</button>
    </div>
    <span id="u3dDateRange" class="d-inline-flex align-items-center gap-1" hidden>
        <label class="small text-muted mb-0" for="u3dFrom">с</label>
        <input type="date" class="form-control form-control-sm" id="u3dFrom" style="max-width:145px">
        <label class="small text-muted mb-0" for="u3dTo">по</label>
        <input type="date" class="form-control form-control-sm" id="u3dTo" style="max-width:145px">
    </span>
    <button class="btn btn-sm btn-outline-secondary" id="u3dRefresh" type="button">Обновить</button>
    <select id="u3dRefreshSec" class="form-select form-select-sm" style="max-width:110px" title="интервал автообновления">
        <option value="15">15 сек</option>
        <option value="30">30 сек</option>
        <option value="60">60 сек</option>
        <option value="0" selected>выкл</option>
    </select>
    <span class="small text-muted" id="u3dStatus">загрузка…</span>
</div>
<div class="u3d-progress" id="u3dProgress" hidden><i></i></div>

<div id="u3dItFilter" class="u3d-it-filter mb-2 p-2 rounded border">
    <div class="d-flex flex-wrap align-items-center gap-2">
        <label class="small text-muted mb-0" for="u3dItSearch">ИТ система</label>
        <div class="u3d-it-search-wrap">
            <input id="u3dItSearch" class="form-control form-control-sm" placeholder="Код или наименование ИТ системы" autocomplete="off">
            <div id="u3dItResults" class="list-group d-none u3d-it-results"></div>
        </div>
        <datalist id="u3dItList">
            {{range .ITSystemSpr}}
            <option value="{{.ObjectKey}}" label="{{if .Label}}{{.Label}}{{if .FullName}} — {{.FullName}}{{end}}{{else}}{{.FullName}}{{end}}"></option>
            {{end}}
        </datalist>
        <button type="button" class="btn btn-sm btn-primary" id="u3dItShow">Показать</button>
        <button type="button" class="btn btn-sm btn-outline-secondary" id="u3dItReset">Сброс</button>
        <span id="u3dItHint" class="small text-muted"></span>
    </div>
    <div class="d-flex flex-wrap align-items-center gap-2 mt-2">
        <label class="small text-muted mb-0" for="u3dServerSearch">Серверы</label>
        <div class="position-relative" style="flex:1 1 360px;max-width:720px">
            <input id="u3dServerSearch" class="form-control form-control-sm" autocomplete="off"
                   style="width:100%"
                   placeholder="имена серверов через пробел, ; или , — найдём их ИТ-системы">
            <div id="u3dServerResults" class="list-group d-none u3d-it-results"></div>
        </div>
        <span class="small text-muted">Например: srv-app-01, srv-db-02; vm-web-03</span>
    </div>
</div>

<div class="u3d-legend mb-2">
    <span><i style="background:#38bdf8"></i><span id="u3dLegendLow">&lt; 5% — недостаточная</span></span>
    <span><i style="background:#2fb344"></i><span id="u3dLegendNormal">5–74% — норма</span></span>
    <span><i style="background:#f59f00"></i><span id="u3dLegendWarn">75–94% — предупреждение</span></span>
    <span><i style="background:#e64980"></i><span id="u3dLegendCrit">≥ 95% — критично</span></span>
</div>
<div class="u3d-thresholds">
    <span>Пороги:</span>
    <label>недостаточная &lt; <input class="form-control form-control-sm" type="number" min="0" max="99" step="1" id="u3dLow"> %</label>
    <label>внимание от <input class="form-control form-control-sm" type="number" min="1" max="100" step="1" id="u3dWarn"> %</label>
    <label>критично от <input class="form-control form-control-sm" type="number" min="1" max="100" step="1" id="u3dCrit"> %</label>
    <button class="btn btn-sm btn-outline-secondary py-0" type="button" id="u3dThresholdReset">сбросить</button>
</div>

<div id="u3dItUnmatched" class="mb-2"></div>
<div class="u3d-cards-view" id="u3dItCards"></div>
<div id="u3dItServerMenu" class="ctx-menu d-none"></div>

<script>
(function () {
    var state = {
        mode: 'current', thresholds: { low: 5, warn: 75, crit: 95 },
        fromDate: '', toDate: '', itKey: '', serverNames: '', itData: null, openDetails: {},
        reqSeq: 0, loading: false, lastLoadedAt: '', refreshSec: 0, timer: null
    };

    function pctOf(v) {
        v = Number(v);
        if (!Number.isFinite(v)) return 0;
        return Math.max(0, Math.min(100, v));
    }
    function fmt(v, d) {
        return (Number.isFinite(Number(v)) ? Number(v).toFixed(d == null ? 1 : d) : '—');
    }
    function fmtDisk(gb) {
        var n = Number(gb);
        if (!Number.isFinite(n)) return '—';
        if (n > 9 * 1024) return fmt(n / 1024, 1) + ' ТБ';
        return fmt(n, 0) + ' ГБ';
    }
    function cssHex(hex) { return '#' + ('000000' + (hex >>> 0).toString(16)).slice(-6); }
    function tierColor(pct) {
        pct = Number(pct) || 0;
        var t = state.thresholds;
        if (pct < t.low) return 0x38bdf8;
        if (pct < t.warn) return 0x2fb344;
        if (pct < t.crit) return 0xf59f00;
        return 0xe64980;
    }
    function tierName(pct) {
        pct = Number(pct) || 0;
        var t = state.thresholds;
        if (pct < t.low) return 'недостаточная';
        if (pct < t.warn) return 'норма';
        if (pct < t.crit) return 'предупреждение';
        return 'критично';
    }
    function problemCellClass(pct) {
        pct = pctOf(pct);
        if (pct >= state.thresholds.crit) return ' u3d-cell-crit';
        if (pct >= state.thresholds.warn) return ' u3d-cell-warn';
        return '';
    }
    function itKindLabel(kind) {
        if (kind === 'vm') return 'ВМ';
        if (kind === 'host') return 'хост';
        if (kind === 'hw') return 'аппаратный';
        return kind || '—';
    }
    function isWarningServer(sv) {
        if (!sv || !sv.hasData) return false;
        var vals = [pctOf(sv.cpuPct), pctOf(sv.memPct)];
        if (sv.hasDisk) vals.push(pctOf(sv.diskPct));
        return Math.max.apply(null, vals) >= state.thresholds.warn;
    }
    function warningCounts(servers) {
        var hw = 0, vm = 0;
        (servers || []).forEach(function (sv) {
            if (!isWarningServer(sv)) return;
            if (sv.kind === 'vm') vm++; else hw++;
        });
        return { hw: hw, vm: vm };
    }
    function serverTableHtml(list) {
        if (!list || !list.length) return '';
        var html = '<table><tr><th>сервер</th>' +
            '<th class="u3d-num">CPU, %</th><th class="u3d-num">RAM, %</th><th class="u3d-num">диск, %</th>' +
            '<th class="u3d-num">ready, мс</th><th class="u3d-num">IOPS</th><th class="u3d-num">сеть, МБ/с</th></tr>';
        list.forEach(function (sv) {
            var has = !!sv.hasData;
            var hasDisk = !!sv.hasDisk;
            var isVM = sv.kind === 'vm';
            var cpuCell = '<td class="u3d-num' + (has ? problemCellClass(sv.cpuPct) : '') + '">' + (has ? fmt(sv.cpuPct) : '—') + '</td>';
            var memCell = '<td class="u3d-num' + (has ? problemCellClass(sv.memPct) : '') + '">' + (has ? fmt(sv.memPct) : '—') + '</td>';
            var diskCell = '<td class="u3d-num' + (hasDisk ? problemCellClass(sv.diskPct) : '') + '">' + (hasDisk ? fmt(sv.diskPct) : '—') + '</td>';
            var attrs = ' class="u3d-it-server-row" title="Правая кнопка мыши — меню действий" data-id="' + escapeItHtml(sv.id) +
                '" data-kind="' + escapeItHtml(sv.kind || '') +
                '" data-vcenter="' + escapeItHtml(sv.vcenter || '') +
                '" data-datacenter="' + escapeItHtml(sv.datacenter || '') +
                '" data-cluster="' + escapeItHtml(sv.cluster || '') +
                '" data-vmname="' + escapeItHtml(sv.vmName || '') +
                '" data-zabbix-host-id="' + escapeItHtml(sv.zabbixHostId || 0) + '"';
            html += '<tr' + attrs + '><td>' + sv.name + '</td>' + cpuCell + memCell + diskCell +
                '<td class="u3d-num">' + ((has && isVM) ? fmt(sv.cpuReadyMs) : '—') + '</td>' +
                '<td class="u3d-num">' + ((has && isVM) ? fmt((sv.diskReadIops || 0) + (sv.diskWriteIops || 0), 0) : '—') + '</td>' +
                '<td class="u3d-num">' + (has ? fmt(sv.netMb) : '—') + '</td></tr>';
        });
        return html + '</table>';
    }
    function saveItOpenDetails() {
        var host = document.getElementById('u3dItCards');
        if (!host) return;
        host.querySelectorAll('details[data-it-key][data-group]').forEach(function (d) {
            var k = d.getAttribute('data-it-key') + '|' + d.getAttribute('data-group');
            if (d.open) state.openDetails[k] = true; else delete state.openDetails[k];
        });
    }
    function captureItView() {
        var host = document.getElementById('u3dItCards');
        var sc = document.querySelector('.content-panel');
        if (!host || !sc) return null;
        var scTop = sc.getBoundingClientRect().top;
        var best = null;
        host.querySelectorAll('.u3d-card2[data-it-key]').forEach(function (card) {
            var r = card.getBoundingClientRect();
            if (r.bottom <= scTop + 1) return;
            if (!best || r.top < best.top) best = { key: card.getAttribute('data-it-key'), top: r.top };
        });
        return { key: best ? best.key : '', offset: best ? (best.top - scTop) : 0, scrollTop: sc.scrollTop };
    }
    function restoreItView(view) {
        if (!view) return;
        var sc = document.querySelector('.content-panel');
        var host = document.getElementById('u3dItCards');
        if (!sc) return;
        if (view.key && host) {
            var found = null;
            host.querySelectorAll('.u3d-card2[data-it-key]').forEach(function (card) {
                if (card.getAttribute('data-it-key') === view.key) found = card;
            });
            if (found) {
                sc.scrollTop += (found.getBoundingClientRect().top - sc.getBoundingClientRect().top) - view.offset;
                return;
            }
        }
        sc.scrollTop = view.scrollTop;
    }
    function itDatastoreTableHtml(list) {
        if (!list || !list.length) return '';
        var html = '<table><tr><th>датастор</th><th>СХД</th>' +
            '<th class="u3d-num">ёмкость, ГБ</th><th class="u3d-num">свободно, ГБ</th><th class="u3d-num">занято, %</th>' +
            '<th class="u3d-num">IOPS чт.</th><th class="u3d-num">IOPS зап.</th>' +
            '<th class="u3d-num">чтение, МБ/с</th><th class="u3d-num">запись, МБ/с</th></tr>';
        list.forEach(function (d) {
            var hp = !!d.hasPerf;
            var dsAttrs = ' class="u3d-it-ds-row" title="Правая кнопка мыши — меню действий"' +
                ' data-vcenter="' + escapeItHtml(d.vcenter || '') + '"' +
                ' data-datacenter="' + escapeItHtml(d.datacenter || '') + '"' +
                ' data-cluster="' + escapeItHtml(d.cluster || '') + '"' +
                ' data-dsname="' + escapeItHtml(d.name || '') + '"';
            html += '<tr' + dsAttrs + '><td>' + (d.name || d.uid || '—') + '</td><td>' + (d.storageSystem || '—') + '</td>' +
                '<td class="u3d-num">' + fmt(d.capacityGb, 0) + '</td><td class="u3d-num">' + fmt(d.freeSpaceGb, 0) + '</td>' +
                '<td class="u3d-num' + problemCellClass(d.percentUsed) + '">' + fmt(d.percentUsed) + '</td>' +
                '<td class="u3d-num">' + (hp ? fmt(d.readIops, 0) : '—') + '</td>' +
                '<td class="u3d-num">' + (hp ? fmt(d.writeIops, 0) : '—') + '</td>' +
                '<td class="u3d-num">' + (hp ? fmt(d.readMBps, 1) : '—') + '</td>' +
                '<td class="u3d-num">' + (hp ? fmt(d.writeMBps, 1) : '—') + '</td></tr>';
        });
        return html + '</table>';
    }
    function itLunTableHtml(list) {
        if (!list || !list.length) return '';
        var html = '<table><tr><th>LUN</th><th>СХД</th><th>сервер</th>' +
            '<th class="u3d-num">ёмкость, ГБ</th><th class="u3d-num">свободно, ГБ</th><th class="u3d-num">занято, %</th>' +
            '<th class="u3d-num">IOPS чт.</th><th class="u3d-num">IOPS зап.</th>' +
            '<th class="u3d-num">чтение, МБ/с</th><th class="u3d-num">запись, МБ/с</th></tr>';
        list.forEach(function (l) {
            var hp = !!l.hasPerf;
            var lunAttrs = ' class="u3d-it-lun-row" title="Правая кнопка мыши — меню действий"' +
                ' data-storage-id="' + escapeItHtml(l.storageSystemsId || 0) + '"' +
                ' data-vendor-lun-id="' + escapeItHtml(l.vendorLunId || '') + '"' +
                ' data-lun-name="' + escapeItHtml(l.name || '') + '"';
            html += '<tr' + lunAttrs + '><td>' + (l.name || l.uid || '—') + '</td><td>' + (l.storageSystem || '—') + '</td>' +
                '<td>' + ((l.servers || []).join('; ') || '—') + '</td>' +
                '<td class="u3d-num">' + fmt(l.capacityGb, 0) + '</td><td class="u3d-num">' + fmt(l.freeSpaceGb, 0) + '</td>' +
                '<td class="u3d-num' + problemCellClass(l.percentUsed) + '">' + fmt(l.percentUsed) + '</td>' +
                '<td class="u3d-num">' + (hp ? fmt(l.readIops, 0) : '—') + '</td>' +
                '<td class="u3d-num">' + (hp ? fmt(l.writeIops, 0) : '—') + '</td>' +
                '<td class="u3d-num">' + (hp ? fmt(l.readMBps, 1) : '—') + '</td>' +
                '<td class="u3d-num">' + (hp ? fmt(l.writeMBps, 1) : '—') + '</td></tr>';
        });
        return html + '</table>';
    }

    function sparkline(it) {
        var pts = it.points || [];
        if (pts.length < 2) return '';
        var minV = Infinity, maxV = -Infinity;
        pts.forEach(function (p) {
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
            var out = [];
            pts.forEach(function (p, i) {
                var x = pad + (w - 2 * pad) * i / (pts.length - 1);
                var raw = p[key];
                if (key === 'disk' && raw == null) raw = it.diskPct;
                var y = h - pad - (h - 2 * pad) * Math.min(100, Math.max(0, Number(raw) || 0)) / 100;
                out.push(x.toFixed(1) + ',' + y.toFixed(1));
            });
            return '<polyline fill="none" stroke="' + color + '" stroke-width="2"' +
                (dash ? ' stroke-dasharray="3 2"' : '') + ' points="' + out.join(' ') + '"/>';
        }
        var yWarn = h - pad - (h - 2 * pad) * (state.thresholds.warn / 100);
        return '<svg class="u3d-spark" viewBox="0 0 ' + w + ' ' + h + '" preserveAspectRatio="none">' +
            '<line x1="0" y1="' + (h - pad) + '" x2="' + w + '" y2="' + (h - pad) + '" stroke="rgba(148,163,184,.25)" stroke-width="1"/>' +
            '<line x1="0" y1="' + yWarn.toFixed(1) + '" x2="' + w + '" y2="' + yWarn.toFixed(1) + '" stroke="rgba(245,159,0,.35)" stroke-width="1" stroke-dasharray="2 3"/>' +
            poly('cpu', '#2fb344') + poly('mem', '#f59f00') + poly('disk', '#38bdf8', true) + '</svg>' +
            '<div class="u3d-spark-legend">' +
            '<span style="color:#2fb344">CPU ' + fmt(it.cpuPct) + '%</span> · ' +
            '<span style="color:#f59f00">RAM ' + fmt(it.memPct) + '%</span> · ' +
            '<span style="color:#38bdf8">диск ' + (it.diskKnown ? fmt(it.diskPct) + '%' : '—') + '</span>' +
            '</div>';
    }

    function itPeriodQuery() {
        var from, to;
        if (state.mode === 'daily' && state.fromDate && state.toDate) {
            from = state.fromDate; to = state.toDate;
        } else if (state.mode === '3d') {
            var d = new Date(), f = new Date(d);
            f.setDate(f.getDate() - 2);
            from = ymdDate(f); to = ymdDate(d);
        } else {
            from = ymdDate(new Date()); to = from;
        }
        return '?from=' + encodeURIComponent(from) + '&to=' + encodeURIComponent(to);
    }
    function hideItServerMenu() {
        var menu = document.getElementById('u3dItServerMenu');
        if (menu) { menu.classList.add('d-none'); menu.innerHTML = ''; }
    }
    function showItServerMenu(row, x, y) {
        var menu = document.getElementById('u3dItServerMenu');
        if (!menu) return;
        var id = row.getAttribute('data-id') || '';
        var kind = row.getAttribute('data-kind') || '';
        var vc = row.getAttribute('data-vcenter') || '';
        var dc = row.getAttribute('data-datacenter') || '';
        var cl = row.getAttribute('data-cluster') || '';
        var vm = row.getAttribute('data-vmname') || '';
        var zid = row.getAttribute('data-zabbix-host-id') || '';
        var html = '<a class="ctx-menu-item" href="/sprsrv/updatebase-tab/' + encodeURIComponent(id) + '" target="_blank" rel="noopener">Редактировать</a>';
        if (kind === 'vm') {
            var path = '/' + encodeURIComponent(vc) + '/' + encodeURIComponent(dc) + '/' + encodeURIComponent(cl) + '/' + encodeURIComponent(vm);
            html += '<a class="ctx-menu-item" href="/sprsrv/vmperfday' + path + '" target="_blank" rel="noopener">Загрузка за текущий день</a>';
            html += '<a class="ctx-menu-item" href="/sprsrv/vmperfperiod' + path + itPeriodQuery() + '" target="_blank" rel="noopener">Загрузка за период</a>';
        } else if (zid && zid !== '0') {
            var today = ymdDate(new Date());
            html += '<a class="ctx-menu-item" href="/sprsrv/zabbixperfperiod/' + encodeURIComponent(zid) +
                '?from=' + encodeURIComponent(today) + '&to=' + encodeURIComponent(today) + '" target="_blank" rel="noopener">Загрузка за текущий день</a>';
            html += '<a class="ctx-menu-item" href="/sprsrv/zabbixperfperiod/' + encodeURIComponent(zid) +
                itPeriodQuery() + '" target="_blank" rel="noopener">Загрузка за период</a>';
        } else {
            html += '<span class="ctx-menu-item text-muted" style="display:block;padding:.4rem 1rem">Загрузка за текущий день (нет Zabbix)</span>' +
                '<span class="ctx-menu-item text-muted" style="display:block;padding:.4rem 1rem">Загрузка за период (нет Zabbix)</span>';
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
    function showItDatastoreMenu(row, x, y) {
        var menu = document.getElementById('u3dItServerMenu');
        if (!menu) return;
        var vc = row.getAttribute('data-vcenter') || '';
        var dc = row.getAttribute('data-datacenter') || '';
        var cl = row.getAttribute('data-cluster') || '';
        var name = row.getAttribute('data-dsname') || '';
        var html = '';
        if (vc && name) {
            var path = '/' + [vc, dc, cl, name].map(encodeURIComponent).join('/');
            var today = ymdDate(new Date());
            html += '<a class="ctx-menu-item" href="/sprsrv/datastoremetricsview' + path +
                '?from=' + encodeURIComponent(today) + '&to=' + encodeURIComponent(today) +
                '" target="_blank" rel="noopener">Метрики датастора: сейчас</a>';
            html += '<a class="ctx-menu-item" href="/sprsrv/datastoremetricsrecent' + path +
                '" target="_blank" rel="noopener">Метрики датастора: за 3 суток</a>';
            html += '<a class="ctx-menu-item" href="/sprsrv/datastoremetricsview' + path + itPeriodQuery() +
                '" target="_blank" rel="noopener">Метрики датастора: посуточно</a>';
        } else {
            html += '<span class="ctx-menu-item text-muted" style="display:block;padding:.4rem 1rem">Нет идентификатора датастора</span>';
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

    function showItLunMenu(row, x, y) {
        var menu = document.getElementById('u3dItServerMenu');
        if (!menu) return;
        var sid = row.getAttribute('data-storage-id') || '';
        var vid = row.getAttribute('data-vendor-lun-id') || '';
        if (!vid) vid = row.getAttribute('data-lun-name') || '';
        var html = '';
        if (sid && sid !== '0' && vid) {
            var path = '/' + encodeURIComponent(sid) + '/' + encodeURIComponent(vid);
            var today = ymdDate(new Date());
            html += '<a class="ctx-menu-item" href="/sprsrv/lunmetricsview' + path +
                '?from=' + encodeURIComponent(today) + '&to=' + encodeURIComponent(today) +
                '" target="_blank" rel="noopener">Метрики LUN: сейчас</a>';
            html += '<a class="ctx-menu-item" href="/sprsrv/lunmetricsrecent' + path +
                '" target="_blank" rel="noopener">Метрики LUN: за 3 суток</a>';
            html += '<a class="ctx-menu-item" href="/sprsrv/lunmetricsview' + path + itPeriodQuery() +
                '" target="_blank" rel="noopener">Метрики LUN: посуточно</a>';
        } else {
            html += '<span class="ctx-menu-item text-muted" style="display:block;padding:.4rem 1rem">Метрики LUN: нет данных</span>';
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

    function showItPrompt(text) {
        var unmatched = document.getElementById('u3dItUnmatched');
        if (unmatched) unmatched.innerHTML = '';
        var host = document.getElementById('u3dItCards');
        if (host) {
            host.innerHTML = '<div class="alert alert-secondary">' +
                (text || 'Выберите ИТ-систему или укажите имена серверов и нажмите «Показать».') + '</div>';
        }
        var status = document.getElementById('u3dStatus');
        if (status) {
            status.classList.remove('u3d-status-loading');
            status.textContent = 'выберите ИТ-систему/серверы и нажмите «Показать»';
        }
    }

    function renderUnmatchedServers() {
        var host = document.getElementById('u3dItUnmatched');
        if (!host) return;
        var list = (state.itData && state.itData.unmatchedServers) || [];
        if (!list.length) {
            host.innerHTML = '';
            return;
        }
        var items = list.map(function (name) {
            return '<li>' + escapeItHtml(name) + '</li>';
        }).join('');
        host.innerHTML = '<div class="alert alert-warning mb-2">' +
            '<div class="fw-semibold">Не найдена привязка к ИТ-системе:</div>' +
            '<ul class="mb-0 mt-1 ps-3">' + items + '</ul></div>';
    }

    function renderItCards() {
        var host = document.getElementById('u3dItCards');
        if (!host) return;
        renderUnmatchedServers();
        var savedView = captureItView();
        saveItOpenDetails();
        host.innerHTML = '';
        var items = (state.itData && state.itData.itSystems) || [];
        if (!state.itKey) {
            items = items.slice().sort(function (a, b) {
                var la = Math.max(pctOf(a.cpuPct), pctOf(a.memPct), pctOf(a.diskPct));
                var lb = Math.max(pctOf(b.cpuPct), pctOf(b.memPct), pctOf(b.diskPct));
                if (lb !== la) return lb - la;
                return String(a.name).localeCompare(String(b.name));
            });
        }
        if (!items.length) {
            var empty = document.createElement('div');
            empty.className = 'alert alert-secondary';
            empty.style.gridColumn = '1/-1';
            empty.textContent = (state.itKey || state.serverNames.trim()) ? 'Нет ИТ-систем с серверами по выбранному фильтру.' : 'Выберите ИТ-систему или укажите имена серверов и нажмите «Показать».';
            host.appendChild(empty);
            restoreItView(savedView);
            return;
        }
        var maxIops = 1, maxNet = 1;
        items.forEach(function (it) {
            maxIops = Math.max(maxIops, (it.diskReadIops || 0) + (it.diskWriteIops || 0));
            maxNet = Math.max(maxNet, it.netMb || 0);
        });
        items.forEach(function (it) {
            var maxPct = Math.max(pctOf(it.cpuPct), pctOf(it.memPct), pctOf(it.diskPct));
            var wc = warningCounts(it.servers);
            var card = document.createElement('div');
            card.className = 'u3d-card2';
            card.setAttribute('data-it-key', it.key);
            card.style.borderLeft = '4px solid ' + cssHex(tierColor(maxPct));
            var html = '<div class="u3d-card-head"><h6>' + it.name + ' <span class="badge text-bg-secondary">' + it.key + '</span>' +
                ' <span class="badge text-bg-secondary">' + tierName(maxPct) + '</span></h6></div>' +
                '<div class="sub">серверов ' + it.serverCount + ' · ВМ ' + it.vmCount + ' · аппаратных/хостов ' + it.hwCount + '</div>' +
                '<div class="sub">CPU (ядра/vCPU) <b>' + (it.cores || 0) + '</b> · RAM <b>' + fmt(it.ramGb, 0) + '</b> ГБ · диск <b>' + fmtDisk(it.diskGb) + '</b></div>';
            if (wc.hw || wc.vm) {
                html += '<div class="u3d-it-card-warnings"><span class="small text-muted">Предупреждения:</span>' +
                    (wc.hw ? ' <span class="badge text-bg-warning">аппаратные серверы: ' + wc.hw + '</span>' : '') +
                    (wc.vm ? ' <span class="badge text-bg-danger">виртуальные машины: ' + wc.vm + '</span>' : '') + '</div>';
            }
            [['CPU', it.cpuPct], ['RAM', it.memPct], ['диск', it.diskPct]].forEach(function (m) {
                var pct = pctOf(m[1]);
                var color = cssHex(tierColor(pct));
                var val = (m[0] === 'диск' && !it.diskKnown) ? '—' : (fmt(pct) + '%');
                html += '<div class="u3d-meter-row"><span>' + m[0] + '</span><span class="u3d-meter"><i style="width:' +
                    (m[0] === 'диск' && !it.diskKnown ? 0 : pct) + '%;background:' + color + '"></i></span><span>' + val + '</span></div>';
            });
            var iops = (it.diskReadIops || 0) + (it.diskWriteIops || 0);
            var iopsW = Math.min(100, 100 * iops / maxIops);
            var netW = Math.min(100, 100 * (it.netMb || 0) / maxNet);
            html += '<div class="u3d-meter-row"><span>IOPS</span><span class="u3d-meter"><i style="width:' + iopsW +
                '%;background:#8b5cf6"></i></span><span>' + fmt(iops, 0) + '</span></div>' +
                '<div class="u3d-meter-row"><span>сеть</span><span class="u3d-meter"><i style="width:' + netW +
                '%;background:#38bdf8"></i></span><span>' + fmt(it.netMb) + ' МБ/с</span></div>' +
                '<div class="sub">диск: чтение ' + fmt(it.diskReadMb) + ' МБ/с · запись ' + fmt(it.diskWriteMb) + ' МБ/с</div>';
            html += sparkline(it);
            var hwServers = (it.servers || []).filter(function (sv) { return sv.kind !== 'vm'; });
            var vmServers = (it.servers || []).filter(function (sv) { return sv.kind === 'vm'; });
            if (hwServers.length) {
                var hwOpen = state.openDetails[it.key + '|hw'] ? ' open' : '';
                html += '<details data-it-key="' + escapeItHtml(it.key) + '" data-group="hw"' + hwOpen + '><summary>аппаратные серверы (' + hwServers.length + ')</summary>' +
                    serverTableHtml(hwServers) + '</details>';
            }
            var luns = it.luns || [];
            if (luns.length) {
                var lunOpen = state.openDetails[it.key + '|luns'] ? ' open' : '';
                html += '<details data-it-key="' + escapeItHtml(it.key) + '" data-group="luns"' + lunOpen + '><summary>LUN СХД (' + luns.length + ')</summary>' +
                    itLunTableHtml(luns) + '</details>';
            }
            if (vmServers.length) {
                var vmOpen = state.openDetails[it.key + '|vm'] ? ' open' : '';
                html += '<details data-it-key="' + escapeItHtml(it.key) + '" data-group="vm"' + vmOpen + '><summary>виртуальные машины (' + vmServers.length + ')</summary>' +
                    serverTableHtml(vmServers) + '</details>';
            }
            var datastores = it.datastores || [];
            if (datastores.length) {
                var dsOpen = state.openDetails[it.key + '|datastores'] ? ' open' : '';
                html += '<details data-it-key="' + escapeItHtml(it.key) + '" data-group="datastores"' + dsOpen + '><summary>датасторы VM (' + datastores.length + ')</summary>' +
                    itDatastoreTableHtml(datastores) + '</details>';
            }
            card.innerHTML = html;
            host.appendChild(card);
        });
        restoreItView(savedView);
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
        var scope = state.itKey ? 'ИТ система ' + state.itKey : 'все ИТ системы';
        if (state.serverNames.trim()) {
            scope = 'серверы: ' + state.serverNames.trim() + (state.itKey ? ' · ИТ система ' + state.itKey : '');
        }
        status.classList.remove('u3d-status-loading');
        var unmatchedCount = (state.itData && state.itData.unmatchedServers && state.itData.unmatchedServers.length) || 0;
        status.textContent = 'данные актуальны · ' + scope + ' · ' + loadRangeLabel() + ' · обновлено ' + state.lastLoadedAt +
            (unmatchedCount ? ' · без привязки к ИТ системе: ' + unmatchedCount : '');
    }
    function load() {
        var status = document.getElementById('u3dStatus');
        var serverQuery = state.serverNames.trim();
        if (!state.itKey && !serverQuery) {
            state.reqSeq++;
            state.itData = null;
            showItPrompt();
            return;
        }
        var seq = ++state.reqSeq;
        showLoading(true);
        var q = '?mode=' + encodeURIComponent(state.mode);
        if (state.mode === 'daily') {
            if (state.fromDate) q += '&from=' + encodeURIComponent(state.fromDate);
            if (state.toDate) q += '&to=' + encodeURIComponent(state.toDate);
        }
        if (state.itKey) q += '&it=' + encodeURIComponent(state.itKey);
        if (serverQuery) q += '&servers=' + encodeURIComponent(serverQuery);
        fetch('/sprsrv/utilizationitsystems/data' + q, { credentials: 'same-origin' })
            .then(function (r) { if (!r.ok) throw new Error('HTTP ' + r.status); return r.json(); })
            .then(function (data) {
                if (seq !== state.reqSeq) return;
                state.itData = data;
                state.lastLoadedAt = new Date().toLocaleTimeString();
                renderItCards();
                showLoading(false);
                showLoadedStatus();
            })
            .catch(function (e) {
                if (seq !== state.reqSeq) return;
                showLoading(false);
                status.classList.remove('u3d-status-loading');
                status.textContent = 'ошибка обновления: ' + e.message + (state.lastLoadedAt ? ' · показаны данные от ' + state.lastLoadedAt : '');
            });
    }

    function ymdDate(d) {
        var p = function (n) { return (n < 10 ? '0' : '') + n; };
        return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate());
    }
    function initDateRange() {
        var to = new Date(), from = new Date();
        from.setDate(from.getDate() - 6);
        state.toDate = ymdDate(to);
        state.fromDate = ymdDate(from);
        var fi = document.getElementById('u3dFrom'), ti = document.getElementById('u3dTo');
        if (fi) fi.value = state.fromDate;
        if (ti) { ti.value = state.toDate; ti.max = ymdDate(new Date()); }
    }
    function applyDateRangeVisibility() {
        var el = document.getElementById('u3dDateRange');
        if (el) el.hidden = state.mode !== 'daily';
    }
    function clampInt(v, min, max, def) {
        v = parseInt(v, 10);
        if (!Number.isFinite(v)) return def;
        return Math.max(min, Math.min(max, v));
    }
    function loadThresholds() {
        try {
            var t = JSON.parse(localStorage.getItem('u3dItThresholds') || 'null');
            if (t && Number.isFinite(Number(t.low)) && Number.isFinite(Number(t.warn)) && Number.isFinite(Number(t.crit))) {
                state.thresholds.low = clampInt(t.low, 0, 99, 5);
                state.thresholds.warn = clampInt(t.warn, 1, 100, 75);
                state.thresholds.crit = clampInt(t.crit, 1, 100, 95);
            }
        } catch (e) {}
        syncThresholdInputs();
        updateLegend();
    }
    function syncThresholdInputs() {
        var t = state.thresholds;
        var low = document.getElementById('u3dLow'), warn = document.getElementById('u3dWarn'), crit = document.getElementById('u3dCrit');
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
        try { localStorage.setItem('u3dItThresholds', JSON.stringify(state.thresholds)); } catch (e) {}
        renderItCards();
    }

    function itDatalistItems() {
        var list = document.getElementById('u3dItList');
        if (!list) return [];
        return Array.prototype.map.call(list.options, function (o) {
            return { key: o.value || '', label: o.getAttribute('label') || o.textContent || '' };
        });
    }
    function escapeItHtml(s) {
        var d = document.createElement('div');
        d.textContent = s == null ? '' : String(s);
        return d.innerHTML;
    }
    function hideItResults() {
        var results = document.getElementById('u3dItResults');
        if (!results) return;
        results.classList.add('d-none');
        results.innerHTML = '';
    }
    function renderItResults(query) {
        var results = document.getElementById('u3dItResults');
        var input = document.getElementById('u3dItSearch');
        if (!results || !input) return;
        var q = (query || '').trim().toLowerCase();
        var items = itDatalistItems();
        var matches = q ? items.filter(function (it) {
            return it.key.toLowerCase().indexOf(q) >= 0 || it.label.toLowerCase().indexOf(q) >= 0;
        }) : items;
        matches = matches.slice(0, 50);
        if (!matches.length) {
            results.innerHTML = '<div class="list-group-item text-muted">Ничего не найдено</div>';
            results.classList.remove('d-none');
            return;
        }
        results.innerHTML = '';
        matches.forEach(function (it) {
            var row = document.createElement('button');
            row.type = 'button';
            row.className = 'list-group-item list-group-item-action';
            row.innerHTML = '<div>' + escapeItHtml(it.key) + (it.label ? ' — ' + escapeItHtml(it.label) : '') + '</div>';
            row.addEventListener('click', function () {
                input.value = it.key;
                state.itKey = it.key;
                var hint = document.getElementById('u3dItHint');
                if (hint) hint.textContent = it.label ? (it.key + ' — ' + it.label) : it.key;
                hideItResults();
                state.itData = null;
                showItPrompt('Выбрана ИТ-система ' + it.key + ' — нажмите «Показать».');
            });
            results.appendChild(row);
        });
        results.classList.remove('d-none');
    }
    var serverSuggestionTimer = null, serverSuggestionSeq = 0;

    function hideServerResults() {
        var results = document.getElementById('u3dServerResults');
        if (!results) return;
        results.classList.add('d-none');
        results.innerHTML = '';
    }
    function serverTokenAtEnd(input) {
        if (!input) return { start: 0, token: '' };
        var value = input.value || '';
        var m = value.match(/[^\s;,|]*$/);
        var token = m ? m[0] : '';
        return { start: value.length - token.length, token: token };
    }
    function pickServerSuggestion(item) {
        var input = document.getElementById('u3dServerSearch');
        if (!input || !item) return;
        var ctx = serverTokenAtEnd(input);
        var value = input.value || '';
        var selected = item.name || item.fqdn || '';
        if (!selected) return;
        input.value = value.slice(0, ctx.start) + selected + value.slice(ctx.start + ctx.token.length);
        input.focus();
        hideServerResults();
    }
    function renderServerResults(items) {
        var results = document.getElementById('u3dServerResults');
        if (!results) return;
        results.innerHTML = '';
        if (!items || !items.length) {
            results.innerHTML = '<div class="list-group-item text-muted small">Ничего не найдено</div>';
            results.classList.remove('d-none');
            return;
        }
        items.forEach(function (it) {
            var row = document.createElement('button');
            row.type = 'button';
            row.className = 'list-group-item list-group-item-action small';
            row.innerHTML = '<div>' + escapeItHtml(it.name || it.fqdn || '') + '</div>' +
                (it.fqdn && it.fqdn !== it.name ? '<small class="text-muted">' + escapeItHtml(it.fqdn) + '</small>' : '');
            row.addEventListener('mousedown', function (e) {
                e.preventDefault();
                pickServerSuggestion(it);
            });
            results.appendChild(row);
        });
        results.classList.remove('d-none');
    }
    function queryServerSuggestions() {
        var input = document.getElementById('u3dServerSearch');
        if (!input) return;
        var ctx = serverTokenAtEnd(input);
        var q = ctx.token.trim();
        if (!q) { hideServerResults(); return; }
        var my = ++serverSuggestionSeq;
        fetch('/sprsrv/utilizationitsystems/serversearch?q=' + encodeURIComponent(q), { credentials: 'same-origin' })
            .then(function (r) { return r.json(); })
            .then(function (items) { if (my === serverSuggestionSeq) renderServerResults(items); })
            .catch(function () { if (my === serverSuggestionSeq) hideServerResults(); });
    }

    function resolveItInput() {
        var input = document.getElementById('u3dItSearch'), hint = document.getElementById('u3dItHint');
        if (!input) return true;
        var raw = input.value.trim();
        if (!raw) { state.itKey = ''; if (hint) hint.textContent = ''; return true; }
        var lower = raw.toLowerCase();
        var items = itDatalistItems();
        var exact = items.filter(function (it) {
            return it.key.toLowerCase() === lower || it.label.toLowerCase() === lower;
        })[0];
        if (!exact) {
            var matches = items.filter(function (it) {
                return it.key.toLowerCase().indexOf(lower) >= 0 || it.label.toLowerCase().indexOf(lower) >= 0;
            });
            if (matches.length === 1) exact = matches[0];
        }
        if (exact) {
            state.itKey = exact.key;
            input.value = exact.key;
            if (hint) hint.textContent = exact.label ? (exact.key + ' — ' + exact.label) : exact.key;
        } else {
            state.itKey = raw;
            if (hint) hint.textContent = items.length ? 'Не найдено в справочнике — использую как код' : '';
        }
        return true;
    }
    function applyItFilter() {
        if (!resolveItInput()) return;
        var serverInput = document.getElementById('u3dServerSearch');
        if (serverInput) state.serverNames = serverInput.value.trim();
        hideItResults();
        load();
    }
    function restartTimer() {
        if (state.timer) { clearInterval(state.timer); state.timer = null; }
        if (state.refreshSec > 0) state.timer = setInterval(load, state.refreshSec * 1000);
    }

    document.querySelectorAll('#u3dMode button').forEach(function (b) {
        b.addEventListener('click', function () {
            document.querySelectorAll('#u3dMode button').forEach(function (x) { x.classList.remove('active'); });
            b.classList.add('active');
            state.mode = b.dataset.mode;
            applyDateRangeVisibility();
            load();
        });
    });
    document.getElementById('u3dRefresh').addEventListener('click', load);
    document.getElementById('u3dRefreshSec').addEventListener('change', function (e) {
        state.refreshSec = parseInt(e.target.value, 10) || 0;
        restartTimer();
    });
    document.getElementById('u3dItShow').addEventListener('click', applyItFilter);
    document.getElementById('u3dItReset').addEventListener('click', function () {
        var input = document.getElementById('u3dItSearch');
        if (input) input.value = '';
        var serverInput = document.getElementById('u3dServerSearch');
        if (serverInput) serverInput.value = '';
        hideServerResults();
        state.itKey = '';
        state.serverNames = '';
        var hint = document.getElementById('u3dItHint');
        if (hint) hint.textContent = '';
        state.itData = null;
        state.reqSeq++;
        showItPrompt();
    });
    document.getElementById('u3dItSearch').addEventListener('keydown', function (e) {
        if (e.key === 'Enter') { e.preventDefault(); applyItFilter(); hideItResults(); }
        if (e.key === 'Escape') hideItResults();
    });
    document.getElementById('u3dServerSearch').addEventListener('keydown', function (e) {
        if (e.key === 'Enter') { e.preventDefault(); hideServerResults(); applyItFilter(); }
        if (e.key === 'Escape') hideServerResults();
    });
    document.getElementById('u3dServerSearch').addEventListener('input', function () {
        clearTimeout(serverSuggestionTimer);
        serverSuggestionTimer = setTimeout(queryServerSuggestions, 180);
    });
    document.getElementById('u3dServerSearch').addEventListener('focus', function () {
        queryServerSuggestions();
    });
    document.getElementById('u3dServerSearch').addEventListener('blur', function () {
        setTimeout(hideServerResults, 150);
    });
    document.getElementById('u3dItSearch').addEventListener('input', function (e) {
        renderItResults(e.target.value);
    });
    document.getElementById('u3dItSearch').addEventListener('focus', function (e) {
        renderItResults(e.target.value);
    });
    document.addEventListener('click', function (e) {
        var input = document.getElementById('u3dItSearch');
        var results = document.getElementById('u3dItResults');
        if (input && results && e.target !== input && !results.contains(e.target)) hideItResults();
        var serverInput = document.getElementById('u3dServerSearch');
        var serverResults = document.getElementById('u3dServerResults');
        if (serverInput && serverResults && e.target !== serverInput && !serverResults.contains(e.target)) hideServerResults();
    });
    document.getElementById('u3dFrom').addEventListener('change', function (e) {
        state.fromDate = e.target.value;
        if (state.mode === 'daily') load();
    });
    document.getElementById('u3dTo').addEventListener('change', function (e) {
        state.toDate = e.target.value;
        if (state.mode === 'daily') load();
    });
    document.getElementById('u3dLow').addEventListener('change', applyThresholds);
    document.getElementById('u3dWarn').addEventListener('change', applyThresholds);
    document.getElementById('u3dCrit').addEventListener('change', applyThresholds);
    document.getElementById('u3dThresholdReset').addEventListener('click', function () {
        state.thresholds = { low: 5, warn: 75, crit: 95 };
        syncThresholdInputs();
        updateLegend();
        try { localStorage.removeItem('u3dItThresholds'); } catch (e) {}
        renderItCards();
    });

    document.getElementById('u3dItCards').addEventListener('contextmenu', function (e) {
        var lunTr = e.target.closest('tr.u3d-it-lun-row');
        if (lunTr) {
            e.preventDefault();
            showItLunMenu(lunTr, e.clientX, e.clientY);
            return;
        }
        var dsTr = e.target.closest('tr.u3d-it-ds-row');
        if (dsTr) {
            e.preventDefault();
            showItDatastoreMenu(dsTr, e.clientX, e.clientY);
            return;
        }
        var tr = e.target.closest('tr.u3d-it-server-row');
        if (!tr) return;
        e.preventDefault();
        showItServerMenu(tr, e.clientX, e.clientY);
    });
    document.addEventListener('click', hideItServerMenu);
    document.addEventListener('scroll', hideItServerMenu, true);
    window.addEventListener('resize', hideItServerMenu);
    document.addEventListener('contextmenu', function (e) {
        if (!e.target.closest('tr.u3d-it-server-row') && !e.target.closest('tr.u3d-it-ds-row') && !e.target.closest('tr.u3d-it-lun-row') && !e.target.closest('#u3dItServerMenu')) hideItServerMenu();
    });
    document.getElementById('u3dItServerMenu').addEventListener('click', function (e) { e.stopPropagation(); });

    initDateRange();
    applyDateRangeVisibility();
    loadThresholds();
    load();
    restartTimer();
})();
</script>
