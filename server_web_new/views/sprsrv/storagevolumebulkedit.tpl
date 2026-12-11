<div class="hero-text mb-3 d-flex flex-wrap justify-content-between align-items-start gap-2">
    <div>
        <h2>Групповое редактирование томов</h2>
        <div class="text-muted">Выбрано записей: <b>{{.IdsCount}}</b></div>
    </div>
    <a href="/sprsrv/storagevolumeslist/0" class="btn btn-outline-secondary rounded-pill px-3">К списку</a>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote text-success">{{.flash.notice}}</blockquote>
{{end}}

{{if gt .IdsCount 0}}
<form role="form" id="svBulkEditForm" method="POST">
    <input type="hidden" name="ApplyBulk" value="1">
    <input type="hidden" name="ids" value="{{.IdsCSV}}">

    <div class="text-muted small mb-3">
        Отметьте чекбокс рядом с полем, чтобы применить его значение ко всем выбранным томам.
        Неотмеченные поля останутся без изменений. Тип дисков (MediaType) и состав
        рассчитываются автоматически и здесь не редактируются.
    </div>

    <div class="hw-card mb-3">
        <div class="row g-3">
            <div class="col-6 col-lg-3">
                <div class="d-flex align-items-end gap-2">
                    <div class="form-check mt-4">
                        <input class="form-check-input" type="checkbox" id="apply_Status" name="apply_Status">
                    </div>
                    <div class="flex-grow-1">
                        <label for="Status" class="form-label text-nowrap">Статус</label>
                        <select id="Status" name="Status" class="form-select">
                            <option value="0" {{if eq .SV.Status 0}}selected{{end}}>0 — выведен / не найден</option>
                            <option value="1" {{if eq .SV.Status 1}}selected{{end}}>1 — в виртуализации</option>
                            <option value="2" {{if eq .SV.Status 2}}selected{{end}}>2 — активен</option>
                        </select>
                    </div>
                </div>
            </div>
            <div class="col-6 col-lg-3">
                <div class="d-flex align-items-end gap-2">
                    <div class="form-check mt-4">
                        <input class="form-check-input" type="checkbox" id="apply_DiskSpeed" name="apply_DiskSpeed">
                    </div>
                    <div class="flex-grow-1">
                        <label for="DiskSpeed" class="form-label text-nowrap">Скорость дисков</label>
                        <select id="DiskSpeed" name="DiskSpeed" class="form-select">
                            <option value="0" {{if eq .SV.DiskSpeed 0}}selected{{end}}>0 — не задано</option>
                            <option value="1" {{if eq .SV.DiskSpeed 1}}selected{{end}}>1 — Быстрый (SSD, NVMe)</option>
                            <option value="2" {{if eq .SV.DiskSpeed 2}}selected{{end}}>2 — Медленный (NLSAS, Capacity Flash SAS, HDD)</option>
                        </select>
                    </div>
                </div>
            </div>
            <div class="col-6 col-lg-3">
                <div class="d-flex align-items-end gap-2">
                    <div class="form-check mt-4">
                        <input class="form-check-input" type="checkbox" id="apply_DiskType" name="apply_DiskType">
                    </div>
                    <div class="flex-grow-1">
                        <label for="DiskType" class="form-label text-nowrap">DiskType</label>
                        <input type="text" id="DiskType" name="DiskType" class="form-control" value="{{.SV.DiskType}}" placeholder="VMFS / NFS / …">
                    </div>
                </div>
            </div>
            <div class="col-6 col-lg-3">
                <div class="d-flex align-items-end gap-2">
                    <div class="form-check mt-4">
                        <input class="form-check-input" type="checkbox" id="apply_ShortName" name="apply_ShortName">
                    </div>
                    <div class="flex-grow-1">
                        <label for="ShortName" class="form-label text-nowrap">ShortName</label>
                        <input type="text" id="ShortName" name="ShortName" class="form-control" value="{{.SV.ShortName}}">
                    </div>
                </div>
            </div>
            <div class="col-6 col-lg-3">
                <div class="d-flex align-items-end gap-2">
                    <div class="form-check mt-4">
                        <input class="form-check-input" type="checkbox" id="apply_Owner" name="apply_Owner">
                    </div>
                    <div class="flex-grow-1">
                        <label for="Owner" class="form-label text-nowrap">Владелец</label>
                        <input type="text" id="Owner" name="Owner" class="form-control" value="{{.SV.Owner}}">
                    </div>
                </div>
            </div>
            <div class="col-6 col-lg-6">
                <div class="d-flex align-items-end gap-2">
                    <div class="form-check mt-4">
                        <input class="form-check-input" type="checkbox" id="apply_Allocation" name="apply_Allocation">
                    </div>
                    <div class="flex-grow-1">
                        <label for="Allocation" class="form-label text-nowrap">Аллокация</label>
                        <input type="text" id="Allocation" name="Allocation" class="form-control" value="{{.SV.Allocation}}">
                    </div>
                </div>
            </div>
            <div class="col-12">
                <div class="d-flex align-items-start gap-2">
                    <div class="form-check mt-4">
                        <input class="form-check-input" type="checkbox" id="apply_Annotation" name="apply_Annotation">
                    </div>
                    <div class="flex-grow-1">
                        <label for="Annotation" class="form-label">Описание</label>
                        <textarea id="Annotation" name="Annotation" class="form-control" rows="3">{{.SV.Annotation}}</textarea>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <button type="submit" class="btn btn-primary rounded-pill px-4">Применить к выбранным записям</button>
    <a href="/sprsrv/storagevolumeslist/0" class="btn btn-outline-secondary rounded-pill px-4">Отмена</a>
</form>
{{end}}
