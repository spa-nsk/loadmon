package controllers

import (
	"encoding/json"
	"html/template"
	"loadmon/grpcclient"
	vsphere "loadmon/vspheremetrics"
	"sort"
	"time"

	beego "github.com/beego/beego/v2/server/web"
)

// SprSrvHostPerfDay отображает графики метрик хоста за текущий день.
// Маршрут: /sprsrv/hostperfday/:Vcenter/:Datacenter/:Cluster/:Host
func (this *MainController) SprSrvHostPerfDay() {
	vcenter := this.Ctx.Input.Param(":Vcenter")
	datacenter := this.Ctx.Input.Param(":Datacenter")
	cluster := this.Ctx.Input.Param(":Cluster")
	hostname := this.Ctx.Input.Param(":Host")

	RegisterRequest(this, LogTypeViewLoadTable)
	this.activeContent("sprsrv/hostperfday")
	this.Data["CurVcenter"] = vcenter
	this.Data["CurDatacenter"] = datacenter
	this.Data["CurCluster"] = cluster
	this.Data["CurVM"] = hostname
	this.Data["VMName"] = hostname
	this.Data["VMHostName"] = ""
	this.Data["ServerTitleName"] = hostname
	this.Data["ServerResourcesText"] = ""
	this.Data["ChartsJSON"] = template.JS("[]")
	this.Data["PerfCount"] = 0

	flash := beego.NewFlash()
	keys := grpcclient.LoadHostListKey(vcenter, datacenter, cluster, hostname)
	if len(keys) == 0 {
		flash.Error("Хост не найден: %s", hostname)
		flash.Store(&this.Controller)
		return
	}
	key := keys[0]
	host := grpcclient.GetHostByKey(key)
	perf := grpcclient.LoadHostMetrics(key)
	if host == nil && len(perf) == 0 {
		flash.Error("Хост не найден: %s", hostname)
		flash.Store(&this.Controller)
		return
	}
	if host != nil && host.Name != "" {
		this.Data["VMName"] = host.Name
		this.Data["ServerTitleName"] = host.Name
		this.Data["CurVM"] = host.Name
	}

	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dayEnd := dayStart.Add(24 * time.Hour)
	today := make([]*vsphere.HSPerf, 0, len(perf))
	for _, p := range perf {
		if p == nil || p.Start.Before(dayStart) || !p.Start.Before(dayEnd) {
			continue
		}
		today = append(today, p)
	}
	sort.Slice(today, func(i, j int) bool { return today[i].Start.Before(today[j].Start) })
	this.Data["PerfCount"] = len(today)

	charts := []vmPerfChartData{
		{Title: "CPU, использование", Unit: "%", Series: map[string][]vmPerfSeriesPoint{"CPU usage": make([]vmPerfSeriesPoint, 0, len(today))}},
		{Title: "CPU, утилизация", Unit: "%", Series: map[string][]vmPerfSeriesPoint{"CPU utilization": make([]vmPerfSeriesPoint, 0, len(today))}},
		{Title: "Память, использование", Unit: "%", Series: map[string][]vmPerfSeriesPoint{"MEM usage": make([]vmPerfSeriesPoint, 0, len(today))}},
		{Title: "Диск, использование", Unit: "МБ/с", Series: map[string][]vmPerfSeriesPoint{"Disk usage": make([]vmPerfSeriesPoint, 0, len(today))}},
		{Title: "Диск, чтение/запись", Unit: "МБ/с", Series: map[string][]vmPerfSeriesPoint{"Disk read": make([]vmPerfSeriesPoint, 0, len(today)), "Disk write": make([]vmPerfSeriesPoint, 0, len(today))}},
		{Title: "Диск, IOPS", Unit: "IOPS", Series: map[string][]vmPerfSeriesPoint{"Read IOPS": make([]vmPerfSeriesPoint, 0, len(today)), "Write IOPS": make([]vmPerfSeriesPoint, 0, len(today))}},
		{Title: "Диск, задержки", Unit: "мс", Series: map[string][]vmPerfSeriesPoint{"Read latency": make([]vmPerfSeriesPoint, 0, len(today)), "Write latency": make([]vmPerfSeriesPoint, 0, len(today))}},
		{Title: "Диск, очередь", Unit: "мс / шт", Series: map[string][]vmPerfSeriesPoint{"Queue read": make([]vmPerfSeriesPoint, 0, len(today)), "Queue write": make([]vmPerfSeriesPoint, 0, len(today)), "Max queue depth": make([]vmPerfSeriesPoint, 0, len(today))}},
		{Title: "Сеть, использование", Unit: "МБ/с", Series: map[string][]vmPerfSeriesPoint{"Net usage": make([]vmPerfSeriesPoint, 0, len(today))}},
		{Title: "Сеть, dropped/errors", Unit: "пакеты", Series: map[string][]vmPerfSeriesPoint{"Dropped Rx": make([]vmPerfSeriesPoint, 0, len(today)), "Dropped Tx": make([]vmPerfSeriesPoint, 0, len(today)), "Errors Rx": make([]vmPerfSeriesPoint, 0, len(today)), "Errors Tx": make([]vmPerfSeriesPoint, 0, len(today))}},
	}
	for i := range charts {
		charts[i].Hint = reportChartHint(charts[i].Title)
	}
	for _, p := range today {
		t := p.Start.UnixMilli()
		charts[0].Series["CPU usage"] = append(charts[0].Series["CPU usage"], vmPerfSeriesPoint{T: t, V: p.CPUUsage})
		charts[1].Series["CPU utilization"] = append(charts[1].Series["CPU utilization"], vmPerfSeriesPoint{T: t, V: p.CPUUtilization})
		charts[2].Series["MEM usage"] = append(charts[2].Series["MEM usage"], vmPerfSeriesPoint{T: t, V: p.MemUsage})
		charts[3].Series["Disk usage"] = append(charts[3].Series["Disk usage"], vmPerfSeriesPoint{T: t, V: p.DiskUsage})
		charts[4].Series["Disk read"] = append(charts[4].Series["Disk read"], vmPerfSeriesPoint{T: t, V: p.DiskRead})
		charts[4].Series["Disk write"] = append(charts[4].Series["Disk write"], vmPerfSeriesPoint{T: t, V: p.DiskWrite})
		charts[5].Series["Read IOPS"] = append(charts[5].Series["Read IOPS"], vmPerfSeriesPoint{T: t, V: p.DiskReadIOPS})
		charts[5].Series["Write IOPS"] = append(charts[5].Series["Write IOPS"], vmPerfSeriesPoint{T: t, V: p.DiskWriteIOPS})
		charts[6].Series["Read latency"] = append(charts[6].Series["Read latency"], vmPerfSeriesPoint{T: t, V: p.DiskTotalReadLatency})
		charts[6].Series["Write latency"] = append(charts[6].Series["Write latency"], vmPerfSeriesPoint{T: t, V: p.DiskTotalWriteLatency})
		charts[7].Series["Queue read"] = append(charts[7].Series["Queue read"], vmPerfSeriesPoint{T: t, V: p.DiskQueueReadLatencyMs})
		charts[7].Series["Queue write"] = append(charts[7].Series["Queue write"], vmPerfSeriesPoint{T: t, V: p.DiskQueueWriteLatencyMs})
		charts[7].Series["Max queue depth"] = append(charts[7].Series["Max queue depth"], vmPerfSeriesPoint{T: t, V: p.DiskMaxQueueDepth})
		charts[8].Series["Net usage"] = append(charts[8].Series["Net usage"], vmPerfSeriesPoint{T: t, V: p.NetUsage})
		charts[9].Series["Dropped Rx"] = append(charts[9].Series["Dropped Rx"], vmPerfSeriesPoint{T: t, V: p.NetDroppedRx})
		charts[9].Series["Dropped Tx"] = append(charts[9].Series["Dropped Tx"], vmPerfSeriesPoint{T: t, V: p.NetDroppedTx})
		charts[9].Series["Errors Rx"] = append(charts[9].Series["Errors Rx"], vmPerfSeriesPoint{T: t, V: p.NetErrorsRx})
		charts[9].Series["Errors Tx"] = append(charts[9].Series["Errors Tx"], vmPerfSeriesPoint{T: t, V: p.NetErrorsTx})
	}
	b, jerr := json.Marshal(charts)
	if jerr != nil {
		flash.Error("Ошибка подготовки данных графиков: %v", jerr)
		flash.Store(&this.Controller)
		return
	}
	this.Data["ChartsJSON"] = template.JS(b)
}
