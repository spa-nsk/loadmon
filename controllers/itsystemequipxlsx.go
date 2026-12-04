package controllers

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"loadmon/itsystem"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/xuri/excelize/v2"
)

// Цвета уровней отчёта — те же, что у правого списка в datacentersiteview.tpl:
// заголовок блока красится насыщенным цветом (белый текст), подзаголовки групп —
// светлым оттенком того же цвета.
var itSysLevelColor = map[int]string{
	1: "38BDF8", // ВМ ИТ-системы
	2: "FB923C", // кластеры с ВМ
	3: "A78BFA", // кластеры с гипервизорами и LUN
	4: "34D399", // оборудование и СХД
}

var itSysLevelTint = map[int]string{
	1: "E0F2FE",
	2: "FFEDD5",
	3: "EDE9FE",
	4: "D1FAE5",
}

// itSysXLSXHeader - колонки листа «По уровням».
var itSysXLSXHeader = []interface{}{
	"№", "Уровень", "Группа", "Объект", "Тип", "Роль / подпись", "Кластер", "Площадка", "Шкаф", "Параметры",
}

// itSysXLSXCols - число колонок листов «По уровням» и «Прочее».
const itSysXLSXCols = 10

// itSysXLSXStyles - подготовленные стили книги (создаются один раз, чтобы
// ячейки не тянули дубли стилей).
type itSysXLSXStyles struct {
	title    int
	subtitle int
	header   int
	total    int
	level    map[int]int
	group    map[int]int
}

func newItSysXLSXStyles(f *excelize.File) (*itSysXLSXStyles, error) {
	st := &itSysXLSXStyles{level: map[int]int{}, group: map[int]int{}}
	var err error
	if st.title, err = f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}}); err != nil {
		return nil, err
	}
	if st.subtitle, err = f.NewStyle(&excelize.Style{Font: &excelize.Font{Italic: true, Color: "6B7280"}}); err != nil {
		return nil, err
	}
	if st.header, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"334155"}},
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
	}); err != nil {
		return nil, err
	}
	if st.total, err = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"F1F5F9"}},
	}); err != nil {
		return nil, err
	}
	for lvl, color := range itSysLevelColor {
		if st.level[lvl], err = f.NewStyle(&excelize.Style{
			Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 12},
			Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}},
			Alignment: &excelize.Alignment{Vertical: "center"},
		}); err != nil {
			return nil, err
		}
		if st.group[lvl], err = f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true},
			Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{itSysLevelTint[lvl]}},
		}); err != nil {
			return nil, err
		}
	}
	return st, nil
}

// itSysXLSXSection пишет объединённую строку-заголовок блока/группы на всю
// ширину таблицы и красит её стилем уровня.
func itSysXLSXSection(f *excelize.File, sheet string, row int, text string, style int) error {
	start, _ := excelize.CoordinatesToCellName(1, row)
	end, _ := excelize.CoordinatesToCellName(itSysXLSXCols, row)
	if err := f.MergeCell(sheet, start, end); err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, start, text); err != nil {
		return err
	}
	return f.SetCellStyle(sheet, start, end, style)
}

// itSysKindLabel - тип записи для колонки «Тип».
func itSysKindLabel(k string) string {
	switch k {
	case "vm":
		return "ВМ"
	case "host":
		return "Гипервизор"
	case "server":
		return "Аппаратный сервер"
	case "storage":
		return "СХД"
	}
	return k
}

// itSysBindingKindLabel - вид связи LUN для листа «СХД и LUN».
func itSysBindingKindLabel(b stBinding) string {
	switch b.Kind {
	case "vm":
		if b.RDM {
			return "ВМ (RDM)"
		}
		return "ВМ"
	case "cluster":
		return "Кластер"
	case "server":
		return "Сервер"
	}
	return b.Kind
}

