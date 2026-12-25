<style>
    .help-tabs .nav-link { border-radius: .5rem .5rem 0 0; }
    .help-doc-list .list-group-item.active { background: var(--bs-primary); border-color: var(--bs-primary); }
    .help-card { border: 1px solid var(--bs-border-color); border-radius: .6rem; padding: .75rem; background: var(--bs-tertiary-bg); height: 100%; }
    .help-doc-content table { font-size: .84rem; }
    .help-doc-content h2 { margin-top: .9rem; }
    .help-doc-content h3 { margin-top: .8rem; font-size: .98rem; }
    .help-doc-content ul, .help-doc-content ol { margin-bottom: .75rem; }
    .help-tag { margin-right: .25rem; margin-bottom: .25rem; }
</style>

<div class="hero-text mb-3 d-flex flex-wrap justify-content-between align-items-start gap-2">
    <div>
        <h2>Центр справки</h2>
        <div class="text-muted small">Справка по интерфейсу, база знаний и запросы на дополнение.</div>
    </div>
    <div class="d-flex gap-2">
        <a class="btn btn-sm btn-primary rounded-pill px-3" href="/help/request?route={{.CurrentRoute}}">Предложить дополнение</a>
        {{if eq .Privilage 3}}<a class="btn btn-sm btn-outline-secondary rounded-pill px-3" href="/admin/help">Управление базой знаний</a>{{end}}
    </div>
</div>

{{if .flash.error}}<div class="alert alert-danger">{{.flash.error}}</div>{{end}}
{{if .flash.notice}}<div class="alert alert-success">{{.flash.notice}}</div>{{end}}

<form method="get" action="/help" class="mb-3">
    <input type="hidden" name="tab" value="{{.HelpTab}}">
    <div class="input-group">
        <input type="search" name="q" value="{{.HelpQuery}}" class="form-control" placeholder="Поиск по справке и базе знаний: поле, кнопка, желаемый результат…">
        <button class="btn btn-outline-primary" type="submit">Найти</button>
        {{if .HelpQuery}}<a class="btn btn-outline-secondary" href="/help?tab={{.HelpTab}}">Сбросить</a>{{end}}
    </div>
</form>

<ul class="nav nav-tabs help-tabs mb-3" role="tablist">
    <li class="nav-item"><a class="nav-link {{if eq .HelpTab "ui"}}active{{end}}" href="/help?tab=ui">Интерфейс и карточки</a></li>
    <li class="nav-item"><a class="nav-link {{if eq .HelpTab "kb"}}active{{end}}" href="/help?tab=kb">База знаний</a></li>
    <li class="nav-item"><a class="nav-link {{if eq .HelpTab "requests"}}active{{end}}" href="/help?tab=requests">Мои запросы</a></li>
</ul>

