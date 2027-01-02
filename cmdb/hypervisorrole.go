package cmdb

import (
	"strings"

	oneview "github.com/spa-nsk/oneview2"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

// serverRecordIsESXi сообщает, что запись сервера описывает гипервизор ESXi.
// Основной источник - актуальные данные HP OneView (OperatingSystem /
// HostOsType): если OneView уже сообщает другую ОС, устаревшее значение
// ServerSprRecords.OS не должно удерживать роль гипервизора. Если OneView не
// заполнил ОС, используется сохранённая ОС записи - это важно для
// standalone-хостов, которых нет в опрашиваемом vCenter.
func serverRecordIsESXi(srv *models.ServerSprRecords, ov *oneview.Server) bool {
	if ov != nil {
		for _, osName := range []string{ov.Identity.OperatingSystem, ov.Identity.HostOsType} {
			osName = meaningfulServerOS(osName)
			if osName != "" {
				return strings.Contains(strings.ToUpper(osName), "ESXI")
			}
		}
	}
	return srv != nil && CheckHypervisorOS(srv)
}

// oneviewServerExplicitlyNonESXi сообщает, что OneView прямо сообщает
// не-ESXi ОС. Только в этом случае допустима демоция гипервизора в
// физический сервер: пустая/Unknown/числовая ОС OneView не является
// доказательством смены роли и не должна приводить к очистке Type и
// размещения (иначе OneView-импорт затирает корректные карточки хостов,
// которые не нашлись в локальном пуле vCenter по серийнику).
func oneviewServerExplicitlyNonESXi(srv *oneview.Server) bool {
	if srv == nil {
		return false
	}
	for _, osName := range []string{srv.Identity.OperatingSystem, srv.Identity.HostOsType} {
		osName = meaningfulServerOS(osName)
		if osName != "" {
			return !strings.Contains(strings.ToUpper(osName), "ESXI")
		}
	}
	return false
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
	case "unknown", "other", "unspecified", "not specified", "n/a", "none":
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
