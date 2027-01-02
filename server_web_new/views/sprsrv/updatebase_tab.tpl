<style>
    /* поля, недоступные для редактирования при текущем типе сервера */
    .field-view-only {
        background-color: var(--bs-secondary-bg);
        color: var(--bs-secondary-color);
        cursor: not-allowed;
    }

    .it-system-dropdown {
        z-index: 1000;
        max-height: 280px;
        overflow-y: auto;
        box-shadow: 0 0.5rem 1rem rgba(0, 0, 0, .25);
    }

    .it-system-dropdown .list-group-item {
        cursor: pointer;
    }

    .it-system-dropdown .list-group-item small {
        display: block;
        color: var(--bs-secondary-color);
    }
</style>

<script>
    // Серийный номер редактируется только для физического сервера (0) и
    // гипервизора (2); vCenter/Датацентр/Кластер - только для виртуальной
    // машины (1) и гипервизора (2). Для остальных сочетаний поля переводятся
    // в режим "только для просмотра" (readonly), значение при этом видно и
    // может быть скопировано, но не редактируется.
    // Дублируется проверкой на сервере (controllers/sprsrvupdatebase.go,
    // controllers/sprsrvaddserver.go) - JS здесь только для удобства ввода.
    function applyServerTypeFieldRules() {
        var typeSelect = document.getElementById('Type');
        if (!typeSelect) return;
        var type = parseInt(typeSelect.value, 10);

        var allowSerial = (type === 0 || type === 2);
        var allowVCenterFields = (type === 1 || type === 2);

        setFieldViewOnly('SerialNumber', !allowSerial);
        setFieldViewOnly('Vcenter', !allowVCenterFields);
        setFieldViewOnly('Datacenter', !allowVCenterFields);
        setFieldViewOnly('Cluster', !allowVCenterFields);
    }

    function setFieldViewOnly(id, viewOnly) {
        var el = document.getElementById(id);
        if (!el) return;
        el.readOnly = viewOnly;
        el.classList.toggle('field-view-only', viewOnly);
        el.title = viewOnly ? 'Поле недоступно для редактирования при текущем типе сервера' : '';
    }

    document.addEventListener('DOMContentLoaded', function () {
        applyServerTypeFieldRules();
        var typeSelect = document.getElementById('Type');
        if (typeSelect) {
            typeSelect.addEventListener('change', applyServerTypeFieldRules);
        }
        initITSystemPicker();
        loadVMPlacementAsync();
    });

    // Асинхронная подгрузка размещения VM - ДОБАВЛЕНО 2026-09-18 (см.
    // комментарий у #vmPlacementText в updatebase.tpl): вызывается один раз
    // после отрисовки страницы, если сервер пометил размещение как требующее
    // асинхронной догрузки (плейсхолдер #vmPlacementText присутствует в DOM
    // только когда контроллер выставил PlacementAsync=true - для физических
    // серверов/гипервизоров и для новых записей этого блока в разметке нет
    // вовсе, поэтому простая проверка на существование элемента достаточна).
    function loadVMPlacementAsync() {
        var el = document.getElementById('vmPlacementText');
        if (!el) return;

        var recordId = {{.record.Id}};
        fetch('/sprsrv/vmplacementtext/' + recordId)
            .then(function (r) { return r.json(); })
            .then(function (data) {
                if (!data || !data.placementText) {
                    el.innerHTML = '<span class="text-muted">не удалось определить размещение (гипервизор не найден, VM выключена, либо недоступен vCenter)</span>';
                    return;
                }
                var html = escapeHtmlPlacement(data.placementText);
                if (data.placementHWSprId) {
                    html += ' <a href="/sprsrv/hwconfedit-tab/' + data.placementHWSprId + '" class="ms-2 small" title="Изменить размещение в карточке оборудования">изменить в карточке оборудования</a>';
                }
                el.innerHTML = html;
            })
            .catch(function () {
                // сеть/сервер недоступны - страница уже полностью
                // работоспособна без этого поля (по прямому требованию
                // пользователя данные необязательны и могут быть утрачены),
                // просто сообщаем об этом вместо бесконечного спиннера
                el.innerHTML = '<span class="text-muted">не удалось загрузить (ошибка сети)</span>';
            });
    }

    function escapeHtmlPlacement(s) {
        var div = document.createElement('div');
        div.textContent = s;
        return div.innerHTML;
    }

    // Поле "ИТ система" - два синхронизированных способа ввода:
    // 1) прямой ввод кода в ITSystemKey (значение поля отправляется формой как есть);
    // 2) поиск по справочнику (ITSystemSearch) с фильтрацией списка по вводимым
    //    символам (код/название/статус/тип/бизнес-направление/ЦФО) - выбор
    //    элемента списка подставляет его код в ITSystemKey.
    // Оба поля синхронизированы: выбор в справочнике обновляет код, а прямой
    // ввод/изменение кода обновляет подсказку с расшифровкой найденной записи.
    function initITSystemPicker() {
        var keyInput = document.getElementById('ITSystemKey');
        var hint = document.getElementById('ITSystemKeyHint');
        var searchInput = document.getElementById('ITSystemSearch');
        var results = document.getElementById('ITSystemSearchResults');
        var dataList = document.getElementById('ITSystemDataList');
        if (!keyInput || !searchInput || !results || !dataList) return;

        var items = Array.prototype.map.call(dataList.querySelectorAll('.it-system-item'), function (el) {
            return {
                key: el.getAttribute('data-key') || '',
                label: el.getAttribute('data-label') || '',
                full: el.getAttribute('data-full') || '',
                status: el.getAttribute('data-status') || '',
                type: el.getAttribute('data-type') || '',
                biz: el.getAttribute('data-biz') || '',
                cfo: el.getAttribute('data-cfo') || ''
            };
        });

        function findByKey(key) {
            if (!key) return null;
            var lower = key.toLowerCase();
            for (var i = 0; i < items.length; i++) {
                if (items[i].key.toLowerCase() === lower) return items[i];
            }
            return null;
        }

        function describe(item) {
            var parts = [item.key];
            if (item.label) parts.push(item.label);
            if (item.full) parts.push(item.full);
            return parts.join(' — ');
        }

        function updateHint() {
            var match = findByKey(keyInput.value.trim());
            if (match) {
                hint.textContent = describe(match) + (match.status ? ' (' + match.status + ')' : '');
                hint.classList.remove('text-danger');
            } else if (keyInput.value.trim() !== '') {
                hint.textContent = 'Код не найден в справочнике - будет сохранён как есть';
                hint.classList.add('text-danger');
            } else {
                hint.textContent = '';
                hint.classList.remove('text-danger');
            }
        }

        function hideResults() {
            results.classList.add('d-none');
            results.innerHTML = '';
        }

        function renderResults(query) {
            var q = query.trim().toLowerCase();
            if (q === '') {
                hideResults();
                return;
            }
            var matches = items.filter(function (item) {
                return item.key.toLowerCase().indexOf(q) !== -1 ||
                    item.label.toLowerCase().indexOf(q) !== -1 ||
                    item.full.toLowerCase().indexOf(q) !== -1 ||
                    item.status.toLowerCase().indexOf(q) !== -1 ||
                    item.type.toLowerCase().indexOf(q) !== -1 ||
                    item.biz.toLowerCase().indexOf(q) !== -1 ||
                    item.cfo.toLowerCase().indexOf(q) !== -1;
            }).slice(0, 50);

            if (matches.length === 0) {
                results.innerHTML = '<div class="list-group-item text-muted">Ничего не найдено</div>';
                results.classList.remove('d-none');
                return;
            }

            results.innerHTML = '';
            matches.forEach(function (item) {
                var row = document.createElement('button');
                row.type = 'button';
                row.className = 'list-group-item list-group-item-action';
                row.innerHTML = '<div>' + escapeHtml(item.key) + (item.label ? ' — ' + escapeHtml(item.label) : '') + '</div>' +
                    (item.full ? '<small>' + escapeHtml(item.full) + '</small>' : '');
                row.addEventListener('click', function () {
                    keyInput.value = item.key;
                    searchInput.value = describe(item);
                    updateHint();
                    hideResults();
                    applyITSystemCorrection(item.key);
                });
                results.appendChild(row);
            });
            results.classList.remove('d-none');
        }

        function escapeHtml(s) {
            var div = document.createElement('div');
            div.textContent = s;
            return div.innerHTML;
        }

        searchInput.addEventListener('input', function () {
            renderResults(searchInput.value);
        });
        searchInput.addEventListener('focus', function () {
            if (searchInput.value.trim() !== '') renderResults(searchInput.value);
        });
        document.addEventListener('click', function (evt) {
            if (evt.target !== searchInput && !results.contains(evt.target)) hideResults();
        });

        keyInput.addEventListener('input', updateHint);
        keyInput.addEventListener('blur', function () {
            updateHint();
            // прямой ввод кода вручную (без выбора из результатов поиска) -
            // применяем корректировку тоже, но только если код действительно
            // нашёлся в справочнике (иначе бессмысленно дёргать сервер)
            var match = findByKey(keyInput.value.trim());
            if (match) applyITSystemCorrection(match.key);
        });

        // первичная инициализация: если запись уже содержит код ИТ-системы,
        // сразу показать расшифровку и заполнить строку поиска для наглядности
        // (но НЕ применяем корректировку полей - это уже сохранённая запись,
        // трогать её значения только из-за того, что страница открылась, не
        // нужно; корректировка выполняется только при явной смене ИТ-системы
        // пользователем - см. applyITSystemCorrection выше/ниже)
        var initial = findByKey(keyInput.value.trim());
        if (initial) {
            searchInput.value = describe(initial);
        }
        updateHint();
    }

    // Подтягивает поля, которые пересчитывает controllers.correctServerSprRecord
    // (критичность, мониторинг, резервное копирование, ответственные, тип
    // системы, лицензирование, вариант решения, пользователи, аллокация) для
    // выбранной ИТ-системы - через JSON-предпросмотр /sprsrv/itsystemcorrectpreview
    // (controllers/sprsrvupdatebase.go: SprITSystemCorrectPreview), чтобы
    // изменения было видно в форме сразу при выборе ИТ-системы, до нажатия
    // "Сохранить" - та же самая логика в этот момент ещё не выполнялась бы
    // (correctServerSprRecord вызывается только при сохранении формы).
    function applyITSystemCorrection(key) {
        key = (key || '').trim();
        if (!key) return;

        var hint = document.getElementById('ITSystemKeyHint');
        var prevHintText = hint ? hint.textContent : '';
        if (hint) hint.textContent = prevHintText + ' (обновление полей…)';

        fetch('/sprsrv/itsystemcorrectpreview/' + encodeURIComponent(key))
            .then(function (r) { return r.json(); })
            .then(function (data) {
                if (hint) hint.textContent = prevHintText;
                if (!data || !data.found) return;

                setSelectValue('CriticalLevel', data.criticalLevel);
                setSelectValue('Monitoring', data.monitoring);
                setSelectValue('Backuped', data.backuped);

                setFieldValue('BusinessOwner', data.businessOwner);
                setFieldValue('ITOwner', data.itOwner);
                setFieldValue('Owner', data.owner);
                setFieldValue('ProductOwner', data.productOwner);
                setFieldValue('Support', data.support);
                setFieldValue('SupportTeam', data.supportTeam);
                setFieldValue('SystemType', data.systemType);
                setFieldValue('LicensingType', data.licensingType);
                setFieldValue('SolutionType', data.solutionType);
                setFieldValue('Users', data.users);
                setFieldValue('Allocation', data.allocation);
            })
            .catch(function () {
                // сеть/сервер недоступны - предпросмотр не критичен, поля формы
                // остаются как были, ошибку показывать не нужно (при
                // фактическом сохранении та же корректировка будет
                // предпринята заново на сервере)
                if (hint) hint.textContent = prevHintText;
            });
    }

    function setFieldValue(id, value) {
        var el = document.getElementById(id);
        if (!el || value === undefined || value === null) return;
        el.value = value;
    }

    function setSelectValue(id, value) {
        var el = document.getElementById(id);
        if (!el || value === undefined || value === null) return;
        el.value = String(value);
    }
