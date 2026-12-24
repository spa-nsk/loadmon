<div class="hero-text mb-3">
    <h2>Проверка «Местоположение» и «Размещение» (Итилиум)</h2>
    <p class="text-muted small mb-0">
        Проверяет через Итилиум API (getCU) заполненность и согласованность полей
        «Местоположение» (<code>where</code>) и «Размещение» (<code>linksUnit</code>)
        для всех типов оборудования, участвующих в импорте:
        <b>{{range $i, $c := .Classes}}{{if $i}}, {{end}}{{$c.ClassName}}{{end}}</b>.
        Название ЦОД перед « / » в поле «Размещение» может отличаться от адреса
        в «Местоположении» (colocation) — это не считается ошибкой.
        Для блейд-серверов размещение наследуется от блейд-корзины (КЕ 159),
        поэтому собственные поля «Местоположение»/«Размещение» у блейда не требуются.
        Для статусов «Списан», «В пути» и «На складе» отсутствие размещения
        и/или местоположения нормально; для Москвы/Санкт-Петербурга/Севастополя
        код ОКТМО заведён, предупреждений по нему нет.
    </p>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}

<form id="checkLocationFilterForm" method="GET" class="checkitilium-filter-bar mb-3 p-3 rounded border">
    {{if not .HasResult}}<input type="hidden" name="run" value="1">{{end}}
    <input type="hidden" name="page" id="checkLocationPageField" value="{{.Page}}">

    <div class="row g-3 align-items-end">
        <div class="col-6 col-md-2">
            <label for="checkLocationClass" class="form-label">Тип оборудования</label>
            <select id="checkLocationClass" name="cuclass" class="form-select" onchange="checkLocationResetPage()">
                <option value="all" {{if eq .CurClass "all"}}selected{{end}}>Все</option>
                {{range $c := .Classes}}
                <option value="{{$c.CUClass}}" {{if eq $.CurClass (printf "%d" $c.CUClass)}}selected{{end}}>{{$c.CUClass}} — {{$c.ClassName}}</option>
                {{end}}
            </select>
        </div>
        <div class="col-6 col-md-2">
            <label for="checkLocationState" class="form-label">Результат</label>
            <select id="checkLocationState" name="state" class="form-select" onchange="checkLocationResetPage()">
                <option value="problems" {{if eq .CurState "problems"}}selected{{end}}>С замечаниями</option>
                <option value="all" {{if eq .CurState "all"}}selected{{end}}>Все</option>
                <option value="errors" {{if eq .CurState "errors"}}selected{{end}}>Только ошибки</option>
                <option value="warnings" {{if eq .CurState "warnings"}}selected{{end}}>Только предупреждения</option>
                <option value="skipped" {{if eq .CurState "skipped"}}selected{{end}}>Пропущенные</option>
                <option value="ok" {{if eq .CurState "ok"}}selected{{end}}>Без замечаний</option>
            </select>
        </div>
        <div class="col-6 col-md-2">
            <label for="checkLocationStatus" class="form-label">Статус Итилиум</label>
            <input type="text" id="checkLocationStatus" name="status" class="form-control" value="{{.StatusFilter}}" placeholder="например, На складе" oninput="checkLocationResetPage()">
        </div>
        <div class="col-6 col-md-3">
            <label for="checkLocationSearch" class="form-label">Поиск</label>
            <input type="text" id="checkLocationSearch" name="q" class="form-control" value="{{.SearchFilter}}" placeholder="ключ, имя, местоположение, размещение" oninput="checkLocationResetPage()">
        </div>
        <div class="col-12 col-md-3 d-flex flex-wrap align-items-end gap-2">
            <button type="submit" class="btn btn-primary rounded-pill px-3">{{if .HasResult}}Применить{{else}}Проверить через ИТИЛИУМ API{{end}}</button>
            {{if .HasResult}}
            <button type="submit" name="run" value="1" class="btn btn-outline-primary rounded-pill px-3">Проверить заново</button>
            <button type="button" class="btn btn-outline-success rounded-pill px-3" onclick="checkLocationExportXLSX()" title="Экспорт всех записей по текущему фильтру, не только текущей страницы">Экспорт в XLSX</button>
            {{end}}
        </div>
    </div>
    <div class="row mt-2">
        <div class="col-12 d-flex flex-wrap align-items-center justify-content-between gap-2">
            <div class="text-muted small">
                {{if .HasResult}}Показано {{.PageFrom}}–{{.PageTo}} из {{.TotalRecords}} по фильтру (всего проверено: {{.Result.Total}}).{{else}}Нажмите «Проверить через ИТИЛИУМ API», чтобы получить данные.{{end}}
            </div>
            <div class="form-check form-switch mb-0">
                <input class="form-check-input" type="checkbox" id="checkLocationFilterStickyToggle" onchange="checkLocationToggleFilterSticky(this.checked)">
                <label class="form-check-label small text-muted" for="checkLocationFilterStickyToggle">Закреплять фильтр вверху экрана</label>
            </div>
        </div>
    </div>
