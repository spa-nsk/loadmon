package serverlinks

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"loadmon/auditlog"
	"loadmon/itsystem"
	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
)

// importDir - каталог, в который страница /admin/importserversystems
// сохраняет загруженный файл. То же значение, что controllers.importDir (см.
// controllers/adminimportrackservers.go) и "./import" в itilliumimport - все
// импорты читают/пишут файлы из одного каталога относительно рабочего каталога
// запущенного процесса.
const importDir = "./import"

// serverLinkField - отслеживаемое поле карточки сервера: Go-имя (для отчёта
// и o.Update) и человекочитаемая подпись для колонки "Изменённые поля".
type serverLinkField struct {
	name  string
	label string
	get   func(r *models.ServerSprRecords) string
}

// serverLinkFields - поля, которые пересчитывает
// itsystem.ApplyToServerSprRecord. Порядок = порядок вывода в отчёте.
// Список намеренно совпадает с полями, которые правит карточка сервера при
// смене ИТ-системы (см. controllers/sprsrvupdatebase.go), плюс сам ITSystemKey.
var serverLinkFields = []serverLinkField{
	{"ITSystemKey", "ИТ система", func(r *models.ServerSprRecords) string { return r.ITSystemKey }},
	{"CriticalLevel", "Критичность", func(r *models.ServerSprRecords) string { return strconv.Itoa(r.CriticalLevel) }},
	{"Monitoring", "Мониторинг", func(r *models.ServerSprRecords) string { return strconv.Itoa(r.Monitoring) }},
	{"Backuped", "Резервное копирование", func(r *models.ServerSprRecords) string { return strconv.Itoa(r.Backuped) }},
	{"BusinessOwner", "Владелец от бизнеса", func(r *models.ServerSprRecords) string { return r.BusinessOwner }},
	{"ITOwner", "IT-владелец", func(r *models.ServerSprRecords) string { return r.ITOwner }},
	{"Owner", "Владелец", func(r *models.ServerSprRecords) string { return r.Owner }},
	{"ProductOwner", "Владелец продукта", func(r *models.ServerSprRecords) string { return r.ProductOwner }},
	{"Support", "Поддержка", func(r *models.ServerSprRecords) string { return r.Support }},
	{"SupportTeam", "Команда поддержки", func(r *models.ServerSprRecords) string { return r.SupportTeam }},
	{"SystemType", "Тип системы", func(r *models.ServerSprRecords) string { return r.SystemType }},
	{"LicensingType", "Лицензирование", func(r *models.ServerSprRecords) string { return r.LicensingType }},
	{"SolutionType", "Вариант решения", func(r *models.ServerSprRecords) string { return r.SolutionType }},
	{"Users", "Пользователи", func(r *models.ServerSprRecords) string { return r.Users }},
	{"Allocation", "Бизнес-направление", func(r *models.ServerSprRecords) string { return r.Allocation }},
}

// updateFields - поля ServerSprRecords, которые импорт записывает в БД. Всегда
// полный список полей, которые пересчитывает ApplyToServerSprRecord (даже
// если часть из них не изменилась): так на карточке гарантированно оказывается
// ровно то, что посчитала ИТ-система. Служебные поля - Time_Mfy/Id_User -
// добавляются отдельно (см. importRow).
var updateFields = func() []string {
	fields := make([]string, 0, len(serverLinkFields)+3)
	for _, f := range serverLinkFields {
		fields = append(fields, f.name)
	}
	return append(fields, "Time_Mfy", "TimeActiveMonitoring")
}()

// indexFields - поля, которые достаточно загрузить для сопоставления и
// сравнения "до/после" (без тяжёлых текстовых полей карточки). Индекс
// строится один раз на запуск, поэтому 6475 строк файла не дают 6475 запросов
// к БД (раньше было два запроса на строку - см. 2026-12-03).
var indexFields = func() []string {
	fields := []string{"Id", "Name", "NameFQDN", "Stat", "Active", "Type", "Vcenter", "Datacenter", "Cluster", "TimeActiveMonitoring"}
	for _, f := range serverLinkFields {
		fields = append(fields, f.name)
	}
	return fields
}()

