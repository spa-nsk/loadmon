package serverlinks

import "testing"

// TestReportFilterMatch проверяет фильтр отчёта: статус + подстрока без учёта
// регистра по Label/серверу/CMDB ID/изменённым полям/причине.
func TestReportFilterMatch(t *testing.T) {
	row := RowResult{
		Row: 2, Label: "S-N5K1-1CBOR14", ITSystemID: "CMDB-2281933",
		ServerName: "s-n5k1-1cbor14", ServerId: 42, MatchField: "Name",
		Status: StatusUpdated, Changed: []string{"ИТ система", "Критичность"},
	}

	cases := []struct {
		name   string
		filter ReportFilter
		want   bool
	}{
		{"пустой фильтр", ReportFilter{}, true},
		{"all", ReportFilter{Status: "all"}, true},
		{"свой статус", ReportFilter{Status: StatusUpdated}, true},
		{"другой статус", ReportFilter{Status: StatusSkipped}, false},
		{"поиск по Label (регистр)", ReportFilter{Query: "s-n5k1"}, true},
		{"поиск по CMDB ID", ReportFilter{Query: "2281933"}, true},
		{"поиск по изменённым полям", ReportFilter{Query: "критичность"}, true},
		{"поиск без совпадений", ReportFilter{Query: "нет-такого"}, false},
		{"статус и поиск вместе", ReportFilter{Status: StatusUpdated, Query: "cbor14"}, true},
	}
	for _, c := range cases {
		if got := c.filter.Match(row); got != c.want {
			t.Errorf("%s: Match = %v, ожидалось %v", c.name, got, c.want)
		}
	}
}

// TestFilterRows: порядок сохраняется, неподходящие строки отбрасываются.
func TestFilterRows(t *testing.T) {
	rows := []RowResult{
		{Row: 2, Label: "a", Status: StatusUpdated},
		{Row: 3, Label: "b", Status: StatusSkipped, Message: "сервер не найден по Name/NameFQDN"},
		{Row: 4, Label: "c", Status: StatusSkipped, Message: "не заполнен код ИТ-системы"},
	}
	got := FilterRows(rows, ReportFilter{Status: StatusSkipped, Query: "код"})
	if len(got) != 1 || got[0].Row != 4 {
		t.Fatalf("FilterRows = %+v", got)
	}
	if all := FilterRows(rows, ReportFilter{}); len(all) != 3 {
		t.Fatalf("пустой фильтр отбросил строки: %+v", all)
	}
}

// TestCountByStatus: счётчики по статусам для листа «Сводка».
func TestCountByStatus(t *testing.T) {
	counts := CountByStatus([]RowResult{
		{Status: StatusUpdated},
		{Status: StatusUpdated},
		{Status: StatusSkipped},
		{Status: StatusUnchanged},
	})
	if counts[StatusUpdated] != 2 || counts[StatusSkipped] != 1 || counts[StatusUnchanged] != 1 || counts[StatusPreview] != 0 {
		t.Fatalf("CountByStatus = %+v", counts)
	}
}

// TestStatusLabel: человекочитаемые названия результатов.
func TestStatusLabel(t *testing.T) {
	cases := map[string]string{
		StatusUpdated:   "обновлено",
		StatusPreview:   "будет обновлено",
		StatusUnchanged: "без изменений",
		StatusSkipped:   "пропущено",
		"неизвестно":    "неизвестно",
	}
	for status, want := range cases {
		if got := StatusLabel(status); got != want {
			t.Errorf("StatusLabel(%q) = %q, ожидалось %q", status, got, want)
		}
	}
}

// TestAllRowsReturnsCopy: выгрузка получает копию строк, а не внутренний срез
// прогресса (иначе можно случайно испортить отчёт страницы).
func TestAllRowsReturnsCopy(t *testing.T) {
	p := &Progress{apply: true}
	p.addRow(RowResult{Row: 2, Label: "a", Status: StatusUpdated})
	p.addRow(RowResult{Row: 3, Label: "b", Status: StatusSkipped})

	rows := p.AllRows()
	if len(rows) != 2 {
		t.Fatalf("AllRows вернул %d строк, ожидалось 2", len(rows))
	}
	rows[0].Label = "испорчено"
	if again := p.AllRows(); again[0].Label != "a" {
		t.Fatalf("AllRows вернул внутренний срез: %q", again[0].Label)
	}
}

// TestProgressMeta: идентификатор задания и режим доступны выгрузке.
func TestProgressMeta(t *testing.T) {
	p := &Progress{apply: true, jobID: "20261203_164645_links.xlsx"}
	if p.JobID() != "20261203_164645_links.xlsx" {
		t.Fatalf("JobID = %q", p.JobID())
	}
	if !p.Apply() {
		t.Fatal("Apply = false, ожидалось true")
	}
}
