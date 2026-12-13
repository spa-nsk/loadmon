package main

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"loadmon/config"
)

// newTestDB создаёт минимальную схему, которой достаточно проверкам
// идентификаторов/дат/сирот/покрытия. Полная схема loadmon здесь не нужна.
func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	stmts := []string{
		`CREATE TABLE cluster_spr_records (id INTEGER PRIMARY KEY, name TEXT)`,
		`CREATE TABLE cluster_record (id INTEGER PRIMARY KEY, cluster_id INTEGER, date TIMESTAMP, name TEXT)`,
		`CREATE TABLE host_record (id INTEGER PRIMARY KEY, cluster_id INTEGER, date TIMESTAMP, name TEXT)`,
		`CREATE TABLE vm_record (id INTEGER PRIMARY KEY, cluster_id INTEGER, v_m_spr_id INTEGER, date TIMESTAMP, vm_name TEXT)`,
		`CREATE TABLE cluster_perf (id INTEGER PRIMARY KEY, cluster_id INTEGER, start TIMESTAMP)`,
		`CREATE TABLE vm_perf (id INTEGER PRIMARY KEY, v_m_id INTEGER, start TIMESTAMP)`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("схема: %v\n%s", err, q)
		}
	}
	return db
}

func setSQLiteDriver() {
	// check-функции используют rebind(), который по DriverName выбирает ?/$N.
	config.ConfigData.DriverName = "sqlite3"
}

func findCheck(t *testing.T, checks []checkResult, substr string) checkResult {
	t.Helper()
	for _, c := range checks {
		if strings.Contains(c.Name, substr) {
			return c
		}
	}
	t.Fatalf("проверка %q не найдена", substr)
	return checkResult{}
}

// TestCheckDateShiftDetectsNextDay — главный сценарий: vm_record записан после
// полуночи, а cluster_record того же прогона — предыдущим днём.
func TestCheckDateShiftDetectsNextDay(t *testing.T) {
	setSQLiteDriver()
	db := newTestDB(t)
	ctx := context.Background()

	clDate := time.Date(2026, 12, 12, 23, 59, 59, 0, time.Local)
	vmDate := time.Date(2026, 12, 13, 0, 30, 0, 0, time.Local)
	if _, err := db.Exec(`INSERT INTO cluster_record (id, cluster_id, date, name) VALUES (1, 7, ?, 'CL-1')`, clDate); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO vm_record (id, cluster_id, v_m_spr_id, date, vm_name) VALUES (1, 1, 10, ?, 'VM-1')`, vmDate); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO host_record (id, cluster_id, date, name) VALUES (1, 1, ?, 'HOST-1')`, clDate); err != nil {
		t.Fatal(err)
	}

	checks := checkDateShift(ctx, db, clDate.AddDate(0, 0, -1), 5)
	vmCheck := findCheck(t, checks, "vm_record.date vs cluster_record.date")
	if vmCheck.Status != "FAIL" {
		t.Fatalf("ожидался FAIL, получено %s: %v", vmCheck.Status, vmCheck.Lines)
	}
	joined := strings.Join(vmCheck.Lines, "\n")
	if !strings.Contains(joined, "СЛЕДУЮЩИЙ день: 1") {
		t.Fatalf("сдвиг не найден в отчёте:\n%s", joined)
	}

	hostCheck := findCheck(t, checks, "host_record.date vs cluster_record.date")
	if hostCheck.Status != "OK" {
		t.Fatalf("host_record не должен быть сдвинут: %s %v", hostCheck.Status, hostCheck.Lines)
	}
}

// TestIdentifierCheckUsesRecordID — правильная ссылка VMRecord.ClusterId =
// ClusterRecord.Id должна давать 100% и OK.
func TestIdentifierCheckUsesRecordID(t *testing.T) {
	setSQLiteDriver()
	db := newTestDB(t)
	ctx := context.Background()

	if _, err := db.Exec(`INSERT INTO cluster_spr_records (id, name) VALUES (7, 'CL-1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO cluster_record (id, cluster_id, date, name) VALUES (100, 7, CURRENT_TIMESTAMP, 'CL-1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO vm_record (id, cluster_id, v_m_spr_id, date, vm_name) VALUES (1, 100, 10, CURRENT_TIMESTAMP, 'VM-1')`); err != nil {
		t.Fatal(err)
	}

	checks := checkIdentifiers(ctx, db)
	vmCheck := findCheck(t, checks, "vm_record.cluster_id")
	if vmCheck.Status != "OK" {
		t.Fatalf("ожидался OK, получено %s: %v", vmCheck.Status, vmCheck.Lines)
	}
	joined := strings.Join(vmCheck.Lines, "\n")
	if !strings.Contains(joined, "cluster_record.id: 1 (100.00%)") {
		t.Fatalf("ссылка по ClusterRecord.Id не распознана:\n%s", joined)
	}

	clusterCheck := findCheck(t, checks, "cluster_record.cluster_id")
	if clusterCheck.Status != "OK" {
		t.Fatalf("cluster_record.cluster_id должен ссылаться на справочник: %s %v", clusterCheck.Status, clusterCheck.Lines)
	}
}

// TestOrphanCheckFindsDetachedPerf — cluster_perf на удалённый ClusterRecord.
func TestOrphanCheckFindsDetachedPerf(t *testing.T) {
	setSQLiteDriver()
	db := newTestDB(t)
	ctx := context.Background()

	if _, err := db.Exec(`INSERT INTO cluster_record (id, cluster_id, date, name) VALUES (1, 7, CURRENT_TIMESTAMP, 'CL-1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO cluster_perf (id, cluster_id, start) VALUES (1, 1, CURRENT_TIMESTAMP), (2, 999, CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}

	checks := checkOrphans(ctx, db, 5)
	clCheck := findCheck(t, checks, "cluster_perf")
	if clCheck.Status != "WARN" {
		t.Fatalf("ожидался WARN, получено %s: %v", clCheck.Status, clCheck.Lines)
	}
	if !strings.Contains(strings.Join(clCheck.Lines, "\n"), "осиротевших: 1") {
		t.Fatalf("осиротевшая строка не найдена: %v", clCheck.Lines)
	}
}

// TestCoverageFlagsVMOnlyDay — vm_record без cluster_record/host_record.
func TestCoverageFlagsVMOnlyDay(t *testing.T) {
	setSQLiteDriver()
	db := newTestDB(t)
	ctx := context.Background()
	from := time.Now().AddDate(0, 0, -2)

	if _, err := db.Exec(`INSERT INTO vm_record (id, cluster_id, v_m_spr_id, date, vm_name) VALUES (1, 0, 10, ?, 'VM-1')`, time.Now()); err != nil {
		t.Fatal(err)
	}

	checks := checkCoverage(ctx, db, from, 7, 5)
	if len(checks) != 1 {
		t.Fatalf("ожидалась одна проверка, получено %d", len(checks))
	}
	if checks[0].Status != "WARN" {
		t.Fatalf("ожидался WARN, получено %s: %v", checks[0].Status, checks[0].Lines)
	}
	if !strings.Contains(strings.Join(checks[0].Lines, "\n"), "vm_record без cluster_record/host_record") {
		t.Fatalf("VM-only день не найден: %v", checks[0].Lines)
	}
}
