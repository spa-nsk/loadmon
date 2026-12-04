package controllers

import (
	"fmt"
	"loadmon/models"
	"loadmon/serverlinks"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	beego "github.com/beego/beego/v2/server/web"
)

// AdminImportServerSystems отображает форму загрузки xlsx-выгрузки связей
// серверов с ИТ системами (GET) и принимает загруженный файл (POST): сохраняет
// его в каталог importDir (тот же, что у остальных импортов - см.
// adminimportrackservers.go) и запускает асинхронный импорт
// serverlinks.StartImport(name, apply, userId).
//
// Формат файла: лист "1 + 1", первая строка - заголовки, колонки "Label" (имя
// сервера: models.ServerSprRecords.Name или NameFQDN) и "CMDB ID" (код
// ИТ-системы, записывается в ServerSprRecords.ITSystemKey). Зависимые поля
// карточки пересчитываются тем же кодом, что и при выборе ИТ-системы в
// /sprsrv/updatebase (itsystem.ApplyToServerSprRecord).
//
// Приём/разметка страницы и прогресс - как у /admin/importstorages
// (AJAX-опрос AdminImportServerSystemsStatus раз в секунду), плюс чекбокс
// "только проверка" (режим без записи в БД).
//
// Доступ только Priv==3.
//
// Маршрут: /admin/importserversystems
func (this *MainController) AdminImportServerSystems() {
	sess := this.GetSession("loadmon")
	m := sess.(models.LoadFilter).Map
	priv, _ := m["privilage"].(int)
	if priv != 3 {
		this.Redirect("/sprsrv/view2/all/0", 302)
		return
	}

	this.activeContent("admin/importserversystems")
	flash := beego.NewFlash()
	RegisterRequest(this, LogTypeAdminAction)

	if this.Ctx.Input.Method() == "POST" {
		_, header, err := this.GetFile("ImportFile")
		if err != nil {
			flash.Error("Не удалось получить загруженный файл: %v", err)
			flash.Store(&this.Controller)
			return
		}

		if !strings.HasSuffix(strings.ToLower(header.Filename), ".xlsx") {
			flash.Error("Ожидается файл в формате .xlsx, загружен: %s", header.Filename)
			flash.Store(&this.Controller)
			return
		}

		if err := os.MkdirAll(importDir, 0755); err != nil {
			flash.Error("Не удалось создать каталог %s: %v", importDir, err)
			flash.Store(&this.Controller)
			return
		}

		savedName := fmt.Sprintf("%s_%s", time.Now().Local().Format("20060102_150405"), sanitizeImportFileName(header.Filename))
		destination := filepath.Join(importDir, savedName)
		if err := this.SaveToFile("ImportFile", destination); err != nil {
			flash.Error("Не удалось сохранить файл %s: %v", destination, err)
			flash.Store(&this.Controller)
			return
		}

		// Чекбокс "только проверка" (DryRun=1) - разобрать и показать, что
		// изменилось бы, но не писать в БД.
		apply := this.GetString("DryRun") == ""

		var userId int64
		if uid, ok := this.Data["UserId"].(int64); ok {
			userId = uid
		}

		serverlinks.StartImport(savedName, apply, userId)

		if apply {
			flash.Notice("Файл %s загружен, обновление связей запущено - прогресс и итог см. ниже.", savedName)
		} else {
			flash.Notice("Файл %s загружен, запущена ПРОВЕРКА без сохранения - в БД ничего не записывается.", savedName)
		}
		flash.Store(&this.Controller)
		this.Redirect("/admin/importserversystems?job="+url.QueryEscape(savedName), 302)
		return
	}

	// jobId - имя файла последнего запущенного импорта: если параметр передан,
	// шаблон рисует индикатор прогресса и опрашивает статус (см. ниже).
	this.Data["JobId"] = this.GetString("job")
}

