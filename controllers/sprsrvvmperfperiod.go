package controllers

import (
	"encoding/json"
	"html/template"
	"loadmon/models"
	"time"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

// vmPerfPeriodChart - данные одного графика "Загрузка за период": три ряда
// агрегатов (минимум/среднее/максимум) из VMRecord за каждую сохранённую
// точку периода, плюс необязательный четвёртый ряд "текущее значение" из
// VMPerfRecord (подробные данные, если они сохранены для соответствующих
// записей VMRecord).
type vmPerfPeriodChart struct {
	Title string              `json:"title"`
	Unit  string              `json:"unit"`
	Hint  string              `json:"hint,omitempty"`
	Min   []vmPerfSeriesPoint `json:"min"`
	Avg   []vmPerfSeriesPoint `json:"avg"`
	Max   []vmPerfSeriesPoint `json:"max"`
	Raw   []vmPerfSeriesPoint `json:"raw"`
}

// SprSrvVMPerfPeriod отображает динамические графики загрузки виртуальной
// машины за произвольный период на основе данных из базы (а не текущего
// состояния гипервизора): models.VMSprRecord (справочник ВМ) -> по Id ищутся
// связанные models.VMRecord (агрегаты min/avg/max за период, Date в
// диапазоне фильтра) -> если для конкретной записи VMRecord есть подробные
// данные models.VMPerfRecord (VMPerfRecord.VMId = VMRecord.Id), они
// добавляются на график отдельным рядом "текущее значение".
//
// Диапазон дат задаётся в верхней части страницы (GET-параметры from/to,
// формат YYYY-MM-DD); при первом открытии (без параметров) - последняя
// неделя.
//
// Отчёт показывает все 15 метрик VMPerf. Для CPU ready, balloon/swap и
// Disk IOPS в VMRecord есть только avg/max (min в суточных агрегатах не
// накапливается), для сети received/transmitted - только подробные точки
// VMPerfRecord (последние 3 суток): в VMRecord для них нет агрегатов.
//
// Маршрут: /sprsrv/vmperfperiod/:Vcenter/:Datacenter/:Cluster/:VM
func (this *MainController) SprSrvVMPerfPeriod() {

	vcenter := this.Ctx.Input.Param(":Vcenter")
	datacenter := this.Ctx.Input.Param(":Datacenter")
	cluster := this.Ctx.Input.Param(":Cluster")
	vmname := this.Ctx.Input.Param(":VM")

	// Проверка сессии централизована в AuthFilter (см. controllers/auth_filter.go).
	RegisterRequest(this, LogTypeViewLoadTable) // график загрузки ВМ по данным БД за период

	this.activeContent("sprsrv/vmperfperiod")

	this.Data["CurVcenter"] = vcenter
	this.Data["CurDatacenter"] = datacenter
	this.Data["CurCluster"] = cluster
	this.Data["CurVM"] = vmname

	// значения по умолчанию - шаблон обращается к ним (в т.ч. в {{if ne .VMHostName ""}})
	// до того, как поиск ВМ в справочнике мог их переопределить; go-шаблоны
	// падают на сравнении nil-интерфейса со строкой, поэтому важно всегда
	// класть в Data именно string, а не оставлять ключ незаполненным
	this.Data["VMName"] = vmname
	this.Data["VMHostName"] = ""
	this.Data["ServerTitleName"] = ""
	this.Data["ServerResourcesText"] = ""
	this.Data["RecordCount"] = 0
	this.Data["ChartsJSON"] = template.JS("[]")

	flash := beego.NewFlash()

	// период - по умолчанию последняя неделя (сегодня и 6 дней назад)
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

	// 1) поиск ВМ в справочнике по vcenter/datacenter/cluster/имя
	var sprList []models.VMSprRecord
	_, err := o.QueryTable("vm_spr_record").
		Filter("Vcenter", vcenter).
		Filter("Datacenter", datacenter).
		Filter("Cluster", cluster).
		Filter("Vm_Name", vmname).
		Limit(1).
		All(&sprList)

	if err != nil || len(sprList) == 0 {
		flash.Error("Виртуальная машина \"%s\" не найдена в справочнике (vm_spr_record).", vmname)
		flash.Store(&this.Controller)
		this.Data["ChartsJSON"] = template.JS("[]")
		this.Data["RecordCount"] = 0
		return
	}
	sprRecord := sprList[0]
	this.Data["VMName"] = sprRecord.Vm_Name
	this.Data["VMHostName"] = sprRecord.Vm_HostName

	// Шапка: FQDN/имя + CPU/RAM/DISK из ServerSprRecords (Type=1), как на updatebase.
	if spr := loadServerSprByVMSprID(o, sprRecord.Id); spr != nil {
		setUpdateBaseCardHeader(this, spr)
	}
	if title, _ := this.Data["ServerTitleName"].(string); title == "" {
		this.Data["ServerTitleName"] = sprRecord.Vm_Name
	}

	// 2) агрегаты min/avg/max за период (VMRecord.VMSprId = sprRecord.Id,
	// Date в диапазоне [from, to] включительно)
	var vmRecs []models.VMRecord
	_, err = o.QueryTable("vm_record").
		Filter("VMSprId", sprRecord.Id).
		Filter("Date__gte", from.UTC()).
		Filter("Date__lt", to.AddDate(0, 0, 1).UTC()).
		OrderBy("Date").
		All(&vmRecs)
	if err != nil {
		flash.Error("Ошибка загрузки данных за период: %v", err)
		flash.Store(&this.Controller)
		this.Data["ChartsJSON"] = template.JS("[]")
		this.Data["RecordCount"] = 0
		return
	}

	this.Data["RecordCount"] = len(vmRecs)

	// 3) подробные данные (если есть) - VMPerfRecord.VMId = VMRecord.Id для
	// каждой из найденных записей периода
	vmRecIds := make([]int64, 0, len(vmRecs))
	for _, r := range vmRecs {
		vmRecIds = append(vmRecIds, r.Id)
	}

	var perfRecs []models.VMPerfRecord
	if len(vmRecIds) > 0 {
		_, err = o.QueryTable("vm_perf").
			Filter("VMId__in", vmRecIds).
			OrderBy("Start").
			All(&perfRecs)
		if err != nil {
			// подробные данные не обязательны для отображения графиков -
			// логируем через flash.Notice и продолжаем без них
			flash.Notice("Подробные данные (vm_perf) не загружены: %v", err)
		}
	}

	// группировка по графикам: одна метрика = один график с рядами
	// min/avg/max (из VMRecord) и, при наличии, raw (из VMPerfRecord).
	// Для CPU ready, balloon/swap и IOPS в VMRecord накапливаются только
	// avg/max (без min), поэтому у этих графиков ряда «Минимум» нет.
	// Сеть received/transmitted в VMRecord-агрегатах отсутствует - для них
	// доступны только подробные точки VMPerfRecord (последние 3 суток).
	charts := []*vmPerfPeriodChart{
		{Title: "CPU, использование", Unit: "%"},
		{Title: "CPU, ready", Unit: "мс"},
		{Title: "Память, использование", Unit: "%"},
		{Title: "Память, balloon", Unit: "МБ"},
		{Title: "Память, swap", Unit: "МБ"},
		{Title: "Диск, использование", Unit: "МБ/с"},
		{Title: "Диск, чтение", Unit: "МБ/с"},
		{Title: "Диск, запись", Unit: "МБ/с"},
		{Title: "Диск, IOPS чтение", Unit: "IOPS"},
		{Title: "Диск, IOPS запись", Unit: "IOPS"},
		{Title: "Диск, задержка чтения", Unit: "мс"},
		{Title: "Диск, задержка записи", Unit: "мс"},
		{Title: "Сеть, использование", Unit: "МБ/с"},
		{Title: "Сеть, приём", Unit: "МБ/с"},
		{Title: "Сеть, передача", Unit: "МБ/с"},
		{Title: "CPU, co-stop", Unit: "мс"},
		{Title: "Память, compressed", Unit: "МБ"},
		{Title: "CPU, latency", Unit: "%"},
		{Title: "Память, compression", Unit: "КБ/с"},
		{Title: "Память, decompression", Unit: "КБ/с"},
		{Title: "Диск, OIO чтение", Unit: "шт"},
		{Title: "Диск, OIO запись", Unit: "шт"},
	}
	hints := map[string]string{
		"CPU, использование":    "Показывает, какую долю выделенных ВМ vCPU она реально использует в среднем за сутки; максимум — пик нагрузки. Устойчиво низкие значения означают, что ВМ можно уменьшить по vCPU или консолидировать; высокие значения и близость к пределу — сигнал о нехватке CPU или избыточной нагрузке.",
		"CPU, ready":            "Показывает, сколько времени ВМ готова к работе, но не получает физический процессор (ожидание CPU). Рост средних и особенно максимальных значений указывает на конкуренцию за CPU на хосте/кластере; для руководителя это риск задержек приложений, а не просто технический показатель. Смотреть вместе с CPU utilization и co-stop.",
		"Память, использование": "Показывает среднюю долю выделенной ВМ памяти, которая реально используется; максимум — пик. Низкие значения большую часть времени — кандидат на уменьшение памяти; высокие и постоянно близкие к 100% — риск нехватки памяти и деградации приложений.",
		"Память, balloon":       "Показывает, сколько памяти гипервизор отобрал у ВМ через balloon-драйвер. Ненулевые значения означают, что хосту не хватает памяти и он вынужден забирать её у ВМ; это повод проверить переподписку памяти на хосте и размер памяти ВМ.",
		"Память, swap":          "Показывает, сколько памяти ВМ выгружено в swap. Любые устойчивые значения — признак серьёзного давления на память и потенциального резкого снижения производительности; это не нормальный режим работы, а сигнал к увеличению памяти или перераспределению нагрузки.",
		"Диск, использование":   "Средняя скорость дисковых операций ВМ, МБ/с. Помогает понять, насколько ВМ нагружает систему хранения; высокие значения относительно возможностей СХД/датастора требуют проверки задержек и IOPS.",
		"Диск, чтение":          "Средняя скорость чтения с виртуальных дисков ВМ, МБ/с. Высокая доля чтения или резкие пики могут указывать на активную работу приложения с данными; смотреть вместе с задержкой чтения и OIO.",
		"Диск, запись":          "Средняя скорость записи на виртуальные диски ВМ, МБ/с. Устойчиво высокая запись и рост задержки — признак нагрузки на СХД; важна для оценки достаточности производительности хранения.",
		"Диск, IOPS чтение":     "Среднее количество выполненных операций чтения в секунду; показывает интенсивность обращений к дискам, а не объём данных. Сравнивать с возможностями датастора и с задержкой: много IOPS при высокой задержке — перегрузка СХД.",
		"Диск, IOPS запись":     "Среднее количество выполненных операций записи в секунду. Рост IOPS вместе с задержкой и OIO указывает на конкуренцию за дисковые ресурсы; для оценки утилизации важна не только средняя, но и пиковая нагрузка.",
		"Диск, задержка чтения": "Среднее время ожидания и обслуживания операций чтения, мс. Чем выше — тем медленнее приложение получает данные; рост задержки при низкой загрузке может указывать на проблемы СХД/сети, при высокой — на перегрузку.",
		"Диск, задержка записи": "Средняя задержка записи на виртуальные диски, мс. Высокая задержка записи — типичный источник деградации БД и других приложений; смотреть вместе с IOPS, OIO и очередью.",
		"Сеть, использование":   "Суммарная сетевая нагрузка ВМ (приём + передача), МБ/с. Показывает интенсивность обмена, но не процент утилизации: допустимый уровень зависит от приложения и сетевых лимитов; важны пики и стабильный рост.",
		"Сеть, приём":           "Скорость входящего трафика ВМ, МБ/с. Низкие значения нормальны для многих приложений; высокие и растущие — повод проверить сетевые лимиты, задержки и стоимость трафика.",
		"Сеть, передача":        "Скорость исходящего трафика ВМ, МБ/с. Помогает выявить ВМ с аномально высоким исходящим трафиком; сравнивать с профилем приложения и сетевыми ограничениями.",
		"CPU, co-stop":          "Показывает время, когда vCPU ВМ не могут выполняться из-за совместного планирования (co-scheduling) нескольких vCPU. Рост co-stop означает, что ВМ с несколькими vCPU страдает от конкуренции/планирования; кандидат на пересмотр числа vCPU или размещения.",
		"Память, compressed":    "Показывает, сколько памяти ВМ гипервизор сжал, чтобы избежать нехватки. Появление и рост значения — признак давления на память; это может быть кратковременным механизмом, но устойчивый рост требует проверки лимитов памяти и переподписки.",
		"CPU, latency":          "Доля времени, когда ВМ готова, но не может выполняться из-за конкуренции за физический CPU, %. Это потерянная производительность из-за CPU-конкуренции, а не полезная нагрузка; высокие значения — повод перераспределить ВМ или добавить CPU.",
		"Память, compression":   "Скорость сжатия памяти ВМ, КБ/с. Растёт при давлении на память; в сочетании с balloon/swap/compressed указывает на переподписку памяти и потенциальное влияние на производительность.",
		"Память, decompression": "Скорость обратного разжатия памяти ВМ, КБ/с. Высокая активность декомпрессии вместе с compression/balloon показывает, что ВМ часто обращается к сжатой памяти; это нагрузка на CPU и признак нехватки памяти.",
		"Диск, OIO чтение":      "Outstanding I/O — сколько операций чтения одновременно находится в обработке (среднее количество незавершённых запросов), шт. Это не IOPS и не скорость; рост OIO вместе с задержкой/очередью указывает на перегрузку СХД, а высокий OIO при низкой задержке может быть нормальным параллелизмом.",
		"Диск, OIO запись":      "Outstanding I/O — сколько операций записи одновременно находится в обработке (среднее количество незавершённых запросов), шт. Это не IOPS и не скорость; рост OIO вместе с задержкой/очередью указывает на перегрузку СХД, а высокий OIO при низкой задержке может быть нормальным параллелизмом.",
	}

	for _, c := range charts {
		c.Hint = hints[c.Title]
		c.Min = make([]vmPerfSeriesPoint, 0, len(vmRecs))
		c.Avg = make([]vmPerfSeriesPoint, 0, len(vmRecs))
		c.Max = make([]vmPerfSeriesPoint, 0, len(vmRecs))
		c.Raw = make([]vmPerfSeriesPoint, 0, len(perfRecs))
	}

	for _, r := range vmRecs {
		t := r.Date.UnixMilli()

		charts[0].Min = append(charts[0].Min, vmPerfSeriesPoint{T: t, V: r.Cpu_usage_minimum})
		charts[0].Avg = append(charts[0].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_usage_average})
		charts[0].Max = append(charts[0].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_usage_maximum})

		charts[1].Avg = append(charts[1].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_ready_average})
		charts[1].Max = append(charts[1].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_ready_maximum})

		charts[2].Min = append(charts[2].Min, vmPerfSeriesPoint{T: t, V: r.Mem_usage_minimum})
		charts[2].Avg = append(charts[2].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_usage_average})
		charts[2].Max = append(charts[2].Max, vmPerfSeriesPoint{T: t, V: r.Mem_usage_maximum})

		charts[3].Avg = append(charts[3].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_balloon_average_mb})
		charts[3].Max = append(charts[3].Max, vmPerfSeriesPoint{T: t, V: r.Mem_balloon_maximum_mb})

		charts[4].Avg = append(charts[4].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_swap_average_mb})
		charts[4].Max = append(charts[4].Max, vmPerfSeriesPoint{T: t, V: r.Mem_swap_maximum_mb})

		charts[5].Min = append(charts[5].Min, vmPerfSeriesPoint{T: t, V: r.Disk_usage_minimum})
		charts[5].Avg = append(charts[5].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_usage_average})
		charts[5].Max = append(charts[5].Max, vmPerfSeriesPoint{T: t, V: r.Disk_usage_maximum})

		charts[6].Min = append(charts[6].Min, vmPerfSeriesPoint{T: t, V: r.Disk_read_minimum})
		charts[6].Avg = append(charts[6].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_read_average})
		charts[6].Max = append(charts[6].Max, vmPerfSeriesPoint{T: t, V: r.Disk_read_maximum})

		charts[7].Min = append(charts[7].Min, vmPerfSeriesPoint{T: t, V: r.Disk_write_minimum})
		charts[7].Avg = append(charts[7].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_write_average})
		charts[7].Max = append(charts[7].Max, vmPerfSeriesPoint{T: t, V: r.Disk_write_maximum})

		charts[8].Avg = append(charts[8].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_read_iops_average})
		charts[8].Max = append(charts[8].Max, vmPerfSeriesPoint{T: t, V: r.Disk_read_iops_maximum})

		charts[9].Avg = append(charts[9].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_write_iops_average})
		charts[9].Max = append(charts[9].Max, vmPerfSeriesPoint{T: t, V: r.Disk_write_iops_maximum})

		charts[10].Min = append(charts[10].Min, vmPerfSeriesPoint{T: t, V: r.Disk_totalReadLatency_minimum})
		charts[10].Avg = append(charts[10].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_totalReadLatency_average})
		charts[10].Max = append(charts[10].Max, vmPerfSeriesPoint{T: t, V: r.Disk_totalReadLatency_maximum})

		charts[11].Min = append(charts[11].Min, vmPerfSeriesPoint{T: t, V: r.Disk_totalWriteLatency_minimum})
		charts[11].Avg = append(charts[11].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_totalWriteLatency_average})
		charts[11].Max = append(charts[11].Max, vmPerfSeriesPoint{T: t, V: r.Disk_totalWriteLatency_maximum})

		charts[12].Min = append(charts[12].Min, vmPerfSeriesPoint{T: t, V: r.Net_usage_minimum})
		charts[12].Avg = append(charts[12].Avg, vmPerfSeriesPoint{T: t, V: r.Net_usage_average})
		charts[12].Max = append(charts[12].Max, vmPerfSeriesPoint{T: t, V: r.Net_usage_maximum})
		charts[15].Avg = append(charts[15].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_costop_average})
		charts[15].Max = append(charts[15].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_costop_maximum})
		charts[16].Avg = append(charts[16].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_compressed_average_mb})
		charts[16].Max = append(charts[16].Max, vmPerfSeriesPoint{T: t, V: r.Mem_compressed_maximum_mb})
		charts[17].Avg = append(charts[17].Avg, vmPerfSeriesPoint{T: t, V: r.Cpu_latency_average_pct})
		charts[17].Max = append(charts[17].Max, vmPerfSeriesPoint{T: t, V: r.Cpu_latency_maximum_pct})
		charts[18].Avg = append(charts[18].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_compression_rate_average_kbps})
		charts[18].Max = append(charts[18].Max, vmPerfSeriesPoint{T: t, V: r.Mem_compression_rate_maximum_kbps})
		charts[19].Avg = append(charts[19].Avg, vmPerfSeriesPoint{T: t, V: r.Mem_decompression_rate_average_kbps})
		charts[19].Max = append(charts[19].Max, vmPerfSeriesPoint{T: t, V: r.Mem_decompression_rate_maximum_kbps})
		charts[20].Avg = append(charts[20].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_read_oio_average})
		charts[20].Max = append(charts[20].Max, vmPerfSeriesPoint{T: t, V: r.Disk_read_oio_maximum})
		charts[21].Avg = append(charts[21].Avg, vmPerfSeriesPoint{T: t, V: r.Disk_write_oio_average})
		charts[21].Max = append(charts[21].Max, vmPerfSeriesPoint{T: t, V: r.Disk_write_oio_maximum})
	}

	for _, p := range perfRecs {
		t := p.Start.UnixMilli()
		charts[0].Raw = append(charts[0].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_usage})
		charts[1].Raw = append(charts[1].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_ready_ms})
		charts[2].Raw = append(charts[2].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_usage})
		// VMPerfRecord хранит balloon/swap в КБ, VMRecord - в МБ: приводим
		// подробные точки к МБ, чтобы они были на одной оси с агрегатами.
		charts[3].Raw = append(charts[3].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_balloon_kb / 1024.0})
		charts[4].Raw = append(charts[4].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_swap_kb / 1024.0})
		charts[5].Raw = append(charts[5].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_usage})
		charts[6].Raw = append(charts[6].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_read})
		charts[7].Raw = append(charts[7].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_write})
		charts[8].Raw = append(charts[8].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_read_iops})
		charts[9].Raw = append(charts[9].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_write_iops})
		charts[10].Raw = append(charts[10].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_totalReadLatency})
		charts[11].Raw = append(charts[11].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_totalWriteLatency})
		charts[12].Raw = append(charts[12].Raw, vmPerfSeriesPoint{T: t, V: p.Net_usage})
		charts[13].Raw = append(charts[13].Raw, vmPerfSeriesPoint{T: t, V: p.Net_received})
		charts[14].Raw = append(charts[14].Raw, vmPerfSeriesPoint{T: t, V: p.Net_transmitted})
		charts[15].Raw = append(charts[15].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_costop_ms})
		charts[16].Raw = append(charts[16].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_compressed_kb / 1024.0})
		charts[17].Raw = append(charts[17].Raw, vmPerfSeriesPoint{T: t, V: p.Cpu_latency_pct})
		charts[18].Raw = append(charts[18].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_compression_rate_kbps})
		charts[19].Raw = append(charts[19].Raw, vmPerfSeriesPoint{T: t, V: p.Mem_decompression_rate_kbps})
		charts[20].Raw = append(charts[20].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_read_oio})
		charts[21].Raw = append(charts[21].Raw, vmPerfSeriesPoint{T: t, V: p.Disk_write_oio})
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
