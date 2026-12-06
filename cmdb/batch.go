package cmdb

import (
	"github.com/beego/beego/v2/client/orm"
)

// insertChunks вставляет строки через InsertMulti чанками (4.3, 2026-12-06).
// Beego InsertMulti принимает срез указателей на модель; чанк ограничивает
// размер одного INSERT (и число параметров у SQLite).
func insertChunks[T any](o orm.Ormer, rows []*T, chunk int) error {
	if len(rows) == 0 {
		return nil
	}
	if chunk <= 0 {
		chunk = 500
	}
	for start := 0; start < len(rows); start += chunk {
		end := start + chunk
		if end > len(rows) {
			end = len(rows)
		}
		if _, err := o.InsertMulti(len(rows[start:end]), rows[start:end]); err != nil {
			return err
		}
	}
	return nil
}
