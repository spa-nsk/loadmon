<div class="hero-text mb-3 d-flex flex-wrap justify-content-between align-items-start gap-2">
    <div>
        <h2>Управление базой знаний</h2>
        <div class="text-muted small">Статьи базы знаний и очередь запросов на дополнение.</div>
    </div>
    <div class="d-flex gap-2">
        <a class="btn btn-sm btn-outline-secondary rounded-pill px-3" href="/help" target="_blank" rel="noopener">Открыть центр справки</a>
        <a class="btn btn-sm btn-primary rounded-pill px-3" href="/admin/help/article/new">Новая статья</a>
    </div>
</div>
{{if .flash.error}}<div class="alert alert-danger">{{.flash.error}}</div>{{end}}
{{if .flash.notice}}<div class="alert alert-success">{{.flash.notice}}</div>{{end}}
<ul class="nav nav-tabs mb-3">
    <li class="nav-item"><a class="nav-link {{if eq .HelpAdminTab "articles"}}active{{end}}" href="/admin/help?tab=articles">Статьи</a></li>
    <li class="nav-item"><a class="nav-link {{if eq .HelpAdminTab "requests"}}active{{end}}" href="/admin/help?tab=requests">Запросы</a></li>
</ul>
<form method="get" action="/admin/help" class="mb-3">
    <input type="hidden" name="tab" value="{{.HelpAdminTab}}">
    <div class="input-group">
        <input type="search" name="q" value="{{.HelpQuery}}" class="form-control" placeholder="Поиск по статьям/запросам">
        <button class="btn btn-outline-primary" type="submit">Найти</button>
        {{if .HelpQuery}}<a class="btn btn-outline-secondary" href="/admin/help?tab={{.HelpAdminTab}}">Сбросить</a>{{end}}
    </div>
</form>

{{if eq .HelpAdminTab "articles"}}
<div class="table-responsive">
    <table class="table table-sm table-hover align-middle">
        <thead><tr><th>№</th><th>Заголовок</th><th>Статус</th><th>Теги</th><th>Обновлена</th><th></th></tr></thead>
        <tbody>
        {{range .AdminArticles}}
        <tr>
            <td>{{.Id}}</td>
            <td><a href="/admin/help/article/{{.Id}}">{{.Title}}</a><div class="small text-muted">{{.Summary}}</div></td>
            <td><span class="badge {{.StatusClass}}">{{.StatusLabel}}</span></td>
            <td class="small">{{.Tags}}</td>
            <td class="small">{{.UpdatedAt.Format "02.01.2006 15:04"}}</td>
            <td><a class="btn btn-sm btn-outline-secondary" href="/admin/help/article/{{.Id}}">Редактировать</a></td>
        </tr>
        {{else}}
        <tr><td colspan="6" class="text-muted">Статей пока нет.</td></tr>
        {{end}}
        </tbody>
    </table>
</div>
{{end}}

{{if eq .HelpAdminTab "requests"}}
<form method="get" action="/admin/help" class="row g-2 mb-3">
    <input type="hidden" name="tab" value="requests">
    <div class="col-auto">
        <select name="status" class="form-select form-select-sm">
            {{range .RequestStatuses}}<option value="{{.Value}}" {{if eq .Value $.RequestStatusFilter}}selected{{end}}>{{.Label}}</option>{{end}}
        </select>
    </div>
    <div class="col-auto"><input type="search" name="q" value="{{.HelpQuery}}" class="form-control form-control-sm" placeholder="Поиск по запросам"></div>
    <div class="col-auto"><button class="btn btn-sm btn-outline-primary" type="submit">Применить</button></div>
</form>
<div class="table-responsive">
    <table class="table table-sm table-hover align-middle">
        <thead><tr><th>№</th><th>Тема</th><th>Автор</th><th>Статус</th><th>Страница</th><th>Создан</th><th></th></tr></thead>
        <tbody>
        {{range .AdminRequests}}
        <tr>
            <td>{{.Id}}</td>
            <td><a href="/admin/help/request/{{.Id}}">{{.Title}}</a><div class="small text-muted">{{.Goal}}</div></td>
            <td class="small">{{.UserName}}</td>
            <td><span class="badge {{.StatusClass}}">{{.StatusLabel}}</span></td>
            <td class="small text-muted">{{.Route}}</td>
            <td class="small">{{.CreatedAt.Format "02.01.2006 15:04"}}</td>
            <td><a class="btn btn-sm btn-outline-secondary" href="/admin/help/request/{{.Id}}">Открыть</a></td>
        </tr>
        {{else}}
        <tr><td colspan="7" class="text-muted">Запросов нет.</td></tr>
        {{end}}
        </tbody>
    </table>
</div>
{{end}}