// serverSprActiveDeactivated - значение models.ServerSprRecords.Active
// "выведен из эксплуатации". Импорт связей такие карточки НЕ трогает: они
// остаются в справочнике для истории, но привязывать к ним ИТ-систему нельзя
// (2026-12-04, по требованию пользователя: "бери в работу только те, где
// Active отличен от 2").
const serverSprActiveDeactivated = 2

// indexPageSize - размер страницы при построении индекса серверов.
const indexPageSize = 2000

// attrResult - результат запроса атрибутов объекта Jira по ИТ-системе
// (кэшируется на один запуск импорта: строк сотни/тысячи, а уникальных
// ИТ-систем заметно меньше - незачем ходить в Jira на каждую строку).
type attrResult struct {
	attr []itsystem.ObjAttr
	err  error
}

// serverIndex - снимок справочника серверов для быстрого сопоставления по
// имени: byName/byFQDN - карты имя в нижнем регистре → карточки. Записи
// Stat=666 в индекс не попадают (models.ServerSprQS), записи Active=2
// (выведены из эксплуатации) тоже не попадают - они только считаются в
// inactiveByName/inactiveByFQDN, чтобы отчёт мог объяснить, почему строка
// пропущена, а не писать «сервер не найден».
type serverIndex struct {
	byName map[string][]models.ServerSprRecords
	byFQDN map[string][]models.ServerSprRecords

	inactiveByName map[string]int
	inactiveByFQDN map[string]int

	total int
}

// loadServerIndex читает серверы страницами (по indexPageSize) и строит
// индекс по Name/NameFQDN. Загружаются только поля indexFields - этого
// достаточно и для сопоставления, и для сравнения "до/после" перед записью.
func loadServerIndex(o orm.Ormer) (*serverIndex, error) {
	idx := &serverIndex{
		byName:         make(map[string][]models.ServerSprRecords),
		byFQDN:         make(map[string][]models.ServerSprRecords),
		inactiveByName: make(map[string]int),
		inactiveByFQDN: make(map[string]int),
	}
	offset := 0
	for {
		var recs []models.ServerSprRecords
		n, err := models.ServerSprQS(o).OrderBy("Id").Limit(indexPageSize, offset).All(&recs, indexFields...)
		if err != nil {
			return nil, err
		}
		for i := range recs {
			rec := recs[i]
			name := strings.ToLower(strings.TrimSpace(rec.Name))
			fqdn := strings.ToLower(strings.TrimSpace(rec.NameFQDN))
			if rec.Active == serverSprActiveDeactivated {
				if name != "" {
					idx.inactiveByName[name]++
				}
				if fqdn != "" {
					idx.inactiveByFQDN[fqdn]++
				}
				continue
			}
			if name != "" {
				idx.byName[name] = append(idx.byName[name], rec)
			}
			if fqdn != "" {
				idx.byFQDN[fqdn] = append(idx.byFQDN[fqdn], rec)
			}
		}
		idx.total += int(n)
		if int(n) < indexPageSize {
			break
		}
		offset += indexPageSize
	}
	log.Printf("serverlinks: индекс серверов построен: %d записей (Active=2 пропущены: по Name %d, по NameFQDN %d)",
		idx.total, len(idx.inactiveByName), len(idx.inactiveByFQDN))
	return idx, nil
}

// identityKey - идентичность карточки при сопоставлении по имени.
//
// Для ВМ (Type=1) имя в справочнике НЕ уникально: одна и та же ВМ может
// существовать в разных vCenter/Datacenter/Cluster. Поэтому уникальность для
// Type=1 определяется дополнением имени размещением
// (Vcenter + Datacenter + Cluster) - по правилу пользователя (2026-12-04):
// «для всех уникальных имён считай условие правильным и обновляй ITSystemKey».
// Для остальных типов (аппаратный сервер/гипервизор) идентичность - само имя.
func identityKey(rec models.ServerSprRecords, matchField string) string {
	name := rec.Name
	if matchField == "NameFQDN" {
		name = rec.NameFQDN
	}
	key := strings.ToLower(strings.TrimSpace(name))
	if rec.Type == 1 {
		key += "|" + strings.ToLower(strings.TrimSpace(rec.Vcenter)) +
			"|" + strings.ToLower(strings.TrimSpace(rec.Datacenter)) +
			"|" + strings.ToLower(strings.TrimSpace(rec.Cluster))
	}
	return key
}

