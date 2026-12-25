<div class="mb-3"><a href="/admin/help?tab=requests" class="small">← К запросам</a></div>
{{if .flash.error}}<div class="alert alert-danger">{{.flash.error}}</div>{{end}}
{{if .flash.notice}}<div class="alert alert-success">{{.flash.notice}}</div>{{end}}
<div class="d-flex flex-wrap justify-content-between align-items-start gap-2 mb-2">
    <h2 class="mb-0">Запрос №{{.Request.Id}}: {{.Request.Title}}</h2>
    <span class="badge {{.Request.StatusClass}}">{{.Request.StatusLabel}}</span>
</div>
<div class="text-muted small mb-3">Автор: {{.Request.UserName}} · создан {{.Request.CreatedAt.Format "02.01.2006 15:04"}}{{if .Request.Route}} · страница <code>{{.Request.Route}}</code>{{end}}</div>

<h5>Желаемый результат</h5>
<div class="border rounded p-3 mb-3">{{.Request.Goal}}</div>
{{if .Request.Details}}<h5>Что непонятно / чего не хватает</h5><div class="border rounded p-3 mb-3">{{.Request.Details}}</div>{{end}}
{{if .Request.Steps}}<h5>Действия в интерфейсе</h5><div class="border rounded p-3 mb-3">{{.Request.Steps}}</div>{{end}}
{{if .Request.ArticleId}}<div class="alert alert-info">Связанная статья: <a href="/admin/help/article/{{.Request.ArticleId}}">открыть</a></div>{{end}}

<div class="row g-3 my-2">
    <div class="col-12 col-md-6">
        <form method="post" action="/admin/help/request/{{.Request.Id}}" class="d-flex align-items-end gap-2">
            <input type="hidden" name="action" value="status">
            <div class="flex-grow-1">
                <label class="form-label" for="admin-status">Статус запроса</label>
                <select id="admin-status" name="status" class="form-select">
                    {{range .RequestStatuses}}<option value="{{.Value}}" {{if eq .Value $.Request.Status}}selected{{end}}>{{.Label}}</option>{{end}}
                </select>
            </div>
            <button class="btn btn-primary rounded-pill px-3" type="submit">Сохранить</button>
        </form>
    </div>
    <div class="col-12 col-md-6">
        <form method="post" action="/admin/help/request/{{.Request.Id}}">
            <input type="hidden" name="action" value="create_article">
            <label class="form-label d-block">Создать статью из запроса</label>
            <button class="btn btn-outline-primary rounded-pill px-3" type="submit">Создать черновик</button>
        </form>
    </div>
</div>

<h5 class="mt-4">Переписка</h5>
{{range .Request.Comments}}
<div class="border rounded p-2 mb-2">
    <div class="small text-muted">{{.Author}}{{if .IsAdmin}} · администратор{{end}} · {{.CreatedAt.Format "02.01.2006 15:04"}}</div>
    <div>{{.Body}}</div>
</div>
{{else}}
<div class="text-muted small">Комментариев пока нет.</div>
{{end}}

<h5 class="mt-4">Комментарий администратора</h5>
<form method="post" action="/admin/help/request/{{.Request.Id}}" enctype="multipart/form-data" class="row g-2">
    <input type="hidden" name="action" value="comment">
    <div class="col-12"><textarea name="comment" class="form-control" rows="3" placeholder="Ответ пользователю или заметка"></textarea></div>
    <div class="col-12">
        <input type="file" name="Attachments" class="form-control" multiple accept=".png,.jpg,.jpeg,.gif,.webp,.pdf">
    </div>
    <div class="col-12"><button class="btn btn-primary rounded-pill px-3" type="submit">Добавить комментарий</button></div>
</form>

{{if .Request.Attachments}}
<h5 class="mt-4">Вложения запроса</h5>
<ul>
    {{range .Request.Attachments}}<li><a href="/help/attachment/{{.Id}}" target="_blank" rel="noopener">{{.OriginalName}}</a></li>{{end}}
</ul>
{{end}}
