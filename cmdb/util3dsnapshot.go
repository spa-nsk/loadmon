package cmdb

import (
	"log"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
	"loadmon/vspheremetrics"
)

// SaveUtil3DClusterSnapshot сохраняет текущий срез ClusterPerf для режима
// «3 суток» страницы /sprsrv/utilization3d. Штатная SaveMetricData пишет
// детальные cluster_perf/vm_perf только ночью; из-за этого до 23:59
// таймлайн 3D-страницы оставался пустым. Снимок раз в 5 минут даёт
// online-таймлайн без ожидания ночной агрегации.
//
// ClusterPerf.ClusterId ссылается на ClusterRecord.Id (как и в остальном
// коде), поэтому для каждого кластера ищется последняя суточная запись.
func SaveUtil3DClusterSnapshot() {
	clusters := infraClusters()
	if len(clusters) == 0 {
		return
	}
	o := orm.NewOrm()
	bucket := time.Now().Truncate(5 * time.Minute)

	for _, cl := range clusters {
		if cl == nil {
			continue
		}
		perf := infraClusterPerf(cl.Vcenter, cl.Datacenter, cl.Name)
		if len(perf) == 0 {
			continue
		}
		var latest *vspheremetrics.CLPerf
		for _, p := range perf {
			if p == nil {
				continue
			}
			if latest == nil || p.Start.After(latest.Start) {
				latest = p
			}
		}
		if latest == nil {
			continue
		}

		var rec models.ClusterRecord
		if err := o.QueryTable(new(models.ClusterRecord)).
			Filter("Name", cl.Name).
			Filter("Vcenter", cl.Vcenter).
			Filter("Datacenter", cl.Datacenter).
			OrderBy("-Date").One(&rec); err != nil {
			continue
		}
		exists := o.QueryTable(new(models.ClusterPerf)).
			Filter("ClusterId", rec.Id).
			Filter("Start", bucket).Exist()
		if exists {
			continue
		}
		_, err := o.Insert(&models.ClusterPerf{
			ClusterId:              rec.Id,
			Start:                  bucket,
			Cpu_usage:              latest.CPUUsage,
			Mem_usage:              latest.MemUsage,
			Disk_usage:             latest.DiskUsage,
			Disk_totalReadLatency:  latest.DiskTotalReadLatency,
			Disk_totalWriteLatency: latest.DiskTotalWriteLatency,
			Disk_write:             latest.DiskWrite,
			Disk_read:              latest.DiskRead,
			Net_usage:              latest.NetUsage,
			Net_received:           latest.NetReceived,
			Net_transmitted:        latest.NetTransmitted,
		})
		if err != nil {
			log.Println("cmdb.SaveUtil3DClusterSnapshot:", cl.Name, err)
		}
	}
}
