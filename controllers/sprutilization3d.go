package controllers

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/grpcclient"
	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

// 3D-визуализация утилизации: гибрид физических шкафов площадки и
// логической иерархии «кластер -> ESXi-хост -> VM». Данные страницы
// строятся из суточных записей (режим daily) или из детальных cluster_perf
// (режим 3d, таймлайн за последние 72 часа).

type util3DRack struct {
	Id       int64   `json:"id"`
	Name     string  `json:"name"`
	MapX     float64 `json:"mapX"`
	MapY     float64 `json:"mapY"`
	MapRot   int     `json:"mapRot"`
	UHeight  int     `json:"uHeight"`
	SiteId   int64   `json:"siteId"`
	SiteName string  `json:"siteName"`
}

type util3DVM struct {
	Id             int64             `json:"id"`
	Name           string            `json:"name"`
	Vcenter        string            `json:"vcenter"`
	Datacenter     string            `json:"datacenter"`
	Cluster        string            `json:"cluster"`
	VCpu           int               `json:"vcpu"`
	RamGb          float64           `json:"ramGb"`
	DiskGb         float64           `json:"diskGb"`
	DiskReadMb     float64           `json:"diskReadMb"`
	DiskWriteMb    float64           `json:"diskWriteMb"`
	DiskReadIops   float64           `json:"diskReadIops"`
	DiskWriteIops  float64           `json:"diskWriteIops"`
	NetMb          float64           `json:"netMb"`
	CpuPct         float64           `json:"cpuPct"`
	MemPct         float64           `json:"memPct"`
	DiskPct        float64           `json:"diskPct"`
	CpuReadyMs     float64           `json:"cpuReadyMs"`
	BalloonMb      float64           `json:"balloonMb"`
	SwapMb         float64           `json:"swapMb"`
	TagName        string            `json:"tagName,omitempty"`
	TagDescription string            `json:"tagDescription,omitempty"`
	Tags           []vsphere.TagInfo `json:"tags,omitempty"`
	Source         string            `json:"source,omitempty"`
}

type util3DHost struct {
	Id             int64             `json:"id"`
	Name           string            `json:"name"`
	RackId         int64             `json:"rackId"`
	Unit           int               `json:"unit"`
	Cores          int               `json:"cores"`
	RamGb          float64           `json:"ramGb"`
	DiskReadMb     float64           `json:"diskReadMb"`
	DiskWriteMb    float64           `json:"diskWriteMb"`
	DiskReadIops   float64           `json:"diskReadIops"`
	DiskWriteIops  float64           `json:"diskWriteIops"`
	NetMb          float64           `json:"netMb"`
	CpuPct         float64           `json:"cpuPct"`
	MemPct         float64           `json:"memPct"`
	CpuReadyMs     float64           `json:"cpuReadyMs"`
	BalloonMb      float64           `json:"balloonMb"`
	SwapMb         float64           `json:"swapMb"`
	TagName        string            `json:"tagName,omitempty"`
	TagDescription string            `json:"tagDescription,omitempty"`
	Tags           []vsphere.TagInfo `json:"tags,omitempty"`
	Source         string            `json:"source,omitempty"`
	VMs            []util3DVM        `json:"vms"`
}

type util3DDatastore struct {
	Id               int64   `json:"id"`
	Name             string  `json:"name"`
	UID              string  `json:"uid,omitempty"`
	Type             string  `json:"type,omitempty"`
	CapacityGb       float64 `json:"capacityGb"`
	FreeSpaceGb      float64 `json:"freeSpaceGb"`
	PercentUsed      float64 `json:"percentUsed"`
	VMCount          int64   `json:"vmCount"`
	ReadIops         float64 `json:"readIops"`
	WriteIops        float64 `json:"writeIops"`
	ReadMBps         float64 `json:"readMBps"`
	WriteMBps        float64 `json:"writeMBps"`
	ReadLatencyMs    float64 `json:"readLatencyMs"`
	WriteLatencyMs   float64 `json:"writeLatencyMs"`
	HasPerf          bool    `json:"hasPerf"`
	StorageSystemsId int64   `json:"storageSystemsId,omitempty"`
	StorageSystem    string  `json:"storageSystem,omitempty"`
	Vcenter          string  `json:"vcenter,omitempty"`
	Datacenter       string  `json:"datacenter,omitempty"`
	Cluster          string  `json:"cluster,omitempty"`
}

type util3DCluster struct {
	Id                 int64             `json:"id"`
	Name               string            `json:"name"`
	Vcenter            string            `json:"vcenter"`
	Datacenter         string            `json:"datacenter"`
	SiteId             int64             `json:"siteId"`
	Cores              int               `json:"cores"`
	RamGb              float64           `json:"ramGb"`
	DiskGb             float64           `json:"diskGb"`
	DiskReadMb         float64           `json:"diskReadMb"`
	DiskWriteMb        float64           `json:"diskWriteMb"`
	DiskReadIops       float64           `json:"diskReadIops"`
	DiskWriteIops      float64           `json:"diskWriteIops"`
	NetMb              float64           `json:"netMb"`
	CpuPct             float64           `json:"cpuPct"`
	MemPct             float64           `json:"memPct"`
	DiskPct            float64           `json:"diskPct"`
	CpuBilling         float64           `json:"cpuBilling"`
	MemBilling         float64           `json:"memBilling"`
	DiskBilling        float64           `json:"diskBilling"`
	NetBilling         float64           `json:"netBilling"`
	AlarmCount         int               `json:"alarmCount"`
	CriticalAlarmCount int               `json:"criticalAlarmCount"`
	Hosts              []util3DHost      `json:"hosts"`
	Datastores         []util3DDatastore `json:"datastores,omitempty"`
}

type util3DSite struct {
	Id        int64           `json:"id"`
	Name      string          `json:"name"`
	MapWidth  float64         `json:"mapWidth"`
	MapHeight float64         `json:"mapHeight"`
	Racks     []util3DRack    `json:"racks"`
	Clusters  []util3DCluster `json:"clusters"`
}

type util3DPoint struct {
	T    int64   `json:"t"`
	Cpu  float64 `json:"cpu"`
	Mem  float64 `json:"mem"`
	Disk float64 `json:"disk"`
}

