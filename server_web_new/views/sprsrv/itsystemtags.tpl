<div class="hero-text mb-3">
    <h2>{{if eq .View "detail"}}Детальная расшифровка: сервер → тег → ИТ-система{{else}}Связь ИТ систем и тэгов{{end}}</h2>
    <p class="text-muted small mb-0">
    {{if eq .View "detail"}}
        Строки: сервер/объект → тег → ИТ-система. Теги ВМ и хостов — из памяти <b>metrics_grpc</b>,
        привязка объектов — по активным карточкам серверов.
    {{else}}
        Коды и наименования ИТ-систем — из справочника ИТ-систем; привязка объектов — по активным
        карточкам серверов; теги ВМ и хостов — из памяти <b>metrics_grpc</b>. Показаны все ИТ-системы,
        включая системы без тегов.
    {{end}}
    </p>
</div>

<ul class="nav nav-tabs mb-3">
    <li class="nav-item">
        <a class="nav-link {{if ne .View "detail"}}active{{end}}" href="{{.SummaryURL}}">Сводка по ИТ-системам</a>
    </li>
    <li class="nav-item">
        <a class="nav-link {{if eq .View "detail"}}active{{end}}" href="{{.DetailURL}}">Детальная расшифровка: сервер → тег → ИТ-система</a>
    </li>
</ul>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}
{{if .Warning}}
<div class="alert alert-warning py-2" role="status">{{.Warning}}</div>
{{end}}