</form>

{{if .HasResult}}
<div class="row g-3 mb-3">
    <div class="col-6 col-md-3">
        <div class="hw-card h-100">
            <div class="text-muted small">Проверено строк</div>
            <div class="fs-3 fw-semibold">{{.Result.Total}}</div>
        </div>
    </div>
    <div class="col-6 col-md-3">
        <div class="hw-card h-100">
            <div class="text-muted small">Строк с ошибками</div>
            <div class="fs-3 fw-semibold text-danger">{{.Result.RowsWithErrors}}</div>
        </div>
    </div>
    <div class="col-6 col-md-3">
        <div class="hw-card h-100">
            <div class="text-muted small">Строк с предупреждениями</div>
            <div class="fs-3 fw-semibold text-warning">{{.Result.RowsWithWarnings}}</div>
        </div>
    </div>
    <div class="col-6 col-md-3">
        <div class="hw-card h-100">
            <div class="text-muted small">Без замечаний / пропущено</div>
            <div class="fs-3 fw-semibold">{{.Result.RowsOK}} / {{.Result.RowsSkipped}}</div>
        </div>
    </div>
</div>

<div class="hw-card mb-3">
    <h6>Итоги по типам оборудования <span class="text-muted small fw-normal">(по всей проверке)</span></h6>
    <table class="table table-sm table-bordered table-striped align-middle spr-classic-table mb-0">
        <thead>
            <tr>
                <th>Класс КЕ</th>
                <th class="text-end">Всего</th>
                <th class="text-end">Ошибки</th>
                <th class="text-end">Предупреждения</th>
                <th class="text-end">Без замечаний</th>
                <th class="text-end">Пропущено</th>
                <th>Ошибка запроса</th>
            </tr>
        </thead>
        <tbody>
            {{range $cs := .Result.Classes}}
            <tr>
                <td>{{$cs.ClassName}} <span class="text-muted small">({{$cs.CUClass}})</span></td>
                <td class="text-end">{{$cs.Total}}</td>
                <td class="text-end {{if gt $cs.RowsWithErrors 0}}text-danger fw-semibold{{end}}">{{$cs.RowsWithErrors}}</td>
                <td class="text-end {{if gt $cs.RowsWithWarnings 0}}text-warning fw-semibold{{end}}">{{$cs.RowsWithWarnings}}</td>
                <td class="text-end">{{$cs.RowsOK}}</td>
                <td class="text-end">{{$cs.RowsSkipped}}</td>
                <td class="text-danger small">{{$cs.FetchError}}</td>
            </tr>
            {{end}}
        </tbody>
    </table>
</div>