</script>

<div class="hero-text mb-3">
    <h2>
        {{if .IsNew}}Новый сервер{{else}}Общие данные сервера{{if .ServerTitleName}} : {{.ServerTitleName}} {{if .ServerResourcesText}} ({{.ServerResourcesText}}){{end}}{{end}}{{end}}
        {{if and (not .IsNew) .record.IsHostOutsideCluster}}<span class="badge text-bg-secondary align-middle ms-2" title="Гипервизор ESXi вне кластера vSphere">вне кластера</span>{{end}}
    </h2>
    {{if .flash.error}}
    <blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
    {{end}}
    {{if .flash.notice}}
    <blockquote class="blockquote text-success">{{.flash.notice}}</blockquote>
    {{end}}
</div>

{{if not .IsNew}}
<div class="text-muted small mb-3">
    Дата создания: {{if .record.TimeCreate.IsZero}}&mdash;{{else}}{{.record.TimeCreate.Format "2006-01-02 15:04:05"}}{{end}}{{if .CreatedByName}} ({{.CreatedByName}}){{end}}
    &middot;
    Дата изменения: {{if .record.Time_Mfy.IsZero}}&mdash;{{else}}{{.record.Time_Mfy.Format "2006-01-02 15:04:05"}}{{end}}
    &middot;
    Автор последних изменений: {{if .ModifiedByName}}{{.ModifiedByName}}{{else}}&mdash;{{end}}
    &middot;
    <a href="/admin/serverspreventlog?server={{.record.Id}}" target="_blank">История изменений карточки</a>
</div>
{{end}}

