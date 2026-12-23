package controllers

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"loadmon/grpcclient"
	"loadmon/itsystem"
	"loadmon/models"
	vsphere "loadmon/vspheremetrics"

	"github.com/beego/beego/v2/client/orm"
)

// SprUtilizationItSystems отдаёт отдельную страницу «Утилизация ИТ системы».
func (this *MainController) SprUtilizationItSystems() {
	RegisterRequest(this, LogTypeViewLoadTable)
	this.activeContent("sprsrv/utilizationitsystems")
	this.Data["Title"] = "Утилизация ИТ системы"
	itSpr := itsystem.ImportITSystemSpr()
	// Справочник Jira может быть недоступен/ещё не загружен (особенно на
	// тестовом стенде). Чтобы выбор ИТ-системы не был пустым, добавляем
	// ключи, реально встречающиеся у активных ServerSprRecords.
	known := make(map[string]bool, len(itSpr))
	for i := range itSpr {
		known[strings.TrimSpace(itSpr[i].ObjectKey)] = true
	}
	var dbKeys []models.ServerSprRecords
	if _, err := models.ServerSprQS(orm.NewOrm()).
		Filter("Active", 1).Exclude("ITSystemKey", "").
		All(&dbKeys, "ITSystemKey"); err == nil {
		seen := map[string]bool{}
		for i := range dbKeys {
			key := strings.TrimSpace(dbKeys[i].ITSystemKey)
			if key == "" || known[key] || seen[key] {
				continue
			}
			seen[key] = true
			itSpr = append(itSpr, models.ItSystemRecord{ObjectKey: key, Label: key, FullName: key})
			known[key] = true
		}
	}
	this.Data["ITSystemSpr"] = itSpr
	this.TplName = "sprsrv/utilizationitsystems.tpl"
}

// SprUtilizationItSystemsData возвращает карточки ИТ-систем.
// Параметры: mode=3d|daily|current, from/to, it=<код ИТ-системы>.
func (this *MainController) SprUtilizationItSystemsData() {
	mode := strings.ToLower(this.GetString("mode"))
	if mode != "3d" && mode != "current" {
		mode = "daily"
	}
	now := time.Now()
	from := now.AddDate(0, 0, -7)
	to := now.Add(24 * time.Hour)
	if mode == "3d" {
		from = now.Add(-72 * time.Hour)
		to = now.Add(time.Minute)
	}
	if v := this.GetString("from"); v != "" {
		if t, err := time.ParseInLocation("2006-01-02", v, now.Location()); err == nil {
			from = t
		}
	}
	if v := this.GetString("to"); v != "" {
		if t, err := time.ParseInLocation("2006-01-02", v, now.Location()); err == nil {
			to = t.Add(24 * time.Hour)
		}
	}
	if !to.After(from) {
		to = from.Add(24 * time.Hour)
	}
	o := orm.NewOrm()
	itKey := strings.TrimSpace(this.GetString("it"))
	serverNames := splitServerNames(this.GetString("servers"))
	itSystems, unmatchedServers := buildUtil3DITSystems(o, mode, from, to, itKey, serverNames)
	if itSystems == nil {
		itSystems = make([]util3DITSystem, 0)
	}
	if unmatchedServers == nil {
		unmatchedServers = make([]string, 0)
	}
	isAdmin := false
	if sess, ok := this.GetSession("loadmon").(models.LoadFilter); ok {
		priv, _ := sess.Map["privilage"].(int)
		isAdmin = priv == 3
	}
	this.Data["json"] = struct {
		Mode             string           `json:"mode"`
		From             string           `json:"from"`
		To               string           `json:"to"`
		Generated        string           `json:"generated"`
		IsAdmin          bool             `json:"isAdmin"`
		ITSystems        []util3DITSystem `json:"itSystems"`
		UnmatchedServers []string         `json:"unmatchedServers"`
	}{
		Mode: mode, From: from.Format(time.RFC3339), To: to.Format(time.RFC3339), Generated: now.Format(time.RFC3339),
		IsAdmin: isAdmin, ITSystems: itSystems, UnmatchedServers: unmatchedServers,
	}
	this.ServeJSON()
}

// util3DITServerSearchHit — подсказка имени сервера из справочника
// ServerSprRecords для поля «Серверы» на странице утилизации ИТ-систем.
type util3DITServerSearchHit struct {
	Name string `json:"name"`
	FQDN string `json:"fqdn,omitempty"`
}

// SprUtilizationItSystemsServerSearch отдаёт JSON-подсказки имён серверов
// (до 20) из активных записей справочника ServerSprRecords. Поиск идёт по
// Name/NameFQDN/NameInfo: сначала по префиксу, потом по подстроке.
//
// Маршрут: /sprsrv/utilizationitsystems/serversearch?q=...
func (this *MainController) SprUtilizationItSystemsServerSearch() {
	hitsOut := make([]util3DITServerSearchHit, 0)
	q := strings.TrimSpace(this.GetString("q"))
	if _, ok := this.GetSession("loadmon").(models.LoadFilter); ok && q != "" {
		const limit = 20
		seen := map[string]bool{}
		add := func(qs orm.QuerySeter) {
			if len(hitsOut) >= limit {
				return
			}
			var recs []models.ServerSprRecords
			if _, err := qs.Limit(limit).All(&recs, "Name", "NameFQDN", "NameInfo"); err != nil {
				return
			}
			for i := range recs {
				if len(hitsOut) >= limit {
					return
				}
				name := firstNonEmpty(strings.TrimSpace(recs[i].Name), strings.TrimSpace(recs[i].NameFQDN), strings.TrimSpace(recs[i].NameInfo))
				if name == "" {
					continue
				}
				key := strings.ToLower(name)
				if seen[key] {
					continue
				}
				seen[key] = true
				fqdn := strings.TrimSpace(recs[i].NameFQDN)
				if strings.EqualFold(fqdn, name) {
					fqdn = ""
				}
				hitsOut = append(hitsOut, util3DITServerSearchHit{Name: name, FQDN: fqdn})
			}
		}
		o := orm.NewOrm()
		base := func() orm.QuerySeter {
			return o.QueryTable("server_spr_records")
		}
		prefixCond := orm.NewCondition().And("Active", 1).AndCond(orm.NewCondition().
			Or("Name__istartswith", q).
			Or("NameFQDN__istartswith", q).
			Or("NameInfo__istartswith", q))
		add(base().SetCond(models.ExcludeDestroyedCond(prefixCond)).OrderBy("Name", "NameFQDN"))
		if len(hitsOut) < limit {
			containsCond := orm.NewCondition().And("Active", 1).AndCond(orm.NewCondition().
				Or("Name__icontains", q).
				Or("NameFQDN__icontains", q).
				Or("NameInfo__icontains", q))
			add(base().SetCond(models.ExcludeDestroyedCond(containsCond)).OrderBy("Name", "NameFQDN"))
		}
	}
	this.Data["json"] = hitsOut
	this.ServeJSON()
}

