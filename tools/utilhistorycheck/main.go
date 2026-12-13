// Команда utilhistorycheck — диагностика истории утилизации на рабочей БД.
//
// Проверяет ровно те связи, на которых построены отчёты
// /sprsrv/vmperfperiod и /sprsrv/clusterperfperiod:
//
//	VMSprRecord.Id        <- VMRecord.VMSprId
//	VMRecord.Id           <- VMPerfRecord.VMId
//	ClusterSprRecords.Id  <- ClusterRecord.ClusterId
//	ClusterRecord.Id      <- HostRecord.ClusterId / VMRecord.ClusterId /
//	                         ClusterPerf.ClusterId
//
// Дополнительно ищет:
//   - сдвиг даты vm_record относительно cluster_record того же прогона
//     (ночное сохранение перевалило за полночь);
//   - осиротевшие cluster_perf/vm_perf (родительские записи удалены или
//     пересозданы);
//   - фактический срок хранения подробных метрик;
//   - покрытие суточными записями по дням.
//
// Только SELECT: WorkMode принудительно переводится в "web", DBMigrate=false,
// поэтому config.DBInit() не выполняет RunSyncdb и миграции.
//
// Запуск из корня репозитория:
//
//	LOADMON_CONFIG=/path/to/conf/app2.json go run ./tools/utilhistorycheck -days 14
//
// На рабочей системе удобнее собрать бинарник и запускать его с тем же
// app2.json, что и metrics_grpc:
//
//	go build -o utilhistorycheck ./tools/utilhistorycheck
//	LOADMON_CONFIG=/opt/loadmon/conf/app2.json ./utilhistorycheck -days 14
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/config"
)

// checkResult - один блок диагностики. Status: OK, WARN, FAIL.
type checkResult struct {
	Name   string   `json:"name"`
	Status string   `json:"status"`
	Lines  []string `json:"lines"`
}

func (c *checkResult) add(format string, args ...any) {
	c.Lines = append(c.Lines, fmt.Sprintf(format, args...))
}

