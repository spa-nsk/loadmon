package cmdb

import (
	"context"
	"fmt"
	"loadmon/grpcclient"
	"loadmon/savedatalock"
	vsphere "loadmon/vspheremetrics"
	"log"
	"sort"

	//"loadmon/itsystem"
	models "loadmon/models"
	"sync"
	"sync/atomic"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

var (
	//nilPointerError string = "Ожидался указатель на переменную, отличный от nil"
	timeOutError string = "Превышено время ожидания"
)

// NightlySaveWorkers - число воркеров ночного сохранения кластеров/хостов/ВМ.
// Задаётся из app2.json в metrics_grpc; по умолчанию 2 (временно с
// 2026-12-20, раньше 4 после 2026-12-06: на каждый кластер не запускаются
// две безусловные горутины).
var NightlySaveWorkers = 2

// saveMetricMu не даёт ночной очистке ClearMetricData сработать, пока
// SaveMetricData ещё пишет вчерашние данные. Раньше ClearMetricData
// запускалась в 02:59 (6-часовая задача очистки временно отключена) независимо от сохранения и очищала in-memory Perf
// за вчера, пока ночное сохранение ещё работало: кластеры, до которых
// очередь не дошла, теряли данные, а параллельное чтение/очистка могли
// привести к падению процесса. Очистка теперь ждёт завершения записи.
var saveMetricMu sync.Mutex

var (
	nightlyPoolOnce sync.Once
	nightlyPool     chan func()
	nightlyPoolWG   sync.WaitGroup
)

// nightlySubmit ставит задачу в пул ночного сохранения (2-32 воркера).
func nightlySubmit(f func()) {
	nightlyPoolOnce.Do(func() {
		n := NightlySaveWorkers
		if n <= 0 {
			n = 2
		}
		if n > 32 {
			n = 32
		}
		nightlyPool = make(chan func(), 256)
		for i := 0; i < n; i++ {
			go func() {
				for task := range nightlyPool {
					task()
				}
			}()
		}
	})
	nightlyPoolWG.Add(1)
	nightlyPool <- func() {
		defer nightlyPoolWG.Done()
		defer func() {
			if r := recover(); r != nil {
				saveLog.Println("cmdb.nightlySubmit: ПАНИКА в фоновой задаче ночного сохранения:", r)
			}
		}()
		f()
	}
}

// WaitNightlyTasks ждёт завершения всех задач пула (перед концом ночного
// сохранения, чтобы агрегаты не считались по недописанным данным).
func WaitNightlyTasks() {
	nightlyPoolWG.Wait()
}

// vmPerfRetention - срок хранения детальных ("сырых") метрик загрузки ВМ
// (таблица vm_perf, models.VMPerfRecord) - по требованию 3 суток; за более
// давние периоды доступны только суточные агрегированные записи vm_record
// (models.VMRecord, хранятся без отдельного ограничения времени, как и
// раньше). См. также controllers/adminmetricsexport.go - выбор источника
// данных (детальный vm_perf/zabbix_item или суточный vm_record) для
// единообразной выгрузки метрик опирается на эту же границу в 3 суток.
const vmPerfRetention = time.Hour * 24 * 3

// datastorePerfRetention - срок хранения сырых снимков метрик датасторов
// (datastore_perf) для отчётов «за 3 суток» и «посуточно».
const datastorePerfRetention = time.Hour * 24 * 30

// serverMetricRetention - срок хранения поминутных снимков server_metric
// (models.ServerMetric, "сырые" детальные метрики аппаратных серверов из
// Zabbix, заполняется пакетом zabbixmetrics) - по требованию 1 месяц (30
// суток). За более давние периоды доступна только суточная агрегация
// server_metric_record (models.ServerMetricRecord,
// cmdb/saveservermetricrecord.go), хранящаяся без отдельного ограничения
// времени.
//
// ⚠️ Это значение СОЗНАТЕЛЬНО отличается от detailedPeriodLimit
// (controllers/adminmetricsexport.go, 3 суток) и от vmPerfRetention (см.
// выше, тоже 3 суток) - detailedPeriodLimit остаётся 3 суток и по-прежнему
// определяет, когда единообразная выгрузка метрик переключается с
// "подробного" (поминутного) режима на "по дням": для периодов длиннее 3
// суток выгрузка использует server_metric_record, даже если "сырые" данные
// в server_metric на самом деле ещё физически есть (хранятся до 30 суток).
// Это не ошибка - для vm_perf принцип "retention == detailedPeriodLimit"
// работает, потому что оба значения равны; для server_metric эти два срока
// осознанно разведены, и наличие "сырых" данных дольше 3 суток пока не
// используется выгрузкой напрямую (при необходимости - отдельная доработка
// adminmetricsexport.go, а не этой константы).
const serverMetricRetention = time.Hour * 24 * 30

// ClearOldMetric удаляет из таблиц vm_perf (детальные метрики ВМ, срок
// хранения - vmPerfRetention, см. выше), server_metric (детальные метрики
// аппаратных серверов из Zabbix, срок хранения - serverMetricRetention, см.
// выше), cluster_perf (тоже vmPerfRetention - таймлайн 3D-страницы
// /sprsrv/utilization3d строится за 3 суток) и insight_vm_perf записи
// метрик производительности старше срока хранения, порциями по 1000 строк.
func ClearOldMetric() {

	currentTime := time.Now().Local() //запоминаем текущее время
	currentTime = time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 0, 0, 0, 0, time.Local)
	o := orm.NewOrm()
	count := int64(0)
	for {
		res, err := o.Raw("DELETE FROM vm_perf WHERE id IN (SELECT id FROM vm_perf WHERE start <=? LIMIT 1000)", currentTime.Add(-vmPerfRetention)).Exec()
		if err != nil {
			fmt.Println("Ошибка удаления старых записей из таблицы vm_perf", err)
			break
		} else {
			num, _ := res.RowsAffected()
			count += num
			if num == 0 {
				break
			}
		}
	}
	fmt.Println("Удалено :", count, "записей старее", vmPerfRetention.String(), "из таблицы vm_perf")
	count = int64(0)
	for {
		res, err := o.Raw("DELETE FROM datastore_perf WHERE id IN (SELECT id FROM datastore_perf WHERE start <= ? LIMIT 1000)", currentTime.Add(-datastorePerfRetention)).Exec()
		if err != nil {
			fmt.Println("Ошибка удаления старых записей из таблицы datastore_perf", err)
			break
		}
		num, _ := res.RowsAffected()
		count += num
		if num == 0 {
			break
		}
	}
	fmt.Println("Удалено :", count, "записей старее", datastorePerfRetention.String(), "из таблицы datastore_perf")
	count = int64(0)
	for {
		res, err := o.Raw("DELETE FROM server_metric WHERE id IN (SELECT id FROM server_metric WHERE collected_at <=? LIMIT 1000)", currentTime.Add(-serverMetricRetention)).Exec()
		if err != nil {
			fmt.Println("Ошибка удаления старых записей из таблицы server_metric", err)
			break
		} else {
			num, _ := res.RowsAffected()
			count += num
			if num == 0 {
				break
			}
		}
	}
	fmt.Println("Удалено :", count, "записей старее", serverMetricRetention.String(), "из таблицы server_metric")
	ClearOldStorageMetric()
	count = int64(0)
	for {
		res, err := o.Raw("DELETE FROM cluster_perf WHERE id IN (SELECT id FROM cluster_perf WHERE start <=? LIMIT 1000)", currentTime.Add(-vmPerfRetention)).Exec()
		if err != nil {
			fmt.Println("Ошибка удаления старых записей из таблицы cluster_perf", err)
			break
		} else {
			num, _ := res.RowsAffected()
			count += num
			if num == 0 {
				break
			}
		}
	}
	fmt.Println("Удалено :", count, "записей старее", vmPerfRetention.String(), "из таблицы cluster_perf")
	count = int64(0)
	for {
		res, err := o.Raw("DELETE FROM insight_vm_perf WHERE id IN (SELECT id FROM insight_vm_perf WHERE time <=? LIMIT 1000)", currentTime.Add(-time.Hour*24)).Exec()
		if err != nil {
			fmt.Println("Ошибка удаления старых записей из таблицы insight_vm_perf", err)
			break
		} else {
			num, _ := res.RowsAffected()
			count += num
			if num == 0 {
				break
			}
		}
	}
	fmt.Println("Удалено :", count, "записей старее 1 дня из таблицы insight_vm_perf")
}

