package controllers

import (
	"encoding/json"
	"net/url"
	"sort"
	"strings"

	"loadmon/itsystem"
	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

// relatedITSystemRow — строка блока «Связанные ИТ системы» в карточке
// сервера. GroupFlag=true — ссылка на группу ИТ систем (ITSystemKey хранит
// ITSystemGroupKey); false — ссылка на ИТ систему (код CMDB-...).
type relatedITSystemRow struct {
	Id          int64  `json:"id"`
	GroupFlag   bool   `json:"groupFlag"`
	ITSystemKey string `json:"itSystemKey"`
	Name        string `json:"name"`
	FullName    string `json:"fullName"`
}

// loadITSystemGroups возвращает справочник групп ИТ систем, отсортированный
// по названию. Используется карточкой сервера и страницей справочника.
func loadITSystemGroups(o orm.Ormer) ([]models.ITSystemGroups, error) {
	var groups []models.ITSystemGroups
	if _, err := o.QueryTable(new(models.ITSystemGroups)).OrderBy("GroupName", "ITSystemGroupKey").All(&groups); err != nil {
		return nil, err
	}
	return groups, nil
}

// loadRelatedITSystemRows строит отображаемые строки ServerITSystems для
// сервера: подставляет наименование ИТ-системы из справочника Jira или
// название группы из ITSystemGroups. Неизвестный код ИТ-системы показывается
// как есть (основная форма сервера тоже разрешает ручной ввод кода).
func loadRelatedITSystemRows(o orm.Ormer, serverId int64, itSystems []models.ItSystemRecord, groups []models.ITSystemGroups) ([]relatedITSystemRow, error) {
	var recs []models.ServerITSystems
	if _, err := o.QueryTable(new(models.ServerITSystems)).
		Filter("ServerId", serverId).OrderBy("GroupFlag", "ITSystemKey").All(&recs); err != nil {
		return nil, err
	}
	itByKey := make(map[string]models.ItSystemRecord, len(itSystems))
	for _, it := range itSystems {
		if it.ObjectKey != "" {
			itByKey[it.ObjectKey] = it
		}
	}
	groupByKey := make(map[string]models.ITSystemGroups, len(groups))
	for _, g := range groups {
		groupByKey[g.ITSystemGroupKey] = g
	}
	rows := make([]relatedITSystemRow, 0, len(recs))
	for _, rec := range recs {
		row := relatedITSystemRow{Id: rec.Id, GroupFlag: rec.GroupFlag, ITSystemKey: rec.ITSystemKey}
		if rec.GroupFlag {
			if g, ok := groupByKey[rec.ITSystemKey]; ok {
				row.Name = g.GroupName
			}
		} else if it, ok := itByKey[rec.ITSystemKey]; ok {
			row.Name = it.Label
			if row.Name == "" {
				row.Name = it.ShortName
			}
			if row.Name == "" {
				row.Name = it.Name
			}
			row.FullName = it.FullName
		}
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].GroupFlag != rows[j].GroupFlag {
			return !rows[i].GroupFlag
		}
		if rows[i].Name != rows[j].Name {
			return rows[i].Name < rows[j].Name
		}
		if rows[i].ITSystemKey != rows[j].ITSystemKey {
			return rows[i].ITSystemKey < rows[j].ITSystemKey
		}
		return rows[i].Id < rows[j].Id
	})
	return rows, nil
}

type serverITSystemsSaveRequest struct {
	Id          int64  `json:"id"`
	ServerId    int64  `json:"serverId"`
	GroupFlag   bool   `json:"groupFlag"`
	ITSystemKey string `json:"itSystemKey"`
}

type serverITSystemsDeleteRequest struct {
	Id       int64 `json:"id"`
	ServerId int64 `json:"serverId"`
}

// jsonServerITSystemsError отдаёт JSON-ошибку для модальной формы блока
// «Связанные ИТ системы».
func (this *MainController) jsonServerITSystemsError(status int, msg string) {
	this.Ctx.Output.SetStatus(status)
	this.Data["json"] = map[string]interface{}{"ok": false, "error": msg}
	this.ServeJSON()
}

