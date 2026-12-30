package itilliumimport

import (
	"log"
	"strings"

	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
)

// findItiliumExistingServer ищет уже существующую карточку ServerSprRecords
// для импортируемого оборудования. Раньше импортёры Итилиум смотрели только
// ServerHardware.ServerId; если у гипервизора, созданного из VMware, обратная
// связь не была заполнена (или ServerHardware отсутствовала), импорт создавал
// дубль, несмотря на совпадение имени и серийного номера.
//
// Порядок поиска:
//  1. ServerHardware.ServerId;
//  2. ServerSprRecords.HWSprId = hw.Id;
//  3. ServerSprRecords.SerialNumber (без учёта регистра, кроме ВМ Type=1);
//  4. Name / NameFQDN (без учёта регистра, кроме ВМ Type=1).
//
// При нахождении записи восстанавливает обратную связь
// ServerHardware.ServerId -> ServerSprRecords.Id.
func findItiliumExistingServer(trn orm.TxOrmer, hw *models.ServerHardware, spr *models.ServerSprRecords) (models.ServerSprRecords, bool) {
	var rec models.ServerSprRecords

	// 1. Уже есть заполненная обратная ссылка с оборудования.
	if hw.ServerId > 0 {
		rec = models.ServerSprRecords{Id: hw.ServerId}
		if err := trn.Read(&rec); err == nil && !models.IsServerSprDestroyed(&rec) {
			return rec, true
		}
	}

	// 2. Карточка сервера уже ссылается на это оборудование через HWSprId.
	if hw.Id > 0 {
		var list []models.ServerSprRecords
		if _, err := models.ServerSprQS(trn).Filter("HWSprId", hw.Id).OrderBy("Id").All(&list); err == nil {
			if got, ok := firstItiliumServer(list); ok {
				linkItiliumHardwareToServer(trn, hw, got.Id)
				return got, true
			}
		}
	}

	// 3. Совпадение по серийному номеру (самый надёжный признак после
	// названных связей). ВМ (Type=1) не подмешиваем.
	serial := strings.TrimSpace(spr.SerialNumber)
	if serial == "" {
		serial = strings.TrimSpace(hw.SerialNum)
	}
	if serial != "" {
		var list []models.ServerSprRecords
		if _, err := models.ServerSprQS(trn).
			Filter("SerialNumber__iexact", serial).
			Filter("Type__ne", 1).
			OrderBy("Id").All(&list); err == nil {
			if got, ok := firstItiliumServer(list); ok {
				linkItiliumHardwareToServer(trn, hw, got.Id)
				return got, true
			}
		}
	}

	// 4. Последний fallback — имя/полное имя (как у поиска сервера по имени
	// ПК в импорте ленточных библиотек), также без ВМ.
	for _, name := range itiliumServerNameCandidates(spr.Name, spr.NameFQDN) {
		var list []models.ServerSprRecords
		cond := orm.NewCondition().
			And("Type__ne", 1).
			AndCond(orm.NewCondition().
				Or("Name__iexact", name).
				Or("NameFQDN__iexact", name))
		if _, err := models.ServerSprQS(trn).
			SetCond(models.ExcludeDestroyedCond(cond)).
			OrderBy("Id").All(&list); err == nil {
			if got, ok := firstItiliumServer(list); ok {
				linkItiliumHardwareToServer(trn, hw, got.Id)
				return got, true
			}
		}
	}

	return models.ServerSprRecords{}, false
}

// firstItiliumServer выбирает активную запись, если среди кандидатов есть
// несколько (например, уже существующие дубли); иначе — первую.
func firstItiliumServer(list []models.ServerSprRecords) (models.ServerSprRecords, bool) {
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

// itiliumServerNameCandidates возвращает имя и FQDN, а также короткое имя до
// первой точки (аналог FindServerByPcName).
func itiliumServerNameCandidates(names ...string) []string {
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

// linkItiliumHardwareToServer восстанавливает обратную связь
// ServerHardware.ServerId -> ServerSprRecords.Id.
func linkItiliumHardwareToServer(trn orm.TxOrmer, hw *models.ServerHardware, serverId int64) {
	if hw == nil || hw.Id == 0 || serverId == 0 || hw.ServerId == serverId {
		return
	}
	hw.ServerId = serverId
	if _, err := trn.Update(hw, "ServerId"); err != nil {
		log.Printf("itilliumimport: не удалось обновить ServerHardware.ServerId (hw=%d, server=%d): %v", hw.Id, serverId, err)
	}
}