// SaveClusterInfo() функция для сохранения данных по кластерам, хостам и виртуальным машинам
func SaveMetricData() {
	saveMetricMu.Lock()
	defer saveMetricMu.Unlock()

	releaseLock, acquired, lockErr := savedatalock.Acquire(context.Background())
	if lockErr != nil {
		log.Printf("cmdb.SaveMetricData: не удалось взять advisory lock суточного сохранения: %v", lockErr)
		return
	}
	if !acquired {
		log.Printf("cmdb.SaveMetricData: суточное сохранение уже выполняется другим процессом — пропуск")
		return
	}
	defer releaseLock()

	logPath, closeSaveLog := beginSaveMetricLog()
	defer closeSaveLog()
	fmtdate := "02.01.2006 15:04:05.000"
	currentTime := time.Now().Local() //запоминаем текущее время
	saveLog.Printf("%s Запись данных кластеров, хостов и виртуальных машин в базу (лог: %s)", currentTime.Format(fmtdate), logPath)

	// ИСПРАВЛЕНО (2026-09-30, по жалобе пользователя "для отчёта Метрики СХД
	// за период не формируются агрегированные данные за сутки, приходится
	// запускать storagemetrics -aggregate <дата>"): суточная агрегация
	// метрик СХД (SaveStorageMetricRecord) и метрик Zabbix
	// (SaveServerMetricRecord) НИКАК не связаны с vSphere/vCenter, но раньше
	// обе вызывались ПОСЛЕ блока сохранения кластеров/хостов/ВМ и поэтому
	// пропускались целиком, если этот блок завершался ошибкой (ранний
	// `return` при ошибке grpcclient.LoadClusterSpr) или паниковал внутри
	// цикла по clList - а этот блок выполняется РОВНО РАЗ В СУТКИ (в
	// 23:59:59, см. metrics_grpc/metrics_grpc.go), т.е. единственная ночная
	// попытка агрегации СХД срывалась целиком из-за постороннего сбоя
	// vSphere-части, без единой записи в логе, объясняющей пропажу. Теперь
	// блок сохранения кластеров/хостов/ВМ вынесен в saveVMwareMetricData
	// (ниже) и обёрнут в recover(), а SaveServerMetricRecord/
	// SaveStorageMetricRecord вызываются БЕЗУСЛОВНО, независимо от его
	// результата.
	if saveVMwareMetricData(currentTime) {
		// Кластеры, исчезнувшие из vCenter в течение дня, всё это время
		// оставались в памяти (Stale) - теперь их история записана, можно
		// удалять до следующего дня. Вызываем через gRPC, чтобы код был
		// общим для metrics_grpc и отдельного metrics_saver.
		if removed, perr := grpcclient.PruneStaleClusters(); perr != nil {
			saveLog.Printf("cmdb.SaveMetricData: ошибка PruneStaleClusters через gRPC: %v", perr)
		} else {
			saveLog.Printf("cmdb.SaveMetricData: удалено исчезнувших кластеров из памяти: %d", removed)
		}

		// Подстраховка: после обхода всех кластеров ещё раз полностью чистим
		// in-memory Perf за сохранённые сутки. Обычно кластеры уже очищены
		// по одному сразу после записи (см. clearClusterMetricDataRange);
		// полный проход нужен на случай, если какой-то кластер не попал в
		// список или его точечная очистка не удалась.
		dayStart, dayEnd := metricDayRange(currentTime)
		saveLog.Printf("cmdb.SaveMetricData: итоговая полная очистка in-memory Perf за %s — %s",
			dayStart.Format("02.01.2006 15:04:05"), dayEnd.Format("02.01.2006 15:04:05"))
		InitPerfMetricPeriodAndReloadConfig(1, dayStart, dayEnd)
	}

	// Суточная агрегация server_metric/storage_metric отсюда УБРАНА
	// (2026-10-02): её выполняет независимый планировщик
	// cmdb.RunMetricAggregation (cmdb/aggregation_scheduler.go) - догон при
	// старте, ежечасно за сегодня и окончательно за прошедший день после
	// полуночи. Здесь она зависела от vSphere-части, которая идёт часами, и
	// срывалась при её зависании или перезапуске процесса.

	//  for !atomic.CompareAndSwapInt32(&flDelOldVMMetrics, 1, 0) {
	//      runtime.Gosched()
	//  }

	saveLog.Printf("%s Запись данных завершена.", time.Now().Local().Format(fmtdate))
}

