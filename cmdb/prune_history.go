package cmdb

import (
	"fmt"
	"log"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

// HistoryRetentionYears — срок хранения исторических данных для режима
// обрезки metrics_saver --prune.
const HistoryRetentionYears = 1

// historyPruneBatchSize — размер порции удаления строк.
const historyPruneBatchSize = 1000

// historyPruneTargets — исторические/метрические/журнальные таблицы, которые
// обрезаются в режиме metrics_saver --prune. Текущие справочники и текущее
// состояние (серверы, оборудование, справка, активные алармы и т.п.) не
// перечислены и не затрагиваются. Список соответствует SQL-скрипту
// sql/prune_history_to_year.sql (кроме календарного года там используется
// скользящий срок 1 год от текущего момента).
var historyPruneTargets = []struct {
	Table  string
	Column string
}{
	{"blade_power_record", "date"},
	{"cluster_perf", "start"},
	{"cluster_record", "date"},
	{"datastore_perf", "start"},
	{"hardware_event_log", "time"},
	{"host_perf", "start"},
	{"host_record", "date"},
	{"insight_vm_perf", "time"},
	{"itilium_import_log", "time"},
	{"rack_power_record", "date"},
	{"report", "time"},
	{"server_metric", "collected_at"},
	{"server_metric_record", "date"},
	{"server_ownership_history", "date"},
	{"server_perf_zabbix", "date"},
	{"server_power_metric", "collected_at"},
	{"server_power_record", "date"},
	{"server_spr_event_log", "time"},
	{"site_power_record", "date"},
	{"storage_event_log", "time"},
	{"storage_lun_metric", "collected_at"},
	{"storage_lun_metric_record", "date"},
	{"storage_metric", "collected_at"},
	{"storage_metric_record", "date"},
	{"storage_power_metric", "collected_at"},
	{"storage_power_record", "date"},
	{"userlog", "time"},
	{"vcenter_alarm_event", "time"},
	{"vm_perf", "start"},
	{"vm_record", "date"},
	{"zabbix_item", "clock"},
}

// HistoryPruneResult — итог по одной таблице (для лога/тестов).
type HistoryPruneResult struct {
	Table   string
	Deleted int64
}

// PruneHistory удаляет исторические записи старше HistoryRetentionYears
// (1 год) из historyPruneTargets порциями по historyPruneBatchSize (1000)
// строк. Текущие справочники и текущее состояние не удаляются.
func PruneHistory() []HistoryPruneResult {
	// Как и в SQL-скрипте, границы срока считаем по московскому времени.
	moscow := time.FixedZone("MSK", 3*60*60)
	cutoff := time.Now().In(moscow).AddDate(-HistoryRetentionYears, 0, 0)
	return pruneHistoryBefore(cutoff, historyPruneBatchSize)
}

// pruneHistoryBefore — внутренняя реализация с явным cutoff и размером
// порции (вынесена для проверки и повторного использования).
func pruneHistoryBefore(cutoff time.Time, batchSize int) []HistoryPruneResult {
	if batchSize <= 0 {
		batchSize = historyPruneBatchSize
	}
	o := orm.NewOrm()
	log.Printf("cmdb.PruneHistory: удаление записей старше %s (порциями по %d)",
		cutoff.Format(time.RFC3339), batchSize)

	results := make([]HistoryPruneResult, 0, len(historyPruneTargets))
	for _, target := range historyPruneTargets {
		total := int64(0)
		for {
			query := fmt.Sprintf(
				"DELETE FROM %s WHERE id IN (SELECT id FROM %s WHERE %s IS NULL OR %s < ? LIMIT %d)",
				target.Table, target.Table, target.Column, target.Column, batchSize)
			res, err := o.Raw(query, cutoff).Exec()
			if err != nil {
				log.Printf("cmdb.PruneHistory: %s: ошибка удаления: %v", target.Table, err)
				break
			}
			n, _ := res.RowsAffected()
			total += n
			if n == 0 {
				break
			}
		}
		results = append(results, HistoryPruneResult{Table: target.Table, Deleted: total})
		log.Printf("cmdb.PruneHistory: %s: удалено %d строк", target.Table, total)
	}
	return results
}
