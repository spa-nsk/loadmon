package models

import (
	"strings"
	"testing"
)

// TestBuildUpsertSQL проверяет форму INSERT ... ON CONFLICT ... DO UPDATE,
// общую для PostgreSQL и SQLite (4.3).
func TestBuildUpsertSQL(t *testing.T) {
	sql := buildUpsertSQL("storage_metric",
		[]string{"storage_systems_id", "collected_at", "used_percent"},
		[]string{"storage_systems_id", "collected_at"},
		[]string{"used_percent"}, 2)
	for _, want := range []string{
		"INSERT INTO storage_metric (storage_systems_id, collected_at, used_percent) VALUES (?,?,?), (?,?,?)",
		"ON CONFLICT (storage_systems_id, collected_at)",
		"DO UPDATE SET used_percent = excluded.used_percent",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("SQL %q не содержит %q", sql, want)
		}
	}
}

// TestUpsertChunkSize: PostgreSQL - сотни строк в чанке (4.3: 500-1000),
// SQLite - меньше из-за лимита параметров, и всегда хотя бы 1.
func TestUpsertChunkSize(t *testing.T) {
	old := DBDriverName
	defer func() { DBDriverName = old }()

	DBDriverName = "postgres"
	if got := upsertChunkSize(14); got != 500 {
		t.Errorf("postgres 14 колонок: %d, ожидалось 500", got)
	}
	if got := upsertChunkSize(4); got != 500 {
		t.Errorf("postgres 4 колонки: %d, ожидалось 500", got)
	}

	DBDriverName = "sqlite3"
	if got := upsertChunkSize(14); got != 40 {
		t.Errorf("sqlite 14 колонок: %d, ожидалось 40", got)
	}
	if got := upsertChunkSize(50); got != 18 {
		t.Errorf("sqlite 50 колонок: %d, ожидалось 18", got)
	}

	if got := upsertChunkSize(0); got != 1 {
		t.Errorf("0 колонок: %d, ожидалось 1", got)
	}
}