// util3DITServer — сервер внутри карточки ИТ-системы.
type util3DITServer struct {
	Id            int64   `json:"id"`
	Name          string  `json:"name"`
	Kind          string  `json:"kind"` // vm | hw | host
	Type          int     `json:"type"`
	Vcenter       string  `json:"vcenter,omitempty"`
	Datacenter    string  `json:"datacenter,omitempty"`
	Cluster       string  `json:"cluster,omitempty"`
	Cores         int     `json:"cores"`
	VCpu          int     `json:"vcpu"`
	RamGb         float64 `json:"ramGb"`
	DiskGb        float64 `json:"diskGb"`
	DiskReadMb    float64 `json:"diskReadMb"`
	DiskWriteMb   float64 `json:"diskWriteMb"`
	DiskReadIops  float64 `json:"diskReadIops"`
	DiskWriteIops float64 `json:"diskWriteIops"`
	NetMb         float64 `json:"netMb"`
	CpuPct        float64 `json:"cpuPct"`
	MemPct        float64 `json:"memPct"`
	DiskPct       float64 `json:"diskPct"`
	CpuReadyMs    float64 `json:"cpuReadyMs"`
	BalloonMb     float64 `json:"balloonMb"`
	SwapMb        float64 `json:"swapMb"`
	HasData       bool    `json:"hasData"`
	HasDisk       bool    `json:"hasDisk"`
	VmName        string  `json:"vmName,omitempty"`
	VMSprId       int64   `json:"vmSprId,omitempty"`
	ZabbixHostId  int64   `json:"zabbixHostId,omitempty"`
	Source        string  `json:"source,omitempty"`
}

// util3DITLun — LUN СХД, подключённый к аппаратному серверу ИТ-системы.
type util3DITLun struct {
	Id               int64    `json:"id"`
	Name             string   `json:"name"`
	UID              string   `json:"uid,omitempty"`
	VendorLunId      string   `json:"vendorLunId,omitempty"`
	StorageSystemsId int64    `json:"storageSystemsId,omitempty"`
	StorageSystem    string   `json:"storageSystem,omitempty"`
	Servers          []string `json:"servers,omitempty"`
	CapacityGb       float64  `json:"capacityGb"`
	FreeSpaceGb      float64  `json:"freeSpaceGb"`
	PercentUsed      float64  `json:"percentUsed"`
	ReadIops         float64  `json:"readIops"`
	WriteIops        float64  `json:"writeIops"`
	ReadMBps         float64  `json:"readMBps"`
	WriteMBps        float64  `json:"writeMBps"`
	ReadLatencyMs    float64  `json:"readLatencyMs"`
	WriteLatencyMs   float64  `json:"writeLatencyMs"`
	HasPerf          bool     `json:"hasPerf"`
}

// util3DITSystem — карточка одной ИТ-системы со всеми её серверами.
type util3DITSystem struct {
	Key           string            `json:"key"`
	Name          string            `json:"name"`
	ServerCount   int               `json:"serverCount"`
	VMCount       int               `json:"vmCount"`
	HWCount       int               `json:"hwCount"`
	Cores         int               `json:"cores"`
	RamGb         float64           `json:"ramGb"`
	DiskGb        float64           `json:"diskGb"`
	CpuPct        float64           `json:"cpuPct"`
	MemPct        float64           `json:"memPct"`
	DiskPct       float64           `json:"diskPct"`
	DiskKnown     bool              `json:"diskKnown"`
	DiskReadMb    float64           `json:"diskReadMb"`
	DiskWriteMb   float64           `json:"diskWriteMb"`
	DiskReadIops  float64           `json:"diskReadIops"`
	DiskWriteIops float64           `json:"diskWriteIops"`
	NetMb         float64           `json:"netMb"`
	HasData       bool              `json:"hasData"`
	Points        []util3DPoint     `json:"points,omitempty"`
	Servers       []util3DITServer  `json:"servers"`
	Datastores    []util3DDatastore `json:"datastores,omitempty"`
	LUNs          []util3DITLun     `json:"luns,omitempty"`
}