// itSysXLSXParams - параметры записи одной строкой: «ключ: значение; ...».
func itSysXLSXParams(it itSysEquipListItem) string {
	parts := make([]string, 0, len(it.Rows))
	for _, kv := range it.Rows {
		v := strings.TrimSpace(kv.V)
		if v == "" {
			continue
		}
		if k := strings.TrimSpace(kv.K); k != "" {
			parts = append(parts, k+": "+v)
		} else {
			parts = append(parts, v)
		}
	}
	s := strings.Join(parts, "; ")
	if len(s) > 30000 {
		s = s[:30000] + "…"
	}
	return s
}

// buildITSystemXLSX собирает книгу выгрузки оборудования ИТ-системы:
//   - «По уровням» — блоки 1–4 (цвета как в правом списке), группы-кластеры,
//     строки LUN и карточки оборудования;
//   - «СХД и LUN» — все привязки с размерами и итогами по каждой СХД;
//   - «Сводка» — показатели и легенда уровней с цветными плашками.
func buildITSystemXLSX(b *itSysBuild, key, sysName string) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	styles, err := newItSysXLSXStyles(f)
	if err != nil {
		return nil, fmt.Errorf("стили XLSX: %w", err)
	}

	items := make(map[string]itSysEquipListItem, len(b.scene.Equipment))
	for _, it := range b.scene.Equipment {
		items[it.Key] = it
	}

	sheet := "По уровням"
	idx, err := f.NewSheet(sheet)
	if err != nil {
		return nil, fmt.Errorf("лист %q: %w", sheet, err)
	}
	f.SetActiveSheet(idx)
	_ = f.DeleteSheet("Sheet1")

	_ = f.SetCellValue(sheet, "A1", "Оборудование ИТ-системы")
	_ = f.MergeCell(sheet, "A1", "J1")
	_ = f.SetCellStyle(sheet, "A1", "J1", styles.title)
	_ = f.SetCellValue(sheet, "A2", fmt.Sprintf("%s (%s)", sysName, key))
	_ = f.MergeCell(sheet, "A2", "J2")
	_ = f.SetCellStyle(sheet, "A2", "J2", styles.subtitle)
	_ = f.SetCellValue(sheet, "A3", "Сформировано: "+time.Now().Local().Format("02.01.2006 15:04"))
	_ = f.MergeCell(sheet, "A3", "J3")
	_ = f.SetCellStyle(sheet, "A3", "J3", styles.subtitle)

	const headerRow = 5
	if err := f.SetSheetRow(sheet, "A"+strconv.Itoa(headerRow), &itSysXLSXHeader); err != nil {
		return nil, fmt.Errorf("заголовок: %w", err)
	}
	_ = f.SetCellStyle(sheet, "A"+strconv.Itoa(headerRow), "J"+strconv.Itoa(headerRow), styles.header)
	_ = f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: headerRow, TopLeftCell: "A" + strconv.Itoa(headerRow+1), ActivePane: "bottomLeft"})

	row := headerRow + 1
	num := 0
	seen := map[string]bool{}
	writeItem := func(level int, group string, it itSysEquipListItem) error {
		num++
		r := []interface{}{num, level, group, it.Name, itSysKindLabel(it.Kind), it.Subtitle, it.Cluster, it.SiteName, it.RackName, itSysXLSXParams(it)}
		cell, _ := excelize.CoordinatesToCellName(1, row)
		if err := f.SetSheetRow(sheet, cell, &r); err != nil {
			return err
		}
		row++
		seen[it.Key] = true
		return nil
	}

	for _, blk := range b.scene.Blocks {
		if len(blk.Keys) == 0 && len(blk.Children) == 0 {
			continue
		}
		text := blk.Title
		if blk.Hint != "" {
			text += " — " + blk.Hint
		}
		if err := itSysXLSXSection(f, sheet, row, text, styles.level[blk.Level]); err != nil {
			return nil, err
		}
		row++
		for _, ch := range blk.Children {
			if len(ch.Keys) == 0 && len(ch.Rows) == 0 && len(ch.Children) == 0 {
				continue
			}
			gtext := ch.Title
			if ch.Hint != "" {
				gtext += " — " + ch.Hint
			}
			if err := itSysXLSXSection(f, sheet, row, gtext, styles.group[blk.Level]); err != nil {
				return nil, err
			}
			row++
			for _, kv := range ch.Rows {
				num++
				r := []interface{}{num, blk.Level, ch.Title, kv.K, "LUN", "", "", "", "", kv.V}
				cell, _ := excelize.CoordinatesToCellName(1, row)
				if err := f.SetSheetRow(sheet, cell, &r); err != nil {
					return nil, err
				}
				row++
			}
			for _, k := range ch.Keys {
				it, ok := items[k]
				if !ok {
					continue
				}
				if err := writeItem(blk.Level, ch.Title, it); err != nil {
					return nil, err
				}
			}
		}
		for _, k := range blk.Keys {
			it, ok := items[k]
			if !ok {
				continue
			}
			if err := writeItem(blk.Level, "", it); err != nil {
				return nil, err
			}
		}
	}

	// «Прочее» — записи, не попавшие ни в один блок (чтобы выгрузка не теряла данные).
	var rest []itSysEquipListItem
	for _, it := range b.scene.Equipment {
		if !seen[it.Key] {
			rest = append(rest, it)
		}
	}
	if len(rest) > 0 {
		if err := itSysXLSXSection(f, sheet, row, "Прочее (не вошло в уровни)", styles.header); err != nil {
			return nil, err
		}
		row++
		for _, it := range rest {
			if err := writeItem(0, "Прочее", it); err != nil {
				return nil, err
			}
		}
	}

	_ = f.SetColWidth(sheet, "A", "A", 6)
	_ = f.SetColWidth(sheet, "B", "B", 9)
	_ = f.SetColWidth(sheet, "C", "C", 34)
	_ = f.SetColWidth(sheet, "D", "D", 32)
	_ = f.SetColWidth(sheet, "E", "E", 18)
	_ = f.SetColWidth(sheet, "F", "F", 32)
	_ = f.SetColWidth(sheet, "G", "G", 22)
	_ = f.SetColWidth(sheet, "H", "H", 28)
	_ = f.SetColWidth(sheet, "I", "I", 22)
	_ = f.SetColWidth(sheet, "J", "J", 60)

	if err := buildItSysLunsSheet(f, b, styles); err != nil {
		return nil, err
	}
	if err := buildItSysSummarySheet(f, b, styles, key, sysName); err != nil {
		return nil, err
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("сохранение XLSX в память: %w", err)
	}
	return buf.Bytes(), nil
}

