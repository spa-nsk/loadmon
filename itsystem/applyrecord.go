package itsystem

import (
	"loadmon/models"
)

// ApplyToServerSprRecord переносит в карточку сервера
// (models.ServerSprRecords) значения из записи справочника ИТ-систем и из
// атрибутов объекта Jira Assets:
//
//   - CriticalLevel - по строке ItsSystemRecord.LevelCriticality;
//   - Monitoring / Backuped - по флагам IsMonitored / IsBackuped;
//   - BusinessOwner / ITOwner / Owner (= ITOwner) / ProductOwner / Support /
//     SupportTeam / SystemType / LicensingType / SolutionType / Users /
//     Allocation - из атрибутов объекта Jira (objAttr), ЕСЛИ их удалось
//     получить (objAttrErr == nil). При ошибке запроса к Jira эти поля не
//     трогаются, чтобы не затереть уже сохранённые значения пустыми
//     строками.
//
// objAttr/objAttrErr передаются снаружи (а не запрашиваются внутри), чтобы
// вызывающий код мог кэшировать ответ Jira по ИТ-системе: импорт связей
// серверов с ИТ системами (пакет loadmon/serverlinks) обрабатывает тысячи
// строк, но обращается к Jira один раз на каждую уникальную ИТ-систему.
//
// Логика вынесена из controllers.correctServerSprRecord (2026-12-03) без
// изменения поведения - чтобы карточка сервера /sprsrv/updatebase и импорт
// связей применяли ровно один и тот же набор правил.
func ApplyToServerSprRecord(record *models.ServerSprRecords, rec models.ItSystemRecord, objAttr []ObjAttr, objAttrErr error) {
	if record == nil {
		return
	}

	switch rec.LevelCriticality {
	case "Критически важные (Vital)":
		record.CriticalLevel = 1
	case "Критические для бизнеса (Critical)":
		record.CriticalLevel = 2
	case "Важные для бизнеса (Secondary)":
		record.CriticalLevel = 3
	case "Поддерживающие (Non-priority)":
		record.CriticalLevel = 4
	}

	if rec.IsMonitored {
		record.Monitoring = 1
	} else {
		record.Monitoring = 2
	}

	if rec.IsBackuped {
		record.Backuped = 1
	} else {
		record.Backuped = 2
	}

	if objAttrErr != nil {
		return
	}

	record.BusinessOwner = GetAttributes(objAttr, "Business-owner")
	record.ITOwner = GetAttributes(objAttr, "IT-owner")
	record.Owner = record.ITOwner
	record.ProductOwner = GetAttributes(objAttr, "Product owners")
	record.Support = GetAttributes(objAttr, "Support")
	record.SupportTeam = GetAttributes(objAttr, "Support team")
	record.SystemType = GetAttributes(objAttr, "System type")
	record.LicensingType = GetAttributes(objAttr, "Licensing type")
	record.SolutionType = GetAttributes(objAttr, "Solution type")
	record.Users = GetAttributes(objAttr, "IT-System users")
	record.Allocation = GetAttributes(objAttr, "Business column")
}
