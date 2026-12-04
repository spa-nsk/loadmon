package serverlinks

import (
	"fmt"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// ReportMeta - параметры задания и фильтра для листа «Сводка» выгрузки отчёта.
type ReportMeta struct {
	JobID       string
	Done        bool
	Apply       bool
	Err         string
	TotalRows   int // строк в отчёте всего (без фильтра)
	Filter      ReportFilter
	GeneratedAt time.Time
}

// reportXLSXHeader - заголовок листа «Отчёт».
var reportXLSXHeader = []interface{}{
	"Строка", "Label", "CMDB ID", "Сервер", "Карточек", "Id сервера", "Сопоставлено по",
	"Код ИТ-системы найден", "Результат", "Изменённые поля", "Причина / сообщение",
}

// reportXLSXLastColumn - последняя колонка листа «Отчёт» (для автофильтра,
// жирной шапки и ширин). Менять вместе с reportXLSXHeader.
const reportXLSXLastColumn = "K"

// BuildReportXLSX собирает xlsx-файл отчёта импорта связей серверов с ИТ
// системами: лист «Отчёт» (все переданные строки + автофильтр и закреплённая
// шапка) и лист «Сводка» (параметры задания, фильтры, счётчики по статусам).
//
// Вынесено из контроллера, чтобы можно было тестировать содержимое файла без
// HTTP-контекста (см. report_xlsx_test.go). Фильтрация выполняется вызывающим
// кодом через FilterRows - сюда приходят уже отфильтрованные строки.
func BuildReportXLSX(rows []RowResult, meta ReportMeta) ([]byte, error) {
	file := excelize.NewFile()
	defer file.Close()

	sheet := "Отчёт"
	index, err := file.NewSheet(sheet)
	if err != nil {
		return nil, fmt.Errorf("создание листа %q: %w", sheet, err)
	}
	file.SetActiveSheet(index)
	// Лист по умолчанию (Sheet1) в выгрузке не нужен.
	_ = file.DeleteSheet("Sheet1")

	if err := file.SetSheetRow(sheet, "A1", &reportXLSXHeader); err != nil {
		return nil, fmt.Errorf("заголовок отчёта: %w", err)
	}
	if bold, e := file.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}}); e == nil {
		_ = file.SetCellStyle(sheet, "A1", reportXLSXLastColumn+"1", bold)
	}
	// Закрепляем шапку и включаем автофильтр Excel по всем колонкам - отчёт
	// выгружается с фильтрами страницы, но дальше в Excel его удобно дофильтровать.
	_ = file.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	_ = file.AutoFilter(sheet, fmt.Sprintf("A1:%s%d", reportXLSXLastColumn, len(rows)+1), nil)

	for i, r := range rows {
		itsysFound := "нет"
		if r.ITSystemOK {
			itsysFound = "да"
		}
		// Для старых заданий (до появления ServerCount) считаем одну карточку.
		cards := r.ServerCount
		if cards == 0 && r.ServerName != "" {
			cards = 1
		}
		row := []interface{}{
			r.Row,
			r.Label,
			r.ITSystemID,
			r.ServerName,
			cards,
			r.ServerId,
			r.MatchField,
			itsysFound,
			StatusLabel(r.Status),
			strings.Join(r.Changed, ", "),
			r.Message,
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := file.SetSheetRow(sheet, cell, &row); err != nil {
			return nil, fmt.Errorf("строка %d отчёта: %w", i+2, err)
		}
	}

	summary := "Сводка"
	if _, err := file.NewSheet(summary); err != nil {
		return nil, fmt.Errorf("создание листа %q: %w", summary, err)
	}

	statusFilter := meta.Filter.Status
	if statusFilter == "" {
		statusFilter = "all"
	}
	queryFilter := meta.Filter.Query
	if queryFilter == "" {
		queryFilter = "—"
	}
	doneText := "нет (задание ещё выполняется)"
	if meta.Done {
		doneText = "да"
	}
	modeText := "проверка без записи"
	if meta.Apply {
		modeText = "запись в БД"
	}
	counts := CountByStatus(rows)
	generatedAt := meta.GeneratedAt
	if generatedAt.IsZero() {
		generatedAt = time.Now().Local()
	}

	summaryRows := [][]interface{}{
		{"Импорт связей серверов и ИТ систем"},
		{"Задание", meta.JobID},
		{"Сформирован", generatedAt.Local().Format("02.01.2006 15:04:05")},
		{"Задание завершено", doneText},
		{"Режим", modeText},
		{"Фильтр по результату", statusFilter},
		{"Поиск", queryFilter},
		{"Строк в отчёте всего", meta.TotalRows},
		{"Попало в выгрузку", len(rows)},
		{"", ""},
		{"Итого по статусам в выгрузке", ""},
		{"обновлено", counts[StatusUpdated]},
		{"будет обновлено", counts[StatusPreview]},
		{"без изменений", counts[StatusUnchanged]},
		{"пропущено", counts[StatusSkipped]},
	}
	if meta.Err != "" {
		summaryRows = append(summaryRows, []interface{}{"Ошибка задания", meta.Err})
	}
	for i, r := range summaryRows {
		row := r
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := file.SetSheetRow(summary, cell, &row); err != nil {
			return nil, fmt.Errorf("строка %d сводки: %w", i+1, err)
		}
	}
	if bold, e := file.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}}); e == nil {
		_ = file.SetCellStyle(summary, "A1", "B1", bold)
		_ = file.SetCellStyle(summary, "A11", "B11", bold)
	}
	_ = file.SetColWidth(sheet, "A", "C", 12)
	_ = file.SetColWidth(sheet, "D", "G", 22)
	_ = file.SetColWidth(sheet, "H", reportXLSXLastColumn, 40)

	buf, err := file.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("сохранение xlsx в память: %w", err)
	}
	return buf.Bytes(), nil
}
