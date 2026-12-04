package serverlinks

import (
	"bytes"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// TestBuildReportXLSX проверяет содержимое выгрузки отчёта: лист «Отчёт» с
// переданными строками (уже отфильтрованными вызывающим кодом) и лист
// «Сводка» с параметрами и счётчиками.
func TestBuildReportXLSX(t *testing.T) {
	rows := []RowResult{
		{
			Row: 2, Label: "proxy-01", ITSystemID: "CMDB-2281933",
			ServerName: "proxy-01", ServerId: 10, MatchField: "Name", ITSystemOK: true,
			Status: StatusUpdated, Changed: []string{"ИТ система", "Критичность"},
		},
		{
			Row: 3, Label: "no-such", ITSystemID: "CMDB-1",
			Status: StatusSkipped, Message: "сервер не найден по Name/NameFQDN",
		},
	}
	meta := ReportMeta{
		JobID:       "20261204_120000_links.xlsx",
		Done:        true,
		Apply:       true,
		TotalRows:   6475,
		Filter:      ReportFilter{Status: StatusSkipped},
		GeneratedAt: time.Date(2026, 12, 4, 12, 0, 0, 0, time.Local),
	}

	buf, err := BuildReportXLSX(rows, meta)
	if err != nil {
		t.Fatalf("BuildReportXLSX: %v", err)
	}
	if len(buf) == 0 {
		t.Fatal("получен пустой файл")
	}

	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("чтение xlsx: %v", err)
	}
	defer f.Close()

	if got := f.GetSheetList(); len(got) != 2 || got[0] != "Отчёт" || got[1] != "Сводка" {
		t.Fatalf("листы: %v", got)
	}

	header, err := f.GetRows("Отчёт")
	if err != nil {
		t.Fatalf("GetRows: %v", err)
	}
	if len(header) != len(rows)+1 {
		t.Fatalf("строк в листе %d, ожидалось %d", len(header), len(rows)+1)
	}
	if header[0][0] != "Строка" || header[0][1] != "Label" || header[0][4] != "Карточек" || header[0][8] != "Результат" {
		t.Fatalf("заголовок: %v", header[0])
	}
	// первая строка данных
	if header[1][1] != "proxy-01" || header[1][2] != "CMDB-2281933" ||
		header[1][4] != "1" || header[1][7] != "да" || header[1][8] != "обновлено" ||
		header[1][9] != "ИТ система, Критичность" {
		t.Fatalf("строка данных: %v", header[1])
	}
	// вторая (пропущенная) - статус и причина
	if header[2][8] != "пропущено" || header[2][10] != "сервер не найден по Name/NameFQDN" {
		t.Fatalf("строка пропуска: %v", header[2])
	}

	summary, err := f.GetRows("Сводка")
	if err != nil {
		t.Fatalf("GetRows Сводка: %v", err)
	}
	found := map[string]bool{}
	for _, r := range summary {
		if len(r) >= 2 {
			found[r[0]] = true
			if r[0] == "Задание" && r[1] != meta.JobID {
				t.Fatalf("Задание в сводке = %q", r[1])
			}
			if r[0] == "Попало в выгрузку" && r[1] != "2" {
				t.Fatalf("Попало в выгрузку = %q, ожидалось 2", r[1])
			}
			if r[0] == "Строк в отчёте всего" && r[1] != "6475" {
				t.Fatalf("Строк в отчёте всего = %q", r[1])
			}
		}
	}
	for _, key := range []string{"Задание", "Фильтр по результату", "Попало в выгрузку", "Строк в отчёте всего", "пропущено"} {
		if !found[key] {
			t.Errorf("в сводке нет строки %q", key)
		}
	}
}

// TestBuildReportXLSXEmpty: пустой отчёт (например, фильтр ничего не нашёл)
// всё равно даёт корректный файл с заголовком.
func TestBuildReportXLSXEmpty(t *testing.T) {
	buf, err := BuildReportXLSX(nil, ReportMeta{JobID: "job", Done: true, TotalRows: 100})
	if err != nil {
		t.Fatalf("BuildReportXLSX: %v", err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("чтение xlsx: %v", err)
	}
	defer f.Close()
	rows, err := f.GetRows("Отчёт")
	if err != nil {
		t.Fatalf("GetRows: %v", err)
	}
	if len(rows) != 1 || rows[0][0] != "Строка" {
		t.Fatalf("ожидался только заголовок, получено: %v", rows)
	}
}
