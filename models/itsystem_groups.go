package models

// ITSystemGroups — справочник групп ИТ-систем. Id — обычный автоинкрементный
// первичный ключ, как у остальных справочников; ITSystemGroupKey — уникальный
// строковый код группы, GroupName — название. Группы используются как
// «косвенная» связь сервера с инфраструктурными ИТ-системами в таблице
// ServerITSystems (GroupFlag=true, ITSystemKey=ITSystemGroupKey).
type ITSystemGroups struct {
	Id               int64  `orm:"auto;pk;column(id)" form:"Id" json:"Id"`
	ITSystemGroupKey string `orm:"size(255);unique" form:"ITSystemGroupKey" json:"ITSystemGroupKey"`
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

// ITSystemGroupMembers — состав группы ИТ систем (список ИТ систем,
// входящих в группу). ITSystemGroupId ссылается на ITSystemGroups.Id;
// ITSystemKey — код существующей ИТ системы из справочника Jira.
type ITSystemGroupMembers struct {
	Id              int64  `orm:"auto;pk;column(id)" form:"Id" json:"Id"`
	ITSystemGroupId int64  `orm:"column(itsystem_group_id);index" form:"ITSystemGroupId" json:"ITSystemGroupId"`
	ITSystemKey     string `orm:"size(255);column(i_t_system_key);index" form:"ITSystemKey" json:"ITSystemKey"`
}

// TableName возвращает имя таблицы БД для модели ITSystemGroupMembers.
func (a *ITSystemGroupMembers) TableName() string {
	return "it_system_group_members"
}
