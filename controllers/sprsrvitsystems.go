package controllers

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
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

// itSystemLookupMap индексирует справочник ИТ-систем по ObjectKey и Key,
// без учёта регистра и крайних пробелов. Серверные записи в разных источниках
// могут хранить как ObjectKey (CMDB-...), так и значение атрибута Key.
func itSystemLookupMap(itSystems []models.ItSystemRecord) map[string]models.ItSystemRecord {
	out := make(map[string]models.ItSystemRecord, len(itSystems)*2)
	for _, it := range itSystems {
		for _, k := range []string{it.ObjectKey, it.Key} {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			out[k] = it
			out[strings.ToLower(k)] = it
		}
	}
	return out
}

func findITSystemRecord(itByKey map[string]models.ItSystemRecord, key string) (models.ItSystemRecord, bool) {
	key = strings.TrimSpace(key)
	if key == "" {
		return models.ItSystemRecord{}, false
	}
	if it, ok := itByKey[key]; ok {
		return it, true
	}
	it, ok := itByKey[strings.ToLower(key)]
	return it, ok
}

// itSystemDisplayName выбирает человекочитаемое наименование ИТ-системы.
// В Jira-справочнике заполнены разные наборы полей: у части систем есть
// Label/ShortName, у части — только FullName/Name; поэтому перебираем все
// варианты, а при отсутствии записи в справочнике возвращаем сам код.
func itSystemDisplayName(it models.ItSystemRecord, fallbackKey string) string {
	if name := firstNonEmpty(it.Label, it.ShortName, it.Name, it.FullName, it.Key, fallbackKey); name != "" {
		return name
	}
	return strings.TrimSpace(fallbackKey)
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
	itByKey := itSystemLookupMap(itSystems)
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
		} else if it, ok := findITSystemRecord(itByKey, rec.ITSystemKey); ok {
			row.Name = itSystemDisplayName(it, rec.ITSystemKey)
			row.FullName = strings.TrimSpace(it.FullName)
			if row.FullName == row.Name {
				row.FullName = ""
			}
		} else {
			// Код не найден в справочнике (например, Jira недоступна):
			// показываем код в колонке наименования, как и в отчётах.
			row.Name = strings.TrimSpace(rec.ITSystemKey)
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

// itsystemGroupMemberRow — строка списка ИТ систем, входящих в группу
// (состав группы на странице /sprsrv/itsystemgroupedit/:id).
type itsystemGroupMemberRow struct {
	Id          int64  `json:"id"`
	ITSystemKey string `json:"itSystemKey"`
	Name        string `json:"name"`
	FullName    string `json:"fullName"`
}

// loadITSystemGroupMemberRows строит список ИТ систем группы с
// человекочитаемыми наименованиями из справочника Jira.
func loadITSystemGroupMemberRows(o orm.Ormer, groupId int64, itSystems []models.ItSystemRecord) ([]itsystemGroupMemberRow, error) {
	var recs []models.ITSystemGroupMembers
	if _, err := o.QueryTable(new(models.ITSystemGroupMembers)).
		Filter("ITSystemGroupId", groupId).OrderBy("ITSystemKey").All(&recs); err != nil {
		return nil, err
	}
	itByKey := itSystemLookupMap(itSystems)
	rows := make([]itsystemGroupMemberRow, 0, len(recs))
	for _, rec := range recs {
		row := itsystemGroupMemberRow{Id: rec.Id, ITSystemKey: rec.ITSystemKey}
		if it, ok := findITSystemRecord(itByKey, rec.ITSystemKey); ok {
			row.Name = itSystemDisplayName(it, rec.ITSystemKey)
			row.FullName = strings.TrimSpace(it.FullName)
			if row.FullName == row.Name {
				row.FullName = ""
			}
		} else {
			row.Name = strings.TrimSpace(rec.ITSystemKey)
		}
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool {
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

type itsystemGroupMemberSaveRequest struct {
	Id              int64  `json:"id"`
	ITSystemGroupId int64  `json:"itSystemGroupId"`
	ITSystemKey     string `json:"itSystemKey"`
}

type itsystemGroupMemberDeleteRequest struct {
	Id              int64 `json:"id"`
	ITSystemGroupId int64 `json:"itSystemGroupId"`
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
	} else if _, ok := itsystem.GetITSystemRec(key); !ok {
		this.jsonServerITSystemsError(400, "ИТ система не найдена в справочнике.")
		return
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

// jsonITSystemGroupMembersError отдаёт JSON-ошибку модальной формы состава
// группы ИТ систем.
func (this *MainController) jsonITSystemGroupMembersError(status int, msg string) {
	this.Ctx.Output.SetStatus(status)
	this.Data["json"] = map[string]interface{}{"ok": false, "error": msg}
	this.ServeJSON()
}

// SprITSystemGroupMemberSave — добавление/изменение ИТ системы в составе
// группы (модальная форма карточки группы, только администраторы).
// Маршрут: POST /sprsrv/itsystemgroupmembersave (JSON)
func (this *MainController) SprITSystemGroupMemberSave() {
	if !this.CanAdmin() {
		this.jsonITSystemGroupMembersError(403, "Недостаточно прав. Требуются права администратора.")
		return
	}
	var req itsystemGroupMemberSaveRequest
	if err := json.NewDecoder(this.Ctx.Request.Body).Decode(&req); err != nil {
		this.jsonITSystemGroupMembersError(400, "Некорректный запрос: "+err.Error())
		return
	}
	if req.ITSystemGroupId <= 0 {
		this.jsonITSystemGroupMembersError(400, "Не указана группа ИТ систем.")
		return
	}
	key := strings.TrimSpace(req.ITSystemKey)
	if key == "" {
		this.jsonITSystemGroupMembersError(400, "Не выбрана ИТ система.")
		return
	}
	o := orm.NewOrm()
	var group models.ITSystemGroups
	if err := o.QueryTable(new(models.ITSystemGroups)).Filter("Id", req.ITSystemGroupId).One(&group); err != nil {
		this.jsonITSystemGroupMembersError(404, "Группа ИТ систем не найдена.")
		return
	}
	if _, ok := itsystem.GetITSystemRec(key); !ok {
		this.jsonITSystemGroupMembersError(400, "ИТ система не найдена в справочнике.")
		return
	}
	dupQ := o.QueryTable(new(models.ITSystemGroupMembers)).
		Filter("ITSystemGroupId", req.ITSystemGroupId).Filter("ITSystemKey", key)
	if req.Id > 0 {
		dupQ = dupQ.Exclude("Id", req.Id)
	}
	if dupQ.Exist() {
		this.jsonITSystemGroupMembersError(400, "Такая ИТ система уже входит в группу.")
		return
	}
	var rec models.ITSystemGroupMembers
	if req.Id > 0 {
		rec.Id = req.Id
		if err := o.Read(&rec); err != nil {
			this.jsonITSystemGroupMembersError(404, "Запись состава группы не найдена.")
			return
		}
		if rec.ITSystemGroupId != req.ITSystemGroupId {
			this.jsonITSystemGroupMembersError(400, "Запись относится к другой группе.")
			return
		}
		rec.ITSystemKey = key
		if _, err := o.Update(&rec, "ITSystemKey"); err != nil {
			this.jsonITSystemGroupMembersError(500, "Не удалось сохранить запись: "+err.Error())
			return
		}
	} else {
		rec = models.ITSystemGroupMembers{ITSystemGroupId: req.ITSystemGroupId, ITSystemKey: key}
		if _, err := o.Insert(&rec); err != nil {
			this.jsonITSystemGroupMembersError(500, "Не удалось добавить запись: "+err.Error())
			return
		}
	}
	RegisterRequest(this, LogTypeEditReference)
	itSystems := itsystem.ImportITSystemSpr()
	rows, err := loadITSystemGroupMemberRows(o, req.ITSystemGroupId, itSystems)
	if err != nil {
		this.jsonITSystemGroupMembersError(500, "Не удалось загрузить состав группы: "+err.Error())
		return
	}
	this.Data["json"] = map[string]interface{}{"ok": true, "rows": rows}
	this.ServeJSON()
}

// SprITSystemGroupMemberDelete — удаление ИТ системы из состава группы
// (контекстное меню строки на странице группы, только администраторы).
// Маршрут: POST /sprsrv/itsystemgroupmemberdelete (JSON)
func (this *MainController) SprITSystemGroupMemberDelete() {
	if !this.CanAdmin() {
		this.jsonITSystemGroupMembersError(403, "Недостаточно прав. Требуются права администратора.")
		return
	}
	var req itsystemGroupMemberDeleteRequest
	if err := json.NewDecoder(this.Ctx.Request.Body).Decode(&req); err != nil {
		this.jsonITSystemGroupMembersError(400, "Некорректный запрос: "+err.Error())
		return
	}
	if req.Id <= 0 || req.ITSystemGroupId <= 0 {
		this.jsonITSystemGroupMembersError(400, "Не указана запись или группа.")
		return
	}
	o := orm.NewOrm()
	rec := models.ITSystemGroupMembers{Id: req.Id}
	if err := o.Read(&rec); err != nil {
		this.jsonITSystemGroupMembersError(404, "Запись состава группы не найдена.")
		return
	}
	if rec.ITSystemGroupId != req.ITSystemGroupId {
		this.jsonITSystemGroupMembersError(400, "Запись относится к другой группе.")
		return
	}
	if _, err := o.Delete(&rec); err != nil {
		this.jsonITSystemGroupMembersError(500, "Не удалось удалить запись: "+err.Error())
		return
	}
	RegisterRequest(this, LogTypeEditReference)
	itSystems := itsystem.ImportITSystemSpr()
	rows, err := loadITSystemGroupMemberRows(o, req.ITSystemGroupId, itSystems)
	if err != nil {
		this.jsonITSystemGroupMembersError(500, "Не удалось загрузить состав группы: "+err.Error())
		return
	}
	this.Data["json"] = map[string]interface{}{"ok": true, "rows": rows}
	this.ServeJSON()
}

// ITSystemGroupFilter — фильтр списка справочника «Группы ИТ систем».
type ITSystemGroupFilter struct {
	ITSystemGroupKey string `form:"ITSystemGroupKey"`
	GroupName        string `form:"GroupName"`
}

func defaultITSystemGroupFilter() *ITSystemGroupFilter {
	return &ITSystemGroupFilter{}
}

// SprITSystemGroupsList — список справочника «Группы ИТ систем» с фильтром и
// постраничной навигацией, как у остальных справочников (см.
// kontext/06-list-page-pattern.md).
// Маршрут: /sprsrv/itsystemgroupslist
func (this *MainController) SprITSystemGroupsList() {
	RegisterRequest(this, LogTypeViewReference)
	this.activeContent("sprsrv/itsystemgroupslist")
	flash := beego.NewFlash()

	sess := this.GetSession("loadmon")
	m := sess.(models.LoadFilter).Map
	const keyFilter = "ITSystemGroupFilter"
	filter, ok := m[keyFilter].(*ITSystemGroupFilter)
	if !ok {
		filter = defaultITSystemGroupFilter()
		m[keyFilter] = filter
	}
	page := 1
	pageSize := 50
	if this.Ctx.Input.Method() == "POST" {
		if err := this.ParseForm(filter); err != nil {
			flash.Error("Ошибка распознавания формы фильтра: %v", err)
			flash.Store(&this.Controller)
			this.Data[keyFilter] = filter
			this.Data["CanAdmin"] = this.CanAdmin()
			return
		}
		delete(m, keyFilter)
		m[keyFilter] = filter
		if p, err := strconv.Atoi(this.GetString("page")); err == nil && p > 0 {
			page = p
		}
		if sz, err := strconv.Atoi(this.GetString("pagesize")); err == nil {
			switch sz {
			case 25, 50, 100, 200:
				pageSize = sz
			}
		}
	}
	this.Data[keyFilter] = filter

	o := orm.NewOrm()
	qs := o.QueryTable(new(models.ITSystemGroups))
	if key := strings.TrimSpace(filter.ITSystemGroupKey); key != "" {
		qs = qs.Filter("ITSystemGroupKey__icontains", key)
	}
	if name := strings.TrimSpace(filter.GroupName); name != "" {
		qs = qs.Filter("GroupName__icontains", name)
	}
	totalRecords, err := qs.Count()
	if err != nil {
		flash.Error("Ошибка выборки групп ИТ систем: %v", err)
		flash.Store(&this.Controller)
		return
	}
	totalPages := int((totalRecords + int64(pageSize) - 1) / int64(pageSize))
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	offset := (page - 1) * pageSize
	var groups []models.ITSystemGroups
	if _, err := qs.OrderBy("Id").Limit(pageSize, offset).All(&groups); err != nil {
		flash.Error("Ошибка выборки групп ИТ систем: %v", err)
		flash.Store(&this.Controller)
		return
	}
	this.Data["CanAdmin"] = this.CanAdmin()
	this.Data["Groups"] = groups
	this.Data["GroupCount"] = totalRecords
	this.Data["Page"] = page
	this.Data["PageSize"] = pageSize
	this.Data["TotalPages"] = totalPages
	this.Data["PageFrom"] = int64(0)
	if totalRecords > 0 {
		this.Data["PageFrom"] = int64(offset) + 1
	}
	pageTo := int64(offset + pageSize)
	if pageTo > totalRecords {
		pageTo = totalRecords
	}
	this.Data["PageTo"] = pageTo
}

// SprITSystemGroupEdit — добавление/редактирование группы ИТ систем по Id.
// ITSystemGroupKey уникален; при его изменении ссылки в ServerITSystems
// (GroupFlag=true) обновляются в той же транзакции.
// Маршрут: /sprsrv/itsystemgroupedit/:id([0-9]+)
func (this *MainController) SprITSystemGroupEdit() {
	idStr := this.Ctx.Input.Param(":id")
	RegisterRequest(this, LogTypeViewReference)
	this.activeContent("sprsrv/itsystemgroupedit")
	this.Data["Id"] = idStr
	flash := beego.NewFlash()
	if !this.CanAdmin() {
		flash.Error("Недостаточно прав. Требуются права администратора.")
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id < 0 {
		flash.Error("Некорректный идентификатор записи: %s", idStr)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	isNew := id == 0
	o := orm.NewOrm()
	var rec models.ITSystemGroups
	if !isNew {
		if err := o.QueryTable(new(models.ITSystemGroups)).Filter("Id", id).One(&rec); err != nil {
			flash.Error("Группа ИТ систем с Id=%d не найдена: %v", id, err)
			flash.Store(&this.Controller)
			this.Redirect("/sprsrv/itsystemgroupslist", 302)
			return
		}
	}
	itSystemSpr := itsystem.ImportITSystemSpr()
	this.Data["ITSystemSpr"] = itSystemSpr
	var groupMembers []itsystemGroupMemberRow
	if !isNew {
		groupMembers, err = loadITSystemGroupMemberRows(o, id, itSystemSpr)
		if err != nil {
			flash.Error("Не удалось загрузить состав группы: %v", err)
			flash.Store(&this.Controller)
			groupMembers = nil
		}
	}
	this.Data["Group"] = rec
	this.Data["IsNew"] = isNew
	this.Data["CanAdmin"] = this.CanAdmin()
	this.Data["GroupMembers"] = groupMembers

	if this.Ctx.Input.Method() == "POST" {
		formKey := strings.TrimSpace(this.GetString("ITSystemGroupKey"))
		groupName := strings.TrimSpace(this.GetString("GroupName"))
		if formKey == "" {
			flash.Error("Ключ группы не может быть пустым.")
			flash.Store(&this.Controller)
			rec.ITSystemGroupKey = formKey
			rec.GroupName = groupName
			this.Data["Group"] = rec
			return
		}
		if groupName == "" {
			flash.Error("Наименование группы не может быть пустым.")
			flash.Store(&this.Controller)
			rec.ITSystemGroupKey = formKey
			rec.GroupName = groupName
			this.Data["Group"] = rec
			return
		}
		dupQ := o.QueryTable(new(models.ITSystemGroups)).Filter("ITSystemGroupKey", formKey)
		if !isNew {
			dupQ = dupQ.Exclude("Id", id)
		}
		if dupQ.Exist() {
			flash.Error("Группа с ключом %q уже существует.", formKey)
			flash.Store(&this.Controller)
			rec.ITSystemGroupKey = formKey
			rec.GroupName = groupName
			this.Data["Group"] = rec
			return
		}
		if isNew {
			rec = models.ITSystemGroups{ITSystemGroupKey: formKey, GroupName: groupName}
			if _, err := o.Insert(&rec); err != nil {
				flash.Error("Ошибка создания группы: %v", err)
				flash.Store(&this.Controller)
				this.Data["Group"] = rec
				return
			}
			RegisterRequest(this, LogTypeEditReference)
			flash.Notice("Группа ИТ систем создана.")
			flash.Store(&this.Controller)
			this.Redirect(fmt.Sprintf("/sprsrv/itsystemgroupedit/%d", rec.Id), 302)
			return
		}
		oldKey := rec.ITSystemGroupKey
		rec.ITSystemGroupKey = formKey
		rec.GroupName = groupName
		if oldKey != formKey {
			trn, err := o.Begin()
			if err != nil {
				flash.Error("Не удалось начать транзакцию: %v", err)
				flash.Store(&this.Controller)
				this.Data["Group"] = rec
				return
			}
			if _, err := trn.Raw("UPDATE server_it_systems SET i_t_system_key = ? WHERE group_flag = ? AND i_t_system_key = ?",
				formKey, true, oldKey).Exec(); err != nil {
				_ = trn.Rollback()
				flash.Error("Не удалось обновить связанные ИТ системы: %v", err)
				flash.Store(&this.Controller)
				this.Data["Group"] = rec
				return
			}
			if _, err := trn.Update(&rec, "ITSystemGroupKey", "GroupName"); err != nil {
				_ = trn.Rollback()
				flash.Error("Ошибка сохранения группы: %v", err)
				flash.Store(&this.Controller)
				this.Data["Group"] = rec
				return
			}
			if err := trn.Commit(); err != nil {
				flash.Error("Не удалось зафиксировать изменения: %v", err)
				flash.Store(&this.Controller)
				this.Data["Group"] = rec
				return
			}
		} else if _, err := o.Update(&rec, "ITSystemGroupKey", "GroupName"); err != nil {
			flash.Error("Ошибка сохранения группы: %v", err)
			flash.Store(&this.Controller)
			this.Data["Group"] = rec
			return
		}
		RegisterRequest(this, LogTypeEditReference)
		flash.Notice("Группа ИТ систем сохранена.")
		flash.Store(&this.Controller)
		this.Redirect(fmt.Sprintf("/sprsrv/itsystemgroupedit/%d", rec.Id), 302)
		return
	}
}

// SprITSystemGroupDelete — удаление группы ИТ систем по Id, если на неё ещё
// не ссылаются записи ServerITSystems. Маршрут:
// POST /sprsrv/itsystemgroupdelete/:id([0-9]+)
func (this *MainController) SprITSystemGroupDelete() {
	if !this.RequireAdmin() {
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	idStr := this.Ctx.Input.Param(":id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	flash := beego.NewFlash()
	o := orm.NewOrm()
	rec := models.ITSystemGroups{Id: id}
	if err := o.Read(&rec); err != nil {
		flash.Error("Группа ИТ систем с Id=%d не найдена: %v", id, err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	if o.QueryTable(new(models.ServerITSystems)).Filter("GroupFlag", true).Filter("ITSystemKey", rec.ITSystemGroupKey).Exist() {
		flash.Error("Группу %q нельзя удалить: на неё ссылаются связанные ИТ системы серверов.", rec.ITSystemGroupKey)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	trn, err := o.Begin()
	if err != nil {
		flash.Error("Не удалось начать транзакцию: %v", err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	if _, err := trn.QueryTable(new(models.ITSystemGroupMembers)).Filter("ITSystemGroupId", rec.Id).Delete(); err != nil {
		_ = trn.Rollback()
		flash.Error("Не удалось удалить состав группы: %v", err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	if _, err := trn.Delete(&rec); err != nil {
		_ = trn.Rollback()
		flash.Error("Не удалось удалить группу: %v", err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	if err := trn.Commit(); err != nil {
		flash.Error("Не удалось зафиксировать изменения: %v", err)
		flash.Store(&this.Controller)
		this.Redirect("/sprsrv/itsystemgroupslist", 302)
		return
	}
	RegisterRequest(this, LogTypeEditReference)
	flash.Notice("Группа ИТ систем удалена.")
	flash.Store(&this.Controller)
	this.Redirect("/sprsrv/itsystemgroupslist", 302)
}
