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
	// 2026-12-12: vSphere performance counters cpu/mem отдают СОТЫЕ доли
	// процента (0..10000), поэтому в perf_metrics.go они делятся на 100
	// (0..100). Ошибочные миграции 2026-12-11-vsphere-percent-* умножали уже
	// готовые проценты на 100; для баз, где они успели примениться, значения
	// >100 делим обратно на 100. Новые базы эти ошибочные шаги больше не
	// выполняют (они удалены из списка ниже).
	{
		name: "2026-12-12-vsphere-percent-repair-vm-perf",
		sql:  "UPDATE vm_perf SET cpu_usage = CASE WHEN cpu_usage > 100 THEN cpu_usage / 100 ELSE cpu_usage END, mem_usage = CASE WHEN mem_usage > 100 THEN mem_usage / 100 ELSE mem_usage END",
	},
	{
		name: "2026-12-12-vsphere-percent-repair-host-perf",
		sql:  "UPDATE host_perf SET cpu_usage = CASE WHEN cpu_usage > 100 THEN cpu_usage / 100 ELSE cpu_usage END, mem_usage = CASE WHEN mem_usage > 100 THEN mem_usage / 100 ELSE mem_usage END",
	},
	{
		name: "2026-12-12-vsphere-percent-repair-cluster-perf",
		sql:  "UPDATE cluster_perf SET cpu_usage = CASE WHEN cpu_usage > 100 THEN cpu_usage / 100 ELSE cpu_usage END, mem_usage = CASE WHEN mem_usage > 100 THEN mem_usage / 100 ELSE mem_usage END",
	},
	{
		name: "2026-12-12-vsphere-percent-repair-vm-record",
		sql:  "UPDATE vm_record SET cpu_usage_maximum = CASE WHEN cpu_usage_maximum > 100 THEN cpu_usage_maximum / 100 ELSE cpu_usage_maximum END, cpu_usage_average = CASE WHEN cpu_usage_average > 100 THEN cpu_usage_average / 100 ELSE cpu_usage_average END, cpu_usage_minimum = CASE WHEN cpu_usage_minimum > 100 THEN cpu_usage_minimum / 100 ELSE cpu_usage_minimum END, mem_usage_maximum = CASE WHEN mem_usage_maximum > 100 THEN mem_usage_maximum / 100 ELSE mem_usage_maximum END, mem_usage_average = CASE WHEN mem_usage_average > 100 THEN mem_usage_average / 100 ELSE mem_usage_average END, mem_usage_minimum = CASE WHEN mem_usage_minimum > 100 THEN mem_usage_minimum / 100 ELSE mem_usage_minimum END",
	},
	{
		name: "2026-12-12-vsphere-percent-repair-host-record",
		sql:  "UPDATE host_record SET cpu_usage_maximum = CASE WHEN cpu_usage_maximum > 100 THEN cpu_usage_maximum / 100 ELSE cpu_usage_maximum END, cpu_usage_average = CASE WHEN cpu_usage_average > 100 THEN cpu_usage_average / 100 ELSE cpu_usage_average END, cpu_usage_minimum = CASE WHEN cpu_usage_minimum > 100 THEN cpu_usage_minimum / 100 ELSE cpu_usage_minimum END, mem_usage_maximum = CASE WHEN mem_usage_maximum > 100 THEN mem_usage_maximum / 100 ELSE mem_usage_maximum END, mem_usage_average = CASE WHEN mem_usage_average > 100 THEN mem_usage_average / 100 ELSE mem_usage_average END, mem_usage_minimum = CASE WHEN mem_usage_minimum > 100 THEN mem_usage_minimum / 100 ELSE mem_usage_minimum END",
	},
	{
		name: "2026-12-12-vsphere-percent-repair-cluster-record",
		sql:  "UPDATE cluster_record SET cpu_usage_maximum = CASE WHEN cpu_usage_maximum > 100 THEN cpu_usage_maximum / 100 ELSE cpu_usage_maximum END, cpu_usage_average = CASE WHEN cpu_usage_average > 100 THEN cpu_usage_average / 100 ELSE cpu_usage_average END, cpu_usage_minimum = CASE WHEN cpu_usage_minimum > 100 THEN cpu_usage_minimum / 100 ELSE cpu_usage_minimum END, mem_usage_maximum = CASE WHEN mem_usage_maximum > 100 THEN mem_usage_maximum / 100 ELSE mem_usage_maximum END, mem_usage_average = CASE WHEN mem_usage_average > 100 THEN mem_usage_average / 100 ELSE mem_usage_average END, mem_usage_minimum = CASE WHEN mem_usage_minimum > 100 THEN mem_usage_minimum / 100 ELSE mem_usage_minimum END",
	},
	{
		name: "2026-12-12-vsphere-percent-repair-insight-vm-perf",
		sql:  "UPDATE insight_vm_perf SET cpu_usage = CASE WHEN cpu_usage > 100 THEN cpu_usage / 100 ELSE cpu_usage END, mem_usage = CASE WHEN mem_usage > 100 THEN mem_usage / 100 ELSE mem_usage END",
	},
	// 2026-12-11: DiskBilling раньше считался в MB*h, но подписывался GB*h;
	// формула исправлена на GB*h, старые значения приводим делением на 1024.
	{
		name: "2026-12-11-diskbilling-mb-to-gb-vm-record",
		sql:  "UPDATE vm_record SET disk_billing = disk_billing / 1000 WHERE disk_billing > 0",
	},
	{
		name: "2026-12-11-diskbilling-mb-to-gb-host-record",
		sql:  "UPDATE host_record SET disk_billing = disk_billing / 1000 WHERE disk_billing > 0",
	},
	{
		name: "2026-12-11-diskbilling-mb-to-gb-cluster-record",
		sql:  "UPDATE cluster_record SET disk_billing = disk_billing / 1000 WHERE disk_billing > 0",
	},
	// 2026-12-11: throughput переведён с MiB/s (деление на 1024) на десятичные
	// MB/s (деление на 1000); старые значения умножаем на 1024/1000 = 1.024.
	{
		name: "2026-12-11-throughput-mib-to-mb-vm-perf",
		sql:  "UPDATE vm_perf SET disk_usage = disk_usage * 1.024, disk_read = disk_read * 1.024, disk_write = disk_write * 1.024, net_usage = net_usage * 1.024, net_received = net_received * 1.024, net_transmitted = net_transmitted * 1.024",
	},
	{
		name: "2026-12-11-throughput-mib-to-mb-host-perf",
		sql:  "UPDATE host_perf SET disk_usage = disk_usage * 1.024, disk_read = disk_read * 1.024, disk_write = disk_write * 1.024, net_usage = net_usage * 1.024, net_received = net_received * 1.024, net_transmitted = net_transmitted * 1.024",
	},
	{
		name: "2026-12-11-throughput-mib-to-mb-cluster-perf",
		sql:  "UPDATE cluster_perf SET disk_usage = disk_usage * 1.024, disk_read = disk_read * 1.024, disk_write = disk_write * 1.024, net_usage = net_usage * 1.024, net_received = net_received * 1.024, net_transmitted = net_transmitted * 1.024",
	},
	{
		name: "2026-12-11-throughput-mib-to-mb-vm-record",
		sql:  "UPDATE vm_record SET disk_usage_maximum = disk_usage_maximum * 1.024, disk_usage_average = disk_usage_average * 1.024, disk_usage_minimum = disk_usage_minimum * 1.024, disk_read_maximum = disk_read_maximum * 1.024, disk_read_average = disk_read_average * 1.024, disk_read_minimum = disk_read_minimum * 1.024, disk_write_maximum = disk_write_maximum * 1.024, disk_write_average = disk_write_average * 1.024, disk_write_minimum = disk_write_minimum * 1.024, net_usage_maximum = net_usage_maximum * 1.024, net_usage_average = net_usage_average * 1.024, net_usage_minimum = net_usage_minimum * 1.024",
	},
	{
		name: "2026-12-11-throughput-mib-to-mb-host-record",
		sql:  "UPDATE host_record SET disk_usage_maximum = disk_usage_maximum * 1.024, disk_usage_average = disk_usage_average * 1.024, disk_usage_minimum = disk_usage_minimum * 1.024, disk_read_maximum = disk_read_maximum * 1.024, disk_read_average = disk_read_average * 1.024, disk_read_minimum = disk_read_minimum * 1.024, disk_write_maximum = disk_write_maximum * 1.024, disk_write_average = disk_write_average * 1.024, disk_write_minimum = disk_write_minimum * 1.024, net_usage_maximum = net_usage_maximum * 1.024, net_usage_average = net_usage_average * 1.024, net_usage_minimum = net_usage_minimum * 1.024",
	},
	{
		name: "2026-12-11-throughput-mib-to-mb-cluster-record",
		sql:  "UPDATE cluster_record SET disk_usage_maximum = disk_usage_maximum * 1.024, disk_usage_average = disk_usage_average * 1.024, disk_usage_minimum = disk_usage_minimum * 1.024, disk_read_maximum = disk_read_maximum * 1.024, disk_read_average = disk_read_average * 1.024, disk_read_minimum = disk_read_minimum * 1.024, disk_write_maximum = disk_write_maximum * 1.024, disk_write_average = disk_write_average * 1.024, disk_write_minimum = disk_write_minimum * 1.024, net_usage_maximum = net_usage_maximum * 1.024, net_usage_average = net_usage_average * 1.024, net_usage_minimum = net_usage_minimum * 1.024",
	},
	{
		name: "2026-12-11-throughput-mib-to-mb-insight-vm-perf",
		sql:  "UPDATE insight_vm_perf SET disk_usage = disk_usage * 1.024",
	},
	// Unity/Lenovo throughput раньше тоже был двоичным (KB/1024 и байты/1024²);
	// Huawei/прочие уже отдавали десятичные MB/s и не трогаются.
	{
		name: "2026-12-11-throughput-mib-to-mb-storage-unity",
		sql:  "UPDATE storage_metric SET read_m_bps = read_m_bps * 1.024, write_m_bps = write_m_bps * 1.024 WHERE storage_systems_id IN (SELECT id FROM storage_systems WHERE api_type = 2)",
	},
	{
		name: "2026-12-11-throughput-mib-to-mb-storage-lenovo",
		sql:  "UPDATE storage_metric SET read_m_bps = read_m_bps * 1.048576, write_m_bps = write_m_bps * 1.048576 WHERE storage_systems_id IN (SELECT id FROM storage_systems WHERE api_type = 5)",
	},
	{
		name: "2026-12-11-throughput-mib-to-mb-storage-record-unity",
		sql:  "UPDATE storage_metric_record SET read_m_bps_maximum = read_m_bps_maximum * 1.024, read_m_bps_average = read_m_bps_average * 1.024, read_m_bps_minimum = read_m_bps_minimum * 1.024, write_m_bps_maximum = write_m_bps_maximum * 1.024, write_m_bps_average = write_m_bps_average * 1.024, write_m_bps_minimum = write_m_bps_minimum * 1.024 WHERE storage_systems_id IN (SELECT id FROM storage_systems WHERE api_type = 2)",
	},
	{
		name: "2026-12-11-throughput-mib-to-mb-storage-record-lenovo",
		sql:  "UPDATE storage_metric_record SET read_m_bps_maximum = read_m_bps_maximum * 1.048576, read_m_bps_average = read_m_bps_average * 1.048576, read_m_bps_minimum = read_m_bps_minimum * 1.048576, write_m_bps_maximum = write_m_bps_maximum * 1.048576, write_m_bps_average = write_m_bps_average * 1.048576, write_m_bps_minimum = write_m_bps_minimum * 1.048576 WHERE storage_systems_id IN (SELECT id FROM storage_systems WHERE api_type = 5)",
	},
	// 2026-12-11: ёмкости vSphere/OneView переведены с GiB на десятичные GB
	// (байты / 1e9); старые значения умножаем на 1024³/1e9 = 1.073741824.
	{
		name: "2026-12-11-capacity-gib-to-gb-vm-record",
		sql:  "UPDATE vm_record SET vm__memory_size_g_b = vm__memory_size_g_b * 1.073741824, vm__disk_committed_g_b = vm__disk_committed_g_b * 1.073741824, vm__disk_uncommitted_g_b = vm__disk_uncommitted_g_b * 1.073741824, vm__capacity_gb = vm__capacity_gb * 1.073741824, vm__free_space_gb = vm__free_space_gb * 1.073741824",
	},
	{
		name: "2026-12-11-capacity-gib-to-gb-vm-spr-record",
		sql:  "UPDATE vm_spr_record SET vm__memory_size_g_b = vm__memory_size_g_b * 1.073741824, vm__disk_committed_g_b = vm__disk_committed_g_b * 1.073741824, vm__disk_uncommitted_g_b = vm__disk_uncommitted_g_b * 1.073741824, vm__capacity_gb = vm__capacity_gb * 1.073741824, vm__free_space_gb = vm__free_space_gb * 1.073741824",
	},
	{
		name: "2026-12-11-capacity-gib-to-gb-cluster-record",
		sql:  "UPDATE cluster_record SET all_memory_size_g_b = all_memory_size_g_b * 1.073741824, all_capacity_gb = all_capacity_gb * 1.073741824, all_free_space_gb = all_free_space_gb * 1.073741824",
	},
	{
		name: "2026-12-11-capacity-gib-to-gb-host-record",
		sql:  "UPDATE host_record SET memory_size_g_b = memory_size_g_b * 1.073741824",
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