// metricDayRange возвращает границы суток для момента t (локальное время).
func metricDayRange(t time.Time) (time.Time, time.Time) {
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return start, start.Add(24*time.Hour - time.Nanosecond)
}

// clearClusterMetricDataRange освобождает in-memory Perf одного кластера
// (хосты и ВМ этого кластера) за уже сохранённые сутки. Вызывается сразу
// после SaveClusterData, чтобы не держать историю до конца ночного цикла.
// Используется точный ключ vcenter/datacenter/cluster — при одинаковых
// именах кластеров в разных vCenter чужие данные не затрагиваются.
func clearClusterMetricDataRange(cl *vsphere.Cluster, firstTime, endTime time.Time) {
	if cl == nil {
		return
	}
	start := time.Now()
	saveLog.Printf("Очистка in-memory Perf кластера %s за %s — %s",
		cl.Name, firstTime.Format("02.01.2006 15:04:05"), endTime.Format("02.01.2006 15:04:05"))
	if err := grpcclient.ClearAllMetricByKey(cl.Vcenter, cl.Datacenter, cl.Name, "all", firstTime, endTime); err != nil {
		saveLog.Printf("Очистка in-memory Perf кластера %s завершилась с ошибкой: %v", cl.Name, err)
		return
	}
	saveLog.Printf("In-memory Perf кластера %s очищен за %s", cl.Name, time.Since(start).Round(time.Millisecond))
}

