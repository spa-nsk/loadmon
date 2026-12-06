package models

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/mattn/go-sqlite3"
)

var (
	upsertDBOnce sync.Once
	upsertDBErr  error
)

// setupUpsertDB поднимает in-memory sqlite с четырьмя таблицами метрик
// (один раз на пакет: alias "default" повторно регистрировать нельзя).
func setupUpsertDB(t *testing.T) {
	t.Helper()
	oldDriver := DBDriverName
	DBDriverName = "sqlite3"
	t.Cleanup(func() { DBDriverName = oldDriver })

	upsertDBOnce.Do(func() {
		upsertDBErr = orm.RegisterDataBase("default", "sqlite3", "file:upserttest?mode=memory&cache=shared")
		if upsertDBErr != nil {
			return
		}
		orm.RegisterModel(new(ServerMetric), new(StorageMetric), new(ServerPowerMetric), new(StoragePowerMetric))
		upsertDBErr = orm.RunSyncdb("default", true, false)
	})
	if upsertDBErr != nil {
		t.Fatalf("подготовка БД: %v", upsertDBErr)
	}
}

// TestReplaceMetricsUpsert: повторная запись того же (Source, HostId,
// CollectedAt) обновляет строку, а не дублирует её.
func TestReplaceMetricsUpsert(t *testing.T) {
	setupUpsertDB(t)
	ctx := context.Background()
	ts := time.Date(2026, 12, 6, 10, 0, 0, 0, time.Local)

	row := &ServerMetric{Source: 0, HostId: 1, CollectedAt: ts, ServerName: "srv", CPUUtilPercent: 10}
	if err := ReplaceMetrics(ctx, []*ServerMetric{row}); err != nil {
		t.Fatalf("первая запись: %v", err)
	}
	row.CPUUtilPercent = 20
	if err := ReplaceMetrics(ctx, []*ServerMetric{row}); err != nil {
		t.Fatalf("повторная запись: %v", err)
	}
	var got []ServerMetric
	if _, err := orm.NewOrm().QueryTable(new(ServerMetric)).All(&got); err != nil {
		t.Fatalf("чтение: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("строк %d, ожидалось 1 (UPSERT)", len(got))
	}
	if got[0].CPUUtilPercent != 20 {
		t.Fatalf("CPUUtilPercent=%v, ожидалось 20", got[0].CPUUtilPercent)
	}
}

// TestUpsertColumnsMatchSchema: «сырые» списки колонок в Replace* должны
// совпадать с реальными именами, которые beego ORM генерирует для модели
// (у StorageMetric это, например, c_p_u_util_percent/read_i_o_p_s/poll_o_k -
// без явных column-тегов). Иначе UPSERT упадёт на "no column named ...".
func TestUpsertColumnsMatchSchema(t *testing.T) {
	setupUpsertDB(t)
	o := orm.NewOrm()
	checks := map[string][]string{
		"server_metric": {
			"source", "host_id", "collected_at", "server_name",
			"cpu_util_percent", "ram_util_percent",
			"disk_read_mbps", "disk_write_mbps",
			"disk_read_latency_ms", "disk_write_latency_ms",
			"disk_read_queue", "disk_write_queue",
			"net_recv_mbps", "net_sent_mbps",
		},
		"storage_metric": {
			"storage_systems_id", "collected_at", "short_name",
			"c_p_u_util_percent", "used_percent",
			"read_i_o_p_s", "write_i_o_p_s", "total_i_o_p_s",
			"read_m_bps", "write_m_bps",
			"read_latency_ms", "write_latency_ms",
			"poll_o_k", "poll_error",
		},
		"server_power_metric":  {"server_id", "collected_at", "host_name", "watts"},
		"storage_power_metric": {"storage_systems_id", "collected_at", "watts"},
	}
	for table, cols := range checks {
		var rows []orm.Params
		if _, err := o.Raw("pragma table_info(" + table + ")").Values(&rows); err != nil {
			t.Errorf("%s: pragma: %v", table, err)
			continue
		}
		have := make(map[string]bool, len(rows))
		for _, r := range rows {
			have[fmt.Sprint(r["name"])] = true
		}
		for _, c := range cols {
			if !have[c] {
				t.Errorf("%s: в схеме нет колонки %q (есть: %v)", table, c, have)
			}
		}
	}
}

// TestReplaceMetricTablesUpsert: UPSERT для storage/питания и разбиение на
// чанки sqlite (100 строк при лимите 40) не теряет и не дублирует данные.
func TestReplaceMetricTablesUpsert(t *testing.T) {
	setupUpsertDB(t)
	ctx := context.Background()
	ts := time.Date(2026, 12, 6, 10, 0, 0, 0, time.Local)

	sm := make([]*StorageMetric, 0, 100)
	for i := int64(1); i <= 100; i++ {
		sm = append(sm, &StorageMetric{
			StorageSystemsId: i, CollectedAt: ts,
			ShortName: fmt.Sprintf("st%02d", i), UsedPercent: 50, PollOK: true,
		})
	}
	if err := ReplaceStorageMetrics(ctx, sm); err != nil {
		t.Fatalf("storage upsert: %v", err)
	}
	if err := ReplaceStorageMetrics(ctx, sm); err != nil {
		t.Fatalf("storage upsert повтор: %v", err)
	}
	var cnt int64
	if n, err := orm.NewOrm().QueryTable(new(StorageMetric)).Count(); err != nil {
		t.Fatalf("count storage: %v", err)
	} else {
		cnt = n
	}
	if cnt != 100 {
		t.Fatalf("storage_metric строк %d, ожидалось 100", cnt)
	}

	if err := ReplaceServerPower(ctx, []*ServerPowerMetric{{ServerId: 1, CollectedAt: ts, Watts: 100}}); err != nil {
		t.Fatalf("server power upsert: %v", err)
	}
	if err := ReplaceServerPower(ctx, []*ServerPowerMetric{{ServerId: 1, CollectedAt: ts, Watts: 200}}); err != nil {
		t.Fatalf("server power upsert повтор: %v", err)
	}
	var sp []ServerPowerMetric
	if _, err := orm.NewOrm().QueryTable(new(ServerPowerMetric)).All(&sp); err != nil {
		t.Fatalf("чтение server power: %v", err)
	}
	if len(sp) != 1 || sp[0].Watts != 200 {
		t.Fatalf("server_power_metric: %d строк, watts=%v (ожидалось 1/200)", len(sp), sp)
	}

	if err := ReplaceStoragePower(ctx, []*StoragePowerMetric{{StorageSystemsId: 1, CollectedAt: ts, Watts: 10}}); err != nil {
		t.Fatalf("storage power upsert: %v", err)
	}
	if err := ReplaceStoragePower(ctx, []*StoragePowerMetric{{StorageSystemsId: 1, CollectedAt: ts, Watts: 20}}); err != nil {
		t.Fatalf("storage power upsert повтор: %v", err)
	}
	var stp []StoragePowerMetric
	if _, err := orm.NewOrm().QueryTable(new(StoragePowerMetric)).All(&stp); err != nil {
		t.Fatalf("чтение storage power: %v", err)
	}
	if len(stp) != 1 || stp[0].Watts != 20 {
		t.Fatalf("storage_power_metric: %d строк, watts=%v (ожидалось 1/20)", len(stp), stp)
	}
}
