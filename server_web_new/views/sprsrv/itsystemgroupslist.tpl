<div class="hero-text mb-3 d-flex flex-wrap justify-content-between align-items-start gap-2">
    <div>
        <h2>Группы ИТ систем</h2>
        <div class="text-muted">Записей: {{.GroupCount}}</div>
    </div>
    <div class="d-flex gap-2">
        {{if .CanEdit}}
        <a href="/sprsrv/itsystemgroupedit" class="btn btn-success rounded-pill px-3">Добавить</a>
        {{end}}
    </div>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}

<table class="table table-bordered table-striped table-hover align-middle spr-classic-table">
    <thead>
        <tr>
            <th>Ключ группы</th>
            <th>Наименование группы</th>
            <th class="text-end">Действия</th>
        </tr>
    </thead>
    <tbody>
        {{range $g := .Groups}}
        <tr>
            <td><a href="/sprsrv/itsystemgroupedit?key={{urlquery $g.ITSystemGroupKey}}">{{$g.ITSystemGroupKey}}</a></td>
            <td>{{$g.GroupName}}</td>
            <td class="text-end">
                <a href="/sprsrv/itsystemgroupedit?key={{urlquery $g.ITSystemGroupKey}}" class="btn btn-outline-primary btn-sm rounded-pill px-3">Редактировать</a>
            </td>
        </tr>
        {{else}}
        <tr>
            <td colspan="3" class="text-center text-muted py-4">Группы ИТ систем ещё не заведены. Добавьте группу, чтобы выбирать её в блоке «Связанные ИТ системы» карточки сервера.</td>
        </tr>
        {{end}}
    </tbody>
</table>
