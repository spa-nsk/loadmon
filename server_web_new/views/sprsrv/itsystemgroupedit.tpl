<div class="hero-text mb-3 d-flex flex-wrap justify-content-between align-items-start gap-2">
    <div>
        <h2>{{if .IsNew}}Новая группа ИТ систем{{else}}Группа ИТ систем{{end}}</h2>
        <div class="text-muted">Справочник «Группы ИТ систем»{{if not .IsNew}} &middot; Id: {{.Group.Id}}{{end}}</div>
    </div>
    <div class="d-flex gap-2">
        <a href="/sprsrv/itsystemgroupslist" class="btn btn-outline-secondary rounded-pill px-3">К списку групп</a>
    </div>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}

<form id="groupEditForm" method="POST" action="/sprsrv/itsystemgroupedit/{{.Group.Id}}" class="mb-0">
    <div class="row g-3">
        <div class="col-md-4">
            <label for="ITSystemGroupKey" class="form-label">Ключ группы</label>
            <input id="ITSystemGroupKey" name="ITSystemGroupKey" class="form-control" type="text"
                value="{{.Group.ITSystemGroupKey}}" placeholder="Например: INFRA" autocomplete="off">
            <div class="form-text">Уникальный код группы; при изменении ссылки в связанных ИТ системах обновляются автоматически.</div>
        </div>
        <div class="col-md-8">
            <label for="GroupName" class="form-label">Наименование группы</label>
            <input id="GroupName" name="GroupName" class="form-control" type="text" value="{{.Group.GroupName}}"
                placeholder="Например: Инфраструктурные ИТ системы" autocomplete="off">
        </div>
    </div>
</form>

<div class="d-flex flex-nowrap align-items-center gap-2 mt-3">
    {{if .CanAdmin}}
    <button type="submit" form="groupEditForm" class="btn btn-primary rounded-pill px-4">Сохранить</button>
    {{end}}
    <a href="/sprsrv/itsystemgroupslist" class="btn btn-outline-secondary rounded-pill px-4">Отмена</a>
</div>

{{if not .IsNew}}
<div class="mt-4" id="groupITSystemsBlock">
    <div class="d-flex flex-wrap justify-content-between align-items-start gap-2 mb-2">
        <div>
            <h5 class="mb-1">ИТ системы группы</h5>
            <div class="small text-muted">ИТ системы, входящие в группу. Добавление выполняется через модальную форму, изменение и удаление — через контекстное меню строки (правая кнопка мыши). Изменения сохраняются сразу.</div>
        </div>
        {{if .CanAdmin}}
        <button type="button" id="groupMemberAddBtn" class="btn btn-success btn-sm rounded-pill px-3">Добавить ИТ систему</button>
        {{end}}
    </div>
    <div class="table-responsive">
        <table class="table table-bordered table-sm align-middle mb-0">
            <thead>
                <tr>
                    <th style="width: 90px;">Id</th>
                    <th style="width: 220px;">Код</th>
                    <th>Наименование</th>
                </tr>
            </thead>
            <tbody id="groupMembersBody">
                {{range $m := .GroupMembers}}
                <tr data-id="{{$m.Id}}" data-key="{{$m.ITSystemKey}}"{{if $.CanAdmin}} class="row-context-target" data-menu-id="groupMemberRowMenu{{$m.Id}}" title="Правая кнопка мыши — меню действий"{{end}}>
                    <td>{{$m.Id}}</td>
                    <td>{{$m.ITSystemKey}}</td>
                    <td>{{if $m.Name}}{{$m.Name}}{{else}}<span class="text-muted">не найдено в справочнике</span>{{end}}{{if $m.FullName}}<div class="small text-muted">{{$m.FullName}}</div>{{end}}</td>
                    {{if $.CanAdmin}}
                    <td id="groupMemberRowMenu{{$m.Id}}" class="d-none">
                        <a class="ctx-menu-item" href="#" data-group-member-action="edit" data-group-member-id="{{$m.Id}}">Изменить</a>
                        <a class="ctx-menu-item" href="#" data-group-member-action="delete" data-group-member-id="{{$m.Id}}">Удалить</a>
                    </td>
                    {{end}}
                </tr>
                {{else}}
                <tr>
                    <td colspan="3" class="text-center text-muted py-3">В группу пока не добавлены ИТ системы.</td>
                </tr>
                {{end}}
            </tbody>
        </table>
    </div>
    <div id="groupMembersContextMenu" class="ctx-menu d-none"></div>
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