<form role="form" id="UpdateBase" method="POST" class="pb-4">

    <ul class="nav nav-tabs" id="updateBaseTabs" role="tablist">
        <li class="nav-item" role="presentation">
            <button class="nav-link active" id="tab-general-btn" data-bs-toggle="tab" data-bs-target="#tab-general" type="button" role="tab" aria-controls="tab-general" aria-selected="true">Общие данные</button>
        </li>
        <li class="nav-item" role="presentation">
            <button class="nav-link" id="tab-itsystem-btn" data-bs-toggle="tab" data-bs-target="#tab-itsystem" type="button" role="tab" aria-controls="tab-itsystem" aria-selected="false">ИТ система и ответственные</button>
        </li>
        {{if not .IsNew}}
        <li class="nav-item" role="presentation">
            <button class="nav-link" id="tab-relateditsystems-btn" data-bs-toggle="tab" data-bs-target="#tab-relateditsystems" type="button" role="tab" aria-controls="tab-relateditsystems" aria-selected="false">Связанные ИТ системы</button>
        </li>
        {{end}}
        <li class="nav-item" role="presentation">
            <button class="nav-link" id="tab-placement-btn" data-bs-toggle="tab" data-bs-target="#tab-placement" type="button" role="tab" aria-controls="tab-placement" aria-selected="false">Описание и размещение</button>
        </li>
    </ul>

    <div class="tab-content border border-top-0 rounded-bottom p-3 mb-3" id="updateBaseTabContent">

        <div class="tab-pane fade show active" id="tab-general" role="tabpanel" aria-labelledby="tab-general-btn" tabindex="0">
            <div class="row g-3">
                <div class="col-sm-4 col-md-4">
                    <label for="Type" class="form-label">Тип сервера</label>
                    <select name="Type" id="Type" class="form-select">
                        <option value="0" {{if eq .record.Type 0}}selected{{end}}>Физический сервер</option>
                        <option value="1" {{if eq .record.Type 1}}selected{{end}}>Виртуальная машина</option>
                        <option value="2" {{if eq .record.Type 2}}selected{{end}}>Гипервизор VMware</option>
                        <option value="3" {{if eq .record.Type 3}}selected{{end}}>Во внешнем облаке</option>
                    </select>
                </div>
                <div class="col-sm-4 col-md-4">
                    <label for="TypeMicroservice" class="form-label">Роль в микросервисах</label>
                    <select name="TypeMicroservice" id="TypeMicroservice" class="form-select">
                        <option value="0" {{if eq .record.TypeMicroservice 0}}selected{{end}}>не микросервис</option>
                        <option value="1" {{if eq .record.TypeMicroservice 1}}selected{{end}}>Docker</option>
                        <option value="2" {{if eq .record.TypeMicroservice 2}}selected{{end}}>Kubernetes</option>
                    </select>
                </div>
                <div class="col-sm-4 col-md-4">
                    <label for="RoleType" class="form-label">APP/DB сервер</label>
                    <select name="RoleType" id="RoleType" class="form-select">
                        <option value="0" {{if eq .record.RoleType 0}}selected{{end}}>не указано</option>
                        <option value="1" {{if eq .record.RoleType 1}}selected{{end}}>APP сервер</option>
                        <option value="2" {{if eq .record.RoleType 2}}selected{{end}}>DB сервер</option>
                        <option value="3" {{if eq .record.RoleType 3}}selected{{end}}>DB+APP сервер</option>
                    </select>
                </div>
            </div>
            <div class="row g-3 mt-0">
                <div class="col-sm-4 col-md-4">
                    <label for="Name" class="form-label">Имя сервера</label>
                    <input name="Name" id="Name" class="form-control" type="text" value="{{.record.Name}}" />
                </div>
                <div class="col-sm-4 col-md-4">
                    <label for="NameFQDN" class="form-label">Полное имя (FQDN)</label>
                    <input name="NameFQDN" id="NameFQDN" class="form-control" type="text" value="{{.record.NameFQDN}}" />
                </div>
                <div class="col-sm-4 col-md-4">
                    <label for="NameInfo" class="form-label">Альтернативное имя</label>
                    <input name="NameInfo" id="NameInfo" class="form-control" type="text" value="{{.record.NameInfo}}" />
                </div>
            </div>
            <div class="row g-3 mt-0">
                <div class="col-sm-3 col-md-3">
                    <label for="SerialNumber" class="form-label">Серийный номер</label>
                    <input name="SerialNumber" id="SerialNumber" class="form-control" type="text" value="{{.record.SerialNumber}}" title="Заполняется для физического сервера и гипервизора" />
                </div>
                <div class="col-sm-3 col-md-3">
                    <label for="Vcenter" class="form-label">vCenter</label>
                    <input name="Vcenter" id="Vcenter" class="form-control" type="text" value="{{.record.Vcenter}}" title="Заполняется для виртуальной машины и гипервизора" />
                </div>
                <div class="col-sm-3 col-md-3">
                    <label for="Datacenter" class="form-label">Датацентр</label>
                    <input name="Datacenter" id="Datacenter" class="form-control" type="text" value="{{.record.Datacenter}}" />
                </div>
                <div class="col-sm-3 col-md-3">
                    <label for="Cluster" class="form-label">Кластер</label>
                    <input name="Cluster" id="Cluster" class="form-control" type="text" value="{{.record.Cluster}}" />
                </div>
            </div>
            <div class="row g-3 mt-0">
                <div class="col-sm-4 col-md-4">
                    <label for="TypeWork" class="form-label">Тип среды</label>
                    <select name="TypeWork" id="TypeWork" class="form-select">
                        <option value="0" {{if eq .record.TypeWork 0}}selected{{end}}>не указано</option>
                        <option value="1" {{if eq .record.TypeWork 1}}selected{{end}}>Продуктовая</option>
                        <option value="2" {{if eq .record.TypeWork 2}}selected{{end}}>Внутренний тест</option>
                        <option value="3" {{if eq .record.TypeWork 3}}selected{{end}}>Внешний тест</option>
                    </select>
                </div>
                <div class="col-sm-4 col-md-4">
                    <label for="CriticalLevel" class="form-label">Уровень критичности</label>
                    <select name="CriticalLevel" id="CriticalLevel" class="form-select">
                        <option value="0" {{if eq .record.CriticalLevel 0}}selected{{end}}>не указано</option>
                        <option value="1" {{if eq .record.CriticalLevel 1}}selected{{end}}>Vital</option>
                        <option value="2" {{if eq .record.CriticalLevel 2}}selected{{end}}>Critical</option>
                        <option value="3" {{if eq .record.CriticalLevel 3}}selected{{end}}>Secondary</option>
                        <option value="4" {{if eq .record.CriticalLevel 4}}selected{{end}}>Non Priority</option>
                    </select>
                </div>
                <div class="col-sm-4 col-md-4">
                    <label for="Active" class="form-label">Состояние</label>
                    <select name="Active" id="Active" class="form-select">
                        <option value="1" {{if eq .record.Active 1}}selected{{end}}>Активен</option>
                        <option value="2" {{if eq .record.Active 2}}selected{{end}}>Выведен из эксплуатации</option>
                    </select>
                </div>
            </div>
            <div class="row g-3 mt-0">
                <div class="col-sm-4 col-md-4">
                    <label for="Monitoring" class="form-label">Мониторинг</label>
                    <select name="Monitoring" id="Monitoring" class="form-select">
                        <option value="0" {{if eq .record.Monitoring 0}}selected{{end}}>не указано</option>
                        <option value="1" {{if eq .record.Monitoring 1}}selected{{end}}>включен</option>
                        <option value="2" {{if eq .record.Monitoring 2}}selected{{end}}>отключен</option>
                    </select>
                </div>
                <div class="col-sm-4 col-md-4">
                    <label for="MonitoringSZ" class="form-label">Основание постановки на мониторинг</label>
                    <input name="MonitoringSZ" id="MonitoringSZ" class="form-control" type="text" value="{{.record.MonitoringSZ}}" />
                </div>
                <div class="col-sm-4 col-md-4">
                    <label for="Backuped" class="form-label">Резервное копирование</label>
                    <select name="Backuped" id="Backuped" class="form-select">
                        <option value="0" {{if eq .record.Backuped 0}}selected{{end}}>не указано</option>
                        <option value="1" {{if eq .record.Backuped 1}}selected{{end}}>включено</option>
                        <option value="2" {{if eq .record.Backuped 2}}selected{{end}}>отключено</option>
                    </select>
                </div>
            </div>
            <div class="row g-3 mt-0">
                <div class="col-sm-3 col-md-3">
                    <label for="Network" class="form-label">Сеть</label>
                    <input name="Network" id="Network" class="form-control" type="text" value="{{.record.Network}}" title="Например: vlan144" />
                </div>
                <div class="col-sm-3 col-md-3">
                    <label for="NetworkName" class="form-label">Наименование сети</label>
                    <input name="NetworkName" id="NetworkName" class="form-control" type="text" value="{{.record.NetworkName}}" title="Например: DMZ, Prom" />
                </div>
                <div class="col-sm-3 col-md-3">
                    <label for="IPAddress" class="form-label">IP адрес(а)</label>
                    <input name="IPAddress" id="IPAddress" class="form-control" type="text" value="{{.record.IPAddress}}" title="Список через разделитель ;" />
                </div>
                <div class="col-sm-3 col-md-3">
                    <label for="MacAddress" class="form-label">MAC адрес(а)</label>
                    <input name="MacAddress" id="MacAddress" class="form-control" type="text" value="{{.record.MacAddress}}" title="Список через разделитель ;" />
                </div>
            </div>
            <div class="row g-3 mt-0">
                <div class="col-sm-6 col-md-3">
                    <label for="OS" class="form-label">Операционная система</label>
                    <input name="OS" id="OS" class="form-control" type="text" value="{{.record.OS}}" />
                </div>
                <div class="col-sm-6 col-md-3">
                    <label for="SystemType" class="form-label">Тип системы</label>
                    <input name="SystemType" id="SystemType" class="form-control" type="text" value="{{.record.SystemType}}" />
                </div>
                <div class="col-sm-6 col-md-3">
                    <label for="LicensingType" class="form-label">Тип лицензирования</label>
                    <input name="LicensingType" id="LicensingType" class="form-control" type="text" value="{{.record.LicensingType}}" />
                </div>
                <div class="col-sm-6 col-md-3">
                    <label for="SolutionType" class="form-label">Вариант решения</label>
                    <input name="SolutionType" id="SolutionType" class="form-control" type="text" value="{{.record.SolutionType}}" />
                </div>
            </div>
        </div>

        <div class="tab-pane fade" id="tab-itsystem" role="tabpanel" aria-labelledby="tab-itsystem-btn" tabindex="0">
            <div class="row g-3">
                <div class="col-12">
                    <label class="form-label">ИТ система</label>
                    <div class="row g-2">
                        <div class="col-md-4">
                            <input type="text" name="ITSystemKey" id="ITSystemKey" class="form-control"
                                value="{{.record.ITSystemKey}}" placeholder="CMDB-" autocomplete="off">
                            <div id="ITSystemKeyHint" class="form-text"></div>
                        </div>
                        <div class="col-md-8 position-relative">
                            <input type="text" id="ITSystemSearch" class="form-control"
                                placeholder="Поиск по справочнику: код, название, статус..." autocomplete="off">
                            <div id="ITSystemSearchResults" class="list-group position-absolute w-100 d-none it-system-dropdown"></div>
                        </div>
                    </div>
                    <div id="ITSystemDataList" class="d-none">
                        {{range $its := .ITSystemSpr}}
                        <div class="it-system-item"
                            data-key="{{$its.ObjectKey}}"
                            data-label="{{$its.Label}}"
                            data-full="{{$its.FullName}}"
                            data-status="{{$its.Status}}"
                            data-type="{{$its.SystemType}}"
                            data-biz="{{$its.BusinessColumn}}"
                            data-cfo="{{$its.CFO}}"></div>
                        {{end}}
                    </div>
                </div>
            </div>
            <div class="row g-3 mt-0">
                <div class="col-sm-6 col-md-4">
                    <label for="Owner" class="form-label">Ответственный</label>
                    <input name="Owner" id="Owner" class="form-control" type="text" value="{{.record.Owner}}" />
                </div>
                <div class="col-sm-6 col-md-4">
                    <label for="BusinessOwner" class="form-label">Владелец от бизнеса</label>
                    <input name="BusinessOwner" id="BusinessOwner" class="form-control" type="text" value="{{.record.BusinessOwner}}" />
                </div>
                <div class="col-sm-6 col-md-4">
                    <label for="ITOwner" class="form-label">Владелец со стороны ИТ</label>
                    <input name="ITOwner" id="ITOwner" class="form-control" type="text" value="{{.record.ITOwner}}" />
                </div>
                <div class="col-sm-6 col-md-4">
                    <label for="ProductOwner" class="form-label">Владелец продукта</label>
                    <input name="ProductOwner" id="ProductOwner" class="form-control" type="text" value="{{.record.ProductOwner}}" />
                </div>
                <div class="col-sm-6 col-md-4">
                    <label for="Support" class="form-label">Ответственные за поддержку</label>
                    <input name="Support" id="Support" class="form-control" type="text" value="{{.record.Support}}" />
                </div>
                <div class="col-sm-6 col-md-4">
                    <label for="SupportTeam" class="form-label">Подразделение поддержки</label>
                    <input name="SupportTeam" id="SupportTeam" class="form-control" type="text" value="{{.record.SupportTeam}}" />
                </div>
            </div>
            <div class="row g-3 mt-0">
                <div class="col-sm-6 col-md-4">
                    <label for="Users" class="form-label">Пользователи системы</label>
                    <input name="Users" id="Users" class="form-control" type="text" value="{{.record.Users}}" />
                </div>
                <div class="col-sm-6 col-md-4">
                    <label for="Allocation" class="form-label">Аллокация (подразделение)</label>
                    <input name="Allocation" id="Allocation" class="form-control" type="text" value="{{.record.Allocation}}" />
                </div>
                <div class="col-sm-6 col-md-4">
                    <label for="Role" class="form-label">Роль сервера</label>
                    <input name="Role" id="Role" class="form-control" type="text" value="{{.record.Role}}" title="Например: сервер баз данных, сервер приложений, хост" />
                </div>
            </div>
        </div>

        {{if not .IsNew}}
        <div class="tab-pane fade" id="tab-relateditsystems" role="tabpanel" aria-labelledby="tab-relateditsystems-btn" tabindex="0">
            <div id="relatedITSystemsBlock">
                <div class="d-flex flex-wrap justify-content-between align-items-start gap-2 mb-2">
                    <div>
                        <h5 class="mb-1">Связанные ИТ системы</h5>
                        <div class="small text-muted">ИТ системы и группы ИТ систем, косвенно связанные с сервером (например, инфраструктурные). Изменения в этом блоке сохраняются сразу и не требуют нажатия «Сохранить» в основной форме.</div>
                    </div>
                    <div class="d-flex flex-wrap gap-2">
                        <a href="/sprsrv/itsystemgroupslist" target="_blank" rel="noopener" class="btn btn-outline-secondary btn-sm rounded-pill px-3" title="Открыть справочник в новой вкладке, не теряя изменения формы">Группы ИТ систем</a>
                        {{if and .CanEdit (eq .record.Type 1)}}
                        <button type="button" id="relatedByHypervisorBtn" class="btn btn-outline-primary btn-sm rounded-pill px-3" title="Добавить в связанные ИТ системы ИТ-системы гипервизора, на котором работает эта ВМ">Связь по гипервизору</button>
                        {{end}}
                        {{if .CanEdit}}
                        <button type="button" id="relatedAddBtn" class="btn btn-success btn-sm rounded-pill px-3">Добавить</button>
                        {{end}}
                    </div>
                </div>
                <div id="relatedHypervisorStatus" class="small mt-1 d-none"></div>
                {{if not .ITSystemSpr}}
                <div class="alert alert-warning py-2 small mb-2" role="status">Справочник ИТ-систем Jira не загружен — наименования недоступны, в колонке наименования показываются коды.</div>
                {{end}}
                <div class="table-responsive">
                    <table class="table table-bordered table-sm align-middle mb-0">
                        <thead>
                            <tr>
                                <th style="width: 170px;">Тип связи</th>
                                <th style="width: 220px;">Код</th>
                                <th>Наименование</th>
                            </tr>
                        </thead>
                        <tbody id="relatedITSystemsBody">
                            {{range $r := .RelatedITSystems}}
                            <tr data-id="{{$r.Id}}" data-group-flag="{{if $r.GroupFlag}}1{{else}}0{{end}}" data-key="{{$r.ITSystemKey}}"{{if $.CanEdit}} class="row-context-target" data-menu-id="relatedITSystemRowMenu{{$r.Id}}" title="Правая кнопка мыши — меню действий"{{end}}>
                                <td>{{if $r.GroupFlag}}<span class="badge text-bg-info">Группа ИТ систем</span>{{else}}<span class="badge text-bg-secondary">ИТ система</span>{{end}}</td>
                                <td>{{$r.ITSystemKey}}</td>
                                <td>{{if $r.Name}}{{$r.Name}}{{else}}<span class="text-muted">не найдено в справочнике</span>{{end}}{{if $r.FullName}}<div class="small text-muted">{{$r.FullName}}</div>{{end}}</td>
                                {{if $.CanEdit}}
                                <td id="relatedITSystemRowMenu{{$r.Id}}" class="d-none">
                                    <a class="ctx-menu-item" href="#" data-related-action="edit" data-related-id="{{$r.Id}}">Изменить</a>
                                    <a class="ctx-menu-item" href="#" data-related-action="delete" data-related-id="{{$r.Id}}">Удалить</a>
                                </td>
                                {{end}}
                            </tr>
                            {{else}}
                            <tr>
                                <td colspan="3" class="text-center text-muted py-3">Связанные ИТ системы пока не добавлены.</td>
                            </tr>
                            {{end}}
                        </tbody>
                    </table>
                </div>
                <div id="ITSystemGroupDataList" class="d-none">
                    {{range $g := .ITSystemGroups}}
                    <div class="it-system-group-item" data-key="{{$g.ITSystemGroupKey}}" data-label="{{$g.GroupName}}"></div>
                    {{end}}
                </div>
                <div id="relatedITSystemsContextMenu" class="ctx-menu d-none"></div>
            </div>
        </div>
        {{end}}

        <div class="tab-pane fade" id="tab-placement" role="tabpanel" aria-labelledby="tab-placement-btn" tabindex="0">
            <div class="row g-3">
                <div class="col-12">
                    <label for="Anotation" class="form-label">Описание сервера</label>
                    <textarea name="Anotation" id="Anotation" class="form-control" rows="2">{{.record.Anotation}}</textarea>
                </div>
                <div class="col-12">
                    <label for="Details" class="form-label">Примечание</label>
                    <textarea name="Details" id="Details" class="form-control" rows="2">{{.record.Details}}</textarea>
                </div>
                <div class="col-12">
                    <label for="SZHistory" class="form-label">Номера СЗ</label>
                    <input name="SZHistory" id="SZHistory" class="form-control" type="text" value="{{.record.SZHistory}}" title="Через ; (точка с запятой), в хронологическом порядке" />
                </div>
                <div class="col-12">
                    <label class="form-label">Источник последнего обновления</label>
                    <div>
                        <span class="badge {{if eq .record.SourceUpdateType 1}}text-bg-secondary{{else if eq .record.SourceUpdateType 2}}text-bg-info{{else if eq .record.SourceUpdateType 3}}text-bg-primary{{else if eq .record.SourceUpdateType 4}}text-bg-warning{{else}}text-bg-light{{end}}">
                            {{if eq .record.SourceUpdateType 1}}Вручную{{else if eq .record.SourceUpdateType 2}}VMware{{else if eq .record.SourceUpdateType 3}}HPE OneView{{else if eq .record.SourceUpdateType 4}}Zabbix{{else}}Не указано{{end}}
                        </span>
                        <span class="small text-muted ms-1">проставляется автоматически при синхронизации/сохранении, вручную не редактируется</span>
                    </div>
                </div>
                {{if .PlacementAsync}}
                <div class="col-12">
                    <label class="form-label">Физическое размещение (ЦОД / Шкаф)</label>
                    <div class="form-control-plaintext" id="vmPlacementText">
                        <span class="spinner-border spinner-border-sm text-secondary me-1" role="status" aria-hidden="true"></span>
                        <span class="text-muted">определяется (запрос к vCenter)…</span>
                    </div>
                </div>
                {{else if .PlacementText}}
                <div class="col-12">
                    <label class="form-label">Физическое размещение (ЦОД / Шкаф)</label>
                    <div class="form-control-plaintext">
                        {{.PlacementText}}
                        {{if .PlacementHWSprId}}
                        <a href="/sprsrv/hwconfedit-tab/{{.PlacementHWSprId}}" class="ms-2 small" title="Изменить размещение в карточке оборудования">изменить в карточке оборудования</a>
                        {{end}}
                    </div>
                </div>
                {{end}}
            </div>
        </div>

    </div>

    <div class="d-flex gap-2">
        <input type="submit" title="{{if .IsNew}}Создать сервер{{else}}Сохранить изменения{{end}}" value="{{if .IsNew}}Создать{{else}}Сохранить{{end}}" class="btn btn-primary rounded-pill px-4" />
        <a href="/sprsrv/view2/{{.backmode}}/0" title="Вернуться без сохранения" class="btn btn-outline-secondary rounded-pill px-4">Отмена</a>
    </div>
