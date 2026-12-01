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

	go func() {
		ov := oneview.GetGlobalOVInfrastructure()
		log.Println("Загрузка данных по конфигурациям серверов")
		srv, err := ov.LoadServerHardwareList()
		if err != nil {
			// 2026-10-05: при частичной ошибке сбора (C) серверы всё равно
			// есть - инвентаризацию выполняем, если что-то загружено;
			// деактивацию "не найден" защищает LastError источника OneView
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
		cmdb.UpdateVolumeStorage() // вернул но надо проверить и дорабатывать
	}()
	//	runtime.GOMAXPROCS(runtime.NumCPU())
	go func() {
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
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		zabbixpower.RunAll(ctx)
	}()
	// То же для СХД (Unity, Huawei) и суточные итоги шкафов/ЦОД (00:10).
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

	now := time.Now().Local()
	FirstTime := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, time.Local) //!!!!!!!!!!!!!!!!!! исправить на 23
	//FirstTime := time.Date(now.Year(), now.Month(), now.Day(), 13, 00, 0, 0, time.Local) //!!!!!!!!!! отладка

	//  FirstTime := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 55, 00, 0, time.Local) //!!!!!!!!!!!!!!!!! исправить на 23

	timewait := FirstTime.Sub(now)
	cleartime := timewait + time.Hour*3
	log.Println("Запуск сохранения кластеров через: ", timewait.String())
	timer := time.NewTimer(timewait)

	log.Println("Запуск очистки метрик через: ", cleartime.String())
	timer2 := time.NewTimer(cleartime)

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(time.Minute * time.Duration(60))
	defer ticker.Stop()

	//ticker2 := time.NewTicker(time.Minute * time.Duration(30))
	//defer ticker2.Stop()

	ticker4 := &time.Ticker{}
	defer ticker4.Stop() // сделано специально несмотря на недопустимое значение в текущий момент

	ticker9 := &time.Ticker{}
	defer ticker9.Stop() // сделано специально несмотря на недопустимое значение в текущий момент

	ticker8 := time.NewTicker(time.Hour * time.Duration(6)) //
	defer ticker8.Stop()

	ticker10 := time.NewTicker(time.Second * time.Duration(20)) //

	tickerItillium := time.NewTicker(time.Hour * time.Duration(10)) //
	defer tickerItillium.Stop()

	tickerZabbix := time.NewTicker(time.Minute * time.Duration(10))
	defer tickerZabbix.Stop()

	// tickerNetworkIP - ежедневное автообновление справочников сетей/IP-адресов
	// (cmdb.SyncNetworkAndIPDirectories, см. её комментарий) из полей
	// ServerSprRecords.Network/IPAddress/MacAddress (2026-09-16, по запросу
	// пользователя "делай автообновление 1 раз в сутки после сохранения
	// метрик"). Сделан ОТДЕЛЬНЫМ независимым суточным тикером (а не хвостом
	// конкретного case ниже, например ticker4/timer.C, который относится
	// только к сохранению метрик vSphere) - ServerSprRecords пополняется
	// несколькими независимыми источниками с разными таймерами (VMware -
	// ticker4/timer, HPE OneView - ticker8, Zabbix - tickerZabbix), поэтому
	// привязка к любому ОДНОМУ из них не гарантировала бы отражения данных
	// от остальных. Первый запуск - сразу при старте приложения (см. вызов
	// cmdb.SyncNetworkAndIPDirectories() ниже, рядом с cmdb.ClearOldMetric()
	// и остальной стартовой инициализацией), далее - раз в 24 часа по тикеру.
	tickerNetworkIP := time.NewTicker(time.Hour * time.Duration(24))
	defer tickerNetworkIP.Stop()

	tickerStorageMetrics := time.NewTicker(time.Minute)
	defer tickerStorageMetrics.Stop()
	// (2026-09-04) Сбор поминутных метрик производительности СХД был
	// отключён здесь (tickerStorageMetrics.Stop() сразу после создания) -
	// оставался только сбор конфигурации СХД (ticker8, не трогается этой
	// правкой). 2026-09-22, по запросу пользователя "вернёмся к обработке
	// метрик из СХД" - сбор включён обратно (Stop() ниже убран). К этому
	// моменту в cmdb/collectstoragemetrics.go добавлены живые KPI и для
	// Lenovo (через новые методы SDK lenovostorage.GetAnalysedVolumeStatistics/
	// GetAnalysedControllerStatistics - см. их комментарии), не только для
	// Unity, как раньше. Для Huawei Dorado/OceanStor живых KPI (IOPS/
	// throughput/latency) по-прежнему НЕТ - используемый SDK
	// (github.com/lovi-cloud/go-dorado-sdk) не содержит performance-
	// эндпоинтов, а официальную схему REST performance_statistic
	// (двухшаговый subscribe/query, зависящий от версии прошивки) не
	// удалось достоверно подтвердить из документации Huawei, доступной в
	// этой среде - см. kontext/11-storage-metrics.md. Для Huawei
	// собирается только % использования пулов (как и раньше).

	cmdb.ClearOldMetric()
	cmdb.ClearOldStorageMetric()
	cmdb.ClearOldStorageEventLog()       // журнал событий СХД - ретеншен 3 суток, см. cmdb/storageeventlog.go
	cmdb.ClearOldHardwareEventLog()      // журнал изменений конфигурации серверов/корзин - ретеншен 30 суток, см. cmdb/hardwareeventlog.go
	auditlog.ClearOldServerSprEventLog() // журнал ручных изменений карточек серверов - ретеншен 180 суток, см. cmdb/serversprchangelog.go
	zabbix.Get10MinutesHistory()
	go cmdb.SyncNetworkAndIPDirectories() // первый запуск - сразу при старте, далее - по tickerNetworkIP раз в 24ч (см. ниже)

	go func() {
		for {
			select {
			case <-sigs:
				//              ticker2.Stop()
				ticker4.Stop()
				ticker8.Stop()
				ticker9.Stop()
				ticker10.Stop()
				tickerNetworkIP.Stop()
				tickerStorageMetrics.Stop()
				vspheremetrics.GetGlobalVMInfrastructure().SetDoneVcenter()
				//c <- "exit" // завершить обработчик сохранения кластеров
				log.Println("Получен сигнал на завершение loadmon")
				os.Exit(0)
			case <-ticker10.C:
				vspheremetrics.SetMetric()
			case <-tickerItillium.C:
				go itilliumimport.SyncGetCU() //синхронизации с итиллиум
			case <-ticker8.C:
				go func() {
					workStart := time.Now().Local()
					log.Println(workStart.Format("2006-01-02 15:04:05"), "Обновление данных конфигурации")
					config.ConfigData.LoadConfigData()
					config.ConfigData.InitParams()
					log.Println(workStart.Format("2006-01-02 15:04:05"), "Обновление данных конфигурации завершено")
					ov := oneview.GetGlobalOVInfrastructure()
					log.Println("Загрузка данных по конфигурациям серверов")
					ov.LoadServerHardwareList()
					log.Println(workStart.Format("2006-01-02 15:04:05"), "Обновление конфигураций серверов")
					//cmdb.UpdateHwSprHP()
					cmdb.UpdateServerInventory()
					cmdb.ReconcileServerSprRecordsTypeAndState()
					log.Println(workStart.Format("2006-01-02 15:04:05"), "Обновление конфигураций серверов завершено")
					cmdb.UpdateVolumeStorage() //убираем до лучших времен. Нужно переопределить список СХД |||| вернул но надо проверить и дорабатывать
				}()

			case <-ticker4.C:
				//c <- "start" // запустить сохранение кластеров
				// cmdb.ClearStatusVolumeStorage() убрана (бланкетно сбрасывала
				// Status=0 у ВСЕХ StorageVolumes, включая тома, привязанные к
				// СХД-API, а не только к vSphere-датасторам этого цикла - см.
				// kontext/05-conventions-and-gotchas.md, раздел про СХД).
				// Сброс/пересбор статуса vSphere-датасторов теперь выполняет
				// сам cmdb.SaveStorageVolumes (через cmdb.SaveMetricData),
				// локально по каждому успешно пересканированному кластеру -
				// см. cmdb/savestorage.go:resetClusterStorageVolumesStatus.
				go func() {
					cmdb.SaveMetricData()
				}()

			case <-timer.C:
				//c <- "start"                             // запустить сохранение кластеров
				ticker4 = time.NewTicker(time.Hour * time.Duration(24)) //инициировать запуск каждые 24 часа
				go func() {
					cmdb.SaveMetricData()
				}()

			case <-ticker9.C:
				go func() {
					cmdb.ClearMetricData() // запустить очистку метрик
					// cmdb.ClearOldMetric() сама вызывает cmdb.ClearOldStorageMetric()
					// (см. cmdb/savemetric_orchestration.go) - раньше он ещё раз
					// вызывался и тут, т.е. дважды подряд на каждый цикл (не баг,
					// вторая итерация ничего не находит, но лишняя работа/шум в логе)
					cmdb.ClearOldMetric()                // и из базы (включая storage_metric)
					cmdb.ClearOldStorageEventLog()       // и журнала событий СХД (ретеншен 3 суток)
					cmdb.ClearOldHardwareEventLog()      // и журнала изменений конфигурации (ретеншен 30 суток)
					auditlog.ClearOldServerSprEventLog() // и журнала изменений карточек серверов (ретеншен 180 суток)
				}()

			case <-timer2.C:
				ticker9 = time.NewTicker(time.Hour * time.Duration(24)) //инициировать запуск каждые 24 часа
				go func() {
					cmdb.ClearMetricData() // запустить очистку метрик
					// cmdb.ClearOldMetric() сама вызывает cmdb.ClearOldStorageMetric()
					// (см. cmdb/savemetric_orchestration.go) - раньше он ещё раз
					// вызывался и тут, т.е. дважды подряд на каждый цикл (не баг,
					// вторая итерация ничего не находит, но лишняя работа/шум в логе)
					cmdb.ClearOldMetric()                // и из базы (включая storage_metric)
					cmdb.ClearOldStorageEventLog()       // и журнала событий СХД (ретеншен 3 суток)
					cmdb.ClearOldHardwareEventLog()      // и журнала изменений конфигурации (ретеншен 30 суток)
					auditlog.ClearOldServerSprEventLog() // и журнала изменений карточек серверов (ретеншен 180 суток)
				}()

			case <-tickerNetworkIP.C:
				go cmdb.SyncNetworkAndIPDirectories()

			case <-tickerZabbix.C:
				zabbix.Get10MinutesHistory()

			case <-tickerStorageMetrics.C:
				// Доп. страховка (2026-09-03) поверх recover() внутри самой
				// cmdb.CollectStorageMetrics/cmdb.SyncStorageHardwareForSystem
				// (см. комментарии там) - непойманная паника в этой горутине
				// иначе убивает ВЕСЬ процесс metrics_grpc, а не только опрос
				// одной СХД.
				go func() {
					defer func() {
						if r := recover(); r != nil {
							log.Println("metrics_grpc: ПАНИКА в cmdb.CollectStorageMetrics:", r)
						}
					}()
					cmdb.CollectStorageMetrics()
				}()

			case <-ticker.C:
				go func() {
					log.Println("START")
					log.Println("itsystem.LoadITSystemSpr() start")
					itsystem.LoadITSystemSpr()
					t := time.Now().Local()
					log.Println("cmdb.UpdateClusterSprRecords()")
					cmdb.UpdateClusterSprRecordsV2()
					cmdb.UpdatePowerStateForServers()
					if t.Hour() >= 4 && t.Hour() < 10 {
						//cmdb.ReportDownload()
						//cmdb.ReportImport()
					}
					log.Println("END")
				}()
			}
		}
	}()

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