<div class="modal fade" id="groupMemberModal" tabindex="-1" aria-labelledby="groupMemberModalTitle" aria-hidden="true">
    <div class="modal-dialog">
        <div class="modal-content">
            <form id="groupMemberForm">
                <div class="modal-header">
                    <h5 class="modal-title" id="groupMemberModalTitle">ИТ система группы</h5>
                    <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Закрыть"></button>
                </div>
                <div class="modal-body">
                    <input type="hidden" id="groupMemberRowId" value="">
                    <div id="groupMemberError" class="alert alert-danger d-none" role="alert"></div>
                    <div class="mb-3">
                        <label for="groupMemberKey" class="form-label">Код</label>
                        <input type="text" id="groupMemberKey" class="form-control" autocomplete="off">
                        <div id="groupMemberKeyHint" class="form-text"></div>
                    </div>
                    <div class="mb-3 position-relative">
                        <label for="groupMemberSearch" class="form-label">Поиск по справочнику</label>
                        <input type="text" id="groupMemberSearch" class="form-control" autocomplete="off" placeholder="Поиск по справочнику: код, название, статус...">
                        <div id="groupMemberSearchResults" class="list-group position-absolute w-100 d-none it-system-dropdown"></div>
                    </div>
                    <div class="small text-muted">В группу можно добавить только ИТ систему из справочника.</div>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-outline-secondary rounded-pill px-3" data-bs-dismiss="modal">Отмена</button>
                    <button type="submit" id="groupMemberSaveBtn" class="btn btn-primary rounded-pill px-3">Сохранить</button>
                </div>
            </form>
        </div>
    </div>
</div>

