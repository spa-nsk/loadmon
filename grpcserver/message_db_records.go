package grpcserver

import (
	"loadmon/models"

	pb "loadmon/protocol"

	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
)

// ClusterRecordToMessage конвертирует models.ClusterRecord в gRPC-сообщение pb.ClusterRecord (все поля, включая метрики min/max/avg). При in == nil или out == nil ничего не делает.
func ClusterRecordToMessage(in *models.ClusterRecord, out *pb.ClusterRecord) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id                                                                                 //int64
	out.ClusterId = in.ClusterId                                                                   //int64
	out.Date = timestamppb.New(in.Date)                                                            //time.Time
	out.Vcenter = in.Vcenter                                                                       //string
	out.Datacenter = in.Datacenter                                                                 //string
	out.Name = in.Name                                                                             //string
	out.CpuMhzAvg = in.CpuMhzAvg                                                                   //int32
	out.AllNumCpuPkgs = int32(in.AllNumCpuPkgs)                                                    //int16
	out.AllNumCpuCores = int32(in.AllNumCpuCores)                                                  //int16
	out.AllNumCpuThreads = int32(in.AllNumCpuThreads)                                              //int16
	out.AllMemorySizeGB = in.AllMemorySizeGB                                                       //float64
	out.AllCapacityGb = in.AllCapacityGb                                                           //float64
	out.AllFreeSpaceGb = in.AllFreeSpaceGb                                                         //float64
	out.AllPercentUsed = in.AllPercentUsed                                                         //float64
	out.CpuUsageMaximum = in.Cpu_usage_maximum                                                     //float64
	out.CpuUsageMaximumTime = timestamppb.New(in.Cpu_usage_maximum_time)                           //time.Time
	out.CpuUsageAverage = in.Cpu_usage_average                                                     //float64
	out.CpuUsageMinimum = in.Cpu_usage_minimum                                                     //float64
	out.CpuUsageMinimumTime = timestamppb.New(in.Cpu_usage_minimum_time)                           ////time.Time
	out.MemUsageMaximum = in.Mem_usage_maximum                                                     //float64
	out.MemUsageMaximumTime = timestamppb.New(in.Mem_usage_maximum_time)                           ////time.Time
	out.MemUsageAverage = in.Mem_usage_average                                                     //float64
	out.MemUsageMinimum = in.Mem_usage_minimum                                                     //float64
	out.MemUsageMinimumTime = timestamppb.New(in.Mem_usage_minimum_time)                           ////time.Time
	out.DiskUsageMaximum = in.Disk_usage_maximum                                                   //float64
	out.DiskUsageMaximumTime = timestamppb.New(in.Disk_usage_maximum_time)                         ////time.Time
	out.DiskUsageAverage = in.Disk_usage_average                                                   //float64
	out.DiskUsageMinimum = in.Disk_usage_minimum                                                   //float64
	out.DiskUsageMinimumTime = timestamppb.New(in.Disk_usage_minimum_time)                         ////time.Time
	out.DiskTotalReadLatencyMaximum = in.Disk_totalReadLatency_maximum                             //float64
	out.DiskTotalReadLatencyMaximumTime = timestamppb.New(in.Disk_totalReadLatency_maximum_time)   ////time.Time
	out.DiskTotalReadLatencyAverage = in.Disk_totalReadLatency_average                             //float64
	out.DiskTotalReadLatencyMinimum = in.Disk_totalReadLatency_minimum                             //float64
	out.DiskTotalReadLatencyMinimumTime = timestamppb.New(in.Disk_totalReadLatency_minimum_time)   ////time.Time
	out.DiskTotalWriteLatencyMaximum = in.Disk_totalWriteLatency_maximum                           //float64
	out.DiskTotalWriteLatencyMaximumTime = timestamppb.New(in.Disk_totalWriteLatency_maximum_time) ////time.Time
	out.DiskTotalWriteLatencyAverage = in.Disk_totalWriteLatency_average                           //float64
	out.DiskTotalWriteLatencyMinimum = in.Disk_totalWriteLatency_minimum                           //float64
	out.DiskTotalWriteLatencyMinimumTime = timestamppb.New(in.Disk_totalWriteLatency_minimum_time) ////time.Time
	out.DiskWriteMaximum = in.Disk_write_maximum                                                   //float64
	out.DiskWriteMaximumTime = timestamppb.New(in.Disk_write_maximum_time)                         ////time.Time
	out.DiskWriteAverage = in.Disk_write_average                                                   //float64
	out.DiskWriteMinimum = in.Disk_write_minimum                                                   //float64
	out.DiskWriteMinimumTime = timestamppb.New(in.Disk_write_minimum_time)                         ////time.Time
	out.DiskReadMaximum = in.Disk_read_maximum                                                     //float64
	out.DiskReadMaximumTime = timestamppb.New(in.Disk_read_maximum_time)                           ////time.Time
	out.DiskReadAverage = in.Disk_read_average                                                     //float64
	out.DiskReadMinimum = in.Disk_read_minimum                                                     //float64
	out.DiskReadMinimumTime = timestamppb.New(in.Disk_read_minimum_time)                           ////time.Time
	out.NetUsageMaximum = in.Net_usage_maximum                                                     //float64
	out.NetUsageMaximumTime = timestamppb.New(in.Net_usage_maximum_time)                           ////time.Time
	out.NetUsageAverage = in.Net_usage_average                                                     //float64
	out.NetUsageMinimum = in.Net_usage_minimum                                                     //float64
	out.NetUsageMinimumTime = timestamppb.New(in.Net_usage_minimum_time)                           ////time.Time
	out.CpuBilling = in.CpuBilling                                                                 //float64
	out.DiskBilling = in.DiskBilling                                                               //float64
	out.MemBilling = in.MemBilling                                                                 //float64
	out.NetBilling = in.NetBilling                                                                 //float64
	out.HostCount = in.HostCount                                                                   //int64
	out.VMCount = in.VMCount                                                                       //int64
	out.StorageCount = in.StorageCount                                                             //int64
	out.CpuUtilizationMinimum = in.Cpu_utilization_minimum
	out.CpuUtilizationAverage = in.Cpu_utilization_average
	out.CpuUtilizationMaximum = in.Cpu_utilization_maximum
	out.CpuReadyMinimum = in.Cpu_ready_minimum
	out.CpuReadyAverage = in.Cpu_ready_average
	out.CpuReadyMaximum = in.Cpu_ready_maximum
	out.MemBalloonMinimumMb = in.Mem_balloon_minimum_mb
	out.MemBalloonAverageMb = in.Mem_balloon_average_mb
	out.MemBalloonMaximumMb = in.Mem_balloon_maximum_mb
	out.MemSwapMinimumMb = in.Mem_swap_minimum_mb
	out.MemSwapAverageMb = in.Mem_swap_average_mb
	out.MemSwapMaximumMb = in.Mem_swap_maximum_mb
	out.DiskReadIopsMinimum = in.Disk_read_iops_minimum
	out.DiskReadIopsAverage = in.Disk_read_iops_average
	out.DiskReadIopsMaximum = in.Disk_read_iops_maximum
	out.DiskWriteIopsMinimum = in.Disk_write_iops_minimum
	out.DiskWriteIopsAverage = in.Disk_write_iops_average
	out.DiskWriteIopsMaximum = in.Disk_write_iops_maximum
	out.NetReceivedMinimum = in.Net_received_minimum
	out.NetReceivedAverage = in.Net_received_average
	out.NetReceivedMaximum = in.Net_received_maximum
	out.NetTransmittedMinimum = in.Net_transmitted_minimum
	out.NetTransmittedAverage = in.Net_transmitted_average
	out.NetTransmittedMaximum = in.Net_transmitted_maximum
	out.TotalCpuMhz = in.TotalCpuMhz
	out.EffectiveCpuMhz = in.EffectiveCpuMhz
	out.TotalMemoryMB = in.TotalMemoryMB
	out.EffectiveMemoryMB = in.EffectiveMemoryMB
	out.CpuDemandMhz = in.CpuDemandMhz
	out.MemDemandMB = in.MemDemandMB
	out.CpuReservationMhz = in.CpuReservationMhz
	out.MemReservationMB = in.MemReservationMB
	out.CpuEntitledMhz = in.CpuEntitledMhz
	out.MemEntitledMB = in.MemEntitledMB
	out.EffectiveHostCount = in.EffectiveHostCount
	out.PoweredOffVmCount = in.PoweredOffVmCount
	out.DrsScore = in.DrsScore
	out.CurrentBalance = in.CurrentBalance
	out.TargetBalance = in.TargetBalance
	out.NumVmotions = in.NumVmotions
	out.CurrentFailoverLevel = in.CurrentFailoverLevel
	out.ClusterMaintenanceModeStatus = in.ClusterMaintenanceModeStatus
	out.OverallStatus = in.OverallStatus
	out.AllocatedCoreCount = int32(in.AllocatedCoreCount)
	out.AllocatedMemorySizeGb = int32(in.AllocatedMemorySizeGb)
	out.CoreTransferRate = in.CoreTransferRate
	out.MemoryTransferRate = in.MemoryTransferRate
	out.StorageReadIops = in.StorageReadIops
	out.StorageWriteIops = in.StorageWriteIops
	out.StorageReadMBps = in.StorageReadMBps
	out.StorageWriteMBps = in.StorageWriteMBps
	out.StorageReadLatencyMs = in.StorageReadLatencyMs
	out.StorageWriteLatencyMs = in.StorageWriteLatencyMs
	out.CpuCostopMinimum = in.Cpu_costop_minimum
	out.CpuCostopAverage = in.Cpu_costop_average
	out.CpuCostopMaximum = in.Cpu_costop_maximum
	out.MemCompressedMinimumMb = in.Mem_compressed_minimum_mb
	out.MemCompressedAverageMb = in.Mem_compressed_average_mb
	out.MemCompressedMaximumMb = in.Mem_compressed_maximum_mb
	out.HostDiskReadIopsMinimum = in.Host_disk_read_iops_minimum
	out.HostDiskReadIopsAverage = in.Host_disk_read_iops_average
	out.HostDiskReadIopsMaximum = in.Host_disk_read_iops_maximum
	out.HostDiskWriteIopsMinimum = in.Host_disk_write_iops_minimum
	out.HostDiskWriteIopsAverage = in.Host_disk_write_iops_average
	out.HostDiskWriteIopsMaximum = in.Host_disk_write_iops_maximum
	out.HostDiskQueueReadLatencyMsMinimum = in.Host_disk_queue_read_latency_ms_minimum
	out.HostDiskQueueReadLatencyMsAverage = in.Host_disk_queue_read_latency_ms_average
	out.HostDiskQueueReadLatencyMsMaximum = in.Host_disk_queue_read_latency_ms_maximum
	out.HostDiskQueueWriteLatencyMsMinimum = in.Host_disk_queue_write_latency_ms_minimum
	out.HostDiskQueueWriteLatencyMsAverage = in.Host_disk_queue_write_latency_ms_average
	out.HostDiskQueueWriteLatencyMsMaximum = in.Host_disk_queue_write_latency_ms_maximum
	out.HostNetDroppedRxMinimum = in.Host_net_dropped_rx_minimum
	out.HostNetDroppedRxAverage = in.Host_net_dropped_rx_average
	out.HostNetDroppedRxMaximum = in.Host_net_dropped_rx_maximum
	out.HostNetDroppedTxMinimum = in.Host_net_dropped_tx_minimum
	out.HostNetDroppedTxAverage = in.Host_net_dropped_tx_average
	out.HostNetDroppedTxMaximum = in.Host_net_dropped_tx_maximum
	out.HostNetErrorsRxMinimum = in.Host_net_errors_rx_minimum
	out.HostNetErrorsRxAverage = in.Host_net_errors_rx_average
	out.HostNetErrorsRxMaximum = in.Host_net_errors_rx_maximum
	out.HostNetErrorsTxMinimum = in.Host_net_errors_tx_minimum
	out.HostNetErrorsTxAverage = in.Host_net_errors_tx_average
	out.HostNetErrorsTxMaximum = in.Host_net_errors_tx_maximum
	out.HostDiskMaxQueueDepthMinimum = in.Host_disk_max_queue_depth_minimum
	out.HostDiskMaxQueueDepthAverage = in.Host_disk_max_queue_depth_average
	out.HostDiskMaxQueueDepthMaximum = in.Host_disk_max_queue_depth_maximum
	out.CpuLatencyMinimum = in.Cpu_latency_minimum
	out.CpuLatencyAverage = in.Cpu_latency_average
	out.CpuLatencyMaximum = in.Cpu_latency_maximum
	out.MemCompressionRateMinimumKbps = in.Mem_compression_rate_minimum_kbps
	out.MemCompressionRateAverageKbps = in.Mem_compression_rate_average_kbps
	out.MemCompressionRateMaximumKbps = in.Mem_compression_rate_maximum_kbps
	out.MemDecompressionRateMinimumKbps = in.Mem_decompression_rate_minimum_kbps
	out.MemDecompressionRateAverageKbps = in.Mem_decompression_rate_average_kbps
	out.MemDecompressionRateMaximumKbps = in.Mem_decompression_rate_maximum_kbps
	out.DiskReadOioMinimum = in.Disk_read_oio_minimum
	out.DiskReadOioAverage = in.Disk_read_oio_average
	out.DiskReadOioMaximum = in.Disk_read_oio_maximum
	out.DiskWriteOioMinimum = in.Disk_write_oio_minimum
	out.DiskWriteOioAverage = in.Disk_write_oio_average
	out.DiskWriteOioMaximum = in.Disk_write_oio_maximum
}

