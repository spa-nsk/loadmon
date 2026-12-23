package cmdb

import (
	"loadmon/grpcclient"
	vsphere "loadmon/vspheremetrics"
	"strings"

	//"loadmon/itsystem"
	models "loadmon/models"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

// clusterDailyAgg — накопитель min/avg/max для суточного агрегата новых
// метрик ClusterRecord, вычисляемого из raw-точек CLPerf.
type clusterDailyAgg struct {
	n        int
	min, max float64
	sum      float64
}

func (a *clusterDailyAgg) add(v float64) {
	if a.n == 0 || v < a.min {
		a.min = v
	}
	if a.n == 0 || v > a.max {
		a.max = v
	}
	a.sum += v
	a.n++
}

func (a *clusterDailyAgg) average() float64 {
	if a.n == 0 {
		return 0
	}
	return a.sum / float64(a.n)
}

// aggregateClusterPerfDaily заполняет суточные агрегаты новых кластерных
// метрик из raw CLPerf. Для CPU ready минимум/среднее берутся по среднему
// ready ВМ (CPUReadyMs), максимум — по худшей ВМ (CPUReadyMaxMs); остальные
// поля (CPUUtilization, balloon/swap, IOPS, Net received/transmitted) —
// обычные min/avg/max. Raw-точки живут 3 суток, ClusterRecord — бессрочно.
func aggregateClusterPerfDaily(rec *models.ClusterRecord, perf []*vsphere.CLPerf) {
	if rec == nil || len(perf) == 0 {
		return
	}
	var cpuUtil, cpuReady, balloon, swap, readIOPS, writeIOPS, netRecv, netTrans, costop, compressed clusterDailyAgg
	var hostRead, hostWrite, hostQRead, hostQWrite, hostDropRx, hostDropTx, hostErrRx, hostErrTx, hostQDepth clusterDailyAgg
	var cpuLatency, memCompRate, memDecompRate, readOIO, writeOIO clusterDailyAgg
	var readyMax, costopMax, cpuLatencyMax float64
	for _, p := range perf {
		if p == nil {
			continue
		}
		cpuUtil.add(p.CPUUtilization)
		cpuReady.add(p.CPUReadyMs)
		if p.CPUReadyMaxMs > readyMax {
			readyMax = p.CPUReadyMaxMs
		}
		costop.add(p.CPUCostopMs)
		if p.CPUCostopMaxMs > costopMax {
			costopMax = p.CPUCostopMaxMs
		}
		compressed.add(p.MemCompressedMB)
		cpuLatency.add(p.CPULatencyPct)
		if p.CPULatencyMaxPct > cpuLatencyMax {
			cpuLatencyMax = p.CPULatencyMaxPct
		}
		memCompRate.add(p.MemCompressionRateKBps)
		memDecompRate.add(p.MemDecompressionRateKBps)
		readOIO.add(p.DiskReadOIO)
		writeOIO.add(p.DiskWriteOIO)
		balloon.add(p.MemBalloonMB)
		swap.add(p.MemSwapMB)
		readIOPS.add(p.DiskReadIOPS)
		writeIOPS.add(p.DiskWriteIOPS)
		netRecv.add(p.NetReceived)
		netTrans.add(p.NetTransmitted)
		hostRead.add(p.HostDiskReadIOPS)
		hostWrite.add(p.HostDiskWriteIOPS)
		hostQRead.add(p.HostDiskQueueReadLatencyMs)
		hostQWrite.add(p.HostDiskQueueWriteLatencyMs)
		hostDropRx.add(p.HostNetDroppedRx)
		hostDropTx.add(p.HostNetDroppedTx)
		hostErrRx.add(p.HostNetErrorsRx)
		hostErrTx.add(p.HostNetErrorsTx)
		hostQDepth.add(p.HostDiskMaxQueueDepth)
	}
	if cpuUtil.n == 0 {
		return
	}
	if readyMax == 0 {
		readyMax = cpuReady.max
	}
	if costopMax == 0 {
		costopMax = costop.max
	}
	if cpuLatencyMax == 0 {
		cpuLatencyMax = cpuLatency.max
	}
	rec.Cpu_utilization_minimum = cpuUtil.min
	rec.Cpu_utilization_average = cpuUtil.average()
	rec.Cpu_utilization_maximum = cpuUtil.max
	rec.Cpu_ready_minimum = cpuReady.min
	rec.Cpu_ready_average = cpuReady.average()
	rec.Cpu_ready_maximum = readyMax
	rec.Mem_balloon_minimum_mb = balloon.min
	rec.Mem_balloon_average_mb = balloon.average()
	rec.Mem_balloon_maximum_mb = balloon.max
	rec.Mem_swap_minimum_mb = swap.min
	rec.Mem_swap_average_mb = swap.average()
	rec.Mem_swap_maximum_mb = swap.max
	rec.Disk_read_iops_minimum = readIOPS.min
	rec.Disk_read_iops_average = readIOPS.average()
	rec.Disk_read_iops_maximum = readIOPS.max
	rec.Disk_write_iops_minimum = writeIOPS.min
	rec.Disk_write_iops_average = writeIOPS.average()
	rec.Disk_write_iops_maximum = writeIOPS.max
	rec.Net_received_minimum = netRecv.min
	rec.Net_received_average = netRecv.average()
	rec.Net_received_maximum = netRecv.max
	rec.Net_transmitted_minimum = netTrans.min
	rec.Net_transmitted_average = netTrans.average()
	rec.Net_transmitted_maximum = netTrans.max
	rec.Cpu_costop_minimum = costop.min
	rec.Cpu_costop_average = costop.average()
	rec.Cpu_costop_maximum = costopMax
	rec.Mem_compressed_minimum_mb = compressed.min
	rec.Mem_compressed_average_mb = compressed.average()
	rec.Mem_compressed_maximum_mb = compressed.max
	rec.Host_disk_read_iops_minimum = hostRead.min
	rec.Host_disk_read_iops_average = hostRead.average()
	rec.Host_disk_read_iops_maximum = hostRead.max
	rec.Host_disk_write_iops_minimum = hostWrite.min
	rec.Host_disk_write_iops_average = hostWrite.average()
	rec.Host_disk_write_iops_maximum = hostWrite.max
	rec.Host_disk_queue_read_latency_ms_minimum = hostQRead.min
	rec.Host_disk_queue_read_latency_ms_average = hostQRead.average()
	rec.Host_disk_queue_read_latency_ms_maximum = hostQRead.max
	rec.Host_disk_queue_write_latency_ms_minimum = hostQWrite.min
	rec.Host_disk_queue_write_latency_ms_average = hostQWrite.average()
	rec.Host_disk_queue_write_latency_ms_maximum = hostQWrite.max
	rec.Host_net_dropped_rx_minimum = hostDropRx.min
	rec.Host_net_dropped_rx_average = hostDropRx.average()
	rec.Host_net_dropped_rx_maximum = hostDropRx.max
	rec.Host_net_dropped_tx_minimum = hostDropTx.min
	rec.Host_net_dropped_tx_average = hostDropTx.average()
	rec.Host_net_dropped_tx_maximum = hostDropTx.max
	rec.Host_net_errors_rx_minimum = hostErrRx.min
	rec.Host_net_errors_rx_average = hostErrRx.average()
	rec.Host_net_errors_rx_maximum = hostErrRx.max
	rec.Host_net_errors_tx_minimum = hostErrTx.min
	rec.Host_net_errors_tx_average = hostErrTx.average()
	rec.Host_net_errors_tx_maximum = hostErrTx.max
	rec.Host_disk_max_queue_depth_minimum = hostQDepth.min
	rec.Host_disk_max_queue_depth_average = hostQDepth.average()
	rec.Host_disk_max_queue_depth_maximum = hostQDepth.max
	rec.Cpu_latency_minimum = cpuLatency.min
	rec.Cpu_latency_average = cpuLatency.average()
	rec.Cpu_latency_maximum = cpuLatencyMax
	rec.Mem_compression_rate_minimum_kbps = memCompRate.min
	rec.Mem_compression_rate_average_kbps = memCompRate.average()
	rec.Mem_compression_rate_maximum_kbps = memCompRate.max
	rec.Mem_decompression_rate_minimum_kbps = memDecompRate.min
	rec.Mem_decompression_rate_average_kbps = memDecompRate.average()
	rec.Mem_decompression_rate_maximum_kbps = memDecompRate.max
	rec.Disk_read_oio_minimum = readOIO.min
	rec.Disk_read_oio_average = readOIO.average()
	rec.Disk_read_oio_maximum = readOIO.max
	rec.Disk_write_oio_minimum = writeOIO.min
	rec.Disk_write_oio_average = writeOIO.average()
	rec.Disk_write_oio_maximum = writeOIO.max
}

func SaveClusterRecord(cl *vsphere.Cluster, clId int64, currentTime time.Time) (int64, []*vsphere.CLPerf, error) {
	//flMetrics := int32(0)
	//perf := make([]*vsphere.CLPerf, 0)
	//go func() {
	// Метрики кластера берём через gRPC (как в рабочем варианте): это
	// позволяет вынести источник vSphere в отдельный процесс и не держать
	// в памяти ночного сохранения все Perf-ряды сразу.
	// В старых/неполных справочниках и снимках кластер может прийти без
	// datacenter. Перед записью подставляем его из HostRecord/ClusterSpr,
	// иначе cluster_record остаётся с пустым datacenter, а ссылки на отчёты
	// (/clusterperfperiod/...//...) получают неверный путь.
	if strings.TrimSpace(cl.Datacenter) == "" {
		o := orm.NewOrm()
		var hr models.HostRecord
		if err := o.QueryTable(new(models.HostRecord)).
			Filter("Vcenter", cl.Vcenter).Filter("Cluster", cl.Name).
			OrderBy("-Date").Limit(1).One(&hr); err == nil && strings.TrimSpace(hr.Datacenter) != "" {
			cl.Datacenter = hr.Datacenter
		}
		if strings.TrimSpace(cl.Datacenter) == "" {
			var spr models.ClusterSprRecords
			if err := o.QueryTable("cluster_spr_records").
				Filter("Vcenter", cl.Vcenter).Filter("Name", cl.Name).Limit(1).One(&spr); err == nil {
				cl.Datacenter = spr.Datacenter
			}
		}
	}
	saveLog.Printf("SaveClusterRecord %s: старт (ClusterId=%d, vcenter=%s, datacenter=%s)", cl.Name, clId, cl.Vcenter, cl.Datacenter)
	perf := grpcclient.LoadClusterMetrics(cl.Vcenter, cl.Datacenter, cl.Name)
	//atomic.StoreInt32(&flMetrics, int32(1))
	//}()

	o := orm.NewOrm()

	// формируем запись по кластеру и вставляем в базу данных (по одной записи на кластер в сутки с итоговыми данными за сутки)
	//clusterRecord := models.ClusterRecord{Name: cl.Name, ClusterId: clId, Date: time.Now().Local()}
	clusterRecord := models.ClusterRecord{Name: cl.Name, ClusterId: clId, Date: currentTime}
	importClusterRecord(&clusterRecord, cl)
	aggregateClusterPerfDaily(&clusterRecord, perf)
	clusterId, err := o.Insert(&clusterRecord) // в переменной clusterId запоминаем id записи о кластере, далее этот номер будет использоваться для связи с хостами, харнилищами и виртуальными
	if err != nil {
		saveLog.Printf("SaveClusterRecord %s: ошибка вставки cluster_record: %v", cl.Name, err)
		return 0, nil, err
	}
	//ждем окончания запроса по метрикам
	//for i := int32(0); !atomic.CompareAndSwapInt32(&flMetrics, 1, 0); i++ { //ожидаем 1 в переменной flEnd
	//	if i >= atomic.LoadInt32(&vsphere.TimeOut) {
	//		saveLog.Println(timeOutError, cl.Name)
	//		break
	//	}
	//	time.Sleep(time.Millisecond)
	//runtime.Gosched() //передаём управление планировщику
	// }

	saveLog.Printf("SaveClusterRecord %s: cluster_record id=%d, perf-точек=%d", cl.Name, clusterId, len(perf))
	return clusterId, perf, nil
}

// SaveClusterPerf сохраняет сырые точки ClusterPerf (cluster_perf) для
// суточного блока сохранения кластера. Вызывается из SaveClusterData, в том
// числе в отдельном процессе metrics_saver, поэтому не использует
// in-process vspheremetrics: perf приходит из grpcclient.LoadClusterMetrics.
// Срок хранения raw-точек — 3 суток (ClearOldMetric), суточные агрегаты
// остаются в cluster_record бессрочно.
func SaveClusterPerf(clusterId int64, perf []*vsphere.CLPerf) {
	if clusterId <= 0 || len(perf) == 0 {
		return
	}
	o := orm.NewOrm()
	for _, clPerf := range perf {
		if clPerf == nil {
			continue
		}
		clusterPerf := models.ClusterPerf{ClusterId: clusterId}
		ImportClusterPerf(&clusterPerf, clPerf)
		if _, err := o.Insert(&clusterPerf); err != nil {
			// Одна битая точка не должна отменять остальные: данные живут
			// недолго, сохраняем всё, что можем.
			saveLog.Println("Ошибка вставки записи метрик по кластеру", clPerf.Start, err)
		}
	}
}

// CheckEnclosureSprRecord проверяет наличие в справочнике блейд-корзин (BladeSystems)
// записи для корзины хоста и при необходимости создаёт новую. Возвращает Id корзины.
