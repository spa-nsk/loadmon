package cmdb

import (
	"context"
	"log"
	"strings"
	"time"

	"loadmon/models"
	vspheremetrics "loadmon/vspheremetrics"

	"github.com/beego/beego/v2/client/orm"
)

// VCenterAlarmRetention — сколько хранить снятые алармы и журнал переходов.
const VCenterAlarmRetention = 30 * 24 * time.Hour

// SyncVCenterAlarms опрашивает настроенные vCenter и синхронизирует
// сработавшие алармы в vcenter_alarm, журнал переходов — в
// vcenter_alarm_event, результат опроса — в vcenter_alarm_sync.
//
// Если опрос конкретного vCenter завершился ошибкой, его существующие
// активные строки не снимаются: недоступность vCenter не должна выглядеть
// как «все алармы исчезли».
func SyncVCenterAlarms(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	now := time.Now().Local()
	o := orm.NewOrm()
	for _, snap := range vspheremetrics.LoadVCenterAlarms(ctx) {
		if err := syncOneVCenterAlarms(o, snap, now); err != nil {
			log.Printf("cmdb.SyncVCenterAlarms: %s: %v", snap.Vcenter, err)
		}
	}
}

func syncOneVCenterAlarms(o orm.Ormer, snap vspheremetrics.VCenterAlarmSnapshot, now time.Time) error {
	if snap.Vcenter == "" {
		return nil
	}
	if snap.Err != nil {
		row := models.VCenterAlarmSync{
			Vcenter:    snap.Vcenter,
			LastSyncAt: now,
			LastError:  snap.Err.Error(),
			UpdatedAt:  now,
		}
		// При ошибке опроса сохраняем последние известные счётчики и время
		// успешной синхронизации — они не должны обнуляться.
		var cur models.VCenterAlarmSync
		if err := o.QueryTable("vcenter_alarm_sync").Filter("Vcenter", snap.Vcenter).One(&cur); err == nil {
			row.LastSuccessAt = cur.LastSuccessAt
			row.AlarmCount = cur.AlarmCount
			row.ActiveCount = cur.ActiveCount
			row.CriticalCount = cur.CriticalCount
		}
		return saveVCenterAlarmSync(o, row)
	}

	var existing []models.VCenterAlarm
	if _, err := o.QueryTable("vcenter_alarm").Filter("Vcenter", snap.Vcenter).All(&existing); err != nil {
		return err
	}
	byKey := make(map[string]*models.VCenterAlarm, len(existing))
	for i := range existing {
		byKey[alarmInstanceKey(existing[i].EntityId, existing[i].AlarmKey)] = &existing[i]
	}
	seen := make(map[string]bool, len(snap.Alarms))

	for _, a := range snap.Alarms {
		key := alarmInstanceKey(a.EntityId, a.AlarmKey)
		seen[key] = true
		row, ok := byKey[key]
		if !ok {
			row = &models.VCenterAlarm{
				Vcenter:     snap.Vcenter,
				AlarmKey:    a.AlarmKey,
				EntityId:    a.EntityId,
				FirstSeen:   now,
				TriggeredAt: a.TriggeredAt,
			}
			fillVCenterAlarm(row, a, now)
			if _, err := o.Insert(row); err != nil {
				log.Printf("cmdb.SyncVCenterAlarms: insert %s/%s: %v", snap.Vcenter, a.AlarmName, err)
				continue
			}
			insertVCenterAlarmEvent(o, row, models.VCenterAlarmEventTriggered, "", a.Status, "срабатывание", now)
			continue
		}

		oldStatus := row.Status
		oldAck := row.Acknowledged
		wasActive := row.Active
		fillVCenterAlarm(row, a, now)
		if !wasActive {
			// Аларм сработал повторно после снятия — начинаем новый период.
			row.FirstSeen = now
			insertVCenterAlarmEvent(o, row, models.VCenterAlarmEventTriggered, oldStatus, a.Status, "повторное срабатывание", now)
		} else {
			if oldStatus != a.Status {
				insertVCenterAlarmEvent(o, row, models.VCenterAlarmEventStatus, oldStatus, a.Status, "изменение статуса", now)
			}
			if oldAck != a.Acknowledged {
				msg := "снято подтверждение"
				if a.Acknowledged {
					msg = "подтверждено"
				}
				insertVCenterAlarmEvent(o, row, models.VCenterAlarmEventAck, oldStatus, a.Status, msg, now)
			}
		}
		if _, err := o.Update(row); err != nil {
			log.Printf("cmdb.SyncVCenterAlarms: update %s/%s: %v", snap.Vcenter, a.AlarmName, err)
		}
	}

	// Всё, что раньше было активно, но vCenter больше не отдаёт, считаем
	// снятым. Если vCenter ответил успешно, это достоверное снятие.
	for i := range existing {
		row := &existing[i]
		if !row.Active || seen[alarmInstanceKey(row.EntityId, row.AlarmKey)] {
			continue
		}
		row.Active = false
		row.ClearedAt = now
		row.LastSeen = now
		row.UpdatedAt = now
		if _, err := o.Update(row); err != nil {
			log.Printf("cmdb.SyncVCenterAlarms: clear %s/%s: %v", snap.Vcenter, row.AlarmName, err)
			continue
		}
		insertVCenterAlarmEvent(o, row, models.VCenterAlarmEventCleared, row.Status, "green", "аларм снят", now)
	}

	// Считаем по БД, чтобы учесть и только что вставленные строки.
	var activeRows []models.VCenterAlarm
	if _, err := o.QueryTable("vcenter_alarm").Filter("Vcenter", snap.Vcenter).Filter("Active", true).All(&activeRows); err != nil {
		log.Printf("cmdb.SyncVCenterAlarms: count active %s: %v", snap.Vcenter, err)
	}
	criticalCount := 0
	for i := range activeRows {
		if strings.EqualFold(activeRows[i].Status, "red") {
			criticalCount++
		}
	}
	return saveVCenterAlarmSync(o, models.VCenterAlarmSync{
		Vcenter:       snap.Vcenter,
		LastSyncAt:    now,
		LastSuccessAt: now,
		AlarmCount:    len(snap.Alarms),
		ActiveCount:   len(activeRows),
		CriticalCount: criticalCount,
		LastError:     "",
		UpdatedAt:     now,
	})
}