// buildUtil3DITSystems собирает карточки ИТ-систем по ServerSprRecords.ITSystemKey.
// Для выбранной ИТ-системы читает только её VM (VMRecord/VMPerfRecord или
// точечные gRPC-запросы GetVM в режиме «Сейчас»), без построения полного
// 3D-payload. Аппаратные серверы — из последнего ServerMetric в диапазоне.
func buildUtil3DITSystems(o orm.Ormer, mode string, from, to time.Time, itKey string, serverNames []string) ([]util3DITSystem, []string) {
	if mode == "" {
		mode = "daily"
	}
	vmByID := map[int64]util3DVM{}
	vmByKey := map[string]util3DVM{}

	names := map[string]string{}
	for _, rec := range itsystem.ImportITSystemSpr() {
		key := strings.TrimSpace(rec.ObjectKey)
		if key == "" {
			key = strings.TrimSpace(rec.Key)
		}
		if key == "" {
			continue
		}
		names[key] = firstNonEmpty(rec.Label, rec.FullName, rec.Name, key)
	}

	cols := []string{"Id", "Type", "Name", "NameFQDN", "NameInfo", "Vcenter", "Datacenter", "Cluster",
		"VMSprId", "ZabbixHostId", "ScomHostId", "ITSystemKey", "Active", "Stat",
		"CPULogical", "MemSize", "DiskSize"}
	var sprs []models.ServerSprRecords
	qs := models.ServerSprQS(o).Exclude("ITSystemKey", "").Filter("Active", 1)
	// Если задан список имён серверов, SQL-фильтр по ИТ-системе не применяем:
	// сначала находим ВСЕ ИТ-системы, которым принадлежат эти серверы, затем
	// (если одновременно выбран itKey) пересекаем с ним.
	if itKey != "" && len(serverNames) == 0 {
		qs = qs.Filter("ITSystemKey", itKey)
	}
	if _, err := qs.All(&sprs, cols...); err != nil {
		return nil, nil
	}
	unmatchedServers := []string{}
	if len(serverNames) > 0 {
		wanted := serverNameLookupSet(serverNames)
		matchedKeys := map[string]bool{}
		for i := range sprs {
			if serverRecordMatchesNames(&sprs[i], wanted) {
				if key := strings.TrimSpace(sprs[i].ITSystemKey); key != "" {
					matchedKeys[key] = true
				}
			}
		}
		// Отдельно проверяем каждое введённое имя: если ни одна активная
		// запись ServerSprRecords с непустым ITSystemKey не совпала, имя
		// возвращается в отдельный список "не найдена привязка к ИТ системе".
		for _, name := range serverNames {
			nameWanted := serverNameLookupSet([]string{name})
			matched := false
			for i := range sprs {
				if serverRecordMatchesNames(&sprs[i], nameWanted) {
					matched = true
					break
				}
			}
			if !matched {
				unmatchedServers = append(unmatchedServers, name)
			}
		}
		if len(matchedKeys) == 0 {
			return nil, unmatchedServers
		}
		filtered := make([]models.ServerSprRecords, 0, len(sprs))
		for i := range sprs {
			key := strings.TrimSpace(sprs[i].ITSystemKey)
			if !matchedKeys[key] {
				continue
			}
			if itKey != "" && key != itKey {
				continue
			}
			filtered = append(filtered, sprs[i])
		}
		if len(filtered) == 0 {
			return nil, unmatchedServers
		}
		sprs = filtered
	}

	// Fallback для старых ServerSprRecords без VMSprId: ищем VM в
	// справочнике vm_spr_record по составному ключу размещения.
	vmSprIDByKey := map[string]int64{}
	var vmSprs []models.VMSprRecord
	if _, err := o.QueryTable(new(models.VMSprRecord)).All(&vmSprs, "Id", "Vcenter", "Datacenter", "Cluster", "Vm_Name"); err == nil {
		for i := range vmSprs {
			v := &vmSprs[i]
			key := v.Vcenter + "\x00" + v.Datacenter + "\x00" + v.Cluster + "\x00" + v.Vm_Name
			vmSprIDByKey[key] = v.Id
		}
	}

	// Список VM-серверов ИТ-системы (включая fallback VMSprId по имени).
	vmSprIDs := make([]int64, 0)
	seenVMID := map[int64]bool{}
	for i := range sprs {
		spr := &sprs[i]
		if spr.Type != 1 {
			continue
		}
		id := spr.VMSprId
		if id == 0 {
			id = vmSprIDByKey[spr.Vcenter+"\x00"+spr.Datacenter+"\x00"+spr.Cluster+"\x00"+spr.Name]
		}
		if id > 0 && !seenVMID[id] {
			seenVMID[id] = true
			vmSprIDs = append(vmSprIDs, id)
		}
	}
	var loadCurrentVM func(string) *vsphere.VMPoint
	if mode == "current" {
		// В «Сейчас» запрашиваем gRPC только по конкретным VM системы,
		// а не LoadVMListFull по всем VM vCenter.
		currentVMCache := map[string]*vsphere.VMPoint{}
		currentVMChecked := map[string]bool{}
		loadCurrentVM = func(key string) *vsphere.VMPoint {
			if vp, ok := currentVMCache[key]; ok {
				return vp
			}
			if currentVMChecked[key] {
				return nil
			}
			currentVMChecked[key] = true
			vp, err := grpcclient.GetVM(key)
			if err != nil {
				return nil
			}
			currentVMCache[key] = &vp
			return &vp
		}
	} else if len(vmSprIDs) > 0 {
		// Суточный/3-суточный режим: читаем VMRecord только по VMSprId
		// выбранной ИТ-системы, а не по всем VM.
		var vmRecs []models.VMRecord
		if _, err := o.QueryTable(new(models.VMRecord)).
			Filter("VMSprId__in", vmSprIDs).
			Filter("Date__gte", from).Filter("Date__lt", to).All(&vmRecs); err == nil {
			latest := latestByGroup(vmRecs, func(r models.VMRecord) int64 { return r.VMSprId }, func(r models.VMRecord) time.Time { return r.Date })
			vmPerfByID := map[int64]models.VMPerfRecord{}
			if mode == "3d" {
				latestIDs := make([]int64, 0, len(latest))
				for _, v := range latest {
					if v.Id > 0 {
						latestIDs = append(latestIDs, v.Id)
					}
				}
				if len(latestIDs) > 0 {
					var vps []models.VMPerfRecord
					if _, err := o.QueryTable(new(models.VMPerfRecord)).
						Filter("VMId__in", latestIDs).
						Filter("Start__gte", time.Now().Add(-20*time.Minute)).All(&vps); err == nil {
						vmPerfByID = latestByGroup(vps, func(r models.VMPerfRecord) int64 { return r.VMId }, func(r models.VMPerfRecord) time.Time { return r.Start })
					}
				}
			}
			for id, v := range latest {
				var vp *models.VMPerfRecord
				if p, ok := vmPerfByID[v.Id]; ok {
					vp = &p
				}
				vmByID[id] = util3DVMFromITRecord(v, vp)
			}
		}
	}

	systems := map[string]*util3DITSystem{}
	currentVMPerfBySystem := map[string][]*vsphere.VMPerf{}
	hwAliases := map[string]map[string]string{}
	getSystem := func(key string) *util3DITSystem {
		sys, ok := systems[key]
		if !ok {
			sys = &util3DITSystem{Key: key, Name: firstNonEmpty(names[key], key)}
			systems[key] = sys
		}
		return sys
	}

	for i := range sprs {
		spr := &sprs[i]
		key := strings.TrimSpace(spr.ITSystemKey)
		if key == "" {
			continue
		}
		sys := getSystem(key)
		if spr.Type == 1 {
			composite := strings.Join([]string{spr.Vcenter, spr.Datacenter, spr.Cluster, spr.Name}, "/")
			name := composite
			if strings.Trim(composite, "/") == "" {
				name = firstNonEmpty(spr.NameFQDN, fmt.Sprintf("vm-%d", spr.Id))
			}
			vmsprID := spr.VMSprId
			if vmsprID == 0 {
				vmsprID = vmSprIDByKey[spr.Vcenter+"\x00"+spr.Datacenter+"\x00"+spr.Cluster+"\x00"+spr.Name]
			}
			srv := util3DITServer{Id: spr.Id, Name: name, Kind: "vm", Type: spr.Type,
				Vcenter: spr.Vcenter, Datacenter: spr.Datacenter, Cluster: spr.Cluster,
				VmName: spr.Name, VMSprId: vmsprID, Source: "нет данных"}
			var vm util3DVM
			var ok bool
			if mode == "current" && loadCurrentVM != nil {
				if vp := loadCurrentVM(composite); vp != nil {
					vm = util3DVMFromPoint(vp)
					ok = true
					currentVMPerfBySystem[key] = append(currentVMPerfBySystem[key], vp.Perf...)
				}
			}
			if !ok {
				vm, ok = vmByID[vmsprID]
			}
			if !ok {
				vm, ok = vmByKey[composite]
			}
			if ok {
				srv.VCpu = vm.VCpu
				srv.RamGb = vm.RamGb
				srv.DiskGb = vm.DiskGb
				srv.DiskReadMb = vm.DiskReadMb
				srv.DiskWriteMb = vm.DiskWriteMb
				srv.DiskReadIops = vm.DiskReadIops
				srv.DiskWriteIops = vm.DiskWriteIops
				srv.NetMb = vm.NetMb
				srv.CpuPct = vm.CpuPct
				srv.MemPct = vm.MemPct
				srv.DiskPct = vm.DiskPct
				srv.CpuReadyMs = vm.CpuReadyMs
				srv.BalloonMb = vm.BalloonMb
				srv.SwapMb = vm.SwapMb
				srv.HasData = true
				srv.HasDisk = true
				srv.Source = firstNonEmpty(vm.Source, "данные")
			}
			sys.VMCount++
			sys.Servers = append(sys.Servers, srv)
			continue
		}

		// Аппаратный сервер или ESXi-хост.
		name := firstNonEmpty(spr.NameFQDN, spr.Name, fmt.Sprintf("srv-%d", spr.Id))
		kind := "hw"
		if spr.Type == 2 {
			kind = "host"
		}
		if hwAliases[key] == nil {
			hwAliases[key] = map[string]string{}
		}
		for _, alias := range []string{spr.Name, spr.NameFQDN} {
			if a := strings.ToLower(strings.TrimSpace(alias)); a != "" {
				hwAliases[key][a] = name
			}
		}
		srv := util3DITServer{Id: spr.Id, Name: name, Kind: kind, Type: spr.Type,
			Cores: int(spr.CPULogical), RamGb: spr.MemSize, DiskGb: spr.DiskSize,
			ZabbixHostId: spr.ZabbixHostId, Source: "нет данных"}
		if source, hostID, ok := models.ServerMetricHostFor(spr); ok {
			var m models.ServerMetric
			err := o.QueryTable(new(models.ServerMetric)).
				Filter("Source", source).Filter("HostId", hostID).
				Filter("CollectedAt__gte", from).Filter("CollectedAt__lt", to).
				OrderBy("-CollectedAt").Limit(1).One(&m)
			if err == nil {
				srv.CpuPct = m.CPUUtilPercent
				srv.MemPct = m.RAMUtilPercent
				srv.DiskReadMb = m.DiskReadMBps
				srv.DiskWriteMb = m.DiskWriteMBps
				srv.NetMb = m.NetRecvMBps + m.NetSentMBps
				srv.HasData = true
				if source == models.MetricSourceSCOM {
					srv.Source = "scom"
				} else {
					srv.Source = "zabbix"
				}
			}
		}
		sys.HWCount++
		sys.Servers = append(sys.Servers, srv)
	}

	attachUtil3DITDatastores(o, systems)
	attachUtil3DITLUNs(o, systems, hwAliases)
	loadUtil3DITSeries(o, mode, from, to, systems, currentVMPerfBySystem)
	out := make([]util3DITSystem, 0, len(systems))
	for _, sys := range systems {
		sort.Slice(sys.Servers, func(i, j int) bool { return sys.Servers[i].Name < sys.Servers[j].Name })
		var cpuSum, memSum, diskSum float64
		var cpuN, diskN int
		for i := range sys.Servers {
			s := &sys.Servers[i]
			if s.HasData {
				cpuSum += s.CpuPct
				memSum += s.MemPct
				cpuN++
			}
			if s.HasDisk {
				diskSum += s.DiskPct
				diskN++
			}
			sys.DiskReadMb += s.DiskReadMb
			sys.DiskWriteMb += s.DiskWriteMb
			sys.DiskReadIops += s.DiskReadIops
			sys.DiskWriteIops += s.DiskWriteIops
			sys.NetMb += s.NetMb
			sys.Cores += s.Cores + s.VCpu
			sys.RamGb += s.RamGb
			sys.DiskGb += s.DiskGb
		}
		if cpuN > 0 {
			sys.CpuPct = cpuSum / float64(cpuN)
			sys.MemPct = memSum / float64(cpuN)
			sys.HasData = true
		}
		if diskN > 0 {
			sys.DiskPct = diskSum / float64(diskN)
			sys.DiskKnown = true
		}
		sys.ServerCount = len(sys.Servers)
		out = append(out, *sys)
	}
	if itKey == "" {
		// Без явного выбора ИТ-системы — сначала самые загруженные.
		load := func(s util3DITSystem) float64 {
			return math.Max(s.CpuPct, math.Max(s.MemPct, s.DiskPct))
		}
		sort.Slice(out, func(i, j int) bool {
			li, lj := load(out[i]), load(out[j])
			if li != lj {
				return li > lj
			}
			if out[i].Name != out[j].Name {
				return out[i].Name < out[j].Name
			}
			return out[i].Key < out[j].Key
		})
	} else {
		sort.Slice(out, func(i, j int) bool {
			if out[i].Name != out[j].Name {
				return out[i].Name < out[j].Name
			}
			return out[i].Key < out[j].Key
		})
	}
	return out, unmatchedServers
}

