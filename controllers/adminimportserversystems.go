package controllers

import (
	"fmt"
	"loadmon/models"
	"loadmon/serverlinks"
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
