package controllers

import (
	"encoding/json"
	"html/template"
	"loadmon/models"
	"sort"
	"time"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

// datastorePerfMetricsTab - единый набор метрик датастора для отчётов.
var datastorePerfChartDefs = []struct {
	Title string
	Unit  string
}{
	{Title: "IOPS, чтение", Unit: "IOPS"},
	{Title: "IOPS, запись", Unit: "IOPS"},
	{Title: "IOPS, всего", Unit: "IOPS"},
	{Title: "Пропускная способность, чтение", Unit: "МБ/с"},
	{Title: "Пропускная способность, запись", Unit: "МБ/с"},
	{Title: "Задержка чтения", Unit: "мс"},
	{Title: "Задержка записи", Unit: "мс"},
}

// datastorePerfTarget читает vcenter/datacenter/cluster/datastore из пути
// отчётного URL и заполняет заголовочные поля страницы.
func (this *MainController) datastorePerfTarget() (vcenter, datacenter, cluster, name string, ok bool) {
	vcenter = this.Ctx.Input.Param(":Vcenter")
	datacenter = this.Ctx.Input.Param(":Datacenter")
	cluster = this.Ctx.Input.Param(":Cluster")
	name = this.Ctx.Input.Param(":Datastore")
	if vcenter == "" || name == "" {
		return vcenter, datacenter, cluster, name, false
	}
	this.Data["ShortName"] = name
	this.Data["IpAddress"] = vcenter + " / " + datacenter + " / " + cluster
	this.Data["Vcenter"] = vcenter
	this.Data["Datacenter"] = datacenter
	this.Data["Cluster"] = cluster
	this.Data["Datastore"] = name
	return vcenter, datacenter, cluster, name, true
}

func datastorePerfChartValues(p *models.DatastorePerf) []float64 {
	return []float64{
		p.ReadIops, p.WriteIops, p.ReadIops + p.WriteIops,
		p.ReadMBps, p.WriteMBps, p.ReadLatencyMs, p.WriteLatencyMs,
	}
}

// SprDatastoreMetricsRecent - отчёт по датастору за последние 3 суток по
// сырым снимкам datastore_perf.
//
// Маршрут: /sprsrv/datastoremetricsrecent/:Vcenter/:Datacenter/:Cluster/:Datastore
func (this *MainController) SprDatastoreMetricsRecent() {
	RegisterRequest(this, LogTypeViewLoadTable)
	this.activeContent("sprsrv/datastoremetricsrecent")
	this.Data["FromLabel"] = ""
	this.Data["ToLabel"] = ""
	this.Data["RecordCount"] = 0
	this.Data["ChartsJSON"] = template.JS("[]")

	flash := beego.NewFlash()
	vc, dc, cl, name, ok := this.datastorePerfTarget()
	if !ok {
		flash.Error("Не указаны vCenter/датастор в маршруте")
		flash.Store(&this.Controller)
		return
	}

	to := time.Now().Local()
	from := to.Add(-72 * time.Hour)
	this.Data["FromLabel"] = from.Format("02.01.2006 15:04")
	this.Data["ToLabel"] = to.Format("02.01.2006 15:04")

	var samples []models.DatastorePerf
	_, err := orm.NewOrm().QueryTable(new(models.DatastorePerf)).
		Filter("Vcenter", vc).Filter("Datacenter", dc).Filter("Cluster", cl).
		Filter("DatastoreName", name).
		Filter("Start__gte", from.UTC()).Filter("Start__lt", to.UTC()).
		OrderBy("Start").All(&samples)
	if err != nil {
		flash.Error("Ошибка загрузки данных datastore_perf: %v", err)
		flash.Store(&this.Controller)
		return
	}
	this.Data["RecordCount"] = len(samples)

	charts := make([]*storageRecentChart, len(datastorePerfChartDefs))
	for i := range charts {
		charts[i] = &storageRecentChart{Title: datastorePerfChartDefs[i].Title, Unit: datastorePerfChartDefs[i].Unit,
			Hint:   reportChartHint(datastorePerfChartDefs[i].Title),
			Points: make([]vmPerfSeriesPoint, 0, len(samples))}
	}
	for i := range samples {
		t := samples[i].Start.UnixMilli()
		vals := datastorePerfChartValues(&samples[i])
		for j := range charts {
			if j < len(vals) {
				charts[j].Points = append(charts[j].Points, vmPerfSeriesPoint{T: t, V: vals[j]})
			}
		}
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

type datastoreMetricAgg struct {
	min, max, sum float64
	n             int
}

func (a *datastoreMetricAgg) add(v float64) {
	if a.n == 0 || v < a.min {
		a.min = v
	}
	if a.n == 0 || v > a.max {
		a.max = v
	}
	a.sum += v
	a.n++
}

type datastorePerfBucket struct {
	metrics [7]datastoreMetricAgg
}

// SprDatastoreMetricsView - отчёт по датастору за произвольный период.
// Для короткого периода (до 2 суток) точки группируются по часам, для
// длинного — по суткам; на графиках min/avg/max.
//
// Маршрут: /sprsrv/datastoremetricsview/:Vcenter/:Datacenter/:Cluster/:Datastore
func (this *MainController) SprDatastoreMetricsView() {
	RegisterRequest(this, LogTypeViewLoadTable)
	this.activeContent("sprsrv/datastoremetricsview")
	this.Data["RecordCount"] = 0
	this.Data["ChartsJSON"] = template.JS("[]")

	flash := beego.NewFlash()
	vc, dc, cl, name, ok := this.datastorePerfTarget()
	if !ok {
		flash.Error("Не указаны vCenter/датастор в маршруте")
		flash.Store(&this.Controller)
		return
	}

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

	var samples []models.DatastorePerf
	_, err := orm.NewOrm().QueryTable(new(models.DatastorePerf)).
		Filter("Vcenter", vc).Filter("Datacenter", dc).Filter("Cluster", cl).
		Filter("DatastoreName", name).
		Filter("Start__gte", from.UTC()).Filter("Start__lt", to.AddDate(0, 0, 1).UTC()).
		OrderBy("Start").All(&samples)
	if err != nil {
		flash.Error("Ошибка загрузки данных datastore_perf: %v", err)
		flash.Store(&this.Controller)
		return
	}
	this.Data["RecordCount"] = len(samples)

	bucketSec := int64(24 * 3600)
	if to.Sub(from) <= 48*time.Hour {
		bucketSec = 3600
	}
	byBucket := map[int64]*datastorePerfBucket{}
	for i := range samples {
		p := &samples[i]
		u := p.Start.Unix()
		b := u - u%bucketSec
		bucket := byBucket[b]
		if bucket == nil {
			bucket = &datastorePerfBucket{}
			byBucket[b] = bucket
		}
		vals := datastorePerfChartValues(p)
		for j := range vals {
			if j < len(bucket.metrics) {
				bucket.metrics[j].add(vals[j])
			}
		}
	}
	keys := make([]int64, 0, len(byBucket))
	for k := range byBucket {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	charts := make([]*vmPerfPeriodChart, len(datastorePerfChartDefs))
	for i := range charts {
		charts[i] = &vmPerfPeriodChart{Title: datastorePerfChartDefs[i].Title, Unit: datastorePerfChartDefs[i].Unit,
			Hint: reportChartHint(datastorePerfChartDefs[i].Title),
			Min:  make([]vmPerfSeriesPoint, 0, len(keys)),
			Avg:  make([]vmPerfSeriesPoint, 0, len(keys)),
			Max:  make([]vmPerfSeriesPoint, 0, len(keys))}
	}
	for _, k := range keys {
		bucket := byBucket[k]
		t := time.Unix(k, 0).In(time.Local).UnixMilli()
		for j := range charts {
			a := &bucket.metrics[j]
			if a.n == 0 {
				continue
			}
			charts[j].Min = append(charts[j].Min, vmPerfSeriesPoint{T: t, V: a.min})
			charts[j].Avg = append(charts[j].Avg, vmPerfSeriesPoint{T: t, V: a.sum / float64(a.n)})
			charts[j].Max = append(charts[j].Max, vmPerfSeriesPoint{T: t, V: a.max})
		}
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
