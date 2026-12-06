package config

import (
	"strings"
	"testing"
)

// TestPGDataSourceParams: параметры PostgreSQL берутся из app2.json
// (JsonConfig), переменные окружения не используются. Проверяем значения по
// умолчанию и явно заданные поля (2026-12-06, п.4.1).
func TestPGDataSourceParams(t *testing.T) {
	old := ConfigData
	defer func() { ConfigData = old }()

	ConfigData = JsonConfig{WorkMode: "api"}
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

	zero := 0
	lock := 5000
	ConfigData = JsonConfig{
		WorkMode:             "web",
		PGAppName:            "custom",
		PGConnectTimeoutSec:  3,
		PGStatementTimeoutMs: &zero,
		PGLockTimeoutMs:      &lock,
	}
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
		t.Errorf("PGStatementTimeoutMs=0 должен отключать параметр: %q", dsn)
	}
}

// TestEffectivePGPool: значения пула по умолчанию и ограничение idle размером
// пула.
func TestEffectivePGPool(t *testing.T) {
	cfg := &JsonConfig{}
	if got := cfg.EffectivePGMaxOpenConns(); got != 16 {
		t.Errorf("MaxOpen по умолчанию: %d, ожидалось 16", got)
	}
	if got := cfg.EffectivePGMaxIdleConns(); got != 8 {
		t.Errorf("MaxIdle по умолчанию: %d, ожидалось 8", got)
	}
	cfg = &JsonConfig{PGMaxOpenConns: 4, PGMaxIdleConns: 10}
	if got := cfg.EffectivePGMaxIdleConns(); got != 4 {
		t.Errorf("MaxIdle должен ограничиваться MaxOpen: %d, ожидалось 4", got)
	}
	cfg = &JsonConfig{PGMaxOpenConns: 24, PGMaxIdleConns: 12}
	if got := cfg.EffectivePGMaxOpenConns(); got != 24 {
		t.Errorf("MaxOpen из конфига: %d, ожидалось 24", got)
	}
	if got := cfg.EffectivePGMaxIdleConns(); got != 12 {
		t.Errorf("MaxIdle из конфига: %d, ожидалось 12", got)
	}
}