// saveVMwareMetricData выполняет vSphere-часть SaveMetricData - загрузку
// справочника кластеров и сохранение данных по кластерам/хостам/ВМ
// (SaveClusterData для каждого кластера). Вынесена в отдельную функцию и
// обёрнута в recover() (2026-09-30, см. комментарий в SaveMetricData) ровно
// для того, чтобы ошибка или паника здесь не мешала SaveServerMetricRecord/
// SaveStorageMetricRecord в SaveMetricData выполниться в этом же цикле - обе
// эти агрегации логически независимы от vSphere.
func saveVMwareMetricData(currentTime time.Time) (completed bool) {
	defer func() {
		if r := recover(); r != nil {
			saveLog.Println("cmdb.SaveMetricData: ПАНИКА в vSphere-части (сохранение кластеров/хостов/ВМ), пропущена только эта часть цикла:", r)
			completed = false
		}
	}()

	// Справочник и список кластеров - через gRPC, как в рабочем варианте:
	// metrics_grpc может быть перезапущен незадолго до 23:59, и его
	// локальный ClusterMapList ещё не полон. gRPC-сервер (в т.ч. вынесенный
	// в отдельный процесс) отдаёт уже собранный снимок, а не частичную
	// память сохраняющего процесса.
	clusterSpr, err := grpcclient.LoadClusterSpr("all", "all", "all")
	if err != nil || clusterSpr == nil {
		saveLog.Println("cmdb.SaveMetricData: grpcclient.LoadClusterSpr вернул ошибку - сохранение кластеров/хостов/ВМ пропущено в этом цикле (суточная агрегация СХД/Zabbix ниже по коду НЕ пострадает):", err)
		return false
	}

	// LoadClusterSortSizeList отдаёт текущие кластеры по убыванию числа
	// хостов, затем ВМ, затем точек метрик. Порядок сохраняем: воркеры
	// берут задачи с начала списка, поэтому самые большие кластеры
	// стартуют первыми.
	clList := grpcclient.LoadClusterSortSizeList("all", "all")
	currentByKey := make(map[string]*vsphere.ClusterShort, len(clList))
	ordered := make([]string, 0, len(clusterSpr)+len(clList))
	seen := make(map[string]struct{}, len(clList))
	for _, clShort := range clList {
		if clShort == nil {
			continue
		}
		key := fmt.Sprintf("%s/%s/%s", clShort.Vcenter, clShort.Datacenter, clShort.Name)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		currentByKey[key] = clShort
		ordered = append(ordered, key)
	}

	// Сохраняем не только текущий снимок, но и активные кластеры из
	// справочника: кластер мог исчезнуть из vCenter уже после того, как
	// накопил метрики за записываемые сутки. Его история всё равно должна
	// попасть в cluster_record. Таких кластеров нет в отсортированном
	// снимке, поэтому они идут после текущих, в порядке ключа.
	extra := make([]string, 0)
	for key, spr := range clusterSpr {
		if spr != nil && spr.Stat == 1 {
			if _, ok := seen[key]; !ok {
				extra = append(extra, key)
			}
		}
	}
	sort.Strings(extra)
	ordered = append(ordered, extra...)
	count := len(ordered)
	workers := NightlySaveWorkers
	if workers <= 0 {
		workers = 2
	}
	if workers > 32 {
		workers = 32
	}
	var failed atomic.Bool
	saveLog.Printf("cmdb.SaveMetricData: vSphere-часть: кластеров=%d (справочник=%d, текущих=%d), воркеров=%d, параллельное сохранение",
		count, len(clusterSpr), len(currentByKey), workers)

	startAll := time.Now()
	dayStart, dayEnd := metricDayRange(currentTime)
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, key := range ordered {
		sem <- struct{}{}
		wg.Add(1)
		go func(idx int, clusterKey string) {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				if r := recover(); r != nil {
					saveLog.Printf("cmdb.SaveMetricData: ПАНИКА при сохранении кластера %s: %v", clusterKey, r)
					failed.Store(true)
				}
			}()
			start := time.Now()
			clShort, inCurrent := currentByKey[clusterKey]
			var cl *vsphere.Cluster
			if inCurrent {
				cl = grpcclient.GetClusterMedium(clShort.Vcenter, clShort.Datacenter, clShort.Name)
			}
			if cl == nil {
				// Кластера уже нет в текущем снимке gRPC-сервера - сохраняем
				// хотя бы суточную запись по справочнику, с теми метриками,
				// которые успели накопиться (если сервер их ещё отдаёт).
				if spr := clusterSpr[clusterKey]; spr != nil {
					cl = &vsphere.Cluster{
						Vcenter:    spr.Vcenter,
						Datacenter: spr.Datacenter,
						Name:       spr.Name,
						ClusterID:  spr.ClusterId,
						TypeWork:   spr.TypeWork,
					}
					saveLog.Printf("Кластер отсутствует в текущем снимке vCenter, сохраняем запись по справочнику: %s", clusterKey)
				} else {
					saveLog.Printf("Ошибка получения данных кластера %s", clusterKey)
					failed.Store(true)
					return
				}
			}
			notData := "нет данных"
			if cl.Datacenter == notData || cl.Name == notData || cl.HostFlag {
				saveLog.Printf("Пропускаем одиночный хост или если данные не заполнены: %d/%d %s", idx+1, count, cl.Name)
				clearClusterMetricDataRange(cl, dayStart, dayEnd)
				return
			}
			saveLog.Printf("запись кластера: %d/%d %s (старт, %.2fs ожидания)", idx+1, count, cl.Name, time.Since(start).Seconds())
			SaveClusterData(cl, clusterSpr, currentTime)
			saveLog.Printf("кластер %s сохранён за %s", cl.Name, time.Since(start).Round(time.Millisecond))
			clearClusterMetricDataRange(cl, dayStart, dayEnd)
		}(i, key)
	}
	wg.Wait()
	// Дожидаемся задач пула (UpdateVMDatacenterNames/UpdateClusterDatacenterNames),
	// иначе ночная агрегация может стартовать по недописанным данным.
	WaitNightlyTasks()
	saveLog.Printf("cmdb.SaveMetricData: vSphere-часть завершена, кластеров=%d, ошибки=%v, длительность=%s", count, failed.Load(), time.Since(startAll).Round(time.Millisecond))

	// Ночная CheckServerSprRecordsExistence удалена 2026-10-02: статусы
	// справочника серверов приводит в порядок единое правило
	// (ReconcileServerSprRecordsTypeAndState, раз в час и раз в 6 часов).
	// Если хотя бы один кластер не сохранился, не удаляем Stale-кластеры:
	// пусть доживут до следующей попытки, даже если их Perf уже частично
	// очищен - лучше сохранить историю позже, чем потерять её сейчас.
	return !failed.Load()
}