{{if eq .HelpTab "ui"}}
<div class="row g-3">
    <div class="col-12 col-lg-4">
        <div class="list-group help-doc-list">
            {{range .HelpDocs}}
            <a href="/help?tab=ui&slug={{.Slug}}" class="list-group-item list-group-item-action {{if $.HelpDoc}}{{if eq $.HelpDoc.Slug .Slug}}active{{end}}{{end}}">
                <div class="fw-semibold">{{.Title}}</div>
                <div class="small {{if $.HelpDoc}}{{if eq $.HelpDoc.Slug .Slug}}text-white-50{{else}}text-muted{{end}}{{else}}text-muted{{end}}">{{.Summary}}</div>
            </a>
            {{else}}
            <div class="alert alert-secondary mb-0">По запросу ничего не найдено.</div>
            {{end}}
        </div>
    </div>
    <div class="col-12 col-lg-8">
        {{if .HelpDocMissing}}
        <div class="alert alert-info">
            Для этой страницы пока нет отдельной встроенной справки.
            <a href="/help/request?route={{.CurrentRoute}}">Предложите дополнение</a> — мы добавим описание.
        </div>
        {{else if .HelpDoc}}
        <div class="help-doc-content">
            <div class="mb-2 text-muted small">
                <a href="/help?tab=ui">Справка по интерфейсу</a> / {{.HelpDoc.Title}}
                {{if .HelpDoc.Updated}}<span class="ms-2">обновлено {{.HelpDoc.Updated}}</span>{{end}}
            </div>
            <h2>{{.HelpDoc.Title}}</h2>
            {{if .HelpDoc.Summary}}<p class="text-muted">{{.HelpDoc.Summary}}</p>{{end}}
            {{.HelpDoc.HTML}}
            <div class="mt-4 d-flex flex-wrap gap-2">
                <a class="btn btn-sm btn-outline-primary rounded-pill px-3" href="/help/request?route={{.CurrentRoute}}&page_title={{.HelpDoc.Title}}">Предложить дополнение</a>
                <a class="btn btn-sm btn-outline-secondary rounded-pill px-3" href="/help?tab=kb">Перейти в базу знаний</a>
            </div>
        </div>
        {{else}}
        <div class="alert alert-secondary">Выберите статью слева.</div>
        {{end}}
    </div>
</div>
{{end}}

{{if eq .HelpTab "kb"}}
<div class="d-flex justify-content-between align-items-center mb-2">
    <div class="text-muted small">Сценарии «желаемый результат → как достичь через интерфейс».</div>
    <a class="btn btn-sm btn-outline-secondary rounded-pill px-3" href="/help/request?route={{.CurrentRoute}}">Предложить тему</a>
</div>
<div class="row g-3">
    {{range .KBArticles}}
    <div class="col-12 col-md-6">
        <div class="help-card d-flex flex-column">
            <h5 class="mb-1"><a href="/help/article/{{.Slug}}">{{.Title}}</a></h5>
            {{if .Summary}}<div class="text-muted small mb-2">{{.Summary}}</div>{{end}}
            {{if .Goal}}<div class="small mb-2"><span class="text-muted">Желаемый результат:</span> {{.Goal}}</div>{{end}}
            <div class="mt-auto">
                {{range .TagList}}<span class="badge text-bg-secondary help-tag">{{.}}</span>{{end}}
                <span class="text-muted small ms-2">обновлено {{.UpdatedAt.Format "02.01.2006"}}</span>
            </div>
        </div>
    </div>
    {{else}}
    <div class="col-12"><div class="alert alert-secondary">Опубликованных статей базы знаний пока нет.</div></div>
    {{end}}
</div>
{{end}}

{{if eq .HelpTab "requests"}}
<div class="d-flex justify-content-between align-items-center mb-2">
    <div class="text-muted small">Здесь видны только ваши запросы.</div>
    <a class="btn btn-sm btn-primary rounded-pill px-3" href="/help/request?route={{.CurrentRoute}}">Создать запрос</a>
</div>
<div class="table-responsive">
    <table class="table table-sm table-hover align-middle">
        <thead><tr><th>№</th><th>Тема</th><th>Статус</th><th>Страница</th><th>Создан</th><th></th></tr></thead>
        <tbody>
        {{range .MyRequests}}
        <tr>
            <td>{{.Id}}</td>
            <td><a href="/help/request/{{.Id}}">{{.Title}}</a></td>
            <td><span class="badge {{.StatusClass}}">{{.StatusLabel}}</span></td>
            <td class="small text-muted">{{.Route}}</td>
            <td class="small">{{.CreatedAt.Format "02.01.2006 15:04"}}</td>
            <td><a class="btn btn-sm btn-outline-secondary" href="/help/request/{{.Id}}">Открыть</a></td>
        </tr>
        {{else}}
        <tr><td colspan="6" class="text-muted">Запросов пока нет.</td></tr>
        {{end}}
        </tbody>
    </table>
</div>
{{end}}
