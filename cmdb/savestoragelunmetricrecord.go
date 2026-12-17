package cmdb

import (
	"log"
	"math"
	"time"

	models "loadmon/models"

	"github.com/beego/beego/v2/client/orm"
)

// SaveStorageLunMetricRecord агрегирует поминутные метрики LUN
// (storage_lun_metric) в суточные строки storage_lun_metric_record с
// min/avg/max и временем достижения экстремумов — по аналогии с
// SaveStorageMetricRecord для метрик СХД целиком.
func SaveStorageLunMetricRecord(currentTime time.Time) {
	dayStart := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 0, 0, 0, 0, currentTime.Location())
	o := orm.NewOrm()
	var rows []*models.StorageLunMetric
	_, err := o.QueryTable(new(models.StorageLunMetric)).
		Filter("CollectedAt__gte", dayStart).Filter("CollectedAt__lt", currentTime).
		OrderBy("StorageSystemsId", "VendorLunId", "CollectedAt").All(&rows)
	if err != nil {
		log.Println("cmdb.SaveStorageLunMetricRecord: ошибка чтения storage_lun_metric:", err)
		return
	}
	if len(rows) == 0 {
		log.Printf("cmdb.SaveStorageLunMetricRecord: за %s строк storage_lun_metric нет", dayStart.Format("2006-01-02"))
		return
	}
	type key struct {
		sys int64
		vid string
	}
	byLun := map[key][]*models.StorageLunMetric{}
	order := make([]key, 0)
	for _, r := range rows {
		if r == nil {
			continue
		}
		k := key{r.StorageSystemsId, r.VendorLunId}
		if _, ok := byLun[k]; !ok {
			order = append(order, k)
		}
		byLun[k] = append(byLun[k], r)
	}
	inserted, updated, failed := 0, 0, 0
	for _, k := range order {
		samples := byLun[k]
		rec := aggregateStorageLunMetricRecord(k.sys, k.vid, samples)
		rec.Date = dayStart
		rec.Time_Mfy = time.Now().Local()
		if samples[0] != nil {
			rec.LunName = samples[0].LunName
			rec.UID = samples[0].UID
			rec.ShortName = samples[0].ShortName
		}
		existing := models.StorageLunMetricRecord{}
		existing.StorageSystemsId = k.sys
		existing.VendorLunId = k.vid
		existing.Date = dayStart
		if err := o.Read(&existing, "StorageSystemsId", "VendorLunId", "Date"); err == nil {
			rec.Id = existing.Id
			if _, err := o.Update(rec); err != nil {
				log.Println("cmdb.SaveStorageLunMetricRecord: ошибка обновления:", k.sys, k.vid, err)
				failed++
			} else {
				updated++
			}
		} else if _, err := o.Insert(rec); err != nil {
			log.Println("cmdb.SaveStorageLunMetricRecord: ошибка вставки:", k.sys, k.vid, err)
			failed++
		} else {
			inserted++
		}
	}
	log.Printf("cmdb.SaveStorageLunMetricRecord: за %s из %d строк storage_lun_metric по %d LUN: создано %d, обновлено %d, ошибок %d",
		dayStart.Format("2006-01-02"), len(rows), len(order), inserted, updated, failed)
}

func aggregateStorageLunMetricRecord(storageID int64, vendorID string, samples []*models.StorageLunMetric) *models.StorageLunMetricRecord {
	rec := &models.StorageLunMetricRecord{StorageSystemsId: storageID, VendorLunId: vendorID, PerfCount: int64(len(samples))}
	if len(samples) == 0 {
		return rec
	}
	type acc struct {
		max, avgSum, min float64
		maxTime, minTime time.Time
	}
	newAcc := func() acc { return acc{max: -math.MaxFloat64, min: math.MaxFloat64} }
	upd := func(a *acc, v float64, t time.Time) {
		a.avgSum += v
		if v > a.max {
			a.max = v
			a.maxTime = t
		}
		if v < a.min {
			a.min = v
			a.minTime = t
		}
	}
	readIOPS, writeIOPS, totalIOPS := newAcc(), newAcc(), newAcc()
	readMBps, writeMBps := newAcc(), newAcc()
	readLat, writeLat := newAcc(), newAcc()
	for _, s := range samples {
		if s == nil {
			continue
		}
		upd(&readIOPS, s.ReadIOPS, s.CollectedAt)
		upd(&writeIOPS, s.WriteIOPS, s.CollectedAt)
		upd(&totalIOPS, s.TotalIOPS, s.CollectedAt)
		upd(&readMBps, s.ReadMBps, s.CollectedAt)
		upd(&writeMBps, s.WriteMBps, s.CollectedAt)
		upd(&readLat, s.ReadLatencyMs, s.CollectedAt)
		upd(&writeLat, s.WriteLatencyMs, s.CollectedAt)
	}
	n := float64(len(samples))
	rec.ReadIOPSMaximum, rec.ReadIOPSMaximumTime = readIOPS.max, readIOPS.maxTime
	rec.ReadIOPSMinimum, rec.ReadIOPSMinimumTime = readIOPS.min, readIOPS.minTime
	rec.ReadIOPSAverage = readIOPS.avgSum / n
	rec.WriteIOPSMaximum, rec.WriteIOPSMaximumTime = writeIOPS.max, writeIOPS.maxTime
	rec.WriteIOPSMinimum, rec.WriteIOPSMinimumTime = writeIOPS.min, writeIOPS.minTime
	rec.WriteIOPSAverage = writeIOPS.avgSum / n
	rec.TotalIOPSMaximum, rec.TotalIOPSMaximumTime = totalIOPS.max, totalIOPS.maxTime
	rec.TotalIOPSMinimum, rec.TotalIOPSMinimumTime = totalIOPS.min, totalIOPS.minTime
	rec.TotalIOPSAverage = totalIOPS.avgSum / n
	rec.ReadMBpsMaximum, rec.ReadMBpsMaximumTime = readMBps.max, readMBps.maxTime
	rec.ReadMBpsMinimum, rec.ReadMBpsMinimumTime = readMBps.min, readMBps.minTime
	rec.ReadMBpsAverage = readMBps.avgSum / n
	rec.WriteMBpsMaximum, rec.WriteMBpsMaximumTime = writeMBps.max, writeMBps.maxTime
	rec.WriteMBpsMinimum, rec.WriteMBpsMinimumTime = writeMBps.min, writeMBps.minTime
	rec.WriteMBpsAverage = writeMBps.avgSum / n
	rec.ReadLatencyMsMaximum, rec.ReadLatencyMsMaximumTime = readLat.max, readLat.maxTime
	rec.ReadLatencyMsMinimum, rec.ReadLatencyMsMinimumTime = readLat.min, readLat.minTime
	rec.ReadLatencyMsAverage = readLat.avgSum / n
	rec.WriteLatencyMsMaximum, rec.WriteLatencyMsMaximumTime = writeLat.max, writeLat.maxTime
	rec.WriteLatencyMsMinimum, rec.WriteLatencyMsMinimumTime = writeLat.min, writeLat.minTime
	rec.WriteLatencyMsAverage = writeLat.avgSum / n
	return rec
}