// MessageToClusterRecord конвертирует gRPC-сообщение pb.ClusterRecord в доменную модель models.ClusterRecord. При in == nil или out == nil ничего не делает.
func MessageToClusterRecord(in *pb.ClusterRecord, out *models.ClusterRecord) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id                                                                         //int64
	out.ClusterId = in.ClusterId                                                           //int64
	out.Date = in.Date.AsTime()                                                            //time.Time
	out.Vcenter = in.Vcenter                                                               //string
	out.Datacenter = in.Datacenter                                                         //string
	out.Name = in.Name                                                                     //string
	out.CpuMhzAvg = in.CpuMhzAvg                                                           //int32
	out.AllNumCpuPkgs = int16(in.AllNumCpuPkgs)                                            //int16
	out.AllNumCpuCores = int16(in.AllNumCpuCores)                                          //int16
	out.AllNumCpuThreads = int16(in.AllNumCpuThreads)                                      //int16
	out.AllMemorySizeGB = in.AllMemorySizeGB                                               //float64
	out.AllCapacityGb = in.AllCapacityGb                                                   //float64
	out.AllFreeSpaceGb = in.AllFreeSpaceGb                                                 //float64
	out.AllPercentUsed = in.AllPercentUsed                                                 //float64
	out.Cpu_usage_maximum = in.CpuUsageMaximum                                             //float64
	out.Cpu_usage_maximum_time = in.CpuUsageMaximumTime.AsTime()                           //time.Time
	out.Cpu_usage_average = in.CpuUsageAverage                                             //float64
	out.Cpu_usage_minimum = in.CpuUsageMinimum                                             //float64
	out.Cpu_usage_minimum_time = in.CpuUsageMinimumTime.AsTime()                           //time.Time
	out.Mem_usage_maximum = in.MemUsageMaximum                                             //float64
	out.Mem_usage_maximum_time = in.MemUsageMaximumTime.AsTime()                           //time.Time
	out.Mem_usage_average = in.MemUsageAverage                                             //float64
	out.Mem_usage_minimum = in.MemUsageMinimum                                             //float64
	out.Mem_usage_minimum_time = in.MemUsageMinimumTime.AsTime()                           //time.Time
	out.Disk_usage_maximum = in.DiskUsageMaximum                                           //float64
	out.Disk_usage_maximum_time = in.DiskUsageMaximumTime.AsTime()                         //time.Time
	out.Disk_usage_average = in.DiskUsageAverage                                           //float64
	out.Disk_usage_minimum = in.DiskUsageMinimum                                           //float64
	out.Disk_usage_minimum_time = in.DiskUsageMinimumTime.AsTime()                         //time.Time
	out.Disk_totalReadLatency_maximum = in.DiskTotalReadLatencyMaximum                     //float64
	out.Disk_totalReadLatency_maximum_time = in.DiskTotalReadLatencyMaximumTime.AsTime()   //time.Time
	out.Disk_totalReadLatency_average = in.DiskTotalReadLatencyAverage                     //float64
	out.Disk_totalReadLatency_minimum = in.DiskTotalReadLatencyMinimum                     //float64
	out.Disk_totalReadLatency_minimum_time = in.DiskTotalReadLatencyMinimumTime.AsTime()   //time.Time
	out.Disk_totalWriteLatency_maximum = in.DiskTotalWriteLatencyMaximum                   //float64
	out.Disk_totalWriteLatency_maximum_time = in.DiskTotalWriteLatencyMaximumTime.AsTime() //time.Time
	out.Disk_totalWriteLatency_average = in.DiskTotalWriteLatencyAverage                   //float64
	out.Disk_totalWriteLatency_minimum = in.DiskTotalWriteLatencyMinimum                   //float64
	out.Disk_totalWriteLatency_minimum_time = in.DiskTotalWriteLatencyMinimumTime.AsTime() //time.Time
	out.Disk_write_maximum = in.DiskWriteMaximum                                           //float64
	out.Disk_write_maximum_time = in.DiskWriteMaximumTime.AsTime()                         //time.Time
	out.Disk_write_average = in.DiskWriteAverage                                           //float64
	out.Disk_write_minimum = in.DiskWriteMinimum                                           //float64
	out.Disk_write_minimum_time = in.DiskWriteMinimumTime.AsTime()                         //time.Time
	out.Disk_read_maximum = in.DiskReadMaximum                                             //float64
	out.Disk_read_maximum_time = in.DiskReadMaximumTime.AsTime()                           //time.Time
	out.Disk_read_average = in.DiskReadAverage                                             //float64
	out.Disk_read_minimum = in.DiskReadMinimum                                             //float64
	out.Disk_read_minimum_time = in.DiskReadMinimumTime.AsTime()                           //time.Time
	out.Net_usage_maximum = in.NetUsageMaximum                                             //float64
	out.Net_usage_maximum_time = in.NetUsageMaximumTime.AsTime()                           //time.Time
	out.Net_usage_average = in.NetUsageAverage                                             //float64
	out.Net_usage_minimum = in.NetUsageMinimum                                             //float64
	out.Net_usage_minimum_time = in.NetUsageMinimumTime.AsTime()                           //time.Time
	out.CpuBilling = in.CpuBilling                                                         //float64
	out.DiskBilling = in.DiskBilling                                                       //float64
	out.MemBilling = in.MemBilling                                                         //float64
	out.NetBilling = in.NetBilling                                                         //float64
	out.HostCount = in.HostCount                                                           //int64
	out.VMCount = in.VMCount                                                               //int64
	out.StorageCount = in.StorageCount                                                     //int64
	out.Cpu_utilization_minimum = in.CpuUtilizationMinimum
	out.Cpu_utilization_average = in.CpuUtilizationAverage
	out.Cpu_utilization_maximum = in.CpuUtilizationMaximum
	out.Cpu_ready_minimum = in.CpuReadyMinimum
	out.Cpu_ready_average = in.CpuReadyAverage
	out.Cpu_ready_maximum = in.CpuReadyMaximum
	out.Mem_balloon_minimum_mb = in.MemBalloonMinimumMb
	out.Mem_balloon_average_mb = in.MemBalloonAverageMb
	out.Mem_balloon_maximum_mb = in.MemBalloonMaximumMb
	out.Mem_swap_minimum_mb = in.MemSwapMinimumMb
	out.Mem_swap_average_mb = in.MemSwapAverageMb
	out.Mem_swap_maximum_mb = in.MemSwapMaximumMb
	out.Disk_read_iops_minimum = in.DiskReadIopsMinimum
	out.Disk_read_iops_average = in.DiskReadIopsAverage
	out.Disk_read_iops_maximum = in.DiskReadIopsMaximum
	out.Disk_write_iops_minimum = in.DiskWriteIopsMinimum
	out.Disk_write_iops_average = in.DiskWriteIopsAverage
	out.Disk_write_iops_maximum = in.DiskWriteIopsMaximum
	out.Net_received_minimum = in.NetReceivedMinimum
	out.Net_received_average = in.NetReceivedAverage
	out.Net_received_maximum = in.NetReceivedMaximum
	out.Net_transmitted_minimum = in.NetTransmittedMinimum
	out.Net_transmitted_average = in.NetTransmittedAverage
	out.Net_transmitted_maximum = in.NetTransmittedMaximum
	out.TotalCpuMhz = in.TotalCpuMhz
	out.EffectiveCpuMhz = in.EffectiveCpuMhz
	out.TotalMemoryMB = in.TotalMemoryMB
	out.EffectiveMemoryMB = in.EffectiveMemoryMB
	out.CpuDemandMhz = in.CpuDemandMhz
	out.MemDemandMB = in.MemDemandMB
	out.CpuReservationMhz = in.CpuReservationMhz
	out.MemReservationMB = in.MemReservationMB
	out.CpuEntitledMhz = in.CpuEntitledMhz
	out.MemEntitledMB = in.MemEntitledMB
	out.EffectiveHostCount = in.EffectiveHostCount
	out.PoweredOffVmCount = in.PoweredOffVmCount
	out.DrsScore = in.DrsScore
	out.CurrentBalance = in.CurrentBalance
	out.TargetBalance = in.TargetBalance
	out.NumVmotions = in.NumVmotions
	out.CurrentFailoverLevel = in.CurrentFailoverLevel
	out.ClusterMaintenanceModeStatus = in.ClusterMaintenanceModeStatus
	out.OverallStatus = in.OverallStatus
	out.AllocatedCoreCount = int(in.AllocatedCoreCount)
	out.AllocatedMemorySizeGb = int(in.AllocatedMemorySizeGb)
	out.CoreTransferRate = in.CoreTransferRate
	out.MemoryTransferRate = in.MemoryTransferRate
	out.StorageReadIops = in.StorageReadIops
	out.StorageWriteIops = in.StorageWriteIops
	out.StorageReadMBps = in.StorageReadMBps
	out.StorageWriteMBps = in.StorageWriteMBps
	out.StorageReadLatencyMs = in.StorageReadLatencyMs
	out.StorageWriteLatencyMs = in.StorageWriteLatencyMs
	out.Cpu_costop_minimum = in.CpuCostopMinimum
	out.Cpu_costop_average = in.CpuCostopAverage
	out.Cpu_costop_maximum = in.CpuCostopMaximum
	out.Mem_compressed_minimum_mb = in.MemCompressedMinimumMb
	out.Mem_compressed_average_mb = in.MemCompressedAverageMb
	out.Mem_compressed_maximum_mb = in.MemCompressedMaximumMb
	out.Host_disk_read_iops_minimum = in.HostDiskReadIopsMinimum
	out.Host_disk_read_iops_average = in.HostDiskReadIopsAverage
	out.Host_disk_read_iops_maximum = in.HostDiskReadIopsMaximum
	out.Host_disk_write_iops_minimum = in.HostDiskWriteIopsMinimum
	out.Host_disk_write_iops_average = in.HostDiskWriteIopsAverage
	out.Host_disk_write_iops_maximum = in.HostDiskWriteIopsMaximum
	out.Host_disk_queue_read_latency_ms_minimum = in.HostDiskQueueReadLatencyMsMinimum
	out.Host_disk_queue_read_latency_ms_average = in.HostDiskQueueReadLatencyMsAverage
	out.Host_disk_queue_read_latency_ms_maximum = in.HostDiskQueueReadLatencyMsMaximum
	out.Host_disk_queue_write_latency_ms_minimum = in.HostDiskQueueWriteLatencyMsMinimum
	out.Host_disk_queue_write_latency_ms_average = in.HostDiskQueueWriteLatencyMsAverage
	out.Host_disk_queue_write_latency_ms_maximum = in.HostDiskQueueWriteLatencyMsMaximum
	out.Host_net_dropped_rx_minimum = in.HostNetDroppedRxMinimum
	out.Host_net_dropped_rx_average = in.HostNetDroppedRxAverage
	out.Host_net_dropped_rx_maximum = in.HostNetDroppedRxMaximum
	out.Host_net_dropped_tx_minimum = in.HostNetDroppedTxMinimum
	out.Host_net_dropped_tx_average = in.HostNetDroppedTxAverage
	out.Host_net_dropped_tx_maximum = in.HostNetDroppedTxMaximum
	out.Host_net_errors_rx_minimum = in.HostNetErrorsRxMinimum
	out.Host_net_errors_rx_average = in.HostNetErrorsRxAverage
	out.Host_net_errors_rx_maximum = in.HostNetErrorsRxMaximum
	out.Host_net_errors_tx_minimum = in.HostNetErrorsTxMinimum
	out.Host_net_errors_tx_average = in.HostNetErrorsTxAverage
	out.Host_net_errors_tx_maximum = in.HostNetErrorsTxMaximum
	out.Host_disk_max_queue_depth_minimum = in.HostDiskMaxQueueDepthMinimum
	out.Host_disk_max_queue_depth_average = in.HostDiskMaxQueueDepthAverage
	out.Host_disk_max_queue_depth_maximum = in.HostDiskMaxQueueDepthMaximum
	out.Cpu_latency_minimum = in.CpuLatencyMinimum
	out.Cpu_latency_average = in.CpuLatencyAverage
	out.Cpu_latency_maximum = in.CpuLatencyMaximum
	out.Mem_compression_rate_minimum_kbps = in.MemCompressionRateMinimumKbps
	out.Mem_compression_rate_average_kbps = in.MemCompressionRateAverageKbps
	out.Mem_compression_rate_maximum_kbps = in.MemCompressionRateMaximumKbps
	out.Mem_decompression_rate_minimum_kbps = in.MemDecompressionRateMinimumKbps
	out.Mem_decompression_rate_average_kbps = in.MemDecompressionRateAverageKbps
	out.Mem_decompression_rate_maximum_kbps = in.MemDecompressionRateMaximumKbps
	out.Disk_read_oio_minimum = in.DiskReadOioMinimum
	out.Disk_read_oio_average = in.DiskReadOioAverage
	out.Disk_read_oio_maximum = in.DiskReadOioMaximum
	out.Disk_write_oio_minimum = in.DiskWriteOioMinimum
	out.Disk_write_oio_average = in.DiskWriteOioAverage
	out.Disk_write_oio_maximum = in.DiskWriteOioMaximum
}

