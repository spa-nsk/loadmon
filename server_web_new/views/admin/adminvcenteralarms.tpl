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

<form method="GET" class="card card-body mb-3">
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
        <div class="col-6 col-md-3">
            <label class="form-label small mb-1" for="vcenter">vCenter</label>
            <input class="form-control form-control-sm" id="vcenter" name="vcenter" value="{{.CurVcenter}}" placeholder="например, vc-01">
        </div>
        <div class="col-6 col-md-3">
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
</form>

<div class="d-flex align-items-center justify-content-between mb-2">
    <div class="text-muted small">Показано {{.PageFrom}}–{{.PageTo}} из {{.TotalRecords}}</div>
    <div class="small">
        {{if .PrevPage}}<a href="?{{.BaseQuery}}&page={{.PrevPage}}">← назад</a>{{end}}
        стр. {{.Page}} / {{.TotalPages}}
        {{if .NextPage}}<a href="?{{.BaseQuery}}&page={{.NextPage}}">вперёд →</a>{{end}}
    </div>
</div>

<div class="table-responsive">
<table class="table table-bordered table-striped table-hover align-middle spr-classic-table">
    <thead>
        <tr>
            <th>Статус</th>
            <th>vCenter</th>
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
            <td>{{.EntityType}}<br><small>{{.EntityName}}</small></td>
            <td>{{.AlarmName}}</td>
            <td><small>{{.AlarmDescription}}</small></td>
            <td>{{if .TriggeredAt.IsZero}}—{{else}}{{.TriggeredAt.Format "2006-01-02 15:04:05"}}{{end}}</td>
            <td>{{if .Acknowledged}}да{{else}}нет{{end}}{{if .AcknowledgedBy}}<br><small>{{.AcknowledgedBy}}</small>{{end}}</td>
            <td>{{if .Active}}<span class="badge text-bg-success">да</span>{{else}}<span class="badge text-bg-secondary">снят</span>{{end}}</td>
            <td>{{if .LastSeen.IsZero}}—{{else}}{{.LastSeen.Format "2006-01-02 15:04:05"}}{{end}}</td>
        </tr>
        {{else}}
        <tr><td colspan="9" class="text-center text-muted py-4">Алармов по выбранным условиям нет</td></tr>
        {{end}}
    </tbody>
</table>
</div>
