package controllers

import (
	"sort"
	"strings"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
)

// effectiveServerITSystems возвращает для каждого сервера набор ИТ систем с
// учётом:
//  1. основной ITSystemKey карточки сервера;
//  2. прямых связанных ИТ систем из ServerITSystems (GroupFlag=false);
//  3. ИТ систем, входящих в связанные группы (GroupFlag=true + состав
//     ITSystemGroupMembers).
//
// Используется отчётом /sprsrv/itsystemtagsrelated и кнопкой «Связь по
// гипервизору»: обе операции должны одинаково понимать связи сервера.
func effectiveServerITSystems(o orm.Ormer, sprs []models.ServerSprRecords) map[int64]map[string]bool {
	serverSystems := make(map[int64]map[string]bool)
	add := func(serverID int64, key string) {
		key = strings.TrimSpace(key)
		if serverID <= 0 || key == "" {
			return
		}
		if serverSystems[serverID] == nil {
			serverSystems[serverID] = map[string]bool{}
		}
		serverSystems[serverID][key] = true
	}
	if len(sprs) == 0 {
		return serverSystems
	}
	serverIDs := make([]int64, 0, len(sprs))
	for i := range sprs {
		add(sprs[i].Id, sprs[i].ITSystemKey)
		serverIDs = append(serverIDs, sprs[i].Id)
	}

	var links []models.ServerITSystems
	_, _ = o.QueryTable(new(models.ServerITSystems)).Filter("ServerId__in", serverIDs).All(&links)
	needGroups := false
	for i := range links {
		if links[i].GroupFlag {
			needGroups = true
			break
		}
	}
	groupIDByKey := map[string]int64{}
	membersByGroupID := map[int64][]string{}
	if needGroups {
		var groups []models.ITSystemGroups
		_, _ = o.QueryTable(new(models.ITSystemGroups)).All(&groups)
		for i := range groups {
			groupIDByKey[groups[i].ITSystemGroupKey] = groups[i].Id
		}
		var members []models.ITSystemGroupMembers
		_, _ = o.QueryTable(new(models.ITSystemGroupMembers)).All(&members)
		for i := range members {
			membersByGroupID[members[i].ITSystemGroupId] = append(membersByGroupID[members[i].ITSystemGroupId], members[i].ITSystemKey)
		}
	}
	for i := range links {
		l := &links[i]
		if l.GroupFlag {
			if gid, ok := groupIDByKey[strings.TrimSpace(l.ITSystemKey)]; ok {
				for _, memberKey := range membersByGroupID[gid] {
					add(l.ServerId, memberKey)
				}
			}
			continue
		}
		add(l.ServerId, l.ITSystemKey)
	}
	return serverSystems
}

// sortedEffectiveSystemsKeys — детерминированный список ключей (для логов и
// последовательного добавления связей).
func sortedEffectiveSystemsKeys(systems map[string]bool) []string {
	keys := make([]string, 0, len(systems))
	for k := range systems {
		if strings.TrimSpace(k) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}
