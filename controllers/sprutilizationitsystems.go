package controllers

import (
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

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
	this.Data["ITSystemSpr"] = itsystem.ImportITSystemSpr()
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
	payload, err := buildUtil3DData(o, mode, from, to, now)
	if err != nil {
		this.Ctx.Output.SetStatus(http.StatusInternalServerError)
		this.Data["json"] = map[string]string{"error": err.Error()}
		this.ServeJSON()
		return
	}
	itKey := strings.TrimSpace(this.GetString("it"))
	itSystems := buildUtil3DITSystems(o, payload, from, to, itKey)
	isAdmin := false
	if sess, ok := this.GetSession("loadmon").(models.LoadFilter); ok {
		priv, _ := sess.Map["privilage"].(int)
		isAdmin = priv == 3
	}
	this.Data["json"] = struct {
		Mode      string           `json:"mode"`
		From      string           `json:"from"`
		To        string           `json:"to"`
		Generated string           `json:"generated"`
		IsAdmin   bool             `json:"isAdmin"`
		ITSystems []util3DITSystem `json:"itSystems"`
	}{
		Mode: mode, From: payload.From, To: payload.To, Generated: payload.Generated,
		IsAdmin: isAdmin, ITSystems: itSystems,
	}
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
	ZabbixHostId  int64   `json:"zabbixHostId,omitempty"`
	Source        string  `json:"source,omitempty"`
}

// util3DITSystem — карточка одной ИТ-системы со всеми её серверами.
type util3DITSystem struct {
	Key           string           `json:"key"`
	Name          string           `json:"name"`
	ServerCount   int              `json:"serverCount"`
	VMCount       int              `json:"vmCount"`
	HWCount       int              `json:"hwCount"`
	Cores         int              `json:"cores"`
	RamGb         float64          `json:"ramGb"`
	DiskGb        float64          `json:"diskGb"`
	CpuPct        float64          `json:"cpuPct"`
	MemPct        float64          `json:"memPct"`
	DiskPct       float64          `json:"diskPct"`
	DiskKnown     bool             `json:"diskKnown"`
	DiskReadMb    float64          `json:"diskReadMb"`
	DiskWriteMb   float64          `json:"diskWriteMb"`
	DiskReadIops  float64          `json:"diskReadIops"`
	DiskWriteIops float64          `json:"diskWriteIops"`
	NetMb         float64          `json:"netMb"`
	HasData       bool             `json:"hasData"`
	Points        []util3DPoint    `json:"points,omitempty"`
	Servers       []util3DITServer `json:"servers"`
}

// buildUtil3DITSystems собирает карточки ИТ-систем по ServerSprRecords.ITSystemKey.
// Метрики VM берутся из уже построенного payload (тот же источник, что у
// карточек кластеров/3D), аппаратных серверов — из последнего ServerMetric
// в выбранном диапазоне (Zabbix/SCOM).
func buildUtil3DITSystems(o orm.Ormer, payload *util3DPayload, from, to time.Time, itKey string) []util3DITSystem {
	if payload == nil {
		return nil
	}
	vmByID := map[int64]util3DVM{}
	vmByKey := map[string]util3DVM{}
	for si := range payload.Sites {
		for ci := range payload.Sites[si].Clusters {
			cl := &payload.Sites[si].Clusters[ci]
			for hi := range cl.Hosts {
				for vi := range cl.Hosts[hi].VMs {
					v := cl.Hosts[hi].VMs[vi]
					if v.Id > 0 && v.Source != "current" {
						vmByID[v.Id] = v
					}
					key := cl.Vcenter + "/" + cl.Datacenter + "/" + cl.Name + "/" + v.Name
					vmByKey[key] = v
				}
			}
		}
	}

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

	cols := []string{"Id", "Type", "Name", "NameFQDN", "Vcenter", "Datacenter", "Cluster",
		"VMSprId", "ZabbixHostId", "ScomHostId", "ITSystemKey", "Active", "Stat",
		"CPULogical", "MemSize", "DiskSize"}
	var sprs []models.ServerSprRecords
	qs := models.ServerSprQS(o).Exclude("ITSystemKey", "").Filter("Active", 1)
	if itKey != "" {
		qs = qs.Filter("ITSystemKey", itKey)
	}
	if _, err := qs.All(&sprs, cols...); err != nil {
		return nil
	}

	// В режиме «Сейчас» метрики VM берём напрямую через gRPC-снимок
	// vspheremetrics (не полагаемся только на уже собранный 3D-payload,
	// где VM может отсутствовать из-за привязки к хосту/кластеру).
	var currentVMs map[string]*vsphere.VMPoint
	loadCurrentVMs := func() {
		if currentVMs != nil {
			return
		}
		currentVMs = map[string]*vsphere.VMPoint{}
		for _, vp := range grpcclient.LoadVMListFull("all", "all", "all", "all") {
			if vp == nil {
				continue
			}
			key := vp.Vcenter + "/" + vp.Datacenter + "/" + vp.Cluster + "/" + vp.Name
			currentVMs[key] = vp
		}
	}

	systems := map[string]*util3DITSystem{}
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
			srv := util3DITServer{Id: spr.Id, Name: name, Kind: "vm", Type: spr.Type,
				Vcenter: spr.Vcenter, Datacenter: spr.Datacenter, Cluster: spr.Cluster,
				VmName: spr.Name, Source: "нет данных"}
			var vm util3DVM
			var ok bool
			if payload.Mode == "current" {
				loadCurrentVMs()
				if vp := currentVMs[composite]; vp != nil {
					vm = util3DVMFromPoint(vp)
					ok = true
				}
			}
			if !ok {
				vm, ok = vmByID[spr.VMSprId]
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

	loadUtil3DITSeries(o, payload.Mode, from, to, systems)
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
	return out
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

// loadUtil3DITSeries строит агрегированные точки CPU/RAM/диск по каждой
// ИТ-системе из суточных VMRecord / VMPerfRecord и ServerMetric.
func loadUtil3DITSeries(o orm.Ormer, mode string, from, to time.Time, systems map[string]*util3DITSystem) {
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
	addRows := func(sql string, useDisk bool) {
		var rows []orm.Params
		if _, err := o.Raw(sql, seriesFrom, seriesTo).Values(&rows); err != nil {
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
	} else {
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