// splitServerNames разбирает введённые пользователем имена серверов: они
// могут быть разделены пробелами, табуляцией, переводом строки, ; , |.
// Дефисы, точки и подчёркивания являются частью имени и не являются
// разделителями.
func splitServerNames(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return unicode.IsSpace(r) || r == ';' || r == ',' || r == '|'
	})
	seen := map[string]bool{}
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		name := strings.Trim(strings.TrimSpace(f), "\"'")
		name = strings.TrimSuffix(name, ".")
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, name)
	}
	return out
}

// serverNameLookupSet готовит множество имён (включая короткое имя без
// домена) для сравнения с Name/NameFQDN/NameInfo записи ServerSprRecords.
func serverNameLookupSet(names []string) map[string]bool {
	set := map[string]bool{}
	for _, n := range names {
		n = strings.ToLower(strings.TrimSpace(strings.TrimSuffix(n, ".")))
		if n == "" {
			continue
		}
		set[n] = true
		if i := strings.IndexByte(n, '.'); i > 0 {
			set[n[:i]] = true
		}
	}
	return set
}

func serverRecordMatchesNames(spr *models.ServerSprRecords, wanted map[string]bool) bool {
	if spr == nil || len(wanted) == 0 {
		return false
	}
	for _, field := range []string{spr.Name, spr.NameFQDN, spr.NameInfo} {
		value := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(field, ".")))
		if value == "" {
			continue
		}
		if wanted[value] {
			return true
		}
		// Если в записи FQDN, а пользователь ввёл короткое имя.
		if i := strings.IndexByte(value, '.'); i > 0 && wanted[value[:i]] {
			return true
		}
	}
	return false
}