// AdminImportServerSystemsStatus отдаёт JSON-снимок прогресса ранее
// запущенного через AdminImportServerSystems импорта (параметр job - имя
// сохранённого файла). Опрашивается со страницы /admin/importserversystems
// через AJAX, пока задание не завершится; по завершении в снимок попадает
// построчный результат (serverlinks.RowResult) для таблицы отчёта.
//
// Маршрут: /admin/importserversystems/status
func (this *MainController) AdminImportServerSystemsStatus() {
	sess := this.GetSession("loadmon")
	m := sess.(models.LoadFilter).Map
	priv, _ := m["privilage"].(int)
	if priv != 3 {
		this.Data["json"] = map[string]string{"error": "доступ запрещён"}
		this.ServeJSON()
		return
	}

	jobId := this.GetString("job")
	job, ok := serverlinks.GetJob(jobId)
	if !ok {
		this.Data["json"] = map[string]string{"error": "задание не найдено"}
		this.ServeJSON()
		return
	}

	// Прогресс обязан быть свежим на каждом опросе: без этого браузер может
	// отдать закэшированный JSON и страница выглядит «замершей» (2026-12-03).
	this.Ctx.Output.Header("Cache-Control", "no-store, no-cache, must-revalidate")
	this.Ctx.Output.Header("Pragma", "no-cache")
	this.Data["json"] = job.Snapshot()
	this.ServeJSON()
}

// AdminImportServerSystemsExport выгружает построчный отчёт импорта связей
// серверов с ИТ системами в XLSX с учётом фильтров страницы.
//
// В отличие от страницы (где показывается до 1000 строк, сначала пропущенные),
// выгрузка содержит ВСЕ строки задания, подходящие под фильтр.
// Параметры: job - имя задания; status - updated|preview|unchanged|skipped|all;
// q - подстрока поиска по Label/серверу/CMDB ID/изменённым полям/причине.
// Второй лист «Сводка» - параметры задания, фильтры и счётчики по статусам.
//
// Доступ только Priv==3.
//
// Маршрут: /admin/importserversystems/export
func (this *MainController) AdminImportServerSystemsExport() {
	sess := this.GetSession("loadmon")
	m := sess.(models.LoadFilter).Map
	priv, _ := m["privilage"].(int)
	if priv != 3 {
		this.Redirect("/sprsrv/view2/all/0", 302)
		return
	}

	jobId := this.GetString("job")
	job, ok := serverlinks.GetJob(jobId)
	if !ok {
		flash := beego.NewFlash()
		flash.Error("Задание импорта %q не найдено (возможно, сервер перезапускался) - отчёт недоступен.", jobId)
		flash.Store(&this.Controller)
		this.Redirect("/admin/importserversystems", 302)
		return
	}

	filter := serverlinks.ReportFilter{
		Status: strings.TrimSpace(this.GetString("status")),
		Query:  strings.TrimSpace(this.GetString("q")),
	}
	all := job.AllRows()
	rows := serverlinks.FilterRows(all, filter)
	snap := job.Snapshot()

	meta := serverlinks.ReportMeta{
		JobID:     jobId,
		Done:      snap.Done,
		Apply:     job.Apply(),
		Err:       snap.Err,
		TotalRows: len(all),
		Filter:    filter,
	}
	buf, err := serverlinks.BuildReportXLSX(rows, meta)
	if err != nil {
		this.abortExport("Ошибка формирования XLSX: %v", err)
		return
	}

	shortName := fmt.Sprintf("import_links_%s.xlsx", time.Now().Local().Format("20060102_150405"))
	if err := os.MkdirAll("./reports", 0755); err != nil {
		this.abortExport("Не удалось создать каталог ./reports: %v", err)
		return
	}
	destination := filepath.Join("./reports", shortName)
	if err := os.WriteFile(destination, buf, 0644); err != nil {
		this.abortExport("Ошибка сохранения XLSX: %v", err)
		return
	}

	RegisterRequest(this, LogTypeAdminAction)

	this.Ctx.Output.Header("Content-Description", "File Transfer")
	this.Ctx.Output.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	this.Ctx.Output.Header("Content-Disposition", "attachment; filename=\""+shortName+"\"")
	this.Ctx.Output.Header("Expires", "0")
	this.Ctx.Output.Header("Cache-Control", "must-revalidate")
	this.Ctx.Output.Header("Pragma", "public")
	http.ServeFile(this.Ctx.Output.Context.ResponseWriter, this.Ctx.Output.Context.Request, destination)
}

// abortExport отдаёт пользователю flash-ошибку и возвращает на страницу
// импорта - используется выгрузкой отчёта при ошибках построения XLSX.
func (this *MainController) abortExport(format string, args ...interface{}) {
	flash := beego.NewFlash()
	flash.Error(format, args...)
	flash.Store(&this.Controller)
	this.Redirect("/admin/importserversystems", 302)
}
