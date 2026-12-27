<div class="hero-text mb-3">
    <h2>Группы ИТ систем</h2>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}

<form role="form" id="Update" method="POST" action="/sprsrv/itsystemgroupslist">
    <input type="hidden" name="page" id="pageField" value="{{.Page}}">

    <div class="hw-filter-bar mb-3 p-3 rounded border">
        <div class="row g-3 align-items-end">
            <div class="col-12 col-md-6">
                <label for="ITSystemGroupKey" class="form-label">Ключ группы</label>
                <input type="text" id="ITSystemGroupKey" name="ITSystemGroupKey" class="form-control" value="{{.ITSystemGroupFilter.ITSystemGroupKey}}">
            </div>
            <div class="col-12 col-md-6">
                <label for="GroupName" class="form-label">Наименование группы</label>
                <input type="text" id="GroupName" name="GroupName" class="form-control" value="{{.ITSystemGroupFilter.GroupName}}">
            </div>
        </div>
        <div class="row mt-3">
            <div class="col-12 d-flex flex-wrap align-items-center gap-2">
                <button type="submit" title="Просмотреть данные с учётом фильтров" class="btn btn-primary rounded-pill px-3" onclick="document.getElementById('pageField').value=1;">Просмотр</button>
                {{if .CanAdmin}}
                <a href="/sprsrv/itsystemgroupedit/0" title="Добавить новую группу ИТ систем" class="btn btn-success rounded-pill px-3 ms-auto">Добавить</a>
                {{end}}
            </div>
        </div>
        <div class="row mt-2">
            <div class="col-12 d-flex flex-wrap align-items-center gap-3">
                <span class="text-muted small">Найдено записей: {{.GroupCount}}</span>
                <div class="form-check form-switch ms-auto mb-0">
                    <input class="form-check-input" type="checkbox" id="itsystemGroupsFilterStickyToggle" onchange="itsystemGroupsToggleFilterSticky(this.checked)">
                    <label class="form-check-label small text-muted" for="itsystemGroupsFilterStickyToggle">Закреплять фильтр вверху экрана</label>
                </div>
            </div>
        </div>
    </div>

    <table class="table table-bordered table-striped table-hover align-middle spr-classic-table">
        <thead>
            <tr>
                <th class="text-end">Id</th>
                <th>Ключ группы</th>
                <th>Наименование группы</th>
            </tr>
        </thead>
        <tbody>
            {{range $g := .Groups}}
            <tr{{if $.CanAdmin}} class="row-context-target" data-menu-id="itsystemGroupRowMenu{{$g.Id}}" title="Правая кнопка мыши — меню действий"{{end}}>
                <td class="text-end">{{$g.Id}}</td>
                <td>{{$g.ITSystemGroupKey}}</td>
                <td>{{$g.GroupName}}</td>
                {{if $.CanAdmin}}
                <td id="itsystemGroupRowMenu{{$g.Id}}" class="d-none">
                    <a class="ctx-menu-item" href="/sprsrv/itsystemgroupedit/{{$g.Id}}">Редактировать</a>
                    <a class="ctx-menu-item" href="#" data-delete-url="/sprsrv/itsystemgroupdelete/{{$g.Id}}" data-delete-name="{{$g.ITSystemGroupKey}}">Удалить</a>
                </td>
                {{end}}
            </tr>
            {{else}}
            <tr>
                <td colspan="3" class="text-center text-muted py-4">По выбранным условиям фильтра записи не найдены. Группы ИТ систем можно добавить кнопкой «Добавить».</td>
            </tr>
            {{end}}
        </tbody>
    </table>

    <div class="pager-bar pager-bar-sticky d-flex flex-wrap align-items-center justify-content-between gap-2 mt-2">
        <div class="text-muted small">
            Показано {{.PageFrom}}&ndash;{{.PageTo}} из {{.GroupCount}}
        </div>
        <div class="d-flex align-items-center gap-2">
            <label for="pageSizeSelect" class="small text-muted mb-0">На странице:</label>
            <select id="pageSizeSelect" class="form-select form-select-sm pager-pagesize" style="width:auto;" onchange="itsystemGroupsPagerChangePageSize(this.value)">
                <option value="25" {{if eq .PageSize 25}}selected{{end}}>25</option>
                <option value="50" {{if eq .PageSize 50}}selected{{end}}>50</option>
                <option value="100" {{if eq .PageSize 100}}selected{{end}}>100</option>
                <option value="200" {{if eq .PageSize 200}}selected{{end}}>200</option>
            </select>
            <div class="btn-group pager-nav" role="group" aria-label="Постраничная навигация">
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="itsystemGroupsPagerGoTo(1)" {{if eq .Page 1}}disabled{{end}} title="Первая страница">&laquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="itsystemGroupsPagerGoTo({{.Page}}-1)" {{if eq .Page 1}}disabled{{end}} title="Предыдущая страница">&lsaquo;</button>
                <span class="btn btn-sm disabled border-0 px-2">Стр. {{.Page}} из {{.TotalPages}}</span>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="itsystemGroupsPagerGoTo({{.Page}}+1)" {{if eq .Page .TotalPages}}disabled{{end}} title="Следующая страница">&rsaquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="itsystemGroupsPagerGoTo({{.TotalPages}})" {{if eq .Page .TotalPages}}disabled{{end}} title="Последняя страница">&raquo;</button>
            </div>
        </div>
    </div>
