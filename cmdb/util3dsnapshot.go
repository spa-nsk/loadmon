package cmdb

import (
	"log"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
)

// SaveUtil3DClusterSnapshot сохраняет текущий срез ClusterPerf для режима
// «3 суток» страницы /sprsrv/utilization3d. Штатная SaveMetricData пишет
// детальные cluster_perf/vm_perf только ночью; до 23:59 таймлайн 3D-страницы
// оставался пустым. Раз в минуту агрегируем последние HostRecord по кластеру
// и пишем один ClusterPerf-срез — этого достаточно для 15-минутных корзин
// таймлайна.
//
// ClusterPerf.ClusterId ссылается на ClusterRecord.Id (HostRecord.ClusterId —
// тоже на ClusterRecord.Id, см. SaveClusterRecord/SaveHostRecord).
func SaveUtil3DClusterSnapshot() {
	o := orm.NewOrm()
	now := time.Now()
	bucket := now.Truncate(5 * time.Minute)

	var hosts []models.HostRecord
	if _, err := o.QueryTable(new(models.HostRecord)).
		Filter("Date__gte", now.Add(-48*time.Hour)).All(&hosts); err != nil {
		log.Println("cmdb.SaveUtil3DClusterSnapshot: host_record:", err)
		return
	}
	if len(hosts) == 0 {
		return
	}

	// Последняя суточная запись на каждый сервер.
	latest := map[int64]models.HostRecord{}
	for _, h := range hosts {
		if cur, ok := latest[h.ServerId]; !ok || h.Date.After(cur.Date) {
			latest[h.ServerId] = h
		}
	}

	type agg struct {
		n        int
		cpu, mem float64
		disk     float64
	}
	byCluster := map[int64]*agg{}
	for _, h := range latest {
		if h.ClusterId <= 0 {
			continue
		}
		a, ok := byCluster[h.ClusterId]
		if !ok {
			a = &agg{}
			byCluster[h.ClusterId] = a
		}
		a.n++
		a.cpu += h.Cpu_usage_average
		a.mem += h.Mem_usage_average
		a.disk += h.Disk_usage_average
	}

	for clusterRecordId, a := range byCluster {
		if a.n == 0 {
			continue
		}
		var rec models.ClusterRecord
		if err := o.QueryTable(new(models.ClusterRecord)).
			Filter("Id", clusterRecordId).One(&rec); err != nil {
			continue
		}
		exists := o.QueryTable(new(models.ClusterPerf)).
			Filter("ClusterId", clusterRecordId).
			Filter("Start", bucket).Exist()
		if exists {
			continue
		}
		if _, err := o.Insert(&models.ClusterPerf{
			ClusterId:  clusterRecordId,
			Start:      bucket,
			Cpu_usage:  a.cpu / float64(a.n),
			Mem_usage:  a.mem / float64(a.n),
			Disk_usage: a.disk / float64(a.n),
		}); err != nil {
			log.Println("cmdb.SaveUtil3DClusterSnapshot:", rec.Name, err)
		}
	}
}
