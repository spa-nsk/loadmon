package controllers

import (
	"encoding/json"
	"html/template"
	"loadmon/models"
	"time"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

// SprSrvClusterPerfPeriod отображает динамические графики загрузки кластера
// за произвольный период на основе данных из базы: models.ClusterSprRecords
// (справочник кластеров) -> по Id ищутся связанные models.ClusterRecord
// (агрегаты min/avg/max за период, Date в диапазоне фильтра) -> если для
// конкретной записи ClusterRecord есть подробные данные models.ClusterPerf
// (ClusterPerf.ClusterId = ClusterRecord.Id), они добавляются на график
// отдельным рядом "текущее значение". Полностью аналогичен
// controllers/sprsrvvmperfperiod.go, но для кластера.
//
// Маршрут: /sprsrv/clusterperfperiod/:Vcenter/:Datacenter/:Cluster
func (this *MainController) SprSrvClusterPerfPeriod() {

	vcenter := this.Ctx.Input.Param(":Vcenter")
	datacenter := this.Ctx.Input.Param(":Datacenter")
	cluster := this.Ctx.Input.Param(":Cluster")

	// Проверка сессии централизована в AuthFilter (см. controllers/auth_filter.go).
	RegisterRequest(this, LogTypeViewLoadTable) // график загрузки кластера по данным БД за период

	this.activeContent("sprsrv/clusterperfperiod")

	this.Data["CurVcenter"] = vcenter
	this.Data["CurDatacenter"] = datacenter
	this.Data["CurCluster"] = cluster

	this.Data["ClusterName"] = cluster
	this.Data["RecordCount"] = 0
	this.Data["StorageText"] = ""
	this.Data["UsageText"] = ""
	this.Data["ChartsJSON"] = template.JS("[]")

	flash := beego.NewFlash()

	to := CorrectTimeFilter(time.Now())
	from := to.AddDate(0, 0, -6)

	if s := this.GetString("from"); s != "" {
		if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
			from = t
		}
	}
	if s := this.GetString("to"); s != "" {
		if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
			to = t
		}
	}
	if to.Before(from) {
		from, to = to, from
	}

	this.Data["FromDate"] = from.Format("2006-01-02")
	this.Data["ToDate"] = to.Format("2006-01-02")

	o := orm.NewOrm()

	// 1) поиск кластера в справочнике по vcenter/datacenter/имя
	var sprList []models.ClusterSprRecords
	_, err := o.QueryTable("cluster_spr_records").
		Filter("Vcenter", vcenter).
		Filter("Datacenter", datacenter).
		Filter("Name", cluster).
		Limit(1).
		All(&sprList)

	if err != nil || len(sprList) == 0 {
		flash.Error("Кластер \"%s\" не найден в справочнике (cluster_spr_records).", cluster)
		flash.Store(&this.Controller)
		this.Data["ChartsJSON"] = template.JS("[]")
		this.Data["RecordCount"] = 0
		return
	}
	sprRecord := sprList[0]
	this.Data["ClusterName"] = sprRecord.Name

	// 2) агрегаты min/avg/max за период (ClusterRecord.ClusterId = sprRecord.Id,
	// Date в диапазоне [from, to] включительно)
	var clRecs []models.ClusterRecord
	_, err = o.QueryTable("cluster_record").
		Filter("ClusterId", sprRecord.Id).
		Filter("Date__gte", from.UTC()).
		Filter("Date__lt", to.AddDate(0, 0, 1).UTC()).
		OrderBy("Date").
		All(&clRecs)
	if err != nil {
		flash.Error("Ошибка загрузки данных за период: %v", err)
		flash.Store(&this.Controller)
		this.Data["ChartsJSON"] = template.JS("[]")
		this.Data["RecordCount"] = 0
		return
	}

	this.Data["RecordCount"] = len(clRecs)
	if len(clRecs) > 0 {
		last := clRecs[len(clRecs)-1]
		this.Data["StorageText"] = clusterStorageText(last.AllCapacityGb, last.AllFreeSpaceGb, last.AllPercentUsed)
		this.Data["UsageText"] = clusterUsageSummaryText(clusterUsageSummary{
			TotalCpuMhz: last.TotalCpuMhz, EffectiveCpuMhz: last.EffectiveCpuMhz,
			TotalMemoryMB: last.TotalMemoryMB, EffectiveMemoryMB: last.EffectiveMemoryMB,
			CpuDemandMhz: last.CpuDemandMhz, MemDemandMB: last.MemDemandMB,
			CpuReservationMhz: last.CpuReservationMhz, MemReservationMB: last.MemReservationMB,
			CpuEntitledMhz: last.CpuEntitledMhz, MemEntitledMB: last.MemEntitledMB,
			EffectiveHostCount: last.EffectiveHostCount, PoweredOffVmCount: last.PoweredOffVmCount,
			DrsScore: last.DrsScore, CurrentBalance: last.CurrentBalance, TargetBalance: last.TargetBalance,
			NumVmotions: last.NumVmotions, CurrentFailoverLevel: last.CurrentFailoverLevel,
			ClusterMaintenanceModeStatus: last.ClusterMaintenanceModeStatus, OverallStatus: last.OverallStatus,
			AllocatedCoreCount: int64(last.AllocatedCoreCount), AllocatedMemorySizeGb: int64(last.AllocatedMemorySizeGb),
			CoreTransferRate: last.CoreTransferRate, MemoryTransferRate: last.MemoryTransferRate,
			StorageReadIops: last.StorageReadIops, StorageWriteIops: last.StorageWriteIops,
			StorageReadMBps: last.StorageReadMBps, StorageWriteMBps: last.StorageWriteMBps,
			StorageReadLatencyMs: last.StorageReadLatencyMs, StorageWriteLatencyMs: last.StorageWriteLatencyMs,
		})
	}

	// 3) подробные данные (если есть) - ClusterPerf.ClusterId = ClusterRecord.Id
	// для каждой из найденных записей периода
	clRecIds := make([]int64, 0, len(clRecs))
	for _, r := range clRecs {
		clRecIds = append(clRecIds, r.Id)
	}

	var perfRecs []models.ClusterPerf
	if len(clRecIds) > 0 {
		_, err = o.QueryTable("cluster_perf").
			Filter("ClusterId__in", clRecIds).
			OrderBy("Start").
			All(&perfRecs)
		if err != nil {
			flash.Notice("Подробные данные (cluster_perf) не загружены: %v", err)
		}
	}

	// Новые метрики (CPU utilization/ready, balloon/swap, IOPS) сохраняются
	// в ClusterPerf подробными точками; для них строится график по Raw, без
	// суточных min/avg/max из ClusterRecord.
	charts := []*vmPerfPeriodChart{
		{Title: "CPU, использование", Unit: "%"},
		{Title: "CPU, утилизация", Unit: "%"},
		{Title: "CPU, ready", Unit: "мс"},
		{Title: "CPU, ready max", Unit: "мс"},
		{Title: "Память, использование", Unit: "%"},
		{Title: "Память, balloon", Unit: "МБ"},
		{Title: "Память, swap", Unit: "МБ"},
		{Title: "Диск, использование", Unit: "МБ/с"},
		{Title: "Диск, запись", Unit: "МБ/с"},
		{Title: "Диск, чтение", Unit: "МБ/с"},
		{Title: "Диск, IOPS чтение", Unit: "IOPS"},
		{Title: "Диск, IOPS запись", Unit: "IOPS"},
		{Title: "Диск, задержка чтения", Unit: "мс"},
		{Title: "Диск, задержка записи", Unit: "мс"},
		{Title: "Сеть, использование", Unit: "МБ/с"},
		{Title: "Datastore, занято", Unit: "%"},
		{Title: "CPU, co-stop", Unit: "мс"},
		{Title: "Память, compressed", Unit: "МБ"},
		{Title: "Хосты, диск read IOPS", Unit: "IOPS"},
		{Title: "Хосты, диск write IOPS", Unit: "IOPS"},
		{Title: "Хосты, очередь чтения", Unit: "мс"},
		{Title: "Хосты, очередь записи", Unit: "мс"},
		{Title: "Хосты, сеть dropped Rx", Unit: "пакеты"},
		{Title: "Хосты, сеть dropped Tx", Unit: "пакеты"},
		{Title: "Хосты, сеть errors Rx", Unit: "пакеты"},
		{Title: "Хосты, сеть errors Tx", Unit: "пакеты"},
		{Title: "Хосты, queue depth", Unit: "шт"},
		{Title: "CPU, latency", Unit: "%"},
		{Title: "Память, compression rate", Unit: "КБ/с"},
		{Title: "Память, decompression rate", Unit: "КБ/с"},
		{Title: "Диск, OIO чтение", Unit: "шт"},
		{Title: "Диск, OIO запись", Unit: "шт"},
	}
	for _, c := range charts {
		c.Hint = reportChartHint(c.Title)
		c.Min = make([]vmPerfSeriesPoint, 0, len(clRecs))
		c.Avg = make([]vmPerfSeriesPoint, 0, len(clRecs))
		c.Max = make([]vmPerfSeriesPoint, 0, len(clRecs))
		c.Raw = make([]vmPerfSeriesPoint, 0, len(perfRecs))
	}

	for _, r := range clRecs {
		t := r.Date.UnixMilli()

		charts[0].Min = append(charts[0].Min, vmPerfSeriesPoint{T: t, V: r.Cpu_usage_minimum})
		charts[0].Avg = append(charts[0].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_usage_average})
		charts[0].Max = append(charts[0].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_usage_maximum})

		charts[1].Min = append(charts[1].Min, vmPerfSeriesPoint{T: t, V: r.Cpu_utilization_minimum})
		charts[1].Avg = append(charts[1].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_utilization_average})
		charts[1].Max = append(charts[1].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_utilization_maximum})

		charts[2].Min = append(charts[2].Min, vmPerfSeriesPoint{T: t, V: r.Cpu_ready_minimum})
		charts[2].Avg = append(charts[2].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_ready_average})
		charts[2].Max = append(charts[2].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_ready_maximum})

		charts[4].Min = append(charts[4].Min, vmPerfSeriesPoint{T: t, V: r.Mem_usage_minimum})
		charts[4].Avg = append(charts[4].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_usage_average})
		charts[4].Max = append(charts[4].Max, vmPerfSeriesPoint{T: t, V: r.Mem_usage_maximum})

		charts[5].Min = append(charts[5].Min, vmPerfSeriesPoint{T: t, V: r.Mem_balloon_minimum_mb})
		charts[5].Avg = append(charts[5].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_balloon_average_mb})
		charts[5].Max = append(charts[5].Max, vmPerfSeriesPoint{T: t, V: r.Mem_balloon_maximum_mb})

		charts[6].Min = append(charts[6].Min, vmPerfSeriesPoint{T: t, V: r.Mem_swap_minimum_mb})
		charts[6].Avg = append(charts[6].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_swap_average_mb})
		charts[6].Max = append(charts[6].Max, vmPerfSeriesPoint{T: t, V: r.Mem_swap_maximum_mb})

		charts[7].Min = append(charts[7].Min, vmPerfSeriesPoint{T: t, V: r.Disk_usage_minimum})
		charts[7].Avg = append(charts[7].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_usage_average})
		charts[7].Max = append(charts[7].Max, vmPerfSeriesPoint{T: t, V: r.Disk_usage_maximum})

		charts[8].Min = append(charts[8].Min, vmPerfSeriesPoint{T: t, V: r.Disk_write_minimum})
		charts[8].Avg = append(charts[8].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_write_average})
		charts[8].Max = append(charts[8].Max, vmPerfSeriesPoint{T: t, V: r.Disk_write_maximum})

		charts[9].Min = append(charts[9].Min, vmPerfSeriesPoint{T: t, V: r.Disk_read_minimum})
		charts[9].Avg = append(charts[9].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_read_average})
		charts[9].Max = append(charts[9].Max, vmPerfSeriesPoint{T: t, V: r.Disk_read_maximum})

		charts[10].Min = append(charts[10].Min, vmPerfSeriesPoint{T: t, V: r.Disk_read_iops_minimum})
		charts[10].Avg = append(charts[10].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_read_iops_average})
		charts[10].Max = append(charts[10].Max, vmPerfSeriesPoint{T: t, V: r.Disk_read_iops_maximum})

		charts[11].Min = append(charts[11].Min, vmPerfSeriesPoint{T: t, V: r.Disk_write_iops_minimum})
		charts[11].Avg = append(charts[11].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_write_iops_average})
		charts[11].Max = append(charts[11].Max, vmPerfSeriesPoint{T: t, V: r.Disk_write_iops_maximum})

		charts[12].Min = append(charts[12].Min, vmPerfSeriesPoint{T: t, V: r.Disk_totalReadLatency_minimum})
		charts[12].Avg = append(charts[12].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_totalReadLatency_average})
		charts[12].Max = append(charts[12].Max, vmPerfSeriesPoint{T: t, V: r.Disk_totalReadLatency_maximum})

		charts[13].Min = append(charts[13].Min, vmPerfSeriesPoint{T: t, V: r.Disk_totalWriteLatency_minimum})
		charts[13].Avg = append(charts[13].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_totalWriteLatency_average})
		charts[13].Max = append(charts[13].Max, vmPerfSeriesPoint{T: t, V: r.Disk_totalWriteLatency_maximum})

		charts[14].Min = append(charts[14].Min, vmPerfSeriesPoint{T: t, V: r.Net_usage_minimum})
		charts[14].Avg = append(charts[14].Avg, vmPerfSeriesPoint{T: t, V: r.Net_usage_average})
		charts[14].Max = append(charts[14].Max, vmPerfSeriesPoint{T: t, V: r.Net_usage_maximum})

		// Datastore хранится суточным срезом без min/avg/max; на графике
		// используем линию Avg как фактическое значение на дату.
		charts[15].Avg = append(charts[15].Avg, vmPerfSeriesPoint{T: t, V: r.AllPercentUsed})
		charts[16].Min = append(charts[16].Min, vmPerfSeriesPoint{T: t, V: r.Cpu_costop_minimum})
		charts[16].Avg = append(charts[16].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_costop_average})
		charts[16].Max = append(charts[16].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_costop_maximum})
		charts[17].Min = append(charts[17].Min, vmPerfSeriesPoint{T: t, V: r.Mem_compressed_minimum_mb})
		charts[17].Avg = append(charts[17].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_compressed_average_mb})
		charts[17].Max = append(charts[17].Max, vmPerfSeriesPoint{T: t, V: r.Mem_compressed_maximum_mb})
		charts[18].Min = append(charts[18].Min, vmPerfSeriesPoint{T: t, V: r.Host_disk_read_iops_minimum})
		charts[18].Avg = append(charts[18].Avg, vmPerfSeriesPoint{T: t, V: r.Host_disk_read_iops_average})
		charts[18].Max = append(charts[18].Max, vmPerfSeriesPoint{T: t, V: r.Host_disk_read_iops_maximum})
		charts[19].Min = append(charts[19].Min, vmPerfSeriesPoint{T: t, V: r.Host_disk_write_iops_minimum})
		charts[19].Avg = append(charts[19].Avg, vmPerfSeriesPoint{T: t, V: r.Host_disk_write_iops_average})
		charts[19].Max = append(charts[19].Max, vmPerfSeriesPoint{T: t, V: r.Host_disk_write_iops_maximum})
		charts[20].Min = append(charts[20].Min, vmPerfSeriesPoint{T: t, V: r.Host_disk_queue_read_latency_ms_minimum})
		charts[20].Avg = append(charts[20].Avg, vmPerfSeriesPoint{T: t, V: r.Host_disk_queue_read_latency_ms_average})
		charts[20].Max = append(charts[20].Max, vmPerfSeriesPoint{T: t, V: r.Host_disk_queue_read_latency_ms_maximum})
		charts[21].Min = append(charts[21].Min, vmPerfSeriesPoint{T: t, V: r.Host_disk_queue_write_latency_ms_minimum})
		charts[21].Avg = append(charts[21].Avg, vmPerfSeriesPoint{T: t, V: r.Host_disk_queue_write_latency_ms_average})
		charts[21].Max = append(charts[21].Max, vmPerfSeriesPoint{T: t, V: r.Host_disk_queue_write_latency_ms_maximum})
		charts[22].Min = append(charts[22].Min, vmPerfSeriesPoint{T: t, V: r.Host_net_dropped_rx_minimum})
		charts[22].Avg = append(charts[22].Avg, vmPerfSeriesPoint{T: t, V: r.Host_net_dropped_rx_average})
		charts[22].Max = append(charts[22].Max, vmPerfSeriesPoint{T: t, V: r.Host_net_dropped_rx_maximum})
		charts[23].Min = append(charts[23].Min, vmPerfSeriesPoint{T: t, V: r.Host_net_dropped_tx_minimum})
		charts[23].Avg = append(charts[23].Avg, vmPerfSeriesPoint{T: t, V: r.Host_net_dropped_tx_average})
		charts[23].Max = append(charts[23].Max, vmPerfSeriesPoint{T: t, V: r.Host_net_dropped_tx_maximum})
		charts[24].Min = append(charts[24].Min, vmPerfSeriesPoint{T: t, V: r.Host_net_errors_rx_minimum})
		charts[24].Avg = append(charts[24].Avg, vmPerfSeriesPoint{T: t, V: r.Host_net_errors_rx_average})
		charts[24].Max = append(charts[24].Max, vmPerfSeriesPoint{T: t, V: r.Host_net_errors_rx_maximum})
		charts[25].Min = append(charts[25].Min, vmPerfSeriesPoint{T: t, V: r.Host_net_errors_tx_minimum})
		charts[25].Avg = append(charts[25].Avg, vmPerfSeriesPoint{T: t, V: r.Host_net_errors_tx_average})
		charts[25].Max = append(charts[25].Max, vmPerfSeriesPoint{T: t, V: r.Host_net_errors_tx_maximum})
		charts[26].Min = append(charts[26].Min, vmPerfSeriesPoint{T: t, V: r.Host_disk_max_queue_depth_minimum})
		charts[26].Avg = append(charts[26].Avg, vmPerfSeriesPoint{T: t, V: r.Host_disk_max_queue_depth_average})
		charts[26].Max = append(charts[26].Max, vmPerfSeriesPoint{T: t, V: r.Host_disk_max_queue_depth_maximum})
		charts[27].Min = append(charts[27].Min, vmPerfSeriesPoint{T: t, V: r.Cpu_latency_minimum})
		charts[27].Avg = append(charts[27].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_latency_average})
		charts[27].Max = append(charts[27].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_latency_maximum})
		charts[28].Min = append(charts[28].Min, vmPerfSeriesPoint{T: t, V: r.Mem_compression_rate_minimum_kbps})
		charts[28].Avg = append(charts[28].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_compression_rate_average_kbps})
		charts[28].Max = append(charts[28].Max, vmPerfSeriesPoint{T: t, V: r.Mem_compression_rate_maximum_kbps})
		charts[29].Min = append(charts[29].Min, vmPerfSeriesPoint{T: t, V: r.Mem_decompression_rate_minimum_kbps})
		charts[29].Avg = append(charts[29].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_decompression_rate_average_kbps})
		charts[29].Max = append(charts[29].Max, vmPerfSeriesPoint{T: t, V: r.Mem_decompression_rate_maximum_kbps})
		charts[30].Min = append(charts[30].Min, vmPerfSeriesPoint{T: t, V: r.Disk_read_oio_minimum})
		charts[30].Avg = append(charts[30].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_read_oio_average})
		charts[30].Max = append(charts[30].Max, vmPerfSeriesPoint{T: t, V: r.Disk_read_oio_maximum})
		charts[31].Min = append(charts[31].Min, vmPerfSeriesPoint{T: t, V: r.Disk_write_oio_minimum})
		charts[31].Avg = append(charts[31].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_write_oio_average})
		charts[31].Max = append(charts[31].Max, vmPerfSeriesPoint{T: t, V: r.Disk_write_oio_maximum})
	}

	for _, p := range perfRecs {
		t := p.Start.UnixMilli()
		charts[0].Raw = append(charts[0].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_usage})
		charts[1].Raw = append(charts[1].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_utilization})
		charts[2].Raw = append(charts[2].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_ready_ms})
		charts[3].Raw = append(charts[3].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_ready_max_ms})
		charts[4].Raw = append(charts[4].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_usage})
		charts[5].Raw = append(charts[5].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_balloon_mb})
		charts[6].Raw = append(charts[6].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_swap_mb})
		charts[7].Raw = append(charts[7].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_usage})
		charts[8].Raw = append(charts[8].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_write})
		charts[9].Raw = append(charts[9].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_read})
		charts[10].Raw = append(charts[10].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_read_iops})
		charts[11].Raw = append(charts[11].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_write_iops})
		charts[12].Raw = append(charts[12].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_totalReadLatency})
		charts[13].Raw = append(charts[13].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_totalWriteLatency})
		charts[14].Raw = append(charts[14].Raw, vmPerfSeriesPoint{T: t, V: p.Net_usage})
		charts[16].Raw = append(charts[16].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_costop_ms})
		charts[17].Raw = append(charts[17].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_compressed_mb})
		charts[18].Raw = append(charts[18].Raw, vmPerfSeriesPoint{T: t, V: p.Host_disk_read_iops})
		charts[19].Raw = append(charts[19].Raw, vmPerfSeriesPoint{T: t, V: p.Host_disk_write_iops})
		charts[20].Raw = append(charts[20].Raw, vmPerfSeriesPoint{T: t, V: p.Host_disk_queue_read_latency_ms})
		charts[21].Raw = append(charts[21].Raw, vmPerfSeriesPoint{T: t, V: p.Host_disk_queue_write_latency_ms})
		charts[22].Raw = append(charts[22].Raw, vmPerfSeriesPoint{T: t, V: p.Host_net_dropped_rx})
		charts[23].Raw = append(charts[23].Raw, vmPerfSeriesPoint{T: t, V: p.Host_net_dropped_tx})
		charts[24].Raw = append(charts[24].Raw, vmPerfSeriesPoint{T: t, V: p.Host_net_errors_rx})
		charts[25].Raw = append(charts[25].Raw, vmPerfSeriesPoint{T: t, V: p.Host_net_errors_tx})
		charts[26].Raw = append(charts[26].Raw, vmPerfSeriesPoint{T: t, V: p.Host_disk_max_queue_depth})
		charts[27].Raw = append(charts[27].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_latency_pct})
		charts[28].Raw = append(charts[28].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_compression_rate_kbps})
		charts[29].Raw = append(charts[29].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_decompression_rate_kbps})
		charts[30].Raw = append(charts[30].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_read_oio})
		charts[31].Raw = append(charts[31].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_write_oio})
	}

	b, jerr := json.Marshal(charts)
	if jerr != nil {
		flash.Error("Ошибка подготовки данных графиков: %v", jerr)
		flash.Store(&this.Controller)
		this.Data["ChartsJSON"] = template.JS("[]")
		return
	}

	this.Data["ChartsJSON"] = template.JS(b)
}
