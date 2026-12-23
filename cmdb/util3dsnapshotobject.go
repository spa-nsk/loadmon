package cmdb

import (
	"log"
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

// snapshotVMPointPerf берёт средние значения из временного ряда VMPoint.
// Агрегаты VMPoint могут быть ещё не пересчитаны (например, сразу после
// обновления инвентаря), поэтому для снимка надёжнее усреднить Perf.
func snapshotVMPointPerf(vp vsphere.VMPoint) (cpu, mem, disk, diskRead, diskWrite, net, ready, balloon, swap, readIOPS, writeIOPS, readLat, writeLat, costop, compressed, latency, compRate, decompRate, readOIO, writeOIO float64) {
	n := 0
	for _, p := range vp.Perf {
		if p == nil {
			continue
		}
		n++
		cpu += p.CPUUsage
		mem += p.MemUsage
		disk += p.DiskUsage
		diskRead += p.DiskRead
		diskWrite += p.DiskWrite
		net += p.NetUsage
		ready += p.CPUReadyMs
		balloon += p.MemBalloonKB
		swap += p.MemSwapKB
		readIOPS += p.DiskReadIOPS
		writeIOPS += p.DiskWriteIOPS
		readLat += p.DiskTotalReadLatency
		writeLat += p.DiskTotalWriteLatency
		costop += p.CPUCostopMs
		compressed += p.MemCompressedKB
		latency += p.CPULatencyPct
		compRate += p.MemCompressionRateKBps
		decompRate += p.MemDecompressionRateKBps
		readOIO += p.DiskReadOIO
		writeOIO += p.DiskWriteOIO
	}
	if n == 0 {
		return vp.CPUUsageAverage, vp.MemUsageAverage, vp.DiskUsageAverage,
			vp.DiskReadAverage, vp.DiskWriteAverage, vp.NetUsageAverage,
			vp.CPUReadyAverage, vp.MemBalloonAverage, vp.MemSwapAverage,
			vp.DiskReadIOPSAverage, vp.DiskWriteIOPSAverage,
			vp.DiskTotalReadLatencyAverage, vp.DiskTotalWriteLatencyAverage, 0, 0, 0, 0, 0, 0, 0
	}
	d := float64(n)
	return cpu / d, mem / d, disk / d, diskRead / d, diskWrite / d, net / d,
		ready / d, balloon / d, swap / d, readIOPS / d, writeIOPS / d, readLat / d, writeLat / d,
		costop / d, compressed / d, latency / d, compRate / d, decompRate / d, readOIO / d, writeOIO / d
}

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

		// Снимок метрик датасторов для отчётов страницы ИТ-систем.
		if len(cl.Storage) > 0 {
			var existingDS []models.DatastorePerf
			if _, qerr := o.QueryTable(new(models.DatastorePerf)).
				Filter("Vcenter", cl.Vcenter).Filter("Datacenter", cl.Datacenter).
				Filter("Cluster", cl.Name).Filter("Start", bucket).All(&existingDS); qerr == nil {
				seenDS := map[string]bool{}
				for i := range existingDS {
					seenDS[existingDS[i].DatastoreName] = true
				}
				for _, ds := range cl.Storage {
					if ds == nil {
						continue
					}
					ds.LockObject()
					name := strings.TrimSpace(ds.StorageName)
					if !ds.HasPerf || name == "" || seenDS[name] {
						ds.UnLockObject()
						continue
					}
					row := models.DatastorePerf{
						Vcenter: cl.Vcenter, Datacenter: cl.Datacenter, Cluster: cl.Name,
						DatastoreName: name, UID: ds.UID, Start: bucket,
						ReadIops: ds.ReadIops, WriteIops: ds.WriteIops,
						ReadMBps: ds.ReadMBps, WriteMBps: ds.WriteMBps,
						ReadLatencyMs: ds.ReadLatencyMs, WriteLatencyMs: ds.WriteLatencyMs,
					}
					ds.UnLockObject()
					if _, ierr := o.Insert(&row); ierr != nil {
						log.Println("cmdb.SaveUtil3DObjectSnapshot: datastore_perf", name, ierr)
					} else {
						seenDS[name] = true
					}
				}
			}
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
		hostByName := map[string]models.HostRecord{}
		for _, hr := range hostRecs {
			if _, ok := hostByName[hr.Name]; !ok {
				hostByName[hr.Name] = hr
			}
		}
		for _, hi := range hosts {
			hr, ok := hostByName[hi.Name]
			if !ok {
				continue
			}
			exists := o.QueryTable(new(models.HostPerf)).
				Filter("HostId", hr.Id).
				Filter("Start", bucket).Exist()
			if exists {
				continue
			}
			den := 1.0
			if hi.PerfCount > 0 {
				den = float64(hi.PerfCount)
			} else if len(hi.Perf) > 0 {
				den = float64(len(hi.Perf))
			}
			var lastPerf *vsphere.HSPerf
			if len(hi.Perf) > 0 {
				lastPerf = hi.Perf[len(hi.Perf)-1]
			}
			hostPerf := &models.HostPerf{
				HostId: hr.Id, Start: bucket,
				Cpu_usage:              hi.CPUUsageAverage / den,
				Mem_usage:              hi.MemUsageAverage / den,
				Disk_usage:             hi.DiskUsageAverage / den,
				Disk_totalReadLatency:  hi.DiskTotalReadLatencyAverage / den,
				Disk_totalWriteLatency: hi.DiskTotalWriteLatencyAverage / den,
				Disk_write:             hi.DiskWriteAverage / den,
				Disk_read:              hi.DiskReadAverage / den,
				Net_usage:              hi.NetUsageAverage / den,
			}
			if lastPerf != nil {
				hostPerf.Disk_read_iops = lastPerf.DiskReadIOPS
				hostPerf.Disk_write_iops = lastPerf.DiskWriteIOPS
				hostPerf.Disk_queue_read_latency_ms = lastPerf.DiskQueueReadLatencyMs
				hostPerf.Disk_queue_write_latency_ms = lastPerf.DiskQueueWriteLatencyMs
				hostPerf.Net_dropped_rx = lastPerf.NetDroppedRx
				hostPerf.Net_dropped_tx = lastPerf.NetDroppedTx
				hostPerf.Net_errors_rx = lastPerf.NetErrorsRx
				hostPerf.Net_errors_tx = lastPerf.NetErrorsTx
				hostPerf.Disk_max_queue_depth = lastPerf.DiskMaxQueueDepth
			}
			if _, err := o.Insert(hostPerf); err != nil {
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
		vmByName := map[string]models.VMRecord{}
		for _, vr := range vmRecs {
			if _, ok := vmByName[vr.VmName]; !ok {
				vmByName[vr.VmName] = vr
			}
		}
		for _, vp := range vms {
			vr, ok := vmByName[vp.Name]
			if !ok {
				continue
			}
			exists := o.QueryTable(new(models.VMPerfRecord)).
				Filter("VMId", vr.Id).
				Filter("Start", bucket).Exist()
			if exists {
				continue
			}
			cpu, mem, disk, dRead, dWrite, net, ready, balloon, swap, rIops, wIops, rLat, wLat, costop, compressed, latency, compRate, decompRate, readOIO, writeOIO := snapshotVMPointPerf(vp)
			if _, err := o.Insert(&models.VMPerfRecord{
				VMId: vr.Id, Vm_EsxHost: vp.EsxHost, Start: bucket,
				Cpu_usage: cpu, Mem_usage: mem, Disk_usage: disk,
				Disk_totalReadLatency: rLat, Disk_totalWriteLatency: wLat,
				Disk_write: dWrite, Disk_read: dRead,
				Net_usage:    net,
				Cpu_ready_ms: ready, Mem_balloon_kb: balloon, Mem_swap_kb: swap,
				Disk_read_iops: rIops, Disk_write_iops: wIops,
				Cpu_costop_ms: costop, Mem_compressed_kb: compressed,
				Cpu_latency_pct: latency, Mem_compression_rate_kbps: compRate, Mem_decompression_rate_kbps: decompRate,
				Disk_read_oio: readOIO, Disk_write_oio: writeOIO,
			}); err != nil {
				log.Println("cmdb.SaveUtil3DObjectSnapshot: vm_perf", vp.Name, err)
			}
		}
	}
}