// ClearMetricData определяет период (текущие либо предыдущие сутки) и запускает очистку
// метрик производительности за этот период через InitPerfMetricPeriodAndReloadConfig.
func ClearMetricData() {
	var (
		now, firstTime, endTime time.Time
	)
	currentTime := time.Now().Local() //запоминаем текущее время

	now = currentTime

	mode := 0

	// Плановая 6-часовая задача очистки временно отключена (2026-12-18);
	// функция оставлена для ручного/будущего вызова. До полудня трактуем
	// вызов как очистку вчерашних данных, даже если ночное сохранение ещё
	// выполняется и очистка ждёт его mutex. После полудня — текущие сутки.
	//
	// ИСПРАВЛЕНО 2026-09-01: было `now.Hour() > 23`, что для Go time.Time
	// НИКОГДА не выполняется (Hour() всегда возвращает 0-23) - ветка mode=1
	// была недостижимым мёртвым кодом, и функция всегда работала в режиме
	// mode=2 ("вчера"). При фиксированном расписании (~02:59) это давало
	// правильный результат случайно, но при изменении времени запуска в
	// будущем привело бы к очистке не того периода без каких-либо ошибок в
	// логах. См. kontext/05-conventions-and-gotchas.md.
	if now.Hour() < 12 {
		mode = 2
		now = now.AddDate(0, 0, -1)
		firstTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		endTime = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 59, time.Local)
	} else {
		mode = 1
		firstTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		endTime = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 59, time.Local)
	}

	// Цель очистки фиксируем до ожидания: если ночное сохранение идёт
	// дольше полудня, нельзя после его завершения вдруг очистить уже
	// сегодняшние данные (режим определяется по времени старта очистки).
	// Ждём завершения SaveMetricData, чтобы не удалить Perf, которое
	// запись ещё не успела прочитать.
	if !saveMetricMu.TryLock() {
		saveLog.Printf("ClearMetricData: ожидаю завершения ночного сохранения, очистка периода %s — %s",
			firstTime.Format("02.01.2006 15:04:05"), endTime.Format("02.01.2006 15:04:05"))
		saveMetricMu.Lock()
	}
	defer saveMetricMu.Unlock()
	InitPerfMetricPeriodAndReloadConfig(mode, firstTime, endTime) //очистка метрик
}

