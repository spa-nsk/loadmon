<div class="hero-text mb-3">
    <h2>Проверка «Местоположение» и «Размещение» (Итилиум)</h2>
    <p class="text-muted small mb-0">
        Проверяет через Итилиум API (getCU) заполненность и согласованность полей
        «Местоположение» (<code>where</code>) и «Размещение» (<code>linksUnit</code>)
        для всех типов оборудования, участвующих в импорте:
        <b>{{range $i, $c := .Classes}}{{if $i}}, {{end}}{{$c.ClassName}}{{end}}</b>.
        Название ЦОД перед « / » в поле «Размещение» может отличаться от адреса
        в «Местоположении» (colocation) — это не считается ошибкой.
        Для блейд-серверов размещение наследуется от блейд-корзины (КЕ 159),
        поэтому собственные поля «Местоположение»/«Размещение» у блейда не требуются.
        Для статусов «Списан», «В пути» и «На складе» отсутствие размещения
        и/или местоположения нормально; для Москвы/Санкт-Петербурга/Севастополя
        код ОКТМО заведён, предупреждений по нему нет.
    </p>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}

<div class="hw-card mb-3">
    <h6>Запуск проверки</h6>
    <p class="text-muted small">
        Проверка читает данные из Итилиум API и не изменяет базу loadmon.
        Ошибки — отсутствие обязательных полей, неразбираемое значение, несовпадение
        шкафа/юнитов; предупреждения — неполные данные (например, не заполнено
        «Размещение» или не указаны юниты).
    </p>
    <form method="GET" class="d-flex flex-wrap align-items-center gap-3">
        <input type="hidden" name="run" value="1">
        <button type="submit" class="btn btn-primary rounded-pill px-4">Проверить через ИТИЛИУМ API</button>
        <div class="form-check mb-0">
            <input class="form-check-input" type="checkbox" id="checkItiliumShowAll" name="showall" value="1" {{if .ShowAll}}checked{{end}}>
            <label class="form-check-label small" for="checkItiliumShowAll">Показывать все строки, включая корректные и пропущенные</label>
        </div>
        <a href="/admin/checkitiliumlocations" class="btn btn-outline-secondary btn-sm rounded-pill px-3">Сбросить</a>
    </form>
</div>

{{if .Run}}{{if .Result}}
<div class="row g-3 mb-3">
    <div class="col-6 col-md-3">
        <div class="hw-card h-100">
            <div class="text-muted small">Проверено строк</div>
            <div class="fs-3 fw-semibold">{{.Result.Total}}</div>
        </div>
    </div>
    <div class="col-6 col-md-3">
        <div class="hw-card h-100">
            <div class="text-muted small">Строк с ошибками</div>
            <div class="fs-3 fw-semibold text-danger">{{.Result.RowsWithErrors}}</div>
        </div>
    </div>
    <div class="col-6 col-md-3">
        <div class="hw-card h-100">
            <div class="text-muted small">Строк с предупреждениями</div>
            <div class="fs-3 fw-semibold text-warning">{{.Result.RowsWithWarnings}}</div>
        </div>
    </div>
    <div class="col-6 col-md-3">
        <div class="hw-card h-100">
            <div class="text-muted small">Без замечаний / пропущено</div>
            <div class="fs-3 fw-semibold">{{.Result.RowsOK}} / {{.Result.RowsSkipped}}</div>
        </div>
    </div>
</div>

<div class="hw-card mb-3">
    <h6>Итоги по типам оборудования</h6>
    <div class="table-responsive">
        <table class="table table-sm table-striped align-middle mb-0">
            <thead>
                <tr>
                    <th>Класс КЕ</th>
                    <th class="text-end">Всего</th>
                    <th class="text-end">Ошибки</th>
                    <th class="text-end">Предупреждения</th>
                    <th class="text-end">Без замечаний</th>
                    <th class="text-end">Пропущено</th>
                    <th>Ошибка запроса</th>
                </tr>
            </thead>
            <tbody>
                {{range $cs := .Result.Classes}}
                <tr>
                    <td>{{$cs.ClassName}} <span class="text-muted small">({{$cs.CUClass}})</span></td>
                    <td class="text-end">{{$cs.Total}}</td>
                    <td class="text-end {{if gt $cs.RowsWithErrors 0}}text-danger fw-semibold{{end}}">{{$cs.RowsWithErrors}}</td>
                    <td class="text-end {{if gt $cs.RowsWithWarnings 0}}text-warning fw-semibold{{end}}">{{$cs.RowsWithWarnings}}</td>
                    <td class="text-end">{{$cs.RowsOK}}</td>
                    <td class="text-end">{{$cs.RowsSkipped}}</td>
                    <td class="text-danger small">{{$cs.FetchError}}</td>
                </tr>
                {{end}}
            </tbody>
        </table>
    </div>
</div>

<div class="hw-card">
    <h6>
        Строки с замечаниями
        <span class="text-muted small fw-normal">(показано {{.ShownRows}} из {{.Result.Total}}, проверка: {{.Result.GeneratedAt.Format "02.01.2006 15:04:05"}})</span>
    </h6>
    <div class="table-responsive">
        <table class="table table-sm table-striped align-middle mb-0">
            <thead>
                <tr>
                    <th>Тип оборудования</th>
                    <th>Статус</th>
                    <th>Тех. номер / ключ</th>
                    <th>Наименование</th>
                    <th>Местоположение (Итилиум)</th>
                    <th>Размещение (Итилиум)</th>
                    <th>Замечания</th>
                </tr>
            </thead>
            <tbody>
                {{range $row := .Rows}}
                <tr>
                    <td>{{$row.ClassName}}</td>
                    <td>{{$row.Status}}</td>
                    <td style="word-break:break-all;">{{$row.Key}}</td>
                    <td style="word-break:break-word;">{{$row.Name}}</td>
                    <td style="word-break:break-word;">{{$row.Where}}</td>
                    <td style="word-break:break-word;">{{$row.Placement}}</td>
                    <td>
                        {{range $row.Errors}}<div class="text-danger small">Ошибка: {{.}}</div>{{end}}
                        {{range $row.Warnings}}<div class="text-warning small">Предупреждение: {{.}}</div>{{end}}
                        {{if $row.Skipped}}<div class="text-muted small">{{$row.Note}}</div>{{end}}
                    </td>
                </tr>
                {{else}}
                <tr>
                    <td colspan="7" class="text-center text-muted py-4">Строк с замечаниями не найдено</td>
                </tr>
                {{end}}
            </tbody>
        </table>
    </div>
</div>
{{end}}{{else}}
<div class="text-muted">Нажмите «Проверить через ИТИЛИУМ API», чтобы получить данные.</div>
{{end}}

{{if .Run}}{{if not .Result}}
<div class="text-muted">Проверка не выполнена — см. сообщение выше.</div>
{{end}}{{end}}
