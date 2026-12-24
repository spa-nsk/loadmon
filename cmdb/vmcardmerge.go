package cmdb

import (
	"fmt"
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
)

// VMCardMergeItem — одна карточка сервера в группе дублей одной ВМ.
type VMCardMergeItem struct {
	ID      int64
	Name    string
	Stat    int
	Active  int
	TimeMfy time.Time
	Action  string // "keep" | "demote"
}

// VMCardMerge — результат поиска/слияния дублей карточек одной ВМ.
type VMCardMerge struct {
	VMSprID      int64
	VMName       string
	UUID         string
	InstanceUUID string
	KeepID       int64
	KeepName     string
	Items        []VMCardMergeItem
	Migrated     map[string]int64 // таблица -> сколько строк перенесено на оставленную карточку
	Warnings     []string
}

// vmCardRefTables — таблицы, строки которых ссылаются на карточку сервера и
// должны переехать на оставленную карточку при её слиянии с дублями.
var vmCardRefTables = []string{
	"vm_record",
	"zabbix_host",
	"server_spr_event_log",
	"server_power_metric",
	"server_power_record",
	"server_perf_zabbix",
	"server_metric_record",
	"spr_disk_info",
}

// vmCardBusinessTables — бизнес-аллокации: их нельзя слепо складывать (сумма
// долей по серверу должна быть 100%), поэтому переносим только если у
// оставленной карточки таких записей нет.
var vmCardBusinessTables = []string{"spr_cfo_allocation", "spr_busines_allocation"}

// loadVMCardsBySprID загружает карточки сервера (Type=1), связанные с записью
// vm_spr_record, кроме помеченных к уничтожению (Stat=666).
func loadVMCardsBySprID(o orm.Ormer, vmSprID int64) ([]*models.ServerSprRecords, error) {
	var cards []*models.ServerSprRecords
	_, err := models.ServerSprQS(o).Filter("Type", 1).Filter("VMSprId", vmSprID).OrderBy("Id").All(&cards)
	return cards, err
}

// vmCardScore — «насыщенность» карточки бизнес-данными: чем больше заполнено,
// тем важнее сохранить именно её.
func vmCardScore(c *models.ServerSprRecords) int {
	n := 0
	for _, v := range []string{c.ITSystemKey, c.Owner, c.BusinessOwner, c.ITOwner, c.ProductOwner,
		c.Allocation, c.Service, c.Anotation, c.Role} {
		if strings.TrimSpace(v) != "" {
			n++
		}
	}
	return n
}

// pickVMKeeper выбирает карточку, которую оставляем: максимум бизнес-полей,
// при равенстве — та, на которую ссылается vm_spr_record.ServerId, иначе
// самая старая (cards отсортированы по Id).
func pickVMKeeper(_ orm.Ormer, cards []*models.ServerSprRecords, linkedID int64) *models.ServerSprRecords {
	best := cards[0]
	for _, c := range cards[1:] {
		switch {
		case vmCardScore(c) > vmCardScore(best):
			best = c
		case vmCardScore(c) == vmCardScore(best) && c.Id == linkedID:
			best = c
		}
	}
	return best
}

