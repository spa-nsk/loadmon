package models

import (
	"context"
	"fmt"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

// StorageLunMetric — поминутный снимок метрик отдельного LUN/тома СХД.
// Хранится отдельно от StorageMetric (там только одна строка на СХД):
// у одного массива может быть много LUN. Сырые строки чистятся по тому же
// сроку, что и storage_metric.
type StorageLunMetric struct {
	Id               int64     `form:"Id" orm:"auto;pk"`
	StorageSystemsId int64     `form:"StorageSystemsId" orm:"index"`
	VendorLunId      string    `form:"VendorLunId" orm:"size(128);index"`
	LunName          string    `form:"LunName" orm:"size(255);index"`
	UID              string    `form:"UID" orm:"size(128);index"`
	ShortName        string    `form:"ShortName" orm:"size(64);index"`
	CollectedAt      time.Time `form:"CollectedAt" orm:"type(datetime);index"`

	ReadIOPS       float64 `form:"ReadIOPS" orm:"digits(16);decimals(4)"`
	WriteIOPS      float64 `form:"WriteIOPS" orm:"digits(16);decimals(4)"`
	TotalIOPS      float64 `form:"TotalIOPS" orm:"digits(16);decimals(4)"`
	ReadMBps       float64 `form:"ReadMBps" orm:"digits(16);decimals(6)"`
	WriteMBps      float64 `form:"WriteMBps" orm:"digits(16);decimals(6)"`
	ReadLatencyMs  float64 `form:"ReadLatencyMs" orm:"digits(16);decimals(6)"`
	WriteLatencyMs float64 `form:"WriteLatencyMs" orm:"digits(16);decimals(6)"`
	PollOK         bool    `form:"PollOK"`
	PollError      string  `form:"PollError" orm:"size(512)"`
}

func (m *StorageLunMetric) TableName() string { return "storage_lun_metric" }

func (m *StorageLunMetric) TableUnique() [][]string {
	return [][]string{{"StorageSystemsId", "VendorLunId", "CollectedAt"}}
}

// ReplaceStorageLunMetrics записывает снимки метрик LUN за один цикл опроса.
func ReplaceStorageLunMetrics(ctx context.Context, rows []*StorageLunMetric) error {
	if len(rows) == 0 {
		return nil
	}
	columns := []string{
		"storage_systems_id", "vendor_lun_id", "lun_name", "u_i_d", "short_name", "collected_at",
		"read_i_o_p_s", "write_i_o_p_s", "total_i_o_p_s", "read_m_bps", "write_m_bps",
		"read_latency_ms", "write_latency_ms", "poll_o_k", "poll_error",
	}
	conflict := []string{"storage_systems_id", "vendor_lun_id", "collected_at"}
	update := []string{
		"lun_name", "u_i_d", "short_name",
		"read_i_o_p_s", "write_i_o_p_s", "total_i_o_p_s", "read_m_bps", "write_m_bps",
		"read_latency_ms", "write_latency_ms", "poll_o_k", "poll_error",
	}
	values := make([][]any, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		if row.StorageSystemsId <= 0 {
			return fmt.Errorf("models: StorageLunMetric.StorageSystemsId is required")
		}
		if row.VendorLunId == "" {
			row.VendorLunId = row.LunName
		}
		if row.VendorLunId == "" {
			continue
		}
		row.PollError = TruncateRunes(row.PollError, StoragePollErrorMaxLen)
		values = append(values, []any{
			row.StorageSystemsId, row.VendorLunId, row.LunName, row.UID, row.ShortName, row.CollectedAt,
			row.ReadIOPS, row.WriteIOPS, row.TotalIOPS, row.ReadMBps, row.WriteMBps,
			row.ReadLatencyMs, row.WriteLatencyMs, row.PollOK, row.PollError,
		})
	}
	if len(values) == 0 {
		return nil
	}
	return UpsertRows(ctx, orm.NewOrm(), "storage_lun_metric", columns, conflict, update, values)
}
