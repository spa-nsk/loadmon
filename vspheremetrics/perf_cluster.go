package vspheremetrics

import (
	"math"
	"sort"
	"time"
)

func (cl *Cluster) AddHostPerfomance(hi HostInfo) {
	if cl == nil {
		return
	}
	cl.LockObject()
	defer cl.UnLockObject()

	cl.CPUMhzAvg = cl.CPUMhzAvg + hi.CPUMhz
	cl.AllNumCPUPkgs = cl.AllNumCPUPkgs + hi.NumCPUPkgs
	cl.AllNumCPUCores = cl.AllNumCPUCores + hi.NumCPUCores
	cl.AllNumCPUThreads = cl.AllNumCPUThreads + hi.NumCPUThreads
	cl.AllMemorySizeGB = cl.AllMemorySizeGB + hi.MemorySizeGB
	cl.CPUUsageMaximum = cl.CPUUsageMaximum + hi.CPUUsageMaximum
	cl.CPUUsageAverage = cl.CPUUsageAverage + hi.CPUUsageAverage
	cl.CPUUsageMinimum = cl.CPUUsageMinimum + hi.CPUUsageMinimum
	cl.MemUsageMaximum = cl.MemUsageMaximum + hi.MemUsageMaximum
	cl.MemUsageAverage = cl.MemUsageAverage + hi.MemUsageAverage
	cl.MemUsageMinimum = cl.MemUsageMinimum + hi.MemUsageMinimum
	cl.DiskUsageMaximum = cl.DiskUsageMaximum + hi.DiskUsageMaximum
	cl.DiskUsageAverage = cl.DiskUsageAverage + hi.DiskUsageAverage
	cl.DiskUsageMinimum = cl.DiskUsageMinimum + hi.DiskUsageMinimum
	cl.DiskTotalReadLatencyMaximum = cl.DiskTotalReadLatencyMaximum + hi.DiskTotalReadLatencyMaximum
	cl.DiskTotalReadLatencyAverage = cl.DiskTotalReadLatencyAverage + hi.DiskTotalReadLatencyAverage
	cl.DiskTotalReadLatencyMinimum = cl.DiskTotalReadLatencyMinimum + hi.DiskTotalReadLatencyMinimum
	cl.DiskTotalWriteLatencyMaximum = cl.DiskTotalWriteLatencyMaximum + hi.DiskTotalWriteLatencyMaximum
	cl.DiskTotalWriteLatencyAverage = cl.DiskTotalWriteLatencyAverage + hi.DiskTotalWriteLatencyAverage
	cl.DiskTotalWriteLatencyMinimum = cl.DiskTotalWriteLatencyMinimum + hi.DiskTotalWriteLatencyMinimum
	cl.DiskWriteMaximum = cl.DiskWriteMaximum + hi.DiskWriteMaximum
	cl.DiskWriteAverage = cl.DiskWriteAverage + hi.DiskWriteAverage
	cl.DiskWriteMinimum = cl.DiskWriteMinimum + hi.DiskWriteMinimum
	cl.DiskReadMaximum = cl.DiskReadMaximum + hi.DiskReadMaximum
	cl.DiskReadAverage = cl.DiskReadAverage + hi.DiskReadAverage
	cl.DiskReadMinimum = cl.DiskReadMinimum + hi.DiskReadMinimum
	cl.NetUsageMaximum = cl.NetUsageMaximum + hi.NetUsageMaximum
	cl.NetUsageAverage = cl.NetUsageAverage + hi.NetUsageAverage
	cl.NetUsageMinimum = cl.NetUsageMinimum + hi.NetUsageMinimum
	cl.CPUBilling = cl.CPUBilling + hi.CPUBilling
	cl.DiskBilling = cl.DiskBilling + hi.DiskBilling
	// ИСПРАВЛЕНО 2026-09-01: было `cl.DiskBilling + hi.MemBilling` - опечатка
	// (использовалось cl.DiskBilling вместо cl.MemBilling), из-за которой
	// MemBilling кластера портился значением DiskBilling. Сейчас безобидно
	// (DiskBilling всегда 0.0, см. комментарий ниже про CalcPerfomance), но
	// исправлено на будущее.
	cl.MemBilling = cl.MemBilling + hi.MemBilling
	cl.NetBilling = cl.NetBilling + hi.NetBilling
	cl.CoreTransferRate = float64(cl.AllocatedCoreCount) / float64(cl.AllNumCPUCores)
	cl.MemoryTransferRate = float64(cl.AllocatedMemorySizeGb) / float64(cl.AllMemorySizeGB)
}

