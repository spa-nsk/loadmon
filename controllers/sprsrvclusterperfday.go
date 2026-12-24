package controllers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"loadmon/grpcclient"
	vsphere "loadmon/vspheremetrics"
	"sort"
	"strings"
	"time"

	beego "github.com/beego/beego/v2/server/web"
)

// clusterUsageSummary — готовые агрегаты vSphere Cluster (effective/
// demand/reservation/entitlement, DRS/HA), которые показываются строкой в
// заголовке отчётов кластера.
type clusterUsageSummary struct {
	TotalCpuMhz                  int64
	EffectiveCpuMhz              int64
	TotalMemoryMB                int64
	EffectiveMemoryMB            int64
	CpuDemandMhz                 int64
	MemDemandMB                  int64
	CpuReservationMhz            int64
	MemReservationMB             int64
	CpuEntitledMhz               int64
	MemEntitledMB                int64
	EffectiveHostCount           int64
	PoweredOffVmCount            int64
	DrsScore                     int64
	CurrentBalance               int64
	TargetBalance                int64
	NumVmotions                  int64
	CurrentFailoverLevel         int64
	ClusterMaintenanceModeStatus string
	OverallStatus                string
	AllocatedCoreCount           int64
	AllocatedMemorySizeGb        int64
	CoreTransferRate             float64
	MemoryTransferRate           float64
	StorageReadIops              float64
	StorageWriteIops             float64
	StorageReadMBps              float64
	StorageWriteMBps             float64
	StorageReadLatencyMs         float64
	StorageWriteLatencyMs        float64
}

func clusterUsageSummaryText(u clusterUsageSummary) string {
	parts := make([]string, 0, 6)
	if u.TotalCpuMhz > 0 || u.EffectiveCpuMhz > 0 || u.CpuDemandMhz > 0 {
		parts = append(parts, fmt.Sprintf("CPU: эфф. %d / всего %d МГц, demand %d, entitlement %d, reservation %d",
			u.EffectiveCpuMhz, u.TotalCpuMhz, u.CpuDemandMhz, u.CpuEntitledMhz, u.CpuReservationMhz))
	}
	if u.TotalMemoryMB > 0 || u.EffectiveMemoryMB > 0 || u.MemDemandMB > 0 {
		parts = append(parts, fmt.Sprintf("RAM: эфф. %d / всего %d МБ, demand %d, entitlement %d, reservation %d",
			u.EffectiveMemoryMB, u.TotalMemoryMB, u.MemDemandMB, u.MemEntitledMB, u.MemReservationMB))
	}
	if u.EffectiveHostCount > 0 {
		parts = append(parts, fmt.Sprintf("эфф. хостов: %d", u.EffectiveHostCount))
	}
	if u.PoweredOffVmCount > 0 {
		parts = append(parts, fmt.Sprintf("выключенных ВМ: %d", u.PoweredOffVmCount))
	}
	if u.DrsScore != 0 || u.CurrentBalance != 0 || u.TargetBalance != 0 || u.NumVmotions != 0 {
		parts = append(parts, fmt.Sprintf("DRS: score %d, balance %d/%d, vmotions %d",
			u.DrsScore, u.CurrentBalance, u.TargetBalance, u.NumVmotions))
	}
	if u.CurrentFailoverLevel != 0 {
		parts = append(parts, fmt.Sprintf("HA failover: %d", u.CurrentFailoverLevel))
	}
	if u.ClusterMaintenanceModeStatus != "" {
		parts = append(parts, "maintenance: "+u.ClusterMaintenanceModeStatus)
	}
	if u.OverallStatus != "" {
		parts = append(parts, "статус: "+u.OverallStatus)
	}
	if u.AllocatedCoreCount > 0 || u.CoreTransferRate > 0 || u.AllocatedMemorySizeGb > 0 || u.MemoryTransferRate > 0 {
		parts = append(parts, fmt.Sprintf("overcommit: CPU %d ядер (%.2fx), RAM %d ГБ (%.2fx)",
			u.AllocatedCoreCount, u.CoreTransferRate, u.AllocatedMemorySizeGb, u.MemoryTransferRate))
	}
	if u.StorageReadIops > 0 || u.StorageWriteIops > 0 || u.StorageReadMBps > 0 || u.StorageWriteMBps > 0 {
		parts = append(parts, fmt.Sprintf("Datastore perf: read %.1f / write %.1f IOPS, read %.1f / write %.1f МБ/с, latency %.2f / %.2f мс",
			u.StorageReadIops, u.StorageWriteIops, u.StorageReadMBps, u.StorageWriteMBps, u.StorageReadLatencyMs, u.StorageWriteLatencyMs))
	}
	return strings.Join(parts, " · ")
}

