package models

import "time"

// VMwareTag — назначенный объекту vSphere тег. Одна строка на пару
// (объект, тег); ServerId — ссылка на ServerSprRecords.Id (для VM и хоста).
// Полный набор тэгов хранится здесь, а TagName/TagDescription в
// ServerSprRecords остаются первым тегом для обратной совместимости.
type VMwareTag struct {
	Id             int64     `form:"Id" orm:"auto;pk;column(id)"`
	ObjectType     string    `form:"ObjectType" orm:"column(object_type);size(16)"`
	ServerId       int64     `form:"ServerId" orm:"column(server_id)"`
	Vcenter        string    `form:"Vcenter" orm:"column(vcenter);size(255)"`
	Datacenter     string    `form:"Datacenter" orm:"column(datacenter);size(255)"`
	Cluster        string    `form:"Cluster" orm:"column(cluster);size(255)"`
	ObjectName     string    `form:"ObjectName" orm:"column(object_name);size(512)"`
	TagId          string    `form:"TagId" orm:"column(tag_id);size(255)"`
	TagName        string    `form:"TagName" orm:"column(tag_name);size(255)"`
	TagDescription string    `form:"TagDescription" orm:"column(tag_description);size(1024)"`
	CategoryId     string    `form:"CategoryId" orm:"column(category_id);size(255)"`
	CategoryName   string    `form:"CategoryName" orm:"column(category_name);size(255)"`
	Time_Mfy       time.Time `form:"Time_Mfy" orm:"column(time_mfy);type(datetime)"`
}

func (m *VMwareTag) TableName() string { return "vmware_tags" }

func (m *VMwareTag) TableIndex() [][]string {
	return [][]string{
		{"ObjectType", "ServerId"},
		{"TagName"},
		{"ObjectType", "ServerId", "TagId"},
	}
}

const (
	VMwareTagObjectVM   = "vm"
	VMwareTagObjectHost = "host"
)
