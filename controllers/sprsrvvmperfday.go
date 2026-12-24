package controllers

import (
	"encoding/json"
	"html/template"
	"loadmon/grpcclient"
	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
	"sort"
	"time"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

// vmPerfSeriesPoint - одна точка временного ряда для графика Chart.js:
// ось X - время в миллисекундах от эпохи (Unix ms, JS Date совместим),
// ось Y - значение метрики.
type vmPerfSeriesPoint struct {
	T int64   `json:"t"`
	V float64 `json:"v"`
}

// vmPerfChartData - данные одного графика (один или несколько рядов на
// общей временной шкале, например "чтение"/"запись" диска на одном графике).
type vmPerfChartData struct {
	Title  string                         `json:"title"`
	Unit   string                         `json:"unit"`
	Hint   string                         `json:"hint,omitempty"`
	Series map[string][]vmPerfSeriesPoint `json:"series"`
}

// SprSrvVMPerfDay отображает динамические графики по всем метрикам
// производительности (vsphere.VMPoint.Perf, []*VMPerf) выбранной виртуальной
// машины за текущий календарный день (по времени сервера). Данные
// запрашиваются одним точечным вызовом (grpcclient.GetVMByKey) - без
// потоковой загрузки всего списка ВМ, так как нужна только одна запись.
//
// Метрики группируются по смыслу в отдельные графики: CPU (использование,
// готовность/ready), память (использование, balloon/swap), диск
// (использование, чтение/запись, IOPS, задержки), сеть (использование,
// приём/передача) - в сумме 10 графиков на базе всех 15 полей VMPerf.
//
// Маршрут: /sprsrv/vmperfday/:Vcenter/:Datacenter/:Cluster/:VM
func (this *MainController) SprSrvVMPerfDay() {

	vcenter := this.Ctx.Input.Param(":Vcenter")
	datacenter := this.Ctx.Input.Param(":Datacenter")
	cluster := this.Ctx.Input.Param(":Cluster")
	vmname := this.Ctx.Input.Param(":VM")

	// Проверка сессии централизована в AuthFilter (см. controllers/auth_filter.go).
	RegisterRequest(this, LogTypeViewLoadTable) // график загрузки ВМ за текущий день

	this.activeContent("sprsrv/vmperfday")

	this.Data["CurVcenter"] = vcenter
	this.Data["CurDatacenter"] = datacenter
	this.Data["CurCluster"] = cluster
	this.Data["CurVM"] = vmname

	// значения по умолчанию - шаблон читает их (в т.ч. {{if ne .VMHostName ""}})
	// до того, как загрузка ВМ могла их переопределить; go-шаблоны падают на
	// сравнении nil-интерфейса со строкой, если ключ не заполнен вовсе
	this.Data["VMName"] = vmname
	this.Data["VMHostName"] = ""
	this.Data["ServerTitleName"] = ""
	this.Data["ServerResourcesText"] = ""
	this.Data["ChartsJSON"] = template.JS("[]")
	this.Data["PerfCount"] = 0

	flash := beego.NewFlash()

	vm, err := grpcclient.GetVMByKeyWithPerf(vcenter, datacenter, cluster, vmname)
	if err != nil {
		flash.Error("Виртуальная машина не найдена: %v", err)
		flash.Store(&this.Controller)
		this.Data["ChartsJSON"] = template.JS("[]")
		this.Data["PerfCount"] = 0
		return
	}

	this.Data["VMName"] = vm.Name
	this.Data["VMHostName"] = vm.HostName

	// Шапка: FQDN/имя + CPU/RAM/DISK из ServerSprRecords, как на updatebase / vmperfperiod.
	o := orm.NewOrm()
	var vmSprRows []models.VMSprRecord
	_, _ = o.QueryTable("vm_spr_record").
		Filter("Vcenter", vcenter).
		Filter("Datacenter", datacenter).
		Filter("Cluster", cluster).
		Filter("Vm_Name", vmname).
		Limit(1).
		All(&vmSprRows)
	if len(vmSprRows) > 0 {
		if spr := loadServerSprByVMSprID(o, vmSprRows[0].Id); spr != nil {
			setUpdateBaseCardHeader(this, spr)
		}
	}
	if title, _ := this.Data["ServerTitleName"].(string); title == "" {
		this.Data["ServerTitleName"] = vm.Name
	}

	// оставляем только точки за текущий календарный день (по локальному
	// времени сервера) и сортируем по времени - на случай, если Perf
	// пришёл не строго в хронологическом порядке
	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dayEnd := dayStart.Add(24 * time.Hour)

	todayPerf := make([]*vsphere.VMPerf, 0, len(vm.Perf))
	for _, p := range vm.Perf {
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

	// группировка метрик по графикам: заголовок, единица измерения и
	// один или несколько именованных рядов на общей временной шкале
	charts := []vmPerfChartData{
		{Title: "CPU, использование", Unit: "%", Series: map[string][]vmPerfSeriesPoint{
			"CPU usage": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "CPU, ready", Unit: "мс", Series: map[string][]vmPerfSeriesPoint{
			"CPU ready": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Память, использование", Unit: "%", Series: map[string][]vmPerfSeriesPoint{
			"MEM usage": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Память, balloon/swap", Unit: "КБ", Series: map[string][]vmPerfSeriesPoint{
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
		{Title: "CPU, co-stop", Unit: "мс", Series: map[string][]vmPerfSeriesPoint{
			"CPU co-stop": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Память, compressed", Unit: "МБ", Series: map[string][]vmPerfSeriesPoint{
			"Memory compressed": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "CPU, latency", Unit: "%", Series: map[string][]vmPerfSeriesPoint{
			"CPU latency": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
		}},
		{Title: "Память, compression/decompression", Unit: "КБ/с", Series: map[string][]vmPerfSeriesPoint{
			"Compression":   make([]vmPerfSeriesPoint, 0, len(todayPerf)),
			"Decompression": make([]vmPerfSeriesPoint, 0, len(todayPerf)),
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
		charts[1].Series["CPU ready"] = append(charts[1].Series["CPU ready"], vmPerfSeriesPoint{T: t, V: p.CPUReadyMs})
		charts[2].Series["MEM usage"] = append(charts[2].Series["MEM usage"], vmPerfSeriesPoint{T: t, V: p.MemUsage})
		charts[3].Series["Memory balloon"] = append(charts[3].Series["Memory balloon"], vmPerfSeriesPoint{T: t, V: p.MemBalloonKB})
		charts[3].Series["Memory swapped"] = append(charts[3].Series["Memory swapped"], vmPerfSeriesPoint{T: t, V: p.MemSwapKB})
		charts[4].Series["Disk usage"] = append(charts[4].Series["Disk usage"], vmPerfSeriesPoint{T: t, V: p.DiskUsage})
		charts[5].Series["Disk read"] = append(charts[5].Series["Disk read"], vmPerfSeriesPoint{T: t, V: p.DiskRead})
		charts[5].Series["Disk write"] = append(charts[5].Series["Disk write"], vmPerfSeriesPoint{T: t, V: p.DiskWrite})
		charts[6].Series["Read IOPS"] = append(charts[6].Series["Read IOPS"], vmPerfSeriesPoint{T: t, V: p.DiskReadIOPS})
		charts[6].Series["Write IOPS"] = append(charts[6].Series["Write IOPS"], vmPerfSeriesPoint{T: t, V: p.DiskWriteIOPS})
		charts[7].Series["Read latency"] = append(charts[7].Series["Read latency"], vmPerfSeriesPoint{T: t, V: p.DiskTotalReadLatency})
		charts[7].Series["Write latency"] = append(charts[7].Series["Write latency"], vmPerfSeriesPoint{T: t, V: p.DiskTotalWriteLatency})
		charts[8].Series["Net usage"] = append(charts[8].Series["Net usage"], vmPerfSeriesPoint{T: t, V: p.NetUsage})
		charts[9].Series["Net received"] = append(charts[9].Series["Net received"], vmPerfSeriesPoint{T: t, V: p.NetReceived})
		charts[9].Series["Net transmitted"] = append(charts[9].Series["Net transmitted"], vmPerfSeriesPoint{T: t, V: p.NetTransmitted})
		charts[10].Series["CPU co-stop"] = append(charts[10].Series["CPU co-stop"], vmPerfSeriesPoint{T: t, V: p.CPUCostopMs})
		charts[11].Series["Memory compressed"] = append(charts[11].Series["Memory compressed"], vmPerfSeriesPoint{T: t, V: p.MemCompressedKB / 1024.0})
		charts[12].Series["CPU latency"] = append(charts[12].Series["CPU latency"], vmPerfSeriesPoint{T: t, V: p.CPULatencyPct})
		charts[13].Series["Compression"] = append(charts[13].Series["Compression"], vmPerfSeriesPoint{T: t, V: p.MemCompressionRateKBps})
		charts[13].Series["Decompression"] = append(charts[13].Series["Decompression"], vmPerfSeriesPoint{T: t, V: p.MemDecompressionRateKBps})
		charts[14].Series["Read outstanding IO"] = append(charts[14].Series["Read outstanding IO"], vmPerfSeriesPoint{T: t, V: p.DiskReadOIO})
		charts[14].Series["Write outstanding IO"] = append(charts[14].Series["Write outstanding IO"], vmPerfSeriesPoint{T: t, V: p.DiskWriteOIO})
	}

	b, jerr := json.Marshal(charts)
	if jerr != nil {
		flash.Error("Ошибка подготовки данных графиков: %v", jerr)
		flash.Store(&this.Controller)
		this.Data["ChartsJSON"] = template.JS("[]")
		return
	}

	// template.JS - данные передаются в шаблон как есть, без экранирования
	// html/template (это валидный JSON, который становится JS-объектом),
	// иначе автоэкранирование html/template испортит содержимое внутри
	// <script>
	this.Data["ChartsJSON"] = template.JS(b)
}
