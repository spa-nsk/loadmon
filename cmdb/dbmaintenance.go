package cmdb

import (
	"fmt"
	"log"

	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
)

// HotMetricTables - таблицы с поминутными метриками, для которых
// настраивается autovacuum (4.3, 2026-12-06). Delete+insert и поминутная
// вставка дают много мёртвых строк; дефолтный autovacuum (scale_factor=0.2)
// на больших таблицах срабатывает слишком редко.
var HotMetricTables = []string{
	"vm_perf",
	"server_metric",
	"storage_metric",
	"server_power_metric",
	"storage_power_metric",
}

// TuneHotTables настраивает autovacuum на «горячих» таблицах метрик.
// Выполняется только на PostgreSQL; ошибки отдельных таблиц логируются и не
// прерывают старт (таблицы может ещё не быть - RunSyncdb создаст её позже).
func TuneHotTables() {
	if models.DBDriverName != "postgres" {
		return
	}
	o := orm.NewOrm()
	for _, table := range HotMetricTables {
		sql := fmt.Sprintf(
			"ALTER TABLE IF EXISTS %s SET (autovacuum_vacuum_scale_factor = 0.02, autovacuum_analyze_scale_factor = 0.01, autovacuum_vacuum_cost_limit = 2000)",
			table)
		if _, err := o.Raw(sql).Exec(); err != nil {
			log.Printf("cmdb.TuneHotTables(%s): %v", table, err)
			continue
		}
	}
	log.Println("cmdb.TuneHotTables: autovacuum настроен для", len(HotMetricTables), "таблиц метрик")
}
