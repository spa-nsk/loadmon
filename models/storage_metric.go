package models

import (
	"context"
	"fmt"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

// StorageMetric — поминутный снимок метрик СХД (детальное хранение 3 суток).
type StorageMetric struct {
	Id               int64     `form:"Id" orm:"auto;pk"`
	StorageSystemsId int64     `form:"StorageSystemsId" orm:"index"`
	CollectedAt      time.Time `form:"CollectedAt" orm:"type(datetime);index"`
	ShortName        string    `form:"ShortName" orm:"size(64);index"`

	CPUUtilPercent float64 `form:"CPUUtilPercent" orm:"digits(10);decimals(4)"`
	UsedPercent    float64 `form:"UsedPercent" orm:"digits(10);decimals(4)"`
	ReadIOPS       float64 `form:"ReadIOPS" orm:"digits(16);decimals(4)"`
	WriteIOPS      float64 `form:"WriteIOPS" orm:"digits(16);decimals(4)"`
	TotalIOPS      float64 `form:"TotalIOPS" orm:"digits(16);decimals(4)"`
	ReadMBps       float64 `form:"ReadMBps" orm:"digits(16);decimals(6)"`
	WriteMBps      float64 `form:"WriteMBps" orm:"digits(16);decimals(6)"`
	ReadLatencyMs  float64 `form:"ReadLatencyMs" orm:"digits(16);decimals(6)"`
	WriteLatencyMs float64 `form:"WriteLatencyMs" orm:"digits(16);decimals(6)"`

	// PollOK/PollError (2026-09-03) - отличают "реальный ноль" от "опрос
	// метрики не удался": раньше при сбое отдельного KPI-запроса
	// (cmdb.collectStorageMetricForSystem) поле просто оставалось нулевым
	// без единой пометки - min/avg в суточной агрегации
	// (cmdb.SaveStorageMetricRecord) искажались фантомными нулями от
	// сбойных опросов, неотличимыми от настоящего нуля IOPS/латентности.
	// PollOK=false - хотя бы один запрос метрики к СХД в этом цикле не
	// удался (см. PollError - через ";" перечислены названия несобранных
	// метрик/причина). Пустой PollError при PollOK=true для источников без
	// живого API метрик (VNX CLI) означает "опрос не выполнялся, доступна
	// только статическая UsedPercent из справочника СХД" - это НЕ ошибка.
	PollOK    bool   `form:"PollOK"`
	PollError string `form:"PollError" orm:"size(512)"`
}

func (m *StorageMetric) TableName() string { return "storage_metric" }

func (m *StorageMetric) TableUnique() [][]string {
	return [][]string{{"StorageSystemsId", "CollectedAt"}}
}

// TableIndex() намеренно не объявлен: у StorageSystemsId/CollectedAt/ShortName
// уже стоит тег `orm:"...;index"` на самом поле (см. выше) - если ещё и
// продублировать те же одиночные колонки здесь, beego сгенерирует для
// каждой из них по два одинаковых индекса с одним именем
// (`storage_metric_collected_at` и т.п.), и на "чистой" базе (где таблицы
// ещё нет) RunSyncdb попытается создать оба - второй CREATE INDEX упадёт с
// "index ... already exists", а beego (rtOnError=true) на этом ПОЛНОСТЬЮ
// прерывает RunSyncdb, не доходя до остальных зарегистрированных моделей -
// именно это вызывало "index storage_metric_collected_at already exists"
// при первом запуске синхронизации новой (default-add) базы. См. CHANGELOG.

// ReplaceStorageMetrics записывает снимки за минуту, заменяя существующие.
//
// 2026-12-06 (4.3): UPSERT (INSERT ... ON CONFLICT DO UPDATE) чанками вместо
// DELETE по каждой строке + InsertMulti - меньше запросов и нет окна
// «удалили, но не вставили».
func ReplaceStorageMetrics(ctx context.Context, rows []*StorageMetric) error {
	if len(rows) == 0 {
		return nil
	}
	columns := []string{
		"storage_systems_id", "collected_at", "short_name",
		"c_p_u_util_percent", "used_percent",
		"read_i_o_p_s", "write_i_o_p_s", "total_i_o_p_s",
		"read_m_bps", "write_m_bps",
		"read_latency_ms", "write_latency_ms",
		"poll_o_k", "poll_error",
	}
	conflict := []string{"storage_systems_id", "collected_at"}
	update := []string{
		"short_name", "c_p_u_util_percent", "used_percent",
		"read_i_o_p_s", "write_i_o_p_s", "total_i_o_p_s",
		"read_m_bps", "write_m_bps",
		"read_latency_ms", "write_latency_ms",
		"poll_o_k", "poll_error",
	}
	values := make([][]any, 0, len(rows))
	for _, row := range rows {
		if row.StorageSystemsId <= 0 {
			return fmt.Errorf("models: StorageMetric.StorageSystemsId is required")
		}
		// PollError - varchar(512): длинный текст ошибки (например,
		// перечень всех неудавшихся пачек real-time запросов Unity)
		// ронял вставку ВСЕЙ пачки строк за минуту ("pq: value too long
		// for type character varying(512)", 2026-10-02) - обрезаем.
		row.PollError = TruncateRunes(row.PollError, StoragePollErrorMaxLen)
		values = append(values, []any{
			row.StorageSystemsId, row.CollectedAt, row.ShortName,
			row.CPUUtilPercent, row.UsedPercent,
			row.ReadIOPS, row.WriteIOPS, row.TotalIOPS,
			row.ReadMBps, row.WriteMBps,
			row.ReadLatencyMs, row.WriteLatencyMs,
			row.PollOK, row.PollError,
		})
	}
	return UpsertRows(ctx, orm.NewOrm(), "storage_metric", columns, conflict, update, values)
}

// StoragePollErrorMaxLen - размер колонки storage_metric.poll_error (size(512)).
const StoragePollErrorMaxLen = 512

// TruncateRunes обрезает строку до max символов (не байт - PostgreSQL varchar(n)
// считает символы), добавляя "…" в конце, если обрезка была.
func TruncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max || max <= 0 {
		return s
	}
	return string(r[:max-1]) + "…"
}