// HostRecordToMessage конвертирует доменную модель models.HostRecord в gRPC-сообщение pb.HostRecord. При in == nil или out == nil ничего не делает.
func HostRecordToMessage(in *models.HostRecord, out *pb.HostRecord) {
	if in == nil || out == nil {
		return
	}

	out.Id = in.Id                                                                                 //int64
	out.ServerId = in.ServerId                                                                     //int64
	out.ClusterId = in.ClusterId                                                                   //int64
	out.Date = timestamppb.New(in.Date)                                                            //time.Time
	out.Vcenter = in.Vcenter                                                                       //string
	out.Datacenter = in.Datacenter                                                                 //string
	out.Cluster = in.Cluster                                                                       //string
	out.Name = in.Name                                                                             //string
	out.Vendor = in.Vendor                                                                         //string
	out.Model = in.Model                                                                           //string
	out.CpuModel = in.CpuModel                                                                     //string
	out.CpuMhz = in.CpuMhz                                                                         //int32
	out.NumCpuPkgs = int32(in.NumCpuPkgs)                                                          //int16
	out.NumCpuCores = int32(in.NumCpuCores)                                                        //int16
	out.NumCpuThreads = int32(in.NumCpuThreads)                                                    //int16
	out.NumNics = in.NumNics                                                                       //int32
	out.NumHBAs = in.NumHBAs                                                                       //int32
	out.MemorySizeGB = in.MemorySizeGB                                                             //float64
	out.HostMaxVirtualDiskCapacity = in.HostMaxVirtualDiskCapacity                                 //float64
	out.CpuUsageMaximum = in.Cpu_usage_maximum                                                     //float64
	out.CpuUsageMaximumTime = timestamppb.New(in.Cpu_usage_maximum_time)                           //time.Time
	out.CpuUsageAverage = in.Cpu_usage_average                                                     //float64
	out.CpuUsageMinimum = in.Cpu_usage_minimum                                                     //float64
	out.CpuUsageMinimumTime = timestamppb.New(in.Cpu_usage_minimum_time)                           //time.Time
	out.MemUsageMaximum = in.Mem_usage_maximum                                                     //float64
	out.MemUsageMaximumTime = timestamppb.New(in.Mem_usage_maximum_time)                           //time.Time
	out.MemUsageAverage = in.Mem_usage_average                                                     //float64
	out.MemUsageMinimum = in.Mem_usage_minimum                                                     //float64
	out.MemUsageMinimumTime = timestamppb.New(in.Mem_usage_minimum_time)                           //time.Time
	out.DiskUsageMaximum = in.Disk_usage_maximum                                                   //float64
	out.DiskUsageMaximumTime = timestamppb.New(in.Disk_usage_maximum_time)                         //time.Time
	out.DiskUsageAverage = in.Disk_usage_average                                                   //float64
	out.DiskUsageMinimum = in.Disk_usage_minimum                                                   //float64
	out.DiskUsageMinimumTime = timestamppb.New(in.Disk_usage_minimum_time)                         //time.Time
	out.DiskTotalReadLatencyMaximum = in.Disk_totalReadLatency_maximum                             //float64
	out.DiskTotalReadLatencyMaximumTime = timestamppb.New(in.Disk_totalReadLatency_maximum_time)   //time.Time
	out.DiskTotalReadLatencyAverage = in.Disk_totalReadLatency_average                             //float64
	out.DiskTotalReadLatencyMinimum = in.Disk_totalReadLatency_minimum                             //float64
	out.DiskTotalReadLatencyMinimumTime = timestamppb.New(in.Disk_totalReadLatency_minimum_time)   //time.Time
	out.DiskTotalWriteLatencyMaximum = in.Disk_totalWriteLatency_maximum                           //float64
	out.DiskTotalWriteLatencyMaximumTime = timestamppb.New(in.Disk_totalWriteLatency_maximum_time) //time.Time
	out.DiskTotalWriteLatencyAverage = in.Disk_totalWriteLatency_average                           //float64
	out.DiskTotalWriteLatencyMinimum = in.Disk_totalWriteLatency_minimum                           //float64
	out.DiskTotalWriteLatencyMinimumTime = timestamppb.New(in.Disk_totalWriteLatency_minimum_time) //time.Time
	out.DiskWriteMaximum = in.Disk_write_maximum                                                   //float64
	out.DiskWriteMaximumTime = timestamppb.New(in.Disk_write_maximum_time)                         //time.Time
	out.DiskWriteAverage = in.Disk_write_average                                                   //float64
	out.DiskWriteMinimum = in.Disk_write_minimum                                                   //float64
	out.DiskWriteMinimumTime = timestamppb.New(in.Disk_write_minimum_time)                         //time.Time
	out.DiskReadMaximum = in.Disk_read_maximum                                                     //float64
	out.DiskReadMaximumTime = timestamppb.New(in.Disk_read_maximum_time)                           //time.Time
	out.DiskReadAverage = in.Disk_read_average                                                     //float64
	out.DiskReadMinimum = in.Disk_read_minimum                                                     //float64
	out.DiskReadMinimumTime = timestamppb.New(in.Disk_read_minimum_time)                           //time.Time
	out.NetUsageMaximum = in.Net_usage_maximum                                                     //float64
	out.NetUsageMaximumTime = timestamppb.New(in.Net_usage_maximum_time)                           //time.Time
	out.NetUsageAverage = in.Net_usage_average                                                     //float64
	out.NetUsageMinimum = in.Net_usage_minimum                                                     //float64
	out.NetUsageMinimumTime = timestamppb.New(in.Net_usage_minimum_time)                           //time.Time
	out.CpuBilling = in.CpuBilling                                                                 //float64
	out.MemBilling = in.MemBilling                                                                 //float64
	out.DiskBilling = in.DiskBilling                                                               //float64
	out.NetBilling = in.NetBilling                                                                 //float64
	out.IpAddress = in.IpAddress
	out.DiskReadIopsAverage = in.Disk_read_iops_average
	out.DiskReadIopsMaximum = in.Disk_read_iops_maximum
	out.DiskWriteIopsAverage = in.Disk_write_iops_average
	out.DiskWriteIopsMaximum = in.Disk_write_iops_maximum
	out.DiskQueueReadLatencyMsAverage = in.Disk_queue_read_latency_ms_average
	out.DiskQueueReadLatencyMsMaximum = in.Disk_queue_read_latency_ms_maximum
	out.DiskQueueWriteLatencyMsAverage = in.Disk_queue_write_latency_ms_average
	out.DiskQueueWriteLatencyMsMaximum = in.Disk_queue_write_latency_ms_maximum
	out.NetDroppedRxAverage = in.Net_dropped_rx_average
	out.NetDroppedRxMaximum = in.Net_dropped_rx_maximum
	out.NetDroppedTxAverage = in.Net_dropped_tx_average
	out.NetDroppedTxMaximum = in.Net_dropped_tx_maximum
	out.NetErrorsRxAverage = in.Net_errors_rx_average
	out.NetErrorsRxMaximum = in.Net_errors_rx_maximum
	out.NetErrorsTxAverage = in.Net_errors_tx_average
	out.NetErrorsTxMaximum = in.Net_errors_tx_maximum
	out.DiskMaxQueueDepthAverage = in.Disk_max_queue_depth_average
	out.DiskMaxQueueDepthMaximum = in.Disk_max_queue_depth_maximum
}

