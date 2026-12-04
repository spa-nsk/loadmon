package controllers

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// itSysTestBuild собирает минимальный itSysBuild для проверки выгрузки:
// одна ВМ, один гипервизор, один аппаратный сервер и СХД с двумя LUN.
func itSysTestBuild() *itSysBuild {
	vm := itSysEquipListItem{
		Key: "vm:2", Kind: "vm", InSys: true, Name: "vm-01", Subtitle: "Виртуальная машина",
		Cluster: "K1", SiteName: "Площадка 1", RackName: "R1",
		Rows: []rackViewKV{{K: "Кластер", V: "K1"}},
	}
	host := itSysEquipListItem{
		Key: "server:1", Kind: "host", InSys: true, Name: "esx-01", Subtitle: "Гипервизор · кластер K1",
		Cluster: "K1", SiteName: "Площадка 1", RackName: "R1",
	}
	srv := itSysEquipListItem{
		Key: "server:3", Kind: "server", InSys: true, Name: "srv-01", Subtitle: "Аппаратный сервер",
		SiteName: "Площадка 2",
	}
	st := itSysEquipListItem{
		Key: "storage:10", Kind: "storage", Id: 10, Name: "STORAGE-1",
		Subtitle: "СХД · LUN: 2, 1.5 ТБ",
		Rows:     []rackViewKV{{K: "ВМ → LUN", V: "vm-01 → LUN-01 (500 ГБ)"}},
		Bindings: []stBinding{
			{Kind: "vm", Who: "vm-01", LUN: "LUN-01", Gb: 500},
			{Kind: "cluster", Who: "K1", LUN: "LUN-02", Gb: 1036},
		},
	}
	blocks := []itSysListBlock{
		{Level: 1, Title: "1. Виртуальные серверы ИТ-системы", Keys: []string{"vm:2"}},
		{Level: 2, Title: "2. Кластеры с виртуальными машинами ИТ-системы", Children: []itSysListBlock{
			{Level: 2, Title: "Кластер K1", Hint: "ВМ: vm-01", Keys: []string{"server:1"}},
		}},
		{Level: 3, Title: "3. Кластеры с гипервизорами ИТ-системы", Children: []itSysListBlock{
			{Level: 3, Title: "Кластер K1", Hint: "LUN: 1 · 1.0 ТБ", Keys: []string{"server:1"},
				Rows: []rackViewKV{{K: "LUN", V: "LUN-02 — STORAGE-1 (1.0 ТБ)"}}},
		}},
		{Level: 4, Title: "4. Оборудование ИТ-системы", Children: []itSysListBlock{
			{Level: 4, Title: "Гипервизоры ИТ-системы", Keys: []string{"server:1"}},
			{Level: 4, Title: "Аппаратные серверы", Keys: []string{"server:3"}},
			{Level: 4, Title: "СХД (LUN кластеров, ВМ, RDM и серверов)", Keys: []string{"storage:10"}},
		}},
	}
	return &itSysBuild{
		scene: itSysScene{
			SystemKey:  "CMDB-1",
			SystemName: "Тестовая ИТ-система",
			Equipment:  []itSysEquipListItem{vm, host, srv, st},
			Blocks:     blocks,
			Stats:      itSysStats{Sites: 2, Racks: 3, Servers: 1, Hosts: 1, VMs: 1, Storages: 1, Clusters: 1},
		},
	}
}

// sectionRow ищет строку листа, в колонке A которой встречается подстрока.
func sectionRow(rows [][]string, substr string) int {
	for i, r := range rows {
		if len(r) > 0 && strings.Contains(r[0], substr) {
			return i + 1 // GetRows отдаёт без пустых ячеек, поэтому ищем по A
		}
	}
	return 0
}