// SprSrvClusterPerfDay отображает динамические графики по всем метрикам
// производительности кластера (vsphere.Cluster.Perf, []*CLPerf) за текущий
// календарный день. Полностью аналогичен controllers/sprsrvvmperfday.go,
// но источником данных служит один кластер (grpcclient.GetClusterFull),
// а не одна виртуальная машина.
//
// Маршрут: /sprsrv/clusterperfday/:Vcenter/:Datacenter/:Cluster
func (this *MainController) SprSrvClusterPerfDay() {

	vcenter := this.Ctx.Input.Param(":Vcenter")
	datacenter := this.Ctx.Input.Param(":Datacenter")
	cluster := this.Ctx.Input.Param(":Cluster")

	// Проверка сессии централизована в AuthFilter (см. controllers/auth_filter.go).
	RegisterRequest(this, LogTypeViewLoadTable) // график загрузки кластера за текущий день

	this.activeContent("sprsrv/clusterperfday")

	this.Data["CurVcenter"] = vcenter
	this.Data["CurDatacenter"] = datacenter
	this.Data["CurCluster"] = cluster

	// значения по умолчанию - шаблон читает их до того, как загрузка
	// кластера могла их переопределить (см. аналогичный приём в
	// sprsrvvmperfday.go)
	this.Data["ClusterName"] = cluster
	this.Data["ChartsJSON"] = template.JS("[]")
	this.Data["PerfCount"] = 0
	this.Data["StorageText"] = ""
	this.Data["UsageText"] = ""

	flash := beego.NewFlash()

	cl := grpcclient.GetClusterFull(vcenter, datacenter, cluster)
	if cl == nil {
		flash.Error("Кластер не найден: %s / %s / %s", vcenter, datacenter, cluster)
		flash.Store(&this.Controller)
		return
	}

	this.Data["ClusterName"] = cl.Name
	this.Data["StorageText"] = clusterStorageText(cl.AllCapacityGb, cl.AllFreeSpaceGb, cl.AllPercentUsed)
	this.Data["UsageText"] = clusterUsageSummaryText(clusterUsageSummary{
		TotalCpuMhz: cl.TotalCpuMhz, EffectiveCpuMhz: cl.EffectiveCpuMhz,
		TotalMemoryMB: cl.TotalMemoryMB, EffectiveMemoryMB: cl.EffectiveMemoryMB,
		CpuDemandMhz: cl.CpuDemandMhz, MemDemandMB: cl.MemDemandMB,
		CpuReservationMhz: cl.CpuReservationMhz, MemReservationMB: cl.MemReservationMB,
		CpuEntitledMhz: cl.CpuEntitledMhz, MemEntitledMB: cl.MemEntitledMB,
		EffectiveHostCount: cl.EffectiveHostCount, PoweredOffVmCount: cl.PoweredOffVmCount,
		DrsScore: cl.DrsScore, CurrentBalance: cl.CurrentBalance, TargetBalance: cl.TargetBalance,
		NumVmotions: cl.NumVmotions, CurrentFailoverLevel: cl.CurrentFailoverLevel,
		ClusterMaintenanceModeStatus: cl.ClusterMaintenanceModeStatus, OverallStatus: cl.OverallStatus,
		AllocatedCoreCount: int64(cl.AllocatedCoreCount), AllocatedMemorySizeGb: int64(cl.AllocatedMemorySizeGb),
		CoreTransferRate: cl.CoreTransferRate, MemoryTransferRate: cl.MemoryTransferRate,
		StorageReadIops: cl.StorageReadIops, StorageWriteIops: cl.StorageWriteIops,
		StorageReadMBps: cl.StorageReadMBps, StorageWriteMBps: cl.StorageWriteMBps,
		StorageReadLatencyMs: cl.StorageReadLatencyMs, StorageWriteLatencyMs: cl.StorageWriteLatencyMs,
	})

	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dayEnd := dayStart.Add(24 * time.Hour)

	todayPerf := make([]*vsphere.CLPerf, 0, len(cl.Perf))
	for _, p := range cl.Perf {
		if p == nil {
			continue
		}
		if p.Start.Before(dayStart) || !p.Start.Before(dayEnd) {
			continue
		}
		todayPerf = append(todayPerf, p)
	}
	sort.Slice(todayPerf, func(i, j int) bool {
		return todayPerf[i].Start.Before(todayPerf[j].Start)
	})

	this.Data["PerfCount"] = len(todayPerf)

	// группировка метрик по графикам - те же смысловые группы, что и для
	// ВМ (CPU, память, диск, сеть), плюс отдельный график загрузки CPU в %
	// от выделенных ресурсов (CPUUtilization), специфичный для кластера.
	// CPU ready, balloon/swap и IOPS агрегируются из VMPoint.Perf (см.
	// vspheremetrics.perf_cluster.go).
	charts := []vmPerfChartData{
		{Title: "CPU, использование", Unit: "%", Series: map[string][]vmPerfSeriesPoint{
			"CPU usage": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "CPU, утилизация", Unit: "%", Series: map[string][]vmPerfSeriesPoint{
			"CPU utilization": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "CPU, ready", Unit: "мс", Series: map[string][]vmPerfSeriesPoint{
			"CPU ready":     make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"CPU ready max": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Память, использование", Unit: "%", Series: map[string][]vmPerfSeriesPoint{
			"MEM usage": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Память, balloon/swap", Unit: "МБ", Series: map[string][]vmPerfSeriesPoint{
			"Memory balloon": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Memory swapped": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Диск, использование", Unit: "МБ/с", Series: map[string][]vmPerfSeriesPoint{
			"Disk usage": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Диск, чтение/запись", Unit: "МБ/с", Series: map[string][]vmPerfSeriesPoint{
			"Disk read":  make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Disk write": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Диск, IOPS", Unit: "IOPS", Series: map[string][]vmPerfSeriesPoint{
			"Read IOPS":  make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Write IOPS": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Диск, задержки", Unit: "мс", Series: map[string][]vmPerfSeriesPoint{
			"Read latency":  make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Write latency": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Сеть, использование", Unit: "МБ/с", Series: map[string][]vmPerfSeriesPoint{
			"Net usage": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Сеть, приём/передача", Unit: "МБ/с", Series: map[string][]vmPerfSeriesPoint{
			"Net received":    make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Net transmitted": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Datastore, занято", Unit: "%", Series: map[string][]vmPerfSeriesPoint{
			"Storage used %": make([]vmPerfSeriesPoint, 0, 1),
		}},
		{Title: "CPU, co-stop", Unit: "мс", Series: map[string][]vmPerfSeriesPoint{
			"CPU co-stop":     make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"CPU co-stop max": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Память, compressed", Unit: "МБ", Series: map[string][]vmPerfSeriesPoint{
			"Memory compressed": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Хосты, диск IOPS", Unit: "IOPS", Series: map[string][]vmPerfSeriesPoint{
			"Host read IOPS":  make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Host write IOPS": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Хосты, очередь диска", Unit: "мс / шт", Series: map[string][]vmPerfSeriesPoint{
			"Queue read":  make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Queue write": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Queue depth": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Хосты, сеть dropped", Unit: "пакеты", Series: map[string][]vmPerfSeriesPoint{
			"Dropped Rx": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Dropped Tx": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Хосты, сеть errors", Unit: "пакеты", Series: map[string][]vmPerfSeriesPoint{
			"Errors Rx": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Errors Tx": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "CPU, latency", Unit: "%", Series: map[string][]vmPerfSeriesPoint{
			"CPU latency": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Память, compression/decompression", Unit: "КБ/с", Series: map[string][]vmPerfSeriesPoint{
			"Compression rate":   make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Decompression rate": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Диск, outstanding I/O", Unit: "шт", Series: map[string][]vmPerfSeriesPoint{
			"Read outstanding IO":  make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Write outstanding IO": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
	}
	for i := range charts {
		charts[i].Hint = reportChartHint(charts[i].Title)
	}

	for _, p := range todayPerf {
		t := p.Start.UnixMilli()
		charts[0].Series["CPU usage"] = append(charts[0].Series["CPU usage"], vmPerfSeriesPoint{T: t, V: p.CPUUsage})
		charts[1].Series["CPU utilization"] = append(charts[1].Series["CPU utilization"], vmPerfSeriesPoint{T: t, V: p.CPUUtilization})
		charts[2].Series["CPU ready"] = append(charts[2].Series["CPU ready"], vmPerfSeriesPoint{T: t, V: p.CPUReadyMs})
		charts[2].Series["CPU ready max"] = append(charts[2].Series["CPU ready max"], vmPerfSeriesPoint{T: t, V: p.CPUReadyMaxMs})
		charts[3].Series["MEM usage"] = append(charts[3].Series["MEM usage"], vmPerfSeriesPoint{T: t, V: p.MemUsage})
		charts[4].Series["Memory balloon"] = append(charts[4].Series["Memory balloon"], vmPerfSeriesPoint{T: t, V: p.MemBalloonMB})
		charts[4].Series["Memory swapped"] = append(charts[4].Series["Memory swapped"], vmPerfSeriesPoint{T: t, V: p.MemSwapMB})
		charts[5].Series["Disk usage"] = append(charts[5].Series["Disk usage"], vmPerfSeriesPoint{T: t, V: p.DiskUsage})
		charts[6].Series["Disk read"] = append(charts[6].Series["Disk read"], vmPerfSeriesPoint{T: t, V: p.DiskRead})
		charts[6].Series["Disk write"] = append(charts[6].Series["Disk write"], vmPerfSeriesPoint{T: t, V: p.DiskWrite})
		charts[7].Series["Read IOPS"] = append(charts[7].Series["Read IOPS"], vmPerfSeriesPoint{T: t, V: p.DiskReadIOPS})
		charts[7].Series["Write IOPS"] = append(charts[7].Series["Write IOPS"], vmPerfSeriesPoint{T: t, V: p.DiskWriteIOPS})
		charts[8].Series["Read latency"] = append(charts[8].Series["Read latency"], vmPerfSeriesPoint{T: t, V: p.DiskTotalReadLatency})
		charts[8].Series["Write latency"] = append(charts[8].Series["Write latency"], vmPerfSeriesPoint{T: t, V: p.DiskTotalWriteLatency})
		charts[9].Series["Net usage"] = append(charts[9].Series["Net usage"], vmPerfSeriesPoint{T: t, V: p.NetUsage})
		charts[10].Series["Net received"] = append(charts[10].Series["Net received"], vmPerfSeriesPoint{T: t, V: p.NetReceived})
		charts[10].Series["Net transmitted"] = append(charts[10].Series["Net transmitted"], vmPerfSeriesPoint{T: t, V: p.NetTransmitted})
		charts[12].Series["CPU co-stop"] = append(charts[12].Series["CPU co-stop"], vmPerfSeriesPoint{T: t, V: p.CPUCostopMs})
		charts[12].Series["CPU co-stop max"] = append(charts[12].Series["CPU co-stop max"], vmPerfSeriesPoint{T: t, V: p.CPUCostopMaxMs})
		charts[13].Series["Memory compressed"] = append(charts[13].Series["Memory compressed"], vmPerfSeriesPoint{T: t, V: p.MemCompressedMB})
		charts[14].Series["Host read IOPS"] = append(charts[14].Series["Host read IOPS"], vmPerfSeriesPoint{T: t, V: p.HostDiskReadIOPS})
		charts[14].Series["Host write IOPS"] = append(charts[14].Series["Host write IOPS"], vmPerfSeriesPoint{T: t, V: p.HostDiskWriteIOPS})
		charts[15].Series["Queue read"] = append(charts[15].Series["Queue read"], vmPerfSeriesPoint{T: t, V: p.HostDiskQueueReadLatencyMs})
		charts[15].Series["Queue write"] = append(charts[15].Series["Queue write"], vmPerfSeriesPoint{T: t, V: p.HostDiskQueueWriteLatencyMs})
		charts[15].Series["Queue depth"] = append(charts[15].Series["Queue depth"], vmPerfSeriesPoint{T: t, V: p.HostDiskMaxQueueDepth})
		charts[16].Series["Dropped Rx"] = append(charts[16].Series["Dropped Rx"], vmPerfSeriesPoint{T: t, V: p.HostNetDroppedRx})
		charts[16].Series["Dropped Tx"] = append(charts[16].Series["Dropped Tx"], vmPerfSeriesPoint{T: t, V: p.HostNetDroppedTx})
		charts[17].Series["Errors Rx"] = append(charts[17].Series["Errors Rx"], vmPerfSeriesPoint{T: t, V: p.HostNetErrorsRx})
		charts[17].Series["Errors Tx"] = append(charts[17].Series["Errors Tx"], vmPerfSeriesPoint{T: t, V: p.HostNetErrorsTx})
		charts[18].Series["CPU latency"] = append(charts[18].Series["CPU latency"], vmPerfSeriesPoint{T: t, V: p.CPULatencyPct})
		charts[19].Series["Compression rate"] = append(charts[19].Series["Compression rate"], vmPerfSeriesPoint{T: t, V: p.MemCompressionRateKBps})
		charts[19].Series["Decompression rate"] = append(charts[19].Series["Decompression rate"], vmPerfSeriesPoint{T: t, V: p.MemDecompressionRateKBps})
		charts[20].Series["Read outstanding IO"] = append(charts[20].Series["Read outstanding IO"], vmPerfSeriesPoint{T: t, V: p.DiskReadOIO})
		charts[20].Series["Write outstanding IO"] = append(charts[20].Series["Write outstanding IO"], vmPerfSeriesPoint{T: t, V: p.DiskWriteOIO})
	}
	// Ёмкость datastore'ов - текущий срез кластера (исторические значения
	// доступны в /clusterperfperiod по ClusterRecord).
	charts[11].Series["Storage used %"] = append(charts[11].Series["Storage used %"], vmPerfSeriesPoint{T: time.Now().UnixMilli(), V: cl.AllPercentUsed})

	b, jerr := json.Marshal(charts)
	if jerr != nil {
		flash.Error("Ошибка подготовки данных графиков: %v", jerr)
		flash.Store(&this.Controller)
		this.Data["ChartsJSON"] = template.JS("[]")
		return
	}

	this.Data["ChartsJSON"] = template.JS(b)
}

// clusterStorageText формирует краткую сводку по ёмкости datastore'ов
// кластера для заголовка отчётов /sprsrv/clusterperfday и
// /sprsrv/clusterperfperiod. Пустая строка, если ёмкость не определена.
func clusterStorageText(capacity, free, used float64) string {
	if capacity <= 0 {
		return ""
	}
	return fmt.Sprintf("Datastore: %.1f ГБ всего, %.1f ГБ свободно, %.1f%% занято", capacity, free, used)
}