// util3DVMFromPoint преобразует gRPC-снимок VM в метрики для карточки ИТ-системы.
func util3DVMFromPoint(vp *vsphere.VMPoint) util3DVM {
	if vp == nil {
		return util3DVM{}
	}
	cpu, mem, dr, dw, net, riops, wiops, ready, balloon, swap := vp.CPUUsageAverage, vp.MemUsageAverage,
		vp.DiskReadAverage, vp.DiskWriteAverage, vp.NetUsageAverage,
		vp.DiskReadIOPSAverage, vp.DiskWriteIOPSAverage, vp.CPUReadyAverage, vp.MemBalloonAverage, vp.MemSwapAverage
	if n := len(vp.Perf); n > 0 {
		p := vp.Perf[n-1]
		cpu, mem, dr, dw, net = p.CPUUsage, p.MemUsage, p.DiskRead, p.DiskWrite, p.NetUsage
		riops, wiops, ready = p.DiskReadIOPS, p.DiskWriteIOPS, p.CPUReadyMs
		balloon, swap = p.MemBalloonKB, p.MemSwapKB
	}
	vcpu := int(vp.NumCores)
	if vcpu <= 0 {
		vcpu = int(vp.NumCPU)
	}
	return util3DVM{
		Id: vp.ID, Name: vp.Name, VCpu: vcpu, RamGb: vp.MemorySizeGB, DiskGb: vp.CapacityGb,
		DiskReadMb: dr, DiskWriteMb: dw, DiskReadIops: riops, DiskWriteIops: wiops, NetMb: net,
		CpuPct: utilDcPct(cpu), MemPct: utilDcPct(mem), DiskPct: utilDcPct(vp.PercentUsed),
		CpuReadyMs: ready, BalloonMb: balloon / 1024.0, SwapMb: swap / 1024.0, Source: "current",
	}
}

// util3DVMFromITRecord преобразует суточную VMRecord (и опциональный
// VMPerfRecord за 3 суток) в метрики для карточки ИТ-системы.
func util3DVMFromITRecord(v models.VMRecord, vp *models.VMPerfRecord) util3DVM {
	vcpu := int(v.Vm_NumCores)
	if vcpu <= 0 {
		vcpu = int(v.Vm_NumCPU)
	}
	vm := util3DVM{
		Id: v.VMSprId, Name: vmDisplayName(v), VCpu: vcpu,
		RamGb: v.Vm_MemorySizeGB, DiskGb: v.Vm_CapacityGb,
		DiskReadMb: v.Disk_read_average, DiskWriteMb: v.Disk_write_average,
		DiskReadIops: v.Disk_read_iops_average, DiskWriteIops: v.Disk_write_iops_average,
		NetMb:  v.Net_usage_average,
		CpuPct: utilDcPct(v.Cpu_usage_average), MemPct: utilDcPct(v.Mem_usage_average),
		DiskPct:    utilDcPct(v.Vm_PercentUsed),
		CpuReadyMs: v.Cpu_ready_average, BalloonMb: v.Mem_balloon_average_mb, SwapMb: v.Mem_swap_average_mb,
		Source: "daily",
	}
	if vp != nil {
		vm.CpuPct = utilDcPct(vp.Cpu_usage)
		vm.MemPct = utilDcPct(vp.Mem_usage)
		vm.DiskReadMb = vp.Disk_read
		vm.DiskWriteMb = vp.Disk_write
		vm.DiskReadIops = vp.Disk_read_iops
		vm.DiskWriteIops = vp.Disk_write_iops
		vm.NetMb = vp.Net_usage
		vm.CpuReadyMs = vp.Cpu_ready_ms
		vm.BalloonMb = vp.Mem_balloon_kb / 1024.0
		vm.SwapMb = vp.Mem_swap_kb / 1024.0
		vm.Source = "3d"
	}
	return vm
}

