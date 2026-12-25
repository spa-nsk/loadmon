<div class="mb-3 d-flex justify-content-between">
    <a href="/admin/help?tab=articles" class="small">← К списку статей</a>
    {{if .ArticleEdit.Id}}<a href="/help/article/{{.ArticleEdit.Slug}}" target="_blank" rel="noopener" class="small">Открыть на сайте</a>{{end}}
</div>
<h2>{{if .ArticleEdit.Id}}Редактирование статьи{{else}}Новая статья{{end}}</h2>
{{if .flash.error}}<div class="alert alert-danger">{{.flash.error}}</div>{{end}}
{{if .flash.notice}}<div class="alert alert-success">{{.flash.notice}}</div>{{end}}
<form method="post" enctype="multipart/form-data" class="row g-3">
    <div class="col-12">
        <label class="form-label" for="help-title">Заголовок</label>
        <input id="help-title" name="Title" class="form-control" value="{{.ArticleEdit.Title}}" required>
    </div>
    <div class="col-12 col-md-6">
        <label class="form-label" for="help-slug">Slug</label>
        <input id="help-slug" name="Slug" class="form-control" value="{{.ArticleEdit.Slug}}" placeholder="Оставьте пустым для автогенерации">
    </div>
    <div class="col-12 col-md-6">
        <label class="form-label" for="help-status">Статус</label>
        <select id="help-status" name="Status" class="form-select">
            {{range .ArticleStatuses}}<option value="{{.Value}}" {{if eq .Value $.ArticleEdit.Status}}selected{{end}}>{{.Label}}</option>{{end}}
        </select>
    </div>
    <div class="col-12">
        <label class="form-label" for="help-summary">Краткое описание</label>
        <textarea id="help-summary" name="Summary" class="form-control" rows="2">{{.ArticleEdit.Summary}}</textarea>
    </div>
    <div class="col-12">
        <label class="form-label" for="help-goal">Желаемый результат</label>
        <textarea id="help-goal" name="Goal" class="form-control" rows="3" placeholder="Что пользователь хочет получить">{{.ArticleEdit.Goal}}</textarea>
    </div>
    <div class="col-12">
        <label class="form-label" for="help-steps">Как достичь через интерфейс (Markdown)</label>
        <textarea id="help-steps" name="Steps" class="form-control" rows="12">{{.ArticleEdit.Steps}}</textarea>
        <div class="form-text">Поддерживаются заголовки, списки, таблицы, ссылки, **жирный** и `код`. HTML не исполняется.</div>
    </div>
    <div class="col-12 col-md-6">
        <label class="form-label" for="help-result">Как проверить результат</label>
        <textarea id="help-result" name="Result" class="form-control" rows="4">{{.ArticleEdit.Result}}</textarea>
    </div>
    <div class="col-12 col-md-6">
        <label class="form-label" for="help-notes">Ограничения и нюансы</label>
        <textarea id="help-notes" name="Notes" class="form-control" rows="4">{{.ArticleEdit.Notes}}</textarea>
    </div>
    <div class="col-12">
        <label class="form-label" for="help-tags">Теги (через запятую)</label>
        <input id="help-tags" name="Tags" class="form-control" value="{{.ArticleEdit.Tags}}" placeholder="ВМ, утилизация, отчёт">
    </div>
    <div class="col-12">
        <label class="form-label" for="help-files">Вложения</label>
        <input id="help-files" type="file" name="Attachments" class="form-control" multiple accept=".png,.jpg,.jpeg,.gif,.webp,.pdf">
        <div class="form-text">Изображения или PDF до 10 МБ. Вложения сохраняются после сохранения статьи.</div>
    </div>
    <div class="col-12">
        <button class="btn btn-primary rounded-pill px-4" type="submit">Сохранить</button>
        <a class="btn btn-outline-secondary rounded-pill px-3" href="/admin/help?tab=articles">Отмена</a>
    </div>
</form>

{{if .ArticleAttachments}}
<h5 class="mt-4">Загруженные вложения</h5>
<ul>
    {{range .ArticleAttachments}}
    <li class="mb-1">
        <a href="/help/attachment/{{.Id}}" target="_blank" rel="noopener">{{.OriginalName}}</a>
        <form method="post" action="/admin/help/attachment/{{.Id}}/delete" class="d-inline">
            <input type="hidden" name="return" value="/admin/help/article/{{$.ArticleEdit.Id}}">
            <button class="btn btn-sm btn-outline-danger py-0" type="submit" onclick="return confirm('Удалить вложение?')">удалить</button>
        </form>
    </li>
    {{end}}
</ul>
{{end}}
