package config

import (
	"context"
	"fmt"
	"log"

	"github.com/beego/beego/v2/client/orm"
)

// migrateITSystemGroupsID приводит уже существующую таблицу it_system_groups
// от первой версии справочника (строковый PK i_t_system_group_key) к обычной
// схеме проекта: автоинкрементный id PRIMARY KEY + уникальный
// i_t_system_group_key. Нужна, потому что RunSyncdb(force=false) не меняет
// первичный ключ существующей таблицы.
//
// Идемпотентна: если таблицы ещё нет (свежая база) или колонка id уже есть —
// ничего не делает; RunSyncdb создаёт/оставляет новую схему. Вызывается ДО
// RunSyncdb.
func migrateITSystemGroupsID(alias, driver string) {
	o := orm.NewOrmUsingDB(alias)

	// Таблицы ещё нет — RunSyncdb создаст её сразу с новой схемой.
	var keyProbe []string
	if _, err := o.Raw("SELECT i_t_system_group_key FROM it_system_groups LIMIT 1").QueryRows(&keyProbe); err != nil {
		return
	}
	// Колонка id уже есть — новая схема (или миграция уже выполнена).
	var idProbe []int64
	if _, err := o.Raw("SELECT id FROM it_system_groups LIMIT 1").QueryRows(&idProbe); err == nil {
		return
	}

	switch driver {
	case "postgres":
		err := o.DoTx(func(_ context.Context, tx orm.TxOrmer) error {
			stmts := []string{
				`ALTER TABLE it_system_groups DROP CONSTRAINT IF EXISTS it_system_groups_pkey`,
				`ALTER TABLE it_system_groups ADD COLUMN IF NOT EXISTS id BIGSERIAL`,
				`ALTER TABLE it_system_groups ADD CONSTRAINT it_system_groups_pkey PRIMARY KEY (id)`,
				`CREATE UNIQUE INDEX IF NOT EXISTS it_system_groups_i_t_system_group_key ON it_system_groups (i_t_system_group_key)`,
			}
			for _, st := range stmts {
				if _, err := tx.Raw(st).Exec(); err != nil {
					return fmt.Errorf("%s: %w", st, err)
				}
			}
			return nil
		})
		if err != nil {
			log.Printf("migrateITSystemGroupsID(%s, postgres): ОШИБКА: %v", alias, err)
			return
		}
	case "sqlite3":
		err := o.DoTx(func(_ context.Context, tx orm.TxOrmer) error {
			stmts := []string{
				"ALTER TABLE `it_system_groups` RENAME TO `it_system_groups__mig`",
				"CREATE TABLE `it_system_groups` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `i_t_system_group_key` varchar(255) NOT NULL UNIQUE, `group_name` varchar(255) NOT NULL DEFAULT '')",
				"INSERT INTO `it_system_groups` (`i_t_system_group_key`, `group_name`) SELECT `i_t_system_group_key`, `group_name` FROM `it_system_groups__mig`",
				"DROP TABLE `it_system_groups__mig`",
			}
			for _, st := range stmts {
				if _, err := tx.Raw(st).Exec(); err != nil {
					return fmt.Errorf("%s: %w", st, err)
				}
			}
			return nil
		})
		if err != nil {
			log.Printf("migrateITSystemGroupsID(%s, sqlite3): ОШИБКА: %v", alias, err)
			return
		}
	default:
		return
	}
	log.Printf("migrateITSystemGroupsID(%s, %s): таблица it_system_groups переведена на Id PRIMARY KEY + уникальный ITSystemGroupKey", alias, driver)
}