<form method="GET" action="/sprsrv/itsystemtags" id="itSystemTagsFilterForm">
    <input type="hidden" name="page" id="itSystemTagsPageField" value="{{.Page}}">
    <div class="itsystemtags-filter-bar mb-3 p-3 rounded border">
        <div class="row g-2 align-items-end">
            <div class="col-6 col-md-3">
                <label class="form-label small mb-1" for="itSystemTagsCode">Код ИТ системы</label>
                <input class="form-control form-control-sm" id="itSystemTagsCode" name="code"
                       value="{{.Filter.Code}}" placeholder="например, ITSM-0001" autocomplete="off">
            </div>
            <div class="col-6 col-md-3">
                <label class="form-label small mb-1" for="itSystemTagsName">Наименование ИТ системы</label>
                <input class="form-control form-control-sm" id="itSystemTagsName" name="name"
                       value="{{.Filter.Name}}" placeholder="часть наименования" autocomplete="off">
            </div>
            <div class="col-6 col-md-2">
                <label class="form-label small mb-1" for="itSystemTagsTag">Тег</label>
                <input class="form-control form-control-sm" id="itSystemTagsTag" name="tag"
                       value="{{.Filter.Tag}}" placeholder="имя тега" autocomplete="off">
            </div>
            <div class="col-6 col-md-2">
                <label class="form-label small mb-1" for="itSystemTagsCategory">Категория тега</label>
                <input class="form-control form-control-sm" id="itSystemTagsCategory" name="category"
                       value="{{.Filter.Category}}" placeholder="категория" autocomplete="off">
            </div>
            <div class="col-12 col-md-2 d-flex gap-2">
                <button class="btn btn-primary btn-sm" type="submit"
                        onclick="document.getElementById('itSystemTagsPageField').value=1;">Показать</button>
                <a class="btn btn-outline-secondary btn-sm" href="{{if eq .View "detail"}}/sprsrv/itsystemtags?view=detail{{else}}/sprsrv/itsystemtags{{end}}">Сброс</a>
            </div>
        </div>
        {{if eq .View "detail"}}
        <div class="row g-2 align-items-end mt-2">
            <div class="col-12 col-md-3">
                <label class="form-label small mb-1" for="itSystemTagsObject">Сервер/объект</label>
                <input class="form-control form-control-sm" id="itSystemTagsObject" name="object"
                       value="{{.Filter.Object}}" placeholder="имя ВМ или хоста" autocomplete="off">
            </div>
            <div class="col-12 col-md-2">
                <label class="form-label small mb-1" for="itSystemTagsObjectKind">Тип объекта</label>
                <select class="form-select form-select-sm" id="itSystemTagsObjectKind" name="object_type">
                    <option value="all" {{if eq .Filter.ObjectKind "all"}}selected{{end}}>все</option>
                    <option value="vm" {{if eq .Filter.ObjectKind "vm"}}selected{{end}}>ВМ</option>
                    <option value="host" {{if eq .Filter.ObjectKind "host"}}selected{{end}}>хост</option>
                </select>
            </div>
        </div>
        {{end}}
        <div class="row g-2 align-items-center mt-2">
            {{if ne .View "detail"}}
            <div class="col-12 col-md-auto">
                <div class="form-check mb-0">
                    <input class="form-check-input" type="checkbox" id="itSystemTagsWithoutTags"
                           name="without_tags" value="1" {{if .Filter.WithoutTags}}checked{{end}}>
                    <label class="form-check-label small" for="itSystemTagsWithoutTags">Только без тегов</label>
                </div>
            </div>
            {{end}}
            <div class="col-12 col-md-auto">
                <label class="small text-muted mb-0" for="itSystemTagsPageSize">На странице:</label>
                <select id="itSystemTagsPageSize" name="pagesize" class="form-select form-select-sm d-inline-block"
                        style="width:auto;" onchange="itSystemTagsPagerChangePageSize(this.value)">
                    <option value="25" {{if eq .PageSize 25}}selected{{end}}>25</option>
                    <option value="50" {{if eq .PageSize 50}}selected{{end}}>50</option>
                    <option value="100" {{if eq .PageSize 100}}selected{{end}}>100</option>
                    <option value="200" {{if eq .PageSize 200}}selected{{end}}>200</option>
                </select>
            </div>
            <div class="col-12 col-md-auto d-flex flex-wrap gap-2 align-items-center">
                <a class="btn btn-outline-primary btn-sm" href="{{.ExportURL}}" target="_blank" rel="noopener">Выгрузить XLSX</a>
                <a class="btn btn-outline-secondary btn-sm" href="?{{.BaseQuery}}">Обновить</a>
                <span class="text-muted small">Экспорт учитывает выбранные фильтры и выгружает все строки.</span>
            </div>
        </div>
        <div class="row mt-2">
            <div class="col-12 d-flex flex-wrap align-items-center gap-3">
                {{if eq .View "detail"}}
                <span class="text-muted small">Найдено строк: {{.TotalRecords}} · объектов: {{.DetailObjects}} · ИТ-систем: {{.DetailSystems}}</span>
                {{else}}
                <span class="text-muted small">Найдено ИТ-систем: {{.TotalRecords}} · с тегами: {{.HasTags}} · без тегов: {{.WithoutTagsCount}}</span>
                {{end}}
                <div class="form-check form-switch ms-auto mb-0">
                    <input class="form-check-input" type="checkbox" id="itSystemTagsFilterStickyToggle"
                           onchange="itSystemTagsToggleFilterSticky(this.checked)">
                    <label class="form-check-label small text-muted" for="itSystemTagsFilterStickyToggle">Закреплять фильтр вверху экрана</label>
                </div>
            </div>
        </div>
    </div>

    {{if eq .View "detail"}}
    <table class="table table-bordered table-striped table-hover align-middle spr-classic-table">
        <thead>
            <tr>
                <th>Сервер/объект</th>
                <th>Тип</th>
                <th>Тег</th>
                <th>Категория тега</th>
                <th>Описание тега</th>
                <th>Код ИТ системы</th>
                <th>Наименование ИТ системы</th>
            </tr>
        </thead>
        <tbody>
            {{range .DetailRows}}
            <tr>
                <td>{{.ObjectName}}</td>
                <td>{{.ObjectKindLabel}}</td>
                <td>{{.TagName}}</td>
                <td>{{if .CategoryName}}{{.CategoryName}}{{else}}<span class="text-muted">—</span>{{end}}</td>
                <td>{{if .TagDescription}}{{.TagDescription}}{{else}}<span class="text-muted">—</span>{{end}}</td>
                <td class="text-nowrap">{{.ITSystemKey}}</td>
                <td>{{.ITSystemName}}</td>
            </tr>
            {{else}}
            <tr><td colspan="7" class="text-center text-muted py-4">Строки по выбранным условиям не найдены</td></tr>
            {{end}}
        </tbody>
    </table>
    {{else}}
    <table class="table table-bordered table-striped table-hover align-middle spr-classic-table">
        <thead>
            <tr>
                <th>Код ИТ системы</th>
                <th>Наименование ИТ системы</th>
                <th>Набор тегов</th>
                <th class="text-end">Объектов с тегами</th>
            </tr>
        </thead>
        <tbody>
            {{range .Rows}}
            <tr>
                <td class="text-nowrap">{{.Key}}</td>
                <td>{{.Name}}</td>
                <td>{{if .TagsText}}{{.TagsText}}{{else}}<span class="text-muted">—</span>{{end}}</td>
                <td class="text-end">{{.ObjectCount}}</td>
            </tr>
            {{else}}
            <tr><td colspan="4" class="text-center text-muted py-4">ИТ-системы по выбранным условиям не найдены</td></tr>
            {{end}}
        </tbody>
    </table>
    {{end}}

    <div class="pager-bar pager-bar-sticky d-flex flex-wrap align-items-center justify-content-between gap-2 mt-2">
        <div class="text-muted small">Показано {{.PageFrom}}&ndash;{{.PageTo}} из {{.TotalRecords}}</div>
        <div class="d-flex align-items-center gap-2">
            <div class="btn-group pager-nav" role="group" aria-label="Постраничная навигация">
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="itSystemTagsPagerGoTo(1)" {{if eq .Page 1}}disabled{{end}} title="Первая страница">&laquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="itSystemTagsPagerGoTo({{.Page}}-1)" {{if eq .Page 1}}disabled{{end}} title="Предыдущая страница">&lsaquo;</button>
                <span class="btn btn-sm disabled border-0 px-2">Стр. {{.Page}} из {{.TotalPages}}</span>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="itSystemTagsPagerGoTo({{.Page}}+1)" {{if eq .Page .TotalPages}}disabled{{end}} title="Следующая страница">&rsaquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="itSystemTagsPagerGoTo({{.TotalPages}})" {{if eq .Page .TotalPages}}disabled{{end}} title="Последняя страница">&raquo;</button>
            </div>
        </div>
    </div>