func main() {
	days := flag.Int("days", 14, "сколько последних дней проверять")
	samples := flag.Int("samples", 8, "сколько примеров печатать в каждом блоке")
	jsonOut := flag.Bool("json", false, "вывести результат в JSON")
	flag.Parse()
	if *days < 1 {
		*days = 1
	}
	if *samples < 1 {
		*samples = 1
	}

	configPath := os.Getenv("LOADMON_CONFIG")
	if configPath == "" {
		configPath = "conf/app2.json"
	}
	if _, err := config.ConfigData.LoadConfigData(); err != nil {
		log.Fatalf("utilhistorycheck: конфигурация %q: %v", configPath, err)
	}

	// Только чтение: не даём DBInit выполнить RunSyncdb/миграции.
	config.ConfigData.WorkMode = "web"
	config.ConfigData.DBMigrate = false
	config.ConfigData.DBConvertMode = false
	config.DBInit()

	db, err := orm.GetDB("default")
	if err != nil {
		log.Fatalf("utilhistorycheck: подключение к БД: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("utilhistorycheck: БД недоступна: %v", err)
	}

	from := time.Now().AddDate(0, 0, -*days)
	results := make([]checkResult, 0, 8)
	results = append(results, checkIdentifiers(ctx, db)...)
	results = append(results, checkDateShift(ctx, db, from, *samples)...)
	results = append(results, checkCoverage(ctx, db, from, *days, *samples)...)
	results = append(results, checkOrphans(ctx, db, *samples)...)
	results = append(results, checkRetention(ctx, db)...)

	if *jsonOut {
		printJSON(configPath, from, results)
		return
	}
	printText(configPath, from, results)
}

// ---------------------------------------------------------------------------
// 1. Семантика идентификаторов

func checkIdentifiers(ctx context.Context, db *sql.DB) []checkResult {
	out := make([]checkResult, 0, 5)

	// VMRecord.ClusterId должен ссылаться на ClusterRecord.Id. Вторая цифра
	// (catalog) показывает, не осталось ли записей со старым/ошибочным
	// значением ClusterRecord.ClusterId.
	out = append(out, identifierCheck(ctx, db, identifierSpec{
		name:        "vm_record.cluster_id -> cluster_record",
		table:       "vm_record",
		column:      "cluster_id",
		refTable:    "cluster_record",
		refColumn:   "id",
		altRefTable: "cluster_record",
		altRefCol:   "cluster_id",
	}))

	out = append(out, identifierCheck(ctx, db, identifierSpec{
		name:        "host_record.cluster_id -> cluster_record",
		table:       "host_record",
		column:      "cluster_id",
		refTable:    "cluster_record",
		refColumn:   "id",
		altRefTable: "cluster_record",
		altRefCol:   "cluster_id",
	}))

	// ClusterRecord.ClusterId - это Id справочника cluster_spr_records.
	out = append(out, identifierCheck(ctx, db, identifierSpec{
		name:      "cluster_record.cluster_id -> cluster_spr_records.id",
		table:     "cluster_record",
		column:    "cluster_id",
		refTable:  "cluster_spr_records",
		refColumn: "id",
	}))

	// ClusterPerf.ClusterId - это Id суточной записи ClusterRecord.
	out = append(out, identifierCheck(ctx, db, identifierSpec{
		name:        "cluster_perf.cluster_id -> cluster_record",
		table:       "cluster_perf",
		column:      "cluster_id",
		refTable:    "cluster_record",
		refColumn:   "id",
		altRefTable: "cluster_record",
		altRefCol:   "cluster_id",
	}))

	// VMPerfRecord.VMId - это Id суточной записи VMRecord.
	out = append(out, identifierCheck(ctx, db, identifierSpec{
		name:      "vm_perf.v_m_id -> vm_record.id",
		table:     "vm_perf",
		column:    "v_m_id",
		refTable:  "vm_record",
		refColumn: "id",
	}))

	return out
}

type identifierSpec struct {
	name        string
	table       string
	column      string
	refTable    string
	refColumn   string
	altRefTable string
	altRefCol   string
}

func identifierCheck(ctx context.Context, db *sql.DB, s identifierSpec) checkResult {
	res := checkResult{Name: s.name, Status: "OK"}

	exists := fmt.Sprintf("EXISTS (SELECT 1 FROM %s r WHERE r.%s = t.%s)", s.refTable, s.refColumn, s.column)
	dangling := fmt.Sprintf("NOT (%s)", exists)

	altSelect := "0"
	if s.altRefTable != "" {
		altExists := fmt.Sprintf("EXISTS (SELECT 1 FROM %s r WHERE r.%s = t.%s)", s.altRefTable, s.altRefCol, s.column)
		altSelect = fmt.Sprintf("COALESCE(SUM(CASE WHEN %s THEN 1 ELSE 0 END), 0)", altExists)
	}

	query := fmt.Sprintf(`SELECT
		COUNT(*),
		COALESCE(SUM(CASE WHEN %s THEN 1 ELSE 0 END), 0),
		%s,
		COALESCE(SUM(CASE WHEN %s THEN 1 ELSE 0 END), 0)
		FROM %s t WHERE t.%s <> 0`, exists, altSelect, dangling, s.table, s.column)

	var total, byRef, byAlt, danglingCount int64
	if err := queryRow(ctx, db, query).Scan(&total, &byRef, &byAlt, &danglingCount); err != nil {
		res.Status = "FAIL"
		res.add("запрос не выполнен: %v", err)
		return res
	}
	if total == 0 {
		res.Status = "WARN"
		res.add("нет строк с %s.%s <> 0", s.table, s.column)
		return res
	}

	res.add("всего строк: %d", total)
	res.add("ссылка на %s.%s: %d (%.2f%%)", s.refTable, s.refColumn, byRef, pct(byRef, total))
	if s.altRefTable != "" {
		res.add("ссылка на %s.%s: %d (%.2f%%)", s.altRefTable, s.altRefCol, byAlt, pct(byAlt, total))
	}
	res.add("не найдено ни там, ни там: %d (%.2f%%)", danglingCount, pct(danglingCount, total))

	switch {
	case danglingCount > 0:
		res.Status = "FAIL"
		res.add("ВЫВОД: есть висячие ссылки — часть истории не с чем сопоставить")
	case byRef < total:
		res.Status = "WARN"
		res.add("ВЫВОД: не все строки ссылаются на %s.%s; проверьте, каким ключом их читает отчёт", s.refTable, s.refColumn)
	default:
		res.add("ВЫВОД: ссылки соответствуют алгоритму отчёта")
	}
	return res
}

// ---------------------------------------------------------------------------
// 2. Сдвиг даты vm_record относительно cluster_record

func checkDateShift(ctx context.Context, db *sql.DB, from time.Time, samples int) []checkResult {
	res := checkResult{Name: "vm_record.date vs cluster_record.date (локальные сутки)", Status: "OK"}

	type rec struct {
		vmID       int64
		vmName     string
		vmDate     time.Time
		clusterID  int64
		clusterNam string
		clDate     time.Time
	}

	query := `SELECT vr.id, COALESCE(vr.vm_name, ''), vr.date, cr.id, COALESCE(cr.name, ''), cr.date
		FROM vm_record vr
		JOIN cluster_record cr ON cr.id = vr.cluster_id
		WHERE vr.date >= ?
		ORDER BY vr.date DESC`
	rows, err := queryRows(ctx, db, query, from)
	if err != nil {
		res.Status = "FAIL"
		res.add("запрос не выполнен: %v", err)
		return []checkResult{res}
	}
	defer rows.Close()

	var total, sameDay, vmNextDay, vmPrevDay, other int64
	examples := make([]string, 0, samples)
	for rows.Next() {
		var r rec
		var vmDate, clDate any
		if err := rows.Scan(&r.vmID, &r.vmName, &vmDate, &r.clusterID, &r.clusterNam, &clDate); err != nil {
			res.Status = "FAIL"
			res.add("чтение строки: %v", err)
			return []checkResult{res}
		}
		var ok bool
		r.vmDate, ok = toTime(vmDate)
		if !ok {
			continue
		}
		r.clDate, ok = toTime(clDate)
		if !ok {
			continue
		}
		total++
		vmDay := dayKey(r.vmDate)
		clDay := dayKey(r.clDate)
		switch {
		case vmDay == clDay:
			sameDay++
		case vmDay == addDayKey(clDay, 1):
			vmNextDay++
			if len(examples) < samples {
				examples = append(examples, fmt.Sprintf("%s (VM id=%d): vm=%s, cluster=%s (%d) %s",
					r.vmName, r.vmID, vmDay, r.clusterNam, r.clusterID, clDay))
			}
		case vmDay == addDayKey(clDay, -1):
			vmPrevDay++
		default:
			other++
		}
	}
	if err := rows.Err(); err != nil {
		res.Status = "FAIL"
		res.add("ошибка чтения: %v", err)
		return []checkResult{res}
	}

	if total == 0 {
		res.Status = "WARN"
		res.add("нет vm_record с cluster_id, ссылающимся на cluster_record, за период")
		return []checkResult{res}
	}
	res.add("сверено пар vm_record/cluster_record: %d", total)
	res.add("в тот же локальный день: %d (%.2f%%)", sameDay, pct(sameDay, total))
	res.add("vm_record на СЛЕДУЮЩИЙ день: %d (%.2f%%)", vmNextDay, pct(vmNextDay, total))
	if vmPrevDay > 0 {
		res.add("vm_record на предыдущий день: %d (%.2f%%)", vmPrevDay, pct(vmPrevDay, total))
	}
	if other > 0 {
		res.add("прочие расхождения (>1 суток): %d", other)
	}
	for _, e := range examples {
		res.add("  пример: %s", e)
	}
	if vmNextDay > 0 || vmPrevDay > 0 || other > 0 {
		res.Status = "FAIL"
		res.add("ВЫВОД: дата VM не совпадает с датой cluster_record того же прогона. " +
			"Это ровно тот сдвиг, из-за которого vmperfperiod не видит VM за запрошенные сутки, " +
			"пока clusterperfperiod видит кластер. Причина — запись vm_record с time.Now() вместо currentTime.")
	} else {
		res.add("ВЫВОД: даты VM и кластера совпадают — сдвига записи нет")
	}

	// Для контроля: host_record должен совпадать с cluster_record всегда.
	hostCheck := checkHostDateShift(ctx, db, from, samples)
	return []checkResult{res, hostCheck}
}

func checkHostDateShift(ctx context.Context, db *sql.DB, from time.Time, samples int) checkResult {
	res := checkResult{Name: "host_record.date vs cluster_record.date (локальные сутки)", Status: "OK"}
	query := `SELECT COALESCE(hr.name, ''), hr.date, COALESCE(cr.name, ''), cr.date
		FROM host_record hr
		JOIN cluster_record cr ON cr.id = hr.cluster_id
		WHERE hr.date >= ?
		ORDER BY hr.date DESC`
	rows, err := queryRows(ctx, db, query, from)
	if err != nil {
		res.Status = "WARN"
		res.add("запрос не выполнен: %v", err)
		return res
	}
	defer rows.Close()
	var total, same, diff int64
	examples := make([]string, 0, samples)
	for rows.Next() {
		var hostName, clusterName string
		var hostDate, clDate any
		if err := rows.Scan(&hostName, &hostDate, &clusterName, &clDate); err != nil {
			res.Status = "WARN"
			res.add("чтение строки: %v", err)
			return res
		}
		h, ok1 := toTime(hostDate)
		c, ok2 := toTime(clDate)
		if !ok1 || !ok2 {
			continue
		}
		total++
		if dayKey(h) == dayKey(c) {
			same++
			continue
		}
		diff++
		if len(examples) < samples {
			examples = append(examples, fmt.Sprintf("%s: host=%s, cluster=%s %s", hostName, dayKey(h), clusterName, dayKey(c)))
		}
	}
	res.add("сверено пар host_record/cluster_record: %d, совпало: %d, расхождений: %d", total, same, diff)
	for _, e := range examples {
		res.add("  пример: %s", e)
	}
	if diff > 0 {
		res.Status = "WARN"
		res.add("ВЫВОД: даты хоста и кластера расходятся (ожидалось совпадение)")
	}
	return res
}

// ---------------------------------------------------------------------------
// 3. Покрытие суточными записями по дням

func checkCoverage(ctx context.Context, db *sql.DB, from time.Time, days, samples int) []checkResult {
	res := checkResult{Name: "покрытие суточными записями по дням", Status: "OK"}
	cluster := countByDay(ctx, db, "cluster_record", "date", from)
	host := countByDay(ctx, db, "host_record", "date", from)
	vm := countByDay(ctx, db, "vm_record", "date", from)

	all := map[string]struct{}{}
	for d := range cluster {
		all[d] = struct{}{}
	}
	for d := range host {
		all[d] = struct{}{}
	}
	for d := range vm {
		all[d] = struct{}{}
	}
	keys := make([]string, 0, len(all))
	for d := range all {
		keys = append(keys, d)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	if len(keys) > days {
		keys = keys[:days]
	}
	res.add("день        cluster_record  host_record  vm_record")
	for _, d := range keys {
		res.add("%s  %14d  %11d  %9d", d, cluster[d], host[d], vm[d])
	}
	if len(keys) == 0 {
		res.Status = "WARN"
		res.add("за период нет ни одной суточной записи")
		return []checkResult{res}
	}

	missingVM, vmOnly := 0, 0
	for _, d := range keys {
		if cluster[d] > 0 && vm[d] == 0 {
			missingVM++
		}
		if vm[d] > 0 && cluster[d] == 0 {
			vmOnly++
		}
	}
	if missingVM > 0 {
		res.Status = "WARN"
		res.add("ВЫВОД: в %d дн. есть кластеры/хосты, но нет vm_record — проверьте сдвиг даты и пропуск VM (нулевые cpu/mem)", missingVM)
	}
	if vmOnly > 0 {
		res.Status = "WARN"
		res.add("ВЫВОД: в %d дн. есть vm_record без cluster_record/host_record — это либо старый тестовый seed, либо неполный прогон", vmOnly)
	}
	if missingVM == 0 && vmOnly == 0 {
		res.add("ВЫВОД: на каждый день с кластерами есть vm_record")
	}
	return []checkResult{res}
}

func countByDay(ctx context.Context, db *sql.DB, table, column string, from time.Time) map[string]int64 {
	out := map[string]int64{}
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s >= ?", column, table, column)
	rows, err := queryRows(ctx, db, query, from)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var v any
		if err := rows.Scan(&v); err != nil {
			continue
		}
		t, ok := toTime(v)
		if !ok {
			continue
		}
		out[dayKey(t)]++
	}
	return out
}

// ---------------------------------------------------------------------------
// 4. Осиротевшие подробные метрики

func checkOrphans(ctx context.Context, db *sql.DB, samples int) []checkResult {
	out := make([]checkResult, 0, 2)
	out = append(out, orphanCheck(ctx, db, orphanSpec{
		name:      "cluster_perf -> cluster_record.id",
		table:     "cluster_perf",
		column:    "cluster_id",
		refTable:  "cluster_record",
		refColumn: "id",
		samples:   samples,
	}))
	out = append(out, orphanCheck(ctx, db, orphanSpec{
		name:      "vm_perf.v_m_id -> vm_record.id",
		table:     "vm_perf",
		column:    "v_m_id",
		refTable:  "vm_record",
		refColumn: "id",
		samples:   samples,
	}))
	return out
}

type orphanSpec struct {
	name      string
	table     string
	column    string
	refTable  string
	refColumn string
	samples   int
}

func orphanCheck(ctx context.Context, db *sql.DB, s orphanSpec) checkResult {
	res := checkResult{Name: s.name, Status: "OK"}
	if s.samples < 1 {
		s.samples = 5
	}
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s t
		WHERE t.%s <> 0 AND NOT EXISTS (SELECT 1 FROM %s r WHERE r.%s = t.%s)`,
		s.table, s.column, s.refTable, s.refColumn, s.column)
	var orphan int64
	if err := queryRow(ctx, db, query).Scan(&orphan); err != nil {
		res.Status = "WARN"
		res.add("запрос не выполнен: %v", err)
		return res
	}
	var total int64
	if err := queryRow(ctx, db, fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s <> 0", s.table, s.column)).Scan(&total); err != nil {
		res.Status = "WARN"
		res.add("запрос не выполнен: %v", err)
		return res
	}
	res.add("всего строк: %d, осиротевших: %d (%.2f%%)", total, orphan, pct(orphan, total))
	if orphan > 0 {
		res.Status = "WARN"
		// Примеры идентификаторов, чтобы можно было точечно проверить.
		q := fmt.Sprintf(`SELECT t.%s FROM %s t
			WHERE t.%s <> 0 AND NOT EXISTS (SELECT 1 FROM %s r WHERE r.%s = t.%s)
			ORDER BY t.%s DESC LIMIT %d`, s.column, s.table, s.column, s.refTable, s.refColumn, s.column, s.column, s.samples)
		rows, err := queryRows(ctx, db, q)
		if err == nil {
			defer rows.Close()
			ids := make([]string, 0, s.samples)
			for rows.Next() {
				var id int64
				if rows.Scan(&id) == nil {
					ids = append(ids, strconv.FormatInt(id, 10))
				}
			}
			if len(ids) > 0 {
				res.add("примеры %s: %s", s.column, strings.Join(ids, ", "))
			}
		}
		res.add("ВЫВОД: подробные метрики ссылаются на удалённые/пересозданные суточные записи; " +
			"3D-таймлайн и raw-ряд отчёта такие точки не покажут")
	}
	return res
}

// ---------------------------------------------------------------------------
// 5. Фактический срок хранения

func checkRetention(ctx context.Context, db *sql.DB) []checkResult {
	specs := []struct {
		name  string
		query string
	}{
		{"cluster_perf", "SELECT COUNT(*), MIN(start), MAX(start) FROM cluster_perf"},
		{"vm_perf", "SELECT COUNT(*), MIN(start), MAX(start) FROM vm_perf"},
		{"cluster_record", "SELECT COUNT(*), MIN(date), MAX(date) FROM cluster_record"},
		{"host_record", "SELECT COUNT(*), MIN(date), MAX(date) FROM host_record"},
		{"vm_record", "SELECT COUNT(*), MIN(date), MAX(date) FROM vm_record"},
	}
	lines := make([]string, 0, len(specs))
	for _, s := range specs {
		var count int64
		var minV, maxV any
		if err := queryRow(ctx, db, s.query).Scan(&count, &minV, &maxV); err != nil {
			lines = append(lines, fmt.Sprintf("%-16s ошибка: %v", s.name, err))
			continue
		}
		minT, ok1 := toTime(minV)
		maxT, ok2 := toTime(maxV)
		if count == 0 || !ok1 || !ok2 {
			lines = append(lines, fmt.Sprintf("%-16s строк: %d (пусто)", s.name, count))
			continue
		}
		lines = append(lines, fmt.Sprintf("%-16s строк: %d, с %s по %s (%.1f сут)",
			s.name, count, dayKey(minT), dayKey(maxT), maxT.Sub(minT).Hours()/24))
	}
	res := checkResult{Name: "фактический срок хранения", Status: "OK", Lines: lines}
	res.add("ВЫВОД: суточные cluster_record/host_record/vm_record хранятся без ограничения срока; " +
		"cluster_perf/vm_perf — только подробный ряд (в старых версиях cluster_perf чистился за 1 сутки)")
	return []checkResult{res}
}

// ---------------------------------------------------------------------------
// Вывод

func printText(configPath string, from time.Time, results []checkResult) {
	fmt.Println("=== Loadmon: проверка истории утилизации ===")
	fmt.Printf("Конфиг: %s\n", configPath)
	fmt.Printf("Период проверки: с %s по %s\n", dayKey(from), dayKey(time.Now()))
	fmt.Println("Режим: только SELECT (WorkMode=web, миграции отключены)")
	fmt.Println()

	fail, warn := 0, 0
	for _, r := range results {
		switch r.Status {
		case "FAIL":
			fail++
		case "WARN":
			warn++
		}
		fmt.Printf("[%s] %s\n", r.Status, r.Name)
		for _, l := range r.Lines {
			fmt.Printf("  %s\n", l)
		}
		fmt.Println()
	}
	fmt.Printf("ИТОГ: FAIL=%d, WARN=%d, OK=%d\n", fail, warn, len(results)-fail-warn)
	if fail > 0 {
		os.Exit(1)
	}
}

func printJSON(configPath string, from time.Time, results []checkResult) {
	type report struct {
		Config string        `json:"config"`
		From   string        `json:"from"`
		To     string        `json:"to"`
		Checks []checkResult `json:"checks"`
	}
	b, err := jsonMarshal(report{
		Config: configPath,
		From:   dayKey(from),
		To:     dayKey(time.Now()),
		Checks: results,
	})
	if err != nil {
		log.Fatalf("utilhistorycheck: JSON: %v", err)
	}
	fmt.Println(string(b))
}

// ---------------------------------------------------------------------------
// Вспомогательные функции

func queryRows(ctx context.Context, db *sql.DB, query string, args ...any) (*sql.Rows, error) {
	return db.QueryContext(ctx, rebind(query), args...)
}

func queryRow(ctx context.Context, db *sql.DB, query string, args ...any) *sql.Row {
	return db.QueryRowContext(ctx, rebind(query), args...)
}

// rebind переводит ?-плейсхолдеры в $N для PostgreSQL. SQLite понимает ?.
func rebind(query string) string {
	if !strings.EqualFold(config.ConfigData.DriverName, "postgres") {
		return query
	}
	var b strings.Builder
	n := 0
	for _, r := range query {
		if r == '?' {
			n++
			b.WriteString("$")
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func pct(part, total int64) float64 {
	if total == 0 {
		return 0
	}
	return 100 * float64(part) / float64(total)
}

// dayKey возвращает локальную дату в формате YYYY-MM-DD — ровно так же, как
// границы периода считают /sprsrv/vmperfperiod и /sprsrv/clusterperfperiod.
func dayKey(t time.Time) string {
	return t.In(time.Local).Format("2006-01-02")
}

func addDayKey(day string, delta int) string {
	t, err := time.ParseInLocation("2006-01-02", day, time.Local)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, delta).Format("2006-01-02")
}

func toTime(v any) (time.Time, bool) {
	switch x := v.(type) {
	case time.Time:
		return x, true
	case string:
		return parseTimeString(x)
	case []byte:
		return parseTimeString(string(x))
	default:
		return time.Time{}, false
	}
}

func parseTimeString(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func jsonMarshal(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
