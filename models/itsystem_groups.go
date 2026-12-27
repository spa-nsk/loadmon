package models

// ITSystemGroups — справочник групп ИТ-систем. Ключ группы хранится строкой
// (ITSystemGroupKey), название — в GroupName. Группы используются как
// «косвенная» связь сервера с инфраструктурными ИТ-системами в таблице
// ServerITSystems (GroupFlag=true, ITSystemKey=ITSystemGroupKey).
type ITSystemGroups struct {
	ITSystemGroupKey string `orm:"pk;size(255)" form:"ITSystemGroupKey" json:"ITSystemGroupKey"`
	GroupName        string `orm:"size(255)" form:"GroupName" json:"GroupName"`
}

// TableName возвращает имя таблицы БД для модели ITSystemGroups.
func (a *ITSystemGroups) TableName() string {
	return "it_system_groups"
}

// ServerITSystems — связанные с сервером ИТ-системы и группы ИТ-систем.
// Одна запись описывает либо ИТ-систему (GroupFlag=false, ITSystemKey — код
// ИТ-системы из справочника Jira), либо группу ИТ-систем (GroupFlag=true,
// ITSystemKey — ITSystemGroupKey из ITSystemGroups). ServerId ссылается на
// ServerSprRecords.Id (логическая связь, без FK-constraint — как и в
// остальных дочерних таблицах проекта).
type ServerITSystems struct {
	Id          int64  `orm:"auto;pk;column(id)" form:"Id" json:"Id"`
	ServerId    int64  `orm:"column(server_id);index" form:"ServerId" json:"ServerId"` // ServerSprRecords.Id
	GroupFlag   bool   `orm:"column(group_flag)" form:"GroupFlag" json:"GroupFlag"`    // true — ссылка на группу ИТ систем
	ITSystemKey string `orm:"size(255);column(i_t_system_key);index" form:"ITSystemKey" json:"ITSystemKey"`
}

// TableName возвращает имя таблицы БД для модели ServerITSystems.
func (a *ServerITSystems) TableName() string {
	return "server_it_systems"
}
