package serverlinks

import (
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// makeWorkbook создаёт временный xlsx с указанным именем листа и строками.
func makeWorkbook(t *testing.T, sheet string, rows [][]interface{}) string {
	t.Helper()
	f := excelize.NewFile()
	defaultSheet := f.GetSheetName(0)
	if err := f.SetSheetName(defaultSheet, sheet); err != nil {
		t.Fatalf("SetSheetName: %v", err)
	}
	for i, row := range rows {
		cellName, err := excelize.CoordinatesToCellName(1, i+1)
		if err != nil {
			t.Fatalf("CoordinatesToCellName: %v", err)
		}
		if err := f.SetSheetRow(sheet, cellName, &row); err != nil {
			t.Fatalf("SetSheetRow: %v", err)
		}
	}
	path := t.TempDir() + "/links.xlsx"
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("SaveAs: %v", err)
	}
	return path
}

// TestReadWorkbook проверяет чтение реального формата выгрузки: лист "1+1",
// заголовки Key/Object Type/Label/Application/CMDB ID/Status list, пустые
// строки пропускаются.
func TestReadWorkbook(t *testing.T) {
	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Key", "Object Type", "Label", "Application", "CMDB ID", "Status list"},
		{"CMDB-2847983", "Host", "proxy-01", "Внешний публикатор", "CMDB-2281933", "В эксплуатации"},
		{"CMDB-2848203", "Host", "px00006", "Внутренний публикатор", "CMDB-2281935", "В эксплуатации"},
		{"", "", "", "", "", ""},
	})

	rows, err := ReadWorkbook(path)
	if err != nil {
		t.Fatalf("ReadWorkbook: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("ожидалось 2 строки, получено %d: %+v", len(rows), rows)
	}
	if rows[0].Label != "proxy-01" || rows[0].ITSystemKey != "CMDB-2281933" {
		t.Errorf("строка 1 разобрана неверно: %+v", rows[0])
	}
	if rows[0].Num != 2 {
		t.Errorf("номер строки = %d, ожидался 2", rows[0].Num)
	}
	if rows[1].Label != "px00006" || rows[1].ITSystemKey != "CMDB-2281935" {
		t.Errorf("строка 2 разобрана неверно: %+v", rows[1])
	}
	if rows[1].Application != "Внутренний публикатор" || rows[1].Status != "В эксплуатации" {
		t.Errorf("дополнительные колонки не разобраны: %+v", rows[1])
	}
}

// TestReadWorkbookSheetAlias: имя листа "1 + 1" (как в задаче) и "1+1" (как в
// реальном файле) должны читаться одинаково.
func TestReadWorkbookSheetAlias(t *testing.T) {
	path := makeWorkbook(t, "1 + 1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"srv-01", "CMDB-1"},
	})
	rows, err := ReadWorkbook(path)
	if err != nil {
		t.Fatalf("ReadWorkbook: %v", err)
	}
	if len(rows) != 1 || rows[0].Label != "srv-01" {
		t.Fatalf("неверный разбор: %+v", rows)
	}
}

// TestReadWorkbookHeadersVariants: BOM, регистр и "_" в заголовках не мешают.
func TestReadWorkbookHeadersVariants(t *testing.T) {
	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"\uFEFFlabel", "cmdb_id"},
		{" srv-02 ", " CMDB-2 "},
	})
	rows, err := ReadWorkbook(path)
	if err != nil {
		t.Fatalf("ReadWorkbook: %v", err)
	}
	if len(rows) != 1 || rows[0].Label != "srv-02" || rows[0].ITSystemKey != "CMDB-2" {
		t.Fatalf("неверный разбор: %+v", rows)
	}
}

// TestReadWorkbookErrors: нет листа или нет обязательных колонок - понятная
// русская ошибка (она показывается администратору как есть).
func TestReadWorkbookErrors(t *testing.T) {
	t.Run("нет листа", func(t *testing.T) {
		path := makeWorkbook(t, "export", [][]interface{}{
			{"Label", "CMDB ID"},
			{"srv-01", "CMDB-1"},
		})
		_, err := ReadWorkbook(path)
		if err == nil || !strings.Contains(err.Error(), "нет листа") {
			t.Fatalf("ожидалась ошибка про лист, получено: %v", err)
		}
	})

	t.Run("нет колонок", func(t *testing.T) {
		path := makeWorkbook(t, "1+1", [][]interface{}{
			{"Key", "Object Type"},
			{"CMDB-1", "Host"},
		})
		_, err := ReadWorkbook(path)
		if err == nil || !strings.Contains(err.Error(), "не найдены колонки") {
			t.Fatalf("ожидалась ошибка про колонки, получено: %v", err)
		}
	})
}