type util3DSeries struct {
	ClusterId int64         `json:"clusterId"`
	Name      string        `json:"name"`
	SiteId    int64         `json:"siteId"`
	Points    []util3DPoint `json:"points"`
}

// util3DVCenter — блок vCenter над карточками площадок: количество активных
// алармов (и отдельно критичных) по всему vCenter.
type util3DVCenter struct {
	Name               string `json:"name"`
	AlarmCount         int    `json:"alarmCount"`
	CriticalAlarmCount int    `json:"criticalAlarmCount"`
}

type util3DPayload struct {
	Mode      string          `json:"mode"`
	From      string          `json:"from"`
	To        string          `json:"to"`
	Generated string          `json:"generated"`
	IsAdmin   bool            `json:"isAdmin"`
	VCenters  []util3DVCenter `json:"vcenters"`
	Sites     []util3DSite    `json:"sites"`
	Series    []util3DSeries  `json:"series"`
}

// SprUtilization3D отдаёт страницу 3D-визуализации.
func (this *MainController) SprUtilization3D() {
	RegisterRequest(this, LogTypeViewLoadTable)
	this.activeContent("sprsrv/utilization3d")
	this.Data["Title"] = "3D-утилизация виртуальной инфраструктуры"
	this.TplName = "sprsrv/utilization3d.tpl"
}

// SprUtilization3DData отдаёт JSON для 3D-сцены.
// Параметры: mode=3d|daily, from/to (YYYY-MM-DD), ts (unix, необязательно).
func (this *MainController) SprUtilization3DData() {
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
	payload, err := buildUtil3DData(o, mode, from, to, now)
	if err == nil {
		// Ссылки на список алармов показываем только администраторам;
		// сами счётчики доступны всем.
		if sess, ok := this.GetSession("loadmon").(models.LoadFilter); ok {
			priv, _ := sess.Map["privilage"].(int)
			payload.IsAdmin = priv == 3
		}
	}
	if err != nil {
		this.Ctx.Output.SetStatus(http.StatusInternalServerError)
		this.Data["json"] = map[string]string{"error": err.Error()}
		this.ServeJSON()
		return
	}
	this.Data["json"] = payload
	this.ServeJSON()
}

func vmDisplayName(v models.VMRecord) string {
	if v.VmName != "" {
		return v.VmName
	}
	if v.Vm_IpAddress != "" {
		return v.Vm_IpAddress
	}
	return fmt.Sprintf("vm-%d", v.VMSprId)
}

