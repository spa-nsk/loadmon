<style>
    .eq-suggest-results { position:absolute; left:0; right:0; z-index:1050; max-height:320px; overflow:auto; background:var(--bs-body-bg); border:1px solid var(--bs-border-color); border-radius:.35rem; box-shadow:0 .5rem 1rem rgba(0,0,0,.18); }
    .eq-suggest-results .list-group-item { cursor:pointer; }
</style>

<div class="hero-text mb-3 d-flex flex-wrap justify-content-between align-items-start gap-2">
    <div>
        <h2>Поиск размещения оборудования</h2>
        <div class="text-muted">По техническому номеру ИТ, инвентарному, бухгалтерскому инвентарному или серийному номеру</div>
    </div>
    <a class="btn btn-outline-primary btn-sm rounded-pill px-3" href="/sprsrv/datacenterequipview/0">Оборудование площадки/ЦОД</a>
</div>

{{if .flash.error}}
<blockquote class="blockquote text-danger">{{.flash.error}}</blockquote>
{{end}}
{{if .flash.notice}}
<blockquote class="blockquote">{{.flash.notice}}</blockquote>
{{end}}

<form method="get" action="/sprsrv/equipmentplacement" class="hw-filter-bar mb-3 p-3 rounded border">
    <div class="row g-3 align-items-end">
        <div class="col-12 col-md-8 position-relative">
            <label for="eqSearchQ" class="form-label">Номер оборудования</label>
            <input type="text" id="eqSearchQ" name="q" class="form-control" autocomplete="off"
                   placeholder="технический / инвентарный / бухгалтерский / серийный номер"
                   value="{{.Query}}" autofocus>
            <div id="eqSearchResults" class="list-group d-none eq-suggest-results"></div>
        </div>
        <div class="col-12 col-md-4 d-flex gap-2">
            <button type="submit" class="btn btn-primary rounded-pill px-3">Найти</button>
            <a href="/sprsrv/equipmentplacement" class="btn btn-outline-secondary rounded-pill px-3">Сброс</a>
        </div>
    </div>
</form>

{{if gt .ResultCount 0}}
<div class="mb-2 text-muted small">Найдено: <b>{{.ResultCount}}</b></div>
<table class="table table-bordered table-striped table-hover align-middle spr-classic-table">
    <thead>
        <tr>
            <th>Тип</th>
            <th>Наименование</th>
            <th>Статус</th>
            <th>Совпадение</th>
            <th>Площадка/ЦОД</th>
            <th>Шкаф</th>
            <th></th>
        </tr>
    </thead>
    <tbody>
        {{range $h := .Results}}
        <tr>
            <td>{{$h.KindLabel}}</td>
            <td>{{$h.Name}}</td>
            <td>
                {{if $h.NoVisualization}}
                <span class="badge text-bg-warning">{{$h.StatusName}}</span>
                {{else if $h.StatusName}}
                <span class="text-muted">{{$h.StatusName}}</span>
                {{else}}
                <span class="text-muted">—</span>
                {{end}}
            </td>
            <td><span class="text-muted">{{$h.MatchField}}:</span> {{$h.MatchValue}}</td>
            <td>{{if $h.SiteName}}{{$h.SiteName}}{{else}}<span class="text-muted">—</span>{{end}}</td>
            <td>{{if $h.RackName}}{{$h.RackName}}{{else}}<span class="text-muted">—</span>{{end}}</td>
            <td class="text-end">
                {{if $h.NoVisualization}}
                {{if $h.CardURL}}
                <a class="btn btn-sm btn-outline-secondary rounded-pill px-3" href="{{$h.CardURL}}">Карточка</a>
                {{else}}
                <span class="text-muted small">без визуализации</span>
                {{end}}
                {{else if $h.ViewURL}}
                <a class="btn btn-sm btn-outline-primary rounded-pill px-3" href="{{$h.ViewURL}}">Показать на площадке</a>
                {{else if $h.CardURL}}
                <a class="btn btn-sm btn-outline-secondary rounded-pill px-3" href="{{$h.CardURL}}">Карточка</a>
                {{else}}
                <span class="text-muted small">нет размещения</span>
                {{end}}
            </td>
        </tr>
        {{end}}
    </tbody>
</table>
{{else if .Query}}
{{/* сообщение уже в flash.notice */}}
{{else}}
<div class="text-muted">Введите номер и нажмите «Найти». При единственном результате откроется площадка с выделением (или карточка, если оборудование списано / в пути).</div>
{{end}}

<script>
(function () {
    var input = document.getElementById('eqSearchQ');
    var results = document.getElementById('eqSearchResults');
    if (!input || !results) return;
    var timer = null, seq = 0;

    function hide() {
        results.classList.add('d-none');
        results.innerHTML = '';
    }
    function esc(v) {
        var d = document.createElement('div');
        d.textContent = v == null ? '' : String(v);
        return d.innerHTML;
    }
    function pick(item) {
        if (!item) return;
        input.value = item.value || '';
        hide();
        input.focus();
    }
    function render(items) {
        results.innerHTML = '';
        if (!items || !items.length) {
            results.innerHTML = '<div class="list-group-item text-muted small">Ничего не найдено</div>';
            results.classList.remove('d-none');
            return;
        }
        items.forEach(function (it) {
            var row = document.createElement('button');
            row.type = 'button';
            row.className = 'list-group-item list-group-item-action small';
            row.innerHTML = '<div>' + esc(it.value) + '</div>' +
                '<small class="text-muted">' + esc(it.field || '') +
                (it.name ? ' · ' + esc(it.name) : '') + '</small>';
            row.addEventListener('mousedown', function (e) {
                e.preventDefault();
                pick(it);
            });
            results.appendChild(row);
        });
        results.classList.remove('d-none');
    }
    function query() {
        var q = input.value.trim();
        if (q.length < 2) { hide(); return; }
        var my = ++seq;
        fetch('/sprsrv/equipmentplacement/suggest?q=' + encodeURIComponent(q), { credentials: 'same-origin' })
            .then(function (r) { return r.json(); })
            .then(function (items) { if (my === seq) render(items); })
            .catch(function () { if (my === seq) hide(); });
    }
    input.addEventListener('input', function () {
        clearTimeout(timer);
        timer = setTimeout(query, 180);
    });
    input.addEventListener('focus', function () {
        if (input.value.trim().length >= 2) query();
    });
    input.addEventListener('blur', function () { setTimeout(hide, 150); });
    input.addEventListener('keydown', function (e) {
        if (e.key === 'Escape') hide();
    });
    document.addEventListener('click', function (e) {
        if (e.target !== input && !results.contains(e.target)) hide();
    });
})();
</script>