</form>

{{if not .IsNew}}
<div class="modal fade" id="relatedITSystemsModal" tabindex="-1" aria-labelledby="relatedITSystemsModalTitle" aria-hidden="true">
    <div class="modal-dialog">
        <div class="modal-content">
            <form id="relatedITSystemsForm">
                <div class="modal-header">
                    <h5 class="modal-title" id="relatedITSystemsModalTitle">Связанная ИТ система</h5>
                    <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Закрыть"></button>
                </div>
                <div class="modal-body">
                    <input type="hidden" id="relatedRowId" value="">
                    <div id="relatedITSystemsError" class="alert alert-danger d-none" role="alert"></div>
                    <div class="mb-3">
                        <label class="form-label">Тип связи</label>
                        <div class="form-check form-check-inline">
                            <input class="form-check-input" type="radio" name="relatedGroupFlag" id="relatedGroupFlag0" value="0" checked>
                            <label class="form-check-label" for="relatedGroupFlag0">ИТ система</label>
                        </div>
                        <div class="form-check form-check-inline">
                            <input class="form-check-input" type="radio" name="relatedGroupFlag" id="relatedGroupFlag1" value="1">
                            <label class="form-check-label" for="relatedGroupFlag1">Группа ИТ систем</label>
                        </div>
                    </div>
                    <div class="mb-3">
                        <label for="relatedITSystemKey" class="form-label">Код</label>
                        <input type="text" id="relatedITSystemKey" class="form-control" autocomplete="off">
                        <div id="relatedITSystemKeyHint" class="form-text"></div>
                    </div>
                    <div class="mb-3 position-relative">
                        <label for="relatedITSystemSearch" class="form-label">Поиск по справочнику</label>
                        <input type="text" id="relatedITSystemSearch" class="form-control" autocomplete="off">
                        <div id="relatedITSystemSearchResults" class="list-group position-absolute w-100 d-none it-system-dropdown"></div>
                    </div>
                    <div class="small text-muted">Для группы выберите её в справочнике «Группы ИТ систем» или введите код группы. Для ИТ системы можно ввести код вручную или найти её по коду/названию.</div>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-outline-secondary rounded-pill px-3" data-bs-dismiss="modal">Отмена</button>
                    <button type="submit" id="relatedSaveBtn" class="btn btn-primary rounded-pill px-3">Сохранить</button>
                </div>
            </form>
        </div>
    </div>
