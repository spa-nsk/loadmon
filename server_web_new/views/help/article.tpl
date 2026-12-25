<style>
    .help-article-content table { font-size: .84rem; }
    .help-article-content h2 { margin-top: .95rem; }
    .help-article-content h3 { margin-top: .8rem; font-size: .98rem; }
    .help-article-content ul, .help-article-content ol { margin-bottom: .8rem; }
</style>

<div class="mb-3">
    <a href="/help?tab=kb" class="small">← К базе знаний</a>
</div>
{{if .flash.error}}<div class="alert alert-danger">{{.flash.error}}</div>{{end}}
{{if .flash.notice}}<div class="alert alert-success">{{.flash.notice}}</div>{{end}}

<h2>{{.Article.Title}}</h2>
<div class="text-muted small mb-2">Статья базы знаний · обновлено {{.Article.UpdatedAt.Format "02.01.2006 15:04"}}</div>
{{if .Article.Summary}}<p class="text-muted">{{.Article.Summary}}</p>{{end}}
<div class="mb-3">
    {{range .Article.TagList}}<span class="badge text-bg-secondary me-1">{{.}}</span>{{end}}
</div>

<div class="help-article-content">
    <h3>Желаемый результат</h3>
    {{.Article.GoalHTML}}
    <h3>Как достичь через интерфейс</h3>
    {{.Article.StepsHTML}}
    {{if .Article.Result}}<h3>Как проверить результат</h3>{{.Article.ResultHTML}}{{end}}
    {{if .Article.Notes}}<h3>Ограничения и нюансы</h3>{{.Article.NotesHTML}}{{end}}
</div>

{{if .Article.Attachments}}
<div class="mt-3">
    <h5>Вложения</h5>
    <ul>
        {{range .Article.Attachments}}
        <li><a href="/help/attachment/{{.Id}}" target="_blank" rel="noopener">{{.OriginalName}}</a></li>
        {{end}}
    </ul>
</div>
{{end}}

<div class="mt-4 d-flex flex-wrap gap-2">
    <a class="btn btn-sm btn-outline-primary rounded-pill px-3" href="/help/request?route={{.CurrentRoute}}&page_title={{.Article.Title}}">Предложить дополнение</a>
    <a class="btn btn-sm btn-outline-secondary rounded-pill px-3" href="/help?tab=kb">Все статьи</a>
</div>

<hr class="my-4">
<div id="feedback">
    <h5>Помогла ли статья?</h5>
    <div class="text-muted small mb-2">Полезно: {{.Article.Helpful}} · Не помогло: {{.Article.NotHelpful}}</div>
    <form method="post" action="/help/article/{{.Article.Slug}}/feedback" class="row g-2">
        <div class="col-12">
            <textarea name="comment" class="form-control" rows="2" placeholder="Что оказалось непонятным или чего не хватает? (необязательно)"></textarea>
        </div>
        <div class="col-12">
            <button class="btn btn-sm btn-outline-success" type="submit" name="helpful" value="1">Помогло</button>
            <button class="btn btn-sm btn-outline-danger" type="submit" name="helpful" value="0">Не помогло</button>
        </div>
    </form>
</div>