// CalcHostPerfomance пересчитывает суммарные ресурсы кластера по всем входящим в него хостам (Hosts).
func (cl *Cluster) CalcHostPerfomance() {
	if cl == nil {
		return
	}

	cl.LockObject()
	defer cl.UnLockObject()

	count := float64(len(cl.Hosts))
	if len(cl.Hosts) == 0 {
		return
	}

	cl.CPUMhzAvg = int32(float64(cl.CPUMhzAvg) / count)
	cl.CPUUsageMaximum = cl.CPUUsageMaximum / count
	cl.CPUUsageAverage = cl.CPUUsageAverage / count
	cl.CPUUsageMinimum = cl.CPUUsageMinimum / count
	cl.MemUsageMaximum = cl.MemUsageMaximum / count
	cl.MemUsageAverage = cl.MemUsageAverage / count
	cl.MemUsageMinimum = cl.MemUsageMinimum / count
}

// CalcPerfomance пересчитывает агрегированные метрики производительности кластера
// (CPU, память, диски, сеть) на основе метрик его хостов и виртуальных машин.
func (cl *Cluster) CalcPerfomance() {
	if cl == nil {
		return
	}

	//cl.LockObject()
	//defer cl.UnLockObject()

	if len(cl.Hosts) == 0 {
		return
	}
	maxCount := int64(0)

	// AllNumCPUPkgs/AllNumCPUCores/AllNumCPUThreads/AllMemorySizeGB/CPUMhzAvg
	// пересчитываются заново из cl.Hosts ниже через += - если не обнулить их
	// здесь, каждый повторный вызов CalcPerfomance для одного и того же
	// объекта Cluster (а при обращении через указатель, как в
	// GetClusterMetrics/GetClusterPerfByKey, это тот же объект, что лежит в
	// ClusterMapList) добавлял бы суммы хостов ПОВЕРХ уже накопленных -
	// значения росли бы без ограничений при каждом обновлении.
	cl.AllNumCPUPkgs = 0
	cl.AllNumCPUCores = 0
	cl.AllNumCPUThreads = 0
	cl.AllMemorySizeGB = 0
	cl.CPUMhzAvg = 0

	cl.CPUUsageMinimum = math.MaxFloat64
	cl.MemUsageMinimum = math.MaxFloat64
	cl.DiskUsageMinimum = math.MaxFloat64
	cl.DiskTotalReadLatencyMinimum = math.MaxFloat64
	cl.DiskTotalWriteLatencyMinimum = math.MaxFloat64
	cl.DiskWriteMinimum = math.MaxFloat64
	cl.DiskReadMinimum = math.MaxFloat64
	cl.NetUsageMinimum = math.MaxFloat64

	// ИСПРАВЛЕНО 2026-09-01: cl.*Billing ниже накапливаются через += по всем
	// cl.Hosts при КАЖДОМ вызове CalcPerfomance - как и AllNumCPUPkgs и т.п.
	// выше, без обнуления перед циклом они бы бесконечно росли при каждом
	// повторном вызове для одного и того же объекта Cluster (а
	// CalcPerfomance вызывается на живом, разделяемом объекте из
	// ClusterMapList - см. grpcserver/handler_cluster.go,
	// grpcserver/message_cluster.go - при каждом запросе метрик кластера по
	// gRPC, в т.ч. из cmdb.SaveMetricData). Раньше обнуление отсутствовало.
	cl.CPUBilling = 0.0
	cl.DiskBilling = 0.0
	cl.MemBilling = 0.0
	cl.NetBilling = 0.0

	for _, hs := range cl.Hosts {
		if hs.PerfCount > maxCount {
			maxCount = hs.PerfCount
		}

		cl.CPUMhzAvg += (hs.CPUMhz * int32(hs.NumCPUCores))
		cl.AllNumCPUPkgs += hs.NumCPUPkgs
		cl.AllNumCPUCores += hs.NumCPUCores
		cl.AllNumCPUThreads += hs.NumCPUThreads
		cl.AllMemorySizeGB += hs.MemorySizeGB

		if len(hs.Perf) == 0 {
			continue
		}

		cl.CPUBilling += hs.CPUBilling
		cl.DiskBilling += hs.DiskBilling
		cl.MemBilling += hs.MemBilling
		cl.NetBilling += hs.NetBilling
	}

	if cl.AllNumCPUCores > 0 {
		cl.CPUMhzAvg = cl.CPUMhzAvg / int32(cl.AllNumCPUCores)
	}

	cl.Perf = make([]*CLPerf, maxCount)

	for i := 0; i < int(maxCount); i++ {
		cl.Perf[i] = &CLPerf{}
		cl.Perf[i].Init()
		cl.Perf[i].ID = int64(i)
		cl.Perf[i].CPUUsage = 0.0
		cl.Perf[i].CPUUtilization = 0.0
		cl.Perf[i].MemUsage = 0.0
		cl.Perf[i].DiskUsage = 0.0
		cl.Perf[i].DiskTotalReadLatency = 0.0
		cl.Perf[i].DiskTotalWriteLatency = 0.0
		cl.Perf[i].DiskWrite = 0.0
		cl.Perf[i].DiskRead = 0.0
		cl.Perf[i].NetUsage = 0.0
		cl.Perf[i].NetReceived = 0.0
		cl.Perf[i].NetTransmitted = 0.0

		cpuWeightSum, memWeightSum := 0.0, 0.0
		hostWithPerf := 0
		queueReadSum, queueWriteSum := 0.0, 0.0
		maxQueueDepth := 0.0
		for _, hs := range cl.Hosts {
			if i < len(hs.Perf) {
				if cl.Perf[i].Start.Equal(time.Time{}) {
					cl.Perf[i].Start = hs.Perf[i].Start // проверить
				}
				// CPU и память усредняем по ёмкости хостов, а не по их
				// количеству: иначе кластер из хостов разной мощности
				// показывает недостоверную утилизацию.
				cpuWeight := float64(hs.NumCPUCores)
				if cpuWeight <= 0 {
					cpuWeight = 1
				}
				memWeight := hs.MemorySizeGB
				if memWeight <= 0 {
					memWeight = 1
				}
				cl.Perf[i].CPUUsage += hs.Perf[i].CPUUsage * cpuWeight
				cl.Perf[i].CPUUtilization += hs.Perf[i].CPUUtilization * cpuWeight
				cl.Perf[i].MemUsage += hs.Perf[i].MemUsage * memWeight
				cpuWeightSum += cpuWeight
				memWeightSum += memWeight
				cl.Perf[i].DiskUsage += hs.Perf[i].DiskUsage
				// Задержка кластера - средняя по хостам, а не сумма:
				// сумма задержек не является задержкой кластера.
				cl.Perf[i].DiskTotalReadLatency += hs.Perf[i].DiskTotalReadLatency
				cl.Perf[i].DiskTotalWriteLatency += hs.Perf[i].DiskTotalWriteLatency
				cl.Perf[i].DiskWrite += hs.Perf[i].DiskWrite
				cl.Perf[i].DiskRead += hs.Perf[i].DiskRead
				cl.Perf[i].NetUsage += hs.Perf[i].NetUsage
				cl.Perf[i].NetReceived += hs.Perf[i].NetReceived
				cl.Perf[i].NetTransmitted += hs.Perf[i].NetTransmitted
				cl.Perf[i].HostDiskReadIOPS += hs.Perf[i].DiskReadIOPS
				cl.Perf[i].HostDiskWriteIOPS += hs.Perf[i].DiskWriteIOPS
				queueReadSum += hs.Perf[i].DiskQueueReadLatencyMs
				queueWriteSum += hs.Perf[i].DiskQueueWriteLatencyMs
				cl.Perf[i].HostNetDroppedRx += hs.Perf[i].NetDroppedRx
				cl.Perf[i].HostNetDroppedTx += hs.Perf[i].NetDroppedTx
				cl.Perf[i].HostNetErrorsRx += hs.Perf[i].NetErrorsRx
				cl.Perf[i].HostNetErrorsTx += hs.Perf[i].NetErrorsTx
				if hs.Perf[i].DiskMaxQueueDepth > maxQueueDepth {
					maxQueueDepth = hs.Perf[i].DiskMaxQueueDepth
				}
				hostWithPerf++
			}
		}
		if cpuWeightSum > 0 {
			cl.Perf[i].CPUUsage /= cpuWeightSum
			cl.Perf[i].CPUUtilization /= cpuWeightSum
		}
		if memWeightSum > 0 {
			cl.Perf[i].MemUsage /= memWeightSum
		}
		if hostWithPerf > 0 {
			cl.Perf[i].DiskTotalReadLatency /= float64(hostWithPerf)
			cl.Perf[i].DiskTotalWriteLatency /= float64(hostWithPerf)
			cl.Perf[i].HostDiskQueueReadLatencyMs = queueReadSum / float64(hostWithPerf)
			cl.Perf[i].HostDiskQueueWriteLatencyMs = queueWriteSum / float64(hostWithPerf)
			cl.Perf[i].HostDiskMaxQueueDepth = maxQueueDepth
		}

		if cl.CPUUsageMaximum < cl.Perf[i].CPUUsage {
			cl.CPUUsageMaximum = cl.Perf[i].CPUUsage
			cl.CPUUsageMaximumTime = cl.Perf[i].Start
		}
		if cl.CPUUsageMinimum > cl.Perf[i].CPUUsage {
			cl.CPUUsageMinimum = cl.Perf[i].CPUUsage
			cl.CPUUsageMinimumTime = cl.Perf[i].Start
		}
		cl.CPUUsageAverage += cl.Perf[i].CPUUsage

		if cl.MemUsageMaximum < cl.Perf[i].MemUsage {
			cl.MemUsageMaximum = cl.Perf[i].MemUsage
			cl.MemUsageMaximumTime = cl.Perf[i].Start
		}
		if cl.MemUsageMinimum > cl.Perf[i].MemUsage {
			cl.MemUsageMinimum = cl.Perf[i].MemUsage
			cl.MemUsageMinimumTime = cl.Perf[i].Start
		}
		cl.MemUsageAverage += cl.Perf[i].MemUsage

		if cl.DiskUsageMaximum < cl.Perf[i].DiskUsage {
			cl.DiskUsageMaximum = cl.Perf[i].DiskUsage
			cl.DiskUsageMaximumTime = cl.Perf[i].Start
		}
		if cl.DiskUsageMinimum > cl.Perf[i].DiskUsage {
			cl.DiskUsageMinimum = cl.Perf[i].DiskUsage
			cl.DiskUsageMinimumTime = cl.Perf[i].Start
		}
		cl.DiskUsageAverage += cl.Perf[i].DiskUsage

		if cl.DiskWriteMaximum < cl.Perf[i].DiskWrite {
			cl.DiskWriteMaximum = cl.Perf[i].DiskWrite
			cl.DiskWriteMaximumTime = cl.Perf[i].Start
		}
		if cl.DiskWriteMinimum > cl.Perf[i].DiskWrite {
			cl.DiskWriteMinimum = cl.Perf[i].DiskWrite
			cl.DiskWriteMinimumTime = cl.Perf[i].Start
		}
		cl.DiskWriteAverage += cl.Perf[i].DiskWrite

		if cl.DiskReadMaximum < cl.Perf[i].DiskRead {
			cl.DiskReadMaximum = cl.Perf[i].DiskRead
			cl.DiskReadMaximumTime = cl.Perf[i].Start
		}

		if cl.DiskReadMinimum > cl.Perf[i].DiskRead {
			cl.DiskReadMinimum = cl.Perf[i].DiskRead
			cl.DiskReadMinimumTime = cl.Perf[i].Start
		}
		cl.DiskReadAverage += cl.Perf[i].DiskRead

		if cl.DiskTotalReadLatencyMaximum < cl.Perf[i].DiskTotalReadLatency {
			cl.DiskTotalReadLatencyMaximum = cl.Perf[i].DiskTotalReadLatency
			cl.DiskTotalReadLatencyMaximumTime = cl.Perf[i].Start
		}
		if cl.DiskTotalReadLatencyMinimum > cl.Perf[i].DiskTotalReadLatency {
			cl.DiskTotalReadLatencyMinimum = cl.Perf[i].DiskTotalReadLatency
			cl.DiskTotalReadLatencyMinimumTime = cl.Perf[i].Start
		}
		cl.DiskTotalReadLatencyAverage += cl.Perf[i].DiskTotalReadLatency

		if cl.DiskTotalWriteLatencyMaximum < cl.Perf[i].DiskTotalWriteLatency {
			cl.DiskTotalWriteLatencyMaximum = cl.Perf[i].DiskTotalWriteLatency
			cl.DiskTotalWriteLatencyMaximumTime = cl.Perf[i].Start
		}
		if cl.DiskTotalWriteLatencyMinimum > cl.Perf[i].DiskTotalWriteLatency {
			cl.DiskTotalWriteLatencyMinimum = cl.Perf[i].DiskTotalWriteLatency
			cl.DiskTotalWriteLatencyMinimumTime = cl.Perf[i].Start
		}
		cl.DiskTotalWriteLatencyAverage += cl.Perf[i].DiskTotalWriteLatency

		if cl.NetUsageMaximum < cl.Perf[i].NetUsage {
			cl.NetUsageMaximum = cl.Perf[i].NetUsage
			cl.NetUsageMaximumTime = cl.Perf[i].Start
		}
		if cl.NetUsageMinimum > cl.Perf[i].NetUsage {
			cl.NetUsageMinimum = cl.Perf[i].NetUsage
			cl.NetUsageMinimumTime = cl.Perf[i].Start
		}
		cl.NetUsageAverage += cl.Perf[i].NetUsage
	}
	// Overcommit считаем от актуального списка ВМ, а не от накопительных
	// счётчиков AllocatedCoreCount/AllocatedMemorySizeGb (они пополнялись
	// только при обнаружении новой ВМ и не уменьшались при удалении/изменении
	// конфигурации). Нужен fallback: в gRPC-копиях без cl.VM сохраняем
	// накопленные значения, но пересчитываем коэффициенты.
	if len(cl.VM) > 0 {
		allocCores, allocMem := 0, 0
		for _, vm := range cl.VM {
			if vm == nil || vm.Template {
				continue
			}
			cores := vm.NumCores
			if cores <= 0 {
				cores = vm.NumCPU
			}
			allocCores += int(cores)
			allocMem += int(vm.MemorySizeGB)
		}
		cl.AllocatedCoreCount = allocCores
		cl.AllocatedMemorySizeGb = allocMem
	}
	if cl.AllNumCPUCores > 0 {
		cl.CoreTransferRate = float64(cl.AllocatedCoreCount) / float64(cl.AllNumCPUCores)
	} else {
		cl.CoreTransferRate = 0
	}
	if cl.AllMemorySizeGB > 0 {
		cl.MemoryTransferRate = float64(cl.AllocatedMemorySizeGb) / cl.AllMemorySizeGB
	} else {
		cl.MemoryTransferRate = 0
	}
	cl.calcStoragePerf()

	// Дополнительные метрики уровня кластера из уже собираемых метрик ВМ:
	// CPU ready, balloon/swap и IOPS. Источник - VMPoint.Perf, отдельных
	// запросов к vCenter не требуется.
	fillClusterVMNewPerf(cl)
	switch {
	case maxCount > 0:
		cl.CPUUsageAverage /= float64(maxCount)
		cl.MemUsageAverage /= float64(maxCount)
		cl.DiskUsageAverage /= float64(maxCount)
		cl.DiskWriteAverage /= float64(maxCount)
		cl.DiskReadAverage /= float64(maxCount)
		cl.DiskTotalReadLatencyAverage /= float64(maxCount)
		cl.DiskTotalWriteLatencyAverage /= float64(maxCount)
		cl.NetUsageAverage /= float64(maxCount)
	default:
		cl.CPUUsageMaximum = 0.0
		cl.CPUUsageAverage = 0.0
		cl.CPUUsageMinimum = 0.0
		cl.MemUsageMaximum = 0.0
		cl.MemUsageAverage = 0.0
		cl.MemUsageMinimum = 0.0
		cl.DiskUsageMaximum = 0.0
		cl.DiskUsageAverage = 0.0
		cl.DiskUsageMinimum = 0.0
		cl.DiskTotalReadLatencyMaximum = 0.0
		cl.DiskTotalReadLatencyAverage = 0.0
		cl.DiskTotalReadLatencyMinimum = 0.0
		cl.DiskTotalWriteLatencyMaximum = 0.0
		cl.DiskTotalWriteLatencyAverage = 0.0
		cl.DiskTotalWriteLatencyMinimum = 0.0
		cl.DiskWriteMaximum = 0.0
		cl.DiskWriteAverage = 0.0
		cl.DiskWriteMinimum = 0.0
		cl.DiskReadMaximum = 0.0
		cl.DiskReadAverage = 0.0
		cl.DiskReadMinimum = 0.0
		cl.NetUsageMaximum = 0.0
		cl.NetUsageAverage = 0.0
		cl.NetUsageMinimum = 0.0
	}
	cl.PerfCount = (int64)(len(cl.Perf))
}