// buildItSysLunsSheet - лист «СХД и LUN»: все привязки (ВМ/RDM, кластер,
// сервер) с размером каждого LUN и итогом по каждой СХД.
func buildItSysLunsSheet(f *excelize.File, b *itSysBuild, st *itSysXLSXStyles) error {
	sheet := "СХД и LUN"
	if _, err := f.NewSheet(sheet); err != nil {
		return fmt.Errorf("лист %q: %w", sheet, err)
	}
	header := []interface{}{"СХД", "Id СХД", "Вид связи", "Кто", "LUN", "Размер, ГБ", "Размер"}
	if err := f.SetSheetRow(sheet, "A1", &header); err != nil {
		return err
	}
	_ = f.SetCellStyle(sheet, "A1", "G1", st.header)
	_ = f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})

	var storages []itSysEquipListItem
	for _, it := range b.scene.Equipment {
		if it.Kind == "storage" {
			storages = append(storages, it)
		}
	}
	sort.SliceStable(storages, func(i, j int) bool { return naturalLess(storages[i].Name, storages[j].Name) })

	row := 2
	for _, it := range storages {
		binds := append([]stBinding(nil), it.Bindings...)
		sort.SliceStable(binds, func(i, j int) bool {
			if binds[i].Kind != binds[j].Kind {
				return binds[i].Kind < binds[j].Kind
			}
			if binds[i].Who != binds[j].Who {
				return binds[i].Who < binds[j].Who
			}
			return binds[i].LUN < binds[j].LUN
		})
		name := firstNonEmpty(it.Name, fmt.Sprintf("storage-%d", it.Id))
		for _, b := range binds {
			r := []interface{}{name, it.Id, itSysBindingKindLabel(b), b.Who, b.LUN, b.Gb, itSysFormatGb(b.Gb)}
			cell, _ := excelize.CoordinatesToCellName(1, row)
			if err := f.SetSheetRow(sheet, cell, &r); err != nil {
				return err
			}
			row++
		}
		n, total := itSysStorageTotals(it.Bindings)
		r := []interface{}{name, it.Id, "Итого", fmt.Sprintf("%d LUN", n), "", total, itSysFormatGb(total)}
		first, _ := excelize.CoordinatesToCellName(1, row)
		last, _ := excelize.CoordinatesToCellName(7, row)
		if err := f.SetSheetRow(sheet, first, &r); err != nil {
			return err
		}
		_ = f.SetCellStyle(sheet, first, last, st.total)
		row++
	}

	_ = f.SetColWidth(sheet, "A", "A", 34)
	_ = f.SetColWidth(sheet, "B", "B", 9)
	_ = f.SetColWidth(sheet, "C", "C", 14)
	_ = f.SetColWidth(sheet, "D", "D", 34)
	_ = f.SetColWidth(sheet, "E", "E", 34)
	_ = f.SetColWidth(sheet, "F", "F", 12)
	_ = f.SetColWidth(sheet, "G", "G", 12)
	return nil
}

