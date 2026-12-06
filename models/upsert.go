package models

import (
	"context"
	"fmt"
	"strings"

	"github.com/beego/beego/v2/client/orm"
)

// DBDriverName - драйвер текущей БД ("postgres" или "sqlite3"), выставляется
// config.DBInit. Нужен, чтобы выбирать безопасный размер пакета параметров
// для UPSERT: у sqlite исторически ограничение на число параметров в одном
// запросе, у PostgreSQL - 65535.
var DBDriverName = "postgres"

// SetDBDriverName запоминает драйвер БД (вызывается из config.DBInit).
func SetDBDriverName(name string) {
	if name != "" {
		DBDriverName = name
	}
}

// upsertChunkSize подбирает число строк в одном INSERT ... ON CONFLICT так,
// чтобы не превысить лимит параметров драйвера, но оставаться в диапазоне
// «сотни строк» для PostgreSQL (4.3: чанки 500-1000, одна транзакция на чанк).
func upsertChunkSize(columns int) int {
	if columns <= 0 {
		return 1
	}
	limit := 500
	maxParams := 60000
	if DBDriverName == "sqlite3" {
		limit = 40
		maxParams = 900
	}
	if n := maxParams / columns; n < limit {
		limit = n
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 1000 {
		limit = 1000
	}
	return limit
}

// buildUpsertSQL строит многострочный INSERT ... ON CONFLICT ... DO UPDATE.
// Синтаксис одинаков для PostgreSQL и современного SQLite (ON CONFLICT +
// excluded.*), поэтому отдельная ветка для sqlite не нужна.
func buildUpsertSQL(table string, columns, conflictCols, updateCols []string, rows int) string {
	one := "(" + strings.TrimSuffix(strings.Repeat("?,", len(columns)), ",") + ")"
	placeholders := make([]string, rows)
	for i := range placeholders {
		placeholders[i] = one
	}
	upd := make([]string, 0, len(updateCols))
	for _, c := range updateCols {
		upd = append(upd, c+" = excluded."+c)
	}
	return fmt.Sprintf("INSERT INTO %s (%s) VALUES %s ON CONFLICT (%s) DO UPDATE SET %s",
		table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
		strings.Join(conflictCols, ", "),
		strings.Join(upd, ", "))
}

// UpsertRows записывает values в table с UPSERT по conflictCols: существующие
// строки обновляются (updateCols), новые вставляются. Одна транзакция на
// чанк; при временных ошибках PostgreSQL (deadlock/serialization) пакет
// повторяется целиком (RetryDB).
//
// Заменяет прежнюю схему «DELETE по каждой строке + InsertMulti» в
// Replace* для метрик: меньше запросов, нет окна «удалили, но не вставили»,
// нет раздувания таблиц от delete+insert (4.3, 2026-12-06).
func UpsertRows(ctx context.Context, o orm.Ormer, table string, columns, conflictCols, updateCols []string, values [][]any) error {
	if len(values) == 0 {
		return nil
	}
	if len(columns) == 0 || len(conflictCols) == 0 {
		return fmt.Errorf("models.UpsertRows(%s): не заданы колонки/ключ конфликта", table)
	}
	chunk := upsertChunkSize(len(columns))
	return RetryDB(4, func() error {
		for start := 0; start < len(values); start += chunk {
			end := start + chunk
			if end > len(values) {
				end = len(values)
			}
			batch := values[start:end]
			args := make([]any, 0, len(batch)*len(columns))
			for _, row := range batch {
				if len(row) != len(columns) {
					return fmt.Errorf("models.UpsertRows(%s): строка содержит %d значений, ожидалось %d", table, len(row), len(columns))
				}
				args = append(args, row...)
			}
			sql := buildUpsertSQL(table, columns, conflictCols, updateCols, len(batch))
			err := o.DoTxWithCtx(ctx, func(ctx context.Context, tx orm.TxOrmer) error {
				_, err := tx.Raw(sql, args...).Exec()
				return err
			})
			if err != nil {
				return fmt.Errorf("models.UpsertRows(%s): %w", table, err)
			}
		}
		return nil
	})
}
