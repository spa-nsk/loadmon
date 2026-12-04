<div class="hero-text mb-3">
    <h2>Обновление связей серверов и ИТ систем</h2>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote text-success">{{.flash.notice}}</blockquote>
{{end}}

<div class="hw-card">
    <h6>Загрузка файла</h6>
    <p class="text-muted">
        Загрузите xlsx-файл связей серверов с ИТ системами. Читается лист
        <b>«1 + 1»</b>, первая строка — заголовки колонок:
    </p>
    <ul class="text-muted small">
        <li><b>Label</b> — имя сервера: ищется в карточке
            <code>models.ServerSprRecords.Name</code>, затем
            <code>NameFQDN</code> (регистр не важен, запись с пометкой
            «к уничтожению» не рассматривается);</li>
        <li><b>CMDB ID</b> — код ИТ-системы (например, <code>CMDB-2281933</code>),
            который записывается в <code>ServerSprRecords.ITSystemKey</code>.</li>
    </ul>
    <p class="text-muted small mb-3">
        После установки кода ИТ-системы в карточку переносятся те же зависимые поля, что и при
        выборе ИТ-системы в карточке сервера: критичность, мониторинг, резервное копирование,
        владельцы (бизнес/ИТ/продукт), поддержка и команда поддержки, тип системы,
        лицензирование, вариант решения, пользователи, бизнес-направление.
        Если имя сервера не найдено или найдено несколько карточек — строка пропускается
        с пояснением в отчёте; если код ИТ-системы отсутствует в справочнике Jira —
        переносится только сам код (как и при ручном вводе в карточке).
        Изменения, сделанные импортом, попадают в историю изменений карточки
        (<a href="/admin/serverspreventlog">/admin/serverspreventlog</a>).
    </p>
    <form role="form" method="POST" enctype="multipart/form-data">
        <div class="row g-3 align-items-end">
            <div class="col-12 col-md-6">
                <label for="ImportFile" class="form-label">Файл (.xlsx)</label>
                <input type="file" id="ImportFile" name="ImportFile" class="form-control" accept=".xlsx" required>
            </div>
            <div class="col-12 col-md-auto">
                <button type="submit" class="btn btn-primary rounded-pill px-4">Загрузить и обновить связи</button>
            </div>
        </div>
        <div class="form-check mt-3">
            <input class="form-check-input" type="checkbox" value="1" id="DryRun" name="DryRun">
            <label class="form-check-label small" for="DryRun">
                Только проверка: сопоставить и показать изменения, не записывая в БД
            </label>
        </div>
    </form>
</div>

{{if .JobId}}
<!-- Индикатор прогресса и построчный отчёт последнего запуска - тот же приём
     (AJAX-опрос раз в секунду), что на /admin/importstorages, см.
     controllers/adminimportserversystems.go:AdminImportServerSystemsStatus. -->
<div class="hw-card mt-3" id="importProgressCard">
    <h6>Задание: {{.JobId}}</h6>
    <div class="progress" style="height: 26px;">
        <div id="importProgressBar" class="progress-bar progress-bar-striped progress-bar-animated bg-primary"
             role="progressbar" style="width: 0%;" aria-valuenow="0" aria-valuemin="0" aria-valuemax="100">0%</div>
    </div>
    <div id="importProgressStats" class="mt-3 small text-muted">Опрос статуса...</div>
    <div id="importJiraWarning" class="alert alert-warning small mt-3 d-none"></div>
    <div id="importCatalogWarning" class="alert alert-warning small mt-3 d-none">
        Справочник ИТ-систем ещё не загружен (Jira): переносятся только коды
        ИТ-систем, зависимые поля карточек не обновляются. Дождитесь загрузки
        справочника и повторите импорт.
    </div>
    <div id="importReport" class="mt-3 d-none">
        <div class="row g-2 align-items-end mb-2" id="importReportFilters">
            <div class="col-auto">
                <label class="form-label small mb-1" for="reportStatus">Результат</label>
                <select id="reportStatus" class="form-select form-select-sm">
                    <option value="all">все</option>
                    <option value="updated">обновлено</option>
                    <option value="preview">будет обновлено</option>
                    <option value="unchanged">без изменений</option>
                    <option value="skipped">пропущено</option>
                </select>
            </div>
            <div class="col-12 col-md-4">
                <label class="form-label small mb-1" for="reportQuery">Поиск по отчёту</label>
                <input type="text" id="reportQuery" class="form-control form-control-sm"
                       placeholder="Label, сервер, CMDB ID, причина">
            </div>
            <div class="col-auto">
                <a id="reportExport" class="btn btn-sm btn-outline-primary rounded-pill px-3" href="#" role="button">
                    Выгрузить в XLSX
                </a>
            </div>
            <div class="col-auto small text-muted" id="reportFilterInfo"></div>
        </div>
        <div class="table-responsive" style="max-height: 60vh;">
            <table class="table table-sm align-middle small mb-0">
                <thead>
                    <tr>
                        <th scope="col" class="text-nowrap">Стр.</th>
                        <th scope="col">Label</th>
                        <th scope="col">CMDB ID</th>
                        <th scope="col">Сервер</th>
                        <th scope="col">Изменённые поля</th>
                        <th scope="col">Результат</th>
                    </tr>
                </thead>
                <tbody id="importReportBody"></tbody>
            </table>
        </div>
        <div id="importReportNote" class="small text-muted mt-2"></div>
    </div>