// MessageToHostRecord конвертирует gRPC-сообщение pb.HostRecord в доменную модель models.HostRecord. При in == nil или out == nil ничего не делает.
func MessageToHostRecord(in *pb.HostRecord, out *models.HostRecord) {
	if in == nil || out == nil {
		return
	}

	out.Id = in.Id                 //int64
	out.ServerId = in.ServerId     //int64
	out.ClusterId = in.ClusterId   //int64
	out.Date = in.Date.AsTime()    //time.Time
	out.Vcenter = in.Vcenter       //string
	out.Datacenter = in.Datacenter //string
	out.Cluster = in.Cluster       //string
	out.Name = in.Name             //string
	out.Vendor = in.Vendor         //string
	out.Model = in.Model
	out.CpuModel = in.CpuModel                                                             //string
	out.CpuMhz = in.CpuMhz                                                                 //int32
	out.NumCpuPkgs = int16(in.NumCpuPkgs)                                                  //int16
	out.NumCpuCores = int16(in.NumCpuCores)                                                //int16
	out.NumCpuThreads = int16(in.NumCpuThreads)                                            //int16
	out.NumNics = in.NumNics                                                               //int32
	out.NumHBAs = in.NumHBAs                                                               //int32
	out.MemorySizeGB = in.MemorySizeGB                                                     //float64
	out.HostMaxVirtualDiskCapacity = in.HostMaxVirtualDiskCapacity                         //float64
	out.Cpu_usage_maximum = in.CpuUsageMaximum                                             //float64
	out.Cpu_usage_maximum_time = in.CpuUsageMaximumTime.AsTime()                           //time.Time
	out.Cpu_usage_average = in.CpuUsageAverage                                             //float64
	out.Cpu_usage_minimum = in.CpuUsageMinimum                                             //float64
	out.Cpu_usage_minimum_time = in.CpuUsageMinimumTime.AsTime()                           //time.Time
	out.Mem_usage_maximum = in.MemUsageMaximum                                             //float64
	out.Mem_usage_maximum_time = in.MemUsageMaximumTime.AsTime()                           //time.Time
	out.Mem_usage_average = in.MemUsageAverage                                             //float64
	out.Mem_usage_minimum = in.MemUsageMinimum                                             //float64
	out.Mem_usage_minimum_time = in.MemUsageMinimumTime.AsTime()                           //time.Time
	out.Disk_usage_maximum = in.DiskUsageMaximum                                           //float64
	out.Disk_usage_maximum_time = in.DiskUsageMaximumTime.AsTime()                         //time.Time
	out.Disk_usage_average = in.DiskUsageAverage                                           //float64
	out.Disk_usage_minimum = in.DiskUsageMinimum                                           //float64
	out.Disk_usage_minimum_time = in.DiskUsageMinimumTime.AsTime()                         //time.Time
	out.Disk_totalReadLatency_maximum = in.DiskTotalReadLatencyMaximum                     //float64
	out.Disk_totalReadLatency_maximum_time = in.DiskTotalReadLatencyMaximumTime.AsTime()   //time.Time
	out.Disk_totalReadLatency_average = in.DiskTotalReadLatencyAverage                     //float64
	out.Disk_totalReadLatency_minimum = in.DiskTotalReadLatencyMinimum                     //float64
	out.Disk_totalReadLatency_minimum_time = in.DiskTotalReadLatencyMinimumTime.AsTime()   //time.Time
	out.Disk_totalWriteLatency_maximum = in.DiskTotalWriteLatencyMaximum                   //float64
	out.Disk_totalWriteLatency_maximum_time = in.DiskTotalWriteLatencyMaximumTime.AsTime() //time.Time
	out.Disk_totalWriteLatency_average = in.DiskTotalWriteLatencyAverage                   //float64
	out.Disk_totalWriteLatency_minimum = in.DiskTotalWriteLatencyMinimum                   //float64
	out.Disk_totalWriteLatency_minimum_time = in.DiskTotalWriteLatencyMinimumTime.AsTime() //time.Time
	out.Disk_write_maximum = in.DiskWriteMaximum                                           //float64
	out.Disk_write_maximum_time = in.DiskWriteMaximumTime.AsTime()                         //time.Time
	out.Disk_write_average = in.DiskWriteAverage                                           //float64
	out.Disk_write_minimum = in.DiskWriteMinimum                                           //float64
	out.Disk_write_minimum_time = in.DiskWriteMinimumTime.AsTime()                         //time.Time
	out.Disk_read_maximum = in.DiskReadMaximum                                             //float64
	out.Disk_read_maximum_time = in.DiskReadMaximumTime.AsTime()                           //time.Time
	out.Disk_read_average = in.DiskReadAverage                                             //float64
	out.Disk_read_minimum = in.DiskReadMinimum                                             //float64
	out.Disk_read_minimum_time = in.DiskReadMinimumTime.AsTime()                           //time.Time
	out.Net_usage_maximum = in.NetUsageMaximum                                             //float64
	out.Net_usage_maximum_time = in.NetUsageMaximumTime.AsTime()                           //time.Time
	out.Net_usage_average = in.NetUsageAverage                                             //float64
	out.Net_usage_minimum = in.NetUsageMinimum                                             //float64
	out.Net_usage_minimum_time = in.NetUsageMinimumTime.AsTime()                           //time.Time
	out.CpuBilling = in.CpuBilling                                                         //float64
	out.MemBilling = in.MemBilling                                                         //float64
	out.DiskBilling = in.DiskBilling                                                       //float64
	out.NetBilling = in.NetBilling                                                         //float64
	out.IpAddress = in.IpAddress
	out.Disk_read_iops_average = in.DiskReadIopsAverage
	out.Disk_read_iops_maximum = in.DiskReadIopsMaximum
	out.Disk_write_iops_average = in.DiskWriteIopsAverage
	out.Disk_write_iops_maximum = in.DiskWriteIopsMaximum
	out.Disk_queue_read_latency_ms_average = in.DiskQueueReadLatencyMsAverage
	out.Disk_queue_read_latency_ms_maximum = in.DiskQueueReadLatencyMsMaximum
	out.Disk_queue_write_latency_ms_average = in.DiskQueueWriteLatencyMsAverage
	out.Disk_queue_write_latency_ms_maximum = in.DiskQueueWriteLatencyMsMaximum
	out.Net_dropped_rx_average = in.NetDroppedRxAverage
	out.Net_dropped_rx_maximum = in.NetDroppedRxMaximum
	out.Net_dropped_tx_average = in.NetDroppedTxAverage
	out.Net_dropped_tx_maximum = in.NetDroppedTxMaximum
	out.Net_errors_rx_average = in.NetErrorsRxAverage
	out.Net_errors_rx_maximum = in.NetErrorsRxMaximum
	out.Net_errors_tx_average = in.NetErrorsTxAverage
	out.Net_errors_tx_maximum = in.NetErrorsTxMaximum
	out.Disk_max_queue_depth_average = in.DiskMaxQueueDepthAverage
	out.Disk_max_queue_depth_maximum = in.DiskMaxQueueDepthMaximum
}