// SprServerITSystemsSave — добавление/изменение записи ServerITSystems из
// модальной формы карточки сервера. Страница основной формы не
// перезагружается и её поля не теряются: ответ содержит обновлённый список
// строк для таблицы блока.
//
// Маршрут: POST /sprsrv/serveritsystemssave (JSON)
func (this *MainController) SprServerITSystemsSave() {
	if !this.CanEditReference() {
		this.jsonServerITSystemsError(403, "Недостаточно прав. Требуются права редактирования справочников или администратора.")
		return
	}
	var req serverITSystemsSaveRequest
	if err := json.NewDecoder(this.Ctx.Request.Body).Decode(&req); err != nil {
		this.jsonServerITSystemsError(400, "Некорректный запрос: "+err.Error())
		return
	}
	if req.ServerId <= 0 {
		this.jsonServerITSystemsError(400, "Не указан сервер.")
		return
	}
	o := orm.NewOrm()
	var server models.ServerSprRecords
	if err := o.QueryTable(new(models.ServerSprRecords)).Filter("Id", req.ServerId).One(&server); err != nil {
		this.jsonServerITSystemsError(404, "Сервер не найден.")
		return
	}
	if models.IsServerSprDestroyed(&server) {
		this.jsonServerITSystemsError(400, "Сервер помечен к уничтожению и не редактируется.")
		return
	}

	key := strings.TrimSpace(req.ITSystemKey)
	if key == "" {
		if req.GroupFlag {
			this.jsonServerITSystemsError(400, "Не выбрана группа ИТ систем.")
		} else {
			this.jsonServerITSystemsError(400, "Не выбрана ИТ система.")
		}
		return
	}
	if req.GroupFlag {
		var group models.ITSystemGroups
		if err := o.QueryTable(new(models.ITSystemGroups)).Filter("ITSystemGroupKey", key).One(&group); err != nil {
			this.jsonServerITSystemsError(400, "Группа ИТ систем не найдена в справочнике.")
			return
		}
	}

	// Запрещаем дубли одной и той же ИТ системы/группы у сервера.
	dupQ := o.QueryTable(new(models.ServerITSystems)).
		Filter("ServerId", req.ServerId).
		Filter("GroupFlag", req.GroupFlag).
		Filter("ITSystemKey", key)
	if req.Id > 0 {
		dupQ = dupQ.Exclude("Id", req.Id)
	}
	if dupQ.Exist() {
		this.jsonServerITSystemsError(400, "Такая запись уже есть у сервера.")
		return
	}

	var rec models.ServerITSystems
	if req.Id > 0 {
		rec.Id = req.Id
		if err := o.Read(&rec); err != nil {
			this.jsonServerITSystemsError(404, "Запись связанной ИТ системы не найдена.")
			return
		}
		if rec.ServerId != req.ServerId {
			this.jsonServerITSystemsError(400, "Запись принадлежит другому серверу.")
			return
		}
		rec.GroupFlag = req.GroupFlag
		rec.ITSystemKey = key
		if _, err := o.Update(&rec, "GroupFlag", "ITSystemKey"); err != nil {
			this.jsonServerITSystemsError(500, "Не удалось сохранить запись: "+err.Error())
			return
		}
	} else {
		rec = models.ServerITSystems{ServerId: req.ServerId, GroupFlag: req.GroupFlag, ITSystemKey: key}
		if _, err := o.Insert(&rec); err != nil {
			this.jsonServerITSystemsError(500, "Не удалось добавить запись: "+err.Error())
			return
		}
	}
	RegisterRequest(this, LogTypeEditReference)

	itSystems := itsystem.ImportITSystemSpr()
	groups, err := loadITSystemGroups(o)
	if err != nil {
		this.jsonServerITSystemsError(500, "Не удалось загрузить справочник групп: "+err.Error())
		return
	}
	rows, err := loadRelatedITSystemRows(o, req.ServerId, itSystems, groups)
	if err != nil {
		this.jsonServerITSystemsError(500, "Не удалось загрузить связанные ИТ системы: "+err.Error())
		return
	}
	this.Data["json"] = map[string]interface{}{"ok": true, "rows": rows}
	this.ServeJSON()
}

