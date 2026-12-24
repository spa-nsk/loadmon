package scommetrics

import (
	"math"
	"testing"
	"time"

	"loadmon/models"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		object, counter string
		want            fieldKind
	}{
		{"Processor Information", "% Processor Time", fieldCPU},
		{"Memory", "% Memory Used", fieldRAMPercent},
		{"Memory", "Committed Bytes In Use", fieldRAMCommitted},
		{"LogicalDisk", "Disk Read Bytes/sec", fieldDiskReadBps},
		{"Network Adapter", "Bytes Received/sec", fieldNetInBps},
		{"Unknown Object", "Unknown Counter", fieldUnknown},
	}
	for _, c := range cases {
		if got := classify(c.object, c.counter); got != c.want {
			t.Errorf("classify(%q,%q)=%v, ожидали %v", c.object, c.counter, got, c.want)
		}
	}
}

func TestPreferDiskObject(t *testing.T) {
	withBoth := []sample{
		{object: "physicaldisk", kind: fieldDiskReadBps, value: 2},
		{object: "logicaldisk", kind: fieldDiskReadBps, value: 1},
	}
	got := preferDiskObject(withBoth)
	if len(got) != 1 || got[0].object != "logicaldisk" {
		t.Fatalf("при наличии LogicalDisk PhysicalDisk должен отбрасываться: %+v", got)
	}
	onlyPhysical := []sample{{object: "physicaldisk", value: 2}}
	if got := preferDiskObject(onlyPhysical); len(got) != 1 {
		t.Fatalf("без LogicalDisk PhysicalDisk должен остаться: %+v", got)
	}
}

func TestPickTotalOrAvgAndInstances(t *testing.T) {
	in := []sample{
		{kind: fieldCPU, instance: "0", value: 10},
		{kind: fieldCPU, instance: "1", value: 20},
	}
	if got, ok := pickTotalOrAvg(in, fieldCPU); !ok || got != 15 {
		t.Fatalf("среднее по экземплярам=%v, ok=%v", got, ok)
	}
	in = append(in, sample{kind: fieldCPU, instance: "_Total", value: 42})
	if got, ok := pickTotalOrAvg(in, fieldCPU); !ok || got != 42 {
		t.Fatalf("_Total должен иметь приоритет: %v", got)
	}
	if got := sumInstances(in, fieldCPU, nil); got != 30 {
		t.Fatalf("sumInstances должен исключать _Total и суммировать экземпляры: %v", got)
	}
	onlyTotal := []sample{{kind: fieldCPU, instance: "_Total", value: 7}}
	if got := sumInstances(onlyTotal, fieldCPU, nil); got != 7 {
		t.Fatalf("при отсутствии других экземпляров берётся _Total: %v", got)
	}
}

func TestWeightedLatency(t *testing.T) {
	in := []sample{
		{kind: fieldDiskReadSec, instance: "C:", value: 0.10},
		{kind: fieldDiskReadSec, instance: "D:", value: 0.20},
		{kind: fieldDiskReadBps, instance: "C:", value: 100},
		{kind: fieldDiskReadBps, instance: "D:", value: 300},
	}
	got := weightedLatency(in, fieldDiskReadSec, fieldDiskReadBps)
	want := (0.10*100 + 0.20*300) / 400.0
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("weightedLatency=%v, ожидали %v", got, want)
	}
	noRates := []sample{
		{kind: fieldDiskReadSec, instance: "C:", value: 0.10},
		{kind: fieldDiskReadSec, instance: "D:", value: 0.20},
	}
	if got := weightedLatency(noRates, fieldDiskReadSec, fieldDiskReadBps); math.Abs(got-0.15) > 1e-12 {
		t.Fatalf("без потоков должно быть простое среднее: %v", got)
	}
}

func TestBuildRow(t *testing.T) {
	at := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	values := []PerfValue{
		{ObjectName: "Processor Information", CounterName: "% Processor Time", InstanceName: "_Total", Last: 25, HasData: true},
		{ObjectName: "Memory", CounterName: "% Memory Used", InstanceName: "", Last: 40, HasData: true},
		{ObjectName: "LogicalDisk", CounterName: "Disk Read Bytes/sec", InstanceName: "C:", Last: 2_000_000, HasData: true},
		{ObjectName: "LogicalDisk", CounterName: "Avg Disk sec/Read", InstanceName: "C:", Last: 0.02, HasData: true},
		{ObjectName: "PhysicalDisk", CounterName: "Disk Read Bytes/sec", InstanceName: "0 C:", Last: 9_000_000, HasData: true},
		{ObjectName: "Network Adapter", CounterName: "Bytes Received/sec", InstanceName: "Ethernet", Last: 1_500_000, HasData: true},
		{ObjectName: "Network Adapter", CounterName: "Bytes Sent/sec", InstanceName: "Ethernet", Last: 500_000, HasData: true},
		{ObjectName: "Network Adapter", CounterName: "Bytes Received/sec", InstanceName: "Loopback", Last: 9_000_000, HasData: true},
		{ObjectName: "Unknown", CounterName: "Unknown", InstanceName: "", Last: 1, HasData: true},
		{ObjectName: "Processor Information", CounterName: "% Processor Time", InstanceName: "_Total", Last: 99, HasData: false},
	}
	row := buildRow(at, 42, "srv-01", values)
	if row == nil {
		t.Fatal("buildRow вернул nil для валидных данных")
	}
	if row.HostId != 42 || row.ServerName != "srv-01" || !row.CollectedAt.Equal(at) {
		t.Fatalf("метаданные строки: %+v", row)
	}
	if row.CPUUtilPercent != 25 || row.RAMUtilPercent != 40 {
		t.Fatalf("CPU/RAM=%v/%v", row.CPUUtilPercent, row.RAMUtilPercent)
	}
	if math.Abs(row.DiskReadMBps-2) > 1e-9 {
		t.Fatalf("DiskReadMBps=%v (PhysicalDisk должен быть отброшен)", row.DiskReadMBps)
	}
	if math.Abs(row.DiskReadLatencyMs-20) > 1e-9 {
		t.Fatalf("DiskReadLatencyMs=%v", row.DiskReadLatencyMs)
	}
	if math.Abs(row.NetRecvMBps-1.5) > 1e-9 || math.Abs(row.NetSentMBps-0.5) > 1e-9 {
		t.Fatalf("NetRecv/NetSent=%v/%v (Loopback должен быть отброшен)", row.NetRecvMBps, row.NetSentMBps)
	}
	if row.Source != models.MetricSourceSCOM {
		t.Fatalf("Source=%v", row.Source)
	}
	if buildRow(at, 42, "srv-01", []PerfValue{{HasData: false}}) != nil {
		t.Fatal("без пригодных данных buildRow должен вернуть nil")
	}
}

func TestClampPercent(t *testing.T) {
	for _, tc := range []struct{ in, want float64 }{{-5, 0}, {0, 0}, {50, 50}, {100, 100}, {105, 100}} {
		if got := clampPercent(tc.in); got != tc.want {
			t.Errorf("clampPercent(%v)=%v, ожидали %v", tc.in, got, tc.want)
		}
	}
}