</form>

<script>
    (function () {
        var STORAGE_KEY = 'itsystemtags.filterSticky';
        var bar = document.querySelector('.itsystemtags-filter-bar');
        var toggle = document.getElementById('itSystemTagsFilterStickyToggle');
        if (!bar || !toggle) return;

        function updateTheadOffset() {
            var offset = 0;
            if (!bar.classList.contains('itsystemtags-filter-bar-unpinned')) {
                offset = bar.offsetHeight;
            }
            document.documentElement.style.setProperty('--spr-thead-top', offset + 'px');
        }

        function applySticky(sticky) {
            bar.classList.toggle('itsystemtags-filter-bar-unpinned', !sticky);
            toggle.checked = sticky;
            updateTheadOffset();
        }

        var stored = null;
        try { stored = localStorage.getItem(STORAGE_KEY); } catch (e) {}
        applySticky(stored === null ? true : stored === '1');

        window.itSystemTagsToggleFilterSticky = function (sticky) {
            applySticky(sticky);
            try { localStorage.setItem(STORAGE_KEY, sticky ? '1' : '0'); } catch (e) {}
        };

        window.addEventListener('resize', updateTheadOffset);
        window.addEventListener('load', updateTheadOffset);
    })();

    function itSystemTagsPagerGoTo(page) {
        var form = document.getElementById('itSystemTagsFilterForm');
        var field = document.getElementById('itSystemTagsPageField');
        if (!form || !field) return;
        if (page < 1) page = 1;
        field.value = page;
        form.submit();
    }

    function itSystemTagsPagerChangePageSize(size) {
        var form = document.getElementById('itSystemTagsFilterForm');
        var field = document.getElementById('itSystemTagsPageField');
        if (!form || !field) return;
        field.value = 1;
        form.submit();
    }
</script>