</div>
{{end}}

<script>
(function () {
    function initRelatedITSystems() {
        var modalEl = document.getElementById('relatedITSystemsModal');
        if (!modalEl || typeof bootstrap === 'undefined') return;
        var modal = new bootstrap.Modal(modalEl);
        var serverId = {{.record.Id}};
        var canEdit = {{if .CanEdit}}true{{else}}false{{end}};
        var tbody = document.getElementById('relatedITSystemsBody');
        var addBtn = document.getElementById('relatedAddBtn');
        var hypervisorBtn = document.getElementById('relatedByHypervisorBtn');
        var hypervisorStatus = document.getElementById('relatedHypervisorStatus');
        var form = document.getElementById('relatedITSystemsForm');
        var rowIdInput = document.getElementById('relatedRowId');
        var keyInput = document.getElementById('relatedITSystemKey');
        var keyHint = document.getElementById('relatedITSystemKeyHint');
        var searchInput = document.getElementById('relatedITSystemSearch');
        var results = document.getElementById('relatedITSystemSearchResults');
        var errorEl = document.getElementById('relatedITSystemsError');
        var saveBtn = document.getElementById('relatedSaveBtn');
        var radio0 = document.getElementById('relatedGroupFlag0');
        var radio1 = document.getElementById('relatedGroupFlag1');
        if (!tbody || !form || !keyInput || !searchInput || !results) return;

        function readItems(selector, attrLabel, attrFull) {
            var list = document.querySelectorAll(selector);
            return Array.prototype.map.call(list, function (el) {
                return {
                    key: el.getAttribute('data-key') || '',
                    label: el.getAttribute(attrLabel) || '',
                    full: el.getAttribute(attrFull) || '',
                    status: el.getAttribute('data-status') || '',
                    type: el.getAttribute('data-type') || '',
                    biz: el.getAttribute('data-biz') || '',
                    cfo: el.getAttribute('data-cfo') || ''
                };
            });
        }
        var systemItems = readItems('#ITSystemDataList .it-system-item', 'data-label', 'data-full');
        var groupItems = readItems('#ITSystemGroupDataList .it-system-group-item', 'data-label', 'data-full');
        if (canEdit && addBtn) {
            addBtn.addEventListener('click', function () { openModal(null); });
        }
        if (canEdit && hypervisorBtn) {
            hypervisorBtn.addEventListener('click', function () {
                hideError();
                hideRowMenu();
                if (hypervisorStatus) {
                    hypervisorStatus.className = 'small mt-1 text-muted';
                    hypervisorStatus.textContent = 'Определение гипервизора и его ИТ систем…';
                    hypervisorStatus.classList.remove('d-none');
                }
                hypervisorBtn.disabled = true;
                postJSON('/sprsrv/serveritsystemsbyhypervisor', { serverId: serverId }).then(function (res) {
                    if (!res.httpOk || !res.body || !res.body.ok) {
                        if (hypervisorStatus) {
                            hypervisorStatus.className = 'small mt-1 text-danger';
                            hypervisorStatus.textContent = (res.body && res.body.error) || 'Не удалось определить гипервизор';
                        }
                        return;
                    }
                    renderRows(res.body.rows || []);
                    if (hypervisorStatus) {
                        var text = 'Гипервизор: ' + (res.body.hypervisor || '—') + '. ';
                        if (res.body.added > 0) {
                            text += 'Добавлено ИТ систем: ' + res.body.added + '.';
                            if (res.body.already > 0) text += ' Уже были: ' + res.body.already + '.';
                            hypervisorStatus.className = 'small mt-1 text-success';
                        } else {
                            text += res.body.message || 'Новых ИТ систем не найдено.';
                            hypervisorStatus.className = 'small mt-1 text-muted';
                        }
                        hypervisorStatus.textContent = text;
                    }
                }).catch(function (err) {
                    if (hypervisorStatus) {
                        hypervisorStatus.className = 'small mt-1 text-danger';
                        hypervisorStatus.textContent = 'Ошибка сети: ' + String(err);
                    }
                }).finally(function () {
                    hypervisorBtn.disabled = false;
                });
            });
        }

        function isGroup() { return !!(radio1 && radio1.checked); }
        function currentItems() { return isGroup() ? groupItems : systemItems; }
        function describe(item) {
            var parts = [item.key];
            if (item.label) parts.push(item.label);
            if (item.full) parts.push(item.full);
            return parts.join(' — ');
        }
        function updatePlaceholders() {
            keyInput.placeholder = isGroup() ? 'Код группы ИТ систем' : 'CMDB-';
            searchInput.placeholder = isGroup()
                ? 'Поиск по справочнику групп: код или наименование...'
                : 'Поиск по справочнику: код, название, статус...';
        }
        function hideResults() {
            results.classList.add('d-none');
            results.innerHTML = '';
        }
        function findMatches(query) {
            var q = query.trim().toLowerCase();
            if (!q) return [];
            return currentItems().filter(function (item) {
                return item.key.toLowerCase().indexOf(q) !== -1 ||
                    item.label.toLowerCase().indexOf(q) !== -1 ||
                    item.full.toLowerCase().indexOf(q) !== -1 ||
                    item.status.toLowerCase().indexOf(q) !== -1 ||
                    item.type.toLowerCase().indexOf(q) !== -1 ||
                    item.biz.toLowerCase().indexOf(q) !== -1 ||
                    item.cfo.toLowerCase().indexOf(q) !== -1;
            });
        }
        function updateHint() {
            var key = keyInput.value.trim();
            if (!key) {
                keyHint.textContent = '';
                keyHint.classList.remove('text-danger');
                return;
            }
            var match = findByKey(key);
            if (match) {
                keyHint.textContent = describe(match);
                keyHint.classList.remove('text-danger');
                return;
            }
            // Частичный ввод: показываем найденные совпадения, а не сразу
            // «не найдено» — как в подсказках справочников в других режимах.
            var matches = findMatches(key);
            if (matches.length) {
                var word = matches.length === 1 ? 'совпадение' :
                    (matches.length >= 2 && matches.length <= 4 ? 'совпадения' : 'совпадений');
                var preview = matches.slice(0, 3).map(describe).join('; ');
                keyHint.textContent = 'Найдено ' + matches.length + ' ' + word + ': ' + preview +
                    (matches.length > 3 ? ' …' : '');
                keyHint.classList.remove('text-danger');
                return;
            }
            if (isGroup()) {
                keyHint.textContent = 'Группа не найдена в справочнике «Группы ИТ систем»';
                keyHint.classList.add('text-danger');
            } else {
                keyHint.textContent = 'ИТ система не найдена в справочнике';
                keyHint.classList.add('text-danger');
            }
        }
        function findByKey(key) {
            if (!key) return null;
            var lower = key.toLowerCase();
            var list = currentItems();
            for (var i = 0; i < list.length; i++) {
                if (list[i].key.toLowerCase() === lower) return list[i];
            }
            return null;
        }
        function renderResults(query) {
            var q = query.trim().toLowerCase();
            if (!q) { hideResults(); return; }
            var matches = findMatches(query).slice(0, 50);
            if (!matches.length) {
                results.innerHTML = '<div class="list-group-item text-muted">Ничего не найдено</div>';
                results.classList.remove('d-none');
                return;
            }
            results.innerHTML = '';
            matches.forEach(function (item) {
                var row = document.createElement('button');
                row.type = 'button';
                row.className = 'list-group-item list-group-item-action';
                row.innerHTML = '<div>' + escapeHtml(item.key) + (item.label ? ' — ' + escapeHtml(item.label) : '') + '</div>' +
                    (item.full ? '<small>' + escapeHtml(item.full) + '</small>' : '');
                row.addEventListener('click', function () {
                    keyInput.value = item.key;
                    searchInput.value = describe(item);
                    updateHint();
                    hideResults();
                });
                results.appendChild(row);
            });
            results.classList.remove('d-none');
        }
        function escapeHtml(s) {
            var div = document.createElement('div');
            div.textContent = s == null ? '' : String(s);
            return div.innerHTML;
        }
        function syncSearchFromKey() {
            var key = keyInput.value.trim();
            var match = findByKey(key);
            searchInput.value = match ? describe(match) : key;
            updateHint();
        }
        function setType(groupFlag) {
            if (radio0) radio0.checked = !groupFlag;
            if (radio1) radio1.checked = !!groupFlag;
            updatePlaceholders();
        }
        function hideError() {
            errorEl.textContent = '';
            errorEl.classList.add('d-none');
        }
        function showError(msg) {
            errorEl.textContent = msg || 'Не удалось сохранить запись';
            errorEl.classList.remove('d-none');
        }
        function openModal(row) {
            hideError();
            hideResults();
            rowIdInput.value = row ? (row.getAttribute('data-id') || '') : '';
            var groupFlag = row ? row.getAttribute('data-group-flag') === '1' : false;
            setType(groupFlag);
            keyInput.value = row ? (row.getAttribute('data-key') || '') : '';
            searchInput.value = '';
            document.getElementById('relatedITSystemsModalTitle').textContent =
                row ? 'Изменить связанную ИТ систему' : 'Добавить связанную ИТ систему';
            syncSearchFromKey();
            updateHint();
            modal.show();
        }
        function renderRows(rows) {
            tbody.innerHTML = '';
            if (!rows || !rows.length) {
                var empty = document.createElement('tr');
                var td = document.createElement('td');
                td.colSpan = 4;
                td.className = 'text-center text-muted py-3';
                td.textContent = 'Связанные ИТ системы пока не добавлены.';
                empty.appendChild(td);
                tbody.appendChild(empty);
                return;
            }
            rows.forEach(function (row) {
                var tr = document.createElement('tr');
                tr.setAttribute('data-id', row.id);
                tr.setAttribute('data-group-flag', row.groupFlag ? '1' : '0');
                tr.setAttribute('data-key', row.itSystemKey || '');
                if (canEdit) {
                    tr.className = 'row-context-target';
                    tr.setAttribute('data-menu-id', 'relatedITSystemRowMenu' + row.id);
                    tr.setAttribute('title', 'Правая кнопка мыши — меню действий');
                }
                var typeTd = document.createElement('td');
                var badge = document.createElement('span');
                badge.className = 'badge ' + (row.groupFlag ? 'text-bg-info' : 'text-bg-secondary');
                badge.textContent = row.groupFlag ? 'Группа ИТ систем' : 'ИТ система';
                typeTd.appendChild(badge);
                var keyTd = document.createElement('td');
                keyTd.textContent = row.itSystemKey || '';
                var nameTd = document.createElement('td');
                if (row.name) {
                    nameTd.textContent = row.name;
                } else {
                    var nf = document.createElement('span');
                    nf.className = 'text-muted';
                    nf.textContent = 'не найдено в справочнике';
                    nameTd.appendChild(nf);
                }
                if (row.fullName) {
                    var full = document.createElement('div');
                    full.className = 'small text-muted';
                    full.textContent = row.fullName;
                    nameTd.appendChild(full);
                }
                tr.appendChild(typeTd);
                tr.appendChild(keyTd);
                tr.appendChild(nameTd);
                if (canEdit) {
                    var menuTd = document.createElement('td');
                    menuTd.id = 'relatedITSystemRowMenu' + row.id;
                    menuTd.className = 'd-none';
                    var editLink = document.createElement('a');
                    editLink.className = 'ctx-menu-item';
                    editLink.href = '#';
                    editLink.setAttribute('data-related-action', 'edit');
                    editLink.setAttribute('data-related-id', String(row.id));
                    editLink.textContent = 'Изменить';
                    var delLink = document.createElement('a');
                    delLink.className = 'ctx-menu-item';
                    delLink.href = '#';
                    delLink.setAttribute('data-related-action', 'delete');
                    delLink.setAttribute('data-related-id', String(row.id));
                    delLink.textContent = 'Удалить';
                    menuTd.appendChild(editLink);
                    menuTd.appendChild(delLink);
                    tr.appendChild(menuTd);
                }
                tbody.appendChild(tr);
            });
        }
        function postJSON(url, payload) {
            return fetch(url, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            }).then(function (resp) {
                return resp.json().catch(function () { return { ok: false, error: 'HTTP ' + resp.status }; })
                    .then(function (body) { return { httpOk: resp.ok, body: body }; });
            });
        }
        var rowMenu = document.getElementById('relatedITSystemsContextMenu');
        function hideRowMenu() {
            if (!rowMenu) return;
            rowMenu.classList.add('d-none');
            rowMenu.innerHTML = '';
        }
        function deleteRelatedRow(row) {
            var id = row ? parseInt(row.getAttribute('data-id'), 10) : 0;
            if (!id) return;
            var key = row.getAttribute('data-key') || '';
            if (!confirm('Удалить запись' + (key ? ' «' + key + '»' : '') + ' из блока «Связанные ИТ системы»?')) return;
            postJSON('/sprsrv/serveritsystemsdelete', { id: id, serverId: serverId }).then(function (res) {
                if (!res.httpOk || !res.body || !res.body.ok) {
                    alert((res.body && res.body.error) || 'Не удалось удалить запись');
                    return;
                }
                renderRows(res.body.rows || []);
            }).catch(function (err) {
                alert('Ошибка сети: ' + String(err));
            });
        }
        tbody.addEventListener('contextmenu', function (evt) {
            var tr = evt.target.closest('tr[data-menu-id]');
            if (!tr || !rowMenu) return;
            var source = document.getElementById(tr.getAttribute('data-menu-id'));
            if (!source) return;
            evt.preventDefault();
            rowMenu.innerHTML = source.innerHTML;
            rowMenu.classList.remove('d-none');
            var x = evt.clientX, y = evt.clientY;
            var maxX = window.innerWidth - rowMenu.offsetWidth - 8;
            var maxY = window.innerHeight - rowMenu.offsetHeight - 8;
            if (x > maxX) x = Math.max(8, maxX);
            if (y > maxY) y = Math.max(8, maxY);
            rowMenu.style.left = x + 'px';
            rowMenu.style.top = y + 'px';
        });
        if (rowMenu) {
            rowMenu.addEventListener('click', function (evt) {
                var a = evt.target.closest('[data-related-action]');
                if (!a) return;
                evt.preventDefault();
                var id = parseInt(a.getAttribute('data-related-id'), 10);
                var tr = tbody.querySelector('tr[data-id="' + id + '"]');
                var action = a.getAttribute('data-related-action');
                hideRowMenu();
                if (!tr) return;
                if (action === 'edit') openModal(tr);
                else if (action === 'delete') deleteRelatedRow(tr);
            });
            document.addEventListener('click', function (evt) {
                if (!rowMenu.contains(evt.target)) hideRowMenu();
            });
            document.addEventListener('scroll', hideRowMenu, true);
            window.addEventListener('resize', hideRowMenu);
        }
        if (radio0) radio0.addEventListener('change', function () {
            keyInput.value = ''; searchInput.value = ''; hideResults(); hideError(); updateHint();
        });
        if (radio1) radio1.addEventListener('change', function () {
            keyInput.value = ''; searchInput.value = ''; hideResults(); hideError(); updateHint();
        });
        keyInput.addEventListener('input', updateHint);
        keyInput.addEventListener('blur', updateHint);
        searchInput.addEventListener('input', function () { renderResults(searchInput.value); });
        searchInput.addEventListener('focus', function () {
            if (searchInput.value.trim()) renderResults(searchInput.value);
        });
        document.addEventListener('click', function (evt) {
            if (evt.target !== searchInput && !results.contains(evt.target)) hideResults();
        });
        form.addEventListener('submit', function (evt) {
            evt.preventDefault();
            hideError();
            var key = keyInput.value.trim();
            if (!key) {
                showError(isGroup() ? 'Выберите группу ИТ систем.' : 'Выберите ИТ систему из справочника.');
                return;
            }
            // Связанные ИТ системы и группы добавляются только из существующих
            // справочников: произвольный код не сохраняется.
            var match = findByKey(key);
            if (!match) {
                showError(isGroup()
                    ? 'Группа не найдена в справочнике «Группы ИТ систем». Выберите группу из найденных совпадений.'
                    : 'ИТ система не найдена в справочнике. Выберите ИТ систему из найденных совпадений.');
                return;
            }
            key = match.key;
            keyInput.value = key;
            var payload = {
                id: rowIdInput.value ? parseInt(rowIdInput.value, 10) : 0,
                serverId: serverId,
                groupFlag: isGroup(),
                itSystemKey: key
            };
            saveBtn.disabled = true;
            postJSON('/sprsrv/serveritsystemssave', payload).then(function (res) {
                if (!res.httpOk || !res.body || !res.body.ok) {
                    showError((res.body && res.body.error) || 'Не удалось сохранить запись');
                    return;
                }
                modal.hide();
                renderRows(res.body.rows || []);
            }).catch(function (err) {
                showError('Ошибка сети: ' + String(err));
            }).finally(function () { saveBtn.disabled = false; });
        });
        updatePlaceholders();
    }
    document.addEventListener('DOMContentLoaded', initRelatedITSystems);
})();
</script>
