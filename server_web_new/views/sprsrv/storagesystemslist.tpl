<div class="hero-text mb-3">
    <h2>Справочник СХД</h2>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}

<form role="form" id="Update" method="POST">
    <input type="hidden" name="page" id="pageField" value="{{.Page}}">

    <div class="hw-filter-bar mb-3 p-3 rounded border">
        <div class="row g-3 align-items-end">
            <div class="col-6 col-md-3">
                <label for="TypeWork" class="form-label">Среда</label>
                <select id="TypeWork" name="TypeWork" class="form-select">
                    <option value="all" {{if eq .StorageSystemsFilter.TypeWork "all"}}selected{{end}}>Все</option>
                    <option value="1" {{if eq .StorageSystemsFilter.TypeWork "1"}}selected{{end}}>Продуктовая</option>
                    <option value="2" {{if eq .StorageSystemsFilter.TypeWork "2"}}selected{{end}}>Внутренний тест</option>
                    <option value="3" {{if eq .StorageSystemsFilter.TypeWork "3"}}selected{{end}}>Внешний тест / Бэкап</option>
                </select>
            </div>
            <div class="col-6 col-md-3">
                <label for="Status" class="form-label">Статус</label>
                <select id="Status" name="Status" class="form-select">
                    <option value="all" {{if eq .StorageSystemsFilter.Status "all"}}selected{{end}}>Все</option>
                    <option value="1" {{if eq .StorageSystemsFilter.Status "1"}}selected{{end}}>Используется</option>
                    <option value="2" {{if eq .StorageSystemsFilter.Status "2"}}selected{{end}}>Выключен</option>
                    <option value="3" {{if eq .StorageSystemsFilter.Status "3"}}selected{{end}}>Не используется</option>
                    <option value="4" {{if eq .StorageSystemsFilter.Status "4"}}selected{{end}}>Тестирование</option>
                    <option value="5" {{if eq .StorageSystemsFilter.Status "5"}}selected{{end}}>Приёмка</option>
                    <option value="6" {{if eq .StorageSystemsFilter.Status "6"}}selected{{end}}>Демонтирован</option>
                </select>
            </div>
            <div class="col-6 col-md-3">
                <label for="ItiliumStatus" class="form-label">Статус Итилиум</label>
                <select id="ItiliumStatus" name="ItiliumStatus" class="form-select">
                    <option value="all" {{if eq .StorageSystemsFilter.ItiliumStatus "all"}}selected{{end}}>Все</option>
                    {{range $s := .ItiliumStatuses}}
                    <option value="{{$s.Value}}" {{if eq $.StorageSystemsFilter.ItiliumStatus (printf "%d" $s.Value)}}selected{{end}}>{{$s.Name}}</option>
                    {{end}}
                </select>
            </div>
            <div class="col-6 col-md-3">
                <label for="Vendor" class="form-label">Производитель</label>
                <input type="text" id="Vendor" name="Vendor" class="form-control" value="{{.StorageSystemsFilter.Vendor}}" placeholder="например, Huawei">
            </div>
            <div class="col-6 col-md-3">
                <label for="Model" class="form-label">Модель</label>
                <input type="text" id="Model" name="Model" class="form-control" value="{{.StorageSystemsFilter.Model}}">
            </div>
            <div class="col-6 col-md-3">
                <label for="ShortName" class="form-label">Мнемоническое имя</label>
                <input type="text" id="ShortName" name="ShortName" class="form-control" value="{{.StorageSystemsFilter.ShortName}}">
            </div>
            <div class="col-6 col-md-3">
                <label for="SerialNum" class="form-label">Серийный номер</label>
                <input type="text" id="SerialNum" name="SerialNum" class="form-control" value="{{.StorageSystemsFilter.SerialNum}}">
            </div>
            <div class="col-6 col-md-3">
                <label for="InventoryNum" class="form-label">Инвентарный номер</label>
                <input type="text" id="InventoryNum" name="InventoryNum" class="form-control" value="{{.StorageSystemsFilter.InventoryNum}}">
            </div>
            <div class="col-12 col-md-3 position-relative">
                <label for="stFilterLocalitySearch" class="form-label">Населённый пункт</label>
                <input type="text" id="stFilterLocalitySearch" class="form-control" autocomplete="off"
                       placeholder="начните вводить название, например: Новосиб" value="{{.FilterLocalityName}}">
                <input type="hidden" id="stFilterLocalityCode" name="LocalityCode" value="{{.StorageSystemsFilter.LocalityCode}}">
                <div id="stFilterLocalityList" class="list-group position-absolute w-100 shadow d-none" style="z-index: 1050; max-height: 320px; overflow-y: auto;"></div>
            </div>
            <div class="col-6 col-md-3">
                <label for="stFilterDatacenterSiteId" class="form-label">Площадка/ЦОД</label>
                <select id="stFilterDatacenterSiteId" name="DatacenterSiteId" class="form-select">
                    <option value="0">Все</option>
                    {{range $dc := .DatacenterSites}}
                    <option value="{{$dc.Id}}" data-locality="{{$dc.LocalityCode}}" {{if eq $.StorageSystemsFilter.DatacenterSiteId (printf "%d" $dc.Id)}}selected{{end}}>{{$dc.Name}}</option>
                    {{end}}
                </select>
            </div>
            <div class="col-6 col-md-3">
                <label for="RackCabinetId" class="form-label">Шкаф</label>
                <select id="RackCabinetId" name="RackCabinetId" class="form-select">
                    <option value="0">Все</option>
                    {{range $rc := .RackCabinets}}
                    <option value="{{$rc.Id}}" data-dc="{{$rc.DatacenterSiteId}}" {{if eq $.StorageSystemsFilter.RackCabinetId (printf "%d" $rc.Id)}}selected{{end}}>{{$rc.Name}}</option>
                    {{end}}
                </select>
            </div>
        </div>
        <div class="row mt-3">
            <div class="col-12 d-flex flex-wrap align-items-center gap-2">
                <button type="submit" name="ViewBTN" value="Просмотр" title="Просмотреть данные с учётом фильтров" class="btn btn-primary rounded-pill px-3" onclick="document.getElementById('pageField').value=1;">Просмотр</button>
                <button type="submit" name="ExportBTN" value="Экспорт в CSV" formtarget="_blank" title="Экспорт данных с учётом фильтров в CSV (utf8, разделитель |)" class="btn btn-outline-success rounded-pill px-3">Экспорт в CSV</button>
                <button type="submit" name="ExportBTN2" value="Экспорт в XLSX" formtarget="_blank" title="Экспорт данных с учётом фильтров в XLSX" class="btn btn-outline-success rounded-pill px-3">Экспорт в XLSX</button>
                <a href="/sprsrv/storagesystemsedit-tab/0" title="Добавить новую запись СХД" class="btn btn-success rounded-pill px-3 ms-auto">Добавить</a>
            </div>
        </div>
        <div class="row mt-2">
            <div class="col-12 d-flex flex-wrap align-items-center gap-3">
                <span class="text-muted small">Найдено записей: {{.StorageSystemsCount}}</span>
                <div class="form-check form-switch ms-auto mb-0">
                    <input class="form-check-input" type="checkbox" id="stFilterStickyToggle" onchange="stToggleFilterSticky(this.checked)">
                    <label class="form-check-label small text-muted" for="stFilterStickyToggle">Закреплять фильтр вверху экрана</label>
                </div>
            </div>
        </div>
    </div>

    <table class="table table-bordered table-striped table-hover align-middle spr-classic-table">
        <thead>
            <tr>
                <th class="text-center">Id</th>
                <th>Питание</th>
                <th>Статус</th>
                <th>Среда</th>
                <th>Производитель / модель</th>
                <th>Мнемоническое имя</th>
                <th>Серийный №</th>
                <th class="text-end">Ёмкость (сырая)</th>
                <th class="text-end">Занято, %</th>
                <th>Размещение</th>
            </tr>
        </thead>
        <tbody>
            {{range $st := .StorageSystemsList}}
            <tr class="row-context-target" data-menu-id="stRowMenu{{$st.Id}}" title="Правая кнопка мыши — меню действий">
                <td class="text-end">{{$st.Id}}</td>
                <td>
                    <svg class="bi power-led {{if eq $st.Power 1}}is-on{{else}}is-off{{end}}" aria-hidden="true" title="{{if eq $st.Power 1}}Включен{{else}}Выключен{{end}}"><use href="#power"></use></svg>
                </td>
                <td>
                    <span class="badge {{if eq $st.Status 1}}text-bg-success{{else if eq $st.Status 3}}text-bg-secondary{{else if eq $st.Status 6}}text-bg-dark{{else}}text-bg-light{{end}}">
                        {{if eq $st.Status 1}}Используется{{else if eq $st.Status 2}}Выключен{{else if eq $st.Status 3}}Не используется{{else if eq $st.Status 4}}Тестирование{{else if eq $st.Status 5}}Приёмка{{else if eq $st.Status 6}}Демонтирован{{else}}Не указано{{end}}
                    </span>
                </td>
                <td>{{if eq $st.TypeWork 1}}Продуктовая{{else if eq $st.TypeWork 2}}Внутр. тест{{else if eq $st.TypeWork 3}}Внеш. тест/бэкап{{else}}—{{end}}</td>
                <td>
                    <div style="max-width:260px; word-wrap:break-word;">
                        {{$st.Vendor}} {{$st.Model}}
                        <div class="small text-muted">{{$st.PartNum}}</div>
                    </div>
                </td>
                <td><a href="/sprsrv/storagesystemsedit-tab/{{$st.Id}}" target="_blank">{{$st.ShortName}}</a></td>
                <td>{{$st.SerialNum}}</td>
                <td class="text-end">{{printf "%.1f" $st.TotalSizeRAW}}</td>
                <td class="text-end">{{printf "%.1f" $st.UsedPercent}}</td>
                <td>{{index $.StorageSystemsPlacement $st.Id}}</td>
                <td id="stRowMenu{{$st.Id}}" class="d-none">
                    <a class="ctx-menu-item" href="/sprsrv/storagesystemsedit-tab/{{$st.Id}}" target="_blank">Редактировать</a>
                    <a class="ctx-menu-item" href="/sprsrv/storagesystemconfigview/{{$st.Id}}" target="_blank">Конфигурация СХД</a>
                    <a class="ctx-menu-item" href="/sprsrv/storagesystemmetricsview/{{$st.Id}}" target="_blank">Метрики СХД за период</a>
                    <a class="ctx-menu-item" href="/sprsrv/storagesystemmetricsrecent/{{$st.Id}}" target="_blank">Метрики СХД за 3 суток</a>
                </td>
            </tr>
            {{else}}
            <tr>
                <td colspan="10" class="text-center text-muted py-4">По выбранным условиям фильтра записи не найдены</td>
            </tr>
            {{end}}
        </tbody>
    </table>

    <div class="pager-bar pager-bar-sticky d-flex flex-wrap align-items-center justify-content-between gap-2 mt-2">
        <div class="text-muted small">
            Показано {{.PageFrom}}&ndash;{{.PageTo}} из {{.StorageSystemsCount}}
        </div>
        <div class="d-flex align-items-center gap-2">
            <label for="pageSizeSelect" class="small text-muted mb-0">На странице:</label>
            <select id="pageSizeSelect" class="form-select form-select-sm pager-pagesize" style="width:auto;" onchange="stPagerChangePageSize(this.value)">
                <option value="25" {{if eq .PageSize 25}}selected{{end}}>25</option>
                <option value="50" {{if eq .PageSize 50}}selected{{end}}>50</option>
                <option value="100" {{if eq .PageSize 100}}selected{{end}}>100</option>
                <option value="200" {{if eq .PageSize 200}}selected{{end}}>200</option>
            </select>
            <div class="btn-group pager-nav" role="group" aria-label="Постраничная навигация">
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="stPagerGoTo(1)" {{if eq .Page 1}}disabled{{end}} title="Первая страница">&laquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="stPagerGoTo({{.Page}}-1)" {{if eq .Page 1}}disabled{{end}} title="Предыдущая страница">&lsaquo;</button>
                <span class="btn btn-sm disabled border-0 px-2">Стр. {{.Page}} из {{.TotalPages}}</span>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="stPagerGoTo({{.Page}}+1)" {{if eq .Page .TotalPages}}disabled{{end}} title="Следующая страница">&rsaquo;</button>
                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="stPagerGoTo({{.TotalPages}})" {{if eq .Page .TotalPages}}disabled{{end}} title="Последняя страница">&raquo;</button>
            </div>
        </div>
    </div>
