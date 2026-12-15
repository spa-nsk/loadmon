package models

import "time"

// VCenterAlarm — текущее/последнее известное состояние сработавшего аларма
// vCenter. Строка обновляется при синхронизации; когда vCenter перестаёт
// отдавать срабатывание, Active=false и заполняется ClearedAt (история
// переходов дополнительно пишется в vcenter_alarm_event).
type VCenterAlarm struct {
	Id               int64
	Vcenter          string `orm:"size(255);index"`
	AlarmKey         string `orm:"size(255)"`
	AlarmName        string `orm:"size(512)"`
	AlarmDescription string `orm:"type(text);null"`
	SystemName       string `orm:"size(512);null"`
	EntityType       string `orm:"size(64);index"`
	EntityId         string `orm:"size(255)"`
	EntityName       string `orm:"size(512);index"`
	Datacenter       string `orm:"size(255);index"`
	Cluster          string `orm:"size(255);index"`
	Status           string `orm:"size(16);index"`
	Active           bool   `orm:"index"`
	Acknowledged     bool
	AcknowledgedBy   string    `orm:"size(255);null"`
	AcknowledgedTime time.Time `orm:"null"`
	TriggeredAt      time.Time `orm:"null"`
	FirstSeen        time.Time
	LastSeen         time.Time
	ClearedAt        time.Time `orm:"null"`
	Enabled          bool
	UpdatedAt        time.Time
}

// TableName возвращает имя таблицы БД для VCenterAlarm.
func (a *VCenterAlarm) TableName() string { return "vcenter_alarm" }

// TableIndex возвращает индексы VCenterAlarm.
func (a *VCenterAlarm) TableIndex() [][]string {
	return [][]string{
		{"Vcenter", "EntityId", "AlarmKey"},
		{"Vcenter", "Active"},
		{"Vcenter", "Cluster"},
		{"Status", "Active"},
		{"LastSeen"},
	}
}

// Коды событий журнала VCenterAlarmEvent.
const (
	VCenterAlarmEventTriggered = 1
	VCenterAlarmEventCleared   = 2
	VCenterAlarmEventStatus    = 3
	VCenterAlarmEventAck       = 4
)

// VCenterAlarmEvent — история переходов состояния сработавших алармов vCenter.
type VCenterAlarmEvent struct {
	Id           int64
	Vcenter      string `orm:"size(255);index"`
	AlarmKey     string `orm:"size(255)"`
	AlarmName    string `orm:"size(512)"`
	EntityType   string `orm:"size(64)"`
	EntityId     string `orm:"size(255)"`
	EntityName   string `orm:"size(512)"`
	Datacenter   string `orm:"size(255)"`
	Cluster      string `orm:"size(255)"`
	EventType    int    `orm:"index"`
	OldStatus    string `orm:"size(16);null"`
	NewStatus    string `orm:"size(16);null"`
	Acknowledged bool
	Message      string    `orm:"size(1024)"`
	Time         time.Time `orm:"index"`
}

// TableName возвращает имя таблицы БД для VCenterAlarmEvent.
func (a *VCenterAlarmEvent) TableName() string { return "vcenter_alarm_event" }

// TableIndex возвращает индексы VCenterAlarmEvent.
func (a *VCenterAlarmEvent) TableIndex() [][]string {
	return [][]string{
		{"Vcenter", "EntityId", "AlarmKey"},
	}
}

// VCenterAlarmSync — результат последней синхронизации алармов по vCenter.
// Нужен, чтобы в административном списке было видно, что синхронизация
// действительно была и с каким результатом.
type VCenterAlarmSync struct {
	Id            int64
	Vcenter       string    `orm:"size(255);unique"`
	LastSyncAt    time.Time `orm:"null"`
	LastSuccessAt time.Time `orm:"null"`
	AlarmCount    int
	ActiveCount   int
	CriticalCount int
	LastError     string `orm:"size(2048);null"`
	UpdatedAt     time.Time
}

// TableName возвращает имя таблицы БД для VCenterAlarmSync.
func (a *VCenterAlarmSync) TableName() string { return "vcenter_alarm_sync" }

// TableIndex возвращает индексы VCenterAlarmSync (уникальный индекс Vcenter
// создаётся тегом orm:"unique").
func (a *VCenterAlarmSync) TableIndex() [][]string {
	return nil
}
