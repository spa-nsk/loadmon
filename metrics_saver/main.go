// Команда metrics_saver — автономный писатель суточных метрик VMware.
//
// Работает в WorkMode="savedata": не запускает сборщики vCenter/OneView,
// gRPC-серверы и периодические задачи metrics_grpc. Только ждёт 23:59:59 и
// вызывает общий cmdb.SaveMetricData(), либо выполняет одну запись по --once.
// Самые свежие данные читаются через gRPC у постоянно работающего metrics_grpc.
//
// Режим --prune выполняет только обрезку исторических таблиц: удаляет записи
// старше 1 года порциями по 1000 строк и завершается, не обращаясь к gRPC.
//
// Режим --check-links выполняет read-only проверку связей и дублей
// ServerSprRecords/ServerHardware/VMSprRecord. Подробный лог пишется в
// отдельный файл (--check-links-log), gRPC для проверки не требуется.
//
// Режим --fix-links выполняет безопасную нормализацию связей: по умолчанию
// dry-run, изменения в БД вносятся только с --fix-links-apply. Лог операций
// before -> after пишется в отдельный файл (--fix-links-log).
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"loadmon/cmdb"
	"loadmon/config"
	"loadmon/grpcclient"
	"loadmon/linksaudit"
	"loadmon/linksfix"

	"github.com/beego/beego/v2/client/orm"
)

const dailySaveAt = 23*time.Hour + 59*time.Minute + 59*time.Second