// VMRecordToMessage конвертирует models.VMRecord в gRPC-сообщение pb.VMRecord.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func VMRecordToMessage(in *models.VMRecord, out *pb.VMRecord) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.ServerId = in.ServerId
	out.VMSprId = in.VMSprId
	out.ClusterId = in.ClusterId
	out.Date = timestamppb.New(in.Date)
	out.Vm_NumCPU = in.Vm_NumCPU
	out.Vm_NumCores = in.Vm_NumCores
	out.Vm_MemorySizeGB = in.Vm_MemorySizeGB
	out.Vm_IpAddress = in.Vm_IpAddress
	out.Vm_NumEthernetCards = in.Vm_NumEthernetCards
	out.Vm_NumVirtualDisks = in.Vm_NumVirtualDisks
	out.Vm_DiskCommittedGB = in.Vm_DiskCommittedGB
	out.Vm_DiskUncommittedGB = in.Vm_DiskUncommittedGB
	out.Vm_CapacityGb = in.Vm_CapacityGb
	out.Vm_FreeSpaceGb = in.Vm_FreeSpaceGb
	out.Vm_PercentUsed = in.Vm_PercentUsed
	out.CpuUsageMaximum = in.Cpu_usage_maximum
	out.CpuUsageMaximumTime = timestamppb.New(in.Cpu_usage_maximum_time)
	out.CpuUsageAverage = in.Cpu_usage_average
	out.CpuUsageMinimum = in.Cpu_usage_minimum
	out.CpuUsageMinimumTime = timestamppb.New(in.Cpu_usage_minimum_time)
	out.MemUsageMaximum = in.Mem_usage_maximum
	out.MemUsageMaximumTime = timestamppb.New(in.Mem_usage_maximum_time)
	out.MemUsageAverage = in.Mem_usage_average
	out.MemUsageMinimum = in.Mem_usage_minimum
	out.MemUsageMinimumTime = timestamppb.New(in.Mem_usage_minimum_time)
	out.DiskUsageMaximum = in.Disk_usage_maximum
	out.DiskUsageMaximumTime = timestamppb.New(in.Disk_usage_maximum_time)
	out.DiskUsageAverage = in.Disk_usage_average
	out.DiskUsageMinimum = in.Disk_usage_minimum
	out.DiskUsageMinimumTime = timestamppb.New(in.Disk_usage_minimum_time)
	out.DiskTotalReadLatencyMaximum = in.Disk_totalReadLatency_maximum
	out.DiskTotalReadLatencyMaximumTime = timestamppb.New(in.Disk_totalReadLatency_maximum_time)
	out.DiskTotalReadLatencyAverage = in.Disk_totalReadLatency_average
	out.DiskTotalReadLatencyMinimum = in.Disk_totalReadLatency_minimum
	out.DiskTotalReadLatencyMinimumTime = timestamppb.New(in.Disk_totalReadLatency_minimum_time)
	out.DiskTotalWriteLatencyMaximum = in.Disk_totalWriteLatency_maximum
	out.DiskTotalWriteLatencyMaximumTime = timestamppb.New(in.Disk_totalWriteLatency_maximum_time)
	out.DiskTotalWriteLatencyAverage = in.Disk_totalWriteLatency_average
	out.DiskTotalWriteLatencyMinimum = in.Disk_totalWriteLatency_minimum
	out.DiskTotalWriteLatencyMinimumTime = timestamppb.New(in.Disk_totalWriteLatency_minimum_time)
	out.DiskWriteMaximum = in.Disk_write_maximum
	out.DiskWriteMaximumTime = timestamppb.New(in.Disk_write_maximum_time)
	out.DiskWriteAverage = in.Disk_write_average
	out.DiskWriteMinimum = in.Disk_write_minimum
	out.DiskWriteMinimumTime = timestamppb.New(in.Disk_write_minimum_time)
	out.DiskReadMaximum = in.Disk_read_maximum
	out.DiskReadMaximumTime = timestamppb.New(in.Disk_read_maximum_time)
	out.DiskReadAverage = in.Disk_read_average
	out.DiskReadMinimum = in.Disk_read_minimum
	out.DiskReadMinimumTime = timestamppb.New(in.Disk_read_minimum_time)
	out.NetUsageMaximum = in.Net_usage_maximum
	out.NetUsageMaximumTime = timestamppb.New(in.Net_usage_maximum_time)
	out.NetUsageAverage = in.Net_usage_average
	out.NetUsageMinimum = in.Net_usage_minimum
	out.NetUsageMinimumTime = timestamppb.New(in.Net_usage_minimum_time)
	out.CpuBilling = in.CpuBilling
	out.MemBilling = in.MemBilling
	out.DiskBilling = in.DiskBilling
	out.NetBilling = in.NetBilling
	out.Vm_Network = in.Vm_Network
	out.Vm_EsxHost = in.Vm_EsxHost
	out.VmName = in.VmName
	out.CpuReadyAverage = in.Cpu_ready_average
	out.CpuReadyMaximum = in.Cpu_ready_maximum
	out.MemBalloonAverageMb = in.Mem_balloon_average_mb
	out.MemBalloonMaximumMb = in.Mem_balloon_maximum_mb
	out.MemSwapAverageMb = in.Mem_swap_average_mb
	out.MemSwapMaximumMb = in.Mem_swap_maximum_mb
	out.DiskReadIopsAverage = in.Disk_read_iops_average
	out.DiskReadIopsMaximum = in.Disk_read_iops_maximum
	out.DiskWriteIopsAverage = in.Disk_write_iops_average
	out.DiskWriteIopsMaximum = in.Disk_write_iops_maximum
	out.CpuCostopAverage = in.Cpu_costop_average
	out.CpuCostopMaximum = in.Cpu_costop_maximum
	out.MemCompressedAverageMb = in.Mem_compressed_average_mb
	out.MemCompressedMaximumMb = in.Mem_compressed_maximum_mb
	out.CpuLatencyAveragePct = in.Cpu_latency_average_pct
	out.CpuLatencyMaximumPct = in.Cpu_latency_maximum_pct
	out.MemCompressionRateAverageKbps = in.Mem_compression_rate_average_kbps
	out.MemCompressionRateMaximumKbps = in.Mem_compression_rate_maximum_kbps
	out.MemDecompressionRateAverageKbps = in.Mem_decompression_rate_average_kbps
	out.MemDecompressionRateMaximumKbps = in.Mem_decompression_rate_maximum_kbps
	out.DiskReadOioAverage = in.Disk_read_oio_average
	out.DiskReadOioMaximum = in.Disk_read_oio_maximum
	out.DiskWriteOioAverage = in.Disk_write_oio_average
	out.DiskWriteOioMaximum = in.Disk_write_oio_maximum
}