// loadUtil3DITSeries строит агрегированные точки CPU/RAM/диск по каждой
// ИТ-системе из суточных VMRecord / VMPerfRecord и ServerMetric.
func loadUtil3DITSeries(o orm.Ormer, mode string, from, to time.Time, systems map[string]*util3DITSystem, currentVMPerf map[string][]*vsphere.VMPerf) {
	if len(systems) == 0 {
		return
	}
	bucket := "day"
	if mode == "3d" {
		bucket = "hour"
	}
	// В режиме «Сейчас» график строится за сегодня: 0:00 — текущий момент.
	// VM берём из vm_perf, аппаратные — из server_metric.
	seriesFrom, seriesTo := from, to
	if mode == "current" {
		now := time.Now().Local()
		seriesFrom = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		seriesTo = now
		bucket = "hour"
	}
	type agg struct {
		cpu, mem, disk, n, diskN float64
	}
	bySystem := map[string]map[int64]*agg{}
	// Ограничиваем SQL только ИТ-системами, попавшими в выборку (одна
	// выбранная ИТ-система или несколько, найденных по списку серверов) -
	// иначе при фильтре по серверам агрегировались бы все системы.
	filterKeys := make([]string, 0, len(systems))
	for key := range systems {
		if key != "" {
			filterKeys = append(filterKeys, key)
		}
	}
	sort.Strings(filterKeys)
	addRows := func(sql string, useDisk bool) {
		args := []any{seriesFrom, seriesTo}
		if len(filterKeys) > 0 {
			placeholders := strings.TrimSuffix(strings.Repeat("?,", len(filterKeys)), ",")
			sql = strings.Replace(sql, "GROUP BY", "AND s.i_t_system_key IN ("+placeholders+") GROUP BY", 1)
			for _, key := range filterKeys {
				args = append(args, key)
			}
		}
		var rows []orm.Params
		if _, err := o.Raw(sql, args...).Values(&rows); err != nil {
			return
		}
		for _, r := range rows {
			key := fmt.Sprint(r["syskey"])
			if _, ok := systems[key]; !ok {
				continue
			}
			tf, _ := strconv.ParseFloat(fmt.Sprint(r["t"]), 64)
			if tf == 0 {
				continue
			}
			cpu, _ := strconv.ParseFloat(fmt.Sprint(r["cpu"]), 64)
			mem, _ := strconv.ParseFloat(fmt.Sprint(r["mem"]), 64)
			cnt, _ := strconv.ParseFloat(fmt.Sprint(r["cnt"]), 64)
			if cnt <= 0 {
				cnt = 1
			}
			b := int64(tf)
			m := bySystem[key]
			if m == nil {
				m = map[int64]*agg{}
				bySystem[key] = m
			}
			a := m[b]
			if a == nil {
				a = &agg{}
				m[b] = a
			}
			a.cpu += cpu * cnt
			a.mem += mem * cnt
			a.n += cnt
			if useDisk {
				disk, _ := strconv.ParseFloat(fmt.Sprint(r["disk"]), 64)
				a.disk += disk * cnt
				a.diskN += cnt
			}
		}
	}
	if mode == "daily" {
		addRows(fmt.Sprintf(`SELECT EXTRACT(EPOCH FROM date_trunc('%s', r.date)) AS t, s.i_t_system_key AS syskey,
			AVG(r.cpu_usage_average) AS cpu, AVG(r.mem_usage_average) AS mem, AVG(r.vm__percent_used) AS disk, COUNT(*) AS cnt
			FROM vm_record r JOIN server_spr_records s ON s.id = r.server_id
			WHERE r.date >= ? AND r.date < ? AND s.active = 1 AND s.type = 1 AND s.i_t_system_key <> ''
			GROUP BY 1, 2`, bucket), true)
	} else if mode != "current" {
		addRows(fmt.Sprintf(`SELECT EXTRACT(EPOCH FROM date_trunc('%s', p.start)) AS t, s.i_t_system_key AS syskey,
			AVG(p.cpu_usage) AS cpu, AVG(p.mem_usage) AS mem, AVG(r.vm__percent_used) AS disk, COUNT(*) AS cnt
			FROM vm_perf p JOIN vm_record r ON r.id = p.v_m_id
			JOIN server_spr_records s ON s.id = r.server_id
			WHERE p.start >= ? AND p.start < ? AND s.active = 1 AND s.type = 1 AND s.i_t_system_key <> ''
			GROUP BY 1, 2`, bucket), true)
	}
	addRows(fmt.Sprintf(`SELECT EXTRACT(EPOCH FROM date_trunc('%s', m.collected_at)) AS t, s.i_t_system_key AS syskey,
		AVG(m.cpu_util_percent) AS cpu, AVG(m.ram_util_percent) AS mem, COUNT(*) AS cnt
		FROM server_metric m JOIN server_spr_records s
		ON s.active = 1 AND s.i_t_system_key <> '' AND s.type IN (0, 2)
		AND ((s.zabbix_host_id > 0 AND m.source = 0 AND m.host_id = s.zabbix_host_id)
		  OR (s.zabbix_host_id = 0 AND s.scom_host_id > 0 AND m.source = 1 AND m.host_id = s.scom_host_id))
		WHERE m.collected_at >= ? AND m.collected_at < ?
		GROUP BY 1, 2`, bucket), false)
	if mode == "current" && len(currentVMPerf) > 0 {
		// В «Сейчас» график VM строим из уже запрошенных gRPC-снимков
		// (VMPoint.Perf), не ожидая записи vm_perf/VMRecord в суточную БД.
		const bucketSec = int64(3600)
		for key, vps := range currentVMPerf {
			sys := systems[key]
			if sys == nil {
				continue
			}
			for _, vp := range vps {
				if vp == nil || vp.Start.Before(seriesFrom) || !vp.Start.Before(seriesTo) {
					continue
				}
				t := vp.Start.Unix()
				b := t - t%bucketSec
				m := bySystem[key]
				if m == nil {
					m = map[int64]*agg{}
					bySystem[key] = m
				}
				a := m[b]
				if a == nil {
					a = &agg{}
					m[b] = a
				}
				a.cpu += utilDcPct(vp.CPUUsage)
				a.mem += utilDcPct(vp.MemUsage)
				a.disk += sys.DiskPct
				a.n++
				a.diskN++
			}
		}
	}
	for key, buckets := range bySystem {
		sys := systems[key]
		if sys == nil {
			continue
		}
		ts := make([]int64, 0, len(buckets))
		for t := range buckets {
			ts = append(ts, t)
		}
		sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })
		pts := make([]util3DPoint, 0, len(ts))
		for _, t := range ts {
			a := buckets[t]
			if a.n <= 0 {
				continue
			}
			p := util3DPoint{T: t, Cpu: utilDcPct(a.cpu / a.n), Mem: utilDcPct(a.mem / a.n)}
			if a.diskN > 0 {
				p.Disk = utilDcPct(a.disk / a.diskN)
			}
			pts = append(pts, p)
		}
		if len(pts) > 1 {
			sys.Points = pts
		}
	}
}