func main() {
	once := flag.Bool("once", false, "выполнить одну запись метрик и выйти")
	prune := flag.Bool("prune", false, "удалить исторические данные старше 1 года (порциями по 1000) и выйти")
	checkLinks := flag.Bool("check-links", false, "проверить связи и дубли ServerSprRecords/ServerHardware/VMSprRecord и выйти")
	checkLinksLog := flag.String("check-links-log", filepath.Join("logs", "metrics_saver_links.log"), "файл расширенного лога проверки связей")
	checkLinksVerbose := flag.Bool("check-links-verbose", false, "писать в лог проверки каждую проверенную запись")
	fixLinks := flag.Bool("fix-links", false, "выполнить безопасную нормализацию связей (по умолчанию предпросмотр)")
	fixLinksApply := flag.Bool("fix-links-apply", false, "применить исправления --fix-links в БД (без флага — только предпросмотр)")
	fixLinksLog := flag.String("fix-links-log", filepath.Join("logs", "metrics_saver_links_fix.log"), "файл лога нормализации связей before -> after")
	flag.Parse()
	if *prune && *once {
		log.Fatalf("metrics_saver: режимы --prune и --once несовместимы")
	}
	if *checkLinks && (*prune || *once) {
		log.Fatalf("metrics_saver: режим --check-links несовместим с --prune и --once")
	}
	if *fixLinks && (*prune || *once || *checkLinks) {
		log.Fatalf("metrics_saver: режим --fix-links несовместим с --prune, --once и --check-links")
	}
	if *fixLinksApply && !*fixLinks {
		log.Fatalf("metrics_saver: --fix-links-apply требует --fix-links")
	}

	ensureConfigPath()
	if _, err := config.ConfigData.LoadConfigData(); err != nil {
		log.Fatalf("metrics_saver: конфигурация: %v", err)
	}
	if config.ConfigData.WorkMode != "savedata" {
		log.Fatalf("metrics_saver: WorkMode=%q, требуется WorkMode=\"savedata\"", config.ConfigData.WorkMode)
	}
	// InitParams обязателен: в нём распаковка паролей из хранилища ключей.
	// При WorkMode="savedata" он не запускает фоновый опрос vCenter.
	if err := config.ConfigData.InitParams(); err != nil {
		log.Printf("metrics_saver: InitParams: %v", err)
	}
	config.ConfigData.DBMigrate = false
	config.ConfigData.DBConvertMode = false
	config.DBInit()
	cmdb.NightlySaveWorkers = config.ConfigData.EffectiveNightlySaveWorkers()

	log.Printf("metrics_saver: WorkMode=savedata, воркеров ночного сохранения=%d", cmdb.NightlySaveWorkers)

	if *prune {
		runPrune()
		return
	}
	if *checkLinks {
		if err := runCheckLinks(*checkLinksLog, *checkLinksVerbose); err != nil {
			log.Fatalf("metrics_saver: проверка связей: %v", err)
		}
		return
	}
	if *fixLinks {
		if err := runFixLinks(*fixLinksLog, *fixLinksApply); err != nil {
			log.Fatalf("metrics_saver: нормализация связей: %v", err)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if !waitForGRPC(ctx, *once) {
		log.Println("metrics_saver: gRPC API/DB недоступен — запись не запущена")
		return
	}
	if *once {
		if !checkSaveDataStatus(true) {
			return
		}
		runSave()
		return
	}

	// Предупредить о включённом расписании/активной записи сразу на старте.
	checkSaveDataStatus(false)
	runScheduler(ctx)
}

// ensureConfigPath: при запуске из корня проекта без LOADMON_CONFIG
// используем metrics_saver/conf/app2.json, а не конфиг metrics_grpc.
func ensureConfigPath() {
	if os.Getenv("LOADMON_CONFIG") != "" {
		return
	}
	if p := filepath.Join("metrics_saver", "conf", "app2.json"); fileExists(p) {
		_ = os.Setenv("LOADMON_CONFIG", p)
	}
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// waitForGRPC проверяет доступность API и DB gRPC. Демон ждёт появления
// сервисов; --once ограничен несколькими попытками, чтобы не зависнуть в cron.
func waitForGRPC(ctx context.Context, once bool) bool {
	attempts := 0
	for {
		apiErr := grpcclient.CheckAPIHealth()
		dbErr := grpcclient.CheckDBHealth()
		if apiErr == nil && dbErr == nil {
			return true
		}
		log.Printf("metrics_saver: ожидание gRPC API/DB: API=%v DB=%v", apiErr, dbErr)
		if once {
			attempts++
			if attempts >= 3 {
				return false
			}
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(5 * time.Second):
		}
	}
}

// checkSaveDataStatus проверяет флаг расписания и активную запись в
// metrics_grpc. Advisory lock остаётся основной защитой от одновременной
// записи; статус нужен для предупреждения и пропуска уже идущей записи.
func checkSaveDataStatus(skipIfActive bool) bool {
	st, err := grpcclient.GetSaveDataStatus()
	if err != nil {
		log.Printf("metrics_saver: не удалось получить SaveDataStatus: %v", err)
		return true
	}
	if st.ScheduleEnabled {
		log.Printf("metrics_saver: ВНИМАНИЕ: в metrics_grpc включено суточное сохранение (SaveDataScheduleEnabled=true). Возможен конфликт с расписанием metrics_grpc; для штатной работы metrics_saver выставьте флаг false.")
	}
	if st.SaveActive {
		log.Printf("metrics_saver: ВНИМАНИЕ: суточное сохранение уже выполняется другим процессом (WorkMode=%s).", st.WorkMode)
		if skipIfActive {
			return false
		}
	}
	return true
}

// runPrune — режим --prune: обрезка исторических таблиц старше 1 года
// порциями по 1000 строк. Не требует доступности gRPC API/DB.
func runPrune() {
	log.Println("metrics_saver: запуск обрезки исторических данных (срок хранения 1 год, порции по 1000)")
	start := time.Now()
	results := cmdb.PruneHistory()
	var total int64
	for _, r := range results {
		total += r.Deleted
	}
	log.Printf("metrics_saver: обрезка завершена за %s, всего удалено строк: %d",
		time.Since(start).Round(time.Millisecond), total)
}

// runFixLinks — безопасная нормализация связей. По умолчанию dry-run,
// запись в БД выполняется только при apply=true.
func runFixLinks(logPath string, apply bool) error {
	absPath, err := filepath.Abs(logPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(absPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	logger := log.New(f, "", log.LstdFlags)
	report, err := linksfix.Run(context.Background(), orm.NewOrm(), linksfix.Options{
		Apply:  apply,
		Logger: logger,
	})
	if err != nil {
		logger.Printf("op=fix_run_error error=%q", err.Error())
		return err
	}
	mode := "dry-run"
	if apply {
		mode = "apply"
	}
	log.Printf("metrics_saver: нормализация связей (%s) завершена: запланировано=%d, применено=%d, ошибок=%d, ручных=%d; отключено исторических ВМ=%d, перепривязано оборудования=%d, очищено ссылок оборудования=%d, заполнено обратных ссылок=%d, отвязано лишнего оборудования=%d, групп дублей серверов=%d, помечено дублей серверов=%d, заполнено VMSprId=%d, заполнено HWSprId=%d, заполнено SerialNumber=%d, заполнено placement ВМ=%d, очищено VMSprId у Type 0/2=%d, очищено HWSprId у Type 1=%d, групп дублей ВМ=%d, помечено дублей ВМ=%d; лог: %s (run_id=%s)",
		mode, report.Planned, report.Applied, report.Failed, report.Manual,
		report.DeactivatedHistoricalVM, report.HardwareRelinked, report.HardwareTargetCleared,
		report.HardwareBacklinkFilled, report.ExtraHardwareUnlinked,
		report.ServerCardGroups, report.ServerCardsDemoted,
		report.ServerVMLinksFilled, report.ServerHWLlinksFilled,
		report.ServerSerialsFilled, report.VMPlacementFilled,
		report.NonVMVMSprCleared, report.VmHWLinksCleared,
		report.VMCardGroups, report.VMCardDemoted,
		absPath, report.RunID)
	return nil
}

// runCheckLinks — read-only аудит связей и дублей. Подробности пишутся в
// отдельный файл, в stdout выводится только краткая сводка.
func runCheckLinks(logPath string, verbose bool) error {
	absPath, err := filepath.Abs(logPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(absPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	logger := log.New(f, "", log.LstdFlags)
	report, err := linksaudit.Run(context.Background(), orm.NewOrm(), linksaudit.Options{
		Logger:  logger,
		Verbose: verbose,
	})
	if err != nil {
		logger.Printf("op=run_error error=%q", err.Error())
		return err
	}
	log.Printf("metrics_saver: проверка связей завершена: серверов=%d (действующих=%d, выведенных=%d, исторических=%d, помеченных=%d), оборудование=%d (активных=%d, выведенных=%d), ВМ=%d (актуальных=%d, исторических=%d), находок=%d, ошибок=%d, предупреждений=%d, дублей-групп=%d; лог: %s (run_id=%s)",
		report.ServersTotal, report.ServersActive, report.ServersDecommissioned, report.ServersHistorical, report.ServersMarked,
		report.HardwareTotal, report.HardwareActive, report.HardwareDecommissioned, report.VMsTotal, report.VMsActive, report.VMsHistorical,
		report.Findings, report.Errors, report.Warnings, report.DuplicateGroups, absPath, report.RunID)
	return nil
}

func runSave() {
	log.Println("metrics_saver: запуск cmdb.SaveMetricData()")
	start := time.Now()
	cmdb.SaveMetricData()
	log.Printf("metrics_saver: cmdb.SaveMetricData() завершено за %s", time.Since(start).Round(time.Millisecond))
}

func runScheduler(ctx context.Context) {
	for {
		next := nextDailyRun(time.Now())
		log.Printf("metrics_saver: следующий запуск по расписанию: %s", next.Format("02.01.2006 15:04:05"))
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			log.Println("metrics_saver: получен сигнал завершения, выхожу из планировщика")
			return
		case <-timer.C:
		}
		if ctx.Err() != nil {
			return
		}
		// Перед каждым запуском убеждаемся, что metrics_grpc всё ещё доступен.
		if !waitForGRPC(ctx, false) {
			return
		}
		if !checkSaveDataStatus(true) {
			continue
		}
		runSave()
		if ctx.Err() != nil {
			log.Println("metrics_saver: запись завершена после сигнала завершения, выхожу")
			return
		}
	}
}

func nextDailyRun(now time.Time) time.Time {
	y, m, d := now.Date()
	t := time.Date(y, m, d, 0, 0, 0, 0, now.Location()).Add(dailySaveAt)
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}