// calcStoragePerf суммирует производительность datastore'ов кластера.
// Один datastore учитывается один раз (по UID, иначе по имени), чтобы общие
// для нескольких хостов хранилища не задваивались. Задержка — средневзвешенная
// по IOPS; при отсутствии IOPS — простое среднее по datastore'ам с HasPerf.
func (cl *Cluster) calcStoragePerf() {
	cl.StorageReadIops, cl.StorageWriteIops = 0, 0
	cl.StorageReadMBps, cl.StorageWriteMBps = 0, 0
	cl.StorageReadLatencyMs, cl.StorageWriteLatencyMs = 0, 0
	if cl == nil || len(cl.Storage) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(cl.Storage))
	var readIops, writeIops, readMBps, writeMBps float64
	var readLatWeighted, writeLatWeighted float64
	var readLatSimple, writeLatSimple float64
	var readLatCount, writeLatCount int
	for _, ds := range cl.Storage {
		if ds == nil || !ds.HasPerf {
			continue
		}
		key := ds.UID
		if key == "" {
			key = ds.StorageName
		}
		if key != "" {
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
		}
		readIops += ds.ReadIops
		writeIops += ds.WriteIops
		readMBps += ds.ReadMBps
		writeMBps += ds.WriteMBps
		readLatSimple += ds.ReadLatencyMs
		writeLatSimple += ds.WriteLatencyMs
		readLatCount++
		writeLatCount++
		if ds.ReadIops > 0 {
			readLatWeighted += ds.ReadLatencyMs * ds.ReadIops
		}
		if ds.WriteIops > 0 {
			writeLatWeighted += ds.WriteLatencyMs * ds.WriteIops
		}
	}
	cl.StorageReadIops = readIops
	cl.StorageWriteIops = writeIops
	cl.StorageReadMBps = readMBps
	cl.StorageWriteMBps = writeMBps
	if readLatCount > 0 {
		if readIops > 0 {
			cl.StorageReadLatencyMs = readLatWeighted / readIops
		} else {
			cl.StorageReadLatencyMs = readLatSimple / float64(readLatCount)
		}
	}
	if writeLatCount > 0 {
		if writeIops > 0 {
			cl.StorageWriteLatencyMs = writeLatWeighted / writeIops
		} else {
			cl.StorageWriteLatencyMs = writeLatSimple / float64(writeLatCount)
		}
	}
}

