package cmdb

import (
	"testing"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

// TestCheckAndCorrectVmSprKeepsDifferentInstanceUUIDs проверяет, что
// автоочистка дублей по имени не склеивает разные экземпляры с одинаковым
// BIOS UUID (клон/restore): записи с разными Instance UUID должны остаться.
func TestCheckAndCorrectVmSprKeepsDifferentInstanceUUIDs(t *testing.T) {
	setupVMRenameDB(t)
	o := orm.NewOrm()
	a := &models.VMSprRecord{Vcenter: "vc", Datacenter: "dc", Cluster: "cl", Vm_Name: "cloned-vm", Vm_Uuid: "bios-1", Vm_InstanceUuid: "inst-a"}
	b := &models.VMSprRecord{Vcenter: "vc", Datacenter: "dc", Cluster: "cl", Vm_Name: "cloned-vm", Vm_Uuid: "bios-1", Vm_InstanceUuid: "inst-b"}
	if _, err := o.Insert(a); err != nil {
		t.Fatalf("insert a: %v", err)
	}
	if _, err := o.Insert(b); err != nil {
		t.Fatalf("insert b: %v", err)
	}
	vm := vsphere.VMPoint{Vcenter: "vc", Datacenter: "dc", Cluster: "cl", Name: "cloned-vm", UUID: "bios-1", InstanceUUID: "inst-a"}
	got := checkAndCorrectVmSpr([]*models.VMSprRecord{a, b}, vm)
	if got != a.Id {
		t.Fatalf("выбрана запись Id=%d, ожидалась %d (совпадение Instance UUID)", got, a.Id)
	}
	n, err := o.QueryTable("vm_spr_record").Count()
	if err != nil || n != 2 {
		t.Fatalf("записей vm_spr_record=%d, err=%v; ожидалось 2 (разные Instance UUID не склеиваются)", n, err)
	}
}
