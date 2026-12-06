package config

import (
	"fmt"
	"log"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

// Одноразовые миграции данных: каждая выполняется ровно один раз на базе,
// факт выполнения записывается в таблицу loadmon_migration (создаётся при
// первом запуске). В отличие от идемпотентных проверок при каждом старте
// (см. dbinit_servermetric.go), здесь важно именно "один раз": например,
// перевод Stat=0 -> 1 нельзя повторять при каждом запуске, иначе он
// затирал бы исторические записи, которые человек пометил Stat=0 позже.

type dataMigration struct {
	name string
	sql  string
}

var dataMigrations = []dataMigration{
	{
		// 2026-10-02: Stat=0 теперь ставит только человек ("историческая
		// запись"); выведенные автоматикой записи (Stat=0, Active=2) по
		// единому правилу должны быть Stat=1, PowerState=2, Active=2.
		name: "2026-10-02-serverspr-stat0-active2-to-stat1",
		sql:  "UPDATE server_spr_records SET stat = 1 WHERE stat = 0 AND active = 2",
	},
	{
		// 2026-10-02: опечатка в cmdb/updatesprvm.go:checkAndCorrectVmSpr
		// ставила Stat=6666 вместо 666 ("к уничтожению").
		name: "2026-10-02-serverspr-stat6666-to-666",
		sql:  "UPDATE server_spr_records SET stat = 666 WHERE stat = 6666",
	},
}

// ensureMigrationTable создаёт таблицу loadmon_migration, если её ещё нет.
// Используется и SQL-миграциями (runDataMigrations), и одноразовыми
// функциональными шагами (runOnceMigration, 2026-12-06).
func ensureMigrationTable(alias string) bool {
	o := orm.NewOrmUsingDB(alias)
	if _, err := o.Raw("CREATE TABLE IF NOT EXISTS loadmon_migration (name VARCHAR(128) PRIMARY KEY, applied_at VARCHAR(32))").Exec(); err != nil {
		log.Printf("runDataMigrations(%s): создание loadmon_migration: %v", alias, err)
		return false
	}
	return true
}

// migrationApplied сообщает, помечен ли шаг name как выполненный на alias.
func migrationApplied(alias, name string) bool {
	o := orm.NewOrmUsingDB(alias)
	var cnt int
	if err := o.Raw("SELECT count(*) FROM loadmon_migration WHERE name = ?", name).QueryRow(&cnt); err != nil {
		log.Printf("runDataMigrations(%s): проверка %s: %v", alias, name, err)
		return false
	}
	return cnt > 0
}

// markMigrationApplied фиксирует факт выполнения шага name на alias.
func markMigrationApplied(alias, name string) bool {
	o := orm.NewOrmUsingDB(alias)
	if _, err := o.Raw("INSERT INTO loadmon_migration (name, applied_at) VALUES (?, ?)", name, time.Now().Format(time.RFC3339)).Exec(); err != nil {
		log.Printf("runDataMigrations(%s): %s: запись факта выполнения: %v", alias, name, err)
		return false
	}
	return true
}

// runOnceMigration выполняет одноразовый функциональный шаг (дедупликация
// шкафов, перенос размещения СХД, миграция индексов, триггер) ровно один раз
// на базе и помечает его в loadmon_migration. 2026-12-06, п.4.1: раньше эти
// шаги выполнялись при каждом старте, добавляя DDL и сканы в критический путь
// запуска metrics_grpc.
//
// Если процесс упадёт внутри fn, отметка не запишется и шаг повторится при
// следующем старте. Функции-шаги идемпотентны, поэтому безопасны и при
// частичном выполнении.
func runOnceMigration(alias, name string, fn func()) {
	if !ensureMigrationTable(alias) {
		fn()
		return
	}
	if migrationApplied(alias, name) {
		log.Printf("runOnceMigration(%s): %s уже применена - пропуск", alias, name)
		return
	}
	started := time.Now()
	fn()
	markMigrationApplied(alias, name)
	log.Printf("runOnceMigration(%s): %s выполнена за %s", alias, name, time.Since(started).Round(time.Millisecond))
}

// runDataMigrations выполняет ещё не применённые миграции на алиасе alias.
func runDataMigrations(alias string) {
	if !ensureMigrationTable(alias) {
		return
	}
	o := orm.NewOrmUsingDB(alias)
	for _, m := range dataMigrations {
		if migrationApplied(alias, m.name) {
			continue
		}
		res, err := o.Raw(m.sql).Exec()
		if err != nil {
			log.Printf("runDataMigrations(%s): %s: ОШИБКА: %v", alias, m.name, err)
			continue
		}
		n, _ := res.RowsAffected()
		if !markMigrationApplied(alias, m.name) {
			continue
		}
		log.Println(fmt.Sprintf("runDataMigrations(%s): %s выполнена, строк: %d", alias, m.name, n))
	}
}