// match ищет карточки по имени: сначала по Name, затем по NameFQDN (как и
// раньше - приоритет Name).
//
// Возвращает:
//   - targets - карточки, которые нужно обновить: если у всех найденных
//     карточек идентичность разная (см. identityKey), все они считаются
//     «уникальными по имени+размещению» и обновляются (для ВМ это позволяет
//     привязать ИТ-систему к одной и той же ВМ в разных кластерах);
//   - matchField - по какому полю нашли (Name/NameFQDN);
//   - ambiguous - карточки с совпадающей идентичностью (настоящие дубли):
//     их больше одной, какая из них имелась в виду - неизвестно, строка
//     пропускается с перечнем Id.
func (idx *serverIndex) match(label string) (targets []models.ServerSprRecords, matchField string, ambiguous []models.ServerSprRecords) {
	key := strings.ToLower(strings.TrimSpace(label))
	if key == "" {
		return nil, "", nil
	}

	cands := idx.byName[key]
	matchField = "Name"
	if len(cands) == 0 {
		cands = idx.byFQDN[key]
		matchField = "NameFQDN"
	}
	if len(cands) == 0 {
		return nil, "", nil
	}

	// Если есть настоящие дубли (одинаковая идентичность), сначала пробуем
	// оставить только актуальные записи Stat=1: историческая запись рядом с
	// актуальной - обычная ситуация, дублем в описанном смысле она не является.
	if dups := duplicateByIdentity(cands, matchField); len(dups) > 0 {
		used := make([]models.ServerSprRecords, 0, len(cands))
		for i := range cands {
			if cands[i].Stat == models.ServerSprStatUsed {
				used = append(used, cands[i])
			}
		}
		if len(used) > 0 {
			cands = used
		}
		if dups = duplicateByIdentity(cands, matchField); len(dups) > 0 {
			return nil, matchField, dups
		}
	}
	return cands, matchField, nil
}

// duplicateByIdentity возвращает карточки, у которых идентичность (identityKey)
// совпадает с другой карточкой набора, то есть настоящие дубли.
func duplicateByIdentity(recs []models.ServerSprRecords, matchField string) []models.ServerSprRecords {
	if len(recs) < 2 {
		return nil
	}
	groups := make(map[string][]models.ServerSprRecords, len(recs))
	for i := range recs {
		k := identityKey(recs[i], matchField)
		groups[k] = append(groups[k], recs[i])
	}
	var dups []models.ServerSprRecords
	for _, g := range groups {
		if len(g) > 1 {
			dups = append(dups, g...)
		}
	}
	return dups
}

// batchSize - сколько строк пишется в БД одной транзакцией. Автокоммит на
// каждую строку (UPDATE + запись журнала) на sqlite стоит ~10-15 мс на
// запись: 6475 строк превращались в ~2 минуты «замершего» импорта. Пачка из
// 200 строк в одной транзакции даёт ~1 с на весь файл (замер 2026-12-03).
// Транзакция ограничена пачкой, а не всем файлом: так прогресс остаётся
// частично сохранённым, а блокировка БД не держится минутами.
const batchSize = 200

// catalogWaitTimeout - сколько ждать загрузки локального справочника
// ИТ-систем в начале импорта: после перезапуска он грузится в фоне
// (itsystem.LoadITSystemSpr), и импорт, запущенный сразу, иначе перенёс бы
// только коды без зависимых полей. Переменная (а не константа) - тесты
// зануляют ожидание.
var catalogWaitTimeout = 10 * time.Second

// Параметры предзагрузки атрибутов ИТ-систем из Jira.
const (
	// attrWorkers - сколько запросов к Jira выполняется параллельно.
	attrWorkers = 4
	// attrTimeout - таймаут одного запроса атрибутов. Короче, чем в карточке
	// (15 с): для импорта атрибуты - необязательное обогащение, лучше быстро
	// пропустить недоступную ИТ-систему, чем задерживать весь файл.
	attrTimeout = 5 * time.Second
)

