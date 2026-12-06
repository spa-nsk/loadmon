package config

import (
	"strings"
	"testing"
)

// TestPGDataSourceParams: DSN PostgreSQL содержит application_name,
// connect_timeout и statement_timeout (2026-12-06, п.4.1), а значения можно
// переопределить переменными окружения.
func TestPGDataSourceParams(t *testing.T) {
	oldWorkMode := ConfigData.WorkMode
	ConfigData.WorkMode = "api"
	defer func() { ConfigData.WorkMode = oldWorkMode }()
	t.Setenv("LOADMON_PG_APP_NAME", "")
	t.Setenv("LOADMON_PG_CONNECT_TIMEOUT_SEC", "")
	t.Setenv("LOADMON_PG_STATEMENT_TIMEOUT_MS", "")
	t.Setenv("LOADMON_PG_LOCK_TIMEOUT_MS", "")

	dsn := pgDataSource("user", "pass", "db", "host", 5432, "disable")
	for _, want := range []string{
		"application_name=loadmon-api",
		"connect_timeout=10",
		"statement_timeout=900000",
		"user=user", "dbname=db", "host=host", "port=5432", "sslmode=disable",
	} {
		if !strings.Contains(dsn, want) {
			t.Errorf("DSN %q не содержит %q", dsn, want)
		}
	}
	if strings.Contains(dsn, "lock_timeout") {
		t.Errorf("lock_timeout по умолчанию не должен задаваться: %q", dsn)
	}

	t.Setenv("LOADMON_PG_APP_NAME", "custom")
	t.Setenv("LOADMON_PG_CONNECT_TIMEOUT_SEC", "3")
	t.Setenv("LOADMON_PG_STATEMENT_TIMEOUT_MS", "0")
	t.Setenv("LOADMON_PG_LOCK_TIMEOUT_MS", "5000")
	dsn = pgDataSource("user", "pass", "db", "host", 5432, "disable")
	for _, want := range []string{
		"application_name=custom",
		"connect_timeout=3",
		"lock_timeout=5000",
	} {
		if !strings.Contains(dsn, want) {
			t.Errorf("DSN %q не содержит %q", dsn, want)
		}
	}
	if strings.Contains(dsn, "statement_timeout") {
		t.Errorf("statement_timeout=0 должен отключать параметр: %q", dsn)
	}
}
