<div class="hero-text mb-3">
    <h2>Алерты vCenter</h2>
    <p class="text-muted small mb-0">Сработавшие алармы vCenter из vcenter_alarm (синхронизация metrics_grpc). Критичные — статус <b>red</b>; снятые и журнал переходов хранятся 30 суток.</p>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}

<div class="mb-3 small">
{{if .SyncRows}}
    {{range .SyncRows}}
    <span class="badge {{if .LastError}}text-bg-danger{{else}}text-bg-secondary{{end}} me-2 mb-1">
        {{.Vcenter}}: {{if .LastSyncText}}синхр. {{.LastSyncText}}{{else}}нет успешной синхронизации{{end}}
        · активных {{.ActiveCount}} · критичных {{.CriticalCount}}
        {{if .LastError}} · ошибка: {{.LastError}}{{end}}
    </span>
    {{end}}
{{else}}
    <span class="text-muted">Синхронизация алармов ещё не выполнялась (ожидается запуск metrics_grpc).</span>
{{end}}
</div>

<form method="GET" id="alarmFilterForm">
    <input type="hidden" name="page" id="pageField" value="{{.Page}}">
    <input type="hidden" name="pagesize" id="pageSizeField" value="{{.PageSize}}">
    <div class="hw-filter-bar mb-3 p-3 rounded border">
    <div class="row g-2 align-items-end">
        <div class="col-6 col-md-2">
            <label class="form-label small mb-1" for="status">Статус</label>
            <select class="form-select form-select-sm" id="status" name="status">
                {{range .StatusList}}
                <option value="{{.}}" {{if eq . $.CurStatus}}selected{{end}}>
                    {{if eq . "all"}}все{{else if eq . "red"}}критично (red){{else if eq . "yellow"}}предупреждение{{else if eq . "green"}}норма{{else}}нет данных{{end}}
                </option>
                {{end}}
            </select>
        </div>
        <div class="col-6 col-md-2">
            <label class="form-label small mb-1" for="active">Активность</label>
            <select class="form-select form-select-sm" id="active" name="active">
                <option value="active" {{if eq .CurActive "active"}}selected{{end}}>только активные</option>
                <option value="cleared" {{if eq .CurActive "cleared"}}selected{{end}}>снятые</option>
                <option value="all" {{if eq .CurActive "all"}}selected{{end}}>все</option>
            </select>
        </div>
        <div class="col-6 col-md-2">
            <label class="form-label small mb-1" for="vcenter">vCenter</label>
            <input class="form-control form-control-sm" id="vcenter" name="vcenter" value="{{.CurVcenter}}" placeholder="например, vc-01">
        </div>
        <div class="col-6 col-md-2">
            <label class="form-label small mb-1" for="cluster">Кластер</label>
            <input class="form-control form-control-sm" id="cluster" name="cluster" value="{{.CurCluster}}" placeholder="имя кластера">
        </div>
        <div class="col-6 col-md-2">
            <label class="form-label small mb-1" for="search">Поиск по аларму</label>
            <input class="form-control form-control-sm" id="search" name="search" value="{{.CurSearch}}" placeholder="имя аларма">
        </div>
        <div class="col-12 col-md-2 d-flex gap-2">
            <button class="btn btn-primary btn-sm" type="submit">Применить</button>
            <a class="btn btn-outline-secondary btn-sm" href="/admin/vcenteralarms">Сброс</a>
        </div>
    </div>
    <div class="d-flex flex-wrap gap-2 mt-3">
        <a class="btn btn-outline-primary btn-sm" href="?{{.BaseQuery}}&export=xlsx">Выгрузить XLSX</a>
        <a class="btn btn-outline-secondary btn-sm" href="?{{.BaseQuery}}&export=csv">Выгрузить CSV</a>
        <span class="text-muted small align-self-center">Экспорт учитывает выбранные фильтры и выгружает все строки.</span>
    </div>
    <div class="row mt-2">
        <div class="col-12 d-flex flex-wrap align-items-center gap-3">
            <span class="text-muted small">Найдено записей: {{.TotalRecords}}</span>
            <div class="form-check form-switch ms-auto mb-0">
                <input class="form-check-input" type="checkbox" id="alarmFilterStickyToggle" onchange="alarmToggleFilterSticky(this.checked)">
                <label class="form-check-label small text-muted" for="alarmFilterStickyToggle">Закреплять фильтр вверху экрана</label>
            </div>
        </div>
    </div>
    </div>

