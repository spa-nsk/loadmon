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
    <div id="importReport" class="mt-3 d-none">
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
        var report = document.getElementById('importReport');
        var tbody = document.getElementById('importReportBody');
        var note = document.getElementById('importReportNote');
        var timer = null;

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

        function cellText(tr, value) {
            var td = document.createElement('td');
            td.textContent = value == null ? '' : String(value);
            return td;
        }

        function renderRows(rows, truncated) {
            tbody.innerHTML = '';
            (rows || []).forEach(function (r) {
                var tr = document.createElement('tr');
                tr.appendChild(cellText(tr, r.row));
                tr.appendChild(cellText(tr, r.label));
                tr.appendChild(cellText(tr, r.cmdb_id));

                var serverTd = cellText(tr, r.server_name ? (r.server_name + (r.server_id ? ' (Id=' + r.server_id + ')' : '')) : '—');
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

            report.classList.remove('d-none');
            if (truncated) {
                note.textContent = 'Показаны не все строки: в таблицу выведено ' + (rows || []).length + ' из большего числа обработанных.';
            } else {
                note.textContent = '';
            }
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

        function renderDone(data) {
            bar.classList.remove('progress-bar-animated');
            if (data.err) {
                bar.classList.remove('bg-primary');
                bar.classList.add('bg-danger');
                stats.innerHTML = '<span class="text-danger">Импорт завершился с ошибкой: ' +
                    String(data.err).replace(/&/g, '&amp;').replace(/</g, '&lt;') + '</span>';
                return;
            }
            bar.classList.remove('bg-primary');
            bar.classList.add('bg-success');
            stats.innerHTML = renderSummary(data) +
                (data.apply ? '. Изменения сохранены в БД.' : '. Режим проверки: в БД ничего не записано.') +
                ' <a href="/admin/serverspreventlog">История изменений карточек</a>';
            renderRows(data.rows, data.truncated);
        }

        function renderRunning(data) {
            stats.innerHTML = renderSummary(data);
        }

        function poll() {
            fetch('/admin/importserversystems/status?job=' + encodeURIComponent(jobId), { credentials: 'same-origin' })
                .then(function (r) { return r.json(); })
                .then(function (data) {
                    if (data.error) {
                        stats.textContent = data.error;
                        return;
                    }
                    var pct = data.percent || 0;
                    bar.style.width = pct + '%';
                    bar.setAttribute('aria-valuenow', pct);
                    bar.textContent = pct + '%';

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

        poll();
        timer = setInterval(poll, 1000);
    })();
</script>
{{end}}