// ClearClusterMetricData определяет период (текущие либо предыдущие сутки) и очищает
// метрики производительности указанного кластера через grpcclient.ClearMetric.
func ClearClusterMetricData(cluster string) {
	var (
		now, firstTime, endTime time.Time
	)
	currentTime := time.Now().Local() //запоминаем текущее время

	now = currentTime

	mode := 0

	// ИСПРАВЛЕНО 2026-09-04: было `now.Hour() > 23`, что для Go time.Time
	// НИКОГДА не выполняется (Hour() всегда 0-23) - та же тавтология, что
	// уже была исправлена 2026-09-01 в ClearMetricData (см.
	// kontext/05-conventions-and-gotchas.md). ClearClusterMetricData
	// вызывается прямо из cmdb.SaveMetricData (см. вызов
	// ClearClusterMetricData(cl.Name) выше в этом файле), а SaveMetricData
	// по расписанию всегда запускается в 23:59:59 (см. FirstTime в
	// metrics_grpc/metrics_grpc.go) - то есть now.Hour() в момент вызова
	// всегда 23, и функция систематически чистила cluster_perf ЗА ВЧЕРА
	// вместо ЗА СЕГОДНЯ для кластера, у которого не оказалось данных на
	// этом прогоне. Условие приведено к тому же виду, что и в
	// ClearMetricData: "недавно наступила полночь" (now.Hour() < 4) -
	// чистим вчера, иначе - сегодня.
	if now.Hour() < 4 {
		mode = 2
		now = now.AddDate(0, 0, -1)
		firstTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		endTime = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 59, time.Local)
	} else {
		mode = 1
		firstTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		endTime = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 59, time.Local)
	}

	//InitPerfMetricPeriodAndReloadConfig(mode, firstTime, endTime) //очистка метрик

	fmtdate := "02.01.2006 15:04:05.000"
	saveLog.Print(mode, ") Очистка метрик с ", firstTime.Format(fmtdate), " по ", endTime.Format(fmtdate), "\n")
	s, err := grpcclient.ClearMetric(cluster, firstTime, endTime)
	if err != nil || s.State != 0 {
		saveLog.Print("Очистка метрик завершилась с ошибкой:", err, s.Details, "\n")
	}
}