// clusterVMNewPerfSample - агрегат дополнительных метрик ВМ на один
// временной срез. Ready хранится средним и максимумом по ВМ, balloon/swap и
// IOPS - суммами по ВМ (это ресурсные/нагрузочные величины кластера).
type clusterVMNewPerfSample struct {
	at            time.Time
	readySum      float64
	readyMax      float64
	balloonMB     float64
	swapMB        float64
	readIOPS      float64
	writeIOPS     float64
	costopSum     float64
	costopMax     float64
	compressedKB  float64
	latencySum    float64
	latencyMax    float64
	compRateSum   float64
	decompRateSum float64
	readOIO       float64
	writeOIO      float64
	vmSamples     int
}

// clusterVMNewPerfSeries собирает VMPoint.Perf всех ВМ кластера по времени.
// Временные метки host и VM-запросов могут слегка расходиться, поэтому
// сопоставление с срезами CLPerf идёт по ближайшему срезу (см. ниже).
func clusterVMNewPerfSeries(vms []*VMPoint) []*clusterVMNewPerfSample {
	if len(vms) == 0 {
		return nil
	}
	byTime := make(map[int64]*clusterVMNewPerfSample)
	for _, vm := range vms {
		if vm == nil {
			continue
		}
		for _, p := range vm.Perf {
			if p == nil || p.Start.IsZero() {
				continue
			}
			key := p.Start.Unix()
			s := byTime[key]
			if s == nil {
				s = &clusterVMNewPerfSample{at: p.Start}
				byTime[key] = s
			}
			s.readySum += p.CPUReadyMs
			if p.CPUReadyMs > s.readyMax {
				s.readyMax = p.CPUReadyMs
			}
			s.balloonMB += p.MemBalloonKB / 1024.0
			s.swapMB += p.MemSwapKB / 1024.0
			s.readIOPS += p.DiskReadIOPS
			s.writeIOPS += p.DiskWriteIOPS
			s.costopSum += p.CPUCostopMs
			if p.CPUCostopMs > s.costopMax {
				s.costopMax = p.CPUCostopMs
			}
			s.compressedKB += p.MemCompressedKB
			s.latencySum += p.CPULatencyPct
			if p.CPULatencyPct > s.latencyMax {
				s.latencyMax = p.CPULatencyPct
			}
			s.compRateSum += p.MemCompressionRateKBps
			s.decompRateSum += p.MemDecompressionRateKBps
			s.readOIO += p.DiskReadOIO
			s.writeOIO += p.DiskWriteOIO
			s.vmSamples++
		}
	}
	out := make([]*clusterVMNewPerfSample, 0, len(byTime))
	for _, s := range byTime {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].at.Before(out[j].at) })
	return out
}

