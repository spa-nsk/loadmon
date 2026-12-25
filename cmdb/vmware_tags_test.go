package cmdb

import (
	"testing"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

func TestSaveVMwareTagsReplacesFullSet(t *testing.T) {
	setupVMRenameDB(t)
	o := orm.NewOrm()
	saveVMwareTags(o, models.VMwareTagObjectVM, 101, "vc", "dc", "cl", "vm-1", []vsphere.TagInfo{
		{ID: "t1", Name: "PROD", Description: "Production", CategoryID: "c1", CategoryName: "Environment"},
		{ID: "t2", Name: "SAP", Description: "SAP system", CategoryID: "c2", CategoryName: "Service"},
		{ID: "t1", Name: "PROD", Description: "Production"}, // дубль должен отброситься
	}, true)
	var rows []*models.VMwareTag
	if _, err := o.QueryTable(new(models.VMwareTag)).Filter("ObjectType", "vm").Filter("ServerId", 101).All(&rows); err != nil {
		t.Fatalf("чтение тегов: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("сохранено тегов=%d, ожидали 2", len(rows))
	}
	if rows[0].TagName != "PROD" || rows[0].CategoryName != "Environment" || rows[0].ObjectName != "vm-1" {
		t.Fatalf("первая запись тега: %+v", rows[0])
	}

	saveVMwareTags(o, models.VMwareTagObjectVM, 101, "vc", "dc", "cl", "vm-1", []vsphere.TagInfo{{ID: "t3", Name: "NEW"}}, true)
	if n, _ := o.QueryTable(new(models.VMwareTag)).Filter("ObjectType", "vm").Filter("ServerId", 101).Count(); n != 1 {
		t.Fatalf("после замены тегов=%d, ожидали 1", n)
	}
	saveVMwareTags(o, models.VMwareTagObjectVM, 101, "vc", "dc", "cl", "vm-1", nil, true)
	if n, _ := o.QueryTable(new(models.VMwareTag)).Filter("ObjectType", "vm").Filter("ServerId", 101).Count(); n != 0 {
		t.Fatalf("после очистки тегов=%d, ожидали 0", n)
	}
}
