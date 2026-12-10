// Команда vmcardcleanup — разовая чистка накопленных дублей карточек
// server_spr_records, появившихся из-за переименований ВМ (до исправления
// UpdateSprVM, 2026-12-09). OldId не используется: связь "та же ВМ" — VMSprId.
//
// Для каждой ВМ с несколькими активными карточками утилита оставляет одну
// (максимум бизнес-полей; при равенстве — связанную из vm_spr_record.ServerId;
// иначе самую старую), переносит на неё историю (vm_record, zabbix_host,
// журналы, метрики, аллокации) и помечает остальные карточки Stat=666.
// Строки не удаляются.
//
// По умолчанию — режим предпросмотра (ничего не меняет). Запуск с -apply
// выполняет изменения. В любом режиме пишется CSV-лог: какие карточки были
// дублями, какие старые имена (переименования) обнаружены, что и куда
// перенесено.
//
// Использование:
//
//	LOADMON_CONFIG=/path/to/app2.json go run ./tools/vmcardcleanup            # предпросмотр
//	LOADMON_CONFIG=/path/to/app2.json go run ./tools/vmcardcleanup -apply     # чистка
//	LOADMON_CONFIG=... go run ./tools/vmcardcleanup -apply -log /tmp/clean.csv
//	LOADMON_CONFIG=... go run ./tools/vmcardcleanup -vmspr 122                # одна ВМ
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/cmdb"
	"loadmon/config"
	"loadmon/models"
)