// MessageToVMRecord выполняет обратную конвертацию pb.VMRecord в models.VMRecord.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func MessageToVMRecord(in *pb.VMRecord, out *models.VMRecord) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.ServerId = in.ServerId
	out.VMSprId = in.VMSprId
	out.ClusterId = in.ClusterId
	out.Date = in.Date.AsTime()
	out.Vm_NumCPU = in.Vm_NumCPU
	out.Vm_NumCores = in.Vm_NumCores
	out.Vm_MemorySizeGB = in.Vm_MemorySizeGB
	out.Vm_IpAddress = in.Vm_IpAddress
	out.Vm_NumEthernetCards = in.Vm_NumEthernetCards
	out.Vm_NumVirtualDisks = in.Vm_NumVirtualDisks
	out.Vm_DiskCommittedGB = in.Vm_DiskCommittedGB
	out.Vm_DiskUncommittedGB = in.Vm_DiskUncommittedGB
	out.Vm_CapacityGb = in.Vm_CapacityGb
	out.Vm_FreeSpaceGb = in.Vm_FreeSpaceGb
	out.Vm_PercentUsed = in.Vm_PercentUsed
	out.Cpu_usage_maximum = in.CpuUsageMaximum
	out.Cpu_usage_maximum_time = in.CpuUsageMaximumTime.AsTime()
	out.Cpu_usage_average = in.CpuUsageAverage
	out.Cpu_usage_minimum = in.CpuUsageMinimum
	out.Cpu_usage_minimum_time = in.CpuUsageMinimumTime.AsTime()
	out.Mem_usage_maximum = in.MemUsageMaximum
	out.Mem_usage_maximum_time = in.MemUsageMaximumTime.AsTime()
	out.Mem_usage_average = in.MemUsageAverage
	out.Mem_usage_minimum = in.MemUsageMinimum
	out.Mem_usage_minimum_time = in.MemUsageMinimumTime.AsTime()
	out.Disk_usage_maximum = in.DiskUsageMaximum
	out.Disk_usage_maximum_time = in.DiskUsageMaximumTime.AsTime()
	out.Disk_usage_average = in.DiskUsageAverage
	out.Disk_usage_minimum = in.DiskUsageMinimum
	out.Disk_usage_minimum_time = in.DiskUsageMinimumTime.AsTime()
	out.Disk_totalReadLatency_maximum = in.DiskTotalReadLatencyMaximum
	out.Disk_totalReadLatency_maximum_time = in.DiskTotalReadLatencyMaximumTime.AsTime()
	out.Disk_totalReadLatency_average = in.DiskTotalReadLatencyAverage
	out.Disk_totalReadLatency_minimum = in.DiskTotalReadLatencyMinimum
	out.Disk_totalReadLatency_minimum_time = in.DiskTotalReadLatencyMinimumTime.AsTime()
	out.Disk_totalWriteLatency_maximum = in.DiskTotalWriteLatencyMaximum
	out.Disk_totalWriteLatency_maximum_time = in.DiskTotalWriteLatencyMaximumTime.AsTime()
	out.Disk_totalWriteLatency_average = in.DiskTotalWriteLatencyAverage
	out.Disk_totalWriteLatency_minimum = in.DiskTotalWriteLatencyMinimum
	out.Disk_totalWriteLatency_minimum_time = in.DiskTotalWriteLatencyMinimumTime.AsTime()
	out.Disk_write_maximum = in.DiskWriteMaximum
	out.Disk_write_maximum_time = in.DiskWriteMaximumTime.AsTime()
	out.Disk_write_average = in.DiskWriteAverage
	out.Disk_write_minimum = in.DiskWriteMinimum
	out.Disk_write_minimum_time = in.DiskWriteMinimumTime.AsTime()
	out.Disk_read_maximum = in.DiskReadMaximum
	out.Disk_read_maximum_time = in.DiskReadMaximumTime.AsTime()
	out.Disk_read_average = in.DiskReadAverage
	out.Disk_read_minimum = in.DiskReadMinimum
	out.Disk_read_minimum_time = in.DiskReadMinimumTime.AsTime()
	out.Net_usage_maximum = in.NetUsageMaximum
	out.Net_usage_maximum_time = in.NetUsageMaximumTime.AsTime()
	out.Net_usage_average = in.NetUsageAverage
	out.Net_usage_minimum = in.NetUsageMinimum
	out.Net_usage_minimum_time = in.NetUsageMinimumTime.AsTime()
	out.CpuBilling = in.CpuBilling
	out.MemBilling = in.MemBilling
	out.DiskBilling = in.DiskBilling
	out.NetBilling = in.NetBilling
	out.Vm_Network = in.Vm_Network
	out.Vm_EsxHost = in.Vm_EsxHost
	out.VmName = in.VmName
	out.Cpu_ready_average = in.CpuReadyAverage
	out.Cpu_ready_maximum = in.CpuReadyMaximum
	out.Mem_balloon_average_mb = in.MemBalloonAverageMb
	out.Mem_balloon_maximum_mb = in.MemBalloonMaximumMb
	out.Mem_swap_average_mb = in.MemSwapAverageMb
	out.Mem_swap_maximum_mb = in.MemSwapMaximumMb
	out.Disk_read_iops_average = in.DiskReadIopsAverage
	out.Disk_read_iops_maximum = in.DiskReadIopsMaximum
	out.Disk_write_iops_average = in.DiskWriteIopsAverage
	out.Disk_write_iops_maximum = in.DiskWriteIopsMaximum
	out.Cpu_costop_average = in.CpuCostopAverage
	out.Cpu_costop_maximum = in.CpuCostopMaximum
	out.Mem_compressed_average_mb = in.MemCompressedAverageMb
	out.Mem_compressed_maximum_mb = in.MemCompressedMaximumMb
	out.Cpu_latency_average_pct = in.CpuLatencyAveragePct
	out.Cpu_latency_maximum_pct = in.CpuLatencyMaximumPct
	out.Mem_compression_rate_average_kbps = in.MemCompressionRateAverageKbps
	out.Mem_compression_rate_maximum_kbps = in.MemCompressionRateMaximumKbps
	out.Mem_decompression_rate_average_kbps = in.MemDecompressionRateAverageKbps
	out.Mem_decompression_rate_maximum_kbps = in.MemDecompressionRateMaximumKbps
	out.Disk_read_oio_average = in.DiskReadOioAverage
	out.Disk_read_oio_maximum = in.DiskReadOioMaximum
	out.Disk_write_oio_average = in.DiskWriteOioAverage
	out.Disk_write_oio_maximum = in.DiskWriteOioMaximum
}