// nearestClusterVMNewPerf находит ближайший по времени агрегат ВМ. Допуск
// 5 минут покрывает расхождение момента запроса host/VM perf; если данных нет,
// возвращает nil и поля остаются нулевыми.
func nearestClusterVMNewPerf(series []*clusterVMNewPerfSample, at time.Time) *clusterVMNewPerfSample {
	if len(series) == 0 {
		return nil
	}
	i := sort.Search(len(series), func(i int) bool { return !series[i].at.Before(at) })
	var best *clusterVMNewPerfSample
	bestDiff := 5 * time.Minute
	check := func(s *clusterVMNewPerfSample) {
		if s == nil {
			return
		}
		d := s.at.Sub(at)
		if d < 0 {
			d = -d
		}
		if d < bestDiff {
			bestDiff = d
			best = s
		}
	}
	if i < len(series) {
		check(series[i])
	}
	if i > 0 {
		check(series[i-1])
	}
	return best
}

// fillClusterVMNewPerf заполняет дополнительные поля CLPerf из VMPoint.Perf:
// CPU ready (среднее/максимум по ВМ), memory balloon/swap (сумма, МБ) и
// disk read/write IOPS (сумма). Если у ВМ ещё нет perf-точек, поля остаются
// нулевыми.
func fillClusterVMNewPerf(cl *Cluster) {
	if cl == nil {
		return
	}
	series := clusterVMNewPerfSeries(cl.VM)
	if len(series) == 0 {
		return
	}
	for _, p := range cl.Perf {
		if p == nil {
			continue
		}
		s := nearestClusterVMNewPerf(series, p.Start)
		if s == nil {
			continue
		}
		if s.vmSamples > 0 {
			p.CPUReadyMs = s.readySum / float64(s.vmSamples)
		}
		p.CPUReadyMaxMs = s.readyMax
		p.MemBalloonMB = s.balloonMB
		p.MemSwapMB = s.swapMB
		p.DiskReadIOPS = s.readIOPS
		p.DiskWriteIOPS = s.writeIOPS
		if s.vmSamples > 0 {
			p.CPUCostopMs = s.costopSum / float64(s.vmSamples)
		}
		p.CPUCostopMaxMs = s.costopMax
		p.MemCompressedMB = s.compressedKB / 1024.0
		if s.vmSamples > 0 {
			p.CPULatencyPct = s.latencySum / float64(s.vmSamples)
		}
		p.CPULatencyMaxPct = s.latencyMax
		p.MemCompressionRateKBps = s.compRateSum
		p.MemDecompressionRateKBps = s.decompRateSum
		p.DiskReadOIO = s.readOIO
		p.DiskWriteOIO = s.writeOIO
	}
}

// CheckAndCorrectHSPerf проверяет и корректирует аномальные (отрицательные, NaN
// или превышающие разумные пределы) значения в снимке метрик хоста perf.