// TestBuildITSystemXLSX проверяет структуру книги: листы, уровни с цветными
// плашками, строки LUN и итоги по СХД.
func TestBuildITSystemXLSX(t *testing.T) {
	buf, err := buildITSystemXLSX(itSysTestBuild(), "CMDB-1", "Тестовая ИТ-система")
	if err != nil {
		t.Fatalf("buildITSystemXLSX: %v", err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("чтение XLSX: %v", err)
	}
	defer f.Close()

	wantSheets := []string{"По уровням", "СХД и LUN", "Сводка"}
	gotSheets := f.GetSheetList()
	if len(gotSheets) != len(wantSheets) {
		t.Fatalf("листы: %v", gotSheets)
	}
	for i := range wantSheets {
		if gotSheets[i] != wantSheets[i] {
			t.Fatalf("листы: %v, ожидалось %v", gotSheets, wantSheets)
		}
	}

	rows, err := f.GetRows("По уровням")
	if err != nil {
		t.Fatalf("GetRows: %v", err)
	}
	// заголовок таблицы
	if len(rows) < 6 || !strings.Contains(strings.Join(rows[4], "|"), "Объект") {
		t.Fatalf("нет шапки таблицы: %v", rows)
	}
	// все четыре уровня присутствуют
	for _, title := range []string{"1. Виртуальные серверы", "2. Кластеры с виртуальными", "3. Кластеры с гипервизорами", "4. Оборудование ИТ-системы"} {
		if sectionRow(rows, title) == 0 {
			t.Errorf("нет уровня %q", title)
		}
	}
	// ВМ, LUN кластера и СХД попали в строки
	plain := strings.Join(flatten(rows), "|")
	for _, want := range []string{"vm-01", "esx-01", "srv-01", "STORAGE-1", "LUN-02 — STORAGE-1 (1.0 ТБ)"} {
		if !strings.Contains(plain, want) {
			t.Errorf("в отчёте нет %q", want)
		}
	}

	// цвет плашки уровня 1 и 4 — как в правом списке страницы
	checkFill := func(row int, want string) {
		t.Helper()
		id, err := f.GetCellStyle("По уровням", "A"+strconv.Itoa(row))
		if err != nil {
			t.Fatalf("GetCellStyle: %v", err)
		}
		st, err := f.GetStyle(id)
		if err != nil {
			t.Fatalf("GetStyle: %v", err)
		}
		if len(st.Fill.Color) == 0 {
			t.Fatalf("строка %d без заливки", row)
		}
		if got := strings.ToUpper(st.Fill.Color[0]); got != want {
			t.Errorf("цвет строки %d = %s, ожидалось %s", row, got, want)
		}
	}
	checkFill(sectionRow(rows, "1. Виртуальные серверы"), "38BDF8")
	checkFill(sectionRow(rows, "3. Кластеры с гипервизорами"), "A78BFA")
	checkFill(sectionRow(rows, "4. Оборудование ИТ-системы"), "34D399")

	// лист СХД и LUN: привязки и итог
	luns, err := f.GetRows("СХД и LUN")
	if err != nil {
		t.Fatalf("GetRows СХД и LUN: %v", err)
	}
	lunPlain := strings.Join(flatten(luns), "|")
	for _, want := range []string{"LUN-01", "LUN-02", "Итого", "1.5 ТБ", "Кластер", "ВМ"} {
		if !strings.Contains(lunPlain, want) {
			t.Errorf("лист СХД и LUN: нет %q", want)
		}
	}
	if len(luns) != 1+3 { // шапка + 2 привязки + итог
		t.Errorf("строк на листе СХД и LUN: %d, ожидалось 4", len(luns))
	}

	// сводка: показатели и легенда
	sum, err := f.GetRows("Сводка")
	if err != nil {
		t.Fatalf("GetRows Сводка: %v", err)
	}
	sumPlain := strings.Join(flatten(sum), "|")
	for _, want := range []string{"Площадки", "Гипервизоры", "Уровень", "4. Оборудование ИТ-системы"} {
		if !strings.Contains(sumPlain, want) {
			t.Errorf("сводка: нет %q", want)
		}
	}
}

// TestBuildITSystemXLSXEmpty - система без блоков: книга всё равно строится.
func TestBuildITSystemXLSXEmpty(t *testing.T) {
	b := &itSysBuild{scene: itSysScene{SystemKey: "CMDB-2", SystemName: "Пустая", Equipment: []itSysEquipListItem{
		{Key: "server:5", Kind: "server", InSys: true, Name: "alone"},
	}}}
	buf, err := buildITSystemXLSX(b, "CMDB-2", "Пустая")
	if err != nil {
		t.Fatalf("buildITSystemXLSX: %v", err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("чтение XLSX: %v", err)
	}
	defer f.Close()
	rows, _ := f.GetRows("По уровням")
	plain := strings.Join(flatten(rows), "|")
	if !strings.Contains(plain, "Прочее") || !strings.Contains(plain, "alone") {
		t.Fatalf("нет блока «Прочее» с оборудованием: %v", plain)
	}
}

func flatten(rows [][]string) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, strings.Join(r, "|"))
	}
	return out
}
