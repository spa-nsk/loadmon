package cmdb

import (
	"testing"
	"time"

	models "loadmon/models"

	"github.com/lovi-cloud/go-dorado-sdk/dorado"
)

// TestHuaweiLunRowFromEntries — отдельный тест разбора per-LUN метрик
// Huawei Dorado/OceanStor: cur_statistic_data по объекту TYPE=LUN (11)
// должен раскладываться в нормализованную строку storage_lun_metric с
// переводом задержек us -> ms и разнесением чтения/записи.
func TestHuaweiLunRowFromEntries(t *testing.T) {
	shd := &models.StorageSystems{Id: 7, ShortName: "DORADO-01"}
	lun := dorado.LUN{ID: 42, NAME: "LUN_APP_01", WWN: "naa.600601602b4045005dad035b49f9201a"}
	at := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	entries := []dorado.CurStatisticDataEntry{{
		UUID:       "11:42",
		DataIDList: "23,25,26,28,384,385",
		DataList:   "100.5,200,300.25,400,5000,7000",
	}}
	row := huaweiLunRowFromEntries(shd, at, lun, entries)
	if row == nil {
		t.Fatal("ожидалась строка метрик LUN, получен nil")
	}
	if row.StorageSystemsId != 7 || row.VendorLunId != "42" || row.LunName != "LUN_APP_01" {
		t.Errorf("идентификация LUN: %+v", row)
	}
	if row.ReadIOPS != 200 || row.WriteIOPS != 400 || row.TotalIOPS != 600 {
		t.Errorf("IOPS: read=%v write=%v total=%v", row.ReadIOPS, row.WriteIOPS, row.TotalIOPS)
	}
	if row.ReadMBps != 100.5 || row.WriteMBps != 300.25 {
		t.Errorf("пропускная способность: read=%v write=%v", row.ReadMBps, row.WriteMBps)
	}
	if row.ReadLatencyMs != 5 || row.WriteLatencyMs != 7 {
		t.Errorf("задержки (us->ms): read=%v write=%v", row.ReadLatencyMs, row.WriteLatencyMs)
	}
	if row.UID != "NAA.600601602B4045005DAD035B49F9201A" {
		t.Errorf("UID LUN: %q", row.UID)
	}
	if row.CollectedAt != at || !row.PollOK {
		t.Errorf("служебные поля: collectedAt=%v pollOK=%v", row.CollectedAt, row.PollOK)
	}
	if got := huaweiLunRowFromEntries(shd, at, lun, nil); got != nil {
		t.Errorf("без показателей ожидался nil, получено %+v", got)
	}
}
