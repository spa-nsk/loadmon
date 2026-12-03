package serverlinks

import (
	"fmt"
	"log"
	"strconv"
	"strings"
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

// attrResult - результат запроса атрибутов объекта Jira по ИТ-системе
// (кэшируется на один запуск импорта: строк десятки/сотни, а уникальных
// ИТ-систем заметно меньше - незачем ходить в Jira на каждую строку).
type attrResult struct {
	attr []itsystem.ObjAttr
	err  error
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
// прочитать; ошибки отдельных строк фиксируются в прогрессе (RowResult).
// Помечает задание завершённым (Progress.finish) в любом случае - страница
// опроса статуса узнаёт об окончании и получает построчный отчёт.
func ImportFile(path string, apply bool, userId int64, p *Progress) error {
	rows, err := ReadWorkbook(path)
	if err != nil {
		log.Printf("serverlinks: чтение %s: %v", path, err)
		p.finish(err.Error())
		return err
	}
	p.setFileRows(len(rows))

	o := orm.NewOrm()
	attrs := make(map[string]attrResult)
	// Пустой справочник ИТ-систем (Jira недоступна/не загрузилась) проверяем
	// один раз, а не на каждой строке - ImportITSystemSpr копирует весь срез.
	catalogEmpty := len(itsystem.ImportITSystemSpr()) == 0

	for _, row := range rows {
		p.tick()
		p.addRow(importRow(o, row, apply, userId, attrs, catalogEmpty))
	}

	snap := p.Snapshot()
	log.Printf("serverlinks: импорт %s завершён: строк=%d, обновлено=%d, без изменений=%d, пропущено=%d",
		path, len(rows), snap.Updated, snap.Unchanged, snap.Skipped)
	p.finish("")
	return nil
}

// importRow обрабатывает одну строку файла: находит карточку сервера,
// применяет к ней ИТ-систему и (в режиме apply) сохраняет изменения.
func importRow(o orm.Ormer, row Row, apply bool, userId int64, attrs map[string]attrResult, catalogEmpty bool) RowResult {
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

	matches, matchField, err := findServers(o, row.Label)
	if err != nil {
		res.Status = StatusSkipped
		res.Message = fmt.Sprintf("ошибка поиска карточки сервера: %v", err)
		return res
	}
	switch len(matches) {
	case 0:
		res.Status = StatusSkipped
		res.Message = "сервер не найден по Name/NameFQDN"
		return res
	case 1:
		// обычный случай
	default:
		res.Status = StatusSkipped
		res.Message = fmt.Sprintf("найдено несколько карточек (%d) - неоднозначное сопоставление: %s",
			len(matches), joinServerIds(matches))
		return res
	}

	rec := matches[0]
	res.ServerName = rec.Name
	res.ServerId = rec.Id
	res.MatchField = matchField

	before := rec
	rec.ITSystemKey = row.ITSystemKey

	// зависимые поля - ровно тем же кодом, что и карточка сервера при выборе
	// ИТ-системы; атрибуты Jira запрашиваются один раз на ИТ-систему.
	itsysRec, itsysOK := itsystem.GetITSystemRec(row.ITSystemKey)
	res.ITSystemOK = itsysOK
	if itsysOK {
		ar, cached := attrs[itsysRec.Key]
		if !cached {
			ar.attr, ar.err = itsystem.GetITSystemObjectAttributes(itsysRec.Key)
			if ar.err != nil {
				log.Printf("serverlinks: атрибуты ИТ-системы %s (%s) недоступны: %v",
					itsysRec.Key, row.ITSystemKey, ar.err)
			}
			attrs[itsysRec.Key] = ar
		}
		itsystem.ApplyToServerSprRecord(&rec, itsysRec, ar.attr, ar.err)
	} else {
		if catalogEmpty {
			res.Message = "справочник ИТ-систем пуст (Jira недоступна) - перенесён только код"
		} else {
			res.Message = "код не найден в справочнике ИТ-систем - перенесён без корректировки зависимых полей"
		}
	}

	now := time.Now().Local()
	// как в карточке: постановка на мониторинг фиксирует дату, если она ещё
	// не заполнена (иначе карточка покажет "включён" без даты постановки).
	if rec.Monitoring == 1 && rec.TimeActiveMonitoring.IsZero() {
		rec.TimeActiveMonitoring = now
	}

	changed := changedFields(&before, &rec)
	if len(changed) == 0 {
		res.Status = StatusUnchanged
		res.Message = "карточка уже содержит эти значения"
		return res
	}
	res.Changed = changed

	if !apply {
		res.Status = StatusPreview
		return res
	}

	rec.Time_Mfy = now
	fields := updateFields
	if userId > 0 {
		rec.Id_User = userId
		fields = append(append([]string{}, updateFields...), "Id_User")
	}
	if _, err := o.Update(&rec, fields...); err != nil {
		res.Status = StatusSkipped
		res.Changed = nil
		res.Message = fmt.Sprintf("ошибка сохранения: %v", err)
		return res
	}

	// Журнал изменений карточки сервера (server_spr_event_log) - чтобы
	// правки, сделанные импортом, были видны в истории карточки так же, как
	// правки через форму /sprsrv/updatebase.
	auditlog.LogServerSprRecordChange(o, &before, &rec)

	res.Status = StatusUpdated
	return res
}

// findServers ищет карточки сервера по имени: сначала по Name, затем по
// NameFQDN (регистронезависимо, без учёта регистра - как в остальных местах
// проекта используется __iexact). Записи с Stat=666 исключены
// models.ServerSprQS. Если найдено несколько карточек, предпочтение отдаётся
// записи со Stat=ServerSprStatUsed; если их всё равно несколько - возвращается
// неоднозначный результат (вызывающий код пропускает строку).
func findServers(o orm.Ormer, label string) ([]models.ServerSprRecords, string, error) {
	var recs []models.ServerSprRecords
	if _, err := models.ServerSprQS(o).Filter("Name__iexact", label).All(&recs); err != nil {
		return nil, "", err
	}
	field := "Name"
	if len(recs) == 0 {
		if _, err := models.ServerSprQS(o).Filter("NameFQDN__iexact", label).All(&recs); err != nil {
			return nil, "", err
		}
		field = "NameFQDN"
	}
	if len(recs) > 1 {
		used := make([]models.ServerSprRecords, 0, len(recs))
		for i := range recs {
			if recs[i].Stat == models.ServerSprStatUsed {
				used = append(used, recs[i])
			}
		}
		if len(used) == 1 {
			recs = used
		}
	}
	return recs, field, nil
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

// joinServerIds - "Id=1 (имя), Id=2 (имя)" для сообщения о неоднозначности.
func joinServerIds(recs []models.ServerSprRecords) string {
	parts := make([]string, 0, len(recs))
	for i := range recs {
		parts = append(parts, fmt.Sprintf("Id=%d (%s)", recs[i].Id, recs[i].Name))
	}
	return strings.Join(parts, ", ")
}
