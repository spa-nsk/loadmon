package grpcclient

import (
	"loadmon/models"
	pb "loadmon/protocol"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func ClusterPerfToMessage(in *models.ClusterPerf, out *pb.ClusterPerf) {
	if in == nil || out == nil {
		return
	}

	out.Id = in.Id                                        //int64
	out.ClusterId = in.ClusterId                          //int64
	out.Start = timestamppb.New(in.Start)                 //time.Time
	out.CpuUsage = in.Cpu_usage                           //float64
	out.MemUsage = in.Mem_usage                           //float64
	out.DiskUsage = in.Disk_usage                         //float64
	out.DiskTotalReadLatency = in.Disk_totalReadLatency   //float64
	out.DiskTotalWriteLatency = in.Disk_totalWriteLatency //float64
	out.DiskWrite = in.Disk_write                         //float64
	out.DiskRead = in.Disk_read                           //float64
	out.NetUsage = in.Net_usage                           //float64
	out.NetReceived = in.Net_received                     //float64
	out.NetTransmitted = in.Net_transmitted               //float64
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

// MessageToClusterPerf конвертирует gRPC-сообщение pb.ClusterPerf в доменную модель models.ClusterPerf. При in == nil или out == nil ничего не делает.
func MessageToClusterPerf(in *pb.ClusterPerf, out *models.ClusterPerf) {
	if in == nil || out == nil {
		return
	}

	out.Id = in.Id                                        //int64
	out.ClusterId = in.ClusterId                          //int64
	out.Start = in.Start.AsTime()                         //time.Time
	out.Cpu_usage = in.CpuUsage                           //float64
	out.Mem_usage = in.MemUsage                           //float64
	out.Disk_usage = in.DiskUsage                         //float64
	out.Disk_totalReadLatency = in.DiskTotalReadLatency   //float64
	out.Disk_totalWriteLatency = in.DiskTotalWriteLatency //float64
	out.Disk_write = in.DiskWrite                         //float64
	out.Disk_read = in.DiskRead                           //float64
	out.Net_usage = in.NetUsage                           //float64
	out.Net_received = in.NetReceived                     //float64
	out.Net_transmitted = in.NetTransmitted               //float64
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

// HostPerfToMessage конвертирует доменную модель models.HostPerf в gRPC-сообщение pb.HostPerf. При in == nil или out == nil ничего не делает.
func HostPerfToMessage(in *models.HostPerf, out *pb.HostPerf) {
	if in == nil || out == nil {
		return
	}

	out.Id = in.Id                                        //int64
	out.HostId = in.HostId                                //int64
	out.Start = timestamppb.New(in.Start)                 //time.Time
	out.CpuUsage = in.Cpu_usage                           //float64
	out.MemUsage = in.Mem_usage                           //float64
	out.DiskUsage = in.Disk_usage                         //float64
	out.DiskTotalReadLatency = in.Disk_totalReadLatency   //float64
	out.DiskTotalWriteLatency = in.Disk_totalWriteLatency //float64
	out.DiskWrite = in.Disk_write                         //float64
	out.DiskRead = in.Disk_read                           //float64
	out.NetUsage = in.Net_usage                           //float64
	out.NetReceived = in.Net_received                     //float64
	out.NetTransmitted = in.Net_transmitted               //float64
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

// MessageToHostPerf конвертирует gRPC-сообщение pb.HostPerf в доменную модель models.HostPerf. При in == nil или out == nil ничего не делает.
func MessageToHostPerf(in *pb.HostPerf, out *models.HostPerf) {
	if in == nil || out == nil {
		return
	}

	out.Id = in.Id                                        //int64
	out.HostId = in.HostId                                //int64
	out.Start = in.Start.AsTime()                         //time.Time
	out.Cpu_usage = in.CpuUsage                           //float64
	out.Mem_usage = in.MemUsage                           //float64
	out.Disk_usage = in.DiskUsage                         //float64
	out.Disk_totalReadLatency = in.DiskTotalReadLatency   //float64
	out.Disk_totalWriteLatency = in.DiskTotalWriteLatency //float64
	out.Disk_write = in.DiskWrite                         //float64
	out.Disk_read = in.DiskRead                           //float64
	out.Net_usage = in.NetUsage                           //float64
	out.Net_received = in.NetReceived                     //float64
	out.Net_transmitted = in.NetTransmitted               //float64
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

// VMPerfRecordToMessage конвертирует доменную модель models.VMPerfRecord в gRPC-сообщение pb.VMPerfRecord. При in == nil или out == nil ничего не делает.
func VMPerfRecordToMessage(in *models.VMPerfRecord, out *pb.VMPerfRecord) {
	if in == nil || out == nil {
		return
	}

	out.Id = in.Id //int64
	out.VMID = in.VMId
	out.Vm_EsxHost = in.Vm_EsxHost                        //int64
	out.Start = timestamppb.New(in.Start)                 //time.Time
	out.CpuUsage = in.Cpu_usage                           //float64
	out.MemUsage = in.Mem_usage                           //float64
	out.DiskUsage = in.Disk_usage                         //float64
	out.DiskTotalReadLatency = in.Disk_totalReadLatency   //float64
	out.DiskTotalWriteLatency = in.Disk_totalWriteLatency //float64
	out.DiskWrite = in.Disk_write                         //float64
	out.DiskRead = in.Disk_read                           //float64
	out.NetUsage = in.Net_usage                           //float64
	out.NetReceived = in.Net_received                     //float64
	out.NetTransmitted = in.Net_transmitted               //float64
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

// MessageToVMPerfRecord конвертирует gRPC-сообщение pb.VMPerfRecord в доменную модель models.VMPerfRecord. При in == nil или out == nil ничего не делает.
func MessageToVMPerfRecord(in *pb.VMPerfRecord, out *models.VMPerfRecord) {
	if in == nil || out == nil {
		return
	}

	out.Id = in.Id //int64
	out.VMId = in.VMID
	out.Vm_EsxHost = in.Vm_EsxHost                        //int64
	out.Start = in.Start.AsTime()                         //time.Time
	out.Cpu_usage = in.CpuUsage                           //float64
	out.Mem_usage = in.MemUsage                           //float64
	out.Disk_usage = in.DiskUsage                         //float64
	out.Disk_totalReadLatency = in.DiskTotalReadLatency   //float64
	out.Disk_totalWriteLatency = in.DiskTotalWriteLatency //float64
	out.Disk_write = in.DiskWrite                         //float64
	out.Disk_read = in.DiskRead                           //float64
	out.Net_usage = in.NetUsage                           //float64
	out.Net_received = in.NetReceived                     //float64
	out.Net_transmitted = in.NetTransmitted               //float64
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
