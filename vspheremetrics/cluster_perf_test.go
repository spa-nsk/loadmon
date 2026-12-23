package vspheremetrics

import (
	"math"
	"testing"
	"time"

	"github.com/vmware/govmomi/vim25/types"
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

func TestApplyClusterSummary(t *testing.T) {
	cl := &Cluster{}
	s := &types.ClusterComputeResourceSummary{
		ComputeResourceSummary: types.ComputeResourceSummary{
			TotalCpu: 20000, EffectiveCpu: 16000,
			TotalMemory: 64 * 1024 * 1024 * 1024, EffectiveMemory: 32 * 1024 * 1024 * 1024,
			NumEffectiveHosts: 4, OverallStatus: "green",
		},
		DrsScore: 80, CurrentBalance: 12, TargetBalance: 10, NumVmotions: 5, CurrentFailoverLevel: 2,
		ClusterMaintenanceModeStatus: "ok",
		UsageSummary: &types.ClusterUsageSummary{
			CpuDemandMhz: 9000, MemDemandMB: 16000,
			CpuReservationMhz: 1000, MemReservationMB: 2000,
			CpuEntitledMhz: 12000, MemEntitledMB: 20000, PoweredOffVmCount: 7,
		},
	}
	applyClusterSummary(cl, s)
	if cl.TotalCpuMhz != 20000 || cl.EffectiveCpuMhz != 16000 {
		t.Fatalf("cpu: total=%d effective=%d", cl.TotalCpuMhz, cl.EffectiveCpuMhz)
	}
	if cl.TotalMemoryMB != 65536 || cl.EffectiveMemoryMB != 32768 {
		t.Fatalf("memory: total=%d effective=%d", cl.TotalMemoryMB, cl.EffectiveMemoryMB)
	}
	if cl.CpuDemandMhz != 9000 || cl.MemDemandMB != 16000 || cl.CpuEntitledMhz != 12000 || cl.MemEntitledMB != 20000 {
		t.Fatalf("usage summary: %+v", cl)
	}
	if cl.PoweredOffVmCount != 7 || cl.DrsScore != 80 || cl.CurrentFailoverLevel != 2 || cl.OverallStatus != "green" {
		t.Fatalf("summary fields: %+v", cl)
	}
}

func TestCalcPerfomanceOvercommitFromVMs(t *testing.T) {
	cl := &Cluster{
		Hosts: []*HostInfo{{NumCPUCores: 4, MemorySizeGB: 16}},
		VM: []*VMPoint{
			{NumCores: 2, MemorySizeGB: 4},
			{NumCores: 2, MemorySizeGB: 4},
			{Template: true, NumCores: 8, MemorySizeGB: 16},
		},
	}
	cl.CalcPerfomance()
	if cl.AllocatedCoreCount != 4 || cl.AllocatedMemorySizeGb != 8 {
		t.Fatalf("allocated=%d cores, %d GB", cl.AllocatedCoreCount, cl.AllocatedMemorySizeGb)
	}
	if cl.CoreTransferRate != 1 || cl.MemoryTransferRate != 0.5 {
		t.Fatalf("rates cpu=%v mem=%v", cl.CoreTransferRate, cl.MemoryTransferRate)
	}
}

func TestCalcStoragePerfDedupAndWeightedLatency(t *testing.T) {
	cl := &Cluster{Storage: []*Datastore{
		{UID: "ds1", HasPerf: true, ReadIops: 100, WriteIops: 50, ReadMBps: 10, WriteMBps: 5, ReadLatencyMs: 2, WriteLatencyMs: 4},
		{UID: "ds1", HasPerf: true, ReadIops: 100, WriteIops: 50, ReadMBps: 10, WriteMBps: 5, ReadLatencyMs: 2, WriteLatencyMs: 4},
		{UID: "ds2", HasPerf: true, ReadIops: 300, WriteIops: 150, ReadMBps: 20, WriteMBps: 8, ReadLatencyMs: 6, WriteLatencyMs: 10},
		{UID: "ds3", HasPerf: false, ReadIops: 999},
	}}
	cl.calcStoragePerf()
	if cl.StorageReadIops != 400 || cl.StorageWriteIops != 200 {
		t.Fatalf("iops read=%v write=%v", cl.StorageReadIops, cl.StorageWriteIops)
	}
	if cl.StorageReadMBps != 30 || cl.StorageWriteMBps != 13 {
		t.Fatalf("mbps read=%v write=%v", cl.StorageReadMBps, cl.StorageWriteMBps)
	}
	if cl.StorageReadLatencyMs != 5 || cl.StorageWriteLatencyMs != 8.5 {
		t.Fatalf("latency read=%v write=%v", cl.StorageReadLatencyMs, cl.StorageWriteLatencyMs)
	}
}
