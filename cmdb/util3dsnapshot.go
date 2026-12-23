package cmdb

import (
	"log"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

// SaveUtil3DClusterSnapshot сохраняет raw-срез кластера в cluster_perf для
// режима «3 суток» страницы /sprsrv/utilization3d и отчётов. Штатная
// SaveMetricData пишет детальные cluster_perf/vm_perf только ночью (за
// прошедшие сутки); до 23:59 сырых точек по кластеру нет. Раз в минуту
// выбираем последний CLPerf из in-process vspheremetrics и пишем один срез
// с шагом 5 минут — этого достаточно для таймлайна и сохраняет все поля
// CLPerf (CPU/память/диск/сеть/CPU ready/balloon/swap/IOPS).
//
// Raw cluster_perf хранится 3 суток (ClearOldMetric, retention
// vmPerfRetention); суточные агрегаты остаются в cluster_record бессрочно.
//
// ClusterPerf.ClusterId ссылается на ClusterRecord.Id (HostRecord.ClusterId —
// тоже на ClusterRecord.Id, см. SaveClusterRecord/SaveHostRecord).
func SaveUtil3DClusterSnapshot() {
	clusters := infraClusters()
	if len(clusters) == 0 {
		return
	}
	o := orm.NewOrm()
	now := time.Now()
	bucket := now.Truncate(5 * time.Minute)

	for _, cl := range clusters {
		if cl == nil {
			continue
		}
		// Пересобираем Perf из текущих хостов/ВМ in-process: в процессе
		// metrics_grpc CalcPerfomance сам по себе не вызывается до gRPC-запроса,
		// поэтому cl.Perf может быть пустым/устаревшим.
		cl.CalcPerfomance()
		if len(cl.Perf) == 0 {
			continue
		}
		// Последняя точка in-process Perf — она уже содержит и данные
		// хостов, и агрегаты по ВМ (CPU ready/balloon/swap/IOPS).
		var sample *vsphere.CLPerf
		for _, p := range cl.Perf {
			if p == nil {
				continue
			}
			if sample == nil || p.Start.After(sample.Start) {
				sample = p
			}
		}
		if sample == nil {
			continue
		}

		var rec models.ClusterRecord
		if err := o.QueryTable(new(models.ClusterRecord)).
			Filter("Vcenter", cl.Vcenter).
			Filter("Datacenter", cl.Datacenter).
			Filter("Name", cl.Name).
			OrderBy("-Date").Limit(1).One(&rec); err != nil {
			// Пока у кластера нет ни одной суточной записи, привязать raw
			// некуда; запись появится после ближайшего ночного SaveMetricData
			// или следующего вызова сохранения.
			continue
		}

		exists := o.QueryTable(new(models.ClusterPerf)).
			Filter("ClusterId", rec.Id).
			Filter("Start", bucket).Exist()
		if exists {
			continue
		}
		cp := models.ClusterPerf{ClusterId: rec.Id}
		ImportClusterPerf(&cp, sample)
		cp.ClusterId = rec.Id
		cp.Start = bucket
		if _, err := o.Insert(&cp); err != nil {
			log.Println("cmdb.SaveUtil3DClusterSnapshot:", rec.Name, err)
		}
	}
}