// InitPerfMetricPeriodAndReloadConfig очищает метрики производительности по всем кластерам
// за указанный период времени через grpcclient.ClearMetric.
func InitPerfMetricPeriodAndReloadConfig(mode int, firstTime, endTime time.Time) error {
	//приостановить сбор метрик
	//перезагрузить конфигурацию
	//возобновить сбор метрик
	//удалить метрики за прошлые сутки
	//произвести необходимые обновления данных
	fmtdate := "02.01.2006 15:04:05.000"
	fmt.Print(mode, " Очистка метрик с ", firstTime.Format(fmtdate), " по ", endTime.Format(fmtdate), "\n")
	s, err := grpcclient.ClearMetric("all", firstTime, endTime)
	if err != nil || s.State != 0 {
		fmt.Print("Очистка метрик завершилась с ошибкой:", err, s.Details, "\n")
		return err
	}
	return nil
}

// InitPerfMetricPeriodAndReloadConfigByKey очищает метрики производительности указанного
// кластера (по ключу vsphere.ClusterShort) за заданный период времени.
func InitPerfMetricPeriodAndReloadConfigByKey(mode int, key vsphere.ClusterShort, firstTime, endTime time.Time) {
	//приостановить сбор метрик
	//перезагрузить конфигурацию
	//возобновить сбор метрик
	//удалить метрики за прошлые сутки
	//произвести необходимые обновления данных
	fmtdate := "02.01.2006 15:04:05.000"
	fmt.Print(mode, " Очистка метрик с ", firstTime.Format(fmtdate), " по ", endTime.Format(fmtdate), "\n")
	grpcclient.ClearAllMetricByKey(key.Vcenter, key.Datacenter, key.Name, "all", firstTime, endTime)
}

