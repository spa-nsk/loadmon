package cmdb

import (
	"testing"
	"time"

	models "loadmon/models"
)

func TestAggregateStorageLunMetricRecord(t *testing.T) {
	at := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	samples := []*models.StorageLunMetric{
		{CollectedAt: at, ReadIOPS: 10, WriteIOPS: 20, TotalIOPS: 30, ReadMBps: 1.5, WriteMBps: 2.5, ReadLatencyMs: 0.5, WriteLatencyMs: 1.0},
		{CollectedAt: at.Add(time.Minute), ReadIOPS: 30, WriteIOPS: 10, TotalIOPS: 40, ReadMBps: 3.5, WriteMBps: 1.5, ReadLatencyMs: 1.5, WriteLatencyMs: 0.5},
	}
	rec := aggregateStorageLunMetricRecord(1, "lun-1", samples)
	if rec.PerfCount != 2 || rec.ReadIOPSAverage != 20 || rec.ReadIOPSMaximum != 30 || rec.ReadIOPSMinimum != 10 {
		t.Errorf("ReadIOPS: avg=%v max=%v min=%v", rec.ReadIOPSAverage, rec.ReadIOPSMaximum, rec.ReadIOPSMinimum)
	}
	if rec.WriteMBpsMaximum != 2.5 || rec.WriteMBpsMinimum != 1.5 || rec.WriteLatencyMsMaximum != 1.0 || rec.WriteLatencyMsMinimum != 0.5 {
		t.Errorf("Write/Latency: %+v", rec)
	}
	if rec.ReadIOPSMaximumTime != at.Add(time.Minute) || rec.ReadIOPSMinimumTime != at {
		t.Errorf("времена экстремумов: max=%v min=%v", rec.ReadIOPSMaximumTime, rec.ReadIOPSMinimumTime)
	}
}