// hasInactive сообщает, что по этому имени в справочнике есть карточки,
// выведенные из эксплуатации (Active=2). Они не участвуют в сопоставлении, но
// причина пропуска в отчёте должна быть точной: «выведена из эксплуатации», а
// не «сервер не найден».
func (idx *serverIndex) hasInactive(label string) bool {
	key := strings.ToLower(strings.TrimSpace(label))
	if key == "" {
		return false
	}
	return idx.inactiveByName[key] > 0 || idx.inactiveByFQDN[key] > 0
}

// runState - изменяемое состояние одного запуска импорта: кэш атрибутов Jira
// и признак, что Jira недоступна (после первой сетевой ошибки атрибуты больше
// не запрашиваются - иначе на недоступной Jira импорт "висит" на каждой новой
// ИТ-системе до таймаута HTTP-клиента).
type runState struct {
	attrs       map[string]attrResult
	jiraOff     bool
	jiraOffText string
}

// isNetworkError отличает сетевую недоступность Jira (таймаут/нет маршрута/
// DNS/отказ в соединении) от HTTP-ошибки по конкретному объекту (например,
// 404 на удалённую ИТ-систему - это быстрый ответ, из-за него отключать
// запросы ко всем остальным ИТ-системам не нужно).
func isNetworkError(err error) bool {
	var ne net.Error
	return errors.As(err, &ne)
}

// StartImport регистрирует задание импорта под ключом jobId (имя
// сохранённого файла, уникальное из-за временной метки) и запускает разбор и
// запись в отдельной горутине, сразу возвращая прогресс HTTP-хендлеру.
// apply == false - режим проверки: файл разбирается и сопоставляется, поля
// сравниваются, но в БД ничего не пишется (администратор видит, что именно
// изменится).
//
// Задание регистрируется СИНХРОННО до запуска горутины - иначе страница может
// успеть опросить статус раньше, чем задание появится в реестре.
func StartImport(jobId string, apply bool, userId int64) *Progress {
	p := newJob(jobId, apply)
	go func() {
		// Паника в горутине убивает весь процесс Go - обязательно
		// восстанавливаемся (правило проекта, см. kontext/05-conventions-and-gotchas.md).
		// Штатное завершение задания (включая ошибку чтения файла) помечает
		// сам ImportFile; здесь - только страховка от паники.
		defer func() {
			if r := recover(); r != nil {
				log.Printf("serverlinks: паника при импорте %s: %v", jobId, r)
				p.finish(fmt.Sprintf("внутренняя ошибка импорта: %v", r))
			}
		}()

		_ = ImportFile(importDir+"/"+jobId, apply, userId, p)
	}()
	return p
}

