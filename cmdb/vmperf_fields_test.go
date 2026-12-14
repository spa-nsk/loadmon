package cmdb

import (
	"testing"
	"time"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

// TestImportVMPerfCopiesAllMetrics защищает от регрессии: поля IOPS,
// CPU ready, balloon, swap и сеть должны попадать из vsphere.VMPerf в
// models.VMPerfRecord (vm_perf), а не оставаться нулевыми.
func TestImportVMPerfCopiesAllMetrics(t *testing.T) {
	start := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	from := &vsphere.VMPerf{
		ID: 42, Start: start,
		CPUUsage: 1, MemUsage: 2, DiskUsage: 3,
		DiskRead: 4, DiskWrite: 5, NetUsage: 6,
		NetReceived: 7, NetTransmitted: 8,
		DiskReadIOPS: 9, DiskWriteIOPS: 10,
		CPUReadyMs: 11, MemBalloonKB: 12, MemSwapKB: 13,
		DiskTotalReadLatency: 14, DiskTotalWriteLatency: 15,
	}
	var to models.VMPerfRecord
	ImportVMPerf(&to, from)

	if to.Start != start || to.Cpu_usage != 1 || to.Mem_usage != 2 || to.Disk_usage != 3 {
		t.Fatalf("базовые метрики не скопированы: %+v", to)
	}
	if to.Disk_read_iops != 9 || to.Disk_write_iops != 10 {
		t.Errorf("IOPS не скопированы: read=%v write=%v", to.Disk_read_iops, to.Disk_write_iops)
	}
	if to.Cpu_ready_ms != 11 || to.Mem_balloon_kb != 12 || to.Mem_swap_kb != 13 {
		t.Errorf("ready/balloon/swap не скопированы: %v/%v/%v", to.Cpu_ready_ms, to.Mem_balloon_kb, to.Mem_swap_kb)
	}
	if to.Net_usage != 6 || to.Net_received != 7 || to.Net_transmitted != 8 {
		t.Errorf("сеть не скопирована: %v/%v/%v", to.Net_usage, to.Net_received, to.Net_transmitted)
	}
	if to.Disk_read != 4 || to.Disk_write != 5 || to.Disk_totalReadLatency != 14 || to.Disk_totalWriteLatency != 15 {
		t.Errorf("диск/задержки не скопированы: %+v", to)
	}
}