// SprServerITSystemsDelete — удаление записи ServerITSystems из модальной
// формы карточки сервера.
//
// Маршрут: POST /sprsrv/serveritsystemsdelete (JSON)
func (this *MainController) SprServerITSystemsDelete() {
	if !this.CanEditReference() {
		this.jsonServerITSystemsError(403, "Недостаточно прав. Требуются права редактирования справочников или администратора.")
		return
	}
	var req serverITSystemsDeleteRequest
	if err := json.NewDecoder(this.Ctx.Request.Body).Decode(&req); err != nil {
		this.jsonServerITSystemsError(400, "Некорректный запрос: "+err.Error())
		return
	}
	if req.Id <= 0 || req.ServerId <= 0 {
		this.jsonServerITSystemsError(400, "Не указана запись или сервер.")
		return
	}
	o := orm.NewOrm()
	rec := models.ServerITSystems{Id: req.Id}
	if err := o.Read(&rec); err != nil {
		this.jsonServerITSystemsError(404, "Запись связанной ИТ системы не найдена.")
		return
	}
	if rec.ServerId != req.ServerId {
		this.jsonServerITSystemsError(400, "Запись принадлежит другому серверу.")
		return
	}
	if _, err := o.Delete(&rec); err != nil {
		this.jsonServerITSystemsError(500, "Не удалось удалить запись: "+err.Error())
		return
	}
	RegisterRequest(this, LogTypeEditReference)

	itSystems := itsystem.ImportITSystemSpr()
	groups, err := loadITSystemGroups(o)
	if err != nil {
		this.jsonServerITSystemsError(500, "Не удалось загрузить справочник групп: "+err.Error())
		return
	}
	rows, err := loadRelatedITSystemRows(o, req.ServerId, itSystems, groups)
	if err != nil {
		this.jsonServerITSystemsError(500, "Не удалось загрузить связанные ИТ системы: "+err.Error())
		return
	}
	this.Data["json"] = map[string]interface{}{"ok": true, "rows": rows}
	this.ServeJSON()
}

// SprITSystemGroupsList — список справочника «Группы ИТ систем».
// Маршрут: /sprsrv/itsystemgroupslist
func (this *MainController) SprITSystemGroupsList() {
	RegisterRequest(this, LogTypeViewReference)
	this.activeContent("sprsrv/itsystemgroupslist")
	flash := beego.NewFlash()

	o := orm.NewOrm()
	groups, err := loadITSystemGroups(o)
	if err != nil {
		flash.Error("Ошибка выборки групп ИТ систем: %v", err)
		flash.Store(&this.Controller)
		return
	}
	this.Data["CanEdit"] = this.CanEditReference()
	this.Data["Groups"] = groups
	this.Data["GroupCount"] = len(groups)
}