func alarmInstanceKey(entityID, alarmKey string) string {
	return entityID + "|" + alarmKey
}

func fillVCenterAlarm(row *models.VCenterAlarm, a vspheremetrics.VCenterAlarmInfo, now time.Time) {
	row.AlarmName = a.AlarmName
	row.AlarmDescription = a.AlarmDescription
	row.SystemName = a.SystemName
	row.EntityType = a.EntityType
	row.EntityName = a.EntityName
	row.Datacenter = a.Datacenter
	row.Cluster = a.Cluster
	row.EntityId = a.EntityId
	row.AlarmKey = a.AlarmKey
	row.Status = a.Status
	row.Active = true
	row.Acknowledged = a.Acknowledged
	row.AcknowledgedBy = a.AcknowledgedBy
	row.AcknowledgedTime = a.AcknowledgedTime
	row.TriggeredAt = a.TriggeredAt
	row.LastSeen = now
	row.ClearedAt = time.Time{}
	row.Enabled = a.Enabled
	row.UpdatedAt = now
}

func insertVCenterAlarmEvent(o orm.Ormer, row *models.VCenterAlarm, eventType int, oldStatus, newStatus, message string, now time.Time) {
	ev := &models.VCenterAlarmEvent{
		Vcenter:      row.Vcenter,
		AlarmKey:     row.AlarmKey,
		AlarmName:    row.AlarmName,
		EntityType:   row.EntityType,
		EntityId:     row.EntityId,
		EntityName:   row.EntityName,
		EventType:    eventType,
		OldStatus:    oldStatus,
		NewStatus:    newStatus,
		Acknowledged: row.Acknowledged,
		Message:      message,
		Time:         now,
	}
	if _, err := o.Insert(ev); err != nil {
		log.Printf("cmdb.SyncVCenterAlarms: insert event %s/%s: %v", row.Vcenter, row.AlarmName, err)
	}
}

func saveVCenterAlarmSync(o orm.Ormer, row models.VCenterAlarmSync) error {
	var cur models.VCenterAlarmSync
	err := o.QueryTable("vcenter_alarm_sync").Filter("Vcenter", row.Vcenter).One(&cur)
	if err == orm.ErrNoRows {
		_, err = o.Insert(&row)
		return err
	}
	if err != nil {
		return err
	}
	row.Id = cur.Id
	if row.LastSuccessAt.IsZero() {
		row.LastSuccessAt = cur.LastSuccessAt
	}
	_, err = o.Update(&row)
	return err
}

// ClearOldVCenterAlarms удаляет старые записи журнала алармов и снятые
// алармы старше VCenterAlarmRetention. Активные алармы не удаляются никогда.
func ClearOldVCenterAlarms() {
	cutoff := time.Now().Local().Add(-VCenterAlarmRetention)
	o := orm.NewOrm()
	if _, err := o.QueryTable("vcenter_alarm_event").Filter("Time__lt", cutoff).Delete(); err != nil {
		log.Printf("cmdb.ClearOldVCenterAlarms: event delete: %v", err)
	}
	if _, err := o.QueryTable("vcenter_alarm").
		Filter("Active", false).
		Filter("ClearedAt__lt", cutoff).Delete(); err != nil {
		log.Printf("cmdb.ClearOldVCenterAlarms: alarm delete: %v", err)
	}
}