// buildItSysSummarySheet - лист «Сводка»: показатели сцены и легенда уровней
// с цветными плашками (те же цвета, что у блоков в отчёте).
func buildItSysSummarySheet(f *excelize.File, b *itSysBuild, st *itSysXLSXStyles, key, sysName string) error {
	sheet := "Сводка"
	if _, err := f.NewSheet(sheet); err != nil {
		return fmt.Errorf("лист %q: %w", sheet, err)
	}
	_ = f.SetCellValue(sheet, "A1", "Оборудование ИТ-системы — сводка")
	_ = f.MergeCell(sheet, "A1", "C1")
	_ = f.SetCellStyle(sheet, "A1", "C1", st.title)
	_ = f.SetCellValue(sheet, "A2", fmt.Sprintf("%s (%s)", sysName, key))
	_ = f.MergeCell(sheet, "A2", "C2")
	_ = f.SetCellStyle(sheet, "A2", "C2", st.subtitle)
	_ = f.SetCellValue(sheet, "A3", "Сформировано: "+time.Now().Local().Format("02.01.2006 15:04"))
	_ = f.MergeCell(sheet, "A3", "C3")
	_ = f.SetCellStyle(sheet, "A3", "C3", st.subtitle)

	stats := b.scene.Stats
	rows := [][2]interface{}{
		{"Площадки", stats.Sites},
		{"Шкафы", stats.Racks},
		{"Аппаратные серверы", stats.Servers},
		{"Гипервизоры", stats.Hosts},
		{"Виртуальные машины", stats.VMs},
		{"СХД", stats.Storages},
		{"Кластеры", stats.Clusters},
	}
	row := 5
	_ = f.SetCellValue(sheet, "A"+strconv.Itoa(row), "Показатель")
	_ = f.SetCellValue(sheet, "B"+strconv.Itoa(row), "Значение")
	_ = f.SetCellStyle(sheet, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row), st.header)
	for _, kv := range rows {
		row++
		_ = f.SetCellValue(sheet, "A"+strconv.Itoa(row), kv[0])
		_ = f.SetCellValue(sheet, "B"+strconv.Itoa(row), kv[1])
	}

	row += 2
	_ = f.SetCellValue(sheet, "A"+strconv.Itoa(row), "Уровень")
	_ = f.SetCellValue(sheet, "B"+strconv.Itoa(row), "Блок отчёта")
	_ = f.SetCellValue(sheet, "C"+strconv.Itoa(row), "Объектов")
	_ = f.SetCellStyle(sheet, "A"+strconv.Itoa(row), "C"+strconv.Itoa(row), st.header)
	for _, blk := range b.scene.Blocks {
		n := len(blk.Keys)
		for _, ch := range blk.Children {
			n += len(ch.Keys)
		}
		row++
		cellA := "A" + strconv.Itoa(row)
		_ = f.SetCellValue(sheet, cellA, blk.Level)
		if style, ok := st.level[blk.Level]; ok {
			_ = f.SetCellStyle(sheet, cellA, cellA, style)
		}
		_ = f.SetCellValue(sheet, "B"+strconv.Itoa(row), blk.Title)
		_ = f.SetCellValue(sheet, "C"+strconv.Itoa(row), n)
	}

	_ = f.SetColWidth(sheet, "A", "A", 14)
	_ = f.SetColWidth(sheet, "B", "B", 56)
	_ = f.SetColWidth(sheet, "C", "C", 12)
	return nil
}