// ImportFile - синхронная обработка файла path: читает лист "1 + 1",
// сопоставляет каждую строку с карточкой сервера и переносит код ИТ-системы
// вместе с зависимыми полями. Возвращает ошибку только если файл не удалось
// прочитать или построить индекс серверов; ошибки отдельных строк
// фиксируются в прогрессе (RowResult). Помечает задание завершённым
// (Progress.finish) в любом случае - страница опроса статуса узнаёт об
// окончании и получает построчный отчёт.
func ImportFile(path string, apply bool, userId int64, p *Progress) error {
	rows, err := ReadWorkbook(path)
	if err != nil {
		log.Printf("serverlinks: чтение %s: %v", path, err)
		p.finish(err.Error())
		return err
	}
	p.setFileRows(len(rows))

	o := orm.NewOrm()

	// Индекс строится один раз: 6475 строк файла не должны означать 6475×2
	// запроса к БД (из-за этого импорт ощутимо тормозил на больших выгрузках).
	idx, err := loadServerIndex(o)
	if err != nil {
		log.Printf("serverlinks: индекс серверов: %v", err)
		p.finish("не удалось прочитать справочник серверов: " + err.Error())
		return err
	}

	// Пустой справочник ИТ-систем (Jira недоступна/не загрузилась) проверяем
	// один раз, а не на каждой строке - ImportITSystemSpr копирует весь срез.
	run := &runState{
		attrs: make(map[string]attrResult),
	}
	catalogEmpty := len(itsystem.ImportITSystemSpr()) == 0
	if catalogEmpty {
		// Справочник ИТ-систем грузится в фоне при старте процесса
		// (go itsystem.LoadITSystemSpr в main_web.go). Если импорт запустили
		// сразу после перезапуска, справочник может быть ещё пуст - тогда
		// перенеслись бы только коды без зависимых полей. Даём ему время
		// догрузиться и показываем предупреждение на странице.
		p.setCatalogEmpty(true)
		deadline := time.Now().Add(catalogWaitTimeout)
		for catalogEmpty && time.Now().Before(deadline) {
			time.Sleep(500 * time.Millisecond)
			catalogEmpty = len(itsystem.ImportITSystemSpr()) == 0
		}
		p.setCatalogEmpty(catalogEmpty)
	}
	jiraReported := false

	reportJira := func() {
		if run.jiraOff && !jiraReported {
			p.setJiraOff(run.jiraOffText)
			jiraReported = true
		}
	}

	// Атрибуты ИТ-систем грузятся ЗАРАНЕЕ и параллельно (4 воркера): иначе
	// первый заход на каждую ИТ-систему — это HTTP-запрос к Jira посреди
	// обработки строк, из-за чего импорт «замирал» на одной строке на секунды
	// (а на недоступной Jira — до системного таймаута TCP), и в интерфейсе
	// было не видно, что процесс жив (2026-12-03).
	if !catalogEmpty {
		prefetchAttributes(p, run, collectAttrKeys(rows, idx))
	}
	reportJira()

	if !apply {
		// Режим проверки: в БД ничего не пишется, транзакции не нужны.
		for _, row := range rows {
			p.setCurrent(row.Num, row.Label)
			p.addRow(importRow(o, row, false, userId, idx, run, catalogEmpty))
			reportJira()
		}
	} else {
		for start := 0; start < len(rows); start += batchSize {
			end := start + batchSize
			if end > len(rows) {
				end = len(rows)
			}
			for _, res := range applyBatch(o, rows[start:end], userId, idx, run, catalogEmpty, p, reportJira) {
				p.addRow(res)
			}
		}
	}

	snap := p.Snapshot()
	log.Printf("serverlinks: импорт %s завершён: строк=%d, обновлено=%d, без изменений=%d, пропущено=%d, jira_off=%v",
		path, len(rows), snap.Updated, snap.Unchanged, snap.Skipped, run.jiraOff)
	p.finish("")
	return nil
}

// collectAttrKeys собирает уникальные ключи объектов Jira (ItSystemRecord.Key)
// по кодам ИТ-систем ТОЛЬКО для тех строк, которые действительно будут
// применены: имя заполнено, сервер найден однозначно, код ИТ-системы заполнен.
// Так предзагрузка не ходит в Jira за ИТ-системами строк, которые всё равно
// будут пропущены (например, сервер не найден).
func collectAttrKeys(rows []Row, idx *serverIndex) []string {
	seen := make(map[string]struct{}, len(rows)/4+1)
	keys := make([]string, 0, len(rows)/4+1)
	for _, row := range rows {
		if row.Label == "" || row.ITSystemKey == "" {
			continue
		}
		targets, _, ambiguous := idx.match(row.Label)
		if len(ambiguous) > 0 || len(targets) == 0 {
			continue
		}
		itsysRec, ok := itsystem.GetITSystemRec(row.ITSystemKey)
		if !ok || itsysRec.Key == "" {
			continue
		}
		if _, dup := seen[itsysRec.Key]; dup {
			continue
		}
		seen[itsysRec.Key] = struct{}{}
		keys = append(keys, itsysRec.Key)
	}
	return keys
}

// fetchAttrs - запрос атрибутов объекта Jira. Переменная (а не прямой вызов),
// чтобы тесты могли подменить сеть: prefetchAttributes проверяется без
// реального Jira.
var fetchAttrs = itsystem.GetITSystemObjectAttributesCtx

