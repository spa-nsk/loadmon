package controllers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"loadmon/itilliumimport"
	"loadmon/models"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/xuri/excelize/v2"
)

// Кэш последнего результата проверки: фильтры/пагинация/экспорт не должны
// повторно дёргать Итилиум API. Кнопка «Проверить заново» (run=1) обновляет кэш.
var adminLocationCheckCache struct {
	sync.RWMutex
	result *itilliumimport.CULocationCheckResult
}

func getAdminLocationCheckResult() *itilliumimport.CULocationCheckResult {
	adminLocationCheckCache.RLock()
	defer adminLocationCheckCache.RUnlock()
	return adminLocationCheckCache.result
}

func setAdminLocationCheckResult(res *itilliumimport.CULocationCheckResult) {
	adminLocationCheckCache.Lock()
	adminLocationCheckCache.result = res
	adminLocationCheckCache.Unlock()
}

// AdminCheckItiliumLocations — проверка через getCU Итилиум полей
// «Местоположение» (where) и «Размещение» (linksUnit) для всех классов
// оборудования, которые участвуют в импорте. Доступ только Priv==3.
//
// Маршрут: /admin/checkitiliumlocations
func (this *MainController) AdminCheckItiliumLocations() {
	sess := this.GetSession("loadmon")
	m := sess.(models.LoadFilter).Map
	priv, _ := m["privilage"].(int)
	if priv != 3 {
		this.Redirect("/sprsrv/view2/all/0", 302)
		return
	}

	this.activeContent("admin/checkitiliumlocations")
	flash := beego.NewFlash()
	RegisterRequest(this, LogTypeAdminAction)

	classes := itilliumimport.CULocationCheckClasses()
	this.Data["Classes"] = classes

	classFilter := strings.TrimSpace(this.GetString("cuclass"))
	if classFilter == "" {
		classFilter = "all"
	}
	stateFilter := strings.TrimSpace(this.GetString("state"))
	if stateFilter == "" {
		if this.GetString("showall") == "1" {
			stateFilter = "all"
		} else {
			stateFilter = "problems"
		}
	}
	statusFilter := strings.TrimSpace(this.GetString("status"))
	searchFilter := strings.TrimSpace(this.GetString("q"))
	running := this.GetString("run") == "1"
	export := this.GetString("export") == "xlsx"

	this.Data["CurClass"] = classFilter
	this.Data["CurState"] = stateFilter
	this.Data["StatusFilter"] = statusFilter
	this.Data["SearchFilter"] = searchFilter
	this.Data["Run"] = running
	this.Data["Page"] = 1
	this.Data["PageSize"] = 50
	this.Data["TotalPages"] = 1
	this.Data["TotalRecords"] = 0
	this.Data["PageFrom"] = 0
	this.Data["PageTo"] = 0

	res := getAdminLocationCheckResult()
	if running || (export && res == nil) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		fresh, err := itilliumimport.CheckCULocations(ctx)
		cancel()
		if err != nil {
			log.Printf("AdminCheckItiliumLocations: %v", err)
			flash.Error("Не удалось выполнить проверку через Итилиум API: %v", err)
			setAdminLocationCheckResult(nil)
			res = nil
		} else {
			setAdminLocationCheckResult(fresh)
			res = fresh
		}
	}
	this.Data["HasResult"] = res != nil
	this.Data["Result"] = res

	if export {
		if res == nil {
			flash.Error("Сначала выполните проверку через Итилиум API.")
			flash.Store(&this.Controller)
			this.Redirect("/admin/checkitiliumlocations", 302)
			return
		}
		rows := filterCULocationRows(res.Rows, classFilter, stateFilter, statusFilter, searchFilter)
		if len(rows) == 0 {
			flash.Notice("Нет строк для экспорта по выбранным фильтрам.")
			flash.Store(&this.Controller)
			this.Redirect("/admin/checkitiliumlocations", 302)
			return
		}
		ExportCULocationCheckXLSX(this, flash, res, rows)
		return
	}

	if res == nil {
		flash.Store(&this.Controller)
		return
	}

	rows := filterCULocationRows(res.Rows, classFilter, stateFilter, statusFilter, searchFilter)
	pageSize, _ := strconv.Atoi(this.GetString("pagesize"))
	switch pageSize {
	case 25, 50, 100, 200:
	default:
		pageSize = 50
	}
	page, _ := strconv.Atoi(this.GetString("page"))
	if page < 1 {
		page = 1
	}
	total := len(rows)
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	from := (page - 1) * pageSize
	to := from + pageSize
	if from > total {
		from = total
	}
	if to > total {
		to = total
	}
	pageRows := rows[from:to]
	pageFrom, pageTo := 0, 0
	if total > 0 {
		pageFrom, pageTo = from+1, to
	}

	this.Data["Rows"] = pageRows
	this.Data["TotalRecords"] = total
	this.Data["Page"] = page
	this.Data["PageSize"] = pageSize
	this.Data["TotalPages"] = totalPages
	this.Data["PageFrom"] = pageFrom
	this.Data["PageTo"] = pageTo
	this.Data["ShownRows"] = len(pageRows)
	flash.Store(&this.Controller)
}