// attachUtil3DITDatastores находит датасторы, на которых размещены VM
// ИТ-системы. Список берётся из текущего gRPC-снимка vSphere по кластерам,
// где состоят VM; в карточку попадают только датасторы с VM этой системы.
func attachUtil3DITDatastores(o orm.Ormer, systems map[string]*util3DITSystem) {
	if len(systems) == 0 {
		return
	}
	idx := loadUtil3DVolumeIndex(o)
	cache := map[string][]*vsphere.Datastore{}
	// VMUsageDatastore — суточная привязка VM к датасторам (VMSprId -> UID/
	// StorageName), заполняется ночным сохранением. В vSphere Datastore.VM
	// сейчас не заполняется, поэтому это основной источник привязки.
	vmSprIds := []int64{}
	for _, sys := range systems {
		if sys == nil {
			continue
		}
		for _, srv := range sys.Servers {
			if srv.Kind == "vm" && srv.VMSprId > 0 {
				vmSprIds = append(vmSprIds, srv.VMSprId)
			}
		}
	}
	usageByVM := map[int64][]models.VMUsageDatastore{}
	if len(vmSprIds) > 0 {
		var usages []models.VMUsageDatastore
		if _, err := o.QueryTable("vm_usage_datastore").Filter("VMSprId__in", vmSprIds).All(&usages); err == nil {
			for _, u := range usages {
				usageByVM[u.VMSprId] = append(usageByVM[u.VMSprId], u)
			}
		}
	}
	for _, sys := range systems {
		if sys == nil {
			continue
		}
		vmNames := map[string]bool{}
		dsUsage := map[string]bool{}
		clusterKeys := map[string]bool{}
		for _, srv := range sys.Servers {
			if srv.Kind != "vm" || strings.TrimSpace(srv.VmName) == "" {
				continue
			}
			vmNames[strings.ToLower(strings.TrimSpace(srv.VmName))] = true
			clusterKeys[srv.Vcenter+"\x00"+srv.Datacenter+"\x00"+srv.Cluster] = true
			for _, u := range usageByVM[srv.VMSprId] {
				if uid := strings.ToUpper(strings.TrimSpace(u.UID)); uid != "" {
					dsUsage["uid:"+uid] = true
				}
				if name := strings.ToLower(strings.TrimSpace(u.StorageName)); name != "" {
					dsUsage["name:"+name] = true
				}
			}
		}
		if len(vmNames) == 0 || len(clusterKeys) == 0 {
			continue
		}
		byKey := map[string]util3DDatastore{}
		for ck := range clusterKeys {
			parts := strings.Split(ck, "\x00")
			if len(parts) != 3 {
				continue
			}
			vc, dc, cl := parts[0], parts[1], parts[2]
			storages, ok := cache[ck]
			if !ok {
				storages = grpcclient.GetClusterStorages(vc, dc, cl)
				cache[ck] = storages
			}
			for _, ds := range storages {
				if ds == nil {
					continue
				}
				used := false
				if len(dsUsage) > 0 {
					if uid := strings.ToUpper(strings.TrimSpace(ds.UID)); uid != "" && dsUsage["uid:"+uid] {
						used = true
					}
					if !used {
						if name := strings.ToLower(strings.TrimSpace(ds.StorageName)); name != "" && dsUsage["name:"+name] {
							used = true
						}
					}
				}
				if !used {
					for _, vm := range ds.VM {
						if vm != nil && vmNames[strings.ToLower(strings.TrimSpace(vm.Name))] {
							used = true
							break
						}
					}
				}
				if !used {
					continue
				}
				item := util3DDatastoreFrom(ds, idx, vc, dc, cl)
				key := "uid:" + strings.ToUpper(strings.TrimSpace(item.UID))
				if strings.TrimSpace(item.UID) == "" {
					key = "name:" + vc + "\x00" + dc + "\x00" + cl + "\x00" + strings.ToLower(item.Name)
				}
				if _, exists := byKey[key]; !exists {
					byKey[key] = item
				}
			}
		}
		if len(byKey) == 0 {
			continue
		}
		list := make([]util3DDatastore, 0, len(byKey))
		for _, item := range byKey {
			list = append(list, item)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
		sys.Datastores = list
	}
}

type util3DITLunMetricIndex struct {
	byUID    map[string]*models.StorageLunMetric
	byName   map[string]*models.StorageLunMetric
	byVendor map[string]*models.StorageLunMetric
}

// attachUtil3DITLUNs подтягивает LUN СХД, подключённые к аппаратным серверам
// ИТ-системы. Связь берётся из StorageVolumes.Server (список имён хостов
// вендора/среды), метрики — из последних строк storage_lun_metric.
func attachUtil3DITLUNs(o orm.Ormer, systems map[string]*util3DITSystem, hwAliases map[string]map[string]string) {
	if len(systems) == 0 || len(hwAliases) == 0 {
		return
	}

	// Аппаратный сервер может одновременно быть ESXi-хостом (та же
	// запись ServerHardware/HWSprId, но другой ServerSprRecords Type=2).
	// LUN'ы СХД в StorageVolumes.Server обычно привязаны к имени
	// гипервизора, поэтому добавляем его имя как алиас аппаратного сервера.
	type hwHostAlias struct {
		sysKey  string
		display string
	}
	hwByHWSpr := map[int64][]hwHostAlias{}
	sysKeys := make([]string, 0, len(systems))
	for key := range systems {
		sysKeys = append(sysKeys, key)
	}
	var iTServers []models.ServerSprRecords
	if len(sysKeys) > 0 {
		if _, err := models.ServerSprQS(o).Filter("ITSystemKey__in", sysKeys).Filter("Active", 1).
			Exclude("Type", 1).All(&iTServers); err == nil {
			for i := range iTServers {
				s := &iTServers[i]
				if s.HWSprId <= 0 {
					continue
				}
				disp := firstNonEmpty(s.NameFQDN, s.Name)
				hwByHWSpr[s.HWSprId] = append(hwByHWSpr[s.HWSprId], hwHostAlias{
					sysKey: strings.TrimSpace(s.ITSystemKey), display: disp,
				})
			}
		}
	}
	if len(hwByHWSpr) > 0 {
		ids := make([]int64, 0, len(hwByHWSpr))
		for id := range hwByHWSpr {
			ids = append(ids, id)
		}
		var hosts []models.ServerSprRecords
		if _, err := models.ServerSprQS(o).Filter("Type", 2).Filter("Active", 1).
			Filter("HWSprId__in", ids).All(&hosts); err == nil {
			for i := range hosts {
				h := &hosts[i]
				for _, info := range hwByHWSpr[h.HWSprId] {
					if hwAliases[info.sysKey] == nil {
						hwAliases[info.sysKey] = map[string]string{}
					}
					for _, alias := range []string{h.Name, h.NameFQDN} {
						if a := strings.ToLower(strings.TrimSpace(alias)); a != "" {
							hwAliases[info.sysKey][a] = info.display
						}
					}
				}
			}
		}
	}

	// Не читаем все StorageVolumes: ищем только по именам аппаратных
	// серверов/их ESXi-хостов выбранных ИТ-систем.
	var vols []models.StorageVolumes
	seenVol := map[int64]bool{}
	for _, aliases := range hwAliases {
		for alias := range aliases {
			var found []models.StorageVolumes
			if _, err := o.QueryTable(new(models.StorageVolumes)).
				Filter("Server__icontains", alias).Limit(-1).All(&found); err != nil {
				continue
			}
			for i := range found {
				if !seenVol[found[i].Id] {
					seenVol[found[i].Id] = true
					vols = append(vols, found[i])
				}
			}
		}
	}
	if len(vols) == 0 {
		return
	}
	ssIDs := make([]int64, 0)
	seenSS := map[int64]bool{}
	for i := range vols {
		if id := vols[i].StorageSystemsId; id > 0 && !seenSS[id] {
			seenSS[id] = true
			ssIDs = append(ssIDs, id)
		}
	}
	var metrics []models.StorageLunMetric
	if len(ssIDs) > 0 {
		args := make([]any, len(ssIDs))
		marks := make([]string, len(ssIDs))
		for i, id := range ssIDs {
			marks[i] = "?"
			args[i] = id
		}
		_, _ = o.Raw(`SELECT DISTINCT ON (storage_systems_id, vendor_lun_id) *
			FROM storage_lun_metric
			WHERE storage_systems_id IN (`+strings.Join(marks, ",")+`)
			ORDER BY storage_systems_id, vendor_lun_id, collected_at DESC`, args...).QueryRows(&metrics)
	}
	metricIdx := map[int64]*util3DITLunMetricIndex{}
	for i := range metrics {
		m := &metrics[i]
		if m.StorageSystemsId <= 0 {
			continue
		}
		mi := metricIdx[m.StorageSystemsId]
		if mi == nil {
			mi = &util3DITLunMetricIndex{
				byUID: map[string]*models.StorageLunMetric{}, byName: map[string]*models.StorageLunMetric{},
				byVendor: map[string]*models.StorageLunMetric{},
			}
			metricIdx[m.StorageSystemsId] = mi
		}
		if u := strings.ToUpper(strings.TrimSpace(m.UID)); u != "" {
			mi.byUID[u] = m
		}
		if n := strings.ToLower(strings.TrimSpace(m.LunName)); n != "" {
			mi.byName[n] = m
		}
		if v := strings.ToLower(strings.TrimSpace(m.VendorLunId)); v != "" {
			mi.byVendor[v] = m
		}
	}
	sysNames := map[int64]string{}
	sysApiType := map[int64]int{}
	var storageSystems []models.StorageSystems
	if _, err := o.QueryTable("storage_systems").All(&storageSystems); err == nil {
		for _, s := range storageSystems {
			sysNames[s.Id] = firstNonEmpty(s.ShortName, s.IpAddress)
			sysApiType[s.Id] = s.ApiType
		}
	}
	for sysKey, sys := range systems {
		aliases := hwAliases[sysKey]
		if sys == nil || len(aliases) == 0 {
			continue
		}
		byVol := map[int64]util3DITLun{}
		for _, vol := range vols {
			if vol.Status == 0 || strings.TrimSpace(vol.Server) == "" {
				continue
			}
			if sysApiType[vol.StorageSystemsId] == 1 {
				continue // VNX CLI в per-LUN метриках не участвует
			}
			var matched []string
			seen := map[string]bool{}
			for _, part := range strings.Split(vol.Server, ";") {
				token := strings.ToLower(strings.TrimSpace(part))
				if token == "" {
					continue
				}
				if display, ok := aliases[token]; ok && !seen[display] {
					seen[display] = true
					matched = append(matched, display)
				}
			}
			if len(matched) == 0 {
				continue
			}
			lun := util3DITLun{
				Id: vol.Id, Name: firstNonEmpty(vol.VirtualName, vol.StorageName, vol.ShortName, vol.UID),
				UID: vol.UID, StorageSystemsId: vol.StorageSystemsId,
				StorageSystem: firstNonEmpty(vol.ShortName, sysNames[vol.StorageSystemsId], vol.StorageName),
				Servers:       matched, CapacityGb: vol.CapacityGb, FreeSpaceGb: vol.FreeSpaceGb, PercentUsed: vol.PercentUsed,
			}
			if mi := metricIdx[vol.StorageSystemsId]; mi != nil {
				var m *models.StorageLunMetric
				if u := strings.ToUpper(strings.TrimSpace(vol.UID)); u != "" {
					m = mi.byUID[u]
				}
				if m == nil {
					for _, name := range []string{vol.VirtualName, vol.StorageName, vol.ShortName} {
						if n := strings.ToLower(strings.TrimSpace(name)); n != "" {
							if m = mi.byName[n]; m != nil {
								break
							}
						}
					}
				}
				if m == nil {
					for _, name := range []string{vol.VirtualName, vol.StorageName, vol.ShortName} {
						if n := strings.ToLower(strings.TrimSpace(name)); n != "" {
							if m = mi.byVendor[n]; m != nil {
								break
							}
						}
					}
				}
				if m != nil {
					lun.VendorLunId = m.VendorLunId
					lun.ReadIops = m.ReadIOPS
					lun.WriteIops = m.WriteIOPS
					lun.ReadMBps = m.ReadMBps
					lun.WriteMBps = m.WriteMBps
					lun.ReadLatencyMs = m.ReadLatencyMs
					lun.WriteLatencyMs = m.WriteLatencyMs
					lun.HasPerf = m.PollOK
				}
			}
			byVol[vol.Id] = lun
		}
		if len(byVol) == 0 {
			continue
		}
		list := make([]util3DITLun, 0, len(byVol))
		for _, lun := range byVol {
			list = append(list, lun)
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].StorageSystem != list[j].StorageSystem {
				return list[i].StorageSystem < list[j].StorageSystem
			}
			return list[i].Name < list[j].Name
		})
		sys.LUNs = list
	}
}