// SprITSystemEquipViewExport выгружает оборудование ИТ-системы в XLSX:
// «По уровням» (блоки 1–4 с цветами правого списка), «СХД и LUN» (привязки с
// размерами и итогами) и «Сводка» с легендой уровней.
//
// Маршрут: /sprsrv/itsystemequipview/export?ITSystemKey=...
func (this *MainController) SprITSystemEquipViewExport() {
	RegisterRequest(this, LogTypeViewLoadTable)

	key := strings.TrimSpace(this.GetString("ITSystemKey"))
	if key == "" {
		flash := beego.NewFlash()
		flash.Error("Не выбрана ИТ-система для выгрузки")
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemequipview", 302)
		return
	}

	sysName := key
	if rec, ok := itsystem.GetITSystemRec(key); ok {
		sysName = firstNonEmpty(rec.Label, rec.FullName, rec.ObjectKey, key)
	}

	b, err := buildITSystemEquipView(orm.NewOrm(), key, sysName)
	if err != nil || b == nil || len(b.scene.Equipment) == 0 {
		flash := beego.NewFlash()
		if err != nil {
			flash.Error("Ошибка построения данных ИТ-системы: %v", err)
		} else {
			flash.Notice("Для ИТ-системы %s не найдено оборудования для выгрузки", key)
		}
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemequipview?ITSystemKey="+url.QueryEscape(key), 302)
		return
	}

	buf, err := buildITSystemXLSX(b, key, sysName)
	if err != nil {
		flash := beego.NewFlash()
		flash.Error("Ошибка формирования XLSX: %v", err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemequipview?ITSystemKey="+url.QueryEscape(key), 302)
		return
	}

	shortName := fmt.Sprintf("itsystem_%s_%s.xlsx", sanitizeImportFileName(key), time.Now().Local().Format("20060102_150405"))
	if err := os.MkdirAll("./reports", 0755); err != nil {
		flash := beego.NewFlash()
		flash.Error("Не удалось создать каталог ./reports: %v", err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemequipview?ITSystemKey="+url.QueryEscape(key), 302)
		return
	}
	destination := filepath.Join("./reports", shortName)
	if err := os.WriteFile(destination, buf, 0644); err != nil {
		flash := beego.NewFlash()
		flash.Error("Ошибка сохранения XLSX: %v", err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemequipview?ITSystemKey="+url.QueryEscape(key), 302)
		return
	}

	this.Ctx.Output.Header("Content-Description", "File Transfer")
	this.Ctx.Output.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	this.Ctx.Output.Header("Content-Disposition", "attachment; filename=\""+shortName+"\"")
	this.Ctx.Output.Header("Expires", "0")
	this.Ctx.Output.Header("Cache-Control", "must-revalidate")
	this.Ctx.Output.Header("Pragma", "public")
	http.ServeFile(this.Ctx.Output.Context.ResponseWriter, this.Ctx.Output.Context.Request, destination)
}
