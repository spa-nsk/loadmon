package controllers

import (
	"log"
	"net/url"
	"strconv"
	"strings"
	"time"

	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

// VCenterAlarmSyncView — представление строки синхронизации для шаблона.
type VCenterAlarmSyncView struct {
	Vcenter       string
	LastSyncText  string
	LastError     string
	ActiveCount   int
	CriticalCount int
}

// ViewVCenterAlarms показывает список сработавших алармов vCenter из
// vcenter_alarm (источник — периодическая синхронизация metrics_grpc через
// vspheremetrics.LoadVCenterAlarms). Доступ только администратору (Priv==3).
//
// Маршрут: /admin/vcenteralarms
func (this *MainController) ViewVCenterAlarms() {
	sess := this.GetSession("loadmon")
	m := sess.(models.LoadFilter).Map
	priv, _ := m["privilage"].(int)
	if priv != 3 {
		this.Redirect("/sprsrv/view2/all/0", 302)
		return
	}

	this.activeContent("admin/adminvcenteralarms")
	flash := beego.NewFlash()

	status := this.GetString("status")
	if status == "" {
		status = "red"
	}
	switch status {
	case "all", "red", "yellow", "green", "gray":
	default:
		status = "red"
	}
	active := this.GetString("active")
	if active == "" {
		active = "active"
	}
	switch active {
	case "active", "cleared", "all":
	default:
		active = "active"
	}
	vcenter := strings.TrimSpace(this.GetString("vcenter"))
	cluster := strings.TrimSpace(this.GetString("cluster"))
	search := strings.TrimSpace(this.GetString("search"))
	export := strings.ToLower(this.GetString("export"))

	this.Data["CurStatus"] = status
	this.Data["CurActive"] = active
	this.Data["CurVcenter"] = vcenter
	this.Data["CurCluster"] = cluster
	this.Data["CurSearch"] = search
	this.Data["StatusList"] = []string{"all", "red", "yellow", "green", "gray"}

	o := orm.NewOrm()

	buildQuery := func() orm.QuerySeter {
		qs := o.QueryTable("vcenter_alarm")
		if status != "all" {
			qs = qs.Filter("Status", status)
		}
		switch active {
		case "active":
			qs = qs.Filter("Active", true)
		case "cleared":
			qs = qs.Filter("Active", false)
		}
		if vcenter != "" {
			qs = qs.Filter("Vcenter", vcenter)
		}
		if cluster != "" {
			qs = qs.Filter("Cluster", cluster)
		}
		if search != "" {
			qs = qs.Filter("AlarmName__icontains", search)
		}
		return qs
	}

	// Синхронизация по vCenter — видно, когда был успешный опрос и какие ошибки.
	var syncRows []models.VCenterAlarmSync
	if _, err := o.QueryTable("vcenter_alarm_sync").OrderBy("Vcenter").All(&syncRows); err != nil {
		log.Println("ViewVCenterAlarms: sync read:", err)
	}
	syncView := make([]VCenterAlarmSyncView, 0, len(syncRows))
	for _, s := range syncRows {
		view := VCenterAlarmSyncView{Vcenter: s.Vcenter, LastError: s.LastError, ActiveCount: s.ActiveCount, CriticalCount: s.CriticalCount}
		if !s.LastSuccessAt.IsZero() {
			view.LastSyncText = s.LastSuccessAt.Format("2006-01-02 15:04:05")
		} else if !s.LastSyncAt.IsZero() {
			view.LastSyncText = s.LastSyncAt.Format("2006-01-02 15:04:05")
		}
		syncView = append(syncView, view)
	}
	this.Data["SyncRows"] = syncView

	// Строка запроса для ссылок пагинации/экспорта (без page).
	qv := url.Values{}
	qv.Set("status", status)
	qv.Set("active", active)
	if vcenter != "" {
		qv.Set("vcenter", vcenter)
	}
	if cluster != "" {
		qv.Set("cluster", cluster)
	}
	if search != "" {
		qv.Set("search", search)
	}
	this.Data["BaseQuery"] = qv.Encode()

	// Экспорт всего найденного, без постраничной нарезки.
	if export == "csv" || export == "xlsx" {
		RegisterRequest(this, LogTypeExport)
		var rows []models.VCenterAlarm
		if _, err := buildQuery().OrderBy("-Active", "-TriggeredAt").All(&rows); err != nil {
			flash.Error("Ошибка загрузки алармов для экспорта: %v", err)
			flash.Store(&this.Controller)
			return
		}
		data := make([][]string, 0, len(rows))
		for _, r := range rows {
			data = append(data, []string{
				strconv.FormatInt(r.Id, 10),
				r.Vcenter,
				r.Status,
				r.Datacenter,
				r.Cluster,
				r.EntityType,
				r.EntityName,
				r.AlarmName,
				r.AlarmDescription,
				strconv.FormatBool(r.Active),
				strconv.FormatBool(r.Acknowledged),
				formatAlarmTime(r.TriggeredAt),
				formatAlarmTime(r.LastSeen),
				formatAlarmTime(r.ClearedAt),
			})
		}
		header := []string{"Id", "vCenter", "Статус", "Датацентр", "Кластер", "Тип объекта", "Объект", "Аларм", "Описание", "Активен", "Подтверждён", "Сработал", "Последний раз", "Снят"}
		this.exportTableFile(header, data, export == "xlsx", "vcenteralarms", "Алерты vCenter", flash)
		return
	}

	RegisterRequest(this, LogTypeAdminAction)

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

	totalRecords, err := buildQuery().Count()
	if err != nil {
		log.Println("ViewVCenterAlarms: count:", err)
		flash.Error("Ошибка чтения алармов: %v", err)
		flash.Store(&this.Controller)
	}
	totalPages := int((totalRecords + int64(pageSize) - 1) / int64(pageSize))
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	offset := (page - 1) * pageSize
	var rows []models.VCenterAlarm
	if _, err := buildQuery().OrderBy("-Active", "-TriggeredAt").Limit(pageSize, offset).All(&rows); err != nil {
		log.Println("ViewVCenterAlarms: list:", err)
		flash.Error("Ошибка чтения алармов: %v", err)
		flash.Store(&this.Controller)
	}

	this.Data["Rows"] = rows
	this.Data["TotalRecords"] = totalRecords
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
	if page > 1 {
		this.Data["PrevPage"] = page - 1
	}
	if page < totalPages {
		this.Data["NextPage"] = page + 1
	}
}

func formatAlarmTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
