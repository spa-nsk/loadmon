package vspheremetrics

import (
	"log"
	"time"

	"github.com/vmware/govmomi/performance"
	"github.com/vmware/govmomi/view"
	"github.com/vmware/govmomi/vim25/types"

	"golang.org/x/net/context"
)

// LoadDatastoreMetricN собирает последние метрики производительности
// датасторов из vCenter: IOPS и скорость чтения/записи по счётчикам
// datastore.numberReadAveraged.average / datastore.numberWriteAveraged.average
// и datastore.read.average / datastore.write.average (КБ/с). Работает и для
// общих, и для локальных датасторов ESXi. Значения кладутся в объекты
// DataStoreMapList; историю/суточную агрегацию можно добавить отдельно.
func (infra *VMInfrastructure) LoadDatastoreMetricN(ctx context.Context, vc VCenter) error {
	if infra == nil || infra.IsLockGetMetric() {
		return nil
	}
	begin := time.Now().Local()
	c, err := vc.Connect()
	if err != nil {
		log.Printf("LoadDatastoreMetricN: подключение %s: %v", vc.Hostname, err)
		return err
	}
	defer c.Logout(ctx)

	m := view.NewManager(c.Client)
	v, err := m.CreateContainerView(ctx, c.Client.ServiceContent.RootFolder, []string{"Datastore"}, true)
	if err != nil {
		return err
	}
	defer v.Destroy(ctx)
	refs, err := v.Find(ctx, []string{"Datastore"}, nil)
	if err != nil {
		return err
	}
	if len(refs) == 0 {
		return nil
	}

	perfManager := performance.NewManager(c.Client)
	// Для Datastore vCenter не принимает IntervalId=20 (как у Host/VM):
	// на реальных vCenter это даёт ServerFaultCode "querySpec.interval".
	// Берём минимальный доступный исторический интервал (обычно 300 с,
	// Past Day): запрос без IntervalId (real-time) на реальных vCenter
	// возвращает пустой набор по части массивов. Если исторический не дал
	// данных, ниже пробуем штатный интервал как fallback.
	intervalID := int32(300)
	if ints, err := perfManager.HistoricalInterval(ctx); err == nil {
		var best int32
		for _, in := range ints {
			if !in.Enabled || in.SamplingPeriod < 60 {
				continue
			}
			if best == 0 || in.SamplingPeriod < best {
				best = in.SamplingPeriod
			}
		}
		if best > 0 {
			intervalID = best
		}
	}
	spec := types.PerfQuerySpec{
		MaxSample:  2,
		MetricId:   []types.PerfMetricId{{Instance: "*"}},
		IntervalId: intervalID,
	}
	metricNames := []string{
		"datastore.numberReadAveraged.average",
		"datastore.numberWriteAveraged.average",
		"datastore.read.average",
		"datastore.write.average",
		"datastore.totalReadLatency.average",
		"datastore.totalWriteLatency.average",
	}
	updated := 0
	applyMetric := func(metric performance.EntityMetric) bool {
		ds, ok := infra.DataStoreMapList.Get(vc.Hostname + "/" + metric.Entity.Value)
		if !ok || ds == nil {
			return false
		}
		var readIops, writeIops, readKBps, writeKBps, readLatency, writeLatency float64
		hasAny := false
		for _, series := range metric.Value {
			if len(series.Value) == 0 {
				continue
			}
			v := float64(series.Value[len(series.Value)-1])
			switch series.Name {
			case "datastore.numberReadAveraged.average":
				readIops = v
				hasAny = true
			case "datastore.numberWriteAveraged.average":
				writeIops = v
				hasAny = true
			case "datastore.read.average":
				readKBps = v
				hasAny = true
			case "datastore.write.average":
				writeKBps = v
				hasAny = true
			case "datastore.totalReadLatency.average":
				readLatency = v
			case "datastore.totalWriteLatency.average":
				writeLatency = v
			}
		}
		if !hasAny {
			return false
		}
		var perfAt time.Time
		if n := len(metric.SampleInfo); n > 0 {
			perfAt = metric.SampleInfo[n-1].Timestamp.Local()
		}
		ds.LockObject()
		ds.ReadIops = readIops
		ds.WriteIops = writeIops
		// vSphere отдаёт скорость в КБ/с, в карточке показываем МБ/с.
		ds.ReadMBps = readKBps / 1024.0
		ds.WriteMBps = writeKBps / 1024.0
		ds.ReadLatencyMs = readLatency
		ds.WriteLatencyMs = writeLatency
		ds.HasPerf = true
		ds.PerfAt = perfAt
		ds.UnLockObject()
		return true
	}

	// vpxd.stats.maxQueryMetrics ограничивает число метрик в одном запросе
	// (на реальных vCenter при большом числе датасторов запрос всех сразу
	// падает с ServerFaultCode maxQueryMetrics). Опрашиваем пачками; если
	// пачка всё равно не проходит — делим её пополам, вплоть до одного
	// датастора.
	const datastoreBatchSize = 8
	var fetch func(batch []types.ManagedObjectReference)
	fetch = func(batch []types.ManagedObjectReference) {
		if len(batch) == 0 {
			return
		}
		sample, err := perfManager.SampleByName(ctx, spec, metricNames, batch)
		if err != nil {
			if len(batch) > 1 {
				mid := len(batch) / 2
				fetch(batch[:mid])
				fetch(batch[mid:])
				return
			}
			log.Printf("LoadDatastoreMetricN %s: SampleByName: %v", vc.Hostname, err)
			return
		}
		result, err := perfManager.ToMetricSeries(ctx, sample)
		if err != nil {
			log.Printf("LoadDatastoreMetricN %s: ToMetricSeries: %v", vc.Hostname, err)
			return
		}
		for _, metric := range result {
			if applyMetric(metric) {
				updated++
			}
		}
	}
	for start := 0; start < len(refs); start += datastoreBatchSize {
		end := start + datastoreBatchSize
		if end > len(refs) {
			end = len(refs)
		}
		fetch(refs[start:end])
	}
	if updated == 0 && intervalID != 0 {
		// Исторический интервал не дал данных — пробуем штатный real-time/
		// default-интервал vCenter.
		spec.IntervalId = 0
		for start := 0; start < len(refs); start += datastoreBatchSize {
			end := start + datastoreBatchSize
			if end > len(refs) {
				end = len(refs)
			}
			fetch(refs[start:end])
		}
	}
	if updated > 0 {
		log.Printf("LoadDatastoreMetricN %s: обновлено датасторов=%d за %s (%s)",
			vc.Hostname, updated, time.Since(begin).Round(time.Millisecond), time.Now().Local().Format("2006-01-02 15:04:05"))
	} else {
		log.Printf("LoadDatastoreMetricN %s: метрики не обновлены (refs=%d, intervalId=%d)", vc.Hostname, len(refs), intervalID)
	}
	return nil
}