// ClusterPerfToMessage конвертирует models.ClusterPerf в gRPC-сообщение pb.ClusterPerf.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func ClusterPerfToMessage(in *models.ClusterPerf, out *pb.ClusterPerf) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.ClusterId = in.ClusterId
	out.Start = timestamppb.New(in.Start)
	out.CpuUsage = in.Cpu_usage
	out.MemUsage = in.Mem_usage
	out.DiskUsage = in.Disk_usage
	out.DiskTotalReadLatency = in.Disk_totalReadLatency
	out.DiskTotalWriteLatency = in.Disk_totalWriteLatency
	out.DiskWrite = in.Disk_write
	out.DiskRead = in.Disk_read
	out.NetUsage = in.Net_usage
	out.NetReceived = in.Net_received
	out.NetTransmitted = in.Net_transmitted
	out.CpuUtilization = in.Cpu_utilization
	out.CpuReadyMs = in.Cpu_ready_ms
	out.CpuReadyMaxMs = in.Cpu_ready_max_ms
	out.MemBalloonMb = in.Mem_balloon_mb
	out.MemSwapMb = in.Mem_swap_mb
	out.DiskReadIops = in.Disk_read_iops
	out.DiskWriteIops = in.Disk_write_iops
	out.CpuCostopMs = in.Cpu_costop_ms
	out.CpuCostopMaxMs = in.Cpu_costop_max_ms
	out.MemCompressedMb = in.Mem_compressed_mb
	out.HostDiskReadIops = in.Host_disk_read_iops
	out.HostDiskWriteIops = in.Host_disk_write_iops
	out.HostDiskQueueReadLatencyMs = in.Host_disk_queue_read_latency_ms
	out.HostDiskQueueWriteLatencyMs = in.Host_disk_queue_write_latency_ms
	out.HostNetDroppedRx = in.Host_net_dropped_rx
	out.HostNetDroppedTx = in.Host_net_dropped_tx
	out.HostNetErrorsRx = in.Host_net_errors_rx
	out.HostNetErrorsTx = in.Host_net_errors_tx
	out.HostDiskMaxQueueDepth = in.Host_disk_max_queue_depth
	out.CpuLatencyPct = in.Cpu_latency_pct
	out.CpuLatencyMaxPct = in.Cpu_latency_max_pct
	out.MemCompressionRateKbps = in.Mem_compression_rate_kbps
	out.MemDecompressionRateKbps = in.Mem_decompression_rate_kbps
	out.DiskReadOio = in.Disk_read_oio
	out.DiskWriteOio = in.Disk_write_oio
}

// MessageToClusterPerf выполняет обратную конвертацию pb.ClusterPerf в models.ClusterPerf.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func MessageToClusterPerf(in *pb.ClusterPerf, out *models.ClusterPerf) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.ClusterId = in.ClusterId
	out.Start = in.Start.AsTime()
	out.Cpu_usage = in.CpuUsage
	out.Mem_usage = in.MemUsage
	out.Disk_usage = in.DiskUsage
	out.Disk_totalReadLatency = in.DiskTotalReadLatency
	out.Disk_totalWriteLatency = in.DiskTotalWriteLatency
	out.Disk_write = in.DiskWrite
	out.Disk_read = in.DiskRead
	out.Net_usage = in.NetUsage
	out.Net_received = in.NetReceived
	out.Net_transmitted = in.NetTransmitted
	out.Cpu_utilization = in.CpuUtilization
	out.Cpu_ready_ms = in.CpuReadyMs
	out.Cpu_ready_max_ms = in.CpuReadyMaxMs
	out.Mem_balloon_mb = in.MemBalloonMb
	out.Mem_swap_mb = in.MemSwapMb
	out.Disk_read_iops = in.DiskReadIops
	out.Disk_write_iops = in.DiskWriteIops
	out.Cpu_costop_ms = in.CpuCostopMs
	out.Cpu_costop_max_ms = in.CpuCostopMaxMs
	out.Mem_compressed_mb = in.MemCompressedMb
	out.Host_disk_read_iops = in.HostDiskReadIops
	out.Host_disk_write_iops = in.HostDiskWriteIops
	out.Host_disk_queue_read_latency_ms = in.HostDiskQueueReadLatencyMs
	out.Host_disk_queue_write_latency_ms = in.HostDiskQueueWriteLatencyMs
	out.Host_net_dropped_rx = in.HostNetDroppedRx
	out.Host_net_dropped_tx = in.HostNetDroppedTx
	out.Host_net_errors_rx = in.HostNetErrorsRx
	out.Host_net_errors_tx = in.HostNetErrorsTx
	out.Host_disk_max_queue_depth = in.HostDiskMaxQueueDepth
	out.Cpu_latency_pct = in.CpuLatencyPct
	out.Cpu_latency_max_pct = in.CpuLatencyMaxPct
	out.Mem_compression_rate_kbps = in.MemCompressionRateKbps
	out.Mem_decompression_rate_kbps = in.MemDecompressionRateKbps
	out.Disk_read_oio = in.DiskReadOio
	out.Disk_write_oio = in.DiskWriteOio
}

// HostPerfToMessage конвертирует models.HostPerf в gRPC-сообщение pb.HostPerf.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func HostPerfToMessage(in *models.HostPerf, out *pb.HostPerf) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.HostId = in.HostId
	out.Start = timestamppb.New(in.Start)
	out.CpuUsage = in.Cpu_usage
	out.MemUsage = in.Mem_usage
	out.DiskUsage = in.Disk_usage
	out.DiskTotalReadLatency = in.Disk_totalReadLatency
	out.DiskTotalWriteLatency = in.Disk_totalWriteLatency
	out.DiskWrite = in.Disk_write
	out.DiskRead = in.Disk_read
	out.NetUsage = in.Net_usage
	out.NetReceived = in.Net_received
	out.NetTransmitted = in.Net_transmitted
	out.DiskReadIops = in.Disk_read_iops
	out.DiskWriteIops = in.Disk_write_iops
	out.DiskQueueReadLatencyMs = in.Disk_queue_read_latency_ms
	out.DiskQueueWriteLatencyMs = in.Disk_queue_write_latency_ms
	out.NetDroppedRx = in.Net_dropped_rx
	out.NetDroppedTx = in.Net_dropped_tx
	out.NetErrorsRx = in.Net_errors_rx
	out.NetErrorsTx = in.Net_errors_tx
	out.DiskMaxQueueDepth = in.Disk_max_queue_depth
}

// MessageToHostPerf выполняет обратную конвертацию pb.HostPerf в models.HostPerf.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func MessageToHostPerf(in *pb.HostPerf, out *models.HostPerf) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.HostId = in.HostId
	out.Start = in.Start.AsTime()
	out.Cpu_usage = in.CpuUsage
	out.Mem_usage = in.MemUsage
	out.Disk_usage = in.DiskUsage
	out.Disk_totalReadLatency = in.DiskTotalReadLatency
	out.Disk_totalWriteLatency = in.DiskTotalWriteLatency
	out.Disk_write = in.DiskWrite
	out.Disk_read = in.DiskRead
	out.Net_usage = in.NetUsage
	out.Net_received = in.NetReceived
	out.Net_transmitted = in.NetTransmitted
	out.Disk_read_iops = in.DiskReadIops
	out.Disk_write_iops = in.DiskWriteIops
	out.Disk_queue_read_latency_ms = in.DiskQueueReadLatencyMs
	out.Disk_queue_write_latency_ms = in.DiskQueueWriteLatencyMs
	out.Net_dropped_rx = in.NetDroppedRx
	out.Net_dropped_tx = in.NetDroppedTx
	out.Net_errors_rx = in.NetErrorsRx
	out.Net_errors_tx = in.NetErrorsTx
	out.Disk_max_queue_depth = in.DiskMaxQueueDepth
}

