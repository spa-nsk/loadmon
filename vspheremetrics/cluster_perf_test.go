package vspheremetrics

import (
	"math"
	"testing"
	"time"
)

func TestCalcPerfomanceWeightedAndVMMetrics(t *testing.T) {
	at := time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)
	cl := &Cluster{
		Hosts: []*HostInfo{
			{NumCPUCores: 2, MemorySizeGB: 4, PerfCount: 1, Perf: []*HSPerf{{
				Start: at, CPUUsage: 10, CPUUtilization: 8, MemUsage: 20,
				DiskTotalReadLatency: 100, DiskTotalWriteLatency: 200,
				DiskRead: 1, DiskWrite: 2,
			}}},
			{NumCPUCores: 8, MemorySizeGB: 16, PerfCount: 1, Perf: []*HSPerf{{
				Start: at, CPUUsage: 50, CPUUtilization: 40, MemUsage: 80,
				DiskTotalReadLatency: 300, DiskTotalWriteLatency: 400,
				DiskRead: 3, DiskWrite: 4,
			}}},
		},
		VM: []*VMPoint{
			{Perf: []*VMPerf{{Start: at, CPUReadyMs: 100, MemBalloonKB: 1024, MemSwapKB: 2048, DiskReadIOPS: 10, DiskWriteIOPS: 20}}},
			{Perf: []*VMPerf{{Start: at, CPUReadyMs: 50, MemBalloonKB: 2048, MemSwapKB: 4096, DiskReadIOPS: 30, DiskWriteIOPS: 40}}},
		},
	}

	cl.CalcPerfomance()
	if len(cl.Perf) != 1 {
		t.Fatalf("len(Perf)=%d, want 1", len(cl.Perf))
	}
	p := cl.Perf[0]
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.01 {
			t.Errorf("%s=%v, want %v", name, got, want)
		}
	}
	near("CPUUsage", p.CPUUsage, 42)
	near("CPUUtilization", p.CPUUtilization, 33.6)
	near("MemUsage", p.MemUsage, 68)
	near("DiskTotalReadLatency", p.DiskTotalReadLatency, 200)
	near("DiskTotalWriteLatency", p.DiskTotalWriteLatency, 300)
	near("CPUReadyMs", p.CPUReadyMs, 75)
	near("CPUReadyMaxMs", p.CPUReadyMaxMs, 100)
	near("MemBalloonMB", p.MemBalloonMB, 3)
	near("MemSwapMB", p.MemSwapMB, 6)
	near("DiskReadIOPS", p.DiskReadIOPS, 40)
	near("DiskWriteIOPS", p.DiskWriteIOPS, 60)
}
