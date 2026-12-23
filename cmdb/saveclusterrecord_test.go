package cmdb

import (
	"math"
	"testing"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

func TestAggregateClusterPerfDaily(t *testing.T) {
	rec := &models.ClusterRecord{}
	perf := []*vsphere.CLPerf{
		{CPUUtilization: 10, CPUReadyMs: 100, CPUReadyMaxMs: 150, MemBalloonMB: 1, MemSwapMB: 2, DiskReadIOPS: 10, DiskWriteIOPS: 20, NetReceived: 3, NetTransmitted: 4},
		{CPUUtilization: 30, CPUReadyMs: 200, CPUReadyMaxMs: 250, MemBalloonMB: 3, MemSwapMB: 6, DiskReadIOPS: 30, DiskWriteIOPS: 40, NetReceived: 9, NetTransmitted: 8},
	}
	aggregateClusterPerfDaily(rec, perf)
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.001 {
			t.Errorf("%s=%v, want %v", name, got, want)
		}
	}
	near("Cpu_utilization_minimum", rec.Cpu_utilization_minimum, 10)
	near("Cpu_utilization_average", rec.Cpu_utilization_average, 20)
	near("Cpu_utilization_maximum", rec.Cpu_utilization_maximum, 30)
	near("Cpu_ready_minimum", rec.Cpu_ready_minimum, 100)
	near("Cpu_ready_average", rec.Cpu_ready_average, 150)
	near("Cpu_ready_maximum", rec.Cpu_ready_maximum, 250)
	near("Mem_balloon_average_mb", rec.Mem_balloon_average_mb, 2)
	near("Mem_swap_maximum_mb", rec.Mem_swap_maximum_mb, 6)
	near("Disk_read_iops_average", rec.Disk_read_iops_average, 20)
	near("Disk_write_iops_maximum", rec.Disk_write_iops_maximum, 40)
	near("Net_received_average", rec.Net_received_average, 6)
	near("Net_transmitted_maximum", rec.Net_transmitted_maximum, 8)
}
