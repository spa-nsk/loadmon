<div class="hero-text mb-3 d-flex flex-wrap justify-content-between align-items-start gap-2">
    <div>
        <h2>{{if .IsNew}}Новая группа ИТ систем{{else}}Группа ИТ систем{{end}}</h2>
        <div class="text-muted">Справочник «Группы ИТ систем»{{if not .IsNew}} &middot; Id: {{.Group.Id}}{{end}}</div>
    </div>
    <div class="d-flex gap-2">
        <a href="/sprsrv/itsystemgroupslist" class="btn btn-outline-secondary rounded-pill px-3">К списку групп</a>
    </div>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}

<form id="groupEditForm" method="POST" action="/sprsrv/itsystemgroupedit/{{.Group.Id}}" class="mb-0">
    <div class="row g-3">
        <div class="col-md-2">
            <label for="Id" class="form-label">Id</label>
            <input id="Id" class="form-control" type="text" value="{{if .IsNew}}—{{else}}{{.Group.Id}}{{end}}" readonly>
        </div>
        <div class="col-md-4">
            <label for="ITSystemGroupKey" class="form-label">Ключ группы</label>
            <input id="ITSystemGroupKey" name="ITSystemGroupKey" class="form-control" type="text"
                value="{{.Group.ITSystemGroupKey}}" placeholder="Например: INFRA" autocomplete="off">
            <div class="form-text">Уникальный код группы; при изменении ссылки в связанных ИТ системах обновляются автоматически.</div>
        </div>
        <div class="col-md-6">
            <label for="GroupName" class="form-label">Наименование группы</label>
            <input id="GroupName" name="GroupName" class="form-control" type="text" value="{{.Group.GroupName}}"
                placeholder="Например: Инфраструктурные ИТ системы" autocomplete="off">
        </div>
    </div>
</form>

{{if and .CanEdit (not .IsNew)}}
<form id="groupDeleteForm" method="POST" action="/sprsrv/itsystemgroupdelete/{{.Group.Id}}" onsubmit="return confirm('Удалить группу ИТ систем? Удаление невозможно, если на неё ссылаются связанные ИТ системы серверов.');"></form>
{{end}}

<div class="d-flex flex-nowrap align-items-center gap-2 mt-3">
    {{if .CanEdit}}
    <button type="submit" form="groupEditForm" class="btn btn-primary rounded-pill px-4">Сохранить</button>
    {{end}}
    <a href="/sprsrv/itsystemgroupslist" class="btn btn-outline-secondary rounded-pill px-4">Отмена</a>
    {{if and .CanEdit (not .IsNew)}}
    <button type="submit" form="groupDeleteForm" class="btn btn-outline-danger rounded-pill px-4">Удалить группу</button>
    {{end}}
</div>
