package cmdb

import (
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

// saveVMwareTags сохраняет полный набор тегов объекта в vmware_tags,
// заменяя прежние теги этого объекта. TagName/TagDescription в
// ServerSprRecords остаются первым тегом для обратной совместимости.
func saveVMwareTags(o orm.Ormer, objectType string, serverId int64, vcenter, datacenter, cluster, objectName string, tags []vsphere.TagInfo, tagsLoaded bool) {
	if o == nil || serverId <= 0 || !tagsLoaded {
		return
	}
	if _, err := o.QueryTable(new(models.VMwareTag)).
		Filter("ObjectType", objectType).
		Filter("ServerId", serverId).
		Delete(); err != nil {
		saveLog.Printf("vmware_tags: очистка %s serverId=%d: %v", objectType, serverId, err)
		return
	}
	if len(tags) == 0 {
		return
	}
	now := time.Now().Local()
	rows := make([]*models.VMwareTag, 0, len(tags))
	seen := map[string]bool{}
	for _, t := range tags {
		key := strings.TrimSpace(t.ID)
		if key == "" {
			key = strings.TrimSpace(t.Name) + "\x00" + strings.TrimSpace(t.CategoryID)
		}
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		rows = append(rows, &models.VMwareTag{
			ObjectType: objectType, ServerId: serverId,
			Vcenter: vcenter, Datacenter: datacenter, Cluster: cluster, ObjectName: objectName,
			TagId: strings.TrimSpace(t.ID), TagName: strings.TrimSpace(t.Name),
			TagDescription: strings.TrimSpace(t.Description),
			CategoryId:     strings.TrimSpace(t.CategoryID),
			CategoryName:   strings.TrimSpace(t.CategoryName),
			Time_Mfy:       now,
		})
	}
	if len(rows) == 0 {
		return
	}
	if _, err := o.InsertMulti(100, rows); err != nil {
		saveLog.Printf("vmware_tags: запись %s serverId=%d: %v", objectType, serverId, err)
	}
}