</form>

<div id="stRowContextMenu" class="ctx-menu d-none"></div>

<!-- Стили закрепляемой панели фильтра, "классической" таблицы, индикатора
     питания, панели пагинации и контекстного меню строки вынесены в общий
     server_web_new/static/css/loadmon.css (подключён в header.tpl) -
     страница полностью повторяет стиль /sprsrv/hwconflist. -->

<script>
    // Закрепление панели фильтра и sticky-заголовок таблицы - приём идентичен
    // /sprsrv/hwconflist (см. подробный комментарий там).
    (function () {
        var STORAGE_KEY = 'storagesystemslist.filterSticky';
        var bar = document.querySelector('.hw-filter-bar');
        var toggle = document.getElementById('stFilterStickyToggle');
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

        window.stToggleFilterSticky = function (sticky) {
            applySticky(sticky);
            try { localStorage.setItem(STORAGE_KEY, sticky ? '1' : '0'); } catch (e) {}
        };

        window.addEventListener('resize', updateTheadOffset);
        window.addEventListener('load', updateTheadOffset);
    })();

    // Переход по странице без потери значений фильтра - номер страницы
    // пишется в скрытое поле формы, после чего форма отправляется тем же
    // POST-ом, что и обычный "Просмотр" (приём идентичен /sprsrv/hwconflist).
    function stPagerGoTo(page) {
        var field = document.getElementById('pageField');
        if (!field) return;
        if (page < 1) page = 1;
        field.value = page;
        document.getElementById('Update').submit();
    }

    function stPagerChangePageSize(size) {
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

    // Контекстное меню по правой кнопке мыши на строке таблицы - приём
    // идентичен /sprsrv/hwconflist.
    (function () {
        var menu = document.getElementById('stRowContextMenu');
        if (!menu) return;

        function hideMenu() {
            menu.classList.add('d-none');
            menu.innerHTML = '';
        }

        document.querySelectorAll('.row-context-target').forEach(function (row) {
            row.addEventListener('contextmenu', function (evt) {
                var menuId = row.getAttribute('data-menu-id');
                var source = menuId ? document.getElementById(menuId) : null;
                if (!source) return;
                evt.preventDefault();
                menu.innerHTML = source.innerHTML;
                menu.classList.remove('d-none');

                var x = evt.clientX;
                var y = evt.clientY;
                var maxX = window.innerWidth - menu.offsetWidth - 8;
                var maxY = window.innerHeight - menu.offsetHeight - 8;
                if (x > maxX) x = Math.max(8, maxX);
                if (y > maxY) y = Math.max(8, maxY);
                menu.style.left = x + 'px';
                menu.style.top = y + 'px';
            });
        });

        document.addEventListener('click', function (evt) {
            if (!menu.contains(evt.target)) hideMenu();
        });
        document.addEventListener('scroll', hideMenu, true);
        window.addEventListener('resize', hideMenu);
    })();

    // Каскадный фильтр "Населённый пункт → Площадка/ЦОД → Шкаф". Раньше
    // select ЦОД (stFilterDatacenterSiteId) сам никуда не отправлялся (не было
    // name), а только сужал опции шкафа; теперь он уходит в POST как
    // DatacenterSiteId, а населённый пункт - как LocalityCode. Населённый
    // пункт сужает список площадок по data-locality, площадка - список шкафов
    // по data-dc (тот же приём, что в rackcabinetlist.tpl / hwconflist.tpl).
    (function () {
        var dcSelect = document.getElementById('stFilterDatacenterSiteId');
        var rackSelect = document.getElementById('RackCabinetId');
        var localityCode = document.getElementById('stFilterLocalityCode');
        if (!dcSelect || !rackSelect) return;

        var allRackOptions = Array.prototype.slice.call(rackSelect.options);
        var siteLocality = {};
        Array.prototype.forEach.call(dcSelect.options, function (opt) {
            siteLocality[opt.value] = opt.getAttribute('data-locality') || '';
        });

        function applyFilter(preserveSelection) {
            var dc = dcSelect.value;
            var loc = localityCode ? (localityCode.value || '') : '';
            var currentValue = rackSelect.value;
            rackSelect.innerHTML = '';
            allRackOptions.forEach(function (opt) {
                var optDc = opt.getAttribute('data-dc') || '0';
                var matchesDc = dc === '0' || optDc === dc;
                var matchesLoc = !loc || siteLocality[optDc] === loc;
                if (opt.value === '0' || (matchesDc && matchesLoc)) {
                    rackSelect.appendChild(opt);
                }
            });
            if (preserveSelection) {
                var stillPresent = Array.prototype.some.call(rackSelect.options, function (opt) {
                    return opt.value === currentValue;
                });
                rackSelect.value = stillPresent ? currentValue : '0';
            }
        }

        var selectedOption = allRackOptions.find(function (opt) { return opt.selected; });
        if (selectedOption && selectedOption.value !== '0') {
            dcSelect.value = selectedOption.getAttribute('data-dc') || '0';
        }
        applyFilter(true);

        dcSelect.addEventListener('change', function () { applyFilter(true); });
    })();

    // Подсказка/выбор населённого пункта - тот же паттерн, что в
    // /sprsrv/rackcabinetlist (sprsrv/localitysearch, data-locality у площадок).
    (function () {
        var search = document.getElementById('stFilterLocalitySearch');
        var list = document.getElementById('stFilterLocalityList');
        var code = document.getElementById('stFilterLocalityCode');
        var siteSelect = document.getElementById('stFilterDatacenterSiteId');
        if (!search || !list || !code || !siteSelect) return;

        var timer = null, seq = 0;
        var allSiteOptions = Array.prototype.slice.call(siteSelect.options);

        function filterSitesByLocality() {
            var loc = code.value || '';
            var cur = siteSelect.value;
            siteSelect.innerHTML = '';
            allSiteOptions.forEach(function (opt) {
                if (opt.value === '0' || opt.value === '') {
                    siteSelect.appendChild(opt.cloneNode(true));
                    return;
                }
                if (!loc || opt.getAttribute('data-locality') === loc) {
                    siteSelect.appendChild(opt.cloneNode(true));
                }
            });
            var still = false;
            Array.prototype.forEach.call(siteSelect.options, function (o) {
                if (o.value === cur) still = true;
            });
            siteSelect.value = still ? cur : '0';
            siteSelect.dispatchEvent(new Event('change'));
        }

        function hide() { list.classList.add('d-none'); list.innerHTML = ''; }

        function pick(item) {
            code.value = item.oktmo;
            search.value = item.label;
            hide();
            filterSitesByLocality();
        }

        function render(items) {
            list.innerHTML = '';
            if (!items.length) {
                var empty = document.createElement('div');
                empty.className = 'list-group-item text-muted small';
                empty.textContent = 'Ничего не найдено';
                list.appendChild(empty);
            }
            items.forEach(function (it) {
                var a = document.createElement('button');
                a.type = 'button';
                a.className = 'list-group-item list-group-item-action small';
                a.textContent = it.label + '  [' + it.oktmo + ']';
                a.addEventListener('mousedown', function (e) { e.preventDefault(); pick(it); });
                list.appendChild(a);
            });
            list.classList.remove('d-none');
        }

        function query() {
            var q = search.value.trim();
            if (q.length < 2) { hide(); return; }
            var my = ++seq;
            fetch('/sprsrv/localitysearch?q=' + encodeURIComponent(q), { credentials: 'same-origin' })
                .then(function (r) { return r.json(); })
                .then(function (items) { if (my === seq) render(items); })
                .catch(function () { hide(); });
        }

        search.addEventListener('input', function () {
            if (search.value.trim() === '') {
                code.value = '';
                filterSitesByLocality();
            }
            clearTimeout(timer);
            timer = setTimeout(query, 200);
        });
        search.addEventListener('blur', function () { setTimeout(hide, 150); });
        search.addEventListener('keydown', function (e) { if (e.key === 'Escape') hide(); });
        filterSitesByLocality();
    })();
</script>
