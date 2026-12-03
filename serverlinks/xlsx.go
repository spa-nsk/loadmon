// Package serverlinks реализует импорт связей серверов с ИТ системами из
// xlsx-выгрузки (лист "1 + 1") в справочник server_spr_records:
//   - колонка "Label" - имя сервера (models.ServerSprRecords.Name или
//     NameFQDN), регистронезависимо;
//   - колонка "CMDB ID" - код ИТ-системы (ItSystemRecord.ObjectKey, вид
//     "CMDB-2281933"), который записывается в ServerSprRecords.ITSystemKey.
//
// После установки кода ИТ-системы в карточку переносятся зависимые поля
// ровно тем же кодом, что и при выборе ИТ-системы в форме
// /sprsrv/updatebase — itsystem.ApplyToServerSprRecord (критичность,
// мониторинг, резервное копирование, ответственные, тип/лицензирование/
// вариант решения, пользователи, аллокация).
//
// Точка входа для HTTP-слоя — StartImport (async-задание с прогрессом),
// см. controllers/adminimportserversystems.go и progress.go.
package serverlinks

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// defaultSheetName - имя листа с парами "сервер ↔ ИТ система" в файле
// выгрузки (в реальном файле лист называется "1+1" без пробелов; параметр
// пользователя - "1 + 1", поэтому имена сравниваются в нормализованном виде,
// см. normSheetName).
const defaultSheetName = "1 + 1"

// Row - одна строка листа "1 + 1", приведённая к полям, которые нужны
// импорту. Дополнительные колонки (Key/Object Type/Application/Status list)
// сохраняются для отчёта и диагностики, но на логику не влияют.
type Row struct {
	Num         int    // номер строки в Excel (1-based, включая заголовок)
	Label       string // "Label" - имя сервера (Name или NameFQDN)
	ITSystemKey string // "CMDB ID" - код ИТ-системы (ItSystemRecord.ObjectKey)
	Application string // "Application" - название ИТ-системы (для отчёта)
	Status      string // "Status list" - статус КЕ в ИТ-системе (для отчёта)
}

// normSheetName приводит имя листа к сравнимому виду: нижний регистр, без
// пробелов и знака "+" - чтобы "1 + 1", "1+1" и "1 +1" считались одним листом.
func normSheetName(name string) string {
	r := strings.NewReplacer(" ", "", "\t", "", "+", "")
	return strings.ToLower(strings.TrimSpace(r.Replace(name)))
}

// pickLinkSheet выбирает лист с парами "сервер ↔ ИТ система": сначала
// точное совпадение имени defaultSheetName, затем нормализованное. Если
// подходящего листа нет - возвращает false (вызывающий код формирует
// сообщение со списком листов файла).
func pickLinkSheet(sheets []string) (string, bool) {
	for _, s := range sheets {
		if strings.TrimSpace(s) == defaultSheetName {
			return s, true
		}
	}
	want := normSheetName(defaultSheetName)
	for _, s := range sheets {
		if normSheetName(s) == want {
			return s, true
		}
	}
	return "", false
}

// normHeader нормализует заголовок колонки: убирает BOM, лишние пробелы,
// приводит к нижнему регистру и заменяет "_" на пробел (чтобы "CMDB_ID" и
// "CMDB ID" читались одинаково).
func normHeader(h string) string {
	h = strings.TrimPrefix(h, "\uFEFF")
	h = strings.ReplaceAll(h, "_", " ")
	h = strings.ToLower(strings.Join(strings.Fields(h), " "))
	return h
}

// FindColumnIndexes ищет в строке заголовков индексы нужных колонок.
// Возвращает индексы label/cmdbID и признак, что обе колонки найдены.
func FindColumnIndexes(header []string) (labelIdx, cmdbIdx int, ok bool) {
	labelIdx, cmdbIdx = -1, -1
	for i, h := range header {
		switch normHeader(h) {
		case "label":
			if labelIdx < 0 {
				labelIdx = i
			}
		case "cmdb id", "cmdbid":
			if cmdbIdx < 0 {
				cmdbIdx = i
			}
		}
	}
	return labelIdx, cmdbIdx, labelIdx >= 0 && cmdbIdx >= 0
}

// cell возвращает значение ячейки строки по индексу или пустую строку, если
// строка короче заголовка (excelize обрезает "хвостовые" пустые ячейки).
func cell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

// ReadWorkbook читает xlsx-файл path (лист "1 + 1") и возвращает непустые
// строки с заполненным Label или CMDB ID. Ошибки формулируются по-русски -
// они показываются администратору на странице импорта без доработок.
func ReadWorkbook(path string) ([]Row, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	sheet, ok := pickLinkSheet(sheets)
	if !ok {
		return nil, fmt.Errorf("в файле нет листа %q (есть листы: %s)", defaultSheetName, strings.Join(sheets, ", "))
	}

	all, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать лист %q: %v", sheet, err)
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("лист %q пуст", sheet)
	}

	labelIdx, cmdbIdx, ok := FindColumnIndexes(all[0])
	if !ok {
		return nil, fmt.Errorf("на листе %q в первой строке не найдены колонки \"Label\" и \"CMDB ID\" (найдено: %s)",
			sheet, strings.Join(all[0], ", "))
	}

	rows := make([]Row, 0, len(all)-1)
	for i, line := range all[1:] {
		r := Row{
			Num:         i + 2, // +1 заголовок, +1 к нумерации с единицы
			Label:       cell(line, labelIdx),
			ITSystemKey: cell(line, cmdbIdx),
		}
		// Application/Status list - необязательные колонки отчёта; ищем их по
		// заголовку, чтобы файл мог быть чуть шире/уже без поломки разбора.
		for _, h := range []struct {
			name string
			dst  *string
		}{
			{"application", &r.Application},
			{"status list", &r.Status},
		} {
			for idx, raw := range all[0] {
				if normHeader(raw) == h.name {
					*h.dst = cell(line, idx)
					break
				}
			}
		}
		if r.Label == "" && r.ITSystemKey == "" {
			continue
		}
		rows = append(rows, r)
	}
	return rows, nil
}