// сохраняем данные кластера
func SaveClusterData(cl *vsphere.Cluster, clusterSpr map[string]*models.ClusterSprRecords, currentTime time.Time) {
	start := time.Now()
	saveLog.Printf("\tSaveClusterData %s: старт (vcenter=%s, datacenter=%s)", cl.Name, cl.Vcenter, cl.Datacenter)
	// поиск информации о кластере в справочнике кластеров
	clId := int64(0)
	//produtcion := int(0)
	cls, ok := clusterSpr[fmt.Sprintf("%s/%s/%s", cl.Vcenter, cl.Datacenter, cl.Name)]
	if ok { // кластер найден
		// Копия, чтобы параллельные кластеры не меняли общий объект справочника.
		cp := *cls
		cls = &cp
		clId = cls.Id // запоминаем id код из справочника
		//production := cls.Production
		cls.ClusterId = cl.ClusterID
		cls.TypeWork = cl.TypeWork
		cls.Time_Mfy = currentTime
		cls.Stat = 1
		// Через gRPC, как в рабочем варианте: справочник может обновляться
		// отдельным процессом/сервисом БД, а не только этим.
		if _, status := grpcclient.UpdateClusterSprRecord(cls); status != 1 {
			saveLog.Println("\t\tcmdb.SaveClusterData: ошибка обновления cluster_spr_records:", cl.Name)
			// clId уже известен из справочника - историю всё равно пишем.
		}

	} else {
		//rec := models.ClusterSprRecords{Vcenter: cl.Vcenter, Datacenter: cl.Datacenter, Name: cl.Name, Time_Mfy: time.Now().Local()}
		rec := models.ClusterSprRecords{Vcenter: cl.Vcenter, Datacenter: cl.Datacenter, Name: cl.Name, TypeWork: cl.TypeWork, Time_Mfy: currentTime, ClusterId: cl.ClusterID}
		rec.Stat = 1
		var status int
		clId, status = grpcclient.AddClusterSprRecord(&rec)
		if status != 1 {
			saveLog.Println("\t\tcmdb.SaveClusterData: ошибка вставки cluster_spr_records:", cl.Name)
			// Пишем историю с ClusterId=0: лучше сохранить метрики, чем
			// потерять весь день из-за ошибки справочника.
			clId = 0
		}
	}
	clusterId, perf, err := SaveClusterRecord(cl, clId, currentTime)
	if err != nil {
		saveLog.Println("\t\tcmdb.SaveClusterData: ошибка записи cluster_record, история хостов/ВМ сохраняется с clusterId=0:", cl.Name, err)
	} else {
		saveLog.Printf("\t\tSaveClusterData %s: cluster_record_id=%d", cl.Name, clusterId)
	}
	// Сырые метрики кластера (cluster_perf, 3 суток) сохраняем в том же
	// суточном блоке, что и ClusterRecord. perf получен через gRPC, поэтому
	// блок выполняется и в metrics_saver, где нет in-process vspheremetrics.
	safeClusterStep(cl, "SaveClusterPerf", func() { SaveClusterPerf(clusterId, perf) })
	// Каждый шаг изолирован: ошибка/паника в одном не должна отменять
	// остальные и терять уже собранные данные.
	safeClusterStep(cl, "SaveStorageVolumes", func() { SaveStorageVolumes(cl) })
	safeClusterStep(cl, "SaveHostRecord", func() { SaveHostRecord(cl, clusterId, currentTime) })
	safeClusterStep(cl, "SaveVMRecord", func() { SaveVMRecord(cl, clusterId, currentTime) })

	// UpdateVMDatacenterNames (VMSprRecord.DatacenterName - код ЦОД по
	// текущему физическому ESXi хосту ВМ) запускается ОТДЕЛЬНОЙ горутиной
	// ПАРАЛЛЕЛЬНО с SaveVMRecord выше, а не встроена в него - по прямому
	// указанию пользователя (см. cmdb/vmdatacentername.go). Использует
	// собственное соединение через grpcclient/orm, поэтому безопасна для
	// параллельного вызова.
	// ПЕРЕИМЕНОВАНО (2026-09-30) из UpdateVMDatastoreNames - опечатка.
	// 2026-12-06 (4.3): не безлимитные горутины на каждый кластер, а пул
	// NightlySaveWorkers (2-32).
	nightlySubmit(func() { UpdateVMDatacenterNames(cl) })

	// UpdateClusterDatacenterNames (ClusterSprRecords.DatacenterName -
	// объединённый список кодов ЦОД всех ESXi гипервизоров кластера) - по
	// той же схеме: отдельная функция, отдельная горутина, не встроена в
	// сохранение метрик (см. cmdb/clusterdatacentername.go). clId - Id
	// записи в cluster_spr_records, уже известный на этот момент выше.
	// ПЕРЕИМЕНОВАНО (2026-09-30) из UpdateClusterDatastoreNames - опечатка.
	nightlySubmit(func() { UpdateClusterDatacenterNames(cl, clId) })
	saveLog.Printf("\tSaveClusterData %s: завершено за %s", cl.Name, time.Since(start).Round(time.Millisecond))
}

// safeClusterStep выполняет шаг сохранения кластера, не давая панике
// прервать запись остальных сущностей этого кластера.
func safeClusterStep(cl *vsphere.Cluster, name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			saveLog.Printf("\t\tcmdb.SaveClusterData: ПАНИКА в %s для кластера %s: %v", name, cl.Name, r)
		}
	}()
	f()
}

// возврат mapStorSys, mapStorSysWWN
// LoadStorageSpr загружает из справочника storage_systems активные системы хранения и
// строит две карты: по краткому имени СХД и по маске WWN, для последующего сопоставления
// томов с системами хранения.