func cuLocationSearchText(row itilliumimport.CULocationCheckRow) string {
	parts := []string{
		row.ClassName, strconv.Itoa(row.CUClass), row.Status, row.Key, row.Name,
		row.Where, row.Placement, row.Note,
		strings.Join(row.Errors, " "), strings.Join(row.Warnings, " "),
	}
	return strings.ToLower(strings.Join(parts, " \x00 "))
}

// cuLocationRowCategory — категория строки для фильтра state; совпадает с
// правилами подсчёта в CULocationCheckResult/ClassSummary.
func cuLocationRowCategory(row itilliumimport.CULocationCheckRow) string {
	switch {
	case row.Skipped:
		return "skipped"
	case len(row.Errors) > 0:
		return "errors"
	case len(row.Warnings) > 0:
		return "warnings"
	default:
		return "ok"
	}
}

func filterCULocationRows(rows []itilliumimport.CULocationCheckRow, classFilter, stateFilter, statusFilter, searchFilter string) []itilliumimport.CULocationCheckRow {
	searchFilter = strings.ToLower(strings.TrimSpace(searchFilter))
	statusFilter = strings.ToLower(strings.TrimSpace(statusFilter))
	out := make([]itilliumimport.CULocationCheckRow, 0, len(rows))
	for _, row := range rows {
		if classFilter != "" && classFilter != "all" && strconv.Itoa(row.CUClass) != classFilter {
			continue
		}
		if statusFilter != "" && !strings.Contains(strings.ToLower(row.Status), statusFilter) {
			continue
		}
		if searchFilter != "" && !strings.Contains(cuLocationSearchText(row), searchFilter) {
			continue
		}
		switch stateFilter {
		case "", "all":
		case "problems":
			if len(row.Errors) == 0 && len(row.Warnings) == 0 {
				continue
			}
		case "errors":
			if len(row.Errors) == 0 {
				continue
			}
		case "warnings":
			if len(row.Errors) > 0 || len(row.Warnings) == 0 {
				continue
			}
		case "skipped":
			if !row.Skipped {
				continue
			}
		case "ok":
			if cuLocationRowCategory(row) != "ok" {
				continue
			}
		}
		out = append(out, row)
	}
	return out
}

func cuLocationResultLabel(row itilliumimport.CULocationCheckRow) string {
	switch cuLocationRowCategory(row) {
	case "skipped":
		return "Пропуск"
	case "errors":
		return "Ошибка"
	case "warnings":
		return "Предупреждение"
	default:
		return "OK"
	}
}

func cuLocationCheckClassLabel(cuClass int) string {
	name := ""
	for _, c := range itilliumimport.CULocationCheckClasses() {
		if c.CUClass == cuClass {
			name = c.ClassName
			break
		}
	}
	if name == "" {
		return strconv.Itoa(cuClass)
	}
	return fmt.Sprintf("%d — %s", cuClass, name)
}

