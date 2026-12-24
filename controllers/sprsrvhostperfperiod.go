package controllers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"loadmon/models"
	"time"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

// SprSrvHostPerfPeriod отображает графики метрик хоста за период по
// HostRecord/HostPerf. Маршрут: /sprsrv/hostperfperiod/:Vcenter/:Datacenter/:Cluster/:Host
func (this *MainController) SprSrvHostPerfPeriod() {
	vcenter := this.Ctx.Input.Param(":Vcenter")
	datacenter := this.Ctx.Input.Param(":Datacenter")
	cluster := this.Ctx.Input.Param(":Cluster")
	hostname := this.Ctx.Input.Param(":Host")

	RegisterRequest(this, LogTypeViewLoadTable)
	this.activeContent("sprsrv/hostperfperiod")
	this.Data["CurVcenter"] = vcenter
	this.Data["CurDatacenter"] = datacenter
	this.Data["CurCluster"] = cluster
	this.Data["CurVM"] = hostname
	this.Data["VMName"] = hostname
	this.Data["VMHostName"] = ""
	this.Data["ServerTitleName"] = hostname
	this.Data["ServerResourcesText"] = ""
	this.Data["RecordCount"] = 0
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
	var recs []models.HostRecord
	_, err := o.QueryTable("host_record").
		Filter("Vcenter", vcenter).Filter("Datacenter", datacenter).
		Filter("Cluster", cluster).Filter("Name", hostname).
		Filter("Date__gte", from.UTC()).Filter("Date__lt", to.AddDate(0, 0, 1).UTC()).
		OrderBy("Date").All(&recs)
	if err != nil {
		flash.Error("Ошибка загрузки данных за период: %v", err)
		flash.Store(&this.Controller)
		return
	}
	this.Data["RecordCount"] = len(recs)
	if len(recs) > 0 {
		last := recs[len(recs)-1]
		this.Data["VMName"] = last.Name
		this.Data["ServerTitleName"] = last.Name
		this.Data["CurVM"] = last.Name
		this.Data["ServerResourcesText"] = fmt.Sprintf("CPU: %d ядер @ %d МГц, RAM: %.1f ГБ", last.NumCpuCores, last.CpuMhz, last.MemorySizeGB)
	}
	recIds := make([]int64, 0, len(recs))
	for i := range recs {
		recIds = append(recIds, recs[i].Id)
	}
	var perfRecs []models.HostPerf
	if len(recIds) > 0 {
		_, _ = o.QueryTable("host_perf").Filter("HostId__in", recIds).OrderBy("Start").All(&perfRecs)
	}

	charts := []*vmPerfPeriodChart{
		{Title: "CPU, использование", Unit: "%"},
		{Title: "Память, использование", Unit: "%"},
		{Title: "Диск, использование", Unit: "МБ/с"},
		{Title: "Диск, чтение", Unit: "МБ/с"},
		{Title: "Диск, запись", Unit: "МБ/с"},
		{Title: "Диск, задержка чтения", Unit: "мс"},
		{Title: "Диск, задержка записи", Unit: "мс"},
		{Title: "Диск, IOPS чтение", Unit: "IOPS"},
		{Title: "Диск, IOPS запись", Unit: "IOPS"},
		{Title: "Диск, очередь чтения", Unit: "мс"},
		{Title: "Диск, очередь записи", Unit: "мс"},
		{Title: "Диск, max queue depth", Unit: "шт"},
		{Title: "Сеть, использование", Unit: "МБ/с"},
		{Title: "Сеть, dropped Rx", Unit: "пакеты"},
		{Title: "Сеть, dropped Tx", Unit: "пакеты"},
		{Title: "Сеть, errors Rx", Unit: "пакеты"},
		{Title: "Сеть, errors Tx", Unit: "пакеты"},
	}
	for _, c := range charts {
		c.Hint = reportChartHint(c.Title)
		c.Min = make([]vmPerfSeriesPoint, 0, len(recs))
		c.Avg = make([]vmPerfSeriesPoint, 0, len(recs))
		c.Max = make([]vmPerfSeriesPoint, 0, len(recs))
		c.Raw = make([]vmPerfSeriesPoint, 0, len(perfRecs))
	}
	for i := range recs {
		r := &recs[i]
		t := r.Date.UnixMilli()
		charts[0].Min = append(charts[0].Min, vmPerfSeriesPoint{T: t, V: r.Cpu_usage_minimum})
		charts[0].Avg = append(charts[0].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_usage_average})
		charts[0].Max = append(charts[0].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_usage_maximum})
		charts[1].Min = append(charts[1].Min, vmPerfSeriesPoint{T: t, V: r.Mem_usage_minimum})
		charts[1].Avg = append(charts[1].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_usage_average})
		charts[1].Max = append(charts[1].Max, vmPerfSeriesPoint{T: t, V: r.Mem_usage_maximum})
		charts[2].Min = append(charts[2].Min, vmPerfSeriesPoint{T: t, V: r.Disk_usage_minimum})
		charts[2].Avg = append(charts[2].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_usage_average})
		charts[2].Max = append(charts[2].Max, vmPerfSeriesPoint{T: t, V: r.Disk_usage_maximum})
		charts[3].Min = append(charts[3].Min, vmPerfSeriesPoint{T: t, V: r.Disk_read_minimum})
		charts[3].Avg = append(charts[3].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_read_average})
		charts[3].Max = append(charts[3].Max, vmPerfSeriesPoint{T: t, V: r.Disk_read_maximum})
		charts[4].Min = append(charts[4].Min, vmPerfSeriesPoint{T: t, V: r.Disk_write_minimum})
		charts[4].Avg = append(charts[4].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_write_average})
		charts[4].Max = append(charts[4].Max, vmPerfSeriesPoint{T: t, V: r.Disk_write_maximum})
		charts[5].Min = append(charts[5].Min, vmPerfSeriesPoint{T: t, V: r.Disk_totalReadLatency_minimum})
		charts[5].Avg = append(charts[5].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_totalReadLatency_average})
		charts[5].Max = append(charts[5].Max, vmPerfSeriesPoint{T: t, V: r.Disk_totalReadLatency_maximum})
		charts[6].Min = append(charts[6].Min, vmPerfSeriesPoint{T: t, V: r.Disk_totalWriteLatency_minimum})
		charts[6].Avg = append(charts[6].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_totalWriteLatency_average})
		charts[6].Max = append(charts[6].Max, vmPerfSeriesPoint{T: t, V: r.Disk_totalWriteLatency_maximum})
		charts[7].Avg = append(charts[7].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_read_iops_average})
		charts[7].Max = append(charts[7].Max, vmPerfSeriesPoint{T: t, V: r.Disk_read_iops_maximum})
		charts[8].Avg = append(charts[8].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_write_iops_average})
		charts[8].Max = append(charts[8].Max, vmPerfSeriesPoint{T: t, V: r.Disk_write_iops_maximum})
		charts[9].Avg = append(charts[9].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_queue_read_latency_ms_average})
		charts[9].Max = append(charts[9].Max, vmPerfSeriesPoint{T: t, V: r.Disk_queue_read_latency_ms_maximum})
		charts[10].Avg = append(charts[10].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_queue_write_latency_ms_average})
		charts[10].Max = append(charts[10].Max, vmPerfSeriesPoint{T: t, V: r.Disk_queue_write_latency_ms_maximum})
		charts[11].Avg = append(charts[11].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_max_queue_depth_average})
		charts[11].Max = append(charts[11].Max, vmPerfSeriesPoint{T: t, V: r.Disk_max_queue_depth_maximum})
		charts[12].Min = append(charts[12].Min, vmPerfSeriesPoint{T: t, V: r.Net_usage_minimum})
		charts[12].Avg = append(charts[12].Avg, vmPerfSeriesPoint{T: t, V: r.Net_usage_average})
		charts[12].Max = append(charts[12].Max, vmPerfSeriesPoint{T: t, V: r.Net_usage_maximum})
		charts[13].Avg = append(charts[13].Avg, vmPerfSeriesPoint{T: t, V: r.Net_dropped_rx_average})
		charts[13].Max = append(charts[13].Max, vmPerfSeriesPoint{T: t, V: r.Net_dropped_rx_maximum})
		charts[14].Avg = append(charts[14].Avg, vmPerfSeriesPoint{T: t, V: r.Net_dropped_tx_average})
		charts[14].Max = append(charts[14].Max, vmPerfSeriesPoint{T: t, V: r.Net_dropped_tx_maximum})
		charts[15].Avg = append(charts[15].Avg, vmPerfSeriesPoint{T: t, V: r.Net_errors_rx_average})
		charts[15].Max = append(charts[15].Max, vmPerfSeriesPoint{T: t, V: r.Net_errors_rx_maximum})
		charts[16].Avg = append(charts[16].Avg, vmPerfSeriesPoint{T: t, V: r.Net_errors_tx_average})
		charts[16].Max = append(charts[16].Max, vmPerfSeriesPoint{T: t, V: r.Net_errors_tx_maximum})
	}
	for i := range perfRecs {
		p := &perfRecs[i]
		t := p.Start.UnixMilli()
		charts[0].Raw = append(charts[0].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_usage})
		charts[1].Raw = append(charts[1].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_usage})
		charts[2].Raw = append(charts[2].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_usage})
		charts[3].Raw = append(charts[3].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_read})
		charts[4].Raw = append(charts[4].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_write})
		charts[5].Raw = append(charts[5].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_totalReadLatency})
		charts[6].Raw = append(charts[6].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_totalWriteLatency})
		charts[7].Raw = append(charts[7].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_read_iops})
		charts[8].Raw = append(charts[8].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_write_iops})
		charts[9].Raw = append(charts[9].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_queue_read_latency_ms})
		charts[10].Raw = append(charts[10].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_queue_write_latency_ms})
		charts[11].Raw = append(charts[11].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_max_queue_depth})
		charts[12].Raw = append(charts[12].Raw, vmPerfSeriesPoint{T: t, V: p.Net_usage})
		charts[13].Raw = append(charts[13].Raw, vmPerfSeriesPoint{T: t, V: p.Net_dropped_rx})
		charts[14].Raw = append(charts[14].Raw, vmPerfSeriesPoint{T: t, V: p.Net_dropped_tx})
		charts[15].Raw = append(charts[15].Raw, vmPerfSeriesPoint{T: t, V: p.Net_errors_rx})
		charts[16].Raw = append(charts[16].Raw, vmPerfSeriesPoint{T: t, V: p.Net_errors_tx})
	}
	b, jerr := json.Marshal(charts)
	if jerr != nil {
		flash.Error("Ошибка подготовки данных графиков: %v", jerr)
		flash.Store(&this.Controller)
		return
	}
	this.Data["ChartsJSON"] = template.JS(b)
}
