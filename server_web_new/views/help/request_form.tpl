<div class="mb-3"><a href="/help" class="small">← В центр справки</a></div>
<h2>Предложить дополнение в базу знаний</h2>
<div class="text-muted small mb-3">Опишите, какой результат вы хотели получить и чего не хватило в интерфейсе или справке.</div>
{{if .flash.error}}<div class="alert alert-danger">{{.flash.error}}</div>{{end}}

<form method="post" action="/help/request" enctype="multipart/form-data" class="row g-3">
    <input type="hidden" name="route" value="{{.FormRoute}}">
    <input type="hidden" name="page_title" value="{{.FormPageTitle}}">
    <div class="col-12">
        <label class="form-label" for="request-title">Тема запроса</label>
        <input id="request-title" name="title" class="form-control" value="{{if .FormTitle}}{{.FormTitle}}{{else}}{{.FormPageTitle}}{{end}}" placeholder="Например: Найти ВМ по тегу">
    </div>
    <div class="col-12">
        <label class="form-label" for="request-goal">Желаемый результат <span class="text-danger">*</span></label>
        <textarea id="request-goal" name="goal" class="form-control" rows="3" required placeholder="Что вы хотите получить?">{{.FormGoal}}</textarea>
    </div>
    <div class="col-12">
        <label class="form-label" for="request-details">Что сейчас непонятно или чего не хватает</label>
        <textarea id="request-details" name="details" class="form-control" rows="3" placeholder="Опишите текущую проблему или отсутствующую информацию">{{.FormDetails}}</textarea>
    </div>
    <div class="col-12">
        <label class="form-label" for="request-steps">Ваши действия в интерфейсе</label>
        <textarea id="request-steps" name="steps" class="form-control" rows="3" placeholder="Меню → раздел → кнопка → что произошло">{{.FormSteps}}</textarea>
    </div>
    <div class="col-12">
        <label class="form-label" for="request-files">Скриншоты или файлы</label>
        <input id="request-files" type="file" name="Attachments" class="form-control" multiple accept=".png,.jpg,.jpeg,.gif,.webp,.pdf">
        <div class="form-text">Можно приложить несколько изображений или PDF (до 10 МБ каждый).</div>
    </div>
    <div class="col-12">
        <button class="btn btn-primary rounded-pill px-4" type="submit">Отправить запрос</button>
        <a class="btn btn-outline-secondary rounded-pill px-3" href="/help">Отмена</a>
    </div>
</form>
