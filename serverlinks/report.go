package serverlinks

import "strings"

// ReportFilter - фильтр построчного отчёта импорта (и для показа на странице,
// и для выгрузки в XLSX). Пустой Status или "all" - все результаты; Query -
// подстрока без учёта регистра по основным колонкам отчёта.
type ReportFilter struct {
	Status string
	Query  string
}

// StatusLabels - человекочитаемые названия результатов (для фильтра, отчёта и
// выгрузки). Ключи совпадают со значениями RowResult.Status.
var StatusLabels = map[string]string{
	StatusUpdated:   "обновлено",
	StatusPreview:   "будет обновлено",
	StatusUnchanged: "без изменений",
	StatusSkipped:   "пропущено",
}

// StatusLabel возвращает человекочитаемое название статуса строки отчёта.
func StatusLabel(status string) string {
	if l, ok := StatusLabels[status]; ok {
		return l
	}
	return status
}

// Match проверяет, попадает ли строка отчёта под фильтр.
func (f ReportFilter) Match(r RowResult) bool {
	if f.Status != "" && f.Status != "all" && r.Status != f.Status {
		return false
	}
	q := strings.ToLower(strings.TrimSpace(f.Query))
	if q == "" {
		return true
	}
	haystack := strings.ToLower(strings.Join([]string{
		r.Label,
		r.ServerName,
		r.ITSystemID,
		r.MatchField,
		strings.Join(r.Changed, ", "),
		r.Message,
	}, " "))
	return strings.Contains(haystack, q)
}

// FilterRows возвращает строки отчёта, подходящие под фильтр (порядок
// сохраняется).
func FilterRows(rows []RowResult, f ReportFilter) []RowResult {
	out := make([]RowResult, 0, len(rows))
	for _, r := range rows {
		if f.Match(r) {
			out = append(out, r)
		}
	}
	return out
}

// CountByStatus считает строки отчёта по статусам - для сводки в выгрузке.
func CountByStatus(rows []RowResult) map[string]int {
	counts := map[string]int{
		StatusUpdated:   0,
		StatusPreview:   0,
		StatusUnchanged: 0,
		StatusSkipped:   0,
	}
	for _, r := range rows {
		counts[r.Status]++
	}
	return counts
}

// AllRows возвращает копию всех обработанных строк задания (включая те, что
// не попали в ограниченный снимок для страницы). Нужна для выгрузки отчёта:
// она содержит весь файл, а не только показанные 1000 строк.
func (p *Progress) AllRows() []RowResult {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]RowResult(nil), p.rows...)
}

// JobID - идентификатор задания (имя загруженного файла) для сводки выгрузки.
// Хранится в Progress явно, чтобы отчёт не зависел от внешнего ключа.
func (p *Progress) JobID() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.jobID
}

// Apply - признак того, что задание пишет в БД (а не режим проверки).
func (p *Progress) Apply() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.apply
}
