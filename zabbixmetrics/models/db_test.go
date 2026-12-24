package models

import (
	"strings"
	"testing"

	"github.com/beego/beego/v2/client/orm"
)

func TestDriverHelpersAndBuildDSN(t *testing.T) {
	old := struct {
		driver, alias, host, user, password, name, charset, ssl, dsn string
		port                                                         int
	}{Driver, Alias, Host, User, Password, Name, Charset, SSLMode, DSN, Port}
	defer func() {
		Driver, Alias, Host, User, Password, Name, Charset, SSLMode, DSN, Port =
			old.driver, old.alias, old.host, old.user, old.password, old.name, old.charset, old.ssl, old.dsn, old.port
	}()

	if driverType("postgres") != orm.DRPostgres || driverType("mysql") != orm.DRMySQL {
		t.Fatal("driverType вернул неверный драйвер")
	}
	if sqlDriverName("postgresql") != "postgres" || sqlDriverName("mysql") != "mysql" {
		t.Fatal("sqlDriverName вернул неверное имя драйвера")
	}

	Driver, Host, Port, User, Password, Name, Charset, SSLMode, DSN = "mysql", "db.local", 3306, "u", "p", "metrics", "utf8mb4", "disable", ""
	got := BuildDSN()
	if !strings.Contains(got, "u:p@tcp(db.local:3306)/metrics") || !strings.Contains(got, "charset=utf8mb4") {
		t.Fatalf("mysql DSN=%q", got)
	}

	Driver, SSLMode = "postgres", "require"
	got = BuildDSN()
	if !strings.HasPrefix(got, "postgres://u:p@db.local:3306/metrics") || !strings.Contains(got, "sslmode=require") {
		t.Fatalf("postgres DSN=%q", got)
	}

	DSN = "custom-dsn"
	if got := BuildDSN(); got != "custom-dsn" {
		t.Fatalf("явный DSN должен иметь приоритет: %q", got)
	}
}