</form>

<div id="itsystemGroupRowContextMenu" class="ctx-menu d-none"></div>

<script>
    // Контекстное меню строки: редактирование и удаление группы по правой
    // кнопке мыши (только для администраторов; ссылки лежат в скрытой ячейке).
    (function () {
        var menu = document.getElementById('itsystemGroupRowContextMenu');
        if (!menu) return;
        function hideMenu() { menu.classList.add('d-none'); menu.innerHTML = ''; }
        document.querySelectorAll('.row-context-target').forEach(function (row) {
            row.addEventListener('contextmenu', function (evt) {
                var menuId = row.getAttribute('data-menu-id');
                var source = menuId ? document.getElementById(menuId) : null;
                if (!source) return;
                evt.preventDefault();
                menu.innerHTML = source.innerHTML;
                menu.classList.remove('d-none');
                var x = evt.clientX, y = evt.clientY;
                var maxX = window.innerWidth - menu.offsetWidth - 8;
                var maxY = window.innerHeight - menu.offsetHeight - 8;
                if (x > maxX) x = Math.max(8, maxX);
                if (y > maxY) y = Math.max(8, maxY);
                menu.style.left = x + 'px';
                menu.style.top = y + 'px';
            });
        });
        menu.addEventListener('click', function (evt) {
            var del = evt.target.closest('[data-delete-url]');
            if (!del) return;
            evt.preventDefault();
            var name = del.getAttribute('data-delete-name') || '';
            if (!confirm('Удалить группу ИТ систем' + (name ? ' «' + name + '»' : '') + '? Удаление невозможно, если на неё ссылаются связанные ИТ системы серверов.')) return;
            var form = document.createElement('form');
            form.method = 'POST';
            form.action = del.getAttribute('data-delete-url');
            document.body.appendChild(form);
            form.submit();
        });
        document.addEventListener('click', function (evt) { if (!menu.contains(evt.target)) hideMenu(); });
        document.addEventListener('scroll', hideMenu, true);
        window.addEventListener('resize', hideMenu);
    })();

    // Закрепление панели фильтра и sticky-заголовок таблицы — см.
    // kontext/06-list-page-pattern.md.
    (function () {
        var STORAGE_KEY = 'itsystemgroupslist.filterSticky';
        var bar = document.querySelector('.hw-filter-bar');
        var toggle = document.getElementById('itsystemGroupsFilterStickyToggle');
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

        window.itsystemGroupsToggleFilterSticky = function (sticky) {
            applySticky(sticky);
            try { localStorage.setItem(STORAGE_KEY, sticky ? '1' : '0'); } catch (e) {}
        };

        window.addEventListener('resize', updateTheadOffset);
        window.addEventListener('load', updateTheadOffset);
    })();

    function itsystemGroupsPagerGoTo(page) {
        var field = document.getElementById('pageField');
        if (!field) return;
        if (page < 1) page = 1;
        field.value = page;
        document.getElementById('Update').submit();
    }

    function itsystemGroupsPagerChangePageSize(size) {
        var pageSizeField = document.createElement('input');
        pageSizeField.type = 'hidden';
        pageSizeField.name = 'pagesize';
        pageSizeField.value = size;
        var form = document.getElementById('Update');
        form.appendChild(pageSizeField);
        var field = document.getElementById('pageField');
        if (field) field.value = 1;
        form.submit();
    }
</script>