<div class="hw-card">
    <h6>
        Строки проверки
        <span class="text-muted small fw-normal">(проверка: {{.Result.GeneratedAt.Format "02.01.2006 15:04:05"}})</span>
    </h6>
    <table class="table table-sm table-bordered table-striped table-hover align-middle spr-classic-table mb-0">
        <thead>
            <tr>
                <th>Тип оборудования</th>
                <th>Статус</th>
                <th>Тех. номер / ключ</th>
                <th>Наименование</th>
                <th>Местоположение (Итилиум)</th>
                <th>Размещение (Итилиум)</th>
                <th>Результат</th>
                <th>Замечания</th>
            </tr>
        </thead>
        <tbody>
            {{range $row := .Rows}}
            <tr>
                <td>{{$row.ClassName}}</td>
                <td>{{$row.Status}}</td>
                <td style="word-break:break-all;">{{$row.Key}}</td>
                <td style="word-break:break-word;">{{$row.Name}}</td>
                <td style="word-break:break-word;">{{$row.Where}}</td>
                <td style="word-break:break-word;">{{$row.Placement}}</td>
                <td>
                    {{if $row.Skipped}}<span class="badge text-bg-secondary">Пропуск</span>
                    {{else if gt (len $row.Errors) 0}}<span class="badge text-bg-danger">Ошибка</span>
                    {{else if gt (len $row.Warnings) 0}}<span class="badge text-bg-warning">Предупреждение</span>
                    {{else}}<span class="badge text-bg-success">OK</span>{{end}}
                </td>
                <td>
                    {{range $row.Errors}}<div class="text-danger small">Ошибка: {{.}}</div>{{end}}
                    {{range $row.Warnings}}<div class="text-warning small">Предупреждение: {{.}}</div>{{end}}
                    {{if $row.Skipped}}<div class="text-muted small">{{$row.Note}}</div>{{end}}
                </td>
            </tr>
            {{else}}
            <tr>
                <td colspan="8" class="text-center text-muted py-4">По выбранным условиям фильтра строки не найдены</td>
            </tr>
            {{end}}
        </tbody>
    </table>

    <div class="pager-bar pager-bar-sticky d-flex flex-wrap align-items-center justify-content-between gap-2 mt-2">
        <div class="text-muted small">
            Показано {{.PageFrom}}&ndash;{{.PageTo}} из {{.TotalRecords}}
        </div>
        <div class="d-flex align-items-center gap-2">
            <label for="checkLocationPageSize" class="small text-muted mb-0">На странице:</label>
            <select id="checkLocationPageSize" class="form-select form-select-sm pager-pagesize" style="width:auto;" onchange="checkLocationPagerChangePageSize(this.value)">
                <option value="25" {{if eq .PageSize 25}}selected{{end}}>25</option>
                <option value="50" {{if eq .PageSize 50}}selected{{end}}>50</option>
                <option value="100" {{if eq .PageSize 100}}selected{{end}}>100</option>
                <option value="200" {{if eq .PageSize 200}}selected{{end}}>200</option>
            </select>
            <div class="btn-group pager-nav" role="group" aria-label="Постраничная навигация">
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="checkLocationPagerGoTo(1)" {{if eq .Page 1}}disabled{{end}} title="Первая страница">&laquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="checkLocationPagerGoTo({{.Page}}-1)" {{if eq .Page 1}}disabled{{end}} title="Предыдущая страница">&lsaquo;</button>
                <span class="btn btn-sm disabled border-0 px-2">Стр. {{.Page}} из {{.TotalPages}}</span>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="checkLocationPagerGoTo({{.Page}}+1)" {{if eq .Page .TotalPages}}disabled{{end}} title="Следующая страница">&rsaquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="checkLocationPagerGoTo({{.TotalPages}})" {{if eq .Page .TotalPages}}disabled{{end}} title="Последняя страница">&raquo;</button>
            </div>
        </div>
    </div>
</div>
{{end}}

<script>
    (function () {
        var STORAGE_KEY = 'checkitiliumlocations.filterSticky';
        var bar = document.querySelector('.checkitilium-filter-bar');
        var toggle = document.getElementById('checkLocationFilterStickyToggle');
        if (!bar || !toggle) return;

        function updateTheadOffset() {
            var offset = 0;
            if (!bar.classList.contains('checkitilium-filter-bar-unpinned')) {
                offset = bar.offsetHeight;
            }
            document.documentElement.style.setProperty('--spr-thead-top', offset + 'px');
        }

        function applySticky(sticky) {
            bar.classList.toggle('checkitilium-filter-bar-unpinned', !sticky);
            toggle.checked = sticky;
            updateTheadOffset();
        }

        var stored = null;
        try { stored = localStorage.getItem(STORAGE_KEY); } catch (e) {}
        applySticky(stored === null ? true : stored === '1');

        window.checkLocationToggleFilterSticky = function (sticky) {
            applySticky(sticky);
            try { localStorage.setItem(STORAGE_KEY, sticky ? '1' : '0'); } catch (e) {}
        };

        window.addEventListener('resize', updateTheadOffset);
        window.addEventListener('load', updateTheadOffset);
    })();

    function checkLocationResetPage() {
        var field = document.getElementById('checkLocationPageField');
        if (field) field.value = 1;
    }

    function checkLocationPagerGoTo(page) {
        var field = document.getElementById('checkLocationPageField');
        if (field) field.value = page;
        document.getElementById('checkLocationFilterForm').submit();
    }

    function checkLocationPagerChangePageSize(size) {
        var form = document.getElementById('checkLocationFilterForm');
        var input = document.createElement('input');
        input.type = 'hidden';
        input.name = 'pagesize';
        input.value = size;
        form.appendChild(input);
        var field = document.getElementById('checkLocationPageField');
        if (field) field.value = 1;
        form.submit();
    }

    function checkLocationExportXLSX() {
        var params = new URLSearchParams();
        ['cuclass', 'state', 'status', 'q'].forEach(function (name) {
            var el = document.getElementById('checkLocation' + ({cuclass: 'Class', state: 'State', status: 'Status', q: 'Search'}[name] || ''));
            if (el && el.value) params.set(name, el.value);
        });
        params.set('export', 'xlsx');
        window.location.href = '/admin/checkitiliumlocations?' + params.toString();
    }
</script>
