package cmdb

import "testing"

// TestOneViewBatchSize: размер батча OneView из app2.json (0 -> 20, максимум
// 100), 2026-12-06 (4.3).
func TestOneViewBatchSize(t *testing.T) {
	old := OneViewCommitBatch
	defer func() { OneViewCommitBatch = old }()

	OneViewCommitBatch = 0
	if got := oneViewBatchSize(); got != 20 {
		t.Errorf("по умолчанию: %d, ожидалось 20", got)
	}
	OneViewCommitBatch = -5
	if got := oneViewBatchSize(); got != 20 {
		t.Errorf("отрицательное: %d, ожидалось 20", got)
	}
	OneViewCommitBatch = 7
	if got := oneViewBatchSize(); got != 7 {
		t.Errorf("7: %d, ожидалось 7", got)
	}
	OneViewCommitBatch = 500
	if got := oneViewBatchSize(); got != 100 {
		t.Errorf("максимум: %d, ожидалось 100", got)
	}
}

// TestOneViewSavepointName проверяет имя savepoint (валидный SQL-идентификатор).
func TestOneViewSavepointName(t *testing.T) {
	if got := oneViewSavepointName(7); got != "ov_srv_7" {
		t.Errorf("oneViewSavepointName(7) = %q", got)
	}
}
