package vspheremetrics

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/vmware/govmomi/alarm"
	"github.com/vmware/govmomi/property"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

// VCenterAlarmInfo — сработавший аларм vCenter в нормализованном виде для
// синхронизации в БД (models.VCenterAlarm).
type VCenterAlarmInfo struct {
	Vcenter          string
	AlarmKey         string
	AlarmName        string
	AlarmDescription string
	SystemName       string
	EntityType       string
	EntityId         string
	EntityName       string
	Status           string
	Acknowledged     bool
	AcknowledgedBy   string
	AcknowledgedTime time.Time
	TriggeredAt      time.Time
	Enabled          bool
}

// VCenterAlarmSnapshot — результат опроса одного vCenter. Err != nil означает,
// что синхронизация по этому vCenter не удалась и текущие строки в БД для
// него нельзя считать снятыми (их нужно оставить как есть).
type VCenterAlarmSnapshot struct {
	Vcenter string
	Alarms  []VCenterAlarmInfo
	Err     error
}

// LoadVCenterAlarms опрашивает все настроенные vCenter и возвращает
// сработавшие алармы. Используется metrics_grpc/cmdb для периодической
// синхронизации в таблицы vcenter_alarm/vcenter_alarm_event/vcenter_alarm_sync.
func LoadVCenterAlarms(ctx context.Context) []VCenterAlarmSnapshot {
	infra := GetGlobalVMInfrastructure()
	out := make([]VCenterAlarmSnapshot, 0)
	if infra == nil {
		return out
	}
	for _, key := range infra.VCenterMapList.Keys() {
		vc, ok := infra.VCenterMapList.Get(key)
		if !ok || vc == nil {
			continue
		}
		alarms, err := collectVCenterAlarms(ctx, vc)
		if err != nil {
			log.Printf("vCenter alarms: %s: %v", vc.Hostname, err)
			out = append(out, VCenterAlarmSnapshot{Vcenter: vc.Hostname, Err: err})
			continue
		}
		out = append(out, VCenterAlarmSnapshot{Vcenter: vc.Hostname, Alarms: alarms})
	}
	return out
}

func collectVCenterAlarms(ctx context.Context, vc *VCenter) ([]VCenterAlarmInfo, error) {
	if vc == nil {
		return nil, fmt.Errorf("vCenter не инициализирован")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	// Отдельный таймаут на один vCenter, чтобы зависший SDK-вызов не
	// блокировал всю периодическую задачу.
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	c, err := vc.Connect()
	if err != nil {
		return nil, fmt.Errorf("подключение: %w", err)
	}
	defer c.Logout(ctx)

	pc := property.DefaultCollector(c.Client)

	// triggeredAlarmState на корневой папке содержит сработавшие алармы
	// самой папки и всех её потомков (ManagedEntity.triggeredAlarmState).
	var root mo.Folder
	if err := pc.RetrieveOne(ctx, c.Client.ServiceContent.RootFolder, []string{"triggeredAlarmState"}, &root); err != nil {
		return nil, fmt.Errorf("triggeredAlarmState: %w", err)
	}

	// Определения алармов: имя/описание/признак включённости.
	alarmDefs := map[string]mo.Alarm{}
	am := alarm.NewManager(c.Client)
	defs, err := am.GetAlarm(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("GetAlarm: %w", err)
	}
	for _, a := range defs {
		alarmDefs[a.Self.Value] = a
	}

	// Имена сущностей одним пакетным запросом; если vCenter не разрешил
	// чтение какого-то типа, просто оставим EntityName пустым.
	entityRefs := make([]types.ManagedObjectReference, 0)
	seenEntity := map[string]bool{}
	for _, st := range root.TriggeredAlarmState {
		if st.Entity.Value == "" || seenEntity[st.Entity.Value] {
			continue
		}
		seenEntity[st.Entity.Value] = true
		entityRefs = append(entityRefs, st.Entity)
	}
	entityNames := map[string]string{}
	if len(entityRefs) > 0 {
		var entities []mo.ManagedEntity
		if err := pc.Retrieve(ctx, entityRefs, []string{"name"}, &entities); err == nil {
			for _, e := range entities {
				entityNames[e.Self.Value] = e.Name
			}
		} else {
			log.Printf("vCenter alarms: %s: имена сущностей: %v", vc.Hostname, err)
		}
	}

	out := make([]VCenterAlarmInfo, 0, len(root.TriggeredAlarmState))
	for _, st := range root.TriggeredAlarmState {
		def, ok := alarmDefs[st.Alarm.Value]
		name := st.Alarm.Value
		desc := ""
		sysName := ""
		enabled := true
		if ok {
			name = def.Info.Name
			desc = def.Info.Description
			sysName = def.Info.SystemName
			enabled = def.Info.Enabled
		}
		ack := false
		if st.Acknowledged != nil {
			ack = *st.Acknowledged
		}
		ackTime := time.Time{}
		if st.AcknowledgedTime != nil {
			ackTime = *st.AcknowledgedTime
		}
		out = append(out, VCenterAlarmInfo{
			Vcenter:          vc.Hostname,
			AlarmKey:         st.Alarm.Value,
			AlarmName:        name,
			AlarmDescription: desc,
			SystemName:       sysName,
			EntityType:       st.Entity.Type,
			EntityId:         st.Entity.Value,
			EntityName:       entityNames[st.Entity.Value],
			Status:           string(st.OverallStatus),
			Acknowledged:     ack,
			AcknowledgedBy:   st.AcknowledgedByUser,
			AcknowledgedTime: ackTime,
			TriggeredAt:      st.Time,
			Enabled:          enabled,
		})
	}
	return out, nil
}