func main() {
	apply := flag.Bool("apply", false, "выполнить изменения (без флага — только предпросмотр)")
	logPath := flag.String("log", "", "путь к CSV-логу (по умолчанию vmcardcleanup_<дата-время>.csv)")
	onlyVMSpr := flag.Int64("vmspr", 0, "обработать только одну запись vm_spr_record по Id")
	flag.Parse()

	if _, err := config.ConfigData.LoadConfigData(); err != nil {
		log.Fatalf("конфигурация: %v", err)
	}
	config.DBInit()
	o := orm.NewOrm()

	if *logPath == "" {
		*logPath = fmt.Sprintf("vmcardcleanup_%s.csv", time.Now().Format("20060102_150405"))
	}

	mode := "ПРЕДПРОСМОТР (изменения не вносятся; добавьте -apply)"
	if *apply {
		mode = "ЧИСТКА (изменения вносятся)"
	}
	fmt.Printf("Режим: %s\n", mode)

	groups, err := duplicateVMSprIDs(o, *onlyVMSpr)
	if err != nil {
		log.Fatalf("поиск дублей: %v", err)
	}
	if len(groups) == 0 {
		fmt.Println("Дублей карточек ВМ не найдено.")
	} else {
		fmt.Printf("Найдено групп дублей: %d\n", len(groups))
	}

	f, err := os.Create(*logPath)
	if err != nil {
		log.Fatalf("лог: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString("\ufeff"); err != nil { // BOM, чтобы Excel открыл UTF-8
		log.Fatalf("лог (BOM): %v", err)
	}
	w := csv.NewWriter(f)
	w.Comma = ';'
	if err := w.Write([]string{
		"Дата", "Действие", "VMSprId", "UUID", "ВМ (текущее имя)",
		"КарточкаId", "Имя карточки", "Stat до", "Active", "Изменена",
		"Оставлена", "Перенесено", "Примечание",
	}); err != nil {
		log.Fatalf("лог (заголовок): %v", err)
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	var totalCards, totalDemoted int
	migratedTotal := map[string]int64{}
	var warnRows int

	for _, vmSprID := range groups {
		res, err := cmdb.MergeVMServerCards(o, vmSprID, *apply)
		if err != nil {
			fmt.Printf("VMSprId=%d: ошибка: %v\n", vmSprID, err)
			_ = w.Write([]string{now, "error", fmt.Sprint(vmSprID), "", "", "", "", "", "", "", "", "", err.Error()})
			warnRows++
			continue
		}
		if len(res.Items) == 0 {
			continue
		}
		keepName := ""
		for _, it := range res.Items {
			if it.Action == "keep" {
				keepName = it.Name
				continue
			}
			totalDemoted++
		}
		totalCards += len(res.Items)

		migrated := migratedSummary(res.Migrated)
		for k, v := range res.Migrated {
			migratedTotal[k] += v
		}
		note := "оставлена карточка"
		if len(res.Items) > 1 {
			note = "переименование/дубли: оставлена актуальная карточка"
		}
		for _, it := range res.Items {
			action := "duplicate"
			if it.Action == "keep" {
				action = "keep"
			}
			remark := note
			if it.Action == "keep" {
				remark = "актуальная карточка ВМ"
			} else {
				remark = fmt.Sprintf("старое имя %q, помечена Stat=666", it.Name)
			}
			moved := ""
			if it.Action == "keep" {
				moved = migrated
			}
			_ = w.Write([]string{
				now, action, fmt.Sprint(res.VMSprID), res.UUID, res.VMName,
				fmt.Sprint(it.ID), it.Name, fmt.Sprint(it.Stat), fmt.Sprint(it.Active),
				it.TimeMfy.Format("2006-01-02 15:04:05"), keepName, moved, remark,
			})
		}
		for _, warn := range res.Warnings {
			warnRows++
			_ = w.Write([]string{now, "warning", fmt.Sprint(res.VMSprID), res.UUID, res.VMName,
				"", "", "", "", "", keepName, "", warn})
		}
		if !*apply {
			fmt.Printf("  VMSprId=%d %q: карточек %d, осталась бы Id=%d %q %s\n",
				res.VMSprID, res.VMName, len(res.Items), res.KeepID, res.KeepName, migrated)
		} else {
			fmt.Printf("  VMSprId=%d %q: карточек %d, оставлена Id=%d %q %s\n",
				res.VMSprID, res.VMName, len(res.Items), res.KeepID, res.KeepName, migrated)
		}
	}

	// Конфликты UUID: несколько записей vm_spr_record на один UUID — в лог как
	// предупреждение, автоматически не сливаются (может быть пересоздание ВМ).
	uuidConflicts, err := uuidConflictGroups(o)
	if err != nil {
		log.Printf("проверка UUID: %v", err)
	}
	for _, c := range uuidConflicts {
		warnRows++
		_ = w.Write([]string{now, "uuid-conflict", fmt.Sprint(c.ids), c.uuid, c.name, "", "", "", "", "", "",
			fmt.Sprintf("несколько vm_spr_record на один UUID: Id=%v (требует ручного разбора)", c.ids)})
	}

	w.Flush()
	if err := w.Error(); err != nil {
		log.Fatalf("лог (запись): %v", err)
	}

	fmt.Println()
	fmt.Printf("Групп: %d, карточек: %d, помечено дублей: %d, предупреждений: %d\n",
		len(groups), totalCards, totalDemoted, warnRows)
	if len(migratedTotal) > 0 {
		fmt.Printf("Перенесено строк: %s\n", migratedSummary(migratedTotal))
	}
	fmt.Printf("Лог: %s\n", *logPath)
	if !*apply && totalDemoted > 0 {
		fmt.Println("Изменения НЕ вносились. Для чистки повторите с -apply.")
	}
}

// duplicateVMSprIDs возвращает Id записей vm_spr_record, у которых больше
// одной активной (не Stat=666) карточки Type=1. only > 0 — только эта запись.
func duplicateVMSprIDs(o orm.Ormer, only int64) ([]int64, error) {
	var cards []*models.ServerSprRecords
	if _, err := models.ServerSprQS(o).Filter("Type", 1).All(&cards, "Id", "VMSprId"); err != nil {
		return nil, err
	}
	counts := map[int64]int{}
	for _, c := range cards {
		if c.VMSprId > 0 {
			counts[c.VMSprId]++
		}
	}
	ids := make([]int64, 0, len(counts))
	for id, n := range counts {
		if n < 2 {
			continue
		}
		if only > 0 && id != only {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

type uuidConflict struct {
	ids  []int64
	uuid string
	name string
}

// uuidConflictGroups ищет несколько записей vm_spr_record с одним и тем же
// UUID в одном vCenter (возможное пересоздание ВМ или потеря UUID при импорте).
func uuidConflictGroups(o orm.Ormer) ([]uuidConflict, error) {
	var vms []*models.VMSprRecord
	if _, err := o.QueryTable("vm_spr_record").All(&vms, "Id", "Vcenter", "Vm_Uuid", "Vm_Name"); err != nil {
		return nil, err
	}
	type key struct{ vc, uuid string }
	groups := map[key][]*models.VMSprRecord{}
	for _, v := range vms {
		if v.Vm_Uuid == "" {
			continue
		}
		k := key{v.Vcenter, strings.ToLower(v.Vm_Uuid)}
		groups[k] = append(groups[k], v)
	}
	out := make([]uuidConflict, 0)
	for _, list := range groups {
		if len(list) < 2 {
			continue
		}
		ids := make([]int64, 0, len(list))
		names := make([]string, 0, len(list))
		for _, v := range list {
			ids = append(ids, v.Id)
			names = append(names, v.Vm_Name)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		out = append(out, uuidConflict{ids: ids, uuid: list[0].Vm_Uuid, name: strings.Join(names, " / ")})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ids[0] < out[j].ids[0] })
	return out, nil
}

// migratedSummary форматирует счётчики переноса: "vm_record=12; zabbix_host=1".
func migratedSummary(m map[string]int64) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, m[k]))
	}
	return strings.Join(parts, "; ")
}