// demoteVMCards переносит ссылки с дублей на оставленную карточку и (при
// apply) помечает дубли Stat=666. Возвращает счётчики перенесённых строк по
// таблицам и предупреждения (что не удалось/не переносил).
func demoteVMCards(o orm.Ormer, keeper *models.ServerSprRecords, cards []*models.ServerSprRecords, apply bool) (map[string]int64, []string) {
	migrated := map[string]int64{}
	var warnings []string

	for _, c := range cards {
		if c == nil || c.Id == keeper.Id {
			continue
		}
		for _, table := range vmCardRefTables {
			n, err := o.QueryTable(table).Filter("ServerId", c.Id).Count()
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("карточка Id=%d: не удалось посчитать %s: %v", c.Id, table, err))
				continue
			}
			if n == 0 {
				continue
			}
			if apply {
				if _, err := o.QueryTable(table).Filter("ServerId", c.Id).Update(orm.Params{"server_id": keeper.Id}); err != nil {
					warnings = append(warnings, fmt.Sprintf("карточка Id=%d: не перенесены строки %s (%d): %v", c.Id, table, n, err))
					continue
				}
			}
			migrated[table] += n
		}
		for _, table := range vmCardBusinessTables {
			n, err := o.QueryTable(table).Filter("ServerId", c.Id).Count()
			if err != nil || n == 0 {
				continue
			}
			keeperN, _ := o.QueryTable(table).Filter("ServerId", keeper.Id).Count()
			if keeperN > 0 {
				warnings = append(warnings, fmt.Sprintf("карточка Id=%d (%q): %d записей в %s не перенесены — у оставленной Id=%d уже есть свои",
					c.Id, c.Name, n, table, keeper.Id))
				continue
			}
			if apply {
				if _, err := o.QueryTable(table).Filter("ServerId", c.Id).Update(orm.Params{"server_id": keeper.Id}); err != nil {
					warnings = append(warnings, fmt.Sprintf("карточка Id=%d: не перенесены строки %s (%d): %v", c.Id, table, n, err))
					continue
				}
			}
			migrated[table] += n
		}
		if apply {
			dup := *c
			dup.Stat = models.ServerSprStatDestroy
			dup.Time_Mfy = time.Now().Local()
			if _, err := o.Update(&dup, "Stat", "Time_Mfy"); err != nil {
				warnings = append(warnings, fmt.Sprintf("карточка Id=%d: не удалось пометить Stat=666: %v", c.Id, err))
			}
		}
	}
	return migrated, warnings
}

// MergeVMServerCards ищет карточки одной ВМ по VMSprId и сливает дубли на
// выбранную карточку: переносит ссылки vm_record/zabbix_host/журналов и метрик,
// помечает остальные Stat=666. apply=false — только подсчёт и отчёт, без
// изменений в БД. Возвращает описание группы.
func MergeVMServerCards(o orm.Ormer, vmSprID int64, apply bool) (*VMCardMerge, error) {
	cards, err := loadVMCardsBySprID(o, vmSprID)
	if err != nil {
		return nil, err
	}
	res := &VMCardMerge{VMSprID: vmSprID, Items: make([]VMCardMergeItem, 0, len(cards)), Migrated: map[string]int64{}}
	if len(cards) == 0 {
		return res, nil
	}

	var vmSpr models.VMSprRecord
	if err := o.QueryTable("vm_spr_record").Filter("Id", vmSprID).One(&vmSpr); err == nil {
		res.VMName = vmSpr.Vm_Name
		res.UUID = vmSpr.Vm_Uuid
		res.InstanceUUID = vmSpr.Vm_InstanceUuid
	}
	keeper := pickVMKeeper(o, cards, vmSpr.ServerId)
	res.KeepID = keeper.Id
	res.KeepName = keeper.Name

	for _, c := range cards {
		action := "demote"
		if c.Id == keeper.Id {
			action = "keep"
		}
		res.Items = append(res.Items, VMCardMergeItem{ID: c.Id, Name: c.Name, Stat: c.Stat, Active: c.Active,
			TimeMfy: c.Time_Mfy, Action: action})
	}

	migrated, warnings := demoteVMCards(o, keeper, cards, apply)
	res.Migrated = migrated
	res.Warnings = warnings

	if apply && vmSpr.Id > 0 && vmSpr.ServerId != keeper.Id {
		vmSpr.ServerId = keeper.Id
		if _, err := o.Update(&vmSpr, "ServerId"); err != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("vm_spr_record Id=%d: не удалось обновить ServerId=%d: %v", vmSpr.Id, keeper.Id, err))
		}
	}
	return res, nil
}
