package cmdb

import (
	"fmt"
	"strings"

	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
	oneview "github.com/spa-nsk/oneview2"
)

// findServerSprForHardwareLink ищет существующую карточку сервера для
// оборудования, если прямая ссылка ServerHardware.ServerId не заполнена.
// Аналогично поиску в импорте Итилиум (itilliumimport.findItiliumExistingServer):
// ServerId → HWSprId → SerialNumber → Name/NameFQDN. Записи ВМ (Type=1) и
// Stat=666 не участвуют. Найденная связь сразу сохраняется в
// ServerHardware.ServerId, если оборудование уже есть в БД.
func findServerSprForHardwareLink(o orm.QueryExecutor, hw *models.ServerHardware, hints models.ServerSprRecords) (models.ServerSprRecords, bool) {
	var rec models.ServerSprRecords
	if hw == nil {
		return rec, false
	}

	if hw.ServerId > 0 {
		rec = models.ServerSprRecords{Id: hw.ServerId}
		if err := o.Read(&rec); err == nil && !models.IsServerSprDestroyed(&rec) {
			return rec, true
		}
	}

	if hw.Id > 0 {
		var list []models.ServerSprRecords
		if _, err := models.ServerSprQS(o).Filter("HWSprId", hw.Id).OrderBy("Id").All(&list); err == nil {
			if got, ok := firstActiveServerSpr(list); ok {
				linkHardwareToServer(o, hw, got.Id)
				return got, true
			}
		}
	}

	serial := strings.TrimSpace(hints.SerialNumber)
	if serial == "" {
		serial = strings.TrimSpace(hw.SerialNum)
	}
	if serial != "" {
		var list []models.ServerSprRecords
		if _, err := models.ServerSprQS(o).
			Filter("SerialNumber__iexact", serial).
			Filter("Type__ne", 1).
			OrderBy("Id").All(&list); err == nil {
			if got, ok := firstActiveServerSpr(list); ok {
				linkHardwareToServer(o, hw, got.Id)
				return got, true
			}
		}
	}

	for _, name := range serverSprNameCandidates(hints.Name, hints.NameFQDN) {
		var list []models.ServerSprRecords
		cond := orm.NewCondition().
			And("Type__ne", 1).
			AndCond(orm.NewCondition().
				Or("Name__iexact", name).
				Or("NameFQDN__iexact", name))
		if _, err := models.ServerSprQS(o).
			SetCond(models.ExcludeDestroyedCond(cond)).
			OrderBy("Id").All(&list); err == nil {
			if got, ok := firstActiveServerSpr(list); ok {
				linkHardwareToServer(o, hw, got.Id)
				return got, true
			}
		}
	}

	return models.ServerSprRecords{}, false
}

func firstActiveServerSpr(list []models.ServerSprRecords) (models.ServerSprRecords, bool) {
	var fallback models.ServerSprRecords
	haveFallback := false
	for i := range list {
		if models.IsServerSprDestroyed(&list[i]) {
			continue
		}
		if !haveFallback {
			fallback = list[i]
			haveFallback = true
		}
		if list[i].Active == 1 {
			return list[i], true
		}
	}
	return fallback, haveFallback
}

func serverSprNameCandidates(names ...string) []string {
	out := make([]string, 0, len(names)*2)
	seen := make(map[string]bool)
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		key := strings.ToLower(s)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, s)
	}
	for _, name := range names {
		name = strings.TrimSpace(name)
		add(name)
		if i := strings.Index(name, "."); i > 0 {
			add(name[:i])
		}
	}
	return out
}

func linkHardwareToServer(o orm.QueryExecutor, hw *models.ServerHardware, serverId int64) {
	if hw == nil || hw.Id == 0 || serverId == 0 || hw.ServerId == serverId {
		return
	}
	hw.ServerId = serverId
	if _, err := o.Update(hw, "ServerId"); err != nil {
		fmt.Println("Ошибка обновления ServerHardware.ServerId:", hw.Id, serverId, err)
	}
}

// oneViewServerHints возвращает имя/серийник из OneView для fallback-поиска
// существующей карточки сервера.
func oneViewServerHints(srv *oneview.Server) models.ServerSprRecords {
	if srv == nil {
		return models.ServerSprRecords{}
	}
	hints := models.ServerSprRecords{
		NameFQDN:     oneview.GetHWserverNameFQDN(srv),
		SerialNumber: srv.Identity.SerialNumber,
	}
	hints.Name, _ = SplitNameFQDN(oneview.GetHWserverName(srv))
	return hints
}

// findServerSprForVM ищет существующую карточку сервера (Type=1) для
// vm_spr_record, если обратная связь VMSprRecord.ServerId не заполнена:
// ServerId → ServerSprRecords.VMSprId → имя/FQDN в том же vCenter/ЦОД/кластере.
// Нужна ночному сохранению: иначе при ServerId=0 карточка сервера не находится
// и VM пропускается/создаётся дубль.
func findServerSprForVM(o orm.QueryExecutor, vmSpr *models.VMSprRecord, hints models.ServerSprRecords) (models.ServerSprRecords, bool) {
	var rec models.ServerSprRecords
	if vmSpr == nil {
		return rec, false
	}

	if vmSpr.ServerId > 0 {
		rec = models.ServerSprRecords{Id: vmSpr.ServerId}
		if err := o.Read(&rec); err == nil && !models.IsServerSprDestroyed(&rec) && rec.Type == 1 {
			return rec, true
		}
	}

	if vmSpr.Id > 0 {
		var list []models.ServerSprRecords
		if _, err := models.ServerSprQS(o).
			Filter("VMSprId", vmSpr.Id).
			Filter("Type", 1).
			OrderBy("Id").All(&list); err == nil {
			if got, ok := firstActiveServerSpr(list); ok {
				return got, true
			}
		}
	}

	for _, name := range serverSprNameCandidates(hints.Name, hints.NameFQDN) {
		var list []models.ServerSprRecords
		cond := orm.NewCondition().
			And("Type", 1).
			AndCond(orm.NewCondition().
				Or("Name__iexact", name).
				Or("NameFQDN__iexact", name))
		// Не привязываем карточку, уже занятую другой ВМ: имя может
		// совпадать у разных ВМ в разных кластерах/после переименования.
		cond = cond.AndCond(orm.NewCondition().
			Or("VMSprId__eq", 0).
			Or("VMSprId__eq", vmSpr.Id))
		if strings.TrimSpace(hints.Vcenter) != "" {
			cond = cond.And("Vcenter", hints.Vcenter)
		}
		if strings.TrimSpace(hints.Datacenter) != "" {
			cond = cond.And("Datacenter", hints.Datacenter)
		}
		if strings.TrimSpace(hints.Cluster) != "" {
			cond = cond.And("Cluster", hints.Cluster)
		}
		if _, err := models.ServerSprQS(o).
			SetCond(models.ExcludeDestroyedCond(cond)).
			OrderBy("Id").All(&list); err == nil {
			if got, ok := firstActiveServerSpr(list); ok {
				return got, true
			}
		}
	}

	return models.ServerSprRecords{}, false
}