// VMPerfRecordToMessage конвертирует models.VMPerfRecord в gRPC-сообщение pb.VMPerfRecord.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func VMPerfRecordToMessage(in *models.VMPerfRecord, out *pb.VMPerfRecord) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.VMID = in.VMId
	out.Vm_EsxHost = in.Vm_EsxHost
	out.Vm_EsxHost = in.Vm_EsxHost
	out.Start = timestamppb.New(in.Start)
	out.CpuUsage = in.Cpu_usage
	out.MemUsage = in.Mem_usage
	out.DiskUsage = in.Disk_usage
	out.DiskTotalReadLatency = in.Disk_totalReadLatency
	out.DiskTotalWriteLatency = in.Disk_totalWriteLatency
	out.DiskWrite = in.Disk_write
	out.DiskRead = in.Disk_read
	out.NetUsage = in.Net_usage
	out.NetReceived = in.Net_received
	out.NetTransmitted = in.Net_transmitted
	out.DiskReadIops = in.Disk_read_iops
	out.DiskWriteIops = in.Disk_write_iops
	out.CpuReadyMs = in.Cpu_ready_ms
	out.MemBalloonKb = in.Mem_balloon_kb
	out.MemSwapKb = in.Mem_swap_kb
	out.CpuCostopMs = in.Cpu_costop_ms
	out.MemCompressedKb = in.Mem_compressed_kb
	out.CpuLatencyPct = in.Cpu_latency_pct
	out.MemCompressionRateKbps = in.Mem_compression_rate_kbps
	out.MemDecompressionRateKbps = in.Mem_decompression_rate_kbps
	out.DiskReadOio = in.Disk_read_oio
	out.DiskWriteOio = in.Disk_write_oio
}

// MessageToVMPerfRecord выполняет обратную конвертацию pb.VMPerfRecord в models.VMPerfRecord.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func MessageToVMPerfRecord(in *pb.VMPerfRecord, out *models.VMPerfRecord) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.VMId = in.VMID
	out.Vm_EsxHost = in.Vm_EsxHost
	out.Vm_EsxHost = in.Vm_EsxHost
	out.Start = in.Start.AsTime()
	out.Cpu_usage = in.CpuUsage
	out.Mem_usage = in.MemUsage
	out.Disk_usage = in.DiskUsage
	out.Disk_totalReadLatency = in.DiskTotalReadLatency
	out.Disk_totalWriteLatency = in.DiskTotalWriteLatency
	out.Disk_write = in.DiskWrite
	out.Disk_read = in.DiskRead
	out.Net_usage = in.NetUsage
	out.Net_received = in.NetReceived
	out.Net_transmitted = in.NetTransmitted
	out.Disk_read_iops = in.DiskReadIops
	out.Disk_write_iops = in.DiskWriteIops
	out.Cpu_ready_ms = in.CpuReadyMs
	out.Mem_balloon_kb = in.MemBalloonKb
	out.Mem_swap_kb = in.MemSwapKb
	out.Cpu_costop_ms = in.CpuCostopMs
	out.Mem_compressed_kb = in.MemCompressedKb
	out.Cpu_latency_pct = in.CpuLatencyPct
	out.Mem_compression_rate_kbps = in.MemCompressionRateKbps
	out.Mem_decompression_rate_kbps = in.MemDecompressionRateKbps
	out.Disk_read_oio = in.DiskReadOio
	out.Disk_write_oio = in.DiskWriteOio
}

// MessageToServerSprRecord выполняет обратную конвертацию pb.ServerSprRecords в models.ServerSprRecords.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func MessageToServerSprRecord(in *pb.ServerSprRecords, out *models.ServerSprRecords) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.OldId = in.OldId
	out.Type = int(in.Type)
	out.TypeMicroservice = int(in.TypeMicroservice)
	out.RoleType = int(in.RoleType)
	out.TypeWork = int(in.TypeWork)
	out.CriticalLevel = int(in.CriticalLevel)
	out.VMSprId = in.VMSprId
	out.Stat = int(in.Stat)
	out.PowerState = int(in.PowerState)
	out.Active = int(in.Active)
	if in.TimeActiveState != nil {
		out.TimeActiveState = in.TimeActiveState.AsTime()
	}
	out.ActivatorUser = in.ActivatorUser
	if in.TimeDeActiveState != nil {
		out.TimeDeActiveState = in.TimeDeActiveState.AsTime()
	}
	out.DeActivatorUser = in.DeActivatorUser
	if in.TimeCreate != nil {
		out.TimeCreate = in.TimeCreate.AsTime()
	}
	out.CreatorUser = in.CreatorUser
	out.BusinesPrivilage = in.BusinesPrivilage
	out.Name = in.Name
	out.NameFQDN = in.NameFQDN
	out.NameInfo = in.NameInfo
	out.IPAddress = in.IPAddress
	out.IPSharedVIP = in.IPSharedVIP
	out.Network = in.Network
	out.NetworkName = in.NetworkName
	out.CPUCount = in.CPUCount
	out.CPULogical = in.CPULogical
	out.MemSize = in.MemSize
	out.DiskSize = in.DiskSize
	out.Service = in.Service
	out.ServiceId = in.ServiceId
	out.ITSystemKey = in.ITSystemKey
	out.OS = in.OS
	out.Component = in.Component
	out.Owner = in.Owner
	out.BusinessOwner = in.BusinessOwner
	out.ITOwner = in.ITOwner
	out.ProductOwner = in.ProductOwner
	out.Support = in.Support
	out.SupportTeam = in.SupportTeam
	out.SystemType = in.SystemType
	out.LicensingType = in.LicensingType
	out.SolutionType = in.SolutionType
	out.Users = in.Users
	out.Allocation = in.Allocation
	out.Anotation = in.Anotation
	out.Role = in.Role
	out.Details = in.Details
	out.SZHistory = in.SZhistory
	out.Warning = in.Warning
	out.Level = in.Level
	out.Monitoring = int(in.Monitoring)
	out.Backuped = int(in.Backuped)
	if in.TimeActiveMonitoring != nil {
		out.TimeActiveMonitoring = in.TimeActiveMonitoring.AsTime()
	}
	out.MonitoringSZ = in.MonitoringSZ
	out.Id_User = in.Id_User
	if in.Time_Mfy != nil {
		out.Time_Mfy = in.Time_Mfy.AsTime()
	}
	out.Privilage = int(in.Privilage)
	out.ClusterId = in.ClusterId
	out.Cluster = in.Cluster
	out.Datacenter = in.Datacenter
	out.Vcenter = in.Vcenter
	out.MacAddress = in.MacAddress
	out.HWSprId = in.HWSprId
	out.ZabbixHostId = in.ZabbixHostId
	out.ScomHostId = in.ScomHostId
	out.SerialNumber = in.SerialNumber
	out.SourceUpdateType = int(in.SourceUpdateType)
	out.TagName = in.TagName
	out.TagDescription = in.TagDescription
}

// MessageToVMSprRecord выполняет обратную конвертацию pb.VMSprRecord в models.VMSprRecord.
// Принимает in и out; при in == nil или out == nil ничего не делает.
func MessageToVMSprRecord(in *pb.VMSprRecord, out *models.VMSprRecord) {
	if in == nil || out == nil {
		return
	}
	out.Id = in.Id
	out.ServerId = in.ServerId
	out.Vcenter = in.Vcenter
	out.Datacenter = in.Datacenter
	out.Cluster = in.Cluster
	out.ClusterId = in.ClusterId
	out.Vm_Name = in.Vm_Name
	out.Vm_GuestFullName = in.Vm_GuestFullName
	out.Vm_HostName = in.Vm_HostName
	out.Vm_PathName = in.Vm_PathName
	out.Vm_PowerState = in.Vm_PowerState
	out.KeyName = in.KeyName
	out.Vm_Uuid = in.Vm_Uuid
	out.Vm_InstanceUuid = in.Vm_InstanceUuid
	out.Vm_GuestId = in.Vm_GuestId
	out.Vm_Annotation = in.Vm_Annotation
	out.Vm_NumCPU = in.Vm_NumCPU
	out.Vm_NumCores = in.Vm_NumCores
	out.Vm_MemorySizeGB = in.Vm_MemorySizeGB
	out.Vm_IpAddress = in.Vm_IpAddress
	out.Vm_NumEthernetCards = in.Vm_NumEthernetCards
	out.Vm_NumVirtualDisks = in.Vm_NumVirtualDisks
	out.Vm_DiskCommittedGB = in.Vm_DiskCommittedGB
	out.Vm_DiskUncommittedGB = in.Vm_DiskUncommittedGB
	out.Vm_CapacityGb = in.Vm_CapacityGb
	out.Vm_FreeSpaceGb = in.Vm_FreeSpaceGb
	out.Vm_PercentUsed = in.Vm_PercentUsed
	out.Cpu_usage_maximum = in.CpuUsageMaximum
	out.Mem_usage_maximum = in.MemUsageMaximum
	out.Disk_usage_maximum = in.DiskUsageMaximum
	out.Net_usage_maximum = in.NetUsageMaximum
	out.Vm_MacAddress = in.Vm_MacAddress
	out.Vm_GuestDetailedData = in.GuestDetailedData
	out.Vm_ToolsStatus = in.ToolsStatus
	out.Vm_DomainName = in.DomainName
	out.DatacenterName = in.DatacenterName
	out.Production = int(in.Production)
	out.TypeWork = int(in.TypeWork)
	out.Vm_EsxHost = in.Vm_EsxHost
	out.Vm_Network = in.Vm_Network
	out.WorkStation = in.WorkStation
}

// TODO: clusterAssignMetrics helper consolidates duplicated metric assignments not shown in screenshots
