package vspheremetrics

import (
	"math"
	"testing"

	"github.com/vmware/govmomi/performance"
)

func TestSetVMPerfMetricsUnits(t *testing.T) {
	var perf VMPerf
	metric := performance.EntityMetric{Value: []performance.MetricSeries{
		{Name: "cpu.usage.average", Value: []int64{4200}},
		{Name: "mem.usage.average", Value: []int64{3700}},
		{Name: "virtualDisk.read.average", Value: []int64{20480}},
		{Name: "virtualDisk.write.average", Value: []int64{10240}},
		{Name: "net.usage.average", Value: []int64{1024}},
		{Name: "virtualDisk.totalReadLatency.average", Value: []int64{7}},
		{Name: "cpu.ready.summation", Value: []int64{1250}},
		{Name: "mem.vmmemctl.average", Value: []int64{2048}},
		{Name: "mem.swapped.average", Value: []int64{1024}},
		{Name: "virtualDisk.numberReadAveraged.average", Value: []int64{150}},
		{Name: "virtualDisk.numberWriteAveraged.average", Value: []int64{75}},
	}}
	SetVMPerfMetrics(&perf, metric)

	if perf.CPUUsage != 42 {
		t.Errorf("CPUUsage=%v, want 42 (percent 0..100; raw hundredths/100)", perf.CPUUsage)
	}
	if perf.MemUsage != 37 {
		t.Errorf("MemUsage=%v, want 37 (percent 0..100; raw hundredths/100)", perf.MemUsage)
	}
	if math.Abs(perf.DiskRead-20.48) > 1e-9 || math.Abs(perf.DiskWrite-10.24) > 1e-9 {
		t.Errorf("disk read/write=%v/%v, want 20.48/10.24 MB/s", perf.DiskRead, perf.DiskWrite)
	}
	if math.Abs(perf.NetUsage-1.024) > 1e-9 {
		t.Errorf("NetUsage=%v, want 1.024 MB/s", perf.NetUsage)
	}
	if perf.DiskTotalReadLatency != 7 {
		t.Errorf("latency=%v, want 7 ms", perf.DiskTotalReadLatency)
	}
	if perf.CPUReadyMs != 1250 || perf.MemBalloonKB != 2048 || perf.MemSwapKB != 1024 {
		t.Errorf("ready/balloon/swap=%v/%v/%v, want 1250/2048/1024", perf.CPUReadyMs, perf.MemBalloonKB, perf.MemSwapKB)
	}
	if perf.DiskReadIOPS != 150 || perf.DiskWriteIOPS != 75 {
		t.Errorf("IOPS=%v/%v, want 150/75", perf.DiskReadIOPS, perf.DiskWriteIOPS)
	}
}

func TestSetVMMetricBillingUnits(t *testing.T) {
	vm := &VMPoint{CPUMhz: 1000, NumCores: 2, MemorySizeGB: 8}
	perf := VMPerf{CPUUsage: 50, MemUsage: 25, DiskUsage: 1024, NetUsage: 100}
	SetVMMetric(vm, perf, 1000)

	wantCPU := 50.0 / 100.0 * 1000 * 2 * defaultBillingIntervalSec / 3600.0
	wantMem := 25.0 / 100.0 * 8 * 1000 * defaultBillingIntervalSec / 3600.0
	wantDisk := 1024.0 * defaultBillingIntervalSec / 3600.0 / 1000.0
	wantNet := 100.0 * defaultBillingIntervalSec / 3600.0

	if math.Abs(vm.CPUBilling-wantCPU) > 1e-6 {
		t.Errorf("CPUBilling=%v, want %v MHz*h", vm.CPUBilling, wantCPU)
	}
	if math.Abs(vm.MemBilling-wantMem) > 1e-6 {
		t.Errorf("MemBilling=%v, want %v MB*h", vm.MemBilling, wantMem)
	}
	if math.Abs(vm.DiskBilling-wantDisk) > 1e-9 {
		t.Errorf("DiskBilling=%v, want %v GB*h", vm.DiskBilling, wantDisk)
	}
	if math.Abs(vm.NetBilling-wantNet) > 1e-6 {
		t.Errorf("NetBilling=%v, want %v MB*h", vm.NetBilling, wantNet)
	}
}
