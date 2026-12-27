<div class="hero-text mb-3 d-flex flex-wrap justify-content-between align-items-start gap-2">
    <div>
        <h2>{{if .IsNew}}Новая группа ИТ систем{{else}}Группа ИТ систем{{end}}</h2>
        <div class="text-muted">Справочник «Группы ИТ систем»</div>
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

<form method="POST" action="/sprsrv/itsystemgroupedit{{if not .IsNew}}?key={{urlquery .OriginalKey}}{{end}}" class="mb-3">
    <input type="hidden" name="OriginalKey" value="{{.OriginalKey}}">
    <div class="row g-3">
        <div class="col-md-4">
            <label for="ITSystemGroupKey" class="form-label">Ключ группы</label>
            <input id="ITSystemGroupKey" name="ITSystemGroupKey" class="form-control" type="text"
                value="{{.Group.ITSystemGroupKey}}" {{if not .IsNew}}readonly{{end}}
                placeholder="Например: INFRA" title="Короткий код группы; после создания не изменяется" autocomplete="off">
            <div class="form-text">Ключ используется в связях серверов и после создания не изменяется.</div>
        </div>
        <div class="col-md-8">
            <label for="GroupName" class="form-label">Наименование группы</label>
            <input id="GroupName" name="GroupName" class="form-control" type="text" value="{{.Group.GroupName}}"
                placeholder="Например: Инфраструктурные ИТ системы" autocomplete="off">
        </div>
    </div>
    <div class="d-flex gap-2 mt-3">
        {{if .CanEdit}}
        <input type="submit" class="btn btn-primary rounded-pill px-4" value="Сохранить">
        {{end}}
        <a href="/sprsrv/itsystemgroupslist" class="btn btn-outline-secondary rounded-pill px-4">Отмена</a>
    </div>
</form>

{{if and .CanEdit (not .IsNew)}}
<form method="POST" action="/sprsrv/itsystemgroupdelete" onsubmit="return confirm('Удалить группу ИТ систем? Удаление невозможно, если на неё ссылаются связанные ИТ системы серверов.');">
    <input type="hidden" name="ITSystemGroupKey" value="{{.Group.ITSystemGroupKey}}">
    <button type="submit" class="btn btn-outline-danger rounded-pill px-4">Удалить группу</button>
</form>
{{end}}