<table class="table table-bordered table-striped table-hover align-middle spr-classic-table">
    <thead>
        <tr>
            <th>Статус</th>
            <th>vCenter</th>
            <th>Кластер</th>
            <th>Объект</th>
            <th>Аларм</th>
            <th>Описание</th>
            <th>Сработал</th>
            <th>Подтв.</th>
            <th>Активен</th>
            <th>Последний раз</th>
        </tr>
    </thead>
    <tbody>
        {{range .Rows}}
        <tr class="{{if not .Active}}table-secondary{{end}}">
            <td>
                {{if eq .Status "red"}}<span class="badge text-bg-danger">критично</span>
                {{else if eq .Status "yellow"}}<span class="badge text-bg-warning">предупреждение</span>
                {{else if eq .Status "green"}}<span class="badge text-bg-success">норма</span>
                {{else}}<span class="badge text-bg-secondary">{{.Status}}</span>{{end}}
            </td>
            <td>{{.Vcenter}}</td>
            <td>{{if .Cluster}}{{.Cluster}}{{else}}—{{end}}{{if .Datacenter}}<br><small>{{.Datacenter}}</small>{{end}}</td>
            <td>{{if eq .EntityType "VirtualMachine"}}ВМ{{else if eq .EntityType "HostSystem"}}хост{{else if eq .EntityType "Datastore"}}датастор{{else if eq .EntityType "ClusterComputeResource"}}кластер{{else if eq .EntityType "ResourcePool"}}пул{{else if eq .EntityType "Datacenter"}}датацентр{{else}}{{.EntityType}}{{end}}<br><small>{{.EntityName}}</small></td>
            <td>{{.AlarmName}}</td>
            <td><small>{{.AlarmDescription}}</small></td>
            <td>{{if .TriggeredAt.IsZero}}—{{else}}{{.TriggeredAt.Format "2006-01-02 15:04:05"}}{{end}}</td>
            <td>{{if .Acknowledged}}да{{else}}нет{{end}}{{if .AcknowledgedBy}}<br><small>{{.AcknowledgedBy}}</small>{{end}}</td>
            <td>{{if .Active}}<span class="badge text-bg-success">да</span>{{else}}<span class="badge text-bg-secondary">снят</span>{{end}}</td>
            <td>{{if .LastSeen.IsZero}}—{{else}}{{.LastSeen.Format "2006-01-02 15:04:05"}}{{end}}</td>
        </tr>
        {{else}}
        <tr><td colspan="10" class="text-center text-muted py-4">Алармов по выбранным условиям нет</td></tr>
        {{end}}
    </tbody>
</table>

    <div class="pager-bar pager-bar-sticky d-flex flex-wrap align-items-center justify-content-between gap-2 mt-2">
        <div class="text-muted small">
            Показано {{.PageFrom}}&ndash;{{.PageTo}} из {{.TotalRecords}}
        </div>
        <div class="d-flex align-items-center gap-2">
            <label for="pageSizeSelect" class="small text-muted mb-0">На странице:</label>
            <select id="pageSizeSelect" class="form-select form-select-sm pager-pagesize" style="width:auto;" onchange="alarmPagerChangePageSize(this.value)">
                <option value="25" {{if eq .PageSize 25}}selected{{end}}>25</option>
                <option value="50" {{if eq .PageSize 50}}selected{{end}}>50</option>
                <option value="100" {{if eq .PageSize 100}}selected{{end}}>100</option>
                <option value="200" {{if eq .PageSize 200}}selected{{end}}>200</option>
            </select>
            <div class="btn-group pager-nav" role="group" aria-label="Постраничная навигация">
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="alarmPagerGoTo(1)" {{if eq .Page 1}}disabled{{end}} title="Первая страница">&laquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="alarmPagerGoTo({{.Page}}-1)" {{if eq .Page 1}}disabled{{end}} title="Предыдущая страница">&lsaquo;</button>
                <span class="btn btn-sm disabled border-0 px-2">Стр. {{.Page}} из {{.TotalPages}}</span>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="alarmPagerGoTo({{.Page}}+1)" {{if eq .Page .TotalPages}}disabled{{end}} title="Следующая страница">&rsaquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="alarmPagerGoTo({{.TotalPages}})" {{if eq .Page .TotalPages}}disabled{{end}} title="Последняя страница">&raquo;</button>
            </div>
        </div>
    </div>
</form>

<script>
    // Закрепление панели фильтра и расчёт отступа sticky-заголовка таблицы —
    // тот же приём, что в /sprsrv/hwconflist.
    (function () {
        var STORAGE_KEY = 'vcenteralarms.filterSticky';
        var bar = document.querySelector('.hw-filter-bar');
        var toggle = document.getElementById('alarmFilterStickyToggle');
        if (!bar || !toggle) return;

        function updateTheadOffset() {
            var offset = 0;
            if (!bar.classList.contains('hw-filter-bar-unpinned')) {
                offset = bar.offsetHeight;
            }
            document.documentElement.style.setProperty('--spr-thead-top', offset + 'px');
        }

        function applySticky(sticky) {
            bar.classList.toggle('hw-filter-bar-unpinned', !sticky);
            toggle.checked = sticky;
            updateTheadOffset();
        }

        var stored = null;
        try { stored = localStorage.getItem(STORAGE_KEY); } catch (e) {}
        applySticky(stored === null ? true : stored === '1');

        window.alarmToggleFilterSticky = function (sticky) {
            applySticky(sticky);
            try { localStorage.setItem(STORAGE_KEY, sticky ? '1' : '0'); } catch (e) {}
        };

        window.addEventListener('resize', updateTheadOffset);
        window.addEventListener('load', updateTheadOffset);
    })();

function alarmPagerGoTo(page) {
    var form = document.getElementById('alarmFilterForm');
    var field = document.getElementById('pageField');
    if (!form || !field) return;
    if (page < 1) page = 1;
    field.value = page;
    form.submit();
}
function alarmPagerChangePageSize(size) {
    var form = document.getElementById('alarmFilterForm');
    var sizeField = document.getElementById('pageSizeField');
    var field = document.getElementById('pageField');
    if (!form || !sizeField) return;
    sizeField.value = size;
    if (field) field.value = 1;
    form.submit();
}
</script>
