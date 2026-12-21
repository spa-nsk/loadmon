// Package main (metrics_grpc) — исполняемый файл-демон системы мониторинга
// loadmon. Инициализирует конфигурацию и БД, поднимает gRPC-серверы пакета
// grpcserver (сервисы Loadmon и LoadmonDB, отдающие собранные данные), а
// также клиента grpcclient для запросов к вышестоящим/соседним узлам,
// запускает периодический опрос инфраструктуры (VMware vSphere через
// vspheremetrics, оборудование через oneview, CMDB через cmdb, itsystem,
// zabbix) и HTTP-эндпоинт с метриками Prometheus. Это точка сборки и запуска
// всей серверной части проекта.
package main

import (
	"context"
	"fmt"
	"loadmon/auditlog"
	"loadmon/cmdb"
	"loadmon/config"
	"loadmon/grpcclient"
	"loadmon/grpcserver"
	"loadmon/itilliumimport"
	"loadmon/itsystem"
	"loadmon/rackpower"
	_ "loadmon/routers"
	"loadmon/scommetrics"
	"loadmon/storagepower"
	"loadmon/vspheremetrics"
	"loadmon/zabbix"
	"loadmon/zabbixmetrics"
	"loadmon/zabbixpower"

	"log"
	"os"
	"os/signal"

	"net/http"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"

	"time"

	oneview "github.com/spa-nsk/oneview2"

	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// var password string = ""
var baseLock sync.RWMutex
var baseLocked bool = false

// IsBaseLocked возвращает true, если БД в данный момент заблокирована для
// обновления (см. LockBase/UnlockBase).
func IsBaseLocked() bool {
	baseLock.RLock()
	defer baseLock.RUnlock()
	return baseLocked
}

// LockBase устанавливает флаг блокировки БД на время обновления данных,
// чтобы предотвратить конкурентный доступ.
func LockBase() {
	baseLock.Lock()
	defer baseLock.Unlock()
	baseLocked = true
}

// UnlockBase снимает флаг блокировки БД, установленный LockBase.
func UnlockBase() {
	baseLock.Lock()
	defer baseLock.Unlock()
	baseLocked = false
}

func init() {
}

func main() {

	if _, err := config.ConfigData.LoadConfigData(); err != nil {
		log.Printf("config: %v", err)
	}
	if err := config.ConfigData.InitParams(); err != nil {
		log.Printf("InitParams: %v", err)
	}
	applyStorageMetricSettings()
	applyZabbixSettings()

	httpKey := config.ConfigData.HttpKey
	httpsKey := config.ConfigData.HttpsKey
	httpEnv := os.Getenv(httpKey)
	defer os.Setenv(httpKey, httpEnv)

	httpsEnv := os.Getenv(httpsKey)
	defer os.Setenv(httpsKey, httpsEnv)

	os.Unsetenv(httpKey)
	os.Unsetenv(httpsKey)

	s1 := os.Getenv(httpKey)
	s2 := os.Getenv(httpKey)

	_ = s1
	_ = s2
	config.DBInit()
	// 2026-12-06 (4.3): autovacuum на «горячих» таблицах метрик.
	// Партиционирование откатано (2026-12-06, по запросу пользователя).
	cmdb.TuneHotTables()

	go itilliumimport.SyncGetCU() //синхронизации с итиллиум

	/*
		if len(os.Args) > 1 {
			if os.Args[1] == "convert" {
				fmt.Println("Конвертация данных начата")
				cmdb.ConvertDatabase("default", "default-add")
				fmt.Println("Конвертация данных завершена")
			}
		}
	*/
	//c := make(chan string)
	//shedulerExit := make(chan bool)

	go itsystem.LoadITSystemSpr()

	if config.ConfigData.WorkMode == "api" {
		go grpcserver.StartServerAddr(config.ConfigData.GRPCSrvApiAddr, config.ConfigData.GRPCSrvApiPort) //grpc api
		go grpcserver.StartDBServerAddr(config.ConfigData.GRPCSrvDBAddr, config.ConfigData.GRPCSrvDBPort) //grpc db
	}

	// Инвентаризация OneView выполняется задачей oneview-inventory (см. ниже,
	// immediate=true): раньше это была отдельная стартовая горутина плюс ветка
	// ticker8, и при длинной инвентаризации два цикла могли наложиться.
	// 2026-12-06, п.4.2.

	go func() {
		if !zabbixMetricsEnabled {
			return
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		log.Printf("Сбор метрик Zabbix groupid=%d из %s каждые %s", zabbixmetrics.HostGroupID, zabbixmetrics.Endpoint, zabbixmetrics.Interval)
		if err := zabbixmetrics.Run(ctx); err != nil && err != context.Canceled {
			log.Printf("Ошибка сбора метрик zabbixmetrics: %v", err)
		}
	}()
	// Сбор метрик ОС и сведений о серверах из Microsoft SCOM (пакет
	// scommetrics, app2.json -> ConfigSCOM, только записи с Enabled=true).
	// Метрики пишутся в server_metric с Source=SCOM и только для аппаратных
	// серверов без ZabbixHostId - см. kontext/13-scom-metrics.md.
	go func() {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		scommetrics.RunAll(ctx)
	}()

	// Поминутная мощность серверов ("Present Power Reading" из Zabbix, пакет
	// zabbixpower): хранение 3 суток, суточная агрегация в 00:00.
	go func() {
		if !zabbixPowerEnabled {
			return
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		zabbixpower.RunAll(ctx)
	}()
	// То же для СХД: с 2026-12-06 (4.4) мощность СХД собирается в общем
	// проходе cmdb.CollectStorageMetrics (один опрос на массив вместо двух),
	// здесь остаётся только суточное обслуживание storagepower.
	storagepower.CollectEnabled = false
	go func() {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		storagepower.RunAll(ctx)
	}()
	go func() {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		rackpower.RunDaily(ctx)
	}()

	// Суточная агрегация метрик СХД и серверов (storage_metric_record,
	// server_metric_record): догон за 3 дня при старте, ежечасно за сегодня,
	// после полуночи - за прошедший день. Не зависит от ночного
	// SaveMetricData, см. cmdb/aggregation_scheduler.go.
	go func() {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		cmdb.RunMetricAggregation(ctx)
	}()

	log.Println("Используется : ", runtime.NumCPU(), " CPU", "Количество Goroutine: ", runtime.NumGoroutine()) //количество потоков на старте

	fmt.Println("Запуск в режиме: ", config.ConfigData.WorkMode)

	os.Setenv("GOMEMLIMIT", "6000000000")

	// Периодические задачи запускаются ниже (metrics_grpc/jobs.go): каждая в
	// своей горутине, с single-flight, джиттером и логом длительности.
	// 2026-12-06, п.4.2: раньше все периоды жили в одном select-цикле, и
	// синхронные zabbix.Get10MinutesHistory/vspheremetrics.SetMetric
	// задерживали остальные тикеры.

	cmdb.ClearOldMetric()
	cmdb.ClearOldStorageMetric()
	cmdb.ClearOldStorageEventLog()       // журнал событий СХД - ретеншен 3 суток, см. cmdb/storageeventlog.go
	cmdb.ClearOldHardwareEventLog()      // журнал изменений конфигурации серверов/корзин - ретеншен 30 суток, см. cmdb/hardwareeventlog.go
	cmdb.ClearOldVCenterAlarms()         // снятые алармы vCenter и журнал переходов - ретеншен 30 суток
	auditlog.ClearOldServerSprEventLog() // журнал ручных изменений карточек серверов - ретеншен 180 суток, см. cmdb/serversprchangelog.go

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// OneView-инвентаризация при первом запуске не перечитывает конфигурацию:
	// main уже сделал LoadConfigData/InitParams выше, повторный InitParams зря
	// перезапустил бы опрос vCenter.
	oneviewFirstRun := atomic.Bool{}
	oneviewFirstRun.Store(true)

	periodicJobs := []*periodicJob{
		// Публикация метрик vSphere в Prometheus (ранее - синхронно в select).
		newPeriodicJob("vsphere-prometheus", 20*time.Second, 2*time.Second, false, func(context.Context) {
			vspheremetrics.SetMetric()
		}),
		// Часовое обновление справочников (ранее ticker 1h).
		newPeriodicJob("hourly-refresh", time.Hour, 2*time.Minute, false, func(context.Context) {
			log.Println("START")
			log.Println("itsystem.LoadITSystemSpr() start")
			itsystem.LoadITSystemSpr()
			log.Println("cmdb.UpdateClusterSprRecords()")
			cmdb.UpdateClusterSprRecordsV2()
			cmdb.UpdatePowerStateForServers()
			log.Println("END")
		}),
		// Инвентаризация OneView: старт + каждые 6 часов (ранее отдельная
		// стартовая горутина и ticker8, без защиты от наложения).
		newPeriodicJob("oneview-inventory", 6*time.Hour, 10*time.Minute, true, func(ctx context.Context) {
			runOneViewInventory(ctx, !oneviewFirstRun.Swap(false))
		}),
		// Поминутные метрики СХД; recover() - чтобы паника в опросе одной СХД
		// не убивала весь процесс.
		newPeriodicJob("storage-metrics", config.ConfigData.EffectiveStorageMetricInterval(), 10*time.Second, false, func(context.Context) {
			defer func() {
				if r := recover(); r != nil {
					log.Println("metrics_grpc: ПАНИКА в cmdb.CollectStorageMetrics:", r)
				}
			}()
			cmdb.CollectStorageMetrics()
		}),
		// История Zabbix: раньше выполнялась СИНХРОННО в select (и ещё раз
		// синхронно на старте), блокируя остальные задачи на всё время обхода
		// хостов. Теперь - отдельная single-flight задача, первый прогон сразу.
		newPeriodicJob("zabbix-history", 10*time.Minute, 45*time.Second, true, func(context.Context) {
			if !zabbixMetricsEnabled {
				return
			}
			zabbix.Get10MinutesHistory()
		}),
		// Синхронизация с Итилиум (ранее ticker 10h + отдельный старт).
		newPeriodicJob("itillium-sync", 10*time.Hour, 5*time.Minute, true, func(context.Context) {
			itilliumimport.SyncGetCU()
		}),
		// Ежедневное обновление справочников сетей/IP (ранее ticker 24h +
		// отдельный старт).
		newPeriodicJob("network-ip-sync", 24*time.Hour, 10*time.Minute, true, func(context.Context) {
			cmdb.SyncNetworkAndIPDirectories()
		}),
		// Снимок ClusterPerf для 3D-таймлайна: ночная SaveMetricData пишет
		// детальные метрики только в 23:59, а странице /sprsrv/utilization3d
		// нужен онлайн-таймлайн за 3 суток.
		newPeriodicJob("util3d-cluster-snapshot", time.Minute, 10*time.Second, true, func(context.Context) {
			cmdb.SaveUtil3DClusterSnapshot()
		}),
		// Сработавшие алармы vCenter (triggeredAlarmState) -> БД. Первый
		// прогон сразу после старта, далее раз в 2 минуты.
		newPeriodicJob("vcenter-alarms", 2*time.Minute, 10*time.Second, true, func(ctx context.Context) {
			cmdb.SyncVCenterAlarms(ctx)
		}),
		// Снимки HostPerf/VMPerfRecord для 3D-дерева хостов/VM — раз в 5 минут.
		newPeriodicJob("util3d-object-snapshot", 5*time.Minute, 10*time.Second, true, func(context.Context) {
			cmdb.SaveUtil3DObjectSnapshot()
		}),
	}
	for _, j := range periodicJobs {
		j.start(ctx)
	}

	dailyJobs := make([]*dailyJob, 0, 2)
	// Суточное сохранение внутри metrics_grpc включается флагом
	// SaveDataScheduleEnabled. При запуске отдельного metrics_saver флаг
	// должен быть false, чтобы не было двух писателей.
	if config.ConfigData.EffectiveSaveDataScheduleEnabled() {
		dailyJobs = append(dailyJobs, newDailyJob("save-metric-data", 23*time.Hour+59*time.Minute+59*time.Second, func(context.Context) {
			cmdb.SaveMetricData()
		}))
	} else {
		log.Println("metrics_grpc: суточное сохранение VMware отключено (SaveDataScheduleEnabled=false)")
	}
	// ВРЕМЕННО ОТКЛЮЧЕНО (2026-12-18) cmdb.ClearMetricData(): глобальная очистка в 06:00
	// отключена по просьбе пользователя. Очистка in-memory Perf
	// выполняется после завершения записи каждого кластера; retention
	// остаётся только при старте metrics_grpc.
	dailyJobs = append(dailyJobs, newDailyJob("clear-metric-data", 6*time.Hour, func(context.Context) {
		// 	cmdb.ClearMetricData()
		cmdb.ClearOldMetric()
		cmdb.ClearOldStorageEventLog()
		cmdb.ClearOldHardwareEventLog()
		cmdb.ClearOldVCenterAlarms()
		auditlog.ClearOldServerSprEventLog()
	}))
	for _, j := range dailyJobs {
		j.start(ctx)
	}

	<-ctx.Done()
	vspheremetrics.GetGlobalVMInfrastructure().SetDoneVcenter()
	log.Println("Получен сигнал на завершение loadmon")
	os.Exit(0)

	if config.ConfigData.WorkMode == "api" {

		if config.ConfigData.GRPCSwitchAddr != "" {
			if err := grpcclient.RegisterWorkProcess(&config.ConfigData); err != nil {
				fmt.Println("Регистрация обработчика в GRPCSwitch:", config.ConfigData.GetSwitchAddr(), "завершилась ошибкой: ", err)
				http.Handle("/metrics", promhttp.Handler())
				log.Println("Запущен http сервер для prometheus port 9090")
				http.ListenAndServe(":9090", nil)
			} else {
				fmt.Println("Успешная регистрация обработчика в GRPCSwitch:", config.ConfigData.GetSwitchAddr())
				for {
					time.Sleep(5 * time.Second)
					//runtime.Gosched()
				}
			}
		} else {
			http.Handle("/metrics", promhttp.Handler())
			log.Println("Запущен http сервер для prometheus port 9090")
			http.ListenAndServe(":9090", nil)
		}
	} else {
		fmt.Println("Попытка запуска api сервиса из папки с конфигурацией: ", config.ConfigData.WorkMode)
	}
}

// applyStorageMetricSettings передаёт настройки опроса СХД из app2.json
// (StorageMetricIntervalSec / StorageMetricKpiIntervalSec /
// StorageMetricWorkers) в пакет cmdb. Переменных окружения нет — правило
// проекта. 2026-12-06: тяжёлые live-KPI (Unity real-time пачками по ~11 с)
// выполняются реже лёгкого опроса, чтобы не нагружать процесс.
func applyStorageMetricSettings() {
	cmdb.CollectStorageMetricsWorkers = config.ConfigData.EffectiveStorageMetricWorkers()
	cmdb.CollectStorageMetricsKpiInterval = config.ConfigData.EffectiveStorageKpiInterval()
	cmdb.CollectStorageMetricsStagger = config.ConfigData.EffectiveStorageMetricStagger()
	cmdb.NightlySaveWorkers = config.ConfigData.EffectiveNightlySaveWorkers()
	cmdb.OneViewCommitBatch = config.ConfigData.EffectiveOneViewCommitBatch()
	log.Printf("метрики СХД: период=%s, тяжёлые KPI=%s, воркеров=%d, stagger=%s; ночное сохранение: воркеров=%d; OneView commit батч=%d",
		config.ConfigData.EffectiveStorageMetricInterval(),
		config.ConfigData.EffectiveStorageKpiInterval(),
		config.ConfigData.EffectiveStorageMetricWorkers(),
		config.ConfigData.EffectiveStorageMetricStagger(),
		config.ConfigData.EffectiveNightlySaveWorkers(),
		config.ConfigData.EffectiveOneViewCommitBatch())
}

// Флаги сбора из Zabbix: при явной настройке в app2.json (ConfigZabbix /
// ConfigZabbixPower с непустым Endpoint) можно выключить соответствующий
// сбор. Без настройки поведение прежнее — оба сбора работают на значениях по
// умолчанию из пакетов.
var (
	zabbixMetricsEnabled = true
	zabbixPowerEnabled   = true
)

// applyZabbixSettings передаёт в пакеты zabbixmetrics/zabbix/zabbixpower
// параметры подключения из app2.json. Правило проекта: параметры только в
// app2.json, без переменных окружения. Пустой Endpoint означает «не
// настроено» — остаются исторические значения по умолчанию.
func applyZabbixSettings() {
	z := config.ConfigData.ConfigZabbix
	if z.Endpoint != "" {
		zabbixMetricsEnabled = z.Enabled
		zabbixmetrics.Endpoint = z.Endpoint
		if z.Token != "" {
			zabbixmetrics.Token = z.Token
		}
		if z.HostGroupID > 0 {
			zabbixmetrics.HostGroupID = z.HostGroupID
		}
		if z.IntervalSec > 0 {
			zabbixmetrics.Interval = time.Duration(z.IntervalSec) * time.Second
		}
		if z.TimeoutSec > 0 {
			zabbixmetrics.Timeout = time.Duration(z.TimeoutSec) * time.Second
		}
		if z.HistoryWindowSec > 0 {
			zabbixmetrics.HistoryWindow = time.Duration(z.HistoryWindowSec) * time.Second
		}
		zabbixmetrics.InsecureSkipVerify = z.InsecureSkipVerify
		zabbix.Configure(z.Endpoint, z.Token, z.HostGroupID)
		log.Printf("Zabbix метрики: endpoint=%s группа=%d interval=%s включено=%v",
			z.Endpoint, zabbixmetrics.HostGroupID, zabbixmetrics.Interval, zabbixMetricsEnabled)
	}
	p := config.ConfigData.ConfigZabbixPower
	if p.Endpoint != "" {
		zabbixPowerEnabled = p.Enabled
		zabbixpower.Configure(p.Endpoint, p.Token, p.HostGroupID, p.ItemName)
		if p.TimeoutSec > 0 {
			zabbixpower.Timeout = time.Duration(p.TimeoutSec) * time.Second
		}
		log.Printf("Zabbix мощность: endpoint=%s группа=%d item=%q включено=%v",
			p.Endpoint, zabbixpower.HostGroupID, zabbixpower.ItemName, zabbixPowerEnabled)
	}
}

// runOneViewInventory - полный цикл инвентаризации HPE OneView: (опционально)
// перечитывание конфигурации, сбор конфигураций, запись справочников и
// обновление томов СХД. Вынесено из старой ветки ticker8/стартовой горутины,
// чтобы задачу можно было запускать как единый single-flight job (2026-12-06,
// п.4.2): при длинной инвентаризации два цикла больше не накладываются.
//
// reloadConfig=false при первом запуске: config.LoadConfigData/InitParams уже
// вызваны в main, повторный InitParams зря перезапустил бы опрос vCenter.
func runOneViewInventory(_ context.Context, reloadConfig bool) {
	workStart := time.Now().Local()
	if reloadConfig {
		log.Println(workStart.Format("2006-01-02 15:04:05"), "Обновление данных конфигурации")
		config.ConfigData.LoadConfigData()
		config.ConfigData.InitParams()
		applyStorageMetricSettings()
		applyZabbixSettings()
		log.Println(workStart.Format("2006-01-02 15:04:05"), "Обновление данных конфигурации завершено")
	}
	ov := oneview.GetGlobalOVInfrastructure()
	log.Println("Загрузка данных по конфигурациям серверов")
	srv, err := ov.LoadServerHardwareList()
	if err != nil {
		// 2026-10-05: при частичной ошибке сбора серверы всё равно есть -
		// инвентаризацию выполняем, если что-то загружено; деактивацию
		// "не найден" защищает LastError источника OneView
		// (cmdb/serverstate_sources.go: ovCertain).
		log.Println("Ошибка загрузки данных по конфигурациям серверов: ", err)
	}
	if len(srv) > 0 {
		log.Println("Загрузка данных по конфигурациям серверов завершена. Всего серверов: ", len(srv))
		log.Println("Обновление конфигураций серверов")
		cmdb.UpdateServerInventory()
		cmdb.ReconcileServerSprRecordsTypeAndState()
		log.Println("Обновление конфигураций серверов завершено")
	}
	// 2026-12-06 (4.3): UpdateVolumeStorage вынесен из транзакционной серии
	// инвентаризации OneView в отдельную задачу - он не должен удлинять
	// цикл инвентаризации и блокировать следующий опрос; запускается после
	// неё, но самостоятельно.
	go cmdb.UpdateVolumeStorage()
}

/*
func saveClustersShedule(C chan string, shedulerExit chan bool) {
	for {
		switch <-C {
		case "start":
			cmdb.ClearStatusVolumeStorage()
			cmdb.SaveMetricData()
		case "exit":
			shedulerExit <- true
			os.Exit(3)
			return
		}
	}
}
*/