// prefetchAttributes загружает атрибуты объектов Jira параллельно (attrWorkers
// воркеров, attrTimeout на запрос) и складывает результат в run.attrs —
// дальше importRow берёт готовое из кэша и не ждёт сеть на каждой строке.
//
// Если Jira недоступна (сетевая ошибка), предзагрузка останавливается по
// «предохранителю»: остальные ИТ-системы не запрашиваются, в прогрессе
// выставляется флаг jira_off, а строки обновляются без атрибутов (код,
// критичность, мониторинг, резервное копирование всё равно переносятся).
func prefetchAttributes(p *Progress, run *runState, keys []string) {
	if len(keys) == 0 {
		return
	}
	p.setAttrTotal(len(keys))
	log.Printf("serverlinks: предзагрузка атрибутов ИТ-систем: %d уникальных, воркеров %d", len(keys), attrWorkers)

	type fetchResult struct {
		key  string
		attr []itsystem.ObjAttr
		err  error
	}

	jobs := make(chan string)
	results := make(chan fetchResult, attrWorkers)
	var stop atomic.Bool
	var wg sync.WaitGroup

	go func() {
		defer close(jobs)
		for _, key := range keys {
			if stop.Load() {
				return
			}
			jobs <- key
		}
	}()

	for i := 0; i < attrWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for key := range jobs {
				if stop.Load() {
					continue
				}
				ctx, cancel := context.WithTimeout(context.Background(), attrTimeout)
				attr, err := fetchAttrs(ctx, key)
				cancel()
				if err != nil && isNetworkError(err) {
					stop.Store(true)
				}
				results <- fetchResult{key: key, attr: attr, err: err}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	done := 0
	for r := range results {
		run.attrs[r.key] = attrResult{attr: r.attr, err: r.err}
		if r.err != nil {
			if isNetworkError(r.err) && !run.jiraOff {
				run.jiraOff = true
				run.jiraOffText = r.err.Error()
				p.setJiraOff(run.jiraOffText)
				log.Printf("serverlinks: Jira недоступна (%v) - атрибуты ИТ-систем больше не запрашиваются", r.err)
			} else {
				log.Printf("serverlinks: атрибуты объекта %s: %v", r.key, r.err)
			}
		}
		done++
		p.setAttrProgress(done)
	}
}

// applyBatch пишет пачку строк одной транзакцией. Если внутри пачки случилась
// ошибка БД (или не удалось открыть/закоммитить транзакцию), транзакция
// откатывается и вся пачка обрабатывается построчно в автокоммите: так один
// проблемный UPDATE не отменяет остальные строки, а результат в отчёте
// совпадает с тем, что реально осталось в БД.
//
// Результаты возвращаются только после успешного COMMIT - счётчики прогресса
// не должны опережать фактическое состояние базы.
func applyBatch(o orm.Ormer, batch []Row, userId int64, idx *serverIndex, run *runState, catalogEmpty bool, p *Progress, reportJira func()) []RowResult {
	trn, err := o.Begin()
	if err != nil {
		log.Printf("serverlinks: не удалось открыть транзакцию (%v) - пачка из %d строк пойдёт в автокоммите", err, len(batch))
		return applyBatchAutocommit(o, batch, userId, idx, run, catalogEmpty, p, reportJira)
	}

	results := make([]RowResult, 0, len(batch))
	for _, row := range batch {
		p.setCurrent(row.Num, row.Label)
		res := importRow(trn, row, true, userId, idx, run, catalogEmpty)
		reportJira()
		if res.dbErr != nil {
			log.Printf("serverlinks: ошибка записи в пачке (%v) - пачка из %d строк повторяется в автокоммите", res.dbErr, len(batch))
			if rbErr := trn.Rollback(); rbErr != nil {
				log.Printf("serverlinks: rollback: %v", rbErr)
			}
			return applyBatchAutocommit(o, batch, userId, idx, run, catalogEmpty, p, reportJira)
		}
		results = append(results, res)
	}

	if err := trn.Commit(); err != nil {
		log.Printf("serverlinks: commit пачки (%v) - пачка из %d строк повторяется в автокоммите", err, len(batch))
		return applyBatchAutocommit(o, batch, userId, idx, run, catalogEmpty, p, reportJira)
	}
	return results
}

// applyBatchAutocommit - резервный построчный путь (без общей транзакции):
// используется, если транзакция недоступна или не удалась. Медленнее на
// sqlite (коммит на каждую строку), зато изолирует ошибки отдельных строк.
func applyBatchAutocommit(o orm.Ormer, batch []Row, userId int64, idx *serverIndex, run *runState, catalogEmpty bool, p *Progress, reportJira func()) []RowResult {
	results := make([]RowResult, 0, len(batch))
	for _, row := range batch {
		p.setCurrent(row.Num, row.Label)
		res := importRow(o, row, true, userId, idx, run, catalogEmpty)
		reportJira()
		results = append(results, res)
	}
	return results
}

// importRow обрабатывает одну строку файла: находит карточку сервера по
// индексу, применяет к ней ИТ-систему и (в режиме apply) сохраняет изменения.
// o - orm.QueryExecutor, а не orm.Ormer: функция вызывается и с обычным
// orm.NewOrm(), и внутри транзакции пачки (orm.TxOrmer), см. applyBatch.
func importRow(o orm.QueryExecutor, row Row, apply bool, userId int64, idx *serverIndex, run *runState, catalogEmpty bool) RowResult {
	res := RowResult{
		Row:        row.Num,
		Label:      row.Label,
		ITSystemID: row.ITSystemKey,
	}

	if row.Label == "" {
		res.Status = StatusSkipped
		res.Message = "не заполнено имя сервера (колонка Label)"
		return res
	}
	if row.ITSystemKey == "" {
		res.Status = StatusSkipped
		res.Message = "не заполнен код ИТ-системы (колонка CMDB ID)"
		return res
	}

	targets, matchField, ambiguous := idx.match(row.Label)
	if len(ambiguous) > 0 {
		res.Status = StatusSkipped
		res.Message = fmt.Sprintf("найдено несколько карточек с одинаковым именем и размещением (%d) - неоднозначное сопоставление: %s",
			len(ambiguous), joinServerIds(ambiguous))
		return res
	}
	if len(targets) == 0 {
		res.Status = StatusSkipped
		if idx.hasInactive(row.Label) {
			res.Message = "карточка выведена из эксплуатации (Active=2) - импорт такие записи не обновляет"
		} else {
			res.Message = "сервер не найден по Name/NameFQDN"
		}
		return res
	}

	names := make([]string, 0, len(targets))
	for i := range targets {
		names = append(names, targets[i].Name)
	}
	res.ServerName = strings.Join(names, "; ")
	res.ServerCount = len(targets)
	res.MatchField = matchField
	if len(targets) == 1 {
		res.ServerId = targets[0].Id
	}

	// Общая для строки часть: код ИТ-системы и её атрибуты вычисляются один
	// раз, затем применяются к каждой найденной карточке (для ВМ Type=1 их
	// может быть несколько - см. identityKey/match).

	// зависимые поля - ровно тем же кодом, что и карточка сервера при выборе
	// ИТ-системы; атрибуты Jira запрашиваются один раз на ИТ-систему и
	// перестают запрашиваться, если Jira недоступна (см. runState).
	itsysRec, itsysOK := itsystem.GetITSystemRec(row.ITSystemKey)
	res.ITSystemOK = itsysOK
	if itsysOK {
		ar, cached := run.attrs[itsysRec.Key]
		if !cached {
			switch {
			case run.jiraOff:
				ar.err = errors.New("Jira недоступна в этом запуске")
			default:
				ar.attr, ar.err = itsystem.GetITSystemObjectAttributes(itsysRec.Key)
				if ar.err != nil {
					log.Printf("serverlinks: атрибуты ИТ-системы %s (%s) недоступны: %v",
						itsysRec.Key, row.ITSystemKey, ar.err)
					if isNetworkError(ar.err) {
						run.jiraOff = true
						run.jiraOffText = ar.err.Error()
						log.Printf("serverlinks: Jira недоступна (%v) - атрибуты ИТ-систем в этом запуске больше не запрашиваются", ar.err)
					}
				}
			}
			run.attrs[itsysRec.Key] = ar
		}
		if ar.err != nil {
			if run.jiraOff {
				res.Message = "атрибуты ИТ-системы не получены (Jira недоступна) - обновлены критичность/мониторинг/резервное копирование"
			} else {
				res.Message = "атрибуты ИТ-системы не получены (ошибка Jira) - обновлены критичность/мониторинг/резервное копирование"
			}
		}
	} else {
		if catalogEmpty {
			res.Message = "справочник ИТ-систем пуст (Jira недоступна) - перенесён только код"
		} else {
			res.Message = "код не найден в справочнике ИТ-систем - перенесён без корректировки зависимых полей"
		}
	}

	var attr []itsystem.ObjAttr
	var attrErr error
	if itsysOK {
		if ar, cached := run.attrs[itsysRec.Key]; cached {
			attr, attrErr = ar.attr, ar.err
		}
	}

	now := time.Now().Local()
	changedSet := make(map[string]bool, len(serverLinkFields))
	changedOrder := make([]string, 0, len(serverLinkFields))
	beforeRecs := make([]models.ServerSprRecords, 0, len(targets))
	afterRecs := make([]models.ServerSprRecords, 0, len(targets))
	for i := range targets {
		before := targets[i]
		after := before
		after.ITSystemKey = row.ITSystemKey
		if itsysOK {
			itsystem.ApplyToServerSprRecord(&after, itsysRec, attr, attrErr)
		}
		// как в карточке: постановка на мониторинг фиксирует дату, если она
		// ещё не заполнена (иначе карточка покажет "включён" без даты).
		if after.Monitoring == 1 && after.TimeActiveMonitoring.IsZero() {
			after.TimeActiveMonitoring = now
		}
		for _, label := range changedFields(&before, &after) {
			if !changedSet[label] {
				changedSet[label] = true
				changedOrder = append(changedOrder, label)
			}
		}
		beforeRecs = append(beforeRecs, before)
		afterRecs = append(afterRecs, after)
	}

	if len(changedOrder) == 0 {
		res.Status = StatusUnchanged
		if res.Message == "" {
			res.Message = "карточка уже содержит эти значения"
		}
		return res
	}
	res.Changed = changedOrder

	if !apply {
		res.Status = StatusPreview
		return res
	}

	fields := updateFields
	if userId > 0 {
		fields = append(append([]string{}, updateFields...), "Id_User")
	}
	for i := range afterRecs {
		afterRecs[i].Time_Mfy = now
		if userId > 0 {
			afterRecs[i].Id_User = userId
		}
		if _, err := o.Update(&afterRecs[i], fields...); err != nil {
			res.Status = StatusSkipped
			res.Changed = nil
			res.Message = fmt.Sprintf("ошибка сохранения: %v", err)
			res.dbErr = err
			return res
		}
		// Журнал изменений карточки сервера (server_spr_event_log) - чтобы
		// правки, сделанные импортом, были видны в истории карточки так же,
		// как правки через форму /sprsrv/updatebase.
		auditlog.LogServerSprRecordChange(o, &beforeRecs[i], &afterRecs[i])
	}

	res.Status = StatusUpdated
	return res
}

// changedFields возвращает подписи полей, реально изменившихся между before и
// after (в порядке serverLinkFields).
func changedFields(before, after *models.ServerSprRecords) []string {
	var out []string
	for _, f := range serverLinkFields {
		if f.get(before) != f.get(after) {
			out = append(out, f.label)
		}
	}
	return out
}

// joinServerIds - "Id=1 (имя), Id=2 (имя)" для сообщения о неоднозначности;
// для ВМ (Type=1) дополнительно показывается размещение, иначе одинаковые имена
// из разных кластеров в сообщении не различить.
func joinServerIds(recs []models.ServerSprRecords) string {
	parts := make([]string, 0, len(recs))
	for i := range recs {
		label := fmt.Sprintf("Id=%d (%s)", recs[i].Id, recs[i].Name)
		if recs[i].Type == 1 {
			place := make([]string, 0, 3)
			for _, p := range []string{recs[i].Vcenter, recs[i].Datacenter, recs[i].Cluster} {
				if p = strings.TrimSpace(p); p != "" {
					place = append(place, p)
				}
			}
			if len(place) > 0 {
				label += " [" + strings.Join(place, "/") + "]"
			}
		}
		parts = append(parts, label)
	}
	return strings.Join(parts, ", ")
}