</div>

<script>
    (function () {
        var jobId = "{{.JobId}}";
        if (!jobId) return;

        var bar = document.getElementById('importProgressBar');
        var stats = document.getElementById('importProgressStats');
        var jiraWarning = document.getElementById('importJiraWarning');
        var catalogWarning = document.getElementById('importCatalogWarning');
        var report = document.getElementById('importReport');
        var tbody = document.getElementById('importReportBody');
        var note = document.getElementById('importReportNote');
        var statusSelect = document.getElementById('reportStatus');
        var queryInput = document.getElementById('reportQuery');
        var exportLink = document.getElementById('reportExport');
        var filterInfo = document.getElementById('reportFilterInfo');
        var timer = null;

        // Все загруженные строки отчёта (страница получает до 1000: сначала
        // пропущенные). Фильтр ниже работает по ним на клиенте, а выгрузка в
        // XLSX запрашивает у сервера ВСЕ строки задания с теми же фильтрами.
        var allRows = [];
        var reportTruncated = false;

        var STATUS_LABELS = {
            updated: 'обновлено',
            preview: 'будет обновлено',
            unchanged: 'без изменений',
            skipped: 'пропущено'
        };
        var STATUS_CLASSES = {
            updated: 'text-bg-success',
            preview: 'text-bg-info',
            unchanged: 'text-bg-secondary',
            skipped: 'text-bg-warning'
        };

        function escapeHtml(s) {
            return String(s == null ? '' : s)
                .replace(/&/g, '&amp;')
                .replace(/</g, '&lt;')
                .replace(/>/g, '&gt;');
        }

        function cellText(tr, value) {
            var td = document.createElement('td');
            td.textContent = value == null ? '' : String(value);
            return td;
        }

        function renderRows(rows) {
            tbody.innerHTML = '';
            (rows || []).forEach(function (r) {
                var tr = document.createElement('tr');
                tr.appendChild(cellText(tr, r.row));
                tr.appendChild(cellText(tr, r.label));
                tr.appendChild(cellText(tr, r.cmdb_id));

                var serverText = '—';
                if (r.server_name) {
                    if (r.server_count > 1) {
                        serverText = r.server_count + ' карт.: ' + r.server_name;
                    } else {
                        serverText = r.server_name + (r.server_id ? ' (Id=' + r.server_id + ')' : '');
                    }
                }
                var serverTd = cellText(tr, serverText);
                if (r.match_field) serverTd.title = 'сопоставлено по ' + r.match_field;
                tr.appendChild(serverTd);

                tr.appendChild(cellText(tr, (r.changed || []).join(', ')));

                var statusTd = document.createElement('td');
                var badge = document.createElement('span');
                badge.className = 'badge ' + (STATUS_CLASSES[r.status] || 'text-bg-secondary');
                badge.textContent = STATUS_LABELS[r.status] || r.status;
                statusTd.appendChild(badge);
                if (r.message) {
                    var msg = document.createElement('div');
                    msg.className = 'small text-muted mt-1';
                    msg.textContent = r.message;
                    statusTd.appendChild(msg);
                }
                tr.appendChild(statusTd);
                tbody.appendChild(tr);
            });
        }

        // matchesFilterRow повторяет серверный serverlinks.ReportFilter.Match:
        // статус + подстрока без учёта регистра по Label/серверу/CMDB ID/
        // изменённым полям/причине.
        function matchesFilterRow(r) {
            var st = statusSelect.value;
            if (st && st !== 'all' && r.status !== st) return false;
            var q = queryInput.value.trim().toLowerCase();
            if (!q) return true;
            var hay = [r.label, r.server_name, r.cmdb_id, r.match_field,
                (r.changed || []).join(', '), r.message]
                .filter(Boolean).join(' ').toLowerCase();
            return hay.indexOf(q) !== -1;
        }

        // exportURL собирает ссылку на выгрузку с текущими фильтрами.
        function exportURL() {
            return '/admin/importserversystems/export?job=' + encodeURIComponent(jobId) +
                '&status=' + encodeURIComponent(statusSelect.value || 'all') +
                '&q=' + encodeURIComponent(queryInput.value.trim());
        }

        // applyFilter перерисовывает таблицу по фильтрам и обновляет ссылку
        // выгрузки. Выгрузка на сервере идёт по ВСЕМ строкам задания, поэтому
        // в неё попадают и те, что не поместились в снимок страницы.
        function applyFilter() {
            var rows = allRows.filter(matchesFilterRow);
            renderRows(rows);
            exportLink.href = exportURL();
            exportLink.title = 'Выгрузить в XLSX: ' + rows.length + ' стр. (все строки отчёта, а не только на экране)';
            var info = 'на экране ' + rows.length + ' из ' + allRows.length + ' загруженных';
            if (reportTruncated) info += '; выгрузка содержит все подходящие строки отчёта';
            filterInfo.textContent = info;
            note.textContent = reportTruncated
                ? 'На странице показаны не все строки (сначала пропущенные), выгрузка в XLSX содержит все строки, подходящие под фильтр.'
                : '';
        }

        function renderSummary(data) {
            var parts = [];
            parts.push('обработано <b>' + data.processed + '</b> из <b>' + data.file_rows + '</b>');
            if (data.apply) {
                parts.push('обновлено <b>' + data.updated + '</b>');
            } else {
                parts.push('будет обновлено <b>' + data.preview + '</b>');
            }
            parts.push('без изменений <b>' + data.unchanged + '</b>');
            parts.push('пропущено <b>' + data.skipped + '</b>');
            return parts.join(', ');
        }

        function renderJiraWarning(data) {
            if (data.catalog_empty) {
                catalogWarning.classList.remove('d-none');
            } else {
                catalogWarning.classList.add('d-none');
            }
            if (data.jira_off) {
                jiraWarning.classList.remove('d-none');
                jiraWarning.textContent = 'Jira недоступна (' + (data.jira_off_text || 'нет ответа') +
                    '): атрибуты ИТ-систем больше не запрашиваются. Переносятся код ИТ-системы, ' +
                    'критичность, мониторинг и резервное копирование; владельцы/тип/лицензирование не обновляются.';
            } else {
                jiraWarning.classList.add('d-none');
            }
        }

        function renderDone(data) {
            bar.classList.remove('progress-bar-animated');
            if (data.err) {
                bar.classList.remove('bg-primary');
                bar.classList.add('bg-danger');
                stats.innerHTML = '<span class="text-danger">Импорт завершился с ошибкой: ' + escapeHtml(data.err) + '</span>';
                return;
            }
            bar.classList.remove('bg-primary');
            bar.classList.add('bg-success');
            stats.innerHTML = renderSummary(data) +
                (data.apply ? '. Изменения сохранены в БД.' : '. Режим проверки: в БД ничего не записано.') +
                ' <a href="/admin/serverspreventlog">История изменений карточек</a>';
            allRows = data.rows || [];
            reportTruncated = !!data.truncated;
            report.classList.remove('d-none');
            applyFilter();
        }

        function renderRunning(data) {
            var line;
            if (data.attrs_total > 0 && data.processed === 0) {
                // фаза предзагрузки атрибутов ИТ-систем из Jira
                line = 'Загрузка атрибутов ИТ-систем (Jira): <b>' + data.attrs_done +
                    '</b> из <b>' + data.attrs_total + '</b>';
            } else {
                line = renderSummary(data);
                if (data.current_label) {
                    line += '. Сейчас: стр. ' + data.current_row + ' — ' + escapeHtml(data.current_label);
                }
            }
            stats.innerHTML = line;
        }

        function poll() {
            // cache: 'no-store' + метка времени: прогресс не должен отдаваться
            // из кэша браузера (иначе страница «замирает» на одном снимке).
            fetch('/admin/importserversystems/status?job=' + encodeURIComponent(jobId) + '&t=' + Date.now(),
                { credentials: 'same-origin', cache: 'no-store' })
                .then(function (r) { return r.json(); })
                .then(function (data) {
                    if (data.error) {
                        stats.textContent = data.error;
                        return;
                    }
                    // percent приходит с дробной частью: 45 из 6475 - это 0.7%,
                    // при целом проценте полоса всё время показывала "0%" и
                    // выглядела замершей.
                    var pct = Number(data.percent || 0);
                    var pctText = (pct > 0 && pct < 1) ? '<1%' : pct.toFixed(pct >= 10 ? 0 : 1) + '%';
                    bar.style.width = (pct > 0 ? Math.max(pct, 0.5) : 0) + '%';
                    bar.setAttribute('aria-valuenow', pct.toFixed(1));
                    bar.textContent = pctText;
                    renderJiraWarning(data);

                    if (data.done) {
                        renderDone(data);
                        if (timer) { clearInterval(timer); timer = null; }
                    } else {
                        renderRunning(data);
                    }
                })
                .catch(function () {
                    // Сеть/сервер временно недоступны - следующий тик попробует снова.
                });
        }

        // Фильтры отчёта: перерисовка таблицы и обновление ссылки выгрузки.
        statusSelect.addEventListener('change', applyFilter);
        queryInput.addEventListener('input', applyFilter);

        poll();
        timer = setInterval(poll, 1000);
    })();
</script>
{{end}}