<script>
(function () {
    function initGroupMembers() {
        var modalEl = document.getElementById('groupMemberModal');
        if (!modalEl || typeof bootstrap === 'undefined') return;
        var modal = new bootstrap.Modal(modalEl);
        var groupId = {{.Group.Id}};
        var canEdit = {{if .CanAdmin}}true{{else}}false{{end}};
        var tbody = document.getElementById('groupMembersBody');
        var addBtn = document.getElementById('groupMemberAddBtn');
        var form = document.getElementById('groupMemberForm');
        var rowIdInput = document.getElementById('groupMemberRowId');
        var keyInput = document.getElementById('groupMemberKey');
        var keyHint = document.getElementById('groupMemberKeyHint');
        var searchInput = document.getElementById('groupMemberSearch');
        var results = document.getElementById('groupMemberSearchResults');
        var errorEl = document.getElementById('groupMemberError');
        var saveBtn = document.getElementById('groupMemberSaveBtn');
        if (!tbody || !form || !keyInput || !searchInput || !results) return;

        var items = Array.prototype.map.call(document.querySelectorAll('#ITSystemDataList .it-system-item'), function (el) {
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

        function describe(item) {
            var parts = [item.key];
            if (item.label) parts.push(item.label);
            if (item.full) parts.push(item.full);
            return parts.join(' — ');
        }
        function findByKey(key) {
            if (!key) return null;
            var lower = key.toLowerCase();
            for (var i = 0; i < items.length; i++) {
                if (items[i].key.toLowerCase() === lower) return items[i];
            }
            return null;
        }
        function findMatches(query) {
            var q = query.trim().toLowerCase();
            if (!q) return [];
            return items.filter(function (item) {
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
            var matches = findMatches(key);
            if (matches.length) {
                var word = matches.length === 1 ? 'совпадение' :
                    (matches.length >= 2 && matches.length <= 4 ? 'совпадения' : 'совпадений');
                keyHint.textContent = 'Найдено ' + matches.length + ' ' + word + ': ' +
                    matches.slice(0, 3).map(describe).join('; ') + (matches.length > 3 ? ' …' : '');
                keyHint.classList.remove('text-danger');
                return;
            }
            keyHint.textContent = 'ИТ система не найдена в справочнике';
            keyHint.classList.add('text-danger');
        }
        function hideResults() {
            results.classList.add('d-none');
            results.innerHTML = '';
        }
        function renderResults(query) {
            var matches = findMatches(query).slice(0, 50);
            if (!matches.length) {
                if (query.trim()) {
                    results.innerHTML = '<div class="list-group-item text-muted">Ничего не найдено</div>';
                    results.classList.remove('d-none');
                } else {
                    hideResults();
                }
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
            keyInput.value = row ? (row.getAttribute('data-key') || '') : '';
            searchInput.value = '';
            document.getElementById('groupMemberModalTitle').textContent =
                row ? 'Изменить ИТ систему группы' : 'Добавить ИТ систему в группу';
            syncSearchFromKey();
            updateHint();
            modal.show();
        }
        function renderRows(rows) {
            tbody.innerHTML = '';
            if (!rows || !rows.length) {
                var empty = document.createElement('tr');
                var td = document.createElement('td');
                td.colSpan = 3;
                td.className = 'text-center text-muted py-3';
                td.textContent = 'В группу пока не добавлены ИТ системы.';
                empty.appendChild(td);
                tbody.appendChild(empty);
                return;
            }
            rows.forEach(function (row) {
                var tr = document.createElement('tr');
                tr.setAttribute('data-id', row.id);
                tr.setAttribute('data-key', row.itSystemKey || '');
                if (canEdit) {
                    tr.className = 'row-context-target';
                    tr.setAttribute('data-menu-id', 'groupMemberRowMenu' + row.id);
                    tr.setAttribute('title', 'Правая кнопка мыши — меню действий');
                }
                var idTd = document.createElement('td');
                idTd.textContent = row.id;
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
                tr.appendChild(idTd);
                tr.appendChild(keyTd);
                tr.appendChild(nameTd);
                if (canEdit) {
                    var menuTd = document.createElement('td');
                    menuTd.id = 'groupMemberRowMenu' + row.id;
                    menuTd.className = 'd-none';
                    var editLink = document.createElement('a');
                    editLink.className = 'ctx-menu-item';
                    editLink.href = '#';
                    editLink.setAttribute('data-group-member-action', 'edit');
                    editLink.setAttribute('data-group-member-id', String(row.id));
                    editLink.textContent = 'Изменить';
                    var delLink = document.createElement('a');
                    delLink.className = 'ctx-menu-item';
                    delLink.href = '#';
                    delLink.setAttribute('data-group-member-action', 'delete');
                    delLink.setAttribute('data-group-member-id', String(row.id));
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
        var rowMenu = document.getElementById('groupMembersContextMenu');
        function hideRowMenu() {
            if (!rowMenu) return;
            rowMenu.classList.add('d-none');
            rowMenu.innerHTML = '';
        }
        function deleteRelatedRow(row) {
            var id = row ? parseInt(row.getAttribute('data-id'), 10) : 0;
            if (!id) return;
            var key = row.getAttribute('data-key') || '';
            if (!confirm('Удалить ИТ систему' + (key ? ' «' + key + '»' : '') + ' из группы?')) return;
            postJSON('/sprsrv/itsystemgroupmemberdelete', { id: id, itSystemGroupId: groupId }).then(function (res) {
                if (!res.httpOk || !res.body || !res.body.ok) {
                    alert((res.body && res.body.error) || 'Не удалось удалить запись');
                    return;
                }
                renderRows(res.body.rows || []);
            }).catch(function (err) {
                alert('Ошибка сети: ' + String(err));
            });
        }
        if (canEdit && addBtn) {
            addBtn.addEventListener('click', function () { openModal(null); });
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
                var a = evt.target.closest('[data-group-member-action]');
                if (!a) return;
                evt.preventDefault();
                var id = parseInt(a.getAttribute('data-group-member-id'), 10);
                var tr = tbody.querySelector('tr[data-id="' + id + '"]');
                var action = a.getAttribute('data-group-member-action');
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
                showError('Выберите ИТ систему из справочника.');
                return;
            }
            var match = findByKey(key);
            if (!match) {
                showError('ИТ система не найдена в справочнике. Выберите ИТ систему из найденных совпадений.');
                return;
            }
            key = match.key;
            keyInput.value = key;
            var payload = {
                id: rowIdInput.value ? parseInt(rowIdInput.value, 10) : 0,
                itSystemGroupId: groupId,
                itSystemKey: key
            };
            saveBtn.disabled = true;
            postJSON('/sprsrv/itsystemgroupmembersave', payload).then(function (res) {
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
        updateHint();
    }
    document.addEventListener('DOMContentLoaded', initGroupMembers);
})();
</script>
{{end}}
