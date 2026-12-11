<div class="hero-text mb-3 d-flex flex-wrap justify-content-between align-items-start gap-2">
    <div>
        {{if .EditMode}}<h2>Редактирование тома СХД</h2>{{else}}<h2>Том СХД</h2>{{end}}
        <div class="text-muted">
            Id записи: <b>{{.Id}}</b>
            {{if .EditMode}}&middot; правьте ручные поля и нажмите «Сохранить»{{else}}&middot; только просмотр, запись заполняется автосинхронизацией{{end}}
        </div>
    </div>
    <div class="d-flex flex-wrap gap-2">
        {{if .EditMode}}
        {{if .CanEdit}}<button type="submit" form="svEditForm" class="btn btn-primary rounded-pill px-3">Сохранить</button>{{end}}
        <a href="/sprsrv/storagevolumeview-tab/{{.Id}}" class="btn btn-outline-secondary rounded-pill px-3">Отмена</a>
        {{end}}
        <a href="/sprsrv/storagevolumeslist/0" class="btn btn-outline-secondary rounded-pill px-3">К списку</a>
    </div>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote text-success">{{.flash.notice}}</blockquote>
{{end}}

{{if .ST}}
{{if .EditMode}}
{{if not .CanEdit}}
<blockquote class="blockquote text-danger">Недостаточно прав для редактирования тома — доступен только просмотр.</blockquote>
{{end}}
<form id="svEditForm" method="post" action="/sprsrv/storagevolumeedit/{{.Id}}">
{{end}}

<ul class="nav nav-tabs" id="svViewTabs" role="tablist">
    <li class="nav-item" role="presentation">
        <button class="nav-link active" id="tab-sv-id-btn" data-bs-toggle="tab" data-bs-target="#tab-sv-id" type="button" role="tab" aria-controls="tab-sv-id" aria-selected="true">Идентификация</button>
    </li>
    <li class="nav-item" role="presentation">
        <button class="nav-link" id="tab-sv-virt-btn" data-bs-toggle="tab" data-bs-target="#tab-sv-virt" type="button" role="tab" aria-controls="tab-sv-virt" aria-selected="false">Виртуализация</button>
    </li>
    <li class="nav-item" role="presentation">
        <button class="nav-link" id="tab-sv-shd-btn" data-bs-toggle="tab" data-bs-target="#tab-sv-shd" type="button" role="tab" aria-controls="tab-sv-shd" aria-selected="false">СХД</button>
    </li>
    <li class="nav-item" role="presentation">
        <button class="nav-link" id="tab-sv-cap-btn" data-bs-toggle="tab" data-bs-target="#tab-sv-cap" type="button" role="tab" aria-controls="tab-sv-cap" aria-selected="false">Ёмкость</button>
    </li>
    <li class="nav-item" role="presentation">
        <button class="nav-link" id="tab-sv-misc-btn" data-bs-toggle="tab" data-bs-target="#tab-sv-misc" type="button" role="tab" aria-controls="tab-sv-misc" aria-selected="false">Прочее</button>
    </li>
</ul>

