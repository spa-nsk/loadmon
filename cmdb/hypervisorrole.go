package cmdb

import (
	"strings"

	oneview "github.com/spa-nsk/oneview2"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

// serverRecordIsESXi сообщает, что запись сервера описывает гипервизор ESXi.
// Приоритет у данных VMware: сохранённая ServerSprRecords.OS обновляется из
// vSphere (ProductFullName), а OneView часто отдаёт пустую/Unknown/кодовую ОС.
// Поэтому OneView OperatingSystem/HostOsType используется только как fallback,
// если сохранённая ОС записи пустая или неизвестная. Это не даёт устаревшей/
// пустой ОС OneView перевести гипервизор в физический сервер и стереть его
// размещение.
func serverRecordIsESXi(srv *models.ServerSprRecords, ov *oneview.Server) bool {
	osName := serverRecordPriorityOS(srv, ov)
	return osName != "" && strings.Contains(strings.ToUpper(osName), "ESXI")
}

// serverRecordExplicitlyNonESXi сообщает, что есть явное доказательство
// не-ESXi роли (сохранённая ОС VMware или, при её отсутствии, ОС OneView).
// Пустые/Unknown/«не указано»/числовые значения доказательством не являются
// и не должны приводить к демоции Type=2→0.
func serverRecordExplicitlyNonESXi(srv *models.ServerSprRecords, ov *oneview.Server) bool {
	osName := serverRecordPriorityOS(srv, ov)
	return osName != "" && !strings.Contains(strings.ToUpper(osName), "ESXI")
}

// serverRecordPriorityOS возвращает ОС по приоритету источников: сохранённая
// ServerSprRecords.OS (её ведёт VMware) -> OperatingSystem OneView ->
// HostOsType OneView. Пустые/неизвестные/кодовые значения пропускаются.
func serverRecordPriorityOS(srv *models.ServerSprRecords, ov *oneview.Server) string {
	if srv != nil {
		if osName := meaningfulServerOS(srv.OS); osName != "" {
			return osName
		}
	}
	if ov != nil {
		for _, osName := range []string{ov.Identity.OperatingSystem, ov.Identity.HostOsType} {
			if osName = meaningfulServerOS(osName); osName != "" {
				return osName
			}
		}
	}
	return ""
}

// meaningfulServerOS отбрасывает пустые/неизвестные/кодовые значения ОС
// OneView. Числовые значения вроде "12" - это числовой код типа ОС, а не
// название; по нему нельзя судить о роли сервера.
func meaningfulServerOS(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	switch strings.ToLower(value) {
	case "unknown", "other", "unspecified", "not specified", "not available", "n/a", "none", "no os",
		"не указано", "неизвестно", "не определено", "не определен", "нет данных", "не применимо":
		return ""
	}
	numeric := true
	for _, r := range value {
		if r < '0' || r > '9' {
			numeric = false
			break
		}
	}
	if numeric {
		return ""
	}
	return value
}

// findHostForOneViewServer ищет хост в пуле vSphere для сервера OneView.
// Сначала проверяются оба серийных номера OneView (обычный и виртуальный -
// у части blade-хостов vSphere отдаёт виртуальный SN), затем, при
// необходимости, имя хоста. Поиск по имени нужен для ESXi, у которых
// серийный номер OneView и vSphere не совпал (в том числе одиночных хостов).
func findHostForOneViewServer(infra *vsphere.VMInfrastructure, srv *oneview.Server, srvRec *models.ServerSprRecords, allowNameLookup bool) *vsphere.HostInfo {
	if infra == nil || srv == nil {
		return nil
	}
	for _, sn := range []string{srv.Identity.SerialNumber, srv.Identity.VirtualSerialNumber} {
		sn = strings.TrimSpace(sn)
		if sn == "" {
			continue
		}
		if hs, ok := infra.HostBySNMapList.Get(sn); ok && hs != nil {
			return hs
		}
	}
	if !allowNameLookup {
		return nil
	}
	names := make([]string, 0, 8)
	addName := func(n string) {
		n = strings.TrimSpace(n)
		if n == "" {
			return
		}
		names = append(names, n)
		if i := strings.Index(n, "."); i > 0 {
			names = append(names, n[:i])
		}
	}
	addName(srv.Identity.Name)
	addName(srv.Identity.ServerName)
	addName(srv.Identity.MpHostName)
	// Те же имена, что использует импорт OneView (с очисткой префикса
	// ILO-/серийного номера).
	addName(oneview.GetHWserverName(srv))
	addName(oneview.GetHWserverNameFQDN(srv))
	if srvRec != nil {
		addName(srvRec.Name)
		addName(srvRec.NameFQDN)
	}
	if len(names) == 0 {
		return nil
	}
	var matched *vsphere.HostInfo
	for _, key := range infra.HostMapList.Keys() {
		hs, ok := infra.HostMapList.Get(key)
		if !ok || hs == nil {
			continue
		}
		hostNames := []string{hs.Name}
		if i := strings.Index(hs.Name, "."); i > 0 {
			hostNames = append(hostNames, hs.Name[:i])
		}
		found := false
		for _, hn := range hostNames {
			for _, n := range names {
				if strings.EqualFold(strings.TrimSpace(hn), strings.TrimSpace(n)) {
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if !found {
			continue
		}
		if matched != nil && matched != hs {
			// Неоднозначное совпадение по имени (одинаковые короткие имена в
			// разных vCenter/площадках) - не выбираем оборудование наугад.
			return nil
		}
		matched = hs
	}
	return matched
}
