<div class="mb-3 d-flex justify-content-between">
    <a href="/help?tab=requests" class="small">← Мои запросы</a>
    {{if eq .Privilage 3}}<a href="/admin/help/request/{{.Request.Id}}" class="small">Открыть в админке</a>{{end}}
</div>
{{if .flash.error}}<div class="alert alert-danger">{{.flash.error}}</div>{{end}}
{{if .flash.notice}}<div class="alert alert-success">{{.flash.notice}}</div>{{end}}
<div class="d-flex flex-wrap justify-content-between align-items-start gap-2 mb-2">
    <h2 class="mb-0">{{.Request.Title}}</h2>
    <span class="badge {{.Request.StatusClass}}">{{.Request.StatusLabel}}</span>
</div>
<div class="text-muted small mb-3">
    Запрос №{{.Request.Id}} · {{.Request.UserName}} · создан {{.Request.CreatedAt.Format "02.01.2006 15:04"}}
    {{if .Request.Route}}· страница: <code>{{.Request.Route}}</code>{{end}}
</div>

<h5>Желаемый результат</h5>
<div class="border rounded p-3 mb-3">{{.Request.Goal}}</div>
{{if .Request.Details}}<h5>Что непонятно / чего не хватает</h5><div class="border rounded p-3 mb-3">{{.Request.Details}}</div>{{end}}
{{if .Request.Steps}}<h5>Действия в интерфейсе</h5><div class="border rounded p-3 mb-3">{{.Request.Steps}}</div>{{end}}
{{if .Request.Attachments}}
<h5>Вложения</h5>
<ul>
    {{range .Request.Attachments}}<li><a href="/help/attachment/{{.Id}}" target="_blank" rel="noopener">{{.OriginalName}}</a></li>{{end}}
</ul>
{{end}}

<h5 class="mt-4">Переписка</h5>
{{range .Request.Comments}}
<div class="border rounded p-2 mb-2">
    <div class="small text-muted">{{.Author}}{{if .IsAdmin}} · администратор{{end}} · {{.CreatedAt.Format "02.01.2006 15:04"}}</div>
    <div>{{.Body}}</div>
</div>
{{else}}
<div class="text-muted small">Комментариев пока нет.</div>
{{end}}

<form method="post" action="/help/request/{{.Request.Id}}" enctype="multipart/form-data" class="mt-3">
    <label class="form-label" for="request-comment">Добавить комментарий</label>
    <textarea id="request-comment" name="comment" class="form-control mb-2" rows="2" placeholder="Уточнение или дополнительная информация"></textarea>
    <div class="mb-2">
        <label class="form-label small" for="request-files">Приложить файл</label>
        <input id="request-files" type="file" name="Attachments" class="form-control" multiple accept=".png,.jpg,.jpeg,.gif,.webp,.pdf">
    </div>
    <button class="btn btn-primary rounded-pill px-3" type="submit">Отправить</button>
</form>
