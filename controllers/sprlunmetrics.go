package controllers

import (
	"encoding/json"
	"html/template"
	"loadmon/models"
	"sort"
	"strconv"
	"time"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

// lunReportTarget читает StorageSystemsId/VendorLunId из пути отчёта и
// заполняет заголовочные поля страницы (имя LUN и имя СХД).
func (this *MainController) lunReportTarget() (sid int64, vendor, lunName, ssName string, ok bool) {
	sidStr := this.Ctx.Input.Param(":StorageSystemsId")
	vendor = this.Ctx.Input.Param(":VendorLunId")
	if sidStr == "" || vendor == "" {
		return 0, vendor, "", "", false
	}
	id, err := strconv.ParseInt(sidStr, 10, 64)
	if err != nil || id <= 0 {
		return 0, vendor, "", "", false
	}
	o := orm.NewOrm()
	var ss models.StorageSystems
	if o.QueryTable("storage_systems").Filter("Id", id).One(&ss) == nil {
		ssName = firstNonEmpty(ss.ShortName, ss.IpAddress)
	}
	var m models.StorageLunMetric
	if o.QueryTable(new(models.StorageLunMetric)).
		Filter("StorageSystemsId", id).Filter("VendorLunId", vendor).
		OrderBy("-CollectedAt").Limit(1).One(&m) == nil {
		lunName = firstNonEmpty(m.LunName, m.ShortName, m.UID)
	}
	if lunName == "" {
		var r models.StorageLunMetricRecord
		if o.QueryTable(new(models.StorageLunMetricRecord)).
			Filter("StorageSystemsId", id).Filter("VendorLunId", vendor).
			OrderBy("-Date").Limit(1).One(&r) == nil {
			lunName = firstNonEmpty(r.LunName, r.ShortName, r.UID)
		}
	}
	if lunName == "" {
		lunName = vendor
	}
	this.Data["ShortName"] = lunName
	this.Data["IpAddress"] = ssName
	this.Data["StorageSystemsId"] = id
	this.Data["VendorLunId"] = vendor
	return id, vendor, lunName, ssName, true
}

func lunRawValues(p *models.StorageLunMetric) []float64 {
	return []float64{
		p.ReadIOPS, p.WriteIOPS, p.TotalIOPS,
		p.ReadMBps, p.WriteMBps, p.ReadLatencyMs, p.WriteLatencyMs,
	}
}

// SprLunMetricsRecent - метрики LUN за последние 3 суток по сырым снимкам
// storage_lun_metric.
//
// Маршрут: /sprsrv/lunmetricsrecent/:StorageSystemsId/:VendorLunId
func (this *MainController) SprLunMetricsRecent() {
	RegisterRequest(this, LogTypeViewLoadTable)
	this.activeContent("sprsrv/lunmetricsrecent")
	this.Data["FromLabel"] = ""
	this.Data["ToLabel"] = ""
	this.Data["RecordCount"] = 0
	this.Data["ChartsJSON"] = template.JS("[]")

	flash := beego.NewFlash()
	sid, vendor, _, _, ok := this.lunReportTarget()
	if !ok {
		flash.Error("Не указаны СХД/LUN в маршруте")
		flash.Store(&this.Controller)
		return
	}
	to := time.Now().Local()
	from := to.Add(-72 * time.Hour)
	this.Data["FromLabel"] = from.Format("02.01.2006 15:04")
	this.Data["ToLabel"] = to.Format("02.01.2006 15:04")

	var samples []models.StorageLunMetric
	_, err := orm.NewOrm().QueryTable(new(models.StorageLunMetric)).
		Filter("StorageSystemsId", sid).Filter("VendorLunId", vendor).
		Filter("CollectedAt__gte", from.UTC()).Filter("CollectedAt__lt", to.UTC()).
		OrderBy("CollectedAt").All(&samples)
	if err != nil {
		flash.Error("Ошибка загрузки storage_lun_metric: %v", err)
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
		t := samples[i].CollectedAt.UnixMilli()
		vals := lunRawValues(&samples[i])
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

// SprLunMetricsView - метрики LUN за период. Для короткого периода (до 2
// суток) используются сырые снимки с групировкой по часам, для длинного —
// суточные агрегаты storage_lun_metric_record (min/avg/max).
//
// Маршрут: /sprsrv/lunmetricsview/:StorageSystemsId/:VendorLunId
func (this *MainController) SprLunMetricsView() {
	RegisterRequest(this, LogTypeViewLoadTable)
	this.activeContent("sprsrv/lunmetricsview")
	this.Data["RecordCount"] = 0
	this.Data["ChartsJSON"] = template.JS("[]")

	flash := beego.NewFlash()
	sid, vendor, _, _, ok := this.lunReportTarget()
	if !ok {
		flash.Error("Не указаны СХД/LUN в маршруте")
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

	charts := make([]*vmPerfPeriodChart, len(datastorePerfChartDefs))
	for i := range charts {
		charts[i] = &vmPerfPeriodChart{Title: datastorePerfChartDefs[i].Title, Unit: datastorePerfChartDefs[i].Unit,
			Hint: reportChartHint(datastorePerfChartDefs[i].Title)}
	}

	if to.Sub(from) <= 48*time.Hour {
		var samples []models.StorageLunMetric
		_, err := orm.NewOrm().QueryTable(new(models.StorageLunMetric)).
			Filter("StorageSystemsId", sid).Filter("VendorLunId", vendor).
			Filter("CollectedAt__gte", from.UTC()).Filter("CollectedAt__lt", to.AddDate(0, 0, 1).UTC()).
			OrderBy("CollectedAt").All(&samples)
		if err != nil {
			flash.Error("Ошибка загрузки storage_lun_metric: %v", err)
			flash.Store(&this.Controller)
			return
		}
		this.Data["RecordCount"] = len(samples)
		byBucket := map[int64]*datastorePerfBucket{}
		for i := range samples {
			p := &samples[i]
			u := p.CollectedAt.Unix()
			b := u - u%3600
			bucket := byBucket[b]
			if bucket == nil {
				bucket = &datastorePerfBucket{}
				byBucket[b] = bucket
			}
			vals := lunRawValues(p)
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
	} else {
		var recs []models.StorageLunMetricRecord
		_, err := orm.NewOrm().QueryTable(new(models.StorageLunMetricRecord)).
			Filter("StorageSystemsId", sid).Filter("VendorLunId", vendor).
			Filter("Date__gte", from.UTC()).Filter("Date__lt", to.AddDate(0, 0, 1).UTC()).
			OrderBy("Date").All(&recs)
		if err != nil {
			flash.Error("Ошибка загрузки storage_lun_metric_record: %v", err)
			flash.Store(&this.Controller)
			return
		}
		this.Data["RecordCount"] = len(recs)
		for i := range recs {
			r := &recs[i]
			t := r.Date.UnixMilli()
			mins := []float64{r.ReadIOPSMinimum, r.WriteIOPSMinimum, r.TotalIOPSMinimum, r.ReadMBpsMinimum, r.WriteMBpsMinimum, r.ReadLatencyMsMinimum, r.WriteLatencyMsMinimum}
			avgs := []float64{r.ReadIOPSAverage, r.WriteIOPSAverage, r.TotalIOPSAverage, r.ReadMBpsAverage, r.WriteMBpsAverage, r.ReadLatencyMsAverage, r.WriteLatencyMsAverage}
			maxs := []float64{r.ReadIOPSMaximum, r.WriteIOPSMaximum, r.TotalIOPSMaximum, r.ReadMBpsMaximum, r.WriteMBpsMaximum, r.ReadLatencyMsMaximum, r.WriteLatencyMsMaximum}
			for j := range charts {
				if j >= len(mins) {
					continue
				}
				charts[j].Min = append(charts[j].Min, vmPerfSeriesPoint{T: t, V: mins[j]})
				charts[j].Avg = append(charts[j].Avg, vmPerfSeriesPoint{T: t, V: avgs[j]})
				charts[j].Max = append(charts[j].Max, vmPerfSeriesPoint{T: t, V: maxs[j]})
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