func buildUtil3DData(o orm.Ormer, mode string, from, to, now time.Time) (*util3DPayload, error) {
	if mode == "current" {
		return buildUtil3DCurrentData(o, now)
	}
	var sites []models.DatacenterSite
	if _, err := o.QueryTable(new(models.DatacenterSite)).OrderBy("Name").All(&sites); err != nil {
		return nil, err
	}
	var racks []models.RackCabinet
	if _, err := o.QueryTable(new(models.RackCabinet)).OrderBy("Name").All(&racks); err != nil {
		return nil, err
	}

	siteById := map[int64]models.DatacenterSite{}
	for _, s := range sites {
		siteById[s.Id] = s
	}
	rackById := map[int64]models.RackCabinet{}
	rackSite := map[int64]int64{}
	for _, r := range racks {
		rackById[r.Id] = r
		rackSite[r.Id] = r.DatacenterSiteId
	}

	// Суточные записи за диапазон; для 3d диапазон — последние 72 часа.
	var hosts []models.HostRecord
	if _, err := o.QueryTable(new(models.HostRecord)).
		Filter("Date__gte", from).Filter("Date__lt", to).All(&hosts); err != nil {
		return nil, err
	}
	latestHosts := latestByGroup(hosts, func(r models.HostRecord) int64 { return r.ServerId }, func(r models.HostRecord) time.Time { return r.Date })

	var clusters []models.ClusterRecord
	if _, err := o.QueryTable(new(models.ClusterRecord)).
		Filter("Date__gte", from).Filter("Date__lt", to).All(&clusters); err != nil {
		return nil, err
	}
	latestClusters := latestByGroup(clusters, func(r models.ClusterRecord) int64 { return r.Id }, func(r models.ClusterRecord) time.Time { return r.Date })

	var vms []models.VMRecord
	if _, err := o.QueryTable(new(models.VMRecord)).
		Filter("Date__gte", from).Filter("Date__lt", to).All(&vms); err != nil {
		return nil, err
	}
	latestVMs := latestByGroup(vms, func(r models.VMRecord) int64 { return r.VMSprId }, func(r models.VMRecord) time.Time { return r.Date })

	hostPerfByID := map[int64]models.HostPerf{}
	vmPerfByID := map[int64]models.VMPerfRecord{}
	if mode == "3d" {
		var hps []models.HostPerf
		if _, err := o.QueryTable(new(models.HostPerf)).
			Filter("Start__gte", now.Add(-20*time.Minute)).All(&hps); err == nil {
			hostPerfByID = latestByGroup(hps, func(r models.HostPerf) int64 { return r.HostId }, func(r models.HostPerf) time.Time { return r.Start })
		}
		var vps []models.VMPerfRecord
		if _, err := o.QueryTable(new(models.VMPerfRecord)).
			Filter("Start__gte", now.Add(-20*time.Minute)).All(&vps); err == nil {
			vmPerfByID = latestByGroup(vps, func(r models.VMPerfRecord) int64 { return r.VMId }, func(r models.VMPerfRecord) time.Time { return r.Start })
		}
	}
	// Цепочка размещения HostRecord.ServerId -> ServerSprRecords.HWSprId ->
	// ServerHardware.RackCabinetId -> RackCabinet.DatacenterSiteId.
	hostSite := map[int64]int64{}
	hostRack := map[int64]int64{}
	hostUnit := map[int64]int{}
	serverIds := make([]int64, 0, len(latestHosts))
	for id := range latestHosts {
		serverIds = append(serverIds, id)
	}
	if len(serverIds) > 0 {
		var sprs []models.ServerSprRecords
		if _, err := o.QueryTable(new(models.ServerSprRecords)).Filter("Id__in", serverIds).All(&sprs, "Id", "HWSprId"); err == nil {
			hwSpr := map[int64]int64{}
			hwIds := make([]int64, 0, len(sprs))
			for _, s := range sprs {
				if s.HWSprId > 0 {
					hwSpr[s.Id] = s.HWSprId
					hwIds = append(hwIds, s.HWSprId)
				}
			}
			if len(hwIds) > 0 {
				var hws []models.ServerHardware
				if _, err := o.QueryTable(new(models.ServerHardware)).Filter("Id__in", hwIds).All(&hws, "Id", "RackCabinetId", "StartUnitPos"); err == nil {
					hwRack := map[int64]int64{}
					hwUnit := map[int64]int{}
					for _, h := range hws {
						hwRack[h.Id] = h.RackCabinetId
						hwUnit[h.Id] = h.StartUnitPos
					}
					for serverId, hwId := range hwSpr {
						hostRack[serverId] = hwRack[hwId]
						hostUnit[serverId] = hwUnit[hwId]
						if sid, ok := rackSite[hwRack[hwId]]; ok {
							hostSite[serverId] = sid
						}
					}
				}
			}
		}
	}

	// Теги из справочника карточек серверов (в суточных VMRecord/HostRecord
	// их нет; для ВМ используется VMRecord.ServerId -> ServerSprRecords).
	vmServerIDs := make([]int64, 0, len(latestVMs))
	for _, v := range latestVMs {
		if v.ServerId > 0 {
			vmServerIDs = append(vmServerIDs, v.ServerId)
		}
	}
	hostTags := loadUtil3DServerTags(o, serverIds)
	vmTags := loadUtil3DServerTags(o, vmServerIDs)

	// Собираем кластеры по площадкам.
	siteOut := map[int64]*util3DSite{}
	clusterIndex := map[int64]*util3DCluster{}
	hostIndex := map[string]int{}

	for _, h := range latestHosts {
		cr, ok := latestClusters[h.ClusterId]
		if !ok {
			continue
		}
		siteId := hostSite[h.ServerId]
		if siteId == 0 {
			continue
		}
		site, ok := siteOut[siteId]
		if !ok {
			ds := siteById[siteId]
			site = &util3DSite{Id: siteId, Name: ds.Name, MapWidth: float64(ds.MapWidth), MapHeight: float64(ds.MapHeight)}
			siteOut[siteId] = site
		}
		cl, ok := clusterIndex[cr.Id]
		if !ok {
			cl = &util3DCluster{
				Id: cr.Id, Name: cr.Name, Vcenter: cr.Vcenter, Datacenter: cr.Datacenter, SiteId: siteId,
				Cores: int(cr.AllNumCpuCores), RamGb: cr.AllMemorySizeGB,
				DiskGb:     cr.AllCapacityGb,
				DiskReadMb: cr.Disk_read_average, DiskWriteMb: cr.Disk_write_average,
				NetMb:  cr.Net_usage_average,
				CpuPct: utilDcPct(cr.Cpu_usage_average),
				MemPct: utilDcPct(cr.Mem_usage_average), DiskPct: utilDcPct(cr.AllPercentUsed),
				CpuBilling: cr.CpuBilling, MemBilling: cr.MemBilling,
				DiskBilling: cr.DiskBilling, NetBilling: cr.NetBilling,
			}
			clusterIndex[cr.Id] = cl
			site.Clusters = append(site.Clusters, *cl)
			// ВАЖНО: append копирует структуру; дальше работаем с указателем
			// из clusterIndex, а slice site.Clusters обновим в конце.
		}
		host := &util3DHost{
			Id: h.ServerId, Name: h.Name, RackId: hostRack[h.ServerId], Unit: hostUnit[h.ServerId],
			Cores: int(h.NumCpuCores), RamGb: h.MemorySizeGB,
			DiskReadMb: h.Disk_read_average, DiskWriteMb: h.Disk_write_average,
			NetMb:  h.Net_usage_average,
			CpuPct: utilDcPct(h.Cpu_usage_average), MemPct: utilDcPct(h.Mem_usage_average),
			Source: "daily",
		}
		if tags, ok := hostTags[h.ServerId]; ok && len(tags) > 0 {
			host.Tags = tags
			host.TagName, host.TagDescription = tags[0].Name, tags[0].Description
		}
		if hp, ok := hostPerfByID[h.Id]; ok {
			host.CpuPct = utilDcPct(hp.Cpu_usage)
			host.MemPct = utilDcPct(hp.Mem_usage)
			host.DiskReadMb = hp.Disk_read
			host.DiskWriteMb = hp.Disk_write
			host.NetMb = hp.Net_usage
			host.Source = "3d"
		}
		if cl.Datacenter == "" {
			cl.Datacenter = h.Datacenter
		}
		hostIndex[fmt.Sprintf("%d/%s", cr.Id, h.Name)] = len(cl.Hosts)
		cl.Hosts = append(cl.Hosts, *host)
	}

	// VM по хостам: Vm_EsxHost + ClusterId.
	for _, v := range latestVMs {
		cr, ok := latestClusters[v.ClusterId]
		if !ok {
			continue
		}
		cl, ok := clusterIndex[cr.Id]
		if !ok {
			continue
		}
		key := fmt.Sprintf("%d/%s", cr.Id, v.Vm_EsxHost)
		hidx, ok := hostIndex[key]
		if !ok || hidx < 0 || hidx >= len(cl.Hosts) {
			continue
		}
		host := &cl.Hosts[hidx]
		vcpu := int(v.Vm_NumCores)
		if vcpu <= 0 {
			vcpu = int(v.Vm_NumCPU)
		}
		vm := util3DVM{
			Id: v.VMSprId, Name: vmDisplayName(v),
			Vcenter: cr.Vcenter, Datacenter: cr.Datacenter, Cluster: cr.Name,
			VCpu:  vcpu,
			RamGb: v.Vm_MemorySizeGB, DiskGb: v.Vm_CapacityGb,
			DiskReadMb: v.Disk_read_average, DiskWriteMb: v.Disk_write_average,
			DiskReadIops: v.Disk_read_iops_average, DiskWriteIops: v.Disk_write_iops_average,
			NetMb:  v.Net_usage_average,
			CpuPct: utilDcPct(v.Cpu_usage_average), MemPct: utilDcPct(v.Mem_usage_average),
			DiskPct:    utilDcPct(v.Vm_PercentUsed),
			CpuReadyMs: v.Cpu_ready_average, BalloonMb: v.Mem_balloon_average_mb, SwapMb: v.Mem_swap_average_mb,
			Source: "daily",
		}
		if tags, ok := vmTags[v.ServerId]; ok && len(tags) > 0 {
			vm.Tags = tags
			vm.TagName, vm.TagDescription = tags[0].Name, tags[0].Description
		}
		if vp, ok := vmPerfByID[v.Id]; ok {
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
		host.VMs = append(host.VMs, vm)
		host.CpuReadyMs += v.Cpu_ready_average
		host.BalloonMb += v.Mem_balloon_average_mb
		host.SwapMb += v.Mem_swap_average_mb
		host.DiskReadIops += v.Disk_read_iops_average
		host.DiskWriteIops += v.Disk_write_iops_average
		cl.DiskReadIops += v.Disk_read_iops_average
		cl.DiskWriteIops += v.Disk_write_iops_average
	}

	// Fallback для старых/неполных cluster_record: если агрегаты кластера
	// нулевые, собираем ядра/RAM/CPU/RAM из хостов. Иначе в реальной
	// инфраструктуре кластер с 19 хостами показывает 0 ядер и 0 ГБ.
	for _, cl := range clusterIndex {
		if cl.Cores == 0 || cl.RamGb == 0 {
			var cores int
			var ram float64
			for _, h := range cl.Hosts {
				cores += h.Cores
				ram += h.RamGb
			}
			if cl.Cores == 0 {
				cl.Cores = cores
			}
			if cl.RamGb == 0 {
				cl.RamGb = ram
			}
		}
		if cl.CpuPct == 0 && cl.MemPct == 0 && len(cl.Hosts) > 0 {
			var cpu, mem float64
			for _, h := range cl.Hosts {
				cpu += h.CpuPct
				mem += h.MemPct
			}
			cl.CpuPct = cpu / float64(len(cl.Hosts))
			cl.MemPct = mem / float64(len(cl.Hosts))
		}
	}

	clustersForDS := make([]*util3DCluster, 0, len(clusterIndex))
	for _, cl := range clusterIndex {
		clustersForDS = append(clustersForDS, cl)
	}
	applyUtil3DDatastores(o, clustersForDS)

	// Физический слой: все шкафы площадок, попавших в результат.
	payload := &util3DPayload{
		Mode: mode, From: from.Format(time.RFC3339), To: to.Format(time.RFC3339),
		Generated: now.Format(time.RFC3339),
	}
	for siteId, site := range siteOut {
		for _, r := range racks {
			if r.DatacenterSiteId != siteId {
				continue
			}
			site.Racks = append(site.Racks, util3DRack{
				Id: r.Id, Name: r.Name, MapX: r.MapX, MapY: r.MapY, MapRot: r.MapRot,
				UHeight: int(r.UHeight), SiteId: siteId, SiteName: site.Name,
			})
		}
		// Обновляем кластеры из map (в них уже хосты/VM).
		clustersOut := make([]util3DCluster, 0, len(clusterIndex))
		for _, cl := range clusterIndex {
			if cl.SiteId == siteId {
				clustersOut = append(clustersOut, *cl)
			}
		}
		sort.Slice(clustersOut, func(i, j int) bool { return clustersOut[i].Name < clustersOut[j].Name })
		site.Clusters = clustersOut
		payload.Sites = append(payload.Sites, *site)
	}
	sort.Slice(payload.Sites, func(i, j int) bool { return payload.Sites[i].Name < payload.Sites[j].Name })

	payload.Series = buildUtil3DSeries(o, mode, from, to)
	applyUtil3DAlarmCounts(o, payload)
	return payload, nil
}

// buildUtil3DCurrentData возвращает состояние из оперативной памяти
// vspheremetrics через gRPC (без ожидания ночного сохранения в БД).
func buildUtil3DCurrentData(o orm.Ormer, now time.Time) (*util3DPayload, error) {
	var sites []models.DatacenterSite
	if _, err := o.QueryTable(new(models.DatacenterSite)).OrderBy("Name").All(&sites); err != nil {
		return nil, err
	}
	var racks []models.RackCabinet
	if _, err := o.QueryTable(new(models.RackCabinet)).OrderBy("Name").All(&racks); err != nil {
		return nil, err
	}
	siteById := map[int64]models.DatacenterSite{}
	for _, s := range sites {
		siteById[s.Id] = s
	}
	rackSite := map[int64]int64{}
	for _, r := range racks {
		rackSite[r.Id] = r.DatacenterSiteId
	}

	// Размещение хостов берём из последних HostRecord + ServerSpr/Hardware;
	// метрики — из gRPC-снимка памяти vspheremetrics.
	var hrs []models.HostRecord
	_, _ = o.QueryTable(new(models.HostRecord)).
		Filter("Date__gte", now.AddDate(0, 0, -30)).All(&hrs)
	latestHR := latestByGroup(hrs, func(r models.HostRecord) int64 { return r.ServerId }, func(r models.HostRecord) time.Time { return r.Date })
	siteOfServer := map[int64]int64{}
	rackOfServer := map[int64]int64{}
	unitOfServer := map[int64]int{}
	serverIds := make([]int64, 0, len(latestHR))
	for id := range latestHR {
		serverIds = append(serverIds, id)
	}
	if len(serverIds) > 0 {
		var sprs []models.ServerSprRecords
		if _, err := o.QueryTable(new(models.ServerSprRecords)).Filter("Id__in", serverIds).All(&sprs, "Id", "HWSprId"); err == nil {
			hwSpr := map[int64]int64{}
			hwIds := make([]int64, 0, len(sprs))
			for _, sp := range sprs {
				if sp.HWSprId > 0 {
					hwSpr[sp.Id] = sp.HWSprId
					hwIds = append(hwIds, sp.HWSprId)
				}
			}
			if len(hwIds) > 0 {
				var hws []models.ServerHardware
				if _, err := o.QueryTable(new(models.ServerHardware)).Filter("Id__in", hwIds).All(&hws, "Id", "RackCabinetId", "StartUnitPos"); err == nil {
					hwRack := map[int64]int64{}
					hwUnit := map[int64]int{}
					for _, hw := range hws {
						hwRack[hw.Id] = hw.RackCabinetId
						hwUnit[hw.Id] = hw.StartUnitPos
					}
					for serverId, hwId := range hwSpr {
						rackOfServer[serverId] = hwRack[hwId]
						unitOfServer[serverId] = hwUnit[hwId]
						if sid, ok := rackSite[hwRack[hwId]]; ok {
							siteOfServer[serverId] = sid
						}
					}
				}
			}
		}
	}
	placementOfName := map[string]models.HostRecord{}
	for _, hr := range latestHR {
		if _, exists := placementOfName[hr.Name]; !exists || hr.Date.After(placementOfName[hr.Name].Date) {
			placementOfName[hr.Name] = hr
		}
	}

	// LoadClusterListMedium не поддерживает кластер="all" (gRPC отвечает
	// «Кластер не найден»): сначала получаем список кластеров, затем
	// запрашиваем средний срез по каждому.
	clusterShorts := grpcclient.LoadClusterList("all", "all")
	clusters := make([]*vsphere.Cluster, 0, len(clusterShorts))
	for _, cs := range clusterShorts {
		if c := grpcclient.GetClusterMedium(cs.Vcenter, cs.Datacenter, cs.Name); c != nil {
			clusters = append(clusters, c)
		}
	}
	hosts := grpcclient.LoadHostListFull("all", "all", "all", "all")
	vms := grpcclient.LoadVMListFull("all", "all", "all", "all")

	// Индекс текущих хостов по кластеру и VM по паре кластер/ESXi-хост.
	type hostPlacement struct {
		serverID int64
		siteID   int64
		rackID   int64
		unit     int
	}
	hostPlaceByName := map[string]hostPlacement{}
	placementsByCluster := map[string][]hostPlacement{}
	for _, hr := range latestHR {
		pl := hostPlacement{
			serverID: hr.ServerId, siteID: siteOfServer[hr.ServerId],
			rackID: rackOfServer[hr.ServerId], unit: unitOfServer[hr.ServerId],
		}
		hostPlaceByName[hr.Name] = pl
		key := fmt.Sprintf("%s/%s/%s", hr.Vcenter, hr.Datacenter, hr.Cluster)
		placementsByCluster[key] = append(placementsByCluster[key], pl)
	}
	hostsByCluster := map[string][]*vsphere.HostInfo{}
	for _, h := range hosts {
		key := fmt.Sprintf("%s/%s/%s", h.Vcenter, h.Datacenter, h.Cluster)
		hostsByCluster[key] = append(hostsByCluster[key], h)
	}
	for key := range hostsByCluster {
		sort.Slice(hostsByCluster[key], func(i, j int) bool { return hostsByCluster[key][i].Name < hostsByCluster[key][j].Name })
	}
	vmsByHost := map[string][]*vsphere.VMPoint{}
	for _, vm := range vms {
		key := fmt.Sprintf("%s/%s/%s/%s", vm.Vcenter, vm.Datacenter, vm.Cluster, vm.EsxHost)
		vmsByHost[key] = append(vmsByHost[key], vm)
	}

	siteOut := map[int64]*util3DSite{}
	clusterIndex := map[string]*util3DCluster{}
	hostIndex := map[string]int{}
	nextID := int64(-1)
	for _, c := range clusters {
		cKey := fmt.Sprintf("%s/%s/%s", c.Vcenter, c.Datacenter, c.Name)
		hs := hostsByCluster[cKey]
		var siteID int64
		for _, h := range hs {
			if p, ok := hostPlaceByName[h.Name]; ok && p.siteID != 0 {
				siteID = p.siteID
				break
			}
		}
		// Имена в vCenter и в HostRecord могли разойтись — берём
		// размещение по кластеру, а не теряем весь кластер.
		if siteID == 0 && len(placementsByCluster[cKey]) > 0 {
			siteID = placementsByCluster[cKey][0].siteID
		}
		if siteID == 0 {
			continue
		}
		site, ok := siteOut[siteID]
		if !ok {
			ds := siteById[siteID]
			site = &util3DSite{Id: siteID, Name: ds.Name, MapWidth: float64(ds.MapWidth), MapHeight: float64(ds.MapHeight)}
			siteOut[siteID] = site
		}
		clID := c.ID
		if clID == 0 {
			clID = nextID
			nextID--
		}
		cl := &util3DCluster{
			Id: clID, Name: c.Name, Vcenter: c.Vcenter, Datacenter: c.Datacenter, SiteId: siteID,
			Cores: int(c.AllNumCPUCores), RamGb: c.AllMemorySizeGB,
			DiskGb: c.AllCapacityGb, DiskReadMb: c.DiskReadAverage, DiskWriteMb: c.DiskWriteAverage,
			NetMb: c.NetUsageAverage, CpuPct: utilDcPct(c.CPUUsageAverage), MemPct: utilDcPct(c.MemUsageAverage),
			DiskPct:    utilDcPct(c.AllPercentUsed),
			CpuBilling: c.CPUBilling, MemBilling: c.MemBilling,
			DiskBilling: c.DiskBilling, NetBilling: c.NetBilling,
		}
		clusterIndex[cKey] = cl
		for hi, h := range hs {
			pl, ok := hostPlaceByName[h.Name]
			if !ok {
				if hi < len(placementsByCluster[cKey]) {
					pl, ok = placementsByCluster[cKey][hi], true
				}
			}
			if !ok || pl.siteID == 0 {
				continue
			}
			cpu, mem, dr, dw, net := h.CPUUsageAverage, h.MemUsageAverage, h.DiskReadAverage, h.DiskWriteAverage, h.NetUsageAverage
			if n := len(h.Perf); n > 0 {
				p := h.Perf[n-1]
				cpu, mem, dr, dw, net = p.CPUUsage, p.MemUsage, p.DiskRead, p.DiskWrite, p.NetUsage
			}
			host := util3DHost{
				Id: pl.serverID, Name: h.Name, RackId: pl.rackID, Unit: pl.unit,
				Cores: int(h.NumCPUCores), RamGb: h.MemorySizeGB,
				DiskReadMb: dr, DiskWriteMb: dw, NetMb: net,
				CpuPct: utilDcPct(cpu), MemPct: utilDcPct(mem), Source: "current",
				TagName: h.TagName, TagDescription: h.TagDescription, Tags: h.Tags,
			}
			if cl.Datacenter == "" {
				cl.Datacenter = h.Datacenter
			}
			hostIndex[fmt.Sprintf("%s/%s", cKey, h.Name)] = len(cl.Hosts)
			cl.Hosts = append(cl.Hosts, host)
		}
		// VM по хостам.
		for i := range cl.Hosts {
			host := &cl.Hosts[i]
			for _, vm := range vmsByHost[fmt.Sprintf("%s/%s", cKey, host.Name)] {
				cpu, mem, dr, dw, net, riops, wiops, ready, balloon, swap := vm.CPUUsageAverage, vm.MemUsageAverage,
					vm.DiskReadAverage, vm.DiskWriteAverage, vm.NetUsageAverage,
					vm.DiskReadIOPSAverage, vm.DiskWriteIOPSAverage, vm.CPUReadyAverage, vm.MemBalloonAverage, vm.MemSwapAverage
				if n := len(vm.Perf); n > 0 {
					p := vm.Perf[n-1]
					cpu, mem, dr, dw, net = p.CPUUsage, p.MemUsage, p.DiskRead, p.DiskWrite, p.NetUsage
					riops, wiops, ready = p.DiskReadIOPS, p.DiskWriteIOPS, p.CPUReadyMs
					balloon, swap = p.MemBalloonKB, p.MemSwapKB
				}
				vcpu := int(vm.NumCores)
				if vcpu <= 0 {
					vcpu = int(vm.NumCPU)
				}
				host.VMs = append(host.VMs, util3DVM{
					Id: vm.ID, Name: vm.Name,
					Vcenter: c.Vcenter, Datacenter: c.Datacenter, Cluster: c.Name,
					VCpu: vcpu, RamGb: vm.MemorySizeGB, DiskGb: vm.CapacityGb,
					DiskReadMb: dr, DiskWriteMb: dw, DiskReadIops: riops, DiskWriteIops: wiops, NetMb: net,
					CpuPct: utilDcPct(cpu), MemPct: utilDcPct(mem), DiskPct: utilDcPct(vm.PercentUsed),
					CpuReadyMs: ready, BalloonMb: balloon / 1024.0, SwapMb: swap / 1024.0, Source: "current",
					TagName: vm.TagName, TagDescription: vm.TagDescription, Tags: vm.Tags,
				})
				host.CpuReadyMs += ready
				host.BalloonMb += balloon / 1024.0
				host.SwapMb += swap / 1024.0
				host.DiskReadIops += riops
				host.DiskWriteIops += wiops
				cl.DiskReadIops += riops
				cl.DiskWriteIops += wiops
			}
		}
		if cl.Cores == 0 || cl.RamGb == 0 {
			var cores int
			var ram float64
			for _, h := range cl.Hosts {
				cores += h.Cores
				ram += h.RamGb
			}
			if cl.Cores == 0 {
				cl.Cores = cores
			}
			if cl.RamGb == 0 {
				cl.RamGb = ram
			}
		}
	}

	clustersForDS := make([]*util3DCluster, 0, len(clusterIndex))
	for _, cl := range clusterIndex {
		clustersForDS = append(clustersForDS, cl)
	}
	applyUtil3DDatastores(o, clustersForDS)

	payload := &util3DPayload{Mode: "current", From: now.Format(time.RFC3339), To: now.Format(time.RFC3339), Generated: now.Format(time.RFC3339)}
	for siteID, site := range siteOut {
		for _, r := range racks {
			if r.DatacenterSiteId != siteID {
				continue
			}
			site.Racks = append(site.Racks, util3DRack{Id: r.Id, Name: r.Name, MapX: r.MapX, MapY: r.MapY, MapRot: r.MapRot, UHeight: int(r.UHeight), SiteId: siteID, SiteName: site.Name})
		}
		clustersOut := make([]util3DCluster, 0)
		for _, cl := range clusterIndex {
			if cl.SiteId == siteID {
				clustersOut = append(clustersOut, *cl)
			}
		}
		sort.Slice(clustersOut, func(i, j int) bool { return clustersOut[i].Name < clustersOut[j].Name })
		site.Clusters = clustersOut
		payload.Sites = append(payload.Sites, *site)
	}
	sort.Slice(payload.Sites, func(i, j int) bool { return payload.Sites[i].Name < payload.Sites[j].Name })
	applyUtil3DAlarmCounts(o, payload)
	return payload, nil
}

// applyUtil3DAlarmCounts подставляет в кластеры 3D-визуализации число
// активных алармов vCenter (и отдельно критичных red) из vcenter_alarm.
func applyUtil3DAlarmCounts(o orm.Ormer, payload *util3DPayload) {
	if payload == nil {
		return
	}
	var alarms []models.VCenterAlarm
	if _, err := o.QueryTable("vcenter_alarm").Filter("Active", true).All(&alarms); err != nil {
		return
	}
	type counts struct {
		all, critical int
	}
	byCluster := map[string]counts{}
	byVCenter := map[string]counts{}
	for _, a := range alarms {
		cv := byVCenter[a.Vcenter]
		cv.all++
		if strings.EqualFold(a.Status, "red") {
			cv.critical++
		}
		byVCenter[a.Vcenter] = cv
		if a.Cluster == "" {
			continue
		}
		key := a.Vcenter + "\x00" + a.Cluster
		c := byCluster[key]
		c.all++
		if strings.EqualFold(a.Status, "red") {
			c.critical++
		}
		byCluster[key] = c
	}
	vcSet := map[string]bool{}
	for si := range payload.Sites {
		for ci := range payload.Sites[si].Clusters {
			cl := &payload.Sites[si].Clusters[ci]
			vcSet[cl.Vcenter] = true
			c := byCluster[cl.Vcenter+"\x00"+cl.Name]
			cl.AlarmCount = c.all
			cl.CriticalAlarmCount = c.critical
		}
	}
	for _, a := range alarms {
		if a.Vcenter != "" {
			vcSet[a.Vcenter] = true
		}
	}
	vcNames := make([]string, 0, len(vcSet))
	for name := range vcSet {
		vcNames = append(vcNames, name)
	}
	sort.Strings(vcNames)
	payload.VCenters = make([]util3DVCenter, 0, len(vcNames))
	for _, name := range vcNames {
		c := byVCenter[name]
		payload.VCenters = append(payload.VCenters, util3DVCenter{Name: name, AlarmCount: c.all, CriticalAlarmCount: c.critical})
	}
}

func buildUtil3DSeries(o orm.Ormer, mode string, from, to time.Time) []util3DSeries {
	if mode == "daily" {
		var recs []models.ClusterRecord
		if _, err := o.QueryTable(new(models.ClusterRecord)).
			Filter("Date__gte", from).Filter("Date__lt", to).All(&recs); err != nil {
			return nil
		}
		// Группируем по ClusterRecord.ClusterId (Id справочника
		// cluster_spr_records) - ровно так же, как /sprsrv/clusterperfperiod
		// ищет историю кластера. ClusterRecord.Id уникален для каждой суточной
		// записи, поэтому раньше каждый день превращался в отдельный ряд из
		// одной точки и истории за период не получалось.
		byCluster := map[string]*util3DSeries{}
		latestDate := map[string]time.Time{}
		for _, r := range recs {
			key := clusterSeriesKey(r.Vcenter, r.Datacenter, r.Name, r.ClusterId)
			s, ok := byCluster[key]
			if !ok {
				s = &util3DSeries{Name: r.Name}
				byCluster[key] = s
			}
			// ClusterId ряда - Id САМОЙ СВЕЖЕЙ суточной записи: по нему
			// фронтенд сопоставляет ряд с текущим кластером в сцене.
			if s.ClusterId == 0 || r.Date.After(latestDate[key]) {
				s.ClusterId = r.Id
				latestDate[key] = r.Date
			}
			s.Points = append(s.Points, util3DPoint{T: r.Date.Unix(), Cpu: utilDcPct(r.Cpu_usage_average), Mem: utilDcPct(r.Mem_usage_average), Disk: utilDcPct(r.AllPercentUsed)})
		}
		out := make([]util3DSeries, 0, len(byCluster))
		for _, s := range byCluster {
			sort.Slice(s.Points, func(i, j int) bool { return s.Points[i].T < s.Points[j].T })
			out = append(out, *s)
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
		return out
	}

	// 3d: cluster_perf, агрегируем по 15-минутным корзинам.
	var perf []models.ClusterPerf
	if _, err := o.QueryTable(new(models.ClusterPerf)).
		Filter("Start__gte", from).Filter("Start__lt", to).All(&perf); err != nil {
		return nil
	}
	if len(perf) == 0 {
		// Пока ночная SaveMetricData не перенесла детальные cluster_perf,
		// показываем суточный таймлайн вместо пустой сцены.
		return buildUtil3DSeries(o, "daily", from, to)
	}
	// cluster_perf.ClusterId ссылается на конкретную суточную запись
	// ClusterRecord. За сутки/трое их несколько, поэтому для истории
	// склеиваем точки по логическому кластеру, а в ClusterId ряда отдаём
	// Id самой свежей записи (по нему фронтенд находит кластер).
	var recordRecs []models.ClusterRecord
	// Ошибку не считаем фатальной: для неизвестных записей ниже просто
	// пропускаем точки.
	_, _ = o.QueryTable(new(models.ClusterRecord)).
		Filter("Date__gte", from.AddDate(0, 0, -2)).All(&recordRecs)
	recordById := make(map[int64]models.ClusterRecord, len(recordRecs))
	for _, r := range recordRecs {
		recordById[r.Id] = r
	}
	const bucketSec = 900
	type agg struct {
		n        int
		cpu, mem float64
	}
	byCluster := map[string]map[int64]*agg{}
	latestRecord := map[string]models.ClusterRecord{}
	for _, p := range perf {
		rec, ok := recordById[p.ClusterId]
		if !ok {
			// Осиротевшая запись cluster_perf (ClusterRecord удалён/пересоздан):
			// имени и кластера для неё нет, в таймлайн она попасть не должна.
			continue
		}
		key := clusterSeriesKey(rec.Vcenter, rec.Datacenter, rec.Name, rec.ClusterId)
		t := p.Start.Unix()
		b := t - t%bucketSec
		m, ok := byCluster[key]
		if !ok {
			m = map[int64]*agg{}
			byCluster[key] = m
		}
		a, ok := m[b]
		if !ok {
			a = &agg{}
			m[b] = a
		}
		a.n++
		a.cpu += p.Cpu_usage
		a.mem += p.Mem_usage
		if cur, ok := latestRecord[key]; !ok || rec.Date.After(cur.Date) {
			latestRecord[key] = rec
		}
	}
	out := make([]util3DSeries, 0, len(byCluster))
	for key, buckets := range byCluster {
		rec := latestRecord[key]
		s := util3DSeries{ClusterId: rec.Id, Name: rec.Name}
		disk := utilDcPct(rec.AllPercentUsed)
		for t, a := range buckets {
			if a.n == 0 {
				continue
			}
			s.Points = append(s.Points, util3DPoint{T: t, Cpu: utilDcPct(a.cpu / float64(a.n)), Mem: utilDcPct(a.mem / float64(a.n)), Disk: disk})
		}
		sort.Slice(s.Points, func(i, j int) bool { return s.Points[i].T < s.Points[j].T })
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// clusterSeriesKey возвращает ключ, по которому точки истории склеиваются в
// один ряд. Основной ключ - ClusterRecord.ClusterId (Id справочника
// cluster_spr_records): он стабилен между суточными записями и совпадает с
// тем, как /sprsrv/clusterperfperiod выбирает историю кластера. Для старых
// записей с ClusterId=0 остаётся естественный ключ vcenter/datacenter/имя.
func clusterSeriesKey(vcenter, datacenter, name string, clusterCatalogId int64) string {
	if clusterCatalogId != 0 {
		return fmt.Sprintf("id:%d", clusterCatalogId)
	}
	return fmt.Sprintf("key:%s/%s/%s", vcenter, datacenter, name)
}

// util3DVolumeIndex — индекс томов СХД для быстрого поиска StorageSystemsId
// по UID/имени датастора, без запроса к БД на каждый датастор.
type util3DVolumeIndex struct {
	byUID   map[string]models.StorageVolumes
	byName  map[string][]models.StorageVolumes
	sysName map[int64]string
}

func loadUtil3DVolumeIndex(o orm.Ormer) *util3DVolumeIndex {
	idx := &util3DVolumeIndex{
		byUID:   map[string]models.StorageVolumes{},
		byName:  map[string][]models.StorageVolumes{},
		sysName: map[int64]string{},
	}
	var vols []models.StorageVolumes
	if _, err := o.QueryTable("storage_volumes").All(&vols); err == nil {
		for _, v := range vols {
			if u := strings.ToUpper(strings.TrimSpace(v.UID)); u != "" {
				idx.byUID[u] = v
			}
			names := []string{v.VirtualName, v.ShortName, v.StorageName}
			seen := map[string]bool{}
			for _, raw := range names {
				for _, part := range strings.Split(raw, ",") {
					n := strings.ToLower(strings.TrimSpace(part))
					if n == "" || seen[n] {
						continue
					}
					seen[n] = true
					idx.byName[n] = append(idx.byName[n], v)
				}
			}
		}
	}
	var systems []models.StorageSystems
	if _, err := o.QueryTable("storage_systems").All(&systems); err == nil {
		for _, s := range systems {
			idx.sysName[s.Id] = s.ShortName
		}
	}
	return idx
}

func (idx *util3DVolumeIndex) lookup(ds *vsphere.Datastore, vcenter, cluster string) *models.StorageVolumes {
	if idx == nil || ds == nil {
		return nil
	}
	if u := strings.ToUpper(strings.TrimSpace(ds.UID)); u != "" {
		if v, ok := idx.byUID[u]; ok {
			return &v
		}
	}
	list := idx.byName[strings.ToLower(strings.TrimSpace(ds.StorageName))]
	if len(list) == 0 {
		return nil
	}
	for i := range list {
		if list[i].StorageSystemsId > 0 && strings.EqualFold(list[i].Vcenter, vcenter) && strings.EqualFold(list[i].Cluster, cluster) {
			return &list[i]
		}
	}
	for i := range list {
		if list[i].StorageSystemsId > 0 {
			return &list[i]
		}
	}
	return nil
}

// util3DDatastoreFrom преобразует gRPC-снимок датастора в элемент карточки
// (ёмкость/занятость, метрики vSphere и привязку к СХД по storage_volumes).
func util3DDatastoreFrom(ds *vsphere.Datastore, idx *util3DVolumeIndex, vcenter, datacenter, cluster string) util3DDatastore {
	if ds == nil {
		return util3DDatastore{}
	}
	item := util3DDatastore{
		Id: ds.ID, Name: ds.StorageName, UID: ds.UID, Type: ds.Type,
		CapacityGb: ds.CapacityGb, FreeSpaceGb: ds.FreeSpaceGb,
		PercentUsed: ds.PercentUsed, VMCount: ds.VMCount,
		ReadIops: ds.ReadIops, WriteIops: ds.WriteIops,
		ReadMBps: ds.ReadMBps, WriteMBps: ds.WriteMBps,
		ReadLatencyMs: ds.ReadLatencyMs, WriteLatencyMs: ds.WriteLatencyMs,
		HasPerf: ds.HasPerf,
		Vcenter: vcenter, Datacenter: datacenter, Cluster: cluster,
	}
	if vol := idx.lookup(ds, vcenter, cluster); vol != nil && vol.StorageSystemsId > 0 {
		item.StorageSystemsId = vol.StorageSystemsId
		item.StorageSystem = firstNonEmpty(idx.sysName[vol.StorageSystemsId], vol.ShortName, vol.StorageName)
	}
	return item
}

// applyUtil3DDatastores подтягивает к кластерам датасторы, подключённые к
// кластеру и реально используемые (есть ВМ), с привязкой к СХД по
// storage_volumes. Данные датасторов берутся из текущего gRPC-снимка vSphere.
func applyUtil3DDatastores(o orm.Ormer, clusters []*util3DCluster) {
	if len(clusters) == 0 {
		return
	}
	idx := loadUtil3DVolumeIndex(o)
	for _, cl := range clusters {
		if cl == nil {
			continue
		}
		storages := grpcclient.GetClusterStorages(cl.Vcenter, cl.Datacenter, cl.Name)
		dsOut := make([]util3DDatastore, 0, len(storages))
		for _, ds := range storages {
			if ds == nil || strings.TrimSpace(ds.StorageName) == "" || (ds.CapacityGb <= 0 && ds.VMCount == 0 && len(ds.VM) == 0) {
				continue
			}
			dsOut = append(dsOut, util3DDatastoreFrom(ds, idx, cl.Vcenter, cl.Datacenter, cl.Name))
		}
		sort.Slice(dsOut, func(i, j int) bool { return dsOut[i].Name < dsOut[j].Name })
		cl.Datastores = dsOut
	}
}

func loadUtil3DServerTags(o orm.Ormer, ids []int64) map[int64][]vsphere.TagInfo {
	out := map[int64][]vsphere.TagInfo{}
	if len(ids) == 0 {
		return out
	}
	var rows []models.VMwareTag
	if _, err := o.QueryTable(new(models.VMwareTag)).Filter("ServerId__in", ids).All(&rows); err == nil {
		for _, r := range rows {
			out[r.ServerId] = append(out[r.ServerId], vsphere.TagInfo{
				ID: r.TagId, Name: r.TagName, Description: r.TagDescription,
				CategoryID: r.CategoryId, CategoryName: r.CategoryName,
			})
		}
	}
	// Fallback для старых записей, ещё не перезаписанных полным набором.
	var sprs []models.ServerSprRecords
	if _, err := models.ServerSprQS(o).Filter("Id__in", ids).All(&sprs, "Id", "TagName", "TagDescription"); err == nil {
		for _, r := range sprs {
			if len(out[r.Id]) == 0 && (r.TagName != "" || r.TagDescription != "") {
				out[r.Id] = []vsphere.TagInfo{{Name: r.TagName, Description: r.TagDescription}}
			}
		}
	}
	return out
}