<div class="tab-content border border-top-0 rounded-bottom p-3 mb-3" id="svViewTabContent">

    <div class="tab-pane fade show active" id="tab-sv-id" role="tabpanel" aria-labelledby="tab-sv-id-btn" tabindex="0">
        <div class="row g-3">
            <div class="col-6 col-md-4">
                <div class="form-label mb-1 text-muted small">Статус</div>
                {{if .EditMode}}
                <select name="Status" class="form-select" {{if not .CanEdit}}disabled{{end}}>
                    <option value="0" {{if eq .ST.Status 0}}selected{{end}}>0 — выведен / не найден</option>
                    <option value="1" {{if eq .ST.Status 1}}selected{{end}}>1 — в виртуализации</option>
                    <option value="2" {{if eq .ST.Status 2}}selected{{end}}>2 — активен</option>
                </select>
                {{else}}
                <div>
                    <span class="badge {{if eq .ST.Status 1}}text-bg-success{{else if eq .ST.Status 2}}text-bg-info{{else}}text-bg-secondary{{end}}">
                        {{if eq .ST.Status 1}}В виртуализации{{else if eq .ST.Status 2}}Активен{{else}}Выведен/не найден{{end}}
                    </span>
                </div>
                {{end}}
            </div>
            <div class="col-6 col-md-4">
                <div class="form-label mb-1 text-muted small">UID</div>
                <div>{{if .ST.UID}}{{.ST.UID}}{{else}}&mdash;{{end}}</div>
            </div>
            <div class="col-6 col-md-4">
                <div class="form-label mb-1 text-muted small">Скорость дисков (DiskSpeed)</div>
                {{if .EditMode}}
                <select name="DiskSpeed" class="form-select" {{if not .CanEdit}}disabled{{end}}>
                    <option value="0" {{if eq .ST.DiskSpeed 0}}selected{{end}}>0 — не задано</option>
                    <option value="1" {{if eq .ST.DiskSpeed 1}}selected{{end}}>1 — Быстрый (SSD, NVMe)</option>
                    <option value="2" {{if eq .ST.DiskSpeed 2}}selected{{end}}>2 — Медленный (NLSAS, Capacity Flash SAS, HDD)</option>
                </select>
                {{else}}
                <div>{{if eq .ST.DiskSpeed 1}}Быстрый (SSD, NVMe){{else if eq .ST.DiskSpeed 2}}Медленный (NLSAS, Capacity Flash SAS, HDD){{else}}&mdash;{{end}}</div>
                {{end}}
            </div>
            <div class="col-6 col-md-4">
                <div class="form-label mb-1 text-muted small">DiskType (историческое поле)</div>
                {{if .EditMode}}
                <input type="text" name="DiskType" class="form-control" value="{{.ST.DiskType}}" placeholder="VMFS / NFS / …" {{if not .CanEdit}}disabled{{end}}>
                {{else}}
                <div>{{if .ST.DiskType}}{{.ST.DiskType}}{{else}}&mdash;{{end}}</div>
                {{end}}
            </div>
            <div class="col-6 col-md-4">
                <div class="form-label mb-0 text-muted small">Тип дисков (MediaType)</div>
                <div>{{if .ST.MediaType}}{{.ST.MediaType}}{{else}}&mdash;{{end}}</div>
                <div class="form-text">рассчитывается по данным СХД / имени тома</div>
            </div>
            <div class="col-6 col-md-4">
                <div class="form-label mb-0 text-muted small">Состав (MediaComposition)</div>
                <div>{{if .ST.MediaComposition}}{{.ST.MediaComposition}}{{else}}&mdash;{{end}}</div>
                <div class="form-text">например, SSD 70% / SAS 30%</div>
            </div>
            <div class="col-6 col-md-4">
                <div class="form-label mb-1 text-muted small">Имя тома на СХД (StorageName)</div>
                {{if .EditMode}}
                <input type="text" name="StorageName" class="form-control" value="{{.ST.StorageName}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}
                <div>{{if .ST.StorageName}}{{.ST.StorageName}}{{else}}&mdash;{{end}}</div>
                {{end}}
            </div>
            <div class="col-6 col-md-4">
                <div class="form-label mb-1 text-muted small">Имя хранилища в vSphere (VirtualName)</div>
                {{if .EditMode}}
                <input type="text" name="VirtualName" class="form-control" value="{{.ST.VirtualName}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}
                <div>{{if .ST.VirtualName}}{{.ST.VirtualName}}{{else}}&mdash;{{end}}</div>
                {{end}}
            </div>
            <div class="col-6 col-md-4">
                <div class="form-label mb-1 text-muted small">Мнемоническое имя СХД (ShortName)</div>
                {{if .EditMode}}
                <input type="text" name="ShortName" class="form-control" value="{{.ST.ShortName}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}
                <div>{{if .ST.ShortName}}{{.ST.ShortName}}{{else}}&mdash;{{end}}</div>
                {{end}}
            </div>
        </div>
    </div>

    <div class="tab-pane fade" id="tab-sv-virt" role="tabpanel" aria-labelledby="tab-sv-virt-btn" tabindex="0">
        <div class="row g-3">
            <div class="col-6 col-md-3">
                <div class="form-label mb-1 text-muted small">vCenter</div>
                {{if .EditMode}}<input type="text" name="Vcenter" class="form-control" value="{{.ST.Vcenter}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}<div>{{if .ST.Vcenter}}{{.ST.Vcenter}}{{else}}&mdash;{{end}}</div>{{end}}
            </div>
            <div class="col-6 col-md-3">
                <div class="form-label mb-1 text-muted small">Датацентр</div>
                {{if .EditMode}}<input type="text" name="Datacenter" class="form-control" value="{{.ST.Datacenter}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}<div>{{if .ST.Datacenter}}{{.ST.Datacenter}}{{else}}&mdash;{{end}}</div>{{end}}
            </div>
            <div class="col-6 col-md-3">
                <div class="form-label mb-1 text-muted small">Кластер</div>
                {{if .EditMode}}<input type="text" name="Cluster" class="form-control" value="{{.ST.Cluster}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}<div>{{if .ST.Cluster}}{{.ST.Cluster}}{{else}}&mdash;{{end}}</div>{{end}}
            </div>
            <div class="col-6 col-md-3">
                <div class="form-label mb-1 text-muted small">Сервер(-а)</div>
                {{if .EditMode}}<input type="text" name="Server" class="form-control" value="{{.ST.Server}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}<div style="word-break:break-word;">{{if .ST.Server}}{{.ST.Server}}{{else}}&mdash;{{end}}</div>{{end}}
            </div>
        </div>
    </div>

    <div class="tab-pane fade" id="tab-sv-shd" role="tabpanel" aria-labelledby="tab-sv-shd-btn" tabindex="0">
        {{if .SHD}}
        <div class="row g-3">
            <div class="col-6 col-md-3">
                <div class="form-label mb-0 text-muted small">Мнемоническое имя</div>
                <div><a href="/sprsrv/storagesystemsedit-tab/{{.SHD.Id}}" target="_blank">{{.SHD.ShortName}}</a></div>
            </div>
            <div class="col-6 col-md-3">
                <div class="form-label mb-0 text-muted small">Производитель / модель</div>
                <div>{{.SHD.Vendor}} {{.SHD.Model}}</div>
            </div>
            <div class="col-6 col-md-3">
                <div class="form-label mb-0 text-muted small">Серийный №</div>
                <div>{{if .SHD.SerialNum}}{{.SHD.SerialNum}}{{else}}&mdash;{{end}}</div>
            </div>
            <div class="col-6 col-md-3">
                <div class="form-label mb-0 text-muted small">Размещение</div>
                <div>{{if .SHDPlacementText}}{{.SHDPlacementText}}{{else}}&mdash;{{end}}</div>
            </div>
        </div>
        {{else}}
        <div class="text-muted">СХД для этого тома не определена (см. журнал событий СХД - /admin/storageeventlog, тип "Неизвестный LUN").</div>
        {{end}}
    </div>

    <div class="tab-pane fade" id="tab-sv-cap" role="tabpanel" aria-labelledby="tab-sv-cap-btn" tabindex="0">
        <div class="row g-3">
            <div class="col-4">
                <div class="form-label mb-1 text-muted small">Ёмкость, GB</div>
                {{if .EditMode}}<input type="number" step="0.1" name="CapacityGb" class="form-control" value="{{printf "%.1f" .ST.CapacityGb}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}<div>{{printf "%.1f" .ST.CapacityGb}}</div>{{end}}
            </div>
            <div class="col-4">
                <div class="form-label mb-1 text-muted small">Свободно, GB</div>
                {{if .EditMode}}<input type="number" step="0.1" name="FreeSpaceGb" class="form-control" value="{{printf "%.1f" .ST.FreeSpaceGb}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}<div>{{printf "%.1f" .ST.FreeSpaceGb}}</div>{{end}}
            </div>
            <div class="col-4">
                <div class="form-label mb-1 text-muted small">Занято, %</div>
                {{if .EditMode}}<input type="number" step="0.1" name="PercentUsed" class="form-control" value="{{printf "%.1f" .ST.PercentUsed}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}<div>{{printf "%.1f" .ST.PercentUsed}}</div>{{end}}
            </div>
        </div>
    </div>

    <div class="tab-pane fade" id="tab-sv-misc" role="tabpanel" aria-labelledby="tab-sv-misc-btn" tabindex="0">
        <div class="row g-3">
            <div class="col-6">
                <div class="form-label mb-1 text-muted small">Владелец</div>
                {{if .EditMode}}<input type="text" name="Owner" class="form-control" value="{{.ST.Owner}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}<div>{{if .ST.Owner}}{{.ST.Owner}}{{else}}&mdash;{{end}}</div>{{end}}
            </div>
            <div class="col-6">
                <div class="form-label mb-1 text-muted small">Аллокация</div>
                {{if .EditMode}}<input type="text" name="Allocation" class="form-control" value="{{.ST.Allocation}}" {{if not .CanEdit}}disabled{{end}}>
                {{else}}<div>{{if .ST.Allocation}}{{.ST.Allocation}}{{else}}&mdash;{{end}}</div>{{end}}
            </div>
            <div class="col-12">
                <div class="form-label mb-1 text-muted small">Описание</div>
                {{if .EditMode}}<textarea name="Annotation" class="form-control" rows="3" {{if not .CanEdit}}disabled{{end}}>{{.ST.Annotation}}</textarea>
                {{else}}<div style="word-break:break-word;">{{if .ST.Annotation}}{{.ST.Annotation}}{{else}}&mdash;{{end}}</div>{{end}}
            </div>
            <div class="col-6">
                <div class="form-label mb-0 text-muted small">Источник последнего обновления</div>
                <div>
                    {{if eq .ST.SourceUpdateType 1}}Вручную
                    {{else if eq .ST.SourceUpdateType 2}}vSphere (автосинхронизация)
                    {{else if eq .ST.SourceUpdateType 3}}API СХД (автосинхронизация)
                    {{else}}Не указано{{end}}
                </div>
            </div>
            <div class="col-6">
                <div class="form-label mb-0 text-muted small">Время последнего обновления</div>
                <div>{{.ST.Time_Mfy.Format "2006-01-02 15:04:05"}}</div>
            </div>
        </div>
    </div>

</div>

{{if .EditMode}}
{{if .CanEdit}}
<div class="d-flex gap-2 mb-3">
    <button type="submit" class="btn btn-primary rounded-pill px-3">Сохранить</button>
    <a href="/sprsrv/storagevolumeview-tab/{{.Id}}" class="btn btn-outline-secondary rounded-pill px-3">Отмена</a>
</div>
{{end}}
</form>
{{end}}
{{end}}
