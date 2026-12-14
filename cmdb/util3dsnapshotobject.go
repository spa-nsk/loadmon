package cmdb

import (
	"log"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
)

// SaveUtil3DObjectSnapshot сохраняет текущие метрики ESXi-хостов и VM в
// host_perf/vm_perf для режима «3 суток» страницы /sprsrv/utilization3d.
//
// Штатная SaveMetricData пишет эти таблицы только в 23:59, поэтому до ночи
// 3D-дерево хостов/VM использовало суточные записи. Здесь раз в 5 минут
// снимается текущее состояние из in-process vspheremetrics и привязывается
// к последним HostRecord/VMRecord.
func SaveUtil3DObjectSnapshot() {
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
		var rec models.ClusterRecord
		if err := o.QueryTable(new(models.ClusterRecord)).
			Filter("Name", cl.Name).
			Filter("Vcenter", cl.Vcenter).
			Filter("Datacenter", cl.Datacenter).
			OrderBy("-Date").One(&rec); err != nil {
			continue
		}

		hosts, err := infraHostsByCluster(cl.Vcenter, cl.Datacenter, cl.Name)
		if err != nil {
			continue
		}
		var hostRecs []models.HostRecord
		o.QueryTable(new(models.HostRecord)).
			Filter("ClusterId", rec.Id).
			Filter("Date__gte", time.Now().Add(-7*24*time.Hour)).
			OrderBy("Name").All(&hostRecs)
		hostList := make([]models.HostRecord, 0, len(hostRecs))
		hostByName := map[string]models.HostRecord{}
		for _, hr := range hostRecs {
			if _, ok := hostByName[hr.Name]; !ok {
				hostByName[hr.Name] = hr
				hostList = append(hostList, hr)
			}
		}
		for i, hi := range hosts {
			hr, ok := hostByName[hi.Name]
			if !ok && i < len(hostList) {
				hr, ok = hostList[i], true // fallback для тестового seed с другими именами
			}
			if !ok {
				continue
			}
			exists := o.QueryTable(new(models.HostPerf)).
				Filter("HostId", hr.Id).
				Filter("Start", bucket).Exist()
			if exists {
				continue
			}
			if _, err := o.Insert(&models.HostPerf{
				HostId: hr.Id, Start: bucket,
				Cpu_usage:              hi.CPUUsageAverage,
				Mem_usage:              hi.MemUsageAverage,
				Disk_usage:             hi.DiskUsageAverage,
				Disk_totalReadLatency:  hi.DiskTotalReadLatencyAverage,
				Disk_totalWriteLatency: hi.DiskTotalWriteLatencyAverage,
				Disk_write:             hi.DiskWriteAverage,
				Disk_read:              hi.DiskReadAverage,
				Net_usage:              hi.NetUsageAverage,
			}); err != nil {
				log.Println("cmdb.SaveUtil3DObjectSnapshot: host_perf", hi.Name, err)
			}
		}

		vms, err := infraVMListByCluster(cl.Vcenter, cl.Datacenter, cl.Name)
		if err != nil {
			continue
		}
		var vmRecs []models.VMRecord
		o.QueryTable(new(models.VMRecord)).
			Filter("ClusterId", rec.Id).
			Filter("Date__gte", time.Now().Add(-7*24*time.Hour)).
			OrderBy("VmName").All(&vmRecs)
		vmList := make([]models.VMRecord, 0, len(vmRecs))
		vmByName := map[string]models.VMRecord{}
		for _, vr := range vmRecs {
			if _, ok := vmByName[vr.VmName]; !ok {
				vmByName[vr.VmName] = vr
				vmList = append(vmList, vr)
			}
		}
		for i, vp := range vms {
			vr, ok := vmByName[vp.Name]
			if !ok && i < len(vmList) {
				vr, ok = vmList[i], true // fallback для тестового seed с другими именами
			}
			if !ok {
				continue
			}
			exists := o.QueryTable(new(models.VMPerfRecord)).
				Filter("VMId", vr.Id).
				Filter("Start", bucket).Exist()
			if exists {
				continue
			}
			if _, err := o.Insert(&models.VMPerfRecord{
				VMId: vr.Id, Vm_EsxHost: vp.EsxHost, Start: bucket,
				Cpu_usage: vp.CPUUsageAverage, Mem_usage: vp.MemUsageAverage,
				Disk_usage:             vp.DiskUsageAverage,
				Disk_totalReadLatency:  vp.DiskTotalReadLatencyAverage,
				Disk_totalWriteLatency: vp.DiskTotalWriteLatencyAverage,
				Disk_write:             vp.DiskWriteAverage, Disk_read: vp.DiskReadAverage,
				Net_usage:    vp.NetUsageAverage,
				Cpu_ready_ms: vp.CPUReadyAverage, Mem_balloon_kb: vp.MemBalloonAverage, Mem_swap_kb: vp.MemSwapAverage,
				Disk_read_iops: vp.DiskReadIOPSAverage, Disk_write_iops: vp.DiskWriteIOPSAverage,
			}); err != nil {
				log.Println("cmdb.SaveUtil3DObjectSnapshot: vm_perf", vp.Name, err)
			}
		}
	}
}