// SprITSystemGroupEdit — добавление/редактирование группы ИТ систем.
// Ключ ITSystemGroupKey задаётся при создании и далее не изменяется, чтобы
// не ломать ссылки в ServerITSystems; GroupName можно редактировать.
// Маршрут: /sprsrv/itsystemgroupedit?key=...
func (this *MainController) SprITSystemGroupEdit() {
	RegisterRequest(this, LogTypeViewReference)
	this.activeContent("sprsrv/itsystemgroupedit")
	flash := beego.NewFlash()
	this.Data["CanEdit"] = this.CanEditReference()
	o := orm.NewOrm()

	key := strings.TrimSpace(this.GetString("key"))
	isNew := key == ""
	var rec models.ITSystemGroups
	if !isNew {
		rec.ITSystemGroupKey = key
		if err := o.Read(&rec); err != nil {
			flash.Error("Группа ИТ систем с ключом %q не найдена: %v", key, err)
			flash.Store(&this.Controller)
			this.Redirect("/sprsrv/itsystemgroupslist", 302)
			return
		}
	}

	if this.Ctx.Input.Method() == "POST" {
		if !this.RequireEditReference() {
			this.Data["Group"] = rec
			this.Data["IsNew"] = isNew
			this.Data["OriginalKey"] = key
			return
		}
		originalKey := strings.TrimSpace(this.GetString("OriginalKey"))
		formKey := strings.TrimSpace(this.GetString("ITSystemGroupKey"))
		groupName := strings.TrimSpace(this.GetString("GroupName"))
		if groupName == "" {
			flash.Error("Наименование группы не может быть пустым.")
			flash.Store(&this.Controller)
			rec.ITSystemGroupKey = formKey
			rec.GroupName = groupName
			this.Data["Group"] = rec
			this.Data["IsNew"] = originalKey == ""
			this.Data["OriginalKey"] = originalKey
			return
		}
		if originalKey == "" {
			if formKey == "" {
				flash.Error("Ключ группы не может быть пустым.")
				flash.Store(&this.Controller)
				rec.ITSystemGroupKey = formKey
				rec.GroupName = groupName
				this.Data["Group"] = rec
				this.Data["IsNew"] = true
				this.Data["OriginalKey"] = ""
				return
			}
			if o.QueryTable(new(models.ITSystemGroups)).Filter("ITSystemGroupKey", formKey).Exist() {
				flash.Error("Группа с ключом %q уже существует.", formKey)
				flash.Store(&this.Controller)
				rec.ITSystemGroupKey = formKey
				rec.GroupName = groupName
				this.Data["Group"] = rec
				this.Data["IsNew"] = true
				this.Data["OriginalKey"] = ""
				return
			}
			rec = models.ITSystemGroups{ITSystemGroupKey: formKey, GroupName: groupName}
			// У ITSystemGroups строковый первичный ключ: beego ORM после INSERT
			// пытается получить LastInsertId, которого у PostgreSQL для такой
			// таблицы нет, и возвращает ошибку, хотя строка уже вставлена.
			// Поэтому создание выполняем обычным INSERT без LastInsertId.
			if _, err := o.Raw("INSERT INTO it_system_groups (i_t_system_group_key, group_name) VALUES (?, ?)",
				formKey, groupName).Exec(); err != nil {
				flash.Error("Ошибка создания группы: %v", err)
				flash.Store(&this.Controller)
				this.Data["Group"] = rec
				this.Data["IsNew"] = true
				this.Data["OriginalKey"] = ""
				return
			}
			RegisterRequest(this, LogTypeEditReference)
			flash.Notice("Группа ИТ систем создана.")
			flash.Store(&this.Controller)
			this.Redirect("/sprsrv/itsystemgroupedit?key="+url.QueryEscape(formKey), 302)
			return
		}
		if formKey != "" && formKey != originalKey {
			flash.Error("Ключ группы менять нельзя: на него ссылаются связанные ИТ системы.")
			flash.Store(&this.Controller)
			rec.ITSystemGroupKey = originalKey
			rec.GroupName = groupName
			this.Data["Group"] = rec
			this.Data["IsNew"] = false
			this.Data["OriginalKey"] = originalKey
			return
		}
		rec = models.ITSystemGroups{ITSystemGroupKey: originalKey}
		if err := o.Read(&rec); err != nil {
			flash.Error("Группа ИТ систем с ключом %q не найдена: %v", originalKey, err)
			flash.Store(&this.Controller)
			this.Redirect("/sprsrv/itsystemgroupslist", 302)
			return
		}
		rec.GroupName = groupName
		if _, err := o.Update(&rec, "GroupName"); err != nil {
			flash.Error("Ошибка сохранения группы: %v", err)
			flash.Store(&this.Controller)
			this.Data["Group"] = rec
			this.Data["IsNew"] = false
			this.Data["OriginalKey"] = originalKey
			return
		}
		RegisterRequest(this, LogTypeEditReference)
		flash.Notice("Группа ИТ систем сохранена.")
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupedit?key="+url.QueryEscape(originalKey), 302)
		return
	}

	this.Data["Group"] = rec
	this.Data["IsNew"] = isNew
	this.Data["OriginalKey"] = key
}

// SprITSystemGroupDelete — удаление группы ИТ систем, если на неё ещё не
// ссылаются записи ServerITSystems. Маршрут: POST /sprsrv/itsystemgroupdelete
func (this *MainController) SprITSystemGroupDelete() {
	if !this.RequireEditReference() {
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	key := strings.TrimSpace(this.GetString("ITSystemGroupKey"))
	if key == "" {
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	flash := beego.NewFlash()
	o := orm.NewOrm()
	if o.QueryTable(new(models.ServerITSystems)).Filter("GroupFlag", true).Filter("ITSystemKey", key).Exist() {
		flash.Error("Группу %q нельзя удалить: на неё ссылаются связанные ИТ системы серверов.", key)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupedit?key="+url.QueryEscape(key), 302)
		return
	}
	rec := models.ITSystemGroups{ITSystemGroupKey: key}
	if err := o.Read(&rec); err != nil {
		flash.Error("Группа ИТ систем с ключом %q не найдена: %v", key, err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	if _, err := o.Delete(&rec); err != nil {
		flash.Error("Не удалось удалить группу: %v", err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupedit?key="+url.QueryEscape(key), 302)
		return
	}
	RegisterRequest(this, LogTypeEditReference)
	flash.Notice("Группа ИТ систем удалена.")
	flash.Store(&this.Controller)
	this.Redirect("/sprsrv/itsystemgroupslist", 302)
}