// ExportCULocationCheckXLSX — выгрузка ВСЕХ строк, прошедших текущие
// фильтры (не только текущей страницы), и сводки по классам.
func ExportCULocationCheckXLSX(this *MainController, flash *beego.FlashData, res *itilliumimport.CULocationCheckResult, rows []itilliumimport.CULocationCheckRow) {
	if len(rows) == 0 {
		flash.Notice("Нет строк для экспорта.")
		flash.Store(&this.Controller)
		return
	}
	crt := time.Now().Local()
	shortName := fmt.Sprintf("checkitiliumlocations_%02d_%02d_%04d_%02d_%02d_%02d_%d.xlsx",
		crt.Day(), crt.Month(), crt.Year(), crt.Hour(), crt.Minute(), crt.Second(), crt.UnixNano())
	if err := os.MkdirAll("./reports", 0755); err != nil {
		flash.Error("Не удалось создать каталог reports: %v", err)
		flash.Store(&this.Controller)
		return
	}
	destination := "./reports/" + shortName
	file := excelize.NewFile()
	if file == nil {
		flash.Error("Ошибка создания XLSX файла: %s", destination)
		flash.Store(&this.Controller)
		return
	}
	sheet := "Проверка"
	if err := file.SetSheetName("Sheet1", sheet); err != nil {
		flash.Error("Ошибка подготовки листа XLSX: %v", err)
		flash.Store(&this.Controller)
		file.Close()
		return
	}
	header := []string{"Тип оборудования", "Код КЕ", "Статус", "Тех. номер / ключ", "Наименование",
		"Местоположение (Итилиум)", "Размещение (Итилиум)", "Результат", "Ошибки", "Предупреждения", "Примечание"}
	cell, _ := excelize.CoordinatesToCellName(1, 1)
	if err := file.SetSheetRow(sheet, cell, &header); err != nil {
		flash.Error("Ошибка записи заголовка XLSX: %v", err)
		flash.Store(&this.Controller)
		file.Close()
		return
	}
	for i, r := range rows {
		row := []string{
			r.ClassName, strconv.Itoa(r.CUClass), r.Status, r.Key, r.Name, r.Where, r.Placement,
			cuLocationResultLabel(r), strings.Join(r.Errors, "; "), strings.Join(r.Warnings, "; "), r.Note,
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := file.SetSheetRow(sheet, cell, &row); err != nil {
			flash.Error("Ошибка записи строки XLSX: %v", err)
			flash.Store(&this.Controller)
			file.Close()
			return
		}
	}
	_ = file.SetColWidth(sheet, "A", "K", 24)

	summary := "Сводка"
	if _, err := file.NewSheet(summary); err != nil {
		flash.Error("Ошибка создания листа «Сводка»: %v", err)
		flash.Store(&this.Controller)
		file.Close()
		return
	}
	sh := []string{"Класс КЕ", "Всего", "Ошибки", "Предупреждения", "Без замечаний", "Пропущено", "Ошибка запроса"}
	cell, _ = excelize.CoordinatesToCellName(1, 1)
	if err := file.SetSheetRow(summary, cell, &sh); err != nil {
		flash.Error("Ошибка записи шапки сводки XLSX: %v", err)
		flash.Store(&this.Controller)
		file.Close()
		return
	}
	for i, cs := range res.Classes {
		srow := []string{
			cuLocationCheckClassLabel(cs.CUClass), strconv.Itoa(cs.Total), strconv.Itoa(cs.RowsWithErrors),
			strconv.Itoa(cs.RowsWithWarnings), strconv.Itoa(cs.RowsOK), strconv.Itoa(cs.RowsSkipped), cs.FetchError,
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := file.SetSheetRow(summary, cell, &srow); err != nil {
			flash.Error("Ошибка записи строки сводки XLSX: %v", err)
			flash.Store(&this.Controller)
			file.Close()
			return
		}
	}
	_ = file.SetColWidth(summary, "A", "G", 24)
	if err := file.SaveAs(destination); err != nil {
		flash.Error("Ошибка сохранения XLSX: %v", err)
		flash.Store(&this.Controller)
		file.Close()
		return
	}
	_ = file.Close()
	fileInfo, err := os.Stat(destination)
	if err != nil {
		flash.Error("Ошибка получения данных XLSX: %v", err)
		flash.Store(&this.Controller)
		return
	}
	this.Ctx.Output.Header("Content-Description", "File Transfer")
	this.Ctx.Output.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	this.Ctx.Output.Header("Content-Disposition", "attachment; filename=\""+shortName+"\"")
	this.Ctx.Output.Header("Expires", "0")
	this.Ctx.Output.Header("Cache-Control", "must-revalidate")
	this.Ctx.Output.Header("Pragma", "public")
	this.Ctx.Output.Header("Content-Length", fmt.Sprint(fileInfo.Size()))
	http.ServeFile(this.Ctx.Output.Context.ResponseWriter, this.Ctx.Output.Context.Request, destination)
}
